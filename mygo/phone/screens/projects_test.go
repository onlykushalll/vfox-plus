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
	"net/http"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
)

// projectFake is a computer with four projects: app, whose tools are fine, can be
// installed, have a candidate or lack their plugin; web, a development container with
// no .vfox.toml; broken, which cannot be read; and new, which vfox has not answered
// about yet.
func projectFake(t *testing.T) *sdkFake {
	t.Helper()
	fake := newSDKFake(t)
	fake.Inventory = remote.Inventory{
		Vfox: remote.VfoxStatus{Availability: remote.AvailabilityReady, Version: "1.1.0"},
		Installed: remote.Section[[]remote.InstalledSdk]{Value: []remote.InstalledSdk{
			{Name: "nodejs", Versions: []string{"22.21.0", "20.19.5"}, Current: "22.21.0", HasCurrent: true},
			{Name: "golang", Versions: []string{"1.26.2"}, Current: "1.26.2", HasCurrent: true},
			{Name: "java", Versions: []string{"21.0.8-tem"}},
			{Name: "ruby"},
		}},
		Complete: true,
	}
	fake.Projects = &remote.Projects{
		Projects: []remote.Project{
			{Path: "/home/me/app", Name: "app", Source: remote.ProjectAdded, File: true, Missing: 3, Tools: []remote.ProjectTool{
				{Sdk: "nodejs", Required: "22", Current: "22.21.0", Plugin: true},
				{Sdk: "golang", Required: "1.28.1", Plugin: true},
				{Sdk: "java", Required: "21", Plugin: true, Candidates: []string{"21.0.8-tem", "21.0.7-tem"}},
				{Sdk: "bun", Required: "1.3"},
			}},
			{Path: "/workspaces/web", Name: "web", Source: remote.ProjectContainer},
			{Path: "/home/me/broken", Name: "broken", Source: remote.ProjectAdded, Error: "permission denied"},
			{Path: "/home/me/new", Name: "new", Source: remote.ProjectAdded, Loading: true},
		},
		Suggestions: []string{"/workspaces/docs"},
	}
	return fake
}

// projectWindow returns the window of a phone paired with fake, on the projects tab.
func projectWindow(t *testing.T, fake *sdkFake) (*Root, *ui.Tester) {
	t.Helper()
	root := sdkRoot(t, fake)
	root.App().SelectTab(app.TabProjects)
	return root, sdkWindow(root)
}

// projectOpen opens the page of the project in path.
func projectOpen(t *testing.T, root *Root, tt *ui.Tester, path string) {
	t.Helper()
	if !root.App().Push(app.Page{Kind: app.PageProject, Name: path}) {
		t.Fatalf("the page of the project %s was refused", path)
	}
	sdkSettle(tt)
}

// projectRequests returns the bodies of the posts to path.
func projectRequests(t *testing.T, fake *sdkFake, path string) []string {
	t.Helper()
	var out []string
	for _, call := range fake.Requests(http.MethodPost, path) {
		out = append(out, call.Body)
	}
	return out
}

func TestTheProjectsTabListsHowEachProjectStands(t *testing.T) {
	fake := projectFake(t)
	_, tt := projectWindow(t, fake)
	sdkWaitText(t, tt, "3 missing")
	for _, want := range []string{
		"Projects", "Add project", "app", "/home/me/app", "web", "Dev container", "No .vfox.toml", "permission denied",
		"Loading…", "Found in development containers", "docs", "/workspaces/docs", "Add",
	} {
		if !sdkHasText(tt, want) {
			t.Errorf("the tab has no %q; the frame shows %q", want, tt.Texts())
		}
	}
	sdkShot(t, tt, "projects-list")
}

