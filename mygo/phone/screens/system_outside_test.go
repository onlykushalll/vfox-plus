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
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// sharedNote is what the page says once above the installs in shared folders.
const sharedNote = "Shared folders hold other programs too: install their versions with vfox instead of linking them."

// outsideSystem is a computer with SDKs of seven sources besides those of vfox, of
// plugins that are added and not added, two of them in shared folders, one without a
// version, a plugin to add for its command, and plugins that fail, cannot look and
// leave an SDK out.
func outsideSystem() remote.System {
	source := func(id, name string) []remote.InstallSource {
		return []remote.InstallSource{{ID: id, Name: name}}
	}
	install := func(version, name, path string, sources []remote.InstallSource) remote.OutsideInstall {
		return remote.OutsideInstall{Version: version, Name: name, Path: path, Sources: sources}
	}
	shared := func(version string) remote.OutsideInstall {
		return remote.OutsideInstall{Version: version, Path: "/usr", Sources: source("apt", "apt"), Shared: true}
	}
	linked := install("18.20.4", "18.20.4-nvm", "/home/u/.nvm/versions/node/v18.20.4", source("nvm", "nvm"))
	linked.Note = "the default of nvm"
	return remote.System{
		Vfox: remote.VfoxStatus{Availability: remote.AvailabilityReady, Version: "1.1.0"},
		Plugins: []remote.PluginDetection{
			{Plugin: "flutter", State: remote.DetectionDone, Skipped: []remote.Skipped{
				{Version: "3.47.7-x64", Reason: remote.SkippedInstalled, Existing: "3.47.7-x64"},
			}},
			{Plugin: "golang", State: remote.DetectionDone},
			{Plugin: "java", State: remote.DetectionFailed, Error: "plugin [Detect] method error: cannot look"},
			{Plugin: "mvn2", State: remote.DetectionUnsupported},
			{Plugin: "nodejs", State: remote.DetectionDone},
			{Plugin: "ruby", State: remote.DetectionFailed, Reason: remote.ReasonBrokenOnWindows, Error: "attempt to call a non-function object"},
		},
		Outside: []remote.OutsideSDK{
			{Plugin: "cmake", Installs: []remote.OutsideInstall{}, Commands: []remote.Command{{Name: "cmake", Path: "/usr/bin/cmake"}}},
			{Plugin: "golang", Added: true, Installs: []remote.OutsideInstall{
				install("1.23.4", "1.23.4", "/usr/local/go", source("golang-org", "go.dev")),
			}},
			{Plugin: "nodejs", Added: true, Installs: []remote.OutsideInstall{
				install("22.12.0", "22.12.0", "/home/u/.nvm/versions/node/v22.12.0", source("nvm", "nvm")),
				linked,
				shared("18.19.1"),
			}},
			{Plugin: "php", Installs: []remote.OutsideInstall{shared("8.3.6")}},
			{Plugin: "python", Installs: []remote.OutsideInstall{
				install("3.13.1", "3.13.1", "/home/u/.pyenv/versions/3.13.1", source("pyenv", "pyenv")),
				install("3.12.8", "3.12.8", "/home/u/miniconda3", source("conda", "conda")),
				install("", "system", "/opt/python", source("manual", "")),
				install("3.11.9", "3.11.9", "/opt/python-3.11", source("installer", "")),
			}},
		},
	}
}

// outsidePage opens the page of the SDKs of the system of the computer fd, whose
// labels register what they show.
func outsidePage(t *testing.T, fd *pairDesktop) (*Root, *ui.Tester) {
	t.Helper()
	root := pairSavedRoot(t, fd.server.URL, fd.certificate, true)
	root.env.Reg.CollectText = true
	pairStartService(t, root)
	tt := ui.NewTester(root.View, 480, 900)
	pairWaitUntil(t, tt, "the connection", func() bool { return root.Service().Status().Session == app.Paired })
	if !root.App().Push(app.Page{Kind: app.PageSystem}) {
		t.Fatal("the page of the system was refused")
	}
	pairWaitUntil(t, tt, "the SDKs of the system", func() bool {
		_, loaded := root.Service().System().Value()
		return loaded
	})
	settle(tt)
	return root, tt
}

// systemDesktopWith is a computer whose SDKs of the system are system.
func systemDesktopWith(t *testing.T, system remote.System) *pairDesktop {
	t.Helper()
	fd := newPairDesktop(t)
	fd.system = systemJSON(t, system)
	return fd
}

// shownTexts are the texts of every label of the frame, also those scrolled out of
// the window.
func shownTexts(root *Root) []string {
	var texts []string
	for _, n := range root.env.Reg.Nodes() {
		if n.Role == kit.RoleText {
			texts = append(texts, n.Text)
		}
	}
	return texts
}

// countText counts the labels of the frame that show text.
func countText(root *Root, text string) int {
	count := 0
	for _, shown := range shownTexts(root) {
		if shown == text {
			count++
		}
	}
	return count
}

// buttons counts the buttons of the frame that are named name.
func buttons(root *Root, name string) int {
	count := 0
	for _, n := range root.env.Reg.Nodes() {
		if n.Role == kit.RoleButton && n.Name == name {
			count++
		}
	}
	return count
}

// hasField reports whether a text field of the frame holds value.
func hasField(root *Root, value string) bool {
	return slices.ContainsFunc(root.env.Reg.Nodes(), func(n *kit.Node) bool {
		return n.Role == kit.RoleTextField && n.Value != nil && n.Value() == value
	})
}

