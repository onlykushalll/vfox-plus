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

package screens

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
)

const (
	envBox    = "container:0123456789ab"
	envUbuntu = "wsl:Ubuntu"
)

// serveEnvironments lists the environments of the computer, which an older one does
// not have.
func (fd *pairDesktop) serveEnvironments(w http.ResponseWriter, _ *http.Request) {
	fd.mu.Lock()
	defer fd.mu.Unlock()
	if fd.environments == nil {
		http.Error(w, "404 page not found", http.StatusNotFound)
		return
	}
	pairWriteEnvironments(w, fd.environments)
}

// serveEnvironment answers the routes of an environment: its start, its inventory
// and its doctor.
func (fd *pairDesktop) serveEnvironment(w http.ResponseWriter, r *http.Request) {
	if fd.holdStart != nil && strings.HasSuffix(r.URL.Path, "/start") {
		select {
		case <-fd.holdStart:
		case <-r.Context().Done():
			return
		}
	}
	fd.mu.Lock()
	defer fd.mu.Unlock()
	id, rest, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/api/environments/"), "/")
	if id == "refresh" && r.Method == http.MethodPost {
		if fd.refreshed != nil {
			fd.refreshed()
		}
		pairWriteEnvironments(w, fd.environments)
		return
	}
	switch rest {
	case "start":
		fd.starts = append(fd.starts, id)
		refusal, refused := fd.unreached[id]
		for i := range fd.environments {
			if fd.environments[i].ID != id {
				continue
			}
			if refused {
				fd.environments[i].Failure = &refusal
			} else {
				fd.environments[i].Running, fd.environments[i].Failure = true, nil
			}
		}
		if refused {
			// As the computer answers a connection that failed.
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": refusal.Message})
			return
		}
		fd.inventories[id] = envInventory("1.1.0", "ready", "deno")
		pairWriteEnvironments(w, fd.environments)
	case "inventory":
		pairWriteJSON(w, fd.inventories[id])
	case "doctor":
		fd.probeLocked(r.URL.Path)
		pairWriteJSON(w, `{"ok":true,"findings":[]}`)
	case "vfox/installer":
		fd.serveInstallerLocked(w, r, id)
	case "settings":
		pairWriteJSON(w, `{"vfoxExecutable":"/opt/vfox","extraEnvironment":{},"language":"system","updateMirror":""}`)
	default:
		http.NotFound(w, r)
	}
}

func pairWriteEnvironments(w http.ResponseWriter, environments []remote.Environment) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(remote.Environments{Environments: environments})
}

// envInventory is the inventory of an environment whose vfox is version and
// availability, with sdk in use.
func envInventory(version, availability, sdk string) string {
	installed := "[]"
	if sdk != "" {
		installed = `[{"Name":"` + sdk + `","Versions":["1.0.0"],"Current":"1.0.0","HasCurrent":true}]`
	}
	return `{"vfox":{"availability":"` + availability + `","version":"` + version + `"},` +
		`"installed":{"loading":false,"value":` + installed + `},` +
		`"registry":{"loading":false,"value":[]},"config":{"loading":false,"value":[]},"complete":true}`
}

// withEnvironments gives the computer a stopped container and a distribution with a
// vfox that is too old.
func (fd *pairDesktop) withEnvironments() *pairDesktop {
	fd.environments = []remote.Environment{
		{ID: remote.LocalEnvironment, Kind: remote.EnvironmentLocal, Running: true},
		{ID: envBox, Kind: remote.EnvironmentContainer, Name: "web", Detail: "debian:13"},
		{ID: envUbuntu, Kind: remote.EnvironmentWSL, Name: "Ubuntu", Running: true},
	}
	fd.inventories = map[string]string{
		envBox:    envInventory("", "stopped", ""),
		envUbuntu: envInventory("1.0.13", "outdated", "rust"),
	}
	return fd
}

func (fd *pairDesktop) started() []string {
	fd.mu.Lock()
	defer fd.mu.Unlock()
	return slices.Clone(fd.starts)
}

// envClick clicks the element named name, once it is on the screen.
func envClick(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	pairWaitUntil(t, tt, "a click on "+name, func() bool { return tt.Click(name) == nil })
	tt.Frame()
}

// A computer with only itself has no strip: nothing of the tabs changes.
func TestAComputerWithOnlyItselfHasNoStrip(t *testing.T) {
	fd := newPairDesktop(t)
	fd.environments = []remote.Environment{{ID: remote.LocalEnvironment, Kind: remote.EnvironmentLocal, Running: true}}
	tt := overviewPaired(t, fd)
	pairWaitFor(t, tt, "vfox 0.6.0")
	settle(tt)
	if this := i18n.TextIn(i18n.English, "envThisComputer"); hasText(tt, this) {
		t.Errorf("the strip names %q; the frame shows %q", this, tt.Texts())
	}
}

