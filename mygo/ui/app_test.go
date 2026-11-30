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

package ui

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	mui "github.com/egoist/mygo/ui"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/i18n"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/internal/fakeshells"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/state"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

func (ta *testApp) item(name string) { ta.t.Helper(); ta.click(kit.RoleListItem, name) }

// openRegistry goes to the registry of the plugins, in the toolchain.
func (ta *testApp) openRegistry() {
	ta.t.Helper()
	ta.button("Toolchain")
	ta.button("Add plugin")
}

// openTasks shows the list of the tasks, as the dock and the overview do.
func (ta *testApp) openTasks() {
	ta.t.Helper()
	ta.app.showTasks()
	ta.settle()
}

// buttonNear clicks the button in the list item that is called row.
func (ta *testApp) buttonNear(row, name string) {
	ta.t.Helper()
	for _, n := range ta.nodes() {
		if n.Role == kit.RoleButton && n.Name == name && n.Scope == row {
			n.Click()
			ta.settle()
			return
		}
	}
	ta.t.Fatalf("no button %q next to %q: %q", name, row, ta.texts())
}

// fieldIn finds the text field of the list item with the name.
func (ta *testApp) fieldIn(name string) (*kit.Node, bool) {
	for _, n := range ta.nodes() {
		if n.Role == kit.RoleTextField && n.Scope == name {
			return n, true
		}
	}
	return nil, false
}

// fill puts text into a field and lets the interface react.
func (ta *testApp) fill(n *kit.Node, text string, submit bool) {
	ta.t.Helper()
	if n == nil || n.Fill == nil {
		ta.t.Fatalf("nothing to fill in (%q)", ta.texts())
	}
	n.Fill(text, submit)
	ta.settle()
}

func TestTheOverviewShowsWhatIsInUseAndItsShells(t *testing.T) {
	ta := defaultApp(t)
	ta.button("List")
	ta.until("the shells", func() bool { return ta.text("Terminals") && ta.text("Bash 5.2.37") })
	for _, text := range []string{"Overview", "In use", "maven", "nodejs"} {
		ta.mustText(text)
	}
	if !ta.text("vfox 1.1.0 · /usr/bin/vfox") {
		t.Errorf("the subtitle names the version and the executable: %q", ta.texts())
	}
	// The counts of what the lists hold, and the shortcuts to what the navigation reaches, are not on the page.
	for _, text := range []string{"Installed versions", "Add more SDKs", "vfox documentation"} {
		if ta.text(text) {
			t.Errorf("the overview says %q", text)
		}
	}
	// A shell shows how it is activated once it is opened.
	if ta.text(`eval "$(vfox activate bash)"`) {
		t.Error("a shell that is not open shows its activation")
	}
	ta.button("How to activate Bash")
	ta.mustText("Add this line to /home/u/.bashrc so that new shells use the versions chosen here.")
	ta.mustText(`eval "$(vfox activate bash)"`)
	ta.button("Copy")
	if len(ta.desktop.copied) != 1 || ta.desktop.copied[0] != `eval "$(vfox activate bash)"` {
		t.Errorf("the activation command is copied, got %q", ta.desktop.copied)
	}
	ta.mustText("Copied to the clipboard")
	ta.snapshot("overview")
	// The other shells say where they are activated, and close the one open.
	ta.button("How to activate Zsh")
	ta.mustText("Activated in /home/u/.zshrc")
	if ta.text(`eval "$(vfox activate bash)"`) {
		t.Error("two shells are open")
	}
	ta.button("Refresh")
	ta.until("the SDKs to be listed again", func() bool { return len(ta.runner.Calls("list")) >= 2 })
}

// Activating a shell asks first, saying which file changes, writes it, and the
// shell then says that vfox is activated.
func TestTheOverviewActivatesAShellOnceAsked(t *testing.T) {
	ta := defaultApp(t)
	ta.until("the shells", func() bool { return ta.text("Bash 5.2.37") })
	ta.button("Activate")
	ta.mustText("Activate vfox in Bash?")
	ta.mustText("vfox+ adds this line to the end of /home/u/.bashrc. Nothing else in it changes.")
	ta.mustText(`eval "$(vfox activate bash)"`)
	ta.snapshot("shell-activate")
	finder, ok := ta.shells(env.LocalID).(*fakeshells.Finder)
	if !ok || len(finder.Activated()) != 0 {
		t.Fatalf("the shell was activated before the question was answered: %v", finder)
	}
	ta.button("Activate")
	ta.until("the activation", func() bool { return ta.text("Activated: new windows of Bash use the versions chosen here.") })
	if got := finder.Activated(); !reflect.DeepEqual(got, []string{"bash:/usr/bin/bash"}) {
		t.Errorf("activated %q", got)
	}
	ta.until("the shells after it", func() bool { _, again := ta.find(kit.RoleListItem, "Bash 5.2.37, Activated"); return again })
	// A failure says why.
	finder.Fail(errors.New("the file is read only"))
	ta.button("Activate")
	ta.button("Activate")
	ta.until("the failure", func() bool {
		return ta.text("Cannot activate vfox in Nushell 0.109.1: the file is read only") || ta.text("Cannot activate vfox in Nushell: the file is read only")
	})
}