func TestProjectStates(t *testing.T) {
	tasksInEnglish(t)
	tools := func(n int) []remote.ProjectTool { return make([]remote.ProjectTool, n) }
	for _, tc := range []struct {
		project remote.Project
		want    string
		bad     bool
	}{
		{remote.Project{Error: "gone", Loading: true}, "gone", true},
		{remote.Project{Loading: true}, "Loading…", false},
		{remote.Project{}, "No .vfox.toml", false},
		{remote.Project{File: true, Missing: 2, Tools: tools(3)}, "2 missing", true},
		{remote.Project{File: true, Tools: tools(1)}, "1 tool", false},
		{remote.Project{File: true, Tools: tools(2)}, "2 tools", false},
		{remote.Project{File: true}, "0 tools", false},
	} {
		if got, bad := projectState(tc.project); got != tc.want || bad != tc.bad {
			t.Errorf("the state of %+v is %q (bad %v), want %q (bad %v)", tc.project, got, bad, tc.want, tc.bad)
		}
	}
}

func TestAProjectRowOpensItsPage(t *testing.T) {
	fake := projectFake(t)
	root, tt := projectWindow(t, fake)
	sdkWaitText(t, tt, "3 missing")
	if err := tt.Click("app"); err != nil {
		t.Fatalf("Click(app): %v", err)
	}
	sdkSettle(tt)
	want := app.Page{Kind: app.PageProject, Name: "/home/me/app"}
	if top, ok := root.App().Top(); !ok || top != want {
		t.Errorf("the page is %v (%v), want %v", top, ok, want)
	}
}

func TestASuggestedFolderIsAdded(t *testing.T) {
	fake := projectFake(t)
	_, tt := projectWindow(t, fake)
	sdkWaitText(t, tt, "/workspaces/docs")
	if err := tt.Click("Add"); err != nil {
		t.Fatalf("Click(Add): %v; the frame shows %q", err, tt.Texts())
	}
	sdkWait(t, tt, "the folder is not added", func() bool { return len(fake.Requests("POST", "/api/projects")) == 1 })
	if got := projectRequests(t, fake, "/api/projects")[0]; got != `{"path":"/workspaces/docs"}` {
		t.Errorf("the phone added %s", got)
	}
	// The folder is a project now, and not a suggestion.
	sdkWait(t, tt, "the suggestion stays", func() bool { return !sdkHasText(tt, "Found in development containers") })
}

func TestWithoutProjectsTheTabSaysWhatTheyAreAndAddsOne(t *testing.T) {
	fake := projectFake(t)
	fake.Projects = &remote.Projects{}
	_, tt := projectWindow(t, fake)
	sdkWaitText(t, tt, "No projects yet")
	if !sdkHasText(tt, "Add the folder of a project to see the versions that its .vfox.toml asks for.") {
		t.Errorf("the empty tab does not say what projects are; the frame shows %q", tt.Texts())
	}
	sdkShot(t, tt, "projects-empty-no-suggestions")
	// With nothing to suggest, the dialog says where folders are added.
	if err := tt.Click("Add project"); err != nil {
		t.Fatalf("Click(Add project): %v", err)
	}
	sdkSettle(tt)
	const where = "Add project folders on the computer; the folders of development containers appear here."
	if !sdkHasText(tt, where) {
		t.Errorf("the dialog does not say where folders are added; the frame shows %q", tt.Texts())
	}
	sdkShot(t, tt, "projects-add-dialog-empty")
}

