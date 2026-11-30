// Copyright 2026 Han Li and contributors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package pair

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/state"
)

// loadTimeout bounds how long the web API waits for vfox. The desktop
// interface waits indefinitely; a browser fetch must not hang forever when
// vfox or the network stalls.
const loadTimeout = 2 * time.Minute

// retryAfter is how long a list of the inventory that failed to load stays so.
// The pages read the inventory again as soon as they are told that it changed,
// which a load that fails does: without a pause, one that keeps failing would run
// without end. A person who asks to try again does so later than this.
const retryAfter = 3 * time.Second

// awaitLoad waits for done or the timeout.
func awaitLoad(done <-chan struct{}) bool {
	timer := time.NewTimer(loadTimeout)
	defer timer.Stop()
	select {
	case <-done:
		return true
	case <-timer.C:
		return false
	}
}

// VfoxDTO is the availability of vfox for the web interface, and how the shells of
// the machine activate it.
type VfoxDTO struct {
	Availability string            `json:"availability"`
	Version      string            `json:"version,omitempty"`
	Error        string            `json:"error,omitempty"`
	Activations  []vfox.Activation `json:"activations"`
}

// TaskDTO is one state-changing task for the web interface.
type TaskDTO struct {
	ID int `json:"id"`
	// Environment is the ID of the environment of the task.
	Environment string `json:"environment"`
	Operation   string `json:"operation"`
	Sdk         string `json:"sdk,omitempty"`
	Version     string `json:"version,omitempty"`
	Alias       string `json:"alias,omitempty"`
	// Path is the folder of the project that the task works in, left out for the
	// others.
	Path        string   `json:"path,omitempty"`
	CommandLine string   `json:"commandLine"`
	Status      string   `json:"status"`
	Progress    *float64 `json:"progress,omitempty"`
	// Stage is the stage that vfox said an installation reached.
	Stage        string   `json:"stage,omitempty"`
	CreatedAt    string   `json:"createdAt"`
	StartedAt    string   `json:"startedAt,omitempty"`
	FinishedAt   string   `json:"finishedAt,omitempty"`
	ExitCode     *int     `json:"exitCode,omitempty"`
	ErrorMessage string   `json:"errorMessage,omitempty"`
	LastLine     string   `json:"lastLine,omitempty"`
	Log          []string `json:"log"`
	Dropped      int      `json:"droppedLines"`
	// HasFullLog reports whether the failed task kept its complete output on
	// disk, beyond the tail above; fetch it from GET /api/tasks/<id>/log.
	HasFullLog bool `json:"hasFullLog,omitempty"`
}

// taskDTO converts task, keeping the newest tailLines log lines.
func taskDTO(task *state.VfoxTask, tailLines int) TaskDTO {
	dto := TaskDTO{
		ID:          task.ID,
		Environment: task.Environment,
		Operation:   string(task.Command.Operation),
		Sdk:         task.Command.Sdk,
		Version:     task.Command.Version,
		Alias:       task.Command.Alias(),
		Path:        task.Command.WorkingDirectory,
		CommandLine: task.Command.CommandLine(),
		Status:      string(task.Status()),
		Stage:       string(task.Stage()),
		CreatedAt:   task.CreatedAt.Format(time.RFC3339),
		Dropped:     task.DroppedLines(),
	}
	if progress, ok := task.Progress(); ok {
		dto.Progress = &progress
	}
	if at, ok := task.StartedAt(); ok {
		dto.StartedAt = at.Format(time.RFC3339)
	}
	if at, ok := task.FinishedAt(); ok {
		dto.FinishedAt = at.Format(time.RFC3339)
	}
	if code, ok := task.ExitCode(); ok {
		dto.ExitCode = &code
	}
	if message, ok := task.ErrorMessage(); ok {
		dto.ErrorMessage = message
	}
	if last, ok := task.LastLine(); ok {
		dto.LastLine = last
	}
	log := task.Log()
	if tailLines > 0 && len(log) > tailLines {
		log = log[len(log)-tailLines:]
	}
	dto.Log = log
	if dto.Log == nil {
		dto.Log = []string{}
	}
	if _, ok := task.LogFile(); ok {
		dto.HasFullLog = true
	}
	return dto
}

// vfoxDTO reports the availability of vfox.
func vfoxDTO(model *state.EnvModel) VfoxDTO {
	dto := VfoxDTO{Availability: string(model.Vfox.Availability()), Activations: model.Activations()}
	if version, ok := model.Vfox.Version(); ok {
		dto.Version = version
	}
	if err := model.Vfox.Error(); err != nil {
		dto.Error = err.Error()
	}
	return dto
}