func TestTheOverviewOfWindowsListsItsShells(t *testing.T) {
	ta := newTestAppOn(t, "windows", testsupport.FixtureRunner(), windowWidth, windowHeight, settings.NewMemorySettingsStore(settings.DefaultSettings()))
	ta.start()
	ta.until("the shells", func() bool { return ta.text("Ubuntu (WSL)") })
	for _, text := range []string{"PowerShell 7 7.5.4", "Windows PowerShell 5.1", "Command Prompt", "Git Bash 2.51.0"} {
		ta.mustText(text)
	}
	ta.snapshot("overview-windows-shells")
	// cmd needs no activation for the global versions, and says how Clink activates it.
	ta.button("How to activate Command Prompt")
	ta.mustText("Only global versions reach cmd; project and session versions need Clink.")
	ta.mustText("Run this to find the scripts folder, put clink_vfox.lua into it and restart Clink.")
	ta.mustText("clink info | findstr scripts")
	ta.button("Get clink_vfox.lua")
	if want := []string{"https://github.com/version-fox/vfox/blob/main/internal/shell/clink_vfox.lua"}; !reflect.DeepEqual(ta.desktop.opened, want) {
		t.Errorf("the script of vfox for Clink is opened, got %q", ta.desktop.opened)
	}
	// Git Bash says what login shells and its window need.
	ta.button("How to activate Git Bash")
	ta.mustText(`Login shells do not read ~/.bashrc. Add this line to C:\Users\u\.bash_profile:`)
	ta.mustText(`test -f ~/.bashrc && . ~/.bashrc`)
}

// The shells that are not there are offered after those that are, folded away, with
// their official pages and the commands that install them.
func TestTheOverviewOffersTheShellsThatAreNotThere(t *testing.T) {
	ta := defaultApp(t)
	ta.until("the shells", func() bool { return ta.text("More shells") })
	ta.mustText("fish, PowerShell")
	if ta.text("sudo apt install fish") {
		t.Error("the shells that are not there are shown before a person asks")
	}
	ta.item("More shells, fish, PowerShell")
	ta.mustText("sudo apt install fish")
	ta.mustText("Installed from Microsoft's package repository")
	ta.reveal(kit.RoleButton, "More shells")
	ta.reveal(kit.RoleButton, "Download")
	ta.snapshot("overview-more-shells")
	ta.buttonNear("fish", "Download")
	ta.buttonNear("PowerShell", "Download")
	if want := []string{
		"https://fishshell.com/", "https://learn.microsoft.com/powershell/scripting/install/install-ubuntu",
	}; !reflect.DeepEqual(ta.desktop.opened, want) {
		t.Errorf("the official pages are opened, got %q", ta.desktop.opened)
	}
	ta.buttonNear("fish", "Copy")
	if !reflect.DeepEqual(ta.desktop.copied, []string{"sudo apt install fish"}) {
		t.Errorf("the command is copied, got %q", ta.desktop.copied)
	}
	ta.mustText("Copied to the clipboard")
	// A press folds them away again.
	ta.button("More shells")
	if ta.text("sudo apt install fish") {
		t.Error("the shells stay open")
	}
}

// Windows offers Nushell, and Clink for the Command Prompt that is without it,
// with what vfox needs of them.
func TestTheOverviewOfWindowsOffersTheShellsThatAreNotThere(t *testing.T) {
	ta := newTestAppOn(t, "windows", testsupport.FixtureRunner(), windowWidth, windowHeight, settings.NewMemorySettingsStore(settings.DefaultSettings()))
	ta.start()
	ta.until("the shells", func() bool { return ta.text("More shells") })
	ta.button("More shells")
	for _, text := range []string{
		"Nushell, Clink", "winget install Nushell.Nushell", "Version 0.106.0 or newer",
		"For Command Prompt · Version 1.3.10 or newer", "winget install --id chrisant996.Clink -e",
	} {
		ta.mustText(text)
	}
	ta.reveal(kit.RoleButton, "Download")
	ta.snapshot("overview-windows-more-shells")
	ta.buttonNear("Clink", "Download")
	if want := []string{"https://chrisant996.github.io/clink/"}; !reflect.DeepEqual(ta.desktop.opened, want) {
		t.Errorf("the page of Clink is opened, got %q", ta.desktop.opened)
	}
}

// The tester draws in memory, as a window does where no GPU works, and the transitions
// that scale then only fade (kit.Env.Software).
func TestAWindowDrawnByTheCPUTellsItsTransitionsToOnlyFade(t *testing.T) {
	ta := defaultApp(t)
	if !ta.app.env.Software {
		t.Error("the painter says that nothing accelerates the frame, and the environment follows it")
	}
}

func TestTheDefaultSdkIsTheFirstInUseOrElseTheFirst(t *testing.T) {
	sdks := []core.InstalledSdk{{Name: "a"}, {Name: "b", HasCurrent: true}, {Name: "c", HasCurrent: true}}
	if got := defaultSdk(sdks); got != "b" {
		t.Errorf("the plugin in use is open: %q", got)
	}
	if got := defaultSdk(sdks[:1]); got != "a" {
		t.Errorf("with none in use, the first is open: %q", got)
	}
}

func TestTheToolchainOpensAPluginNextToTheListAndTheChoiceOfTheUserWins(t *testing.T) {
	ta := defaultApp(t)
	ta.button("Toolchain")
	// Nothing was chosen: the first plugin that has a version in use is open, and is the one that the list marks.
	ta.mustText("Versions (2)")
	ta.until("the details of maven", func() bool { return ta.app.pages.detail != nil && ta.app.pages.detail.name == "maven" })
	if ta.app.shell.selectedSdk != "" {
		t.Errorf("the page opens a plugin without making it the choice: %q", ta.app.shell.selectedSdk)
	}
	ta.item("nodejs")
	ta.until("the details of nodejs", func() bool { return ta.app.pages.detail != nil && ta.app.pages.detail.name == "nodejs" })
	if ta.app.shell.selectedSdk != "nodejs" {
		t.Errorf("the choice is kept: %q", ta.app.shell.selectedSdk)
	}
}

