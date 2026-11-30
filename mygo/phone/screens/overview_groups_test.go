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
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
)

// overviewWindow returns the window of a phone paired with fake, on the overview.
func overviewWindow(t *testing.T, fake *sdkFake) (*Root, *ui.Tester) {
	t.Helper()
	root := sdkRoot(t, fake)
	return root, sdkWindow(root)
}

func TestTheOverviewListsWhatRunsAndThenWhatRanLately(t *testing.T) {
	fake := projectFake(t)
	finished := func(id int, sdk, status, at string) remote.Task {
		return remote.Task{
			ID: id, Operation: remote.OperationInstall, Sdk: sdk, Version: "1", Status: status, FinishedAt: at,
			CommandLine: "vfox install " + sdk, Log: []string{},
		}
	}
	fake.Tasks = []remote.Task{
		finished(1, "deno", remote.TaskSucceeded, "2026-11-29T01:00:00Z"),
		finished(2, "zig", remote.TaskSucceeded, "2026-11-29T02:00:00Z"),
		finished(3, "bun", remote.TaskFailed, "2026-11-29T03:00:00Z"),
		finished(4, "php", remote.TaskSucceeded, "2026-11-29T04:00:00Z"),
		{ID: 5, Operation: remote.OperationInstall, Sdk: "ruby", Version: "3", Status: remote.TaskRunning, Log: []string{}},
	}
	root, tt := overviewWindow(t, fake)
	sdkWaitText(t, tt, "Install ruby@3")
	if !sdkHasText(tt, "Activity") || sdkHasText(tt, "Recent tasks") || sdkHasText(tt, "Install php@1") {
		t.Errorf("while a task runs, the overview does not list what runs only; the frame shows %q", tt.Texts())
	}
	sdkShot(t, tt, "overview-activity")
	if err := tt.Click("All tasks"); err != nil {
		t.Fatalf("Click(All tasks): %v", err)
	}
	sdkSettle(tt)
	if top, ok := root.App().Top(); !ok || top.Kind != app.PageTasks {
		t.Fatalf("the page is %v (%v), want the list of tasks", top, ok)
	}
	root.App().Pop()

	fake.mu.Lock()
	fake.Tasks = fake.Tasks[:4]
	fake.mu.Unlock()
	root.Service().Refresh()
	sdkWait(t, tt, "the overview does not list the recent tasks", func() bool {
		return sdkHasText(tt, "Recent tasks") && sdkHasText(tt, "Install php@1")
	})
	for _, want := range []string{"Install php@1", "Install bun@1", "Install zig@1", "All tasks"} {
		sdkScrollTo(t, tt, want)
	}
	if sdkHasText(tt, "Activity") || sdkHasText(tt, "Install deno@1") {
		t.Errorf("the overview lists more than the last 3 tasks, or an activity; the frame shows %q", tt.Texts())
	}
}

// sdkScrollTo scrolls the window until the frame shows text.
func sdkScrollTo(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	for range 40 {
		if box, ok := tt.Find(text); ok && box.Y >= 0 && box.Y+box.H <= 900 {
			return
		}
		tt.Scroll(240, 450, 0, 300)
		tt.Frame()
	}
	t.Fatalf("%q does not come into the window; the frame shows %q", text, tt.Texts())
}