// serveInventory answers the installed SDKs, the registry and the vfox
// configuration in one fetch. Each section loads on demand and carries its
// own loading and error state, like the desktop interface.
func (s *Server) serveInventory(writer http.ResponseWriter, request *http.Request) {
	if !s.requireSession(writer, request) {
		return
	}
	model := s.modelOf(request)
	if request.Method != http.MethodGet {
		http.Error(writer, "Method not allowed.", http.StatusMethodNotAllowed)
		return
	}
	// Another environment is connected to first: one that cannot run vfox has
	// nothing to list.
	if !model.Local() {
		model.Vfox.EnsureChecked()
		if !model.Vfox.Availability().Usable() {
			writeJSON(writer, map[string]interface{}{
				"vfox":      vfoxDTO(model),
				"installed": map[string]interface{}{"loading": false, "value": []core.InstalledSdk{}},
				"registry":  map[string]interface{}{"loading": false, "value": []core.AvailablePlugin{}},
				"config":    map[string]interface{}{"loading": false, "value": []core.ConfigEntry{}},
				"complete":  true,
			})
			return
		}
	}
	// A refresh asks vfox again, which does not tell of what changed outside of
	// the application.
	anew := request.URL.Query()["refresh"]
	load := func(refresh bool, again func() <-chan struct{}, cached func(time.Duration) <-chan struct{}) <-chan struct{} {
		if refresh {
			return again()
		}
		return cached(retryAfter)
	}
	installedDone := load(slices.Contains(anew, "installed"), model.Installed.Load, model.Installed.EnsureLoadedUnlessFailed)
	registryDone := load(slices.Contains(anew, "registry"), model.Registry.Load, model.Registry.EnsureLoadedUnlessFailed)
	configDone := model.VfoxConfig.EnsureLoadedUnlessFailed(retryAfter)
	// The model starts without probing vfox; the first inventory fetch
	// triggers the probe. It takes about as long as a read-only query.
	model.Vfox.EnsureChecked()
	ok := awaitLoad(installedDone) && awaitLoad(registryDone) && awaitLoad(configDone)
	installed, _ := model.Installed.Value()
	installedErr := model.Installed.Error()
	registry, _ := model.Registry.Value()
	registryErr := model.Registry.Error()
	config, _ := model.VfoxConfig.Value()
	configErr := model.VfoxConfig.Error()
	type section[T any] struct {
		Loading bool   `json:"loading"`
		Error   string `json:"error,omitempty"`
		Value   T      `json:"value"`
	}
	writeJSON(writer, map[string]interface{}{
		"vfox":      vfoxDTO(model),
		"installed": section[[]core.InstalledSdk]{Loading: model.Installed.IsLoading(), Error: errText(installedErr), Value: orEmpty(installed)},
		"registry":  section[[]core.AvailablePlugin]{Loading: model.Registry.IsLoading(), Error: errText(registryErr), Value: orEmpty(registry)},
		"config":    section[[]core.ConfigEntry]{Loading: model.VfoxConfig.IsLoading(), Error: errText(configErr), Value: orEmpty(config)},
		"complete":  ok,
	})
}

// errText is the message of err, empty for none.
func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func orEmpty[T any](value []T) []T {
	if value == nil {
		return []T{}
	}
	return value
}

// DetectedDTO is an SDK on the computer that a plugin found and vfox can link.
type DetectedDTO struct {
	Version string `json:"version"`
	Path    string `json:"path"`
	Note    string `json:"note,omitempty"`
}