func TestTheRailNavigatesBetweenThePages(t *testing.T) {
	ta := defaultApp(t)
	for _, page := range [][2]string{
		{"Projects", "No projects yet"}, {"Toolchain", "Versions (2)"}, {"Settings", "Appearance"}, {"Overview", "In use"},
	} {
		ta.button(page[0])
		ta.mustText(page[1])
	}
	// The registry of the plugins is a page of the toolchain, which its back button returns to.
	ta.openRegistry()
	ta.until("the registry", func() bool { return ta.app.model().Registry.HasValue() })
	ta.settle()
	ta.mustText("Add from source…")
	ta.button("Back")
	ta.mustText("Versions (2)")
	// So does choosing the toolchain in the rail.
	ta.openRegistry()
	ta.button("Toolchain")
	ta.mustText("Versions (2)")
	// The list of the tasks is over the page that it was opened from.
	ta.openTasks()
	ta.mustText("Nothing is running")
	ta.button("Back")
	ta.mustText("Versions (2)")
	// The menu button shows the labels.
	ta.button("Show labels")
	if !ta.app.workspace.Settings.Settings().RailExpanded {
		t.Error("the rail is expanded")
	}
	ta.snapshot("rail-expanded")
	ta.button("Hide labels")
	if ta.app.workspace.Settings.Settings().RailExpanded {
		t.Error("the rail is collapsed again")
	}
}

func TestTheDockShowsTheWorkUntilAFailureIsSeen(t *testing.T) {
	runner := testsupport.FixtureRunner()
	process := testsupport.NewFakeRunningProcess()
	runner.OnStart("install --yes maven@3.9.16", func() *testsupport.FakeRunningProcess { return process })
	ta := newTestApp(t, runner, windowWidth, windowHeight, settings.NewMemorySettingsStore(settings.DefaultSettings()))
	ta.start()
	command, err := ta.app.model().Cli.Install("maven", "3.9.16")
	if err != nil {
		t.Fatal(err)
	}
	running := ta.app.model().Run(command)
	ta.settle()
	// The overview shows the work itself.
	ta.mustText("Activity")
	if _, ok := ta.find(kit.RoleButton, "View"); ok {
		t.Errorf("the overview has a dock: %q", ta.texts())
	}
	ta.button("Toolchain")
	process.WriteStderr("\rDownloading...  42% [===>  ]\r")
	ta.until("the progress", func() bool { progress, ok := running.Progress(); return ok && progress == 0.42 })
	ta.settle()
	ta.mustText("Install maven@3.9.16")
	ta.mustText("Downloading… 42%")
	ta.snapshot("dock")
	ta.button("View")
	ta.mustText("Downloading… 42%")
	ta.button("Back")
	ta.mustText("Versions (2)")
	process.Exit(1)
	ta.until("the failure", func() bool { return running.Status() == state.TaskFailed })
	ta.settle()
	ta.mustText("Install maven@3.9.16: failed")
	ta.snapshot("dock-failed")
	// The dock closes on its spring, and goes on saying the failure meanwhile.
	ta.tester.SetPreferences(mui.Preferences{TextScale: 1})
	ta.settle()
	ta.click(kit.RoleButton, "Dismiss")
	if ta.app.news() != nil {
		t.Error("a failure that was dismissed is still news")
	}
	ta.settle()
	if ta.text("Install maven@3.9.16: failed") {
		t.Errorf("the dock stays: %q", ta.texts())
	}
}

func TestTheSdkPageSearchesAndShowsTheVersionsOfThePluginThatWasChosen(t *testing.T) {
	ta := defaultApp(t)
	ta.button("Toolchain")
	for _, text := range []string{"maven", "mvn2", "nodejs", "In use: 24.11.1\n2 versions installed", "No version in use\nNo version installed"} {
		ta.mustText(text)
	}
	ta.snapshot("toolchain-list")
	ta.item("nodejs")
	ta.until("the plugin information", func() bool { _, ok := ta.app.detailFor("nodejs").controller.Info.Value(); return ok })
	ta.settle()
	for _, text := range []string{"Node.js runtime environment.", "Versions (2)", "24.11.1", "22.21.0", "Global", "Plugin 0.5.4"} {
		ta.mustText(text)
	}
	ta.snapshot("toolchain")
	// The search narrows the list of plugins.
	ta.app.pages.sdksQuery = "mvn"
	ta.settle()
	if ta.text("In use: 24.11.1\n2 versions installed") && ta.app.shell.selectedSdk == "" {
		t.Error("the search hides the other plugins")
	}
	ta.app.pages.sdksQuery = "zzz"
	ta.settle()
	ta.mustText("No plugin matches “zzz”.")
	ta.app.pages.sdksQuery = ""
	ta.settle()
	// Using another version.
	ta.button("Use")
	ta.until("the use task", func() bool { return len(ta.app.model().Tasks.Tasks()) == 1 })
	if got := ta.app.model().Tasks.Tasks()[0].Command.Operation; got != vfox.OperationUse {
		t.Errorf("got %v", got)
	}
	ta.until("the task to finish", func() bool { return ta.app.model().Tasks.ActiveCount() == 0 })
	if got := ta.app.model().Tasks.Tasks()[0].Status(); got != state.TaskSucceeded {
		t.Errorf("got %v", got)
	}
}

func TestTheVersionsThatCanBeInstalledAreFilteredAndInstalled(t *testing.T) {
	ta := defaultApp(t)
	ta.button("Toolchain")
	ta.item("nodejs")
	ta.button("Add version")
	ta.until("the versions", func() bool { return ta.app.detailFor("nodejs").controller.Versions.HasValue() })
	ta.settle()
	ta.mustText("877 versions")
	ta.snapshot("available")
	d := ta.app.detailFor("nodejs")
	d.controller.SetQuery("24.11.0")
	ta.settle()
	ta.mustText("1 version")
	ta.button("Installed")
	if d.controller.Filter() != state.VersionFilterInstalled {
		t.Errorf("got %v", d.controller.Filter())
	}
	d.controller.SetFilter(state.VersionFilterAll)
	ta.settle()
	node, ok := ta.find(kit.RoleButton, "Install")
	if !ok {
		t.Fatalf("no Install button: %q", ta.texts())
	}
	node.Click()
	ta.until("the installation", func() bool { return len(ta.runner.Calls("install --yes nodejs@24.11.0")) == 1 })
	ta.until("the task to finish", func() bool { return ta.app.model().Tasks.ActiveCount() == 0 })
	ta.settle()
}