// press presses the control named name in the row named row, or the first one
// anywhere where row is "", as a person who scrolls to it does: in the dialog, where
// one is open.
func press(t *testing.T, root *Root, tt *ui.Tester, row, name string) {
	t.Helper()
	modal := slices.ContainsFunc(root.env.Reg.Nodes(), func(n *kit.Node) bool { return n.Modal })
	for _, n := range root.env.Reg.Nodes() {
		if n.Name == name && (row == "" || n.Scope == row) && n.Click != nil && n.Modal == modal {
			if !n.Enabled {
				t.Fatalf("%q of %q cannot be pressed", name, row)
			}
			n.Click()
			settle(tt)
			return
		}
	}
	t.Fatalf("no %q in %q; the frame shows %q", name, row, shownTexts(root))
}

// The names of the rows of outsideSystem, which are what their buttons are in.
const (
	rowGo      = "golang 1.23.4, /usr/local/go"
	rowNode22  = "nodejs 22.12.0, /home/u/.nvm/versions/node/v22.12.0"
	rowNode18  = "nodejs 18.20.4, /home/u/.nvm/versions/node/v18.20.4"
	rowNodeApt = "nodejs 18.19.1, /usr"
	rowPHP     = "php 8.3.6, /usr"
	rowPyenv   = "python 3.13.1, /home/u/.pyenv/versions/3.13.1"
	rowManual  = "Unknown version"
)

// The page lists the installs by SDK, says where each is and what installed it, once
// why shared folders are not linked, and offers for each what links or replaces it,
// for each SDK what does so for all of them, the plugins to add for commands, and
// what cannot be looked for or linked.
func TestThePageListsTheSDKsOfTheSystemBySDK(t *testing.T) {
	root, tt := outsidePage(t, systemDesktopWith(t, outsideSystem()))
	pairSavePicture(t, tt, "system-outside")
	for _, text := range []string{
		"SDKs that other tools installed, which vfox can use where they are", "All", "nvm (2)", "apt (2)", "go.dev (1)", "pyenv (1)",
		"conda (1)", "2 more", sharedNote, "Ready to link", "Select all", "golang", "nodejs", "php", "python", "1.23.4",
		"/usr/local/go · go.dev", "/home/u/.nvm/versions/node/v18.20.4 · nvm · the default of nvm", "/usr · apt · Shared folder",
		"Unknown version", "/opt/python · Installed by hand", "/opt/python-3.11 · Installer", "Plugins to add",
		"Found cmake (/usr/bin/cmake)", "Looking failed", "plugin [Detect] method error: cannot look",
		"vfox 1.1.0 cannot look with this plugin on Windows: link its folder.", "Plugins that cannot look", "Left out",
		"3.47.7-x64 is installed already",
	} {
		if countText(root, text) == 0 {
			t.Errorf("the page has no %q", text)
		}
	}
	for _, folded := range []string{"Installed by hand (1)", "Installer (1)", "Link all (7)"} {
		if countText(root, folded) != 0 {
			t.Errorf("the page shows %q", folded)
		}
	}
	for text, want := range map[string]int{sharedNote: 1, "Plugin not added": 2, "/usr · apt · Shared folder": 2} {
		if got := countText(root, text); got != want {
			t.Errorf("%q shows %d times, want %d", text, got, want)
		}
	}
	// A row of an added plugin links, one of a plugin that is not added adds it too,
	// and one in a shared folder installs its version with vfox instead, but for a
	// plugin that is not added, which the title of its SDK adds.
	for row, want := range map[string]string{
		rowGo: "Link", rowNode22: "Link", rowNode18: "Link", rowNodeApt: "Install with vfox", rowPyenv: "Add and link",
		rowManual: "Add and link", rowPHP: "",
	} {
		var got []string
		for _, n := range root.env.Reg.Nodes() {
			if n.Role == kit.RoleButton && n.Scope == row {
				got = append(got, n.Name)
			}
		}
		if want == "" && got != nil || want != "" && !reflect.DeepEqual(got, []string{want}) {
			t.Errorf("the row %q offers %q, want %q", row, got, want)
		}
	}
	// Header actions: Link all for the two of nodejs, none for the one of golang, adding
	// php, and adding python with all of its four.
	for name, want := range map[string]int{"Link all": 1, "Add and link all": 1, "Add plugin": 2, "Link": 3, "Add and link": 4} {
		if got := buttons(root, name); got != want {
			t.Errorf("%d buttons %q, want %d", got, name, want)
		}
	}
}

