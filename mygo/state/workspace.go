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

package state

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"path/filepath"
	"slices"
	"sync"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/installs"
	"github.com/version-fox/vfox-plus/mygo/core/profile"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/core/shells"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
)

// WorkspaceOptions describes what a Workspace is made of.
type WorkspaceOptions struct {
	// Runner spawns vfox.
	Runner core.ProcessRunner
	// SettingsStore persists the settings.
	SettingsStore settings.SettingsStore
	// Environment is the environment of the application.
	Environment map[string]string
	// OS is the operating system of the machine of the application, as
	// runtime.GOOS names it; empty takes the one of the application.
	OS string
	// Locator finds vfox on the machine of the application; nil uses a locator
	// that searches `PATH` and the usual places.
	Locator *vfox.VfoxLocator
	// TaskLockPath, when set, is held by every task while its process runs,
	// so that processes on the same machine serialize vfox mutations. The tasks
	// of other environments hold files next to it.
	TaskLockPath string
	// TaskLogDir, when set, spills the full log of every task to per-task
	// files while it runs. Successful and cancelled tasks delete theirs when
	// they finish; failed tasks keep theirs, pruned to the newest files.
	TaskLogDir string
	// Profiles is what the application knows about particular plugins: with the
	// profiles that it ships (see core/profile/builtin), for the platform of the
	// machine of the application. Nil knows only what the other sources say.
	Profiles *profile.Registry
	// ProfilesDir, when set, holds the profiles of the user, which count before
	// every other (see profile.LoadUserProfiles).
	ProfilesDir string
	// Catalog, when set, is the online directory of profiles, which the
	// workspace refreshes at most once a day.
	Catalog *profile.Catalog
	// Discover lists the environments besides the machine of the application,
	// without changing any (see env.Discover); nil lists none.
	Discover func(context.Context) ([]env.Environment, []error)
	// SSH makes the environment of an SSH host of the settings, without
	// connecting to it (see env.NewSSHHost); nil lists none.
	SSH func(settings.SSHHost) env.Environment
	// FindCommands, when set, stands for the search of the commands on the PATH of
	// an environment, by its ID, for the plugins that could be added (see
	// EnvModel.System) and the package managers that installing vfox names (see
	// VfoxInstaller): nil searches the PATH. Tests and the end-to-end build set
	// it, so that what they show does not depend on the machine that runs them.
	FindCommands func(environment string, names []string) ([]vfox.CommandPath, error)
	// FindInstalls, when set, stands for looking for the SDKs of an environment
	// besides those of vfox, by its ID, in the places that the profiles name for
	// each plugin (see EnvModel.System): nil looks there. Tests and the end-to-end
	// build set it too.
	FindInstalls func(environment string, rules map[string][]profile.InstallRule) (installs.Machine, []installs.Install, error)
	// VfoxReleases is the address of the latest release of vfox that installing
	// it reads (see VfoxInstaller), vfoxinstall.LatestAPI when empty, and
	// HTTPClient fetches it and its files, http.DefaultClient when nil.
	VfoxReleases string
	HTTPClient   *http.Client
	// Shells, when set, stands for finding the shells of an environment, by its
	// ID, and activating vfox in them (see EnvModel.Shells): nil asks the machine
	// (package core/shells). Tests and the end-to-end build set it too.
	Shells func(environment string) shells.Finder
}

// Workspace is the state of the application: the settings, the tasks, and a
// model of each environment that vfox runs in — the machine of the application,
// and the others that discovery lists. Its listeners are told when the list of
// environments changes.
type Workspace struct {
	Notifier
	// Settings holds the application preferences.
	Settings *SettingsController
	// Tasks runs state-changing operations, one at a time in each environment.
	Tasks *TaskQueue
	// Local is the model of the machine of the application.
	Local *EnvModel

	options  WorkspaceOptions
	profiles *profile.Registry
	catalog  *profile.Catalog
	// context ends when the workspace is disposed, with the work in the
	// background.
	context context.Context
	cancel  context.CancelFunc
	created Emitter[*EnvModel]

	mu sync.Mutex
	// catalogDue is when the online directory is looked at again.
	catalogDue time.Time
	// found are the environments of the last discovery, hosts those of the SSH
	// hosts of the settings, and environments both, in the order that they are
	// listed.
	found        []env.Environment
	hosts        []sshHost
	environments []env.Environment
	// models are those of the environments that were asked for.
	models map[string]*EnvModel
	// started are the distributions of WSL that the user started, by ID (see
	// startedDistribution).
	started map[string]bool
	// discovering closes when the discovery that runs ends; nil while none runs.
	discovering chan struct{}
	discovered  bool
}