func TestTheDialogAddsASuggestedFolderAndCloses(t *testing.T) {
	fake := projectFake(t)
	fake.Projects = &remote.Projects{Suggestions: []string{"/workspaces/docs", "/workspaces/api"}}
	_, tt := projectWindow(t, fake)
	sdkWaitText(t, tt, "No projects yet")
	if err := tt.Click("Add project"); err != nil {
		t.Fatalf("Click(Add project): %v", err)
	}
	sdkSettle(tt)
	// The dialog lists the suggestions, which the tab behind it lists too.
	listed := 0
	for _, text := range tt.Texts() {
		if text == "/workspaces/api" {
			listed++
		}
	}
	if listed != 2 {
		t.Fatalf("the dialog does not list the suggestions; the frame shows %q", tt.Texts())
	}
	sdkShot(t, tt, "projects-add-dialog")
	// The buttons of the tab are covered, so the click reaches the first button of the
	// dialog.
	if err := tt.Click("Add"); err != nil {
		t.Fatalf("Click(Add): %v", err)
	}
	sdkWait(t, tt, "the folder is not added", func() bool { return len(fake.Requests("POST", "/api/projects")) == 1 })
	if got := projectRequests(t, fake, "/api/projects")[0]; got != `{"path":"/workspaces/docs"}` {
		t.Errorf("the dialog added %s", got)
	}
	sdkSettle(tt)
	if sdkHasText(tt, "Close") {
		t.Errorf("the dialog stays after the folder was added; the frame shows %q", tt.Texts())
	}
}

func TestAnOlderComputerSaysThatItMustBeUpdated(t *testing.T) {
	fake := projectFake(t)
	fake.Projects = nil
	root, tt := projectWindow(t, fake)
	const old = "Update vfox+ on the computer to see its projects here."
	sdkWaitText(t, tt, old)
	if sdkHasText(tt, "Add project") {
		t.Errorf("a computer without projects offers to add one; the frame shows %q", tt.Texts())
	}
	projectOpen(t, root, tt, "/home/me/app")
	sdkWaitText(t, tt, old)
}

func TestTheProjectPageSaysHowVfoxAnswersEachTool(t *testing.T) {
	fake := projectFake(t)
	root, tt := projectWindow(t, fake)
	projectOpen(t, root, tt, "/home/me/app")
	sdkWaitText(t, tt, "nodejs 22")
	for _, want := range []string{
		"app", "/home/me/app", "nodejs 22", "Uses 22.21.0", "golang 1.28.1", "Not installed", "java 21",
		"Installed: 21.0.8-tem, 21.0.7-tem", "Use 21.0.8-tem", "bun 1.3", "Plugin not added", "Install missing (2)", "Add tool",
	} {
		if !sdkHasText(tt, want) {
			t.Errorf("the page has no %q; the frame shows %q", want, tt.Texts())
		}
	}
	sdkShot(t, tt, "project-page")

	// A tool of a plugin that is added opens it; one without does not.
	if err := tt.Click("bun 1.3"); err == nil {
		sdkSettle(tt)
		if pages := root.App().Pages(); len(pages) != 1 {
			t.Errorf("a plugin that is not added was opened: %v", pages)
		}
	}
	if err := tt.Click("nodejs 22"); err != nil {
		t.Fatalf("Click(nodejs 22): %v", err)
	}
	sdkSettle(tt)
	if top, _ := root.App().Top(); top != (app.Page{Kind: app.PageSDK, Name: "nodejs"}) {
		t.Errorf("the page is %v, want that of nodejs", top)
	}
}

func TestToolStatesInChinese(t *testing.T) {
	i18n.SetLanguage(i18n.Chinese)
	t.Cleanup(func() { i18n.SetLanguage(i18n.English) })
	for want, tool := range map[string]remote.ProjectTool{
		"使用 22.21.0":       {Current: "22.21.0", Plugin: true},
		"插件未添加":            {},
		"已装：21.0.8、21.0.7": {Plugin: true, Candidates: []string{"21.0.8", "21.0.7"}},
		"未安装":              {Plugin: true},
	} {
		if got := toolState(tool); got != want {
			t.Errorf("the state of %+v is %q, want %q", tool, got, want)
		}
	}
}