// The chips narrow the installs to those of a source; those that follow the first
// five fold away, but for the chosen one.
func TestTheChipsOfTheSourcesNarrowTheInstalls(t *testing.T) {
	root, tt := outsidePage(t, systemDesktopWith(t, outsideSystem()))
	press(t, root, tt, "", "2 more")
	for _, text := range []string{"Installed by hand (1)", "Installer (1)", "Fewer"} {
		if countText(root, text) == 0 {
			t.Errorf("the chips unfolded have no %q", text)
		}
	}
	press(t, root, tt, "", "Installed by hand (1)")
	for _, gone := range []string{"golang", "nodejs", "php", sharedNote, "/home/u/miniconda3 · conda"} {
		if countText(root, gone) != 0 {
			t.Errorf("the installs of another source show: %q", gone)
		}
	}
	if countText(root, "/opt/python · Installed by hand") != 1 || buttons(root, "Add and link all") != 0 {
		t.Errorf("one install of python by hand is not shown with its button alone: %q", shownTexts(root))
	}
	// Folded again, the chosen source keeps its chip.
	press(t, root, tt, "", "Fewer")
	if countText(root, "Installed by hand (1)") != 1 || countText(root, "1 more") != 1 || countText(root, "Installer (1)") != 0 {
		t.Errorf("the chosen source is folded away: %q", shownTexts(root))
	}
	pairSavePicture(t, tt, "system-chips")
	// A press on the chosen chip shows every source again.
	press(t, root, tt, "", "Installed by hand (1)")
	if countText(root, "golang") == 0 || countText(root, "2 more") != 1 {
		t.Errorf("every source does not show again: %q", shownTexts(root))
	}
	// Only shared folders: nothing is ready to link, and the SDKs offer no more than
	// the plugin that is not added.
	press(t, root, tt, "", "apt (2)")
	if countText(root, "Ready to link") != 0 || countText(root, sharedNote) != 1 {
		t.Errorf("shared folders alone: %q", shownTexts(root))
	}
	if buttons(root, "Link all") != 0 || buttons(root, "Add plugin") != 2 || buttons(root, "Install with vfox") != 1 {
		t.Errorf("the buttons of shared folders: %q", shownTexts(root))
	}
}

// Linking, adding and linking, and adding a plugin start the tasks of the computer,
// the installs under the names that the computer proposes.
func TestTheSDKsOfTheSystemAreLinkedAndTheirPluginsAdded(t *testing.T) {
	fd := systemDesktopWith(t, outsideSystem())
	root, tt := outsidePage(t, fd)
	press(t, root, tt, rowGo, "Link")
	pairWaitUntil(t, tt, "the link", func() bool { return len(fd.tasksStarted()) == 1 })
	want := remote.TaskRequest{Operation: remote.RequestLink, Sdk: "golang", Version: "1.23.4", Path: "/usr/local/go"}
	if got := fd.tasksStarted()[0]; got != want {
		t.Errorf("the link is %+v, want %+v", got, want)
	}
	pairWaitFor(t, tt, "Queued")
	press(t, root, tt, rowPyenv, "Add and link")
	pairWaitFor(t, tt, "Adding python, then linking it")
	if got := fd.tasksStarted()[1]; got != (remote.TaskRequest{Operation: "addAndLink", Source: "python"}) {
		t.Errorf("adding and linking started %+v", got)
	}
	if got, want := fd.linked(), [][]remote.LinkedInstall{{{Version: "3.13.1", Path: "/home/u/.pyenv/versions/3.13.1"}}}; !reflect.DeepEqual(got, want) {
		t.Errorf("the plugin is to link %+v, want %+v", got, want)
	}
	press(t, root, tt, "", "Add and link all")
	pairWaitUntil(t, tt, "adding python with every install", func() bool { return len(fd.linked()) == 2 })
	all := []remote.LinkedInstall{
		{Version: "3.13.1", Path: "/home/u/.pyenv/versions/3.13.1"}, {Version: "3.12.8", Path: "/home/u/miniconda3"},
		{Version: "system", Path: "/opt/python"}, {Version: "3.11.9", Path: "/opt/python-3.11"},
	}
	if got := fd.linked()[1]; !reflect.DeepEqual(got, all) {
		t.Errorf("python is to link %+v, want %+v", got, all)
	}
	// Linking all of an added plugin asks first, listing what it links.
	press(t, root, tt, "", "Link all")
	pairWaitFor(t, tt, "Link 2 SDKs?")
	press(t, root, tt, "", "Link")
	pairWaitUntil(t, tt, "both links", func() bool { return len(fd.tasksStarted()) == 5 })
	for i, version := range []string{"22.12.0", "18.20.4-nvm"} {
		if got := fd.tasksStarted()[3+i]; got.Operation != remote.RequestLink || got.Sdk != "nodejs" || got.Version != version {
			t.Errorf("the link %d is %+v, want nodejs %s", i, got, version)
		}
	}
	// The title of php, which has nothing to link, adds it; so does the suggestion of
	// cmake.
	var adds []func()
	for _, n := range root.env.Reg.Nodes() {
		if n.Name == "Add plugin" {
			adds = append(adds, n.Click)
		}
	}
	for _, add := range adds {
		add()
	}
	pairWaitUntil(t, tt, "both plugins", func() bool { return len(fd.tasksStarted()) == 7 })
	var sources []string
	for _, task := range fd.tasksStarted()[5:] {
		if task.Operation != remote.RequestAdd {
			t.Errorf("a plugin is added with %+v", task)
		}
		sources = append(sources, task.Source)
	}
	slices.Sort(sources)
	if !reflect.DeepEqual(sources, []string{"cmake", "php"}) {
		t.Errorf("the plugins added are %q", sources)
	}
}

// Installing a shared install with vfox instead opens the versions of its plugin to
// download, searched for its version.
func TestASharedFolderIsInstalledWithVfoxInstead(t *testing.T) {
	root, tt := outsidePage(t, systemDesktopWith(t, outsideSystem()))
	press(t, root, tt, rowNodeApt, "Install with vfox")
	want := app.Page{Kind: app.PageDownload, Name: "nodejs", Search: "18.19.1"}
	if page, ok := root.App().Top(); !ok || page != want {
		t.Errorf("the page shown is %+v, want %+v", page, want)
	}
}