// NewWorkspace creates the state of the application.
func NewWorkspace(options WorkspaceOptions) *Workspace {
	profiles := options.Profiles
	if profiles == nil {
		profiles = profile.NewRegistry(profile.CurrentPlatform(), nil)
	}
	if options.ProfilesDir != "" {
		documents, problems := profile.LoadUserProfiles(options.ProfilesDir)
		logProfileProblems(problems)
		profiles.SetUser(documents)
	}
	if options.Catalog != nil {
		documents, problems := options.Catalog.Load()
		logProfileProblems(problems)
		profiles.SetCatalog(documents)
	}
	w := &Workspace{
		options: options, profiles: profiles, catalog: options.Catalog, models: map[string]*EnvModel{}, started: map[string]bool{},
		Settings: NewSettingsController(options.SettingsStore),
	}
	w.context, w.cancel = context.WithCancel(context.Background())
	cli := newLocalClient(options)
	w.Tasks = NewTaskQueue(cli, 0, 0)
	w.Tasks.LockPath = options.TaskLockPath
	w.Tasks.TaskLogDir = options.TaskLogDir
	w.Local = newLocalModel(w, cli)
	w.Settings.AddListener(w.syncHosts)
	return w
}

// ForgetProfiles lets go of the profiles of the application that were read,
// which are read again when asked for (see profile.Registry.Forget).
func (w *Workspace) ForgetProfiles() { w.profiles.Forget() }

// Start loads the settings and points the vfox client of the machine of the
// application at them, without probing vfox: the first page that needs vfox
// triggers the probe through Vfox.EnsureChecked, and every settings change that
// affects vfox re-probes it at once. It also looks for the other environments and
// at the online directory of profiles, in the background. It does not block.
func (w *Workspace) Start() {
	w.Settings.Load()
	w.Local.configure()
	w.refreshCatalog()
	w.Discover()
}

// Environments lists the environments that vfox runs in: the machine of the
// application first, then those that the last discovery found.
func (w *Workspace) Environments() []env.Info {
	w.mu.Lock()
	defer w.mu.Unlock()
	list := []env.Info{w.Local.Info()}
	for _, e := range w.environments {
		list = append(list, e.Info())
	}
	return list
}

// Model returns the model of the environment of id, which it makes the first time
// that it is asked for one. The model of an environment that discovery no longer
// lists stays, with its tasks.
func (w *Workspace) Model(id string) (*EnvModel, bool) {
	if id == env.LocalID {
		return w.Local, true
	}
	w.mu.Lock()
	if model, ok := w.models[id]; ok {
		w.mu.Unlock()
		return model, true
	}
	index := slices.IndexFunc(w.environments, func(e env.Environment) bool { return e.Info().ID == id })
	if index < 0 || w.context.Err() != nil {
		w.mu.Unlock()
		return nil, false
	}
	model := newRemoteModel(w, w.environments[index])
	w.models[id] = model
	w.mu.Unlock()
	w.created.Emit(model)
	return model, true
}

// Models returns the models that exist: that of the machine of the application,
// then those of the environments that were asked for.
func (w *Workspace) Models() []*EnvModel {
	w.mu.Lock()
	defer w.mu.Unlock()
	models := []*EnvModel{w.Local}
	for _, e := range w.environments {
		if model, ok := w.models[e.Info().ID]; ok {
			models = append(models, model)
		}
	}
	return models
}

// OnModel calls listener with every model that is made from now on, until the
// returned function is called.
func (w *Workspace) OnModel(listener func(*EnvModel)) Unsubscribe { return w.created.Listen(listener) }

// Discovering reports whether the environments are being looked for.
func (w *Workspace) Discovering() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.discovering != nil
}

// Discover looks for the environments again, in the background, unless it is
// already looking; the result closes when it has looked.
func (w *Workspace) Discover() <-chan struct{} {
	w.mu.Lock()
	if w.discovering != nil || w.options.Discover == nil || w.context.Err() != nil {
		done := w.discovering
		w.mu.Unlock()
		if done == nil {
			done = make(chan struct{})
			close(done)
		}
		return done
	}
	done := make(chan struct{})
	w.discovering = done
	w.mu.Unlock()
	w.NotifyListeners()
	go func() {
		environments, failures := w.options.Discover(w.context)
		for _, failure := range failures {
			log.Printf("looking for environments: %v", failure)
		}
		w.mu.Lock()
		for i, e := range environments {
			if w.started[e.Info().ID] {
				env.Keep(e)
				environments[i] = startedDistribution{e}
			}
		}
		before := distributions(w.environments)
		w.found, w.discovering, w.discovered = environments, nil, true
		w.listLocked()
		// The shells of Windows list the distributions of WSL.
		changed := !slices.Equal(before, distributions(environments))
		updates := map[*EnvModel]env.Environment{}
		for _, e := range w.environments {
			if model, ok := w.models[e.Info().ID]; ok {
				updates[model] = e
			}
		}
		w.mu.Unlock()
		for model, e := range updates {
			model.update(e)
		}
		if changed {
			w.Local.RefreshShells()
		}
		close(done)
		w.NotifyListeners()
	}()
	return done
}