// serveSdks answers plugin metadata and installable versions:
// /api/sdks/<name>/info and /api/sdks/<name>/versions, with what the plugin offers
// besides them: /api/sdks/<name>/profile, /search, /variables and /detect.
func (s *Server) serveSdks(writer http.ResponseWriter, request *http.Request) {
	if !s.requireSession(writer, request) {
		return
	}
	model := s.modelOf(request)
	rest := strings.TrimPrefix(request.URL.Path, "/api/sdks/")
	name, kind, _ := strings.Cut(rest, "/")
	name = strings.TrimSpace(name)
	if name == "" || strings.Contains(name, "/") {
		http.Error(writer, "No such SDK.", http.StatusNotFound)
		return
	}
	detail := model.SdkDetail(name)
	defer detail.Dispose()
	switch kind {
	case "variables":
		s.serveVariables(writer, request, model, detail)
		return
	case "search":
		s.serveSearch(writer, request, detail)
		return
	}
	if request.Method != http.MethodGet {
		http.Error(writer, "Method not allowed.", http.StatusMethodNotAllowed)
		return
	}
	switch kind {
	case "info":
		if !awaitLoad(detail.Info.EnsureLoaded()) {
			http.Error(writer, "Loading the plugin metadata timed out.", http.StatusGatewayTimeout)
			return
		}
		info, ok := detail.Info.Value()
		if !ok {
			if err := detail.Info.Error(); err != nil {
				writeVfoxError(writer, err)
				return
			}
			http.Error(writer, "No such plugin.", http.StatusNotFound)
			return
		}
		writeJSON(writer, info)
	case "versions":
		// The plugin of an alias says what it is once its metadata is in, and a
		// plugin may bring a profile of its own with its files; the profile below
		// is effective after the versions are listed.
		awaitLoad(detail.Info.EnsureLoaded())
		awaitLoad(detail.Files.EnsureLoaded())
		// Without a `search` the plugin lists the choice that the user made, the default
		// of the plugin if they made none. `search` names another one, by the value of a
		// choice of the profile (the short name of a distribution for java), for this
		// request only: it is not remembered, which a PUT to /search does.
		if search := request.URL.Query().Get("search"); search != "" {
			if err := detail.SetSearch(search); err != nil {
				http.Error(writer, err.Error(), http.StatusBadRequest)
				return
			}
		}
		if !awaitLoad(detail.Versions.EnsureLoaded()) {
			http.Error(writer, "Searching versions timed out.", http.StatusGatewayTimeout)
			return
		}
		versions, _ := detail.Versions.Value()
		if err := detail.Versions.Error(); err != nil {
			writeVfoxError(writer, err)
			return
		}
		// Effective after the load: inferred facets come from the versions.
		known, hasKnown := detail.EffectiveProfile()
		writeJSON(writer, annotate(known, hasKnown, versions))
	case "profile":
		s.serveProfile(writer, model, detail)
	case "detect":
		model.Vfox.EnsureChecked()
		// What the plugin finds is kept for the SDKs of the system as well.
		detection, err := model.System.Detect(name)
		switch {
		case errors.Is(err, vfox.ErrDetectUnsupported):
			http.Error(writer, err.Error(), http.StatusNotFound)
		case err != nil:
			writeVfoxError(writer, err)
		default:
			writeJSON(writer, detectedDTOs(detection.Found))
		}
	case "aliases":
		if request.Method != http.MethodGet {
			http.Error(writer, "Method not allowed.", http.StatusMethodNotAllowed)
			return
		}
		if !awaitLoad(detail.Aliases.EnsureLoaded()) {
			http.Error(writer, "Loading aliases timed out.", http.StatusGatewayTimeout)
			return
		}
		aliases, _ := detail.Aliases.Value()
		if err := detail.Aliases.Error(); err != nil {
			writeVfoxError(writer, err)
			return
		}
		if aliases == nil {
			aliases = []vfox.VersionAlias{}
		}
		writeJSON(writer, aliases)
	default:
		http.Error(writer, "No such endpoint.", http.StatusNotFound)
	}
}

// taskRequest starts a state-changing task from the web interface. Of the project
// scopes, only that of a listed project is accepted: the browser cannot name
// another directory on the machine that runs vfox.
type taskRequest struct {
	Operation string `json:"operation"`
	Sdk       string `json:"sdk"`
	Version   string `json:"version"`
	Scope     string `json:"scope"`
	Source    string `json:"source"`
	Alias     string `json:"alias"`
	Name      string `json:"name"`
	Path      string `json:"path"`
	Force     bool   `json:"force"`
	Yes       bool   `json:"yes"`
	Use       bool   `json:"use"`
	Reinstall bool   `json:"reinstall"`
	// Links are the installs that addAndLink links once the plugin is added.
	Links []linkRequest `json:"links"`
}

// linkRequest is an install to link as a version, which takes another name where
// vfox cannot take Version.
type linkRequest struct {
	Version string `json:"version"`
	Path    string `json:"path"`
}

// maxLinks is the most installs that one addAndLink links.
const maxLinks = 100

// serveTasks lists tasks and starts new ones: those of the environment of the
// route, the machine of the application for /api/tasks, which lists those of
// every environment with ?environment=all.
func (s *Server) serveTasks(writer http.ResponseWriter, request *http.Request) {
	if !s.requireSession(writer, request) {
		return
	}
	model := s.modelOf(request)
	switch request.Method {
	case http.MethodGet:
		listed := model.Tasks.Tasks()
		if !scoped(request) && request.URL.Query().Get("environment") == "all" {
			listed = s.workspace.Tasks.Tasks()
		}
		tasks := make([]TaskDTO, 0, len(listed))
		for _, task := range listed {
			tasks = append(tasks, taskDTO(task, 50))
		}
		writeJSON(writer, tasks)
	case http.MethodPost:
		if !s.requireSameOrigin(writer, request) {
			return
		}
		var req taskRequest
		if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
			http.Error(writer, "Invalid request.", http.StatusBadRequest)
			return
		}
		task, err := startTask(model, req)
		if err != nil {
			writeTaskError(writer, err)
			return
		}
		writer.WriteHeader(http.StatusCreated)
		writeJSON(writer, taskDTO(task, 50))
	default:
		http.Error(writer, "Method not allowed.", http.StatusMethodNotAllowed)
	}
}