func TestInstallingAToolAndTheMissingOnes(t *testing.T) {
	fake := projectFake(t)
	root, tt := projectWindow(t, fake)
	projectOpen(t, root, tt, "/home/me/app")
	sdkWaitText(t, tt, "Install missing (2)")
	// The first button that installs one tool is the one of golang.
	if err := tt.Click("Install"); err != nil {
		t.Fatalf("Click(Install): %v", err)
	}
	sdkWait(t, tt, "the tool is not installed", func() bool { return len(sdkTaskRequests(t, fake)) == 1 })
	want := remote.TaskRequest{Operation: remote.RequestInstall, Sdk: "golang", Version: "1.28.1"}
	if got := sdkTaskRequests(t, fake)[0]; got != want {
		t.Errorf("the task is %+v, want %+v", got, want)
	}
	// While it is installed, the tool shows the progress, and the button installs the
	// other one.
	sdkWait(t, tt, "the dock does not show the task", func() bool { return sdkHasText(tt, "Install golang@1.28.1") })
	sdkSettle(tt)
	if err := tt.Click("Install missing (2)"); err != nil {
		t.Fatalf("Click(Install missing (2)): %v", err)
	}
	sdkWait(t, tt, "the missing versions are not installed", func() bool {
		return len(fake.Requests("POST", "/api/projects/install")) == 1
	})
	if got := projectRequests(t, fake, "/api/projects/install")[0]; got != `{"path":"/home/me/app"}` {
		t.Errorf("the phone installed %s", got)
	}
	// With both installing, there is nothing left to ask for.
	sdkWait(t, tt, "the dock does not count the tasks", func() bool { return sdkHasText(tt, "Queued · 2 queued") })
	sdkSettle(tt)
	if err := tt.Click("Install missing (2)"); err == nil {
		sdkSettle(tt)
		if n := len(fake.Requests("POST", "/api/projects/install")); n != 1 {
			t.Errorf("%d installations, want the first one only: the button is disabled while all of them run", n)
		}
	}
	if sdkHasText(tt, "Install") {
		t.Errorf("a tool that is installed already offers to install it; the frame shows %q", tt.Texts())
	}
}

func TestUsingACandidateInTheProject(t *testing.T) {
	fake := projectFake(t)
	root, tt := projectWindow(t, fake)
	projectOpen(t, root, tt, "/home/me/app")
	sdkWaitText(t, tt, "Use 21.0.8-tem")
	if err := tt.Click("Use 21.0.8-tem"); err != nil {
		t.Fatalf("Click(Use 21.0.8-tem): %v", err)
	}
	sdkWait(t, tt, "the use is not queued", func() bool { return len(sdkTaskRequests(t, fake)) == 1 })
	want := remote.TaskRequest{
		Operation: remote.RequestUse, Sdk: "java", Version: "21.0.8-tem", Scope: remote.ScopeProject, Path: "/home/me/app",
	}
	if got := sdkTaskRequests(t, fake)[0]; got != want {
		t.Errorf("the task is %+v, want %+v", got, want)
	}
}

// TestAnOlderCandidateIsUsedFromTheMenu checks that every installed version that
// the version of a tool stands for can be used, the older ones from the menu.
func TestAnOlderCandidateIsUsedFromTheMenu(t *testing.T) {
	fake := projectFake(t)
	root, tt := projectWindow(t, fake)
	projectOpen(t, root, tt, "/home/me/app")
	sdkWaitText(t, tt, "Use 21.0.8-tem")
	if err := tt.Click("More versions: java"); err != nil {
		t.Fatalf("Click(More versions: java): %v", err)
	}
	sdkSettle(tt)
	if err := tt.Click("Use 21.0.7-tem"); err != nil {
		t.Fatalf("Click(Use 21.0.7-tem): %v", err)
	}
	sdkWait(t, tt, "the use is not queued", func() bool { return len(sdkTaskRequests(t, fake)) == 1 })
	want := remote.TaskRequest{
		Operation: remote.RequestUse, Sdk: "java", Version: "21.0.7-tem", Scope: remote.ScopeProject, Path: "/home/me/app",
	}
	if got := sdkTaskRequests(t, fake)[0]; got != want {
		t.Errorf("the task is %+v, want %+v", got, want)
	}
}