// sshHost is an SSH host of the settings, with its environment.
type sshHost struct {
	spec  settings.SSHHost
	place env.Environment
}

// listLocked lists the environments: those that discovery found, and then the
// SSH hosts, in the order that the user added them. The caller holds w.mu.
func (w *Workspace) listLocked() {
	w.environments = slices.Clip(slices.Clone(w.found))
	for _, h := range w.hosts {
		w.environments = append(w.environments, h.place)
	}
}

// syncHosts lists the SSH hosts of the settings among the environments, once they
// change: a host stays connected while only its name changes, and one that was
// removed, or whose machine changed, is forgotten (see env.Forget).
func (w *Workspace) syncHosts() {
	if w.options.SSH == nil {
		return
	}
	specs := w.Settings.Settings().SSHHosts
	w.mu.Lock()
	if w.context.Err() != nil || slices.EqualFunc(w.hosts, specs, func(h sshHost, spec settings.SSHHost) bool { return h.spec == spec }) {
		w.mu.Unlock()
		return
	}
	previous := map[string]sshHost{}
	for _, h := range w.hosts {
		previous[h.spec.ID] = h
	}
	var hosts []sshHost
	var forgotten []env.Environment
	updates := map[*EnvModel]env.Environment{}
	for _, spec := range specs {
		before, existed := previous[spec.ID]
		delete(previous, spec.ID)
		if existed && before.spec == spec {
			hosts = append(hosts, before)
			continue
		}
		place := w.options.SSH(spec)
		switch {
		case !existed:
		case before.spec.SameMachine(spec):
			env.Take(place, before.place)
			if before.place.Info().Running {
				env.Keep(place)
			}
		default:
			forgotten = append(forgotten, before.place)
		}
		hosts = append(hosts, sshHost{spec: spec, place: place})
		if model, ok := w.models[spec.ID]; ok {
			updates[model] = place
		}
	}
	for id, removed := range previous {
		forgotten = append(forgotten, removed.place)
		if model, ok := w.models[id]; ok {
			updates[model] = removed.place
		}
	}
	w.hosts = hosts
	w.listLocked()
	w.mu.Unlock()
	for _, place := range forgotten {
		env.Forget(place)
	}
	for model, place := range updates {
		model.update(place)
	}
	w.NotifyListeners()
}

// distributions are the IDs of the distributions of WSL among environments.
func distributions(environments []env.Environment) []string {
	var found []string
	for _, e := range environments {
		if info := e.Info(); info.Kind == env.KindWSL {
			found = append(found, info.ID)
		}
	}
	return found
}

// StartEnvironment starts the environment of id, on the request of the user, or
// connects to the SSH host of id, and checks vfox in it, looking for the
// environments again where the start changes what discovery says. A distribution
// of WSL stays started (see startedDistribution), and a host connected. The result
// is why the environment could not be started, which the model keeps (see
// StartFailure), or nil once it runs.
func (w *Workspace) StartEnvironment(id string) <-chan error {
	result := make(chan error, 1)
	model, ok := w.Model(id)
	if !ok || model.environment() == nil {
		result <- errors.New("there is no such environment to start")
		return result
	}
	model.setStarting(true)
	go func() {
		place := model.environment()
		err := place.Start(w.context)
		switch info := place.Info(); {
		case err != nil:
		case info.Kind == env.KindSSH:
			// A host knows whether it is connected: no discovery has to look. One
			// that was renamed meanwhile is connected too.
			current := model.environment()
			if current.Info().Instance == info.Instance {
				env.Keep(current)
			}
			model.update(current)
			w.NotifyListeners()
		default:
			if info.Kind == env.KindWSL {
				env.Keep(place)
				w.mu.Lock()
				w.started[info.ID] = true
				w.mu.Unlock()
			}
			// A discovery that runs may have looked before the environment ran.
			<-w.Discover()
			<-w.Discover()
		}
		model.finishStart(err)
		if err == nil {
			model.Vfox.Check()
		}
		result <- err
	}()
	return result
}