func TestTheFilterFieldOfTheVersionsTakesTheTextTheUserTypes(t *testing.T) {
	ta := defaultApp(t)
	ta.button("Toolchain")
	ta.item("nodejs")
	ta.button("Add version")
	ta.until("the versions", func() bool { return ta.app.detailFor("nodejs").controller.Versions.HasValue() })
	ta.settle()
	field, ok := ta.find(kit.RoleTextField, "Filter versions")
	if !ok {
		t.Fatalf("no filter field: %q", ta.texts())
	}
	ta.fill(field, "22.21.0", false)
	ta.mustText("1 version")
	if got := ta.app.detailFor("nodejs").controller.Query(); got != "22.21.0" {
		t.Errorf("got %q", got)
	}
	// The filter that the user typed in stays while the page is built again.
	ta.settle()
	if field, _ = ta.find(kit.RoleTextField, "Filter versions"); field.Value() != "22.21.0" {
		t.Errorf("the field holds %q", field.Value())
	}
}

func TestRemovingAPluginAsksForConfirmationFirst(t *testing.T) {
	ta := defaultApp(t)
	ta.button("Toolchain")
	ta.item("maven")
	ta.settle()
	ta.click(kit.RoleButton, "More actions")
	ta.click(kit.RoleMenuItem, "Remove plugin")
	ta.mustText("Remove maven?")
	ta.mustText("The plugin and its 2 installed versions will be deleted.")
	ta.snapshot("dialog-remove")
	if n := len(ta.runner.Calls("remove")); n != 0 {
		t.Fatalf("nothing is removed before the user confirms: %d", n)
	}
	ta.button("Cancel")
	ta.settle()
	if ta.app.env.HasDialog() {
		t.Error("the dialog closes")
	}
	ta.click(kit.RoleButton, "More actions")
	ta.click(kit.RoleMenuItem, "Remove plugin")
	ta.button("Remove")
	ta.until("the removal", func() bool { return len(ta.runner.Calls("remove --yes maven")) == 1 })
	if ta.app.shell.selectedSdk != "" {
		t.Error("the page leaves the plugin that is removed")
	}
}

func TestVersionsAreUninstalledAfterAConfirmation(t *testing.T) {
	ta := defaultApp(t)
	ta.button("Toolchain")
	ta.item("nodejs")
	ta.settle()
	ta.click(kit.RoleButton, "More actions for 22.21.0")
	ta.click(kit.RoleMenuItem, "Uninstall")
	ta.mustText("Uninstall nodejs 22.21.0?")
	ta.mustText("The files of this version will be deleted.")
	ta.button("Uninstall")
	ta.until("the uninstallation", func() bool { return len(ta.runner.Calls("uninstall")) == 1 })
	// The version that is in use warns that vfox switches to another.
	ta.click(kit.RoleButton, "More actions for 24.11.1")
	ta.click(kit.RoleMenuItem, "Uninstall")
	ta.mustText("This version is in use. After it is deleted, vfox switches to another installed version, if there is one.")
	ta.button("Cancel")
	ta.settle()
}

func TestUsingAVersionInAProjectAsksForTheDirectory(t *testing.T) {
	ta := defaultApp(t)
	ta.button("Toolchain")
	ta.item("nodejs")
	ta.settle()
	ta.click(kit.RoleButton, "More ways to use this version")
	ta.click(kit.RoleMenuItem, "Use in a project…")
	ta.mustText("Use nodejs 22.21.0 in a project")
	field, ok := ta.find(kit.RoleTextField, "Project directory")
	if !ok {
		t.Fatalf("no field: %q", ta.texts())
	}
	ta.fill(field, "/does/not/exist", true)
	ta.mustText("Choose an existing directory.")
	directory := t.TempDir()
	field, _ = ta.find(kit.RoleTextField, "Project directory")
	ta.fill(field, directory, true)
	ta.until("vfox to be told", func() bool { return len(ta.runner.Calls("use")) >= 1 })
	for _, call := range ta.runner.Calls("use") {
		if call.WorkingDirectory == directory && strings.Contains(strings.Join(call.Arguments, " "), "--project") {
			return
		}
	}
	t.Errorf("the version is used in the project: %v", ta.runner.Calls("use"))
}

func TestTheProjectDirectoryCanBeChosenWithTheChooser(t *testing.T) {
	ta := defaultApp(t)
	ta.desktop.chosen = t.TempDir()
	ta.button("Toolchain")
	ta.item("nodejs")
	ta.settle()
	ta.click(kit.RoleButton, "More ways to use this version")
	ta.click(kit.RoleMenuItem, "Use in a project…")
	ta.button("Browse…")
	ta.until("the chooser", func() bool { return len(ta.desktop.asked) == 1 })
	if options := ta.desktop.asked[0]; !options.Directory {
		t.Errorf("the chooser asks for a directory: %+v", options)
	}
	ta.until("the directory in the field", func() bool {
		field, ok := ta.find(kit.RoleTextField, "Project directory")
		return ok && field.Value() == ta.desktop.chosen
	})
}