// A press on a row selects its install; the floating toolbar clears the selection or
// links what is selected, once the person agreed to the list of what is linked and of
// the plugins that are added first.
func TestSelectedSDKsOfTheSystemAreLinkedOnceAgreed(t *testing.T) {
	fd := systemDesktopWith(t, outsideSystem())
	root, tt := outsidePage(t, fd)
	if countText(root, "Clear") != 0 || countText(root, "Link 1 selected") != 0 {
		t.Fatalf("the toolbar shows with nothing selected: %q", shownTexts(root))
	}
	// A press on the row, as a person's.
	systemTap(t, tt, "22.12.0")
	pairWaitFor(t, tt, "Link 1 selected")
	if !hasText(tt, "Clear") {
		t.Errorf("the toolbar cannot clear: %q", tt.Texts())
	}
	press(t, root, tt, "", rowPyenv)
	pairWaitFor(t, tt, "Link 2 selected")
	pairSavePicture(t, tt, "system-selected")
	press(t, root, tt, "", rowPyenv)
	pairWaitFor(t, tt, "Link 1 selected")
	envClick(t, tt, "Clear")
	settle(tt)
	if hasText(tt, "Link 1 selected") {
		t.Errorf("the toolbar stays once the selection is cleared: %q", tt.Texts())
	}
	// A shared install cannot be selected.
	for _, n := range root.env.Reg.Nodes() {
		if n.Name == rowNodeApt && n.Click != nil {
			t.Error("a shared install can be selected")
		}
	}
	press(t, root, tt, "", rowGo)
	press(t, root, tt, "", "Link 1 selected")
	if countText(root, "Link 1 SDK?") != 1 || countText(root, "golang@1.23.4 ← /usr/local/go") != 1 {
		t.Errorf("the question of one SDK: %q", shownTexts(root))
	}
	if slices.ContainsFunc(shownTexts(root), func(s string) bool { return strings.HasPrefix(s, "vfox+ adds") }) {
		t.Error("the question adds a plugin that is added")
	}
	press(t, root, tt, "", "Cancel")
	press(t, root, tt, "", "Select all")
	if countText(root, "Link 7 selected") != 1 || countText(root, "Select all") != 0 {
		t.Fatalf("not everything is selected: %q", shownTexts(root))
	}
	press(t, root, tt, "", "Link 7 selected")
	for _, text := range []string{
		"Link 7 SDKs?", "vfox+ adds these plugins first: python.", "golang@1.23.4 ← /usr/local/go",
		"nodejs@18.20.4-nvm ← /home/u/.nvm/versions/node/v18.20.4", "python@system ← /opt/python",
	} {
		if countText(root, text) != 1 {
			t.Errorf("the question has no %q: %q", text, shownTexts(root))
		}
	}
	pairSavePicture(t, tt, "system-link-selected")
	if got := len(fd.tasksStarted()); got != 0 {
		t.Fatalf("%d tasks before the person agreed", got)
	}
	press(t, root, tt, "dialog", "Link")
	pairWaitUntil(t, tt, "the tasks", func() bool { return len(fd.tasksStarted()) == 4 })
	operations := map[string]int{}
	for _, task := range fd.tasksStarted() {
		operations[task.Operation+" "+task.Sdk+task.Source]++
	}
	if want := map[string]int{"link golang": 1, "link nodejs": 2, "addAndLink python": 1}; !reflect.DeepEqual(operations, want) {
		t.Errorf("the tasks are %v, want %v", operations, want)
	}
	if got := fd.linked(); len(got) != 1 || len(got[0]) != 4 {
		t.Errorf("python is to link %+v", got)
	}
	settle(tt)
	if hasText(tt, "Clear") {
		t.Errorf("the selection stays after it was linked: %q", tt.Texts())
	}
}

// Where the words of the toolbar do not fit one line, as with large text on a narrow
// phone, an icon named alike clears the selection.
func TestTheToolbarClearsWithAnIconWhereItsWordsDoNotFit(t *testing.T) {
	for scale, icon := range map[float32]bool{1: false, 2: true} {
		root, tt := censusPhone(t, systemDesktopWith(t, outsideSystem()), phoneWindow{360, 780, scale, i18n.English, false})
		root.App().Push(app.Page{Kind: app.PageSystem})
		pairWaitFor(t, tt, "Ready to link")
		press(t, root, tt, "", rowPyenv)
		var clears []*kit.Node
		for _, n := range root.env.Reg.Nodes() {
			if n.Role == kit.RoleButton && n.Name == "Clear" {
				clears = append(clears, n)
			}
		}
		if len(clears) != 1 || (clears[0].Tooltip != "") != icon {
			t.Fatalf("at %.0f %%, %d buttons clear, an icon: %t", scale*100, len(clears), len(clears) == 1 && clears[0].Tooltip != "")
		}
		clears[0].Click()
		settle(tt)
		if countText(root, "Link 1 selected") != 0 {
			t.Errorf("at %.0f %%, the selection stays", scale*100)
		}
	}
}