// startedDistribution is a distribution of WSL that the user started. WSL stops
// one by itself once nothing has run in it for a while (15 seconds, the
// instanceIdleTimeout of .wslconfig), and a command in it starts it again: it
// counts as running, and a connection starts it again, until the application
// ends.
type startedDistribution struct{ env.Environment }

// Info implements env.Environment.
func (s startedDistribution) Info() env.Info {
	info := s.Environment.Info()
	info.Running = true
	return info
}

// Connect implements env.Environment.
func (s startedDistribution) Connect(ctx context.Context) (*env.Connection, error) {
	env.Keep(s.Environment)
	connection, err := s.Environment.Connect(ctx)
	if !errors.Is(err, env.ErrNotRunning) {
		return connection, err
	}
	if err := s.Start(ctx); err != nil {
		return nil, err
	}
	return s.Environment.Connect(ctx)
}

// RememberedSearch returns what the user chose to list for the plugin, the value
// of a choice of its profile, and empty when they did not choose. It implements
// SearchMemory.
func (w *Workspace) RememberedSearch(plugin string) string {
	return w.Settings.Settings().Searches[plugin]
}

// RememberSearch keeps what the user chose to list for the plugin in the
// settings, and forgets the choice for an empty value. It implements
// SearchMemory.
func (w *Workspace) RememberSearch(plugin, value string) {
	w.Settings.Update(func(current settings.AppSettings) settings.AppSettings {
		if value == "" {
			delete(current.Searches, plugin)
			return current
		}
		if current.Searches == nil {
			current.Searches = map[string]string{}
		}
		current.Searches[plugin] = value
		return current
	})
}

// lockPath is the cross-process lock of the tasks of an environment, next to that
// of the machine of the application.
func (w *Workspace) lockPath(id string) string {
	if w.options.TaskLockPath == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(id))
	return filepath.Join(filepath.Dir(w.options.TaskLockPath), "tasks-"+hex.EncodeToString(sum[:6])+".lock")
}

// catalogAge is how long the cache of the online directory of profiles counts
// as fresh, and catalogRetry how long a fetch that failed waits.
const (
	catalogAge   = 24 * time.Hour
	catalogRetry = time.Hour
)

// refreshCatalog fetches the online directory of profiles in the background,
// through the mirror of the settings, when its cache is older than a day.
func (w *Workspace) refreshCatalog() {
	if w.catalog == nil {
		return
	}
	now := time.Now()
	w.mu.Lock()
	defer w.mu.Unlock()
	if now.Before(w.catalogDue) || w.context.Err() != nil {
		return
	}
	w.catalogDue = now.Add(catalogAge)
	go func() {
		if w.catalog.Fresh(catalogAge, now) {
			return
		}
		ctx, cancel := context.WithTimeout(w.context, time.Minute)
		defer cancel()
		changed, err := w.catalog.Refresh(ctx, w.Settings.Settings().UpdateMirror)
		if err != nil {
			log.Printf("refreshing the online profiles: %v", err)
			w.mu.Lock()
			w.catalogDue = time.Now().Add(catalogRetry)
			w.mu.Unlock()
			return
		}
		if changed {
			documents, problems := w.catalog.Load()
			logProfileProblems(problems)
			w.profiles.SetCatalog(documents)
		}
	}()
}

// logProfileProblems writes down what of the profiles cannot be read.
func logProfileProblems(problems []profile.Problem) {
	for _, problem := range problems {
		if !problem.Warning {
			log.Printf("a plugin profile: %s", problem)
		}
	}
}

// Quit ends what the application has running in the environments, as it quits:
// first the tasks, whose commands are ended over the connections that the
// application holds, and then the connections.
func (w *Workspace) Quit() {
	w.Tasks.Dispose()
	w.releaseConnections()
}

// releaseConnections ends the connections that the application holds to the
// environments, such as those that the commands of SSH hosts share (see
// env.Release).
func (w *Workspace) releaseConnections() {
	w.mu.Lock()
	hosts := slices.Clone(w.hosts)
	w.mu.Unlock()
	for _, h := range hosts {
		env.Release(h.place)
	}
}

// Dispose releases every resource.
func (w *Workspace) Dispose() {
	w.cancel()
	// The queue runs the finalizers of the tasks that never finished, which
	// deletes the private copies of the plugin files they own.
	w.Quit()
	w.mu.Lock()
	models := []*EnvModel{w.Local}
	for _, model := range w.models {
		models = append(models, model)
	}
	w.mu.Unlock()
	for _, model := range models {
		model.dispose()
	}
	w.created.Close()
	w.Settings.Dispose()
	w.Notifier.Dispose()
}