func TestAToolIsRemovedFromTheProject(t *testing.T) {
	fake := projectFake(t)
	root, tt := projectWindow(t, fake)
	projectOpen(t, root, tt, "/home/me/app")
	sdkWaitText(t, tt, "nodejs 22")
	if err := tt.Click("Actions: nodejs"); err != nil {
		t.Fatalf("Click(Actions: nodejs): %v", err)
	}
	sdkSettle(tt)
	sdkShot(t, tt, "project-tool-menu")
	if err := tt.Click("Remove from project"); err != nil {
		t.Fatalf("Click(Remove from project): %v", err)
	}
	sdkWait(t, tt, "the removal is not queued", func() bool { return len(sdkTaskRequests(t, fake)) == 1 })
	want := remote.TaskRequest{Operation: remote.RequestUnuse, Sdk: "nodejs", Scope: remote.ScopeProject, Path: "/home/me/app"}
	if got := sdkTaskRequests(t, fake)[0]; got != want {
		t.Errorf("the task is %+v, want %+v", got, want)
	}
}

// TestTheToolsOfAProjectStayInANarrowWindowWithLargeText checks that what a tool
// offers, and its menu, stay in a narrow window with text twice as large.
func TestTheToolsOfAProjectStayInANarrowWindowWithLargeText(t *testing.T) {
	const width = 360
	fake := projectFake(t)
	root := sdkRoot(t, fake)
	root.App().SelectTab(app.TabProjects)
	tt := ui.NewTesterWith(root.View, width, 2000, ui.TesterOptions{Preferences: ui.Preferences{TextScale: 2}})
	projectOpen(t, root, tt, "/home/me/app")
	sdkWaitText(t, tt, "Use 21.0.8-tem")
	sdkSettle(tt)
	sdkShot(t, tt, "project-page-narrow-200")
	for _, name := range []string{"Actions: nodejs", "Actions: golang", "Actions: java", "More versions: java", "Use 21.0.8-tem", "Install", "Add tool"} {
		r, ok := tt.Find(name)
		if !ok {
			t.Errorf("there is no %q; the frame shows %q", name, tt.Texts())
			continue
		}
		if r.X < 0 || r.X+r.W > width {
			t.Errorf("%q is drawn from %v to %v, outside of the window of %d", name, r.X, r.X+r.W, width)
		}
	}
}

func TestTheOtherStatesOfAProject(t *testing.T) {
	fake := projectFake(t)
	root, tt := projectWindow(t, fake)
	for path, want := range map[string][]string{
		"/workspaces/web": {"web", "Dev container", "No .vfox.toml yet", "Add tool"},
		"/home/me/broken": {"broken", "The folder cannot be read", "permission denied", "Remove from list"},
		"/home/me/new":    {"new", "Loading…"},
		"/home/me/gone":   {"The computer no longer has this."},
	} {
		projectOpen(t, root, tt, path)
		sdkWaitText(t, tt, want[0])
		for _, text := range want {
			if !sdkHasText(tt, text) {
				t.Errorf("the page of %s has no %q; the frame shows %q", path, text, tt.Texts())
			}
		}
		sdkShot(t, tt, "project-"+path[len(path)-3:])
		root.App().Pop()
		sdkSettle(tt)
	}
	// A project of a development container is not removed from the list, and has no menu.
	projectOpen(t, root, tt, "/workspaces/web")
	if err := tt.Click("Actions"); err == nil {
		t.Error("the project of a container has a menu")
	}
}