// Where the computer refuses a link, the dialog that links by hand opens with the
// folder, a name with what installed it, and the reason; one at a time.
func TestARefusedLinkIsLinkedByHand(t *testing.T) {
	fd := systemDesktopWith(t, outsideSystem())
	reason := "nodejs@22.12.0 is installed already: uninstall it first, or choose another name."
	fd.refused = map[string]string{
		"/home/u/.nvm/versions/node/v22.12.0": reason,
		"/home/u/.nvm/versions/node/v18.20.4": "18.20.4-nvm is an alias of nodejs@18.20.4",
	}
	root, tt := outsidePage(t, fd)
	press(t, root, tt, "", "Link all")
	press(t, root, tt, "", "Link")
	pairWaitFor(t, tt, "Link existing SDK")
	if !hasText(tt, reason) {
		t.Errorf("the dialog has no reason: %q", tt.Texts())
	}
	for _, value := range []string{"22.12.0-nvm", "/home/u/.nvm/versions/node/v22.12.0"} {
		if !hasField(root, value) {
			t.Errorf("no field of the dialog holds %q: %q", value, tt.Texts())
		}
	}
	if hasText(tt, "18.20.4-nvm is an alias of nodejs@18.20.4") {
		t.Error("two dialogs ask at once")
	}
	pairSavePicture(t, tt, "system-refused")
	// The name as proposed is sent, and then the second refusal is asked about.
	press(t, root, tt, "dialog", "Link")
	pairWaitUntil(t, tt, "the link by hand", func() bool { return len(fd.tasksStarted()) == 3 })
	want := remote.TaskRequest{Operation: remote.RequestLink, Sdk: "nodejs", Version: "22.12.0-nvm", Path: "/home/u/.nvm/versions/node/v22.12.0"}
	if got := fd.tasksStarted()[2]; got != want {
		t.Errorf("the link by hand is %+v, want %+v", got, want)
	}
	pairWaitFor(t, tt, "18.20.4-nvm is an alias of nodejs@18.20.4")
	settle(tt)
	if !hasField(root, "18.20.4-nvm-nvm") {
		t.Errorf("the second dialog proposes no name: %q", tt.Texts())
	}
}

// A plugin that the computer refuses to add with its SDKs says why.
func TestARefusedAddAndLinkSaysWhy(t *testing.T) {
	fd := systemDesktopWith(t, outsideSystem())
	fd.refused = map[string]string{"python": "Only plugins of the registry can be added from the browser with their SDKs."}
	root, tt := outsidePage(t, fd)
	press(t, root, tt, rowPyenv, "Add and link")
	pairWaitFor(t, tt, "Only plugins of the registry can be added from the browser with their SDKs.")
	if hasText(tt, "Link existing SDK") {
		t.Error("a refused plugin opens the dialog that links by hand")
	}
}

// While a task adds a plugin or links an install, its buttons wait.
func TestTheButtonsWaitWhileTheirTasksRun(t *testing.T) {
	fd := systemDesktopWith(t, outsideSystem())
	fd.taskList = `[{"id":1,"operation":"addPlugin","sdk":"python","status":"running","commandLine":"vfox add python","createdAt":"","log":[],"droppedLines":0},` +
		`{"id":2,"operation":"link","sdk":"golang","version":"1.23.4","status":"queued","commandLine":"","createdAt":"","log":[],"droppedLines":0}]`
	root, tt := outsidePage(t, fd)
	pairWaitUntil(t, tt, "the tasks", func() bool {
		tasks, _ := root.Service().Tasks().Value()
		return len(tasks) == 2
	})
	settle(tt)
	for _, n := range root.env.Reg.Nodes() {
		waits := n.Scope == rowGo && n.Name == "Link" || n.Name == "Add and link" || n.Name == "Add and link all"
		runs := n.Scope == rowNode22 && n.Name == "Link"
		if waits && n.Enabled || runs && !n.Enabled {
			t.Errorf("%q of %q is enabled %t", n.Name, n.Scope, n.Enabled)
		}
	}
}

// A computer that found nothing says so, with the way to add a plugin while none is
// added; what cannot be looked for stays under it.
func TestAComputerWithNothingElseSaysSo(t *testing.T) {
	nothing := remote.System{Vfox: remote.VfoxStatus{Availability: remote.AvailabilityReady, Version: "1.1.0"}, Outside: []remote.OutsideSDK{}}
	const body = "vfox+ looks where tools such as nvm, SDKMAN!, pyenv, Homebrew, apt and Scoop install SDKs, and asks the plugins."
	root, tt := outsidePage(t, systemDesktopWith(t, nothing))
	for _, text := range []string{"No other SDKs found", body, "Add plugin"} {
		if countText(root, text) != 1 {
			t.Errorf("the empty page has no %q: %q", text, shownTexts(root))
		}
	}
	pairSavePicture(t, tt, "system-empty")
	press(t, root, tt, "", "Add plugin")
	if page, ok := root.App().Top(); !ok || page.Kind != app.PagePlugins {
		t.Errorf("adding a plugin shows %+v", page)
	}
	nothing.Plugins = []remote.PluginDetection{{Plugin: "mvn2", State: remote.DetectionUnsupported}}
	root, _ = outsidePage(t, systemDesktopWith(t, nothing))
	for _, text := range []string{"No other SDKs found", "Plugins that cannot look", "mvn2"} {
		if countText(root, text) != 1 {
			t.Errorf("the page has no %q: %q", text, shownTexts(root))
		}
	}
	if countText(root, "Add plugin") != 0 || countText(root, "SDKs that other tools installed, which vfox can use where they are") != 1 {
		t.Errorf("the page of a computer with a plugin: %q", shownTexts(root))
	}
}