func TestThePluginRegistryListsAndAddsPlugins(t *testing.T) {
	ta := defaultApp(t)
	ta.openRegistry()
	ta.until("the registry", func() bool { return ta.app.model().Registry.HasValue() })
	ta.settle()
	ta.mustText("dotnet")
	ta.mustText("version-fox/vfox-dotnet")
	ta.snapshot("plugins")
	// The filter and the search narrow the grid.
	ta.button("Community")
	if ta.app.pages.pluginsFilter != filterCommunity {
		t.Errorf("got %q", ta.app.pages.pluginsFilter)
	}
	ta.app.pages.pluginsFilter = filterAll
	ta.app.pages.pluginsQuery = "nothing like this"
	ta.settle()
	ta.mustText("No plugin matches your search.")
	ta.app.pages.pluginsQuery = ""
	ta.settle()
	add, ok := ta.find(kit.RoleButton, "Add")
	if !ok {
		t.Fatalf("no Add button: %q", ta.texts())
	}
	add.Click()
	ta.until("the plugin to be added", func() bool { return len(ta.runner.Calls("add ")) >= 1 })
	ta.settle()
	// Adding from a source takes a dialog, which refuses an empty source and a
	// name that is not valid.
	ta.button("Add from source…")
	ta.mustText("Add a plugin from source")
	ta.snapshot("dialog-source")
	ta.button("Add plugin")
	ta.mustText("Enter a URL or a path.")
	source, _ := ta.find(kit.RoleTextField, "Source")
	ta.fill(source, "https://example.com/p.zip", false)
	alias, _ := ta.find(kit.RoleTextField, "Name (optional)")
	ta.fill(alias, "-bad name", false)
	ta.button("Add plugin")
	ta.mustText("Use letters, digits, dots, dashes and underscores only.")
	alias, _ = ta.find(kit.RoleTextField, "Name (optional)")
	ta.fill(alias, "mine", false)
	ta.button("Add plugin")
	ta.until("the plugin to be added from the source", func() bool {
		for _, call := range ta.runner.Calls("add --source https://example.com/p.zip") {
			if strings.HasSuffix(strings.Join(call.Arguments, " "), "--alias mine") {
				return true
			}
		}
		return false
	})
	ta.button("Back")
	ta.button("Update all plugins")
	ta.until("the update", func() bool { return len(ta.runner.Calls("update --all")) == 1 })
}

func TestTasksShowTheirStateAndOutput(t *testing.T) {
	runner := testsupport.FixtureRunner()
	process := testsupport.NewFakeRunningProcess()
	runner.OnStart("install --yes maven@3.9.16", func() *testsupport.FakeRunningProcess { return process })
	runner.On("update java", core.ProcessOutput{ExitCode: 1, Stderr: "java plugin not installed\n"})
	ta := newTestApp(t, runner, windowWidth, windowHeight, settings.NewMemorySettingsStore(settings.DefaultSettings()))
	ta.start()
	command, err := ta.app.model().Cli.Install("maven", "3.9.16")
	if err != nil {
		t.Fatal(err)
	}
	running := ta.app.model().Run(command)
	update, err := ta.app.model().Cli.UpdatePlugin("java")
	if err != nil {
		t.Fatal(err)
	}
	queued := ta.app.model().Run(update)
	ta.openTasks()
	ta.mustText("Install maven@3.9.16")
	ta.mustText("Update plugin java")
	ta.mustText("Waiting")
	process.WriteStderr("\rDownloading...  42% [===>  ]\r")
	process.WriteStdout("Preinstalling maven@3.9.16...\n")
	ta.until("the progress", func() bool { progress, ok := running.Progress(); return ok && progress == 0.42 })
	ta.settle()
	ta.mustText("Downloading… 42%")
	ta.buttonNear("Install maven@3.9.16", "Show output")
	ta.mustText("$ vfox install --yes maven@3.9.16\nPreinstalling maven@3.9.16...")
	ta.snapshot("tasks")
	ta.button("Copy output")
	if len(ta.desktop.copied) != 1 || !strings.Contains(ta.desktop.copied[0], "Preinstalling") {
		t.Errorf("got %q", ta.desktop.copied)
	}
	process.Exit(0)
	ta.until("the tasks", func() bool { return ta.app.model().Tasks.ActiveCount() == 0 })
	ta.settle()
	ta.mustText("Done")
	if queued.Status() != state.TaskFailed {
		t.Fatalf("got %v", queued.Status())
	}
	ta.mustText("Failed · java plugin not installed")
	// A failure can be tried again, and finished tasks cleared.
	ta.button("Retry")
	ta.until("the retry", func() bool { return len(ta.runner.Calls("update java")) == 2 })
	ta.until("the retry to finish", func() bool { return ta.app.model().Tasks.ActiveCount() == 0 })
	ta.button("Clear finished")
	ta.settle()
	ta.mustText("Nothing is running")
}

func TestSnackbarsAnnounceFinishedTasksAndFailuresStay(t *testing.T) {
	runner := testsupport.FixtureRunner()
	runner.On("update java", core.ProcessOutput{ExitCode: 1, Stderr: "java plugin not installed\n"})
	ta := newTestApp(t, runner, windowWidth, windowHeight, settings.NewMemorySettingsStore(settings.DefaultSettings()))
	ta.start()
	update, _ := ta.app.model().Cli.UpdatePlugin("java")
	ta.app.model().Run(update)
	ta.until("the announcement", func() bool {
		ta.app.runPending()
		return ta.text("Update plugin java: failed\njava plugin not installed")
	})
	ta.settle()
	ta.snapshot("snackbar")
	ta.button("View")
	if ta.app.shell.destination != destTasks {
		t.Error("the action of the snack bar leads to the tasks")
	}
	ta.mustText("Failed · java plugin not installed")
}

// The field of the environment variables was as wide as the line of help above it, and was narrower when the line was shorter, which
// no census counts: the example in it broke after "https:".
func TestTheFieldOfTheEnvironmentHasAWidthOfItsOwnAndNotTheOneOfTheHelpAboveIt(t *testing.T) {
	ta := newTestApp(t, testsupport.FixtureRunner(), 1280, 1600, settings.NewMemorySettingsStore(settings.DefaultSettings()))
	ta.start()
	ta.button("Settings")
	ta.until("the vfox configuration", func() bool { return ta.app.model().VfoxConfig.HasValue() })
	ta.settle()
	width := func() float32 {
		field, ok := ta.find(kit.RoleTextField, "VFOX_NODEJS_MIRROR=https://npmmirror.com/mirrors/node")
		if !ok {
			t.Fatal("the field of the environment variables is not on the screen")
		}
		return field.Rect.W
	}
	if got := width(); got != environmentWidth {
		t.Errorf("the field is %v dp wide, want %v", got, float32(environmentWidth))
	}
	// The help above it is a different line in Chinese.
	ta.button("简体中文")
	ta.mustText("外观")
	ta.settle()
	if got := width(); got != environmentWidth {
		t.Errorf("in Chinese the field is %v dp wide, want %v", got, float32(environmentWidth))
	}
}

