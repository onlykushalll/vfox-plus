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
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/version-fox/vfox-plus/mygo/state"
)

// Routes served by Server. The page of the interface is not one of them: the
// gateway serves it, and makes these calls, which are of the machine of the
// application:
//
//	/api/inventory            installed SDKs, registry plugins and vfox config
//	/api/sdks/<name>/info     plugin metadata
//	/api/sdks/<name>/versions installable versions
//	/api/sdks/<name>/aliases  version aliases
//	/api/doctor               health of vfox and the installed SDKs
//	/api/system               the SDKs that vfox did not install (GET)
//	/api/shells               the shells and where vfox is activated (GET)
//	/api/vfox/installer       install vfox: what would be installed (GET), install it (POST)
//	/api/projects             the projects (GET), add a suggested one (POST), forget one (DELETE)
//	/api/projects/install     install the missing versions of a project (POST)
//	/api/scene                the conveyor of the installations and the map
//	/api/theme                the colour scheme of the application, light and dark
//	/api/tasks                list tasks (GET) and start one (POST)
//	/api/tasks/finished       forget finished tasks (DELETE)
//	/api/tasks/<id>           one task with its log tail (GET)
//	/api/tasks/<id>/log       the retained full log of a failed task (GET)
//	/api/tasks/<id>/cancel    cancel a task (POST)
//	/api/tasks/<id>/retry     run a task again (POST)
//	/api/plugins              add a plugin from a URL or an upload (POST)
//	/api/settings             the GUI settings (GET and PUT)
//	/api/web                  how other devices connect, and the lightweight mode (GET and PUT)
//	/api/web/pairing          a pairing link and code for another device (POST)
//	/api/quit                 end the application (POST)
//	/api/events               server-sent events: task, inventory, vfox, projects, system,
//	                          shells, installer, environments and web
//	/api/environments         the environments that vfox runs in (GET)
//	/api/environments/refresh        look for them again (POST)
//	/api/environments/<id>/start     start one that does not run (POST)
//	/api/environments/<id>/...       inventory, sdks, doctor, tasks, plugins, projects,
//	                                 system, scene, settings and config of that environment
//
// requireSession rejects unpaired browsers. Every route of the API needs a paired
// session, except the pairing links. State-changing routes additionally refuse
// the cross-origin requests of browsers (see requireSameOrigin), so that a
// foreign page cannot drive a paired browser. Requests that no browser sent, like
// curl, are allowed through: the session cookie is the credential.
func (s *Server) requireSession(writer http.ResponseWriter, request *http.Request) bool {
	if !s.hasSession(request) {
		http.Error(writer, "Not paired. Open a pairing link first.", http.StatusUnauthorized)
		return false
	}
	return true
}

// requireSameOrigin rejects the cross-origin requests of browsers that change
// state, with the cross-origin protection of net/http: a request is refused when
// the browser says it comes from another site (Sec-Fetch-Site), or, from a
// browser that does not say, when the host of its Origin is not the one asked.
// Requests with neither header are not from a browser and pass.
func (s *Server) requireSameOrigin(writer http.ResponseWriter, request *http.Request) bool {
	if err := s.crossOrigin.Check(request); err != nil {
		http.Error(writer, "Cross-site requests are not allowed.", http.StatusForbidden)
		return false
	}
	return true
}

// writeJSON answers with value.
func writeJSON(writer http.ResponseWriter, value interface{}) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(writer).Encode(value)
}

// writeVfoxError answers with the message of a vfox failure.
func writeVfoxError(writer http.ResponseWriter, err error) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(http.StatusBadGateway)
	_ = json.NewEncoder(writer).Encode(map[string]string{"error": err.Error()})
}

// event is a change that the events tell: its kind, and the environment that it
// is of, empty for the machine of the application and for what concerns none.
type event struct{ kind, environment string }

// data is the data of the message of the event.
func (e event) data() []byte {
	if e.environment != "" {
		if data, err := json.Marshal(map[string]string{"environment": e.environment}); err == nil {
			return data
		}
	}
	return []byte("{}")
}