func TestAnAddedProjectIsRemovedAfterItAsks(t *testing.T) {
	fake := projectFake(t)
	root, tt := projectWindow(t, fake)
	projectOpen(t, root, tt, "/home/me/app")
	sdkWaitText(t, tt, "nodejs 22")
	if err := tt.Click("Actions"); err != nil {
		t.Fatalf("Click(Actions): %v", err)
	}
	sdkSettle(tt)
	if err := tt.Click("Remove from list"); err != nil {
		t.Fatalf("Click(Remove from list): %v", err)
	}
	sdkSettle(tt)
	if !sdkHasText(tt, "The files stay.") {
		t.Errorf("the dialog does not say that the files stay; the frame shows %q", tt.Texts())
	}
	sdkShot(t, tt, "project-remove-confirm")
	if err := tt.Click("Cancel"); err != nil {
		t.Fatalf("Click(Cancel): %v", err)
	}
	sdkSettle(tt)
	if n := len(fake.Requests(http.MethodDelete, "/api/projects")); n != 0 {
		t.Fatalf("removed without the answer: %d requests", n)
	}
	if err := tt.Click("Actions"); err != nil {
		t.Fatalf("Click(Actions): %v", err)
	}
	sdkSettle(tt)
	if err := tt.Click("Remove from list"); err != nil {
		t.Fatalf("Click(Remove from list): %v", err)
	}
	sdkSettle(tt)
	if err := tt.Click("Remove"); err != nil {
		t.Fatalf("Click(Remove): %v", err)
	}
	sdkWait(t, tt, "the project is not removed", func() bool { return len(fake.Requests(http.MethodDelete, "/api/projects")) == 1 })
	if got := fake.Requests(http.MethodDelete, "/api/projects")[0].Path; got != "/api/projects?path=%2Fhome%2Fme%2Fapp" {
		t.Errorf("the phone removed %s", got)
	}
	sdkSettle(tt)
	if pages := root.App().Pages(); len(pages) != 0 {
		t.Errorf("the page of the removed project stays: %v", pages)
	}
	sdkWait(t, tt, "the project stays in the list", func() bool { return !sdkHasText(tt, "3 missing") })
}

func TestAddingAToolUsesAnInstalledVersionInTheProject(t *testing.T) {
	fake := projectFake(t)
	root, tt := projectWindow(t, fake)
	projectOpen(t, root, tt, "/home/me/app")
	sdkWaitText(t, tt, "Add tool")
	if err := tt.Click("Add tool"); err != nil {
		t.Fatalf("Click(Add tool): %v", err)
	}
	sdkSettle(tt)
	// Every installed plugin is named by the project, so the first is chosen, with its
	// version in use.
	for _, want := range []string{"Plugin", "Version", "nodejs", "22.21.0"} {
		if !sdkHasText(tt, want) {
			t.Errorf("the dialog has no %q; the frame shows %q", want, tt.Texts())
		}
	}
	sdkShot(t, tt, "project-add-tool")
	// The dropdown of the plugins offers those with a version installed: not ruby.
	if err := tt.Click("nodejs"); err != nil {
		t.Fatalf("Click(nodejs): %v", err)
	}
	sdkSettle(tt)
	if sdkHasText(tt, "ruby") {
		t.Errorf("a plugin without a version is offered; the frame shows %q", tt.Texts())
	}
	if err := tt.Click("golang"); err != nil {
		t.Fatalf("Click(golang): %v", err)
	}
	sdkSettle(tt)
	// The button of the dialog is the last "Add tool": the page's comes before it.
	sdkClickBeside(t, tt, "Cancel")
	sdkWait(t, tt, "the use is not queued", func() bool { return len(sdkTaskRequests(t, fake)) == 1 })
	want := remote.TaskRequest{
		Operation: remote.RequestUse, Sdk: "golang", Version: "1.26.2", Scope: remote.ScopeProject, Path: "/home/me/app",
	}
	if got := sdkTaskRequests(t, fake)[0]; got != want {
		t.Errorf("the task is %+v, want %+v", got, want)
	}
}

func TestAddingAToolWithoutAnInstalledVersionSaysWhereToInstallOne(t *testing.T) {
	fake := projectFake(t)
	fake.Inventory.Installed.Value = []remote.InstalledSdk{{Name: "ruby"}}
	root, tt := projectWindow(t, fake)
	projectOpen(t, root, tt, "/workspaces/web")
	sdkWaitText(t, tt, "Add tool")
	if err := tt.Click("Add tool"); err != nil {
		t.Fatalf("Click(Add tool): %v", err)
	}
	sdkSettle(tt)
	sdkWaitText(t, tt, "Install a version in Toolchain first.")
}