func TestSettingsChangeTheAppearanceTheLanguageAndTheEnvironment(t *testing.T) {
	store := settings.NewMemorySettingsStore(settings.DefaultSettings())
	ta := newTestApp(t, testsupport.FixtureRunner(), windowWidth, windowHeight, store)
	ta.start()
	ta.button("Settings")
	ta.until("the vfox configuration", func() bool { return ta.app.model().VfoxConfig.HasValue() })
	ta.settle()
	for _, text := range []string{"Appearance", "vfox", "vfox configuration", "Plugin registry", "About", "Source code", "Open-source licenses"} {
		ta.mustText(text)
	}
	ta.snapshot("settings")
	ta.button("Dark")
	if got := ta.app.workspace.Settings.Settings().Theme; got != settings.ThemeDark {
		t.Errorf("got %v", got)
	}
	if !ta.app.env.Theme.Dark {
		t.Error("the colours follow the theme")
	}
	ta.snapshot("settings-dark")
	ta.button("Accent color 3")
	current := ta.app.workspace.Settings.Settings()
	if current.UseSystemColor || current.SeedColor != seedColors[2] {
		t.Errorf("a colour was chosen: %#v", current)
	}
	ta.click(kit.RoleSwitch, "Use the desktop accent color")
	if !ta.app.workspace.Settings.Settings().UseSystemColor {
		t.Error("the switch turns the desktop colour back on")
	}
	ta.button("简体中文")
	ta.mustText("外观")
	ta.snapshot("settings-zh")
	ta.button("English")
	ta.mustText("Appearance")
	// Environment variables are validated before they are stored.
	field, _ := ta.find(kit.RoleTextField, "VFOX_NODEJS_MIRROR=https://npmmirror.com/mirrors/node")
	ta.fill(field, "A=1\nnot valid\nB=2", false)
	ta.button("Save")
	ta.mustText("Line 2 is not KEY=VALUE.")
	field, _ = ta.find(kit.RoleTextField, "VFOX_NODEJS_MIRROR=https://npmmirror.com/mirrors/node")
	ta.fill(field, "A=1\nB=2", false)
	ta.button("Save")
	if got := ta.app.workspace.Settings.Settings().ExtraEnvironment; got["A"] != "1" || got["B"] != "2" {
		t.Errorf("got %v", got)
	}
	ta.mustText("Saved")
	// The configuration of vfox is edited key by key.
	registry, ok := ta.fieldIn("Plugin registry")
	if !ok {
		t.Fatalf("no field for the registry: %q", ta.texts())
	}
	ta.fill(registry, "https://registry.example/", true)
	ta.until("the key to be set", func() bool { return len(ta.runner.Calls("config registry.address https://registry.example/")) == 1 })
	ta.click(kit.RoleSwitch, "Download through a proxy")
	ta.until("the switch to be saved", func() bool { return len(ta.runner.Calls("config proxy.enable")) >= 1 })
	// The licenses open in a dialog.
	ta.item("Open-source licenses")
	ta.mustText("Open-source licenses")
	ta.button("Close")
	ta.settle()
	ta.item("Source code")
	if len(ta.desktop.opened) != 1 || ta.desktop.opened[0] != linkRepository {
		t.Errorf("got %q", ta.desktop.opened)
	}
}

func TestTheVfoxExecutableCanBeChosenAndDetectedAgain(t *testing.T) {
	store := settings.NewMemorySettingsStore(settings.DefaultSettings())
	ta := newTestApp(t, testsupport.FixtureRunner(), windowWidth, windowHeight, store)
	ta.desktop.chosen = "/usr/local/bin/vfox"
	ta.start()
	ta.button("Settings")
	ta.settle()
	ta.button("Browse…")
	ta.until("the executable", func() bool {
		return ta.app.workspace.Settings.Settings().VfoxExecutable == "/usr/local/bin/vfox"
	})
	ta.settle()
	ta.button("Detect automatically")
	ta.until("the choice to be forgotten", func() bool { return ta.app.workspace.Settings.Settings().VfoxExecutable == "" })
}

func TestCompactWindowsGetTheBottomBarAndOnePaneAtATime(t *testing.T) {
	ta := newTestApp(t, testsupport.FixtureRunner(), 412, 800, settings.NewMemorySettingsStore(settings.DefaultSettings()))
	ta.start()
	ta.settle()
	ta.mustText("In use")
	ta.snapshot("compact-overview")
	ta.button("Toolchain")
	ta.mustText("nodejs")
	ta.item("nodejs")
	ta.settle()
	ta.mustText("Node.js runtime environment.")
	ta.snapshot("compact-detail")
	// The back button leads to the list again.
	ta.button("Back")
	ta.mustText("In use: 24.11.1\n2 versions installed")
	if !ta.app.env.Compact {
		t.Error("snack bars stay above the navigation bar")
	}
	// A wide window has the rail and two panes.
	ta.tester.SetSize(1400, windowHeight)
	ta.settle()
	if ta.app.env.Compact {
		t.Error("wide windows have a rail")
	}
}

func TestUnavailableVfoxShowsHowToFixIt(t *testing.T) {
	runner := testsupport.FixtureRunner()
	runner.SetMissingExecutable(true)
	ta := newTestApp(t, runner, windowWidth, windowHeight, settings.NewMemorySettingsStore(settings.DefaultSettings()))
	ta.app.workspace.Start()
	ta.until("vfox to be missing", func() bool { return ta.app.model().Vfox.Availability() == state.VfoxNotFound })
	ta.settle()
	ta.mustText("vfox is not installed")
	ta.snapshot("vfox-missing")
	ta.button("Installation guide")
	if len(ta.desktop.opened) != 1 || ta.desktop.opened[0] != linkVfoxInstall {
		t.Errorf("got %q", ta.desktop.opened)
	}
	ta.button("Retry")
	// Settings stay reachable, so that the executable can be chosen.
	ta.button("Settings")
	ta.mustText("Appearance")
	runner.SetMissingExecutable(false)
	runner.On("--version", core.ProcessOutput{Stdout: "hello"})
	ta.button("Overview")
	ta.button("Retry")
	ta.until("vfox to be broken", func() bool { return ta.app.model().Vfox.Availability() == state.VfoxBroken })
	ta.settle()
	ta.mustText("vfox does not respond")
}