// serveEvents streams task, inventory, vfox, projects, system, environments and
// web changes to the web interface. Each message is `event: <kind>\ndata:
// {…}\n\n`; the data names the environment of an inventory, vfox, projects or
// system event of another one than the machine of the application, and the
// browser refetches what changed. A heartbeat comment keeps proxies from closing
// idle connections.
func (s *Server) serveEvents(writer http.ResponseWriter, request *http.Request) {
	if !s.requireSession(writer, request) {
		return
	}
	flusher, ok := writer.(http.Flusher)
	if !ok {
		http.Error(writer, "Streaming is not supported.", http.StatusInternalServerError)
		return
	}
	writer.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	writer.Header().Set("Cache-Control", "no-store")
	writer.Header().Set("Connection", "keep-alive")
	writer.Header().Set("X-Accel-Buffering", "no")

	changes := newChanges()
	defer changes.stop()
	s.listen(changes)
	var taskStops []state.Unsubscribe
	cleanupTasks := func() {
		for _, stop := range taskStops {
			stop()
		}
		taskStops = nil
	}
	defer cleanupTasks()
	watchTasks := func() {
		cleanupTasks()
		for _, task := range s.workspace.Tasks.Tasks() {
			taskStops = append(taskStops, task.AddListener(func() { changes.add(event{kind: "task"}) }))
		}
	}
	// Rebuild the per-task listeners whenever anything changed, so that new
	// tasks are watched and finished ones are released.
	watchTasks()

	send := func(e event) bool {
		_, err := fmt.Fprintf(writer, "event: %s\ndata: %s\n\n", e.kind, e.data())
		if err != nil {
			return false
		}
		flusher.Flush()
		return true
	}
	if !send(event{kind: "hello"}) {
		return
	}
	heartbeat := time.NewTicker(25 * time.Second)
	defer heartbeat.Stop()
	for {
		select {
		case <-request.Context().Done():
			return
		case <-changes.wake:
			// Bursts, like download progress lines, drain into one update each.
			for _, e := range changes.take() {
				if e.kind == "task" {
					watchTasks()
				}
				if !send(e) {
					return
				}
			}
		case <-heartbeat.C:
			if _, err := fmt.Fprintf(writer, ": ping\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

// listen records every change of the workspace and of its environments in
// changes.
func (s *Server) listen(changes *changes) {
	var mu sync.Mutex
	listened := map[*state.EnvModel]bool{}
	listenTo := func(model *state.EnvModel) {
		mu.Lock()
		defer mu.Unlock()
		if listened[model] {
			return
		}
		listened[model] = true
		environment := ""
		if !model.Local() {
			environment = model.ID()
		}
		inventory := func() { changes.add(event{"inventory", environment}) }
		changes.stopWith(
			model.Installed.AddListener(inventory),
			model.Registry.AddListener(inventory),
			model.VfoxConfig.AddListener(inventory),
			model.Vfox.AddListener(func() { changes.add(event{"vfox", environment}) }),
			model.Projects.AddListener(func() { changes.add(event{"projects", environment}) }),
			model.System.AddListener(func() { changes.add(event{"system", environment}) }),
			model.Shells.AddListener(func() { changes.add(event{"shells", environment}) }),
			model.Installer.AddListener(func() { changes.add(event{"installer", environment}) }),
		)
	}
	changes.stopWith(
		s.workspace.OnModel(listenTo),
		s.workspace.AddListener(func() { changes.add(event{kind: "environments"}) }),
		s.workspace.Tasks.AddListener(func() { changes.add(event{kind: "task"}) }),
	)
	for _, model := range s.workspace.Models() {
		listenTo(model)
	}
	if s.control != nil {
		changes.stopWith(s.control.AddListener(func() { changes.add(event{kind: "web"}) }))
	}
}

// changes are the events that wait to be sent to one stream: listeners record
// what changed and wake the stream, which may be busy, so that none is lost.
type changes struct {
	wake chan struct{}

	mu      sync.Mutex
	pending map[event]bool
	stops   []state.Unsubscribe
}

func newChanges() *changes {
	return &changes{wake: make(chan struct{}, 1), pending: map[event]bool{}}
}

func (c *changes) add(e event) {
	c.mu.Lock()
	c.pending[e] = true
	c.mu.Unlock()
	select {
	case c.wake <- struct{}{}:
	default:
	}
}

// take returns the changes since the last take, each once, in a stable order.
func (c *changes) take() []event {
	c.mu.Lock()
	pending := c.pending
	c.pending = map[event]bool{}
	c.mu.Unlock()
	return slices.SortedFunc(maps.Keys(pending), func(a, b event) int {
		return cmp.Or(strings.Compare(a.kind, b.kind), strings.Compare(a.environment, b.environment))
	})
}

// stopWith keeps stops to be called when the stream ends.
func (c *changes) stopWith(stops ...state.Unsubscribe) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stops = append(c.stops, stops...)
}

func (c *changes) stop() {
	c.mu.Lock()
	stops := c.stops
	c.stops = nil
	c.mu.Unlock()
	for _, stop := range stops {
		stop()
	}
}
