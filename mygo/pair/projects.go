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

// The projects of an environment (see docs/en/dev/remote-protocol.md#projects).

package pair

import (
	"encoding/json"
	"net/http"
	"slices"

	"github.com/version-fox/vfox-plus/mygo/state"
)

// ProjectToolDTO is a version that a project asks for.
type ProjectToolDTO struct {
	Sdk      string `json:"sdk"`
	Required string `json:"required"`
	// Current is the version that vfox puts in effect in the project, left out when
	// it cannot.
	Current string `json:"current,omitempty"`
	// Plugin reports whether the plugin is added.
	Plugin bool `json:"plugin"`
	// Candidates are installed versions that the project could use instead of a
	// version that vfox cannot use.
	Candidates []string `json:"candidates,omitempty"`
}

// ProjectDTO is one project for the web interface.
type ProjectDTO struct {
	Path string `json:"path"`
	Name string `json:"name"`
	// Source is added, or container for the project of a development container.
	Source  string `json:"source"`
	Loading bool   `json:"loading"`
	Error   string `json:"error,omitempty"`
	// File reports whether it has a .vfox.toml.
	File  bool             `json:"file"`
	Tools []ProjectToolDTO `json:"tools"`
	// Missing counts the tools that vfox cannot put in effect.
	Missing int `json:"missing"`
}

// ProjectsDTO are the projects of an environment, with the folders that the
// computer suggests to add.
type ProjectsDTO struct {
	Projects    []ProjectDTO `json:"projects"`
	Suggestions []string     `json:"suggestions"`
}

// projectsDTO lists the projects of model, with what vfox says of each that
// answers in time. With fresh, it asks vfox again about every one, as their
// .vfox.toml files change by hand, too.
func projectsDTO(model *state.EnvModel, fresh bool) ProjectsDTO {
	model.Vfox.EnsureChecked()
	availability := model.Vfox.Availability()
	usable := availability.Usable()
	// While vfox is being probed, which another request may do, the projects are
	// being read; the events tell when it is.
	probing := availability == state.VfoxUnknown || availability == state.VfoxChecking
	refs := model.Projects.List()
	var resources []*state.AsyncResource[state.Project]
	var loads []<-chan struct{}
	if usable {
		for _, ref := range refs {
			var resource *state.AsyncResource[state.Project]
			var done <-chan struct{}
			if fresh {
				resource = model.Projects.Status(ref.Path)
				done = resource.Load()
			} else {
				resource, done = model.Projects.Ensure(ref.Path)
			}
			resources, loads = append(resources, resource), append(loads, done)
		}
		awaitLoad(allDone(loads))
	}
	dto := ProjectsDTO{Projects: []ProjectDTO{}, Suggestions: orEmpty(model.Projects.Suggestions())}
	for i, ref := range refs {
		one := ProjectDTO{Path: ref.Path, Name: ref.Name(), Source: string(ref.Source), Tools: []ProjectToolDTO{}}
		switch {
		case probing:
			one.Loading = true
		case !usable:
			one.Error = errText(model.Vfox.Error())
		default:
			project, _ := resources[i].Value()
			one.Loading, one.Error, one.File = resources[i].IsLoading(), errText(resources[i].Error()), project.File
			for _, tool := range project.Tools {
				one.Tools = append(one.Tools, ProjectToolDTO{
					Sdk: tool.Sdk, Required: tool.Required, Current: tool.Current, Plugin: tool.Plugin, Candidates: tool.Candidates,
				})
			}
			one.Missing = project.Missing()
		}
		dto.Projects = append(dto.Projects, one)
	}
	return dto
}

// allDone is closed once every one of channels is.
func allDone(channels []<-chan struct{}) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		for _, channel := range channels {
			<-channel
		}
		close(done)
	}()
	return done
}

// projectRequest names a project.
type projectRequest struct {
	Path string `json:"path"`
}

// serveProjects lists the projects (GET, with ?refresh=true asking vfox again),
// adds one that the computer suggests (POST) and forgets one that was added
// (DELETE ?path=). A browser cannot name another folder of the computer.
func (s *Server) serveProjects(writer http.ResponseWriter, request *http.Request) {
	if !s.requireSession(writer, request) {
		return
	}
	model := s.modelOf(request)
	switch request.Method {
	case http.MethodGet:
	case http.MethodPost:
		if !s.requireSameOrigin(writer, request) {
			return
		}
		var req projectRequest
		if err := json.NewDecoder(request.Body).Decode(&req); err != nil || req.Path == "" {
			http.Error(writer, "A project is required.", http.StatusBadRequest)
			return
		}
		folder, ok := listed(model, req.Path)
		if !ok {
			folder, ok = suggested(model, req.Path)
		}
		if !ok {
			http.Error(writer, "Only suggested projects can be added from the browser; add others in the desktop application.", http.StatusBadRequest)
			return
		}
		if _, err := model.Projects.Add(folder); err != nil {
			writeTaskError(writer, &userError{err.Error()})
			return
		}
	case http.MethodDelete:
		if !s.requireSameOrigin(writer, request) {
			return
		}
		folder, ok := listed(model, request.URL.Query().Get("path"))
		if !ok {
			http.Error(writer, "No such project.", http.StatusNotFound)
			return
		}
		model.Projects.Remove(folder)
	default:
		http.Error(writer, "Method not allowed.", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(writer, projectsDTO(model, request.Method == http.MethodGet && request.URL.Query().Get("refresh") == "true"))
}

// listed is the folder of the project of model that folder names, as the list
// holds it: what a request sends is only compared, and goes no further.
func listed(model *state.EnvModel, folder string) (string, bool) {
	refs := model.Projects.List()
	i := slices.IndexFunc(refs, func(ref state.ProjectRef) bool { return ref.Path == folder })
	if i < 0 {
		return "", false
	}
	return refs[i].Path, true
}

// suggested is the folder that the computer suggests to add and that folder
// names, as the computer holds it, like listed.
func suggested(model *state.EnvModel, folder string) (string, bool) {
	suggestions := model.Projects.Suggestions()
	i := slices.Index(suggestions, folder)
	if i < 0 {
		return "", false
	}
	return suggestions[i], true
}

// serveInstallProject queues the installation of the missing versions of a
// project, and answers the tasks.
func (s *Server) serveInstallProject(writer http.ResponseWriter, request *http.Request) {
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
	model := s.modelOf(request)
	var req projectRequest
	if err := json.NewDecoder(request.Body).Decode(&req); err != nil || req.Path == "" {
		http.Error(writer, "A project is required.", http.StatusBadRequest)
		return
	}
	model.Vfox.EnsureChecked()
	folder, ok := listed(model, req.Path)
	if !ok {
		http.Error(writer, "No such project.", http.StatusNotFound)
		return
	}
	if err := outdated(model); err != nil {
		writeTaskError(writer, err)
		return
	}
	queued, err := model.Projects.InstallMissing(folder)
	if err != nil && len(queued) == 0 {
		writeTaskError(writer, err)
		return
	}
	tasks := make([]TaskDTO, 0, len(queued))
	for _, task := range queued {
		tasks = append(tasks, taskDTO(task, 50))
	}
	writer.WriteHeader(http.StatusCreated)
	writeJSON(writer, tasks)
}