// A computer that still looks, with nothing yet, says that it looks.
func TestAComputerThatStillLooksSaysSo(t *testing.T) {
	looking := remote.System{
		Vfox: remote.VfoxStatus{Availability: remote.AvailabilityReady, Version: "1.1.0"}, Scanning: true,
		Outside: []remote.OutsideSDK{},
	}
	root, _ := outsidePage(t, systemDesktopWith(t, looking))
	if countText(root, "Looking…") != 1 || countText(root, "No other SDKs found") != 0 {
		t.Errorf("a computer that looks: %q", shownTexts(root))
	}
	looking.Plugins = []remote.PluginDetection{{Plugin: "java", State: remote.DetectionRunning}}
	root, _ = outsidePage(t, systemDesktopWith(t, looking))
	if countText(root, "Looking with java…") != 1 || countText(root, "Looking…") != 0 {
		t.Errorf("a plugin that looks: %q", shownTexts(root))
	}
}

// A look that failed is tried again, but for one that vfox cannot run on Windows.
func TestAFailedLookIsTriedAgain(t *testing.T) {
	fd := systemDesktopWith(t, outsideSystem())
	root, tt := outsidePage(t, fd)
	if got := buttons(root, "Retry"); got != 1 {
		t.Fatalf("%d buttons look again, want one, for java alone", got)
	}
	press(t, root, tt, "java", "Retry")
	pairWaitUntil(t, tt, "another look", func() bool { return slices.Equal(fd.detected(), []string{"java"}) })
}

// A page with more installs than it shows at once shows them whole SDK by SDK, and
// the others when asked.
func TestALongListOfSDKsIsShownAPageAtATime(t *testing.T) {
	system := remote.System{Vfox: remote.VfoxStatus{Availability: remote.AvailabilityReady, Version: "1.1.0"}}
	for _, plugin := range []string{"golang", "java", "nodejs"} {
		sdk := remote.OutsideSDK{Plugin: plugin, Added: true}
		for i := range 30 {
			sdk.Installs = append(sdk.Installs, remote.OutsideInstall{
				Version: fmt.Sprintf("1.%d", i), Name: fmt.Sprintf("1.%d", i), Path: fmt.Sprintf("/opt/%s/1.%d", plugin, i),
				Sources: []remote.InstallSource{{ID: "manual"}},
			})
		}
		system.Outside = append(system.Outside, sdk)
	}
	root, tt := outsidePage(t, systemDesktopWith(t, system))
	if countText(root, "nodejs") != 0 || buttons(root, "Link") != 60 || countText(root, "Show 30 more") != 1 {
		t.Fatalf("the first page: %d links", buttons(root, "Link"))
	}
	// Select all selects what is shown.
	press(t, root, tt, "", "Select all")
	if countText(root, "Link 60 selected") != 1 {
		t.Errorf("the installs shown are not selected: %q", shownTexts(root))
	}
	press(t, root, tt, "", "Show 30 more")
	if countText(root, "nodejs") != 1 || buttons(root, "Link") != 90 || countText(root, "Select all") != 1 {
		t.Errorf("the whole list: %d links", buttons(root, "Link"))
	}
}

// The overview counts the installs that vfox may link, and a computer with an older
// vfox+ those that its plugins find.
func TestTheOverviewCountsTheSDKsThatCanBeLinked(t *testing.T) {
	system := outsideSystem()
	tt := overviewPaired(t, systemDesktopWith(t, system))
	pairWaitFor(t, tt, "7 SDKs not managed by vfox")
	system.Outside = system.Outside[1:2]
	tt = overviewPaired(t, systemDesktopWith(t, system))
	pairWaitFor(t, tt, "1 SDK not managed by vfox")
	// Shared folders alone leave nothing to link.
	system.Outside = outsideSystem().Outside[3:4]
	system.Plugins = []remote.PluginDetection{{Plugin: "golang", State: remote.DetectionDone, Found: []remote.Detected{{Version: "1", Path: "/x"}}}}
	if got := unmanaged(system); got != 0 {
		t.Errorf("%d SDKs of shared folders alone", got)
	}
	system.Outside = nil
	if got := unmanaged(system); got != 1 {
		t.Errorf("%d SDKs of an older computer, want 1", got)
	}
}