// writeTaskError answers with why a task could not be started.
func writeTaskError(writer http.ResponseWriter, err error) {
	var user *userError
	if errors.As(err, &user) {
		http.Error(writer, user.Message, http.StatusBadRequest)
		return
	}
	var vfoxErr *vfox.VfoxError
	if errors.As(err, &vfoxErr) {
		http.Error(writer, vfoxErr.Message, http.StatusBadRequest)
		return
	}
	var unreachable *env.UnreachableError
	if errors.As(err, &unreachable) || errors.Is(err, env.ErrNotRunning) {
		writeVfoxError(writer, err)
		return
	}
	http.Error(writer, err.Error(), http.StatusInternalServerError)
}

// userError is a rejected task request: invalid input, not a vfox failure.
type userError struct {
	Message string
}

func (e *userError) Error() string { return e.Message }

// startTask builds the command of req and queues it.
func startTask(model *state.EnvModel, req taskRequest) (*state.VfoxTask, error) {
	if err := outdated(model); err != nil {
		return nil, err
	}
	cli := model.Cli
	must := func(command vfox.VfoxCommand, err error) (*state.VfoxTask, error) {
		if err != nil {
			return nil, err
		}
		return model.Run(command), nil
	}
	switch req.Operation {
	case "install":
		if req.Sdk == "" || req.Version == "" {
			return nil, &userError{"An SDK and a version are required."}
		}
		if req.Use || req.Reinstall {
			return must(cli.InstallWithOptions(req.Sdk, req.Version, vfox.InstallOptions{Use: req.Use, Reinstall: req.Reinstall}))
		}
		return must(cli.Install(req.Sdk, req.Version))
	case "uninstall":
		if req.Sdk == "" || req.Version == "" {
			return nil, &userError{"An SDK and a version are required."}
		}
		return must(cli.Uninstall(req.Sdk, req.Version))
	case "use":
		if req.Sdk == "" || req.Version == "" {
			return nil, &userError{"An SDK and a version are required."}
		}
		switch req.Scope {
		case "", "global":
			return must(cli.Use(req.Sdk, req.Version, core.UseScopeGlobal, ""))
		case "project":
			if folder, ok := listed(model, req.Path); ok {
				return must(cli.Use(req.Sdk, req.Version, core.UseScopeProject, folder))
			}
		}
		return nil, &userError{"The browser offers the global scope and the listed projects only."}
	case "unuse":
		if req.Sdk == "" {
			return nil, &userError{"An SDK is required."}
		}
		switch req.Scope {
		case "", "global":
			return must(cli.Unuse(req.Sdk, core.UseScopeGlobal, ""))
		case "project":
			if folder, ok := listed(model, req.Path); ok {
				return must(cli.Unuse(req.Sdk, core.UseScopeProject, folder))
			}
		}
		return nil, &userError{"The browser offers the global scope and the listed projects only."}
	case "add":
		if req.Source == "" {
			return nil, &userError{"A plugin source is required."}
		}
		if vfox.IsRemotePluginSource(req.Source) {
			return model.AddPluginFromURL(req.Source, req.Alias)
		}
		// The registry of the interfaces adds one of its plugins by its name. Any
		// other source would be a file of the machine, which a browser may not name.
		name, ok := registered(model, req.Source)
		if !ok {
			return nil, &userError{"Only plugins of the registry and plugin URLs can be added from the browser; upload local files instead."}
		}
		return must(cli.AddPlugin(name, "", req.Alias))
	case "addAndLink":
		if req.Source == "" || len(req.Links) == 0 || len(req.Links) > maxLinks {
			return nil, &userError{"A plugin and the directories to link are required."}
		}
		// Only a plugin of the registry, as for add.
		name, ok := registered(model, req.Source)
		if !ok {
			return nil, &userError{"Only plugins of the registry can be added from the browser with their SDKs."}
		}
		links := make([]state.LinkRequest, 0, len(req.Links))
		for _, link := range req.Links {
			if link.Version == "" || link.Path == "" {
				return nil, &userError{"A version and a directory are required for each link."}
			}
			links = append(links, state.LinkRequest{Names: state.LinkNames(link.Version, nil), Path: link.Path})
		}
		task, err := model.AddAndLink(name, links, func(linked int, problems []error) {
			for _, problem := range problems {
				log.Printf("linking what addAndLink asked for: %v", problem)
			}
		})
		var problem *state.LinkNameError
		if errors.As(err, &problem) {
			return nil, &userError{problem.Error()}
		}
		return task, err
	case "remove":
		if req.Sdk == "" {
			return nil, &userError{"A plugin is required."}
		}
		return must(cli.RemovePlugin(req.Sdk))
	case "update":
		if req.Sdk == "" {
			return model.Run(cli.UpdateAllPlugins()), nil
		}
		return must(cli.UpdatePlugin(req.Sdk))
	case "link":
		if req.Sdk == "" || req.Version == "" || req.Path == "" {
			return nil, &userError{"An SDK, a version and a directory are required."}
		}
		// The name is checked first: vfox 1.1.0 would break an alias of that name.
		task, err := model.Link(req.Sdk, req.Version, req.Path, req.Force)
		var name *state.LinkNameError
		if errors.As(err, &name) {
			return nil, &userError{name.Error()}
		}
		return task, err
	case "linkDetect":
		if req.Sdk == "" {
			return nil, &userError{"An SDK is required."}
		}
		return must(cli.LinkDetect(req.Sdk, req.Yes))
	case "aliasSet":
		if req.Sdk == "" || req.Alias == "" || req.Version == "" {
			return nil, &userError{"An SDK, an alias and a version are required."}
		}
		return must(cli.AliasSet(req.Sdk, req.Alias, req.Version))
	case "aliasUnset":
		if req.Sdk == "" || req.Alias == "" {
			return nil, &userError{"An SDK and an alias are required."}
		}
		return must(cli.AliasUnset(req.Sdk, req.Alias))
	case "doctorAdopt":
		return must(cli.DoctorAdopt(req.Sdk, req.Version))
	default:
		return nil, &userError{"Unknown operation."}
	}
}