func TestTheOverviewListsTheProjectsThatNeedTheirVersions(t *testing.T) {
	fake := projectFake(t)
	fake.Projects.Projects[1] = remote.Project{
		Path: "/workspaces/web", Name: "web", Source: remote.ProjectContainer, File: true, Missing: 1,
		Tools: []remote.ProjectTool{{Sdk: "deno", Required: "2", Candidates: []string{"2.1"}, Plugin: true}},
	}
	root, tt := overviewWindow(t, fake)
	sdkWaitText(t, tt, "app: 3 versions are missing")
	for _, want := range []string{
		"Needs attention", "golang\u00a01.28.1, java\u00a021, bun\u00a01.3", "web: 1 version is missing", "deno\u00a02",
	} {
		if !sdkHasText(tt, want) {
			t.Errorf("the overview has no %q; the frame shows %q", want, tt.Texts())
		}
	}
	if sdkHasText(tt, "No problems found.") {
		t.Error("the overview says that there is no problem while a project misses versions")
	}
	// Only the project with something to install has the button, which queues the
	// installation and says so.
	sdkShot(t, tt, "overview-attention")
	if err := tt.Click("Install"); err != nil {
		t.Fatalf("Click(Install): %v", err)
	}
	sdkWaitText(t, tt, "Queued")
	sdkWait(t, tt, "the versions are not installed", func() bool { return len(fake.Requests("POST", "/api/projects/install")) == 1 })
	if got := projectRequests(t, fake, "/api/projects/install")[0]; got != `{"path":"/home/me/app"}` {
		t.Errorf("the phone installed %s", got)
	}
	if err := tt.Click("web: 1 version is missing"); err != nil {
		t.Fatalf("Click(web: 1 version is missing): %v", err)
	}
	sdkSettle(tt)
	if top, _ := root.App().Top(); top != (app.Page{Kind: app.PageProject, Name: "/workspaces/web"}) {
		t.Errorf("the page is %v, want that of web", top)
	}
}

func TestTheOverviewShowsTheVersionsInUseOfTheProjects(t *testing.T) {
	fake := projectFake(t)
	root, tt := overviewWindow(t, fake)
	const line = "golang 1.28.1 ✕ · java 21 ✕ · bun 1.3 ✕ · nodejs 22.21.0"
	sdkWaitText(t, tt, line)
	if !sdkHasText(tt, "In use") || sdkHasText(tt, "web") || sdkHasText(tt, "broken") {
		t.Errorf("the versions in use list a project without a .vfox.toml; the frame shows %q", tt.Texts())
	}
	sdkShot(t, tt, "overview-in-use")
	sdkClickScrolled(t, tt, line)
	sdkSettle(tt)
	if top, _ := root.App().Top(); top != (app.Page{Kind: app.PageProject, Name: "/home/me/app"}) {
		t.Errorf("the page is %v, want that of app", top)
	}
	root.App().Pop()
	sdkSettle(tt)
	sdkClickScrolled(t, tt, "1.26.2")
	sdkSettle(tt)
	if top, _ := root.App().Top(); top != (app.Page{Kind: app.PageSDK, Name: "golang"}) {
		t.Errorf("the page is %v, want that of golang", top)
	}
}

func TestAnOutdatedVfoxHasNoHealthCheckOnTheOverview(t *testing.T) {
	fake := projectFake(t)
	fake.Inventory.Vfox = remote.VfoxStatus{Availability: remote.AvailabilityOutdated, Version: "1.0.13"}
	fake.Projects = &remote.Projects{}
	_, tt := overviewWindow(t, fake)
	sdkWaitText(t, tt, "vfox 1.0.13")
	sdkWaitText(t, tt, "nodejs")
	sdkSettle(tt)
	if sdkHasText(tt, "Needs attention") || sdkHasText(tt, "No problems found.") {
		t.Errorf("an outdated vfox has a group about its health; the frame shows %q", tt.Texts())
	}
	if n := len(fake.Requests("GET", "/api/doctor")); n != 0 {
		t.Errorf("%d health checks of an outdated vfox", n)
	}
}

func TestAHealthCheckThatFailedOffersAnother(t *testing.T) {
	fake := projectFake(t)
	fake.Projects = &remote.Projects{}
	fake.Fail["GET /api/doctor"] = sdkFailure{Status: 502, Message: "vfox did not answer"}
	_, tt := overviewWindow(t, fake)
	sdkWaitText(t, tt, i18n.TextIn(i18n.English, "errUnavailable"))
	fake.mu.Lock()
	delete(fake.Fail, "GET /api/doctor")
	fake.mu.Unlock()
	if err := tt.Click("Check health"); err != nil {
		t.Fatalf("Click(Check health): %v", err)
	}
	sdkWaitText(t, tt, "No problems found.")
}