func TestTheFormOfAToolSettlesOnWhatIsInstalled(t *testing.T) {
	installed := []remote.InstalledSdk{
		{Name: "nodejs", Versions: []string{"20", "22"}, Current: "22", HasCurrent: true},
		{Name: "java", Versions: []string{"17", "21"}},
	}
	project := remote.Project{Tools: []remote.ProjectTool{{Sdk: "nodejs"}}}
	form := &addToolForm{}
	form.settle(installed, project)
	if form.sdk != "java" || form.version != "17" {
		t.Errorf("the form chose %+v, want the plugin that the project does not name, and its first version", form)
	}
	form.sdk, form.version = "nodejs", ""
	form.settle(installed, project)
	if form.version != "22" {
		t.Errorf("the form chose %q, want the version in use", form.version)
	}
	form.version = "20"
	form.settle(installed, project)
	if form.version != "20" {
		t.Errorf("the form changed the chosen version to %q", form.version)
	}
	form.sdk = "gone"
	form.settle(installed[:1], project)
	if form.sdk != "nodejs" || form.version != "20" {
		t.Errorf("the form chose %+v after its plugin went, want nodejs", form)
	}
}

// A folder of any system is a page: the history keeps it while the window reads it.
func TestTheFolderOfAProjectSurvivesTheHistory(t *testing.T) {
	fake := projectFake(t)
	paths := []string{`C:\Users\me\my app`, "/home/me/with space/#%?&", "/srv/项目", "/a/../b", "/a//b/."}
	fake.Projects = &remote.Projects{}
	for _, p := range paths {
		fake.Projects.Projects = append(fake.Projects.Projects, remote.Project{Path: p, Name: folderName(p), Source: remote.ProjectAdded})
	}
	root, tt := projectWindow(t, fake)
	for _, path := range paths {
		projectOpen(t, root, tt, path)
		sdkWaitText(t, tt, path)
		for range 3 {
			tt.Frame()
		}
		if pages := root.App().Pages(); len(pages) != 1 || pages[0].Name != path {
			t.Fatalf("the pages are %v after the frames, want the project %q", pages, path)
		}
		root.App().Pop()
		sdkSettle(tt)
	}
}