// registered is the name of the plugin of the registry of the environment that
// name names, as the registry writes it, which it loads if it was not.
func registered(model *state.EnvModel, name string) (string, bool) {
	model.Vfox.EnsureChecked()
	awaitLoad(model.Registry.EnsureLoaded())
	plugins, _ := model.Registry.Value()
	index := slices.IndexFunc(plugins, func(plugin core.AvailablePlugin) bool { return plugin.Name == name })
	if index < 0 {
		return "", false
	}
	return plugins[index].Name, true
}

// outdated refuses the changes of an environment whose vfox is too old.
func outdated(model *state.EnvModel) error {
	if model.Vfox.Availability() != state.VfoxOutdated {
		return nil
	}
	return &userError{model.Vfox.Error().Error()}
}

// serveTask answers one task and its actions: GET, POST cancel, POST retry
// and DELETE finished. Under the route of an environment, only its tasks.
func (s *Server) serveTask(writer http.ResponseWriter, request *http.Request) {
	if !s.requireSession(writer, request) {
		return
	}
	model := s.modelOf(request)
	rest := strings.TrimPrefix(request.URL.Path, "/api/tasks/")
	idText, action, _ := strings.Cut(rest, "/")
	id, err := strconv.Atoi(idText)
	if err != nil || strings.Contains(idText, "/") {
		if rest == "finished" && request.Method == http.MethodDelete {
			if !s.requireSameOrigin(writer, request) {
				return
			}
			if !scoped(request) && request.URL.Query().Get("environment") == "all" {
				s.workspace.Tasks.ClearFinished()
			} else {
				model.Tasks.ClearFinished()
			}
			writeJSON(writer, map[string]bool{"cleared": true})
			return
		}
		http.Error(writer, "No such task.", http.StatusNotFound)
		return
	}
	var task *state.VfoxTask
	known := s.workspace.Tasks.Tasks()
	if scoped(request) {
		known = model.Tasks.Tasks()
	}
	for _, known := range known {
		if known.ID == id {
			task = known
		}
	}
	if task == nil {
		http.Error(writer, "No such task.", http.StatusNotFound)
		return
	}
	switch {
	case request.Method == http.MethodGet && action == "":
		writeJSON(writer, taskDTO(task, 500))
	case request.Method == http.MethodGet && action == "log":
		s.serveTaskLog(writer, task)
	case request.Method == http.MethodPost && action == "cancel":
		if !s.requireSameOrigin(writer, request) {
			return
		}
		model.Tasks.Cancel(task)
		writeJSON(writer, taskDTO(task, 50))
	case request.Method == http.MethodPost && action == "retry":
		if !s.requireSameOrigin(writer, request) {
			return
		}
		writeJSON(writer, taskDTO(model.Tasks.Retry(task), 50))
	default:
		http.Error(writer, "Method not allowed.", http.StatusMethodNotAllowed)
	}
}

