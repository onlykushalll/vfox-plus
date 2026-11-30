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

// The shells of an environment (see docs/en/dev/remote-protocol.md#shells).
// Other devices see them, what activates vfox in each, and where to get those
// that the environment lacks; only the application activates vfox, on its own
// machine.

package pair

import (
	"net/http"

	"github.com/version-fox/vfox-plus/mygo/core/shells"
	"github.com/version-fox/vfox-plus/mygo/state"
)

// ShellsDTO are the shells of an environment, whether vfox is activated in each,
// and those that it lacks.
type ShellsDTO struct {
	// Vfox is the state of vfox there: the shells of another environment than the
	// machine of the application are looked for only while vfox answers.
	Vfox VfoxDTO `json:"vfox"`
	// Loading reports that they are looked for; the "shells" events tell when they
	// were.
	Loading bool `json:"loading"`
	// Loaded reports that Shells and Available hold what a look found.
	Loaded bool `json:"loaded"`
	// Error says why the latest look failed.
	Error  string         `json:"error,omitempty"`
	Shells []shells.Shell `json:"shells"`
	// Available are the shells that vfox works with and that the environment
	// lacks, with where to get them. A list of its own keeps them from clients
	// that know nothing of it.
	Available []shells.Offer `json:"available"`
}

// shellsDTO is what is known of the shells of model.
func shellsDTO(model *state.EnvModel) ShellsDTO {
	found, loaded := model.Shells.Value()
	return ShellsDTO{
		Vfox: vfoxDTO(model), Loading: model.Shells.IsLoading(), Loaded: loaded, Error: errText(model.Shells.Error()),
		Shells: orEmpty(found.Shells), Available: orEmpty(found.Available),
	}
}

// serveShells answers the shells of an environment (GET): what is known now,
// after having started to look, in the background, where nothing is, and with
// ?refresh=true again. It does not wait for the look, which runs the programs of
// the shells.
func (s *Server) serveShells(writer http.ResponseWriter, request *http.Request) {
	if !s.requireSession(writer, request) {
		return
	}
	if request.Method != http.MethodGet {
		http.Error(writer, "Method not allowed.", http.StatusMethodNotAllowed)
		return
	}
	model := s.modelOf(request)
	// The first look checks vfox, which never starts an environment; another
	// environment is connected to only while vfox answers there.
	model.Vfox.EnsureChecked()
	if model.Local() || model.Vfox.Availability().Usable() {
		if request.URL.Query().Get("refresh") == "true" {
			model.Shells.Load()
		} else {
			model.Shells.EnsureLoadedUnlessFailed(retryAfter)
		}
	}
	writeJSON(writer, shellsDTO(model))
}