// The page of a plugin without a version lists what it finds and the other installs
// of its SDK, which it links or installs with vfox instead.
func TestThePageOfAPluginListsTheOtherInstallsOfItsSDK(t *testing.T) {
	fake := detectFake(t)
	fake.System = &remote.System{Outside: []remote.OutsideSDK{
		{Plugin: "golang", Installs: []remote.OutsideInstall{{Version: "1.23.4", Name: "1.23.4", Path: "/usr/local/go"}}},
		{Plugin: "java", Added: true, Installs: []remote.OutsideInstall{
			{Version: "21.0.8", Name: "21.0.8", Path: "/usr/lib/jvm/21/", Sources: []remote.InstallSource{{ID: "system"}}},
			{Version: "11.0.25-zulu", Name: "11.0.25-zulu", Path: "/home/u/.sdkman/candidates/java/11.0.25-zulu", Sources: []remote.InstallSource{{ID: "sdkman", Name: "SDKMAN!"}}},
			{Version: "8.0.432", Path: "/usr", Sources: []remote.InstallSource{{ID: "apt", Name: "apt"}}, Shared: true},
		}},
	}}
	fake.Versions["java"] = []remote.AvailableVersion{{Version: "21.0.5"}, {Version: "8.0.432"}}
	root, tt := javaPage(t, fake)
	root.env.Reg.CollectText = true
	sdkWaitText(t, tt, "/home/u/.sdkman/candidates/java/11.0.25-zulu · SDKMAN!")
	sdkSettle(tt)
	for _, text := range []string{"Found on this computer", "21.0.8", "17.0.16", "11.0.25-zulu", "/usr · apt · Shared folder", sharedNote} {
		if countText(root, text) != 1 {
			t.Errorf("the page shows %q %d times; it shows %q", text, countText(root, text), shownTexts(root))
		}
	}
	if countText(root, "/usr/lib/jvm/21/ · System") != 0 || countText(root, "/usr/local/go") != 0 {
		t.Errorf("an install that the plugin reports, or of another SDK, shows again: %q", shownTexts(root))
	}
	sdkShot(t, tt, "page-outside")
	press(t, root, tt, "11.0.25-zulu, /home/u/.sdkman/candidates/java/11.0.25-zulu", "Link")
	sdkWait(t, tt, "the link is not queued", func() bool { return len(sdkTaskRequests(t, fake)) == 1 })
	want := remote.TaskRequest{
		Operation: remote.RequestLink, Sdk: "java", Version: "11.0.25-zulu", Path: "/home/u/.sdkman/candidates/java/11.0.25-zulu",
	}
	if got := sdkTaskRequests(t, fake)[0]; got != want {
		t.Errorf("the task is %+v, want %+v", got, want)
	}
	press(t, root, tt, "8.0.432, /usr", "Install with vfox")
	sdkWaitText(t, tt, "1 version")
	if page, ok := root.App().Top(); !ok || page != (app.Page{Kind: app.PageDownload, Name: "java", Search: "8.0.432"}) {
		t.Errorf("the page shown is %+v", page)
	}
	if !hasField(root, "8.0.432") || sdkHasText(tt, "21.0.5") {
		t.Errorf("the versions to download are not searched: %q", tt.Texts())
	}
}

// A plugin that cannot look lists the other installs of its SDK all the same, on its
// page and in the dialog that links one, and has the computer look for them again.
func TestAPluginThatCannotLookListsTheInstallsOfItsSDK(t *testing.T) {
	fake := detectFake(t)
	fake.Profiles["java"] = remote.Profile{Plugin: "java", Capabilities: &remote.Capabilities{Detect: false}}
	fake.System = &remote.System{Outside: []remote.OutsideSDK{{Plugin: "java", Added: true, Installs: []remote.OutsideInstall{
		{Version: "21.0.8", Name: "21.0.8", Path: "/usr/lib/jvm/21", Sources: []remote.InstallSource{{ID: "system"}}},
	}}}}
	root, tt := javaPage(t, fake)
	root.env.Reg.CollectText = true
	sdkWaitText(t, tt, "/usr/lib/jvm/21 · System")
	sdkSettle(tt)
	if !sdkHasText(tt, "Found on this computer") || sdkHasText(tt, "No versions installed yet.") {
		t.Errorf("the page of a plugin that cannot look: %q", tt.Texts())
	}
	asked := len(fake.Requests("GET", "/api/sdks/java/detect"))
	rescans := func() int { return len(fake.Requests("GET", "/api/system?refresh=true")) }
	if err := tt.Click("Refresh"); err != nil {
		t.Fatalf("Click(Refresh): %v", err)
	}
	sdkWait(t, tt, "the computer does not look again", func() bool { return rescans() == 1 })
	if asked != 0 || len(fake.Requests("GET", "/api/sdks/java/detect")) != 0 {
		t.Error("a plugin that cannot look is asked to look")
	}
	root.openLinkDialog("java")
	sdkSettle(tt)
	if !sdkHasText(tt, "Link one on this computer") || countText(root, "/usr/lib/jvm/21 · System") != 2 {
		t.Fatalf("the dialog that links one: %q", shownTexts(root))
	}
	sdkShot(t, tt, "dialog-outside")
	press(t, root, tt, "21.0.8, /usr/lib/jvm/21", "Link")
	sdkWait(t, tt, "the link is not queued", func() bool { return len(sdkTaskRequests(t, fake)) == 1 })
	sdkSettle(tt)
	tt.Frame()
	if sdkHasText(tt, "Link one on this computer") {
		t.Error("the dialog stays after the link")
	}
}