// serveTaskLog answers the retained full log of a failed task as plain text,
// for diagnosing beyond the newest lines the task list keeps.
func (s *Server) serveTaskLog(writer http.ResponseWriter, task *state.VfoxTask) {
	path, ok := task.LogFile()
	if !ok {
		http.Error(writer, "No full log was kept for this task.", http.StatusNotFound)
		return
	}
	content, err := os.ReadFile(path) //nolint:gosec // The path comes from the queue's own log directory.
	if err != nil {
		http.Error(writer, "No full log was kept for this task.", http.StatusNotFound)
		return
	}
	writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = writer.Write(content)
}

// servePlugins adds a plugin from a URL or an uploaded file.
func (s *Server) servePlugins(writer http.ResponseWriter, request *http.Request) {
	if !s.requireSession(writer, request) {
		return
	}
	model := s.modelOf(request)
	if request.Method != http.MethodPost {
		http.Error(writer, "Method not allowed.", http.StatusMethodNotAllowed)
		return
	}
	if !s.requireSameOrigin(writer, request) {
		return
	}
	source, err := pluginSource(writer, request)
	if err != nil {
		var user *userError
		if errors.As(err, &user) {
			http.Error(writer, user.Message, http.StatusBadRequest)
			return
		}
		http.Error(writer, "Cannot read the upload.", http.StatusBadRequest)
		return
	}
	if err := outdated(model); err != nil {
		writeTaskError(writer, err)
		return
	}
	var task *state.VfoxTask
	if source.url != "" {
		task, err = model.AddPluginFromURL(source.url, source.alias)
	} else {
		// vfox gets a copy of the upload, which the task deletes.
		task, err = model.AddPluginUpload(source.name, source.content, source.alias)
	}
	if err != nil {
		writeTaskError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusCreated)
	writeJSON(writer, taskDTO(task, 50))
}

// uploadedPlugin is the plugin that a request adds: a URL, or an uploaded file.
type uploadedPlugin struct {
	url     string
	name    string
	content []byte
	alias   string
}

// pluginSource reads a plugin source from JSON or from an uploaded file.
func pluginSource(writer http.ResponseWriter, request *http.Request) (uploadedPlugin, error) {
	var source uploadedPlugin
	contentType := request.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "multipart/form-data") {
		// Bound the upload before parsing: ParseMultipartForm alone keeps
		// up to 32 MiB in memory and spills the rest to disk without a
		// total limit.
		request.Body = http.MaxBytesReader(writer, request.Body, 33<<20)
		if err := request.ParseMultipartForm(32 << 20); err != nil { //nolint:gosec // Bounded above; G120 does not track MaxBytesReader on the body field.
			return source, err
		}
		source.alias = request.FormValue("alias")
		file, header, err := request.FormFile("file")
		if err != nil {
			return source, &userError{"An uploaded file or a source URL is required."}
		}
		defer func() { _ = file.Close() }()
		source.name = header.Filename
		source.content, err = io.ReadAll(file)
		return source, err
	}
	var req taskRequest
	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		return source, &userError{"A source URL is required."}
	}
	if req.Source == "" {
		return source, &userError{"A source URL is required."}
	}
	// Browsers add plugins by URL or by upload. A local path would read a file
	// of this computer that an HTTP request names, so it is rejected here; the
	// desktop application keeps accepting it.
	if !vfox.IsRemotePluginSource(req.Source) {
		return source, &userError{"Only plugin URLs can be added from the browser; upload local files instead."}
	}
	source.url, source.alias = req.Source, req.Alias
	return source, nil
}

// serveConfig edits one vfox configuration key: PUT sets it, DELETE resets
// it to its default. Either way the configuration is reloaded afterwards.
func (s *Server) serveConfig(writer http.ResponseWriter, request *http.Request) {
	if !s.requireSession(writer, request) {
		return
	}
	model := s.modelOf(request)
	if !s.requireSameOrigin(writer, request) {
		return
	}
	switch request.Method {
	case http.MethodPut:
		var req struct {
			Key   string `json:"key"`
			Value string `json:"value"`
		}
		if err := json.NewDecoder(request.Body).Decode(&req); err != nil || strings.TrimSpace(req.Key) == "" {
			http.Error(writer, "A key is required.", http.StatusBadRequest)
			return
		}
		if err := model.VfoxConfig.Set(req.Key, req.Value); err != nil {
			writeVfoxError(writer, err)
			return
		}
		writeJSON(writer, map[string]bool{"saved": true})
	case http.MethodDelete:
		key := strings.TrimSpace(request.URL.Query().Get("key"))
		if key == "" {
			http.Error(writer, "A key is required.", http.StatusBadRequest)
			return
		}
		if err := model.VfoxConfig.Reset(key); err != nil {
			writeVfoxError(writer, err)
			return
		}
		writeJSON(writer, map[string]bool{"reset": true})
	default:
		http.Error(writer, "Method not allowed.", http.StatusMethodNotAllowed)
	}
}

