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

// The environments that vfox runs in, and the routes of each (see
// docs/en/dev/remote-protocol.md#environments).

package pair

import (
	"context"
	"errors"
	"net/http"

	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/state"
)

// EnvironmentDTO is one environment for the web interface.
type EnvironmentDTO struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Name    string `json:"name"`
	Detail  string `json:"detail,omitempty"`
	Project string `json:"project,omitempty"`
	Running bool   `json:"running"`
	// Starting reports that it is being started, or an SSH host connected to.
	Starting bool `json:"starting,omitempty"`
	// Vfox is the state of vfox there, once something asked for it.
	Vfox *VfoxDTO `json:"vfox,omitempty"`
	// Failure is why an SSH host cannot be reached: why the latest connection to
	// it failed, or why vfox could not be checked there since.
	Failure *SSHFailureDTO `json:"failure,omitempty"`
}

// SSHFailureDTO is why the computer cannot reach an SSH host.
type SSHFailureDTO struct {
	// Reason is an env.SSHFailure.
	Reason string `json:"reason"`
	// Command connects to the host in a terminal of the computer.
	Command string `json:"command,omitempty"`
	// Message is what ssh, or the computer, said.
	Message string `json:"message,omitempty"`
}

// EnvironmentsDTO are the environments, the machine of the application first.
type EnvironmentsDTO struct {
	Environments []EnvironmentDTO `json:"environments"`
	// Discovering reports that they are being looked for.
	Discovering bool `json:"discovering"`
}

func (s *Server) environmentsDTO() EnvironmentsDTO {
	models := map[string]*state.EnvModel{}
	for _, model := range s.workspace.Models() {
		models[model.ID()] = model
	}
	dto := EnvironmentsDTO{Environments: []EnvironmentDTO{}, Discovering: s.workspace.Discovering()}
	for _, info := range s.workspace.Environments() {
		one := EnvironmentDTO{
			ID: info.ID, Kind: string(info.Kind), Name: info.Name, Detail: info.Detail, Project: info.Project, Running: info.Running,
		}
		if model, ok := models[info.ID]; ok {
			one.Starting = model.Starting()
			if model.Vfox.Availability() != state.VfoxUnknown {
				vfox := vfoxDTO(model)
				one.Vfox = &vfox
			}
			if info.Kind == env.KindSSH {
				one.Failure = sshFailureDTO(info, model)
			}
		}
		dto.Environments = append(dto.Environments, one)
	}
	return dto
}

// sshFailureDTO is why the SSH host of info cannot be reached, or nil: the
// failure of the latest connection while it is not connected, and of the latest
// check of vfox while it is.
func sshFailureDTO(info env.Info, model *state.EnvModel) *SSHFailureDTO {
	var err error
	switch {
	case !info.Running:
		err = model.StartFailure()
	case model.Vfox.Availability() == state.VfoxBroken:
		err = model.Vfox.Error()
		// A host whose vfox fails is reached.
		if !errors.As(err, new(*env.SSHError)) {
			return nil
		}
	}
	if err == nil {
		return nil
	}
	var failure *env.SSHError
	if errors.As(err, &failure) {
		return &SSHFailureDTO{Reason: string(failure.Failure), Command: failure.Command, Message: failure.Message}
	}
	return &SSHFailureDTO{Reason: string(env.SSHFailed), Message: err.Error()}
}

// modelKey is the key of the model of the environment of a request.
type modelKey struct{}

// modelOf is the model of the environment of a request: that of its route, or the
// machine of the application.
func (s *Server) modelOf(request *http.Request) *state.EnvModel {
	if model, ok := request.Context().Value(modelKey{}).(*state.EnvModel); ok {
		return model
	}
	return s.workspace.Local
}

// scoped reports whether a request came by the route of an environment.
func scoped(request *http.Request) bool {
	_, ok := request.Context().Value(modelKey{}).(*state.EnvModel)
	return ok
}

// routeEnvironments adds the routes of the environments to mux.
func (s *Server) routeEnvironments(mux *http.ServeMux) {
	// The routes that each environment has, as /api/... without the prefix.
	environment := http.NewServeMux()
	environment.HandleFunc("/api/inventory", s.serveInventory)
	environment.HandleFunc("/api/sdks/", s.serveSdks)
	environment.HandleFunc("/api/doctor", s.serveDoctor)
	environment.HandleFunc("/api/tasks", s.serveTasks)
	environment.HandleFunc("/api/tasks/", s.serveTask)
	environment.HandleFunc("/api/plugins", s.servePlugins)
	environment.HandleFunc("/api/settings", s.serveSettings)
	environment.HandleFunc("/api/config", s.serveConfig)
	environment.HandleFunc("/api/projects", s.serveProjects)
	environment.HandleFunc("/api/projects/install", s.serveInstallProject)
	environment.HandleFunc("/api/scene", s.serveScene)
	environment.HandleFunc("/api/system", s.serveSystem)
	environment.HandleFunc("/api/shells", s.serveShells)
	environment.HandleFunc("/api/vfox/installer", s.serveInstaller)
	mux.HandleFunc("/api/environments", s.serveEnvironments)
	mux.HandleFunc("/api/environments/refresh", s.serveDiscover)
	mux.HandleFunc("/api/environments/{environment}/start", s.serveStartEnvironment)
	mux.HandleFunc("/api/environments/{environment}/{rest...}", func(writer http.ResponseWriter, request *http.Request) {
		if !s.requireSession(writer, request) {
			return
		}
		model, ok := s.workspace.Model(request.PathValue("environment"))
		if !ok {
			http.Error(writer, "No such environment.", http.StatusNotFound)
			return
		}
		inner := request.Clone(context.WithValue(request.Context(), modelKey{}, model))
		inner.URL.Path, inner.URL.RawPath = "/api/"+request.PathValue("rest"), ""
		environment.ServeHTTP(writer, inner)
	})
}

// serveEnvironments lists the environments.
func (s *Server) serveEnvironments(writer http.ResponseWriter, request *http.Request) {
	if !s.requireSession(writer, request) {
		return
	}
	if request.Method != http.MethodGet {
		http.Error(writer, "Method not allowed.", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(writer, s.environmentsDTO())
}

// serveDiscover looks for the environments again, and lists them.
func (s *Server) serveDiscover(writer http.ResponseWriter, request *http.Request) {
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
	if !awaitLoad(s.workspace.Discover()) {
		http.Error(writer, "Looking for environments timed out.", http.StatusGatewayTimeout)
		return
	}
	// Another device looks again to see what was repaired, such as a vfox that was installed meanwhile: the discovery
	// checks the vfox of another environment that did not work, and this checks that of the computer.
	local := s.workspace.Local
	if availability := local.Vfox.Availability(); availability == state.VfoxNotFound || availability == state.VfoxBroken {
		go local.Vfox.Apply(local.Preference())
	}
	writeJSON(writer, s.environmentsDTO())
}

// serveStartEnvironment starts an environment that does not run, and lists the
// environments.
func (s *Server) serveStartEnvironment(writer http.ResponseWriter, request *http.Request) {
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
	id := request.PathValue("environment")
	if _, ok := s.workspace.Model(id); !ok || id == env.LocalID {
		http.Error(writer, "No such environment.", http.StatusNotFound)
		return
	}
	select {
	case err := <-s.workspace.StartEnvironment(id):
		if err != nil {
			writeVfoxError(writer, err)
			return
		}
		writeJSON(writer, s.environmentsDTO())
	case <-request.Context().Done():
	}
}