// The folders that two paths name are told apart as the computer writes them.
func TestPathsOfOneFolder(t *testing.T) {
	for _, test := range []struct {
		a, b string
		same bool
	}{
		{"/usr/local/go", "/usr/local/go/", true},
		{"/usr/local/go", "/usr/local/Go", false},
		{`C:\Program Files\Go`, `c:/program files/go\`, true},
		{`\\server\share\go`, `\\Server\Share\Go`, true},
		{`C:\Go`, `D:\Go`, false},
		{"/", "/", true},
		{"/", "", false},
		{"/opt/a\\b", "/opt/a/b", false},
	} {
		if got := samePath(test.a, test.b); got != test.same {
			t.Errorf("samePath(%q, %q) = %t", test.a, test.b, got)
		}
	}
}

// The name that the dialog that links by hand proposes is that of the install, or
// its version, with what installed it first.
func TestTheNameThatLinkingByHandProposes(t *testing.T) {
	source := func(ids ...string) []remote.InstallSource {
		var sources []remote.InstallSource
		for _, id := range ids {
			sources = append(sources, remote.InstallSource{ID: id})
		}
		return sources
	}
	for _, test := range []struct {
		install remote.OutsideInstall
		want    string
	}{
		{remote.OutsideInstall{Name: "21.0.8", Sources: source("sdkman", "system")}, "21.0.8-sdkman"},
		{remote.OutsideInstall{Version: "21.0.8", Sources: source("vfox")}, "21.0.8-system"},
		{remote.OutsideInstall{Name: "system", Sources: source("manual")}, "system-manual"},
		{remote.OutsideInstall{Name: "3.1"}, "3.1-system"},
		{remote.OutsideInstall{Sources: source("apt")}, "apt"},
	} {
		if got := handName(test.install); got != test.want {
			t.Errorf("handName(%+v) = %q, want %q", test.install, got, test.want)
		}
	}
}

// The sources come with the most installs first, ties as they appear, and the
// groups of a page are shown whole.
func TestTheSourcesAndTheGroupsOfThePage(t *testing.T) {
	outside := outsideSystem().Outside
	var ids []string
	for _, source := range systemSources(outside) {
		ids = append(ids, fmt.Sprintf("%s=%d", source.id, source.count))
	}
	want := []string{"nvm=2", "apt=2", "golang-org=1", "pyenv=1", "conda=1", "manual=1", "installer=1"}
	if !reflect.DeepEqual(ids, want) {
		t.Errorf("the sources are %q, want %q", ids, want)
	}
	// An install of two sources counts for each, and a source named twice once.
	twice := []remote.OutsideSDK{{Plugin: "java", Installs: []remote.OutsideInstall{{Sources: []remote.InstallSource{
		{ID: "sdkman"}, {ID: "system"}, {ID: "sdkman"},
	}}}}}
	if got := systemSources(twice); len(got) != 2 || got[0].count != 1 || got[1].count != 1 {
		t.Errorf("the sources of one install are %+v", got)
	}
	groups := systemGroups(outside, "")
	if len(groups) != 4 {
		t.Fatalf("%d groups, want those of the four SDKs with installs", len(groups))
	}
	for limit, want := range map[int][2]int{1: {1, 8}, 2: {2, 5}, 4: {2, 5}, 5: {3, 4}, 6: {4, 0}, 50: {4, 0}} {
		shown, rest := systemShown(groups, limit)
		if len(shown) != want[0] || rest != want[1] {
			t.Errorf("a page of %d shows %d groups and hides %d installs, want %d and %d", limit, len(shown), rest, want[0], want[1])
		}
	}
}

// The labels of the sources that every client names in its own words follow the
// language.
func TestTheSourcesAreNamedInTheLanguageOfThePhone(t *testing.T) {
	t.Cleanup(func() { i18n.SetLanguage(i18n.English) })
	for _, test := range []struct {
		language i18n.Language
		names    []string
	}{
		{i18n.English, []string{"System", "Installed by hand", "Installer", "Plugin", "apt", "nvm", "cargo"}},
		{i18n.Chinese, []string{"系统", "手动安装", "安装程序", "插件发现", "apt", "nvm", "cargo"}},
	} {
		i18n.SetLanguage(test.language)
		var names []string
		for _, source := range []remote.InstallSource{
			{ID: "system"}, {ID: "manual"}, {ID: "installer"}, {ID: "vfox"}, {ID: "apt", Name: "apt"}, {ID: "nvm", Name: "nvm"}, {ID: "cargo"},
		} {
			names = append(names, sourceLabel(source))
		}
		if !reflect.DeepEqual(names, test.names) {
			t.Errorf("%s: the sources are named %q, want %q", test.language, names, test.names)
		}
	}
}

// A computer with an older vfox+ is shown as before, with a retry for a look that
// failed.
func TestAnOlderComputerKeepsItsListOfTheSDKs(t *testing.T) {
	fd := newPairDesktop(t)
	body, err := json.Marshal(remote.System{
		Vfox: remote.VfoxStatus{Availability: remote.AvailabilityReady, Version: "1.1.0"},
		Plugins: []remote.PluginDetection{
			{Plugin: "golang", State: remote.DetectionDone, Found: []remote.Detected{{Version: "1.26.4", Path: "/opt/go"}}},
			{Plugin: "java", State: remote.DetectionFailed, Error: "cannot look"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	// An older computer says nothing of outside.
	fd.system = strings.Replace(string(body), `,"outside":null`, "", 1)
	if strings.Contains(fd.system, "outside") {
		t.Fatalf("the answer names outside: %s", fd.system)
	}
	root, tt := outsidePage(t, fd)
	for _, text := range []string{"golang 1.26.4", "/opt/go", "Looking failed", "cannot look"} {
		if countText(root, text) != 1 {
			t.Errorf("the page has no %q: %q", text, shownTexts(root))
		}
	}
	press(t, root, tt, "java", "Retry")
	pairWaitUntil(t, tt, "another look", func() bool { return len(fd.detected()) == 1 })
}