// serveSettings reads and writes the GUI settings.
func (s *Server) serveSettings(writer http.ResponseWriter, request *http.Request) {
	if !s.requireSession(writer, request) {
		return
	}
	model := s.modelOf(request)
	switch request.Method {
	case http.MethodGet:
		writeJSON(writer, settingsDTO(model))
	case http.MethodPut:
		if !s.requireSameOrigin(writer, request) {
			return
		}
		var req struct {
			VfoxExecutable   *string           `json:"vfoxExecutable"`
			ExtraEnvironment map[string]string `json:"extraEnvironment"`
			Language         *string           `json:"language"`
			UpdateMirror     *string           `json:"updateMirror"`
		}
		if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
			http.Error(writer, "Invalid request.", http.StatusBadRequest)
			return
		}
		if req.Language != nil {
			switch settings.LanguagePreference(*req.Language) {
			case settings.LanguageSystem, settings.LanguageEnglish, settings.LanguageSimplifiedChinese:
			default:
				http.Error(writer, "Unknown language.", http.StatusBadRequest)
				return
			}
		}
		model.Settings.Update(func(current settings.AppSettings) settings.AppSettings {
			preference := current.Environment(model.ID())
			if req.VfoxExecutable != nil {
				preference.VfoxExecutable = strings.TrimSpace(*req.VfoxExecutable)
			}
			if req.ExtraEnvironment != nil {
				preference.ExtraEnvironment = req.ExtraEnvironment
			}
			current.SetEnvironment(model.ID(), preference)
			if req.Language != nil {
				current.Language = settings.LanguagePreference(*req.Language)
			}
			if req.UpdateMirror != nil {
				current.UpdateMirror = strings.TrimSpace(*req.UpdateMirror)
			}
			return current
		})
		writeJSON(writer, settingsDTO(model))
	default:
		http.Error(writer, "Method not allowed.", http.StatusMethodNotAllowed)
	}
}

// settingsDTO is the editable subset of the GUI settings: the executable and the
// variables of the environment of the route.
func settingsDTO(model *state.EnvModel) map[string]interface{} {
	current, preference := model.Settings.Settings(), model.Preference()
	variables := preference.ExtraEnvironment
	if variables == nil {
		variables = map[string]string{}
	}
	return map[string]interface{}{
		"vfoxExecutable":   preference.VfoxExecutable,
		"extraEnvironment": variables,
		"language":         string(current.Language),
		"updateMirror":     current.UpdateMirror,
	}
}

// WebDTO is how other devices connect and whether the application stays after
// its window closes, for the web interface: the settings that say so, and what
// the servers made of them.
type WebDTO struct {
	// Remote is the setting that allows other devices to connect.
	Remote bool `json:"remote"`
	// Port is the port that other devices connect to.
	Port int `json:"port"`
	// Lightweight is the setting that keeps the application running without its window.
	Lightweight bool `json:"lightweight"`
	// Listening reports whether other devices can connect now.
	Listening bool `json:"listening"`
	// Addresses are the addresses of this computer that they can connect to.
	Addresses []string `json:"addresses"`
	// PublicAddress is where something else publishes the interface, such as
	// https://vfox.example.com, or empty when it is only reachable here.
	PublicAddress string `json:"publicAddress"`
	// Tunnel reports whether the application itself publishes the interface
	// through Cloudflare, in which case PublicAddress is its address.
	Tunnel bool `json:"tunnel"`
	// Fingerprint is the SHA-256 fingerprint of the certificate they get.
	Fingerprint string `json:"fingerprint"`
	// SelfSigned reports whether the application made that certificate itself.
	SelfSigned bool `json:"selfSigned"`
	// Error says why other devices cannot connect, when they are allowed to.
	Error string `json:"error"`
}

// webDTO describes the connections of other devices.
func (s *Server) webDTO() WebDTO {
	current := s.workspace.Settings.Settings()
	dto := WebDTO{
		Remote: current.WebRemote, Port: current.EffectiveWebPort(), Lightweight: current.Lightweight,
		Addresses: []string{}, PublicAddress: current.EffectiveWebAddress(),
	}
	if s.control != nil {
		status := s.control.Status()
		dto.Listening, dto.Fingerprint, dto.SelfSigned, dto.Error = status.Remote, status.Fingerprint, status.SelfSigned, status.RemoteError
		dto.Addresses = orEmpty(status.Addresses)
		if status.TunnelURL != "" {
			dto.PublicAddress, dto.Tunnel = status.TunnelURL, true
		}
	}
	return dto
}