func TestFolderNames(t *testing.T) {
	for path, want := range map[string]string{
		"/home/me/app": "app", "/home/me/app/": "app", `C:\work\app`: "app", `C:\work\app\`: "app", "/": "/", `C:\`: "C:",
		"app": "app", "": "",
	} {
		if got := folderName(path); got != want {
			t.Errorf("the name of %q is %q, want %q", path, got, want)
		}
	}
}

func TestOnlyAUseOfThePluginInTheProjectSwitchesATool(t *testing.T) {
	tasks := []remote.Task{
		{ID: 1, Operation: remote.OperationUse, Sdk: "go", Path: "/work/app", Status: remote.TaskSucceeded},
		{ID: 2, Operation: remote.OperationInstall, Sdk: "go", Path: "/work/app", Status: remote.TaskRunning},
		{ID: 3, Operation: remote.OperationUse, Sdk: "go", Path: "/work/web", Status: remote.TaskRunning},
		{ID: 4, Operation: remote.OperationUse, Sdk: "go", Path: "/work/app", Status: remote.TaskRunning, Environment: "wsl:Ubuntu"},
		{ID: 5, Operation: remote.OperationUse, Sdk: "java", Path: "/work/app", Status: remote.TaskQueued},
	}
	if _, ok := usingTask(tasks, remote.LocalEnvironment, "/work/app", "go"); ok {
		t.Error("a task that ended, an installation, another project or another environment switches go")
	}
	if task, ok := usingTask(tasks, remote.LocalEnvironment, "/work/web", "go"); !ok || task.ID != 3 {
		t.Errorf("the use of go in the other project is %+v (%v), want task 3", task, ok)
	}
	if task, ok := usingTask(tasks, remote.LocalEnvironment, "/work/app", "java"); !ok || task.ID != 5 {
		t.Errorf("the use of java is %+v (%v), want the one that waits", task, ok)
	}
}

func TestOnlyAnInstallationOfThePluginAndVersionInTheEnvironmentInstallsATool(t *testing.T) {
	tasks := []remote.Task{
		{ID: 1, Operation: remote.OperationInstall, Sdk: "go", Version: "1", Status: remote.TaskSucceeded},
		{ID: 2, Operation: remote.OperationUninstall, Sdk: "go", Version: "1", Status: remote.TaskRunning},
		{ID: 3, Operation: remote.OperationInstall, Sdk: "go", Version: "2", Status: remote.TaskRunning},
		{ID: 4, Operation: remote.OperationInstall, Sdk: "go", Version: "1", Status: remote.TaskRunning, Environment: "wsl:Ubuntu"},
		{ID: 5, Operation: remote.OperationInstallUse, Sdk: "go", Version: "3", Status: remote.TaskQueued},
	}
	if _, ok := installingTask(tasks, remote.LocalEnvironment, "go", "1"); ok {
		t.Error("a task that ended, an uninstallation, another version or another environment installs go 1")
	}
	if task, ok := installingTask(tasks, "wsl:Ubuntu", "go", "1"); !ok || task.ID != 4 {
		t.Errorf("the installation of go 1 in the distribution is %+v (%v), want task 4", task, ok)
	}
	if task, ok := installingTask(tasks, remote.LocalEnvironment, "go", "3"); !ok || task.ID != 5 {
		t.Errorf("the installation of go 3 is %+v (%v), want the one that waits to install and use it", task, ok)
	}
	if !slices.ContainsFunc(tasks, func(task remote.Task) bool { return task.ID == 1 }) {
		t.Error("the tasks changed")
	}
}

// The system's back closes the dialog of the projects tab, and leaves the tab; the
// next back goes to the overview.
func TestTheSystemsBackClosesTheDialogAndLeavesTheTab(t *testing.T) {
	fake := projectFake(t)
	root, tt := projectWindow(t, fake)
	sdkWaitText(t, tt, "3 missing")
	if err := tt.Click("Add project"); err != nil {
		t.Fatalf("Click(Add project): %v", err)
	}
	sdkSettle(tt)
	if !sdkHasText(tt, "Close") {
		t.Fatalf("the dialog is not open; the frame shows %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyBack)
	sdkSettle(tt)
	if sdkHasText(tt, "Close") {
		t.Errorf("the dialog is still open after the back; the frame shows %q", tt.Texts())
	}
	if tab := root.App().Tab(); tab != app.TabProjects {
		t.Errorf("tab %v after the back that closed the dialog, want the projects tab", tab)
	}
	tt.Key(0, ui.KeyBack)
	sdkSettle(tt)
	if tab := root.App().Tab(); tab != app.TabOverview {
		t.Errorf("tab %v after the next back, want the overview tab", tab)
	}
}

func TestTheRefreshOfAProjectReadsTheProjectsAgain(t *testing.T) {
	fake := projectFake(t)
	root, tt := projectWindow(t, fake)
	projectOpen(t, root, tt, "/home/me/app")
	sdkWaitText(t, tt, "nodejs 22")
	before := len(fake.Requests("GET", "/api/projects"))
	fake.mu.Lock()
	fake.Projects.Projects[0].Tools = []remote.ProjectTool{{Sdk: "deno", Required: "2", Plugin: true}}
	fake.mu.Unlock()
	if err := tt.Click("Refresh"); err != nil {
		t.Fatalf("Click(Refresh): %v", err)
	}
	sdkWaitText(t, tt, "deno 2")
	if got := len(fake.Requests("GET", "/api/projects")); got <= before {
		t.Errorf("%d reads of the projects after the refresh, want more than %d", got, before)
	}
}