func TestAProjectWhoseVersionsAreBeingInstalledHasAQuietButton(t *testing.T) {
	fake := projectFake(t)
	fake.Projects.Projects = fake.Projects.Projects[:1]
	fake.Tasks = []remote.Task{
		{ID: 1, Operation: remote.OperationInstall, Sdk: "golang", Version: "1.28.1", Status: remote.TaskRunning, Log: []string{}},
		{ID: 2, Operation: remote.OperationInstall, Sdk: "bun", Version: "1.3", Status: remote.TaskQueued, Log: []string{}},
	}
	_, tt := overviewWindow(t, fake)
	sdkWaitText(t, tt, "app: 3 versions are missing")
	sdkWaitText(t, tt, "Install golang@1.28.1")
	sdkSettle(tt)
	if err := tt.Click("Install"); err == nil {
		sdkSettle(tt)
		if n := len(fake.Requests("POST", "/api/projects/install")); n != 0 {
			t.Errorf("%d installations: the button of a project that installs everything is disabled", n)
		}
	}
}

func TestAnUnavailableEnvironmentLeavesTheTasksOnTheOverview(t *testing.T) {
	fake := projectFake(t)
	fake.Tasks = []remote.Task{
		{ID: 1, Operation: remote.OperationInstall, Sdk: "ruby", Version: "3", Status: remote.TaskRunning, Log: []string{}},
	}
	const box = "container:0123456789ab"
	fake.Environments = &remote.Environments{Environments: []remote.Environment{
		{ID: remote.LocalEnvironment, Kind: remote.EnvironmentLocal, Running: true},
		{ID: box, Kind: remote.EnvironmentContainer, Name: "web", Vfox: &remote.VfoxStatus{Availability: remote.AvailabilityStopped}},
	}}
	root, tt := overviewWindow(t, fake)
	sdkWait(t, tt, "the environments are not read", func() bool {
		list, _ := root.Service().Environments().Value()
		return len(list.Environments) == 2
	})
	root.Service().SelectEnvironment(box)
	sdkWaitText(t, tt, "web is not running")
	if !sdkHasText(tt, "Activity") || !sdkHasText(tt, "Install ruby@3") {
		t.Errorf("the tasks are gone with the environment; the frame shows %q", tt.Texts())
	}
	for _, gone := range []string{"Needs attention", "In use", "vfox 1.1.0"} {
		if sdkHasText(tt, gone) {
			t.Errorf("the overview of an unavailable environment shows %q", gone)
		}
	}

	// The other tabs say it under their title, in place of what is of vfox, and a vfox
	// that does not work offers to try again.
	fake.mu.Lock()
	fake.Environments.Environments[1].Vfox = &remote.VfoxStatus{Availability: remote.AvailabilityBroken, Error: "exec failed"}
	fake.mu.Unlock()
	root.Service().Refresh()
	for _, tab := range []app.Tab{app.TabProjects, app.TabToolchain} {
		root.App().SelectTab(tab)
		sdkWaitText(t, tt, "vfox does not work in web")
		if !sdkHasText(tt, "exec failed") || !sdkHasText(tt, tabTitle(tab)) {
			t.Errorf("the tab %v does not say why vfox is unavailable; the frame shows %q", tab, tt.Texts())
		}
		if sdkHasText(tt, "Add project") || sdkHasText(tt, "Add plugin") {
			t.Errorf("the tab %v of an unavailable environment offers its actions", tab)
		}
	}
	if err := tt.Click("Retry"); err != nil {
		t.Fatalf("Click(Retry): %v", err)
	}
	sdkWait(t, tt, "the environments are not looked for again", func() bool {
		return len(fake.Requests("POST", "/api/environments/refresh")) == 1
	})
}