// serveWeb reads and writes how other devices connect and the lightweight mode.
// The servers follow the settings by themselves, and tell the page by an event
// when they have: turning off the access of other devices ends the connection of
// a device that uses it, so the answer cannot wait for them.
func (s *Server) serveWeb(writer http.ResponseWriter, request *http.Request) {
	if !s.requireSession(writer, request) {
		return
	}
	switch request.Method {
	case http.MethodGet:
		writeJSON(writer, s.webDTO())
	case http.MethodPut:
		if !s.requireSameOrigin(writer, request) {
			return
		}
		var req struct {
			Remote      *bool `json:"remote"`
			Port        *int  `json:"port"`
			Lightweight *bool `json:"lightweight"`
		}
		if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
			http.Error(writer, "Invalid request.", http.StatusBadRequest)
			return
		}
		if req.Port != nil && !settings.ValidWebPort(*req.Port) {
			http.Error(writer, "Choose a port between "+strconv.Itoa(settings.MinWebPort)+" and "+strconv.Itoa(settings.MaxWebPort)+".", http.StatusBadRequest)
			return
		}
		s.workspace.Settings.Update(func(current settings.AppSettings) settings.AppSettings {
			if req.Remote != nil {
				current.WebRemote = *req.Remote
			}
			if req.Port != nil {
				current.WebPort = *req.Port
			}
			if req.Lightweight != nil {
				current.Lightweight = *req.Lightweight
			}
			return current
		})
		writeJSON(writer, s.webDTO())
	default:
		http.Error(writer, "Method not allowed.", http.StatusMethodNotAllowed)
	}
}

// serveWebPairing makes a pairing link for a device on the network, and the code
// of it that a phone scans: {url, svg}. The body may name the address of this
// computer to use, one of those that GET /api/web lists.
func (s *Server) serveWebPairing(writer http.ResponseWriter, request *http.Request) {
	if !s.requireSession(writer, request) {
		return
	}
	if request.Method != http.MethodPost {
		http.Error(writer, "Method not allowed.", http.StatusMethodNotAllowed)
		return
	}
	if !s.requireSameOrigin(writer, request) {
		return
	}
	if s.control == nil {
		http.Error(writer, "This server cannot pair other devices.", http.StatusNotFound)
		return
	}
	var req struct {
		Host string `json:"host"`
	}
	// No body is no address; a body that is not JSON is a mistake.
	if err := json.NewDecoder(io.LimitReader(request.Body, 1<<10)).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		http.Error(writer, "Invalid request.", http.StatusBadRequest)
		return
	}
	link, err := s.control.RemoteLink(strings.TrimSpace(req.Host))
	switch {
	case errors.Is(err, ErrNoRemote):
		http.Error(writer, "Other devices are not allowed to connect. Turn that on first.", http.StatusConflict)
		return
	case errors.Is(err, ErrNoAddress):
		http.Error(writer, "This computer has no such address on a network.", http.StatusConflict)
		return
	case err != nil:
		http.Error(writer, "Cannot make a link right now.", http.StatusInternalServerError)
		return
	}
	code, err := QRSVG(link)
	if err != nil {
		http.Error(writer, "Cannot make a code right now.", http.StatusInternalServerError)
		return
	}
	writeJSON(writer, map[string]string{"url": link, "svg": code})
}

// serveQuit ends the application, for the paired device of whoever runs it
// without a window. The answer goes first: quitting ends the connection.
func (s *Server) serveQuit(writer http.ResponseWriter, request *http.Request) {
	if !s.requireSession(writer, request) {
		return
	}
	if request.Method != http.MethodPost {
		http.Error(writer, "Method not allowed.", http.StatusMethodNotAllowed)
		return
	}
	if !s.requireSameOrigin(writer, request) {
		return
	}
	if s.control == nil {
		http.Error(writer, "This server cannot end the application.", http.StatusNotFound)
		return
	}
	writer.WriteHeader(http.StatusAccepted)
	writeJSON(writer, map[string]bool{"quitting": true})
	if flusher, ok := writer.(http.Flusher); ok {
		flusher.Flush()
	}
	go func() {
		time.Sleep(quitDelay)
		s.control.Quit()
	}()
}

// quitDelay is how long the application waits after it has answered that it
// quits, so that the answer reaches the page.
const quitDelay = 300 * time.Millisecond
