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

// What the pictures of the overview show (see docs/en/dev/remote-protocol.md#scene).

package pair

import (
	"net/http"

	"github.com/version-fox/vfox-plus/mygo/state/scene"
)

// serveScene answers the scene of an environment (GET): the conveyor of the
// installations and the map of the environment, with what vfox says of it, which
// it waits for as the other routes do.
func (s *Server) serveScene(writer http.ResponseWriter, request *http.Request) {
	if !s.requireSession(writer, request) {
		return
	}
	if request.Method != http.MethodGet {
		http.Error(writer, "Method not allowed.", http.StatusMethodNotAllowed)
		return
	}
	model := s.modelOf(request)
	model.Vfox.EnsureChecked()
	if model.Vfox.Availability().Usable() {
		// The pictures are read again on every change that is told of, which a load
		// that fails is: see retryAfter.
		loads := []<-chan struct{}{model.Installed.EnsureLoadedUnlessFailed(retryAfter)}
		for _, ref := range model.Projects.List() {
			_, done := model.Projects.Ensure(ref.Path)
			loads = append(loads, done)
		}
		awaitLoad(allDone(loads))
	}
	writeJSON(writer, scene.Of(model, s.workspace.Tasks.Tasks()))
}