func TestLoadingAndFailedListsOfSdks(t *testing.T) {
	runner := testsupport.FixtureRunner()
	gate := make(chan struct{})
	runner.OnDynamic("list", func() core.ProcessOutput {
		<-gate
		return core.ProcessOutput{ExitCode: 1, Stderr: "boom\n"}
	})
	runner.On("current", core.ProcessOutput{ExitCode: 1, Stderr: "boom\n"})
	ta := newTestApp(t, runner, windowWidth, windowHeight, settings.NewMemorySettingsStore(settings.DefaultSettings()))
	ta.app.workspace.Start()
	ta.until("vfox to be ready", func() bool { return ta.app.model().Vfox.Availability() == state.VfoxReady })
	ta.settle()
	if !ta.app.model().Installed.IsLoading() {
		t.Fatal("the SDKs are loading")
	}
	close(gate)
	ta.until("the failure", func() bool { return ta.app.model().Installed.Error() != nil })
	ta.settle()
	ta.mustText("Could not list the installed SDKs.")
	ta.button("Toolchain")
	ta.mustText("Could not list the installed SDKs.")
	ta.button("Retry")
}

func TestTheLanguageFollowsTheDesktopLocale(t *testing.T) {
	store := settings.NewMemorySettingsStore(settings.DefaultSettings())
	ta := newTestApp(t, testsupport.FixtureRunner(), windowWidth, windowHeight, store)
	ta.app.locales = []string{"zh_CN.UTF-8"}
	ta.start()
	ta.settle()
	ta.mustText("在用版本")
	if got := ta.app.T("availableCount", "count", 1); got != "1 个版本" {
		t.Errorf("got %q", got)
	}
}

// Windows sets none of the variables of the locale: mygo tells the display languages
// of the user once the application is ready, and they come before the environment.
func TestTheLanguageFollowsTheDisplayLanguagesOfTheSystem(t *testing.T) {
	cases := map[string]struct {
		preference  settings.LanguagePreference
		environment []string
		system      []string
		want        i18n.SupportedLanguage
	}{
		"Chinese Windows, no variable":              {settings.LanguageSystem, nil, []string{"zh-Hans-CN", "en-US"}, i18n.SimplifiedChinese},
		"Traditional Chinese has the one catalogue": {settings.LanguageSystem, nil, []string{"zh-Hant-TW"}, i18n.SimplifiedChinese},
		"English Windows":                           {settings.LanguageSystem, nil, []string{"en-US"}, i18n.English},
		"the first language that has a catalogue":   {settings.LanguageSystem, nil, []string{"de-DE", "zh-Hans-CN", "en-US"}, i18n.SimplifiedChinese},
		"none of them has one":                      {settings.LanguageSystem, nil, []string{"de-DE", "fr-FR"}, i18n.English},
		"the system lists none":                     {settings.LanguageSystem, []string{"zh_CN.UTF-8"}, nil, i18n.SimplifiedChinese},
		"the system comes first":                    {settings.LanguageSystem, []string{"en_US.UTF-8"}, []string{"zh-Hans-CN"}, i18n.SimplifiedChinese},
		"a language of the settings wins":           {settings.LanguageEnglish, nil, []string{"zh-Hans-CN"}, i18n.English},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			defaults := settings.DefaultSettings()
			defaults.Language = c.preference
			ta := newTestApp(t, testsupport.FixtureRunner(), windowWidth, windowHeight, settings.NewMemorySettingsStore(defaults))
			ta.app.locales = c.environment
			ta.app.useSystemLanguages(c.system)
			// The settings of the user are read when the model starts.
			ta.start()
			ta.settle()
			if got := ta.app.l10n.Load().Language; got != c.want {
				t.Fatalf("the language is %q, want %q", got, c.want)
			}
			if c.want == i18n.SimplifiedChinese {
				ta.mustText("在用版本")
			} else {
				ta.mustText("In use")
			}
		})
	}
}

func TestTheAccentColourOfTheDesktopIsTheSeedOfTheScheme(t *testing.T) {
	store := settings.NewMemorySettingsStore(settings.DefaultSettings())
	ta := newTestApp(t, testsupport.FixtureRunner(), windowWidth, windowHeight, store)
	ta.start()
	before := ta.app.env.Theme.Colors.Primary
	ta.tester.SetPreferences(mui.Preferences{Accent: mui.RGB(0x1B, 0x8C, 0xF2), TextScale: 1.25})
	ta.settle()
	if ta.app.env.Theme.Colors.Primary == before {
		t.Error("the scheme follows the accent colour of the desktop")
	}
	if ta.app.env.Theme.TextScale != 1.25 {
		t.Errorf("the text follows the scale of the desktop: %v", ta.app.env.Theme.TextScale)
	}
	ta.tester.SetDark(true)
	ta.settle()
	if !ta.app.env.Theme.Dark {
		t.Error("the scheme follows the dark appearance of the desktop")
	}
}