// The strip names the chosen environment and opens the choice of another one, whose
// vfox the tabs then show: a distribution with a vfox that is too old is read only.
func TestTheStripSwitchesTheEnvironment(t *testing.T) {
	fd := newPairDesktop(t).withEnvironments()
	tt := overviewPaired(t, fd)
	pairWaitFor(t, tt, "This computer")
	pairWaitFor(t, tt, "go")
	pairSavePicture(t, tt, "environment-strip")
	envClick(t, tt, i18n.TextIn(i18n.English, "envSwitch"))
	for _, text := range []string{"Environments", "web", "Development container · debian:13", "Ubuntu", "WSL distribution", "Not running", "Start"} {
		pairWaitFor(t, tt, text)
	}
	pairSavePicture(t, tt, "environment-picker")
	envClick(t, tt, "Ubuntu")
	pairWaitFor(t, tt, "vfox 1.0.13 is older than 1.1.0: read only")
	pairWaitFor(t, tt, "rust")
	// The dialog and the computer's view leave with a transition.
	settle(tt)
	if hasText(tt, "go") || hasText(tt, "Environments") {
		t.Errorf("the computer or the dialog stays; the frame shows %q", tt.Texts())
	}
	pairSavePicture(t, tt, "environment-outdated")
}

// A chosen environment that the computer finds no longer gives way to the computer,
// and a message says so.
func TestAChosenEnvironmentThatIsGoneGivesWayToTheComputer(t *testing.T) {
	fd := newPairDesktop(t).withEnvironments()
	root := pairSavedRoot(t, fd.server.URL, fd.certificate, true)
	pairStartService(t, root)
	tt := ui.NewTester(root.View, 480, 900)
	pairWaitFor(t, tt, "go")
	envClick(t, tt, i18n.TextIn(i18n.English, "envSwitch"))
	envClick(t, tt, "Ubuntu")
	pairWaitFor(t, tt, "rust")
	root.App().SelectTab(app.TabToolchain)
	root.App().Push(app.Page{Kind: app.PageSDK, Name: "rust"})
	settle(tt)
	fd.mu.Lock()
	fd.environments = []remote.Environment{{ID: remote.LocalEnvironment, Kind: remote.EnvironmentLocal, Running: true}}
	fd.mu.Unlock()
	root.Service().Refresh()
	pairWaitFor(t, tt, i18n.TextIn(i18n.English, "envGone"))
	if selected := root.Service().Selected(); selected != remote.LocalEnvironment {
		t.Errorf("the phone shows %q", selected)
	}
	if pages := root.App().Pages(); len(pages) != 0 || root.App().Tab() != app.TabToolchain {
		t.Errorf("the pages of the environment that is gone stay: %v on %v", pages, root.App().Tab())
	}
	pairWaitFor(t, tt, "go")
}

// A stopped environment says so in place of the tab, and only the user's button
// starts it.
func TestAStoppedEnvironmentOffersItsStart(t *testing.T) {
	fd := newPairDesktop(t).withEnvironments()
	tt := overviewPaired(t, fd)
	pairWaitFor(t, tt, "go")
	envClick(t, tt, i18n.TextIn(i18n.English, "envSwitch"))
	envClick(t, tt, "web")
	pairWaitFor(t, tt, "web is not running")
	if len(fd.started()) != 0 {
		t.Fatalf("started without the user: %q", fd.started())
	}
	pairSavePicture(t, tt, "environment-stopped")
	envClick(t, tt, "Start")
	pairWaitFor(t, tt, "deno")
	pairWaitFor(t, tt, "vfox 1.1.0")
	if got := fd.started(); len(got) != 1 || got[0] != envBox {
		t.Errorf("started %q", got)
	}
}

// The tasks of a computer with several environments name theirs, in the list and in
// the message of one that ends.
func TestTasksNameTheirEnvironment(t *testing.T) {
	f := tsNewFake(t)
	f.environments = []remote.Environment{
		{ID: remote.LocalEnvironment, Kind: remote.EnvironmentLocal, Running: true},
		{ID: envUbuntu, Kind: remote.EnvironmentWSL, Name: "Ubuntu", Running: true},
	}
	task := tsTask(1, remote.OperationInstall, "go", "1.22.0", remote.TaskRunning)
	task.Environment = envUbuntu
	f.tsSetTasks(task)
	root := tsRoot(t, f)
	pairStartService(t, root)
	tt := ui.NewTester(root.View, 480, 900)
	envClick(t, tt, "All tasks")
	pairWaitFor(t, tt, "Ubuntu · Running")
	tsShot(t, tt, "tasks-environments")
	// The list says a success itself, so the message shows on another page.
	root.App().Pop()
	tsSettle(tt)
	f.tsSetStatus(1, remote.TaskSucceeded)
	root.Service().Refresh()
	pairWaitFor(t, tt, "Ubuntu: "+i18n.TextIn(i18n.English, "taskSucceeded"))
}