// The desktop moves as the settings say: as the desktop asks unless it is told to move in full, or not
// at all.
func TestSettingsSayHowMuchTheInterfaceMoves(t *testing.T) {
	ta := defaultApp(t)
	ta.button("Settings")
	if theme := ta.app.env.Theme; theme.ReducedMotion || theme.MotionRegardless {
		t.Errorf("the interface follows the desktop at the start: %+v", theme)
	}
	ta.click(kit.RoleButton, "Full")
	ta.settle()
	if theme := ta.app.env.Theme; !theme.MotionRegardless || theme.ReducedMotion || !theme.Motion.FastSpatial.Regardless {
		t.Errorf("the interface moves in full: %+v", theme)
	}
	if got := ta.app.workspace.Settings.Settings().Motion; got != settings.MotionFull {
		t.Errorf("the choice is kept, got %q", got)
	}
	ta.click(kit.RoleButton, "Reduced")
	ta.settle()
	if theme := ta.app.env.Theme; !theme.ReducedMotion || theme.MotionRegardless {
		t.Errorf("nothing moves: %+v", theme)
	}
}

// The memory that frames leave in the heap is freed once the window has built none for a while,
// and not while it builds them.
func TestTheMemoryOfTheFramesIsFreedOnceTheWindowRests(t *testing.T) {
	previous := restDelay
	restDelay = 200 * time.Millisecond
	t.Cleanup(func() { restDelay = previous })
	ta := defaultApp(t)
	ta.frame()
	freed := ta.desktop.freed.Load()
	for range 8 {
		time.Sleep(restDelay / 4)
		ta.frame()
	}
	if got := ta.desktop.freed.Load(); got != freed {
		t.Fatalf("freed %d times while frames were built", got-freed)
	}
	deadline := time.Now().Add(5 * time.Second)
	for ta.desktop.freed.Load() == freed && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	time.Sleep(2 * restDelay)
	if got := ta.desktop.freed.Load(); got != freed+1 {
		t.Errorf("freed %d times once the window rested, want once", got-freed)
	}
}

func TestTheVersionOfTheApplicationIsTheOneInTheVersionFile(t *testing.T) {
	content, err := os.ReadFile("../VERSION")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(content)); got != Version {
		t.Errorf("VERSION says %q, the application %q", got, Version)
	}
}

func TestTheOverviewShowsHealthAndChecksAgain(t *testing.T) {
	ta := defaultApp(t)
	ta.mustText("Needs attention")
	ta.until("the doctor", func() bool { return len(ta.runner.Calls("doctor --json")) >= 1 })
	ta.settle()
	ta.mustText("No problems found.")
	ta.button("Check health")
	ta.until("the doctor again", func() bool { return len(ta.runner.Calls("doctor --json")) >= 2 })
}

// The health check asks for a frame when it ends, which the window needs to show it: a check that
// ended after everything else had loaded left the overview saying that it was still checking.
func TestTheHealthCheckAsksForAFrameWhenItEnds(t *testing.T) {
	ta := defaultApp(t)
	ta.app.showWindow()
	window := ta.desktop.windows[len(ta.desktop.windows)-1]
	ta.runner.SlowDown("doctor --json", 100*time.Millisecond)
	done := ta.app.model().Doctor.Load()
	time.Sleep(20 * time.Millisecond)
	before := window.invalidated.Load()
	<-done
	deadline := time.Now().Add(5 * time.Second)
	for window.invalidated.Load() == before && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if window.invalidated.Load() == before {
		t.Error("the check ended without asking for a frame")
	}
}

func TestALinkedVersionIsNotOfferedAReinstall(t *testing.T) {
	runner := testsupport.FixtureRunner().On("list", core.ProcessOutput{
		Stdout: "All installed sdk versions\n└─┬nodejs\n  ├──24.11.1\n  └──system (linked → /opt/node)\n",
	})
	ta := newTestApp(t, runner, windowWidth, windowHeight, settings.NewMemorySettingsStore(settings.DefaultSettings()))
	ta.start()
	ta.button("Toolchain")
	ta.item("nodejs")
	ta.settle()
	ta.click(kit.RoleButton, "More actions for system")
	if _, ok := ta.find(kit.RoleMenuItem, "Reinstall"); ok {
		t.Errorf("a linked version is offered a reinstall: %q", ta.texts())
	}
	if _, ok := ta.find(kit.RoleMenuItem, "Uninstall"); !ok {
		t.Errorf("the menu has no uninstall: %q", ta.texts())
	}
}

func TestInstalledVersionsOfferReinstallAndAlias(t *testing.T) {
	ta := defaultApp(t)
	ta.button("Toolchain")
	ta.item("nodejs")
	ta.settle()
	ta.click(kit.RoleButton, "More actions for 22.21.0")
	ta.click(kit.RoleMenuItem, "Reinstall")
	// vfox removes the copy first, which is asked about.
	ta.mustText("Reinstall nodejs@22.21.0?")
	if calls := ta.runner.Calls("install --yes --reinstall"); len(calls) != 0 {
		t.Fatalf("reinstalled before the person agreed: %v", calls)
	}
	ta.button("Reinstall")
	ta.until("the reinstall", func() bool { return len(ta.runner.Calls("install --yes --reinstall nodejs@22.21.0")) == 1 })
	// While a task runs for a version its actions are a loading indicator: wait until it is over.
	ta.until("the reinstall to end", func() bool { return ta.app.model().Tasks.ActiveTask("", "nodejs", "22.21.0") == nil })
	ta.settle()
	ta.click(kit.RoleButton, "More actions for 22.21.0")
	ta.click(kit.RoleMenuItem, "Name alias…")
	ta.mustText("Alias")
	field, ok := ta.find(kit.RoleTextField, "Alias")
	if !ok {
		t.Fatalf("no alias field: %q", ta.texts())
	}
	ta.fill(field, "lts", false)
	ver, ok := ta.find(kit.RoleTextField, "Version name")
	if !ok {
		t.Fatalf("no version field: %q", ta.texts())
	}
	if ver.Value() != "22.21.0" {
		t.Errorf("the version is prefilled: %q", ver.Value())
	}
	ta.fill(ver, "22.21.0", true)
	ta.until("the alias", func() bool { return len(ta.runner.Calls("alias set")) == 1 })
	// The task says which alias it names, and for what.
	ta.openTasks()
	ta.mustText("Name alias lts for nodejs@22.21.0")
}
