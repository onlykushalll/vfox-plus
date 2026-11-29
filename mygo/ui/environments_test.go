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
	"strings"
	"testing"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/state"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

const (
	boxID    = "container:0123456789ab"
	ubuntuID = "wsl:Ubuntu-24.04"
)

// testEnvironments are a stopped development container and a distribution of WSL
// whose vfox is too old, with the runners of their vfox and their home directories.
type testEnvironments struct {
	box, ubuntu             *testsupport.FakeEnvironment
	boxRunner, ubuntuRunner *testsupport.FakeProcessRunner
	ubuntuHome              string
}

func newTestEnvironments(t *testing.T) *testEnvironments {
	t.Helper()
	e := &testEnvironments{
		boxRunner:    testsupport.FixtureRunner(),
		ubuntuRunner: testsupport.FixtureRunner().On("--version", core.ProcessOutput{Stdout: "vfox version 1.0.13\n"}),
		ubuntuHome:   t.TempDir(),
	}
	e.box = testsupport.NewFakeEnvironment(env.Info{
		ID: boxID, Kind: env.KindContainer, Name: "payments-api", Detail: "mcr.microsoft.com/devcontainers/base:bookworm",
		Project: "/home/me/work/payments-api", Instance: "1",
	}, e.boxRunner, t.TempDir())
	e.ubuntu = testsupport.NewFakeEnvironment(env.Info{ID: ubuntuID, Kind: env.KindWSL, Name: "Ubuntu-24.04", Running: true},
		e.ubuntuRunner, e.ubuntuHome)
	return e
}

func (e *testEnvironments) places() []env.Environment { return []env.Environment{e.box, e.ubuntu} }

// environmentsApp is the application, started, on a machine with the two test
// environments.
func environmentsApp(t *testing.T, width, height int) (*testApp, *testEnvironments) {
	t.Helper()
	e := newTestEnvironments(t)
	ta := newTestAppOn(t, "linux", testsupport.FixtureRunner(), width, height,
		settings.NewMemorySettingsStore(settings.DefaultSettings()), e.places()...)
	ta.start()
	<-ta.app.workspace.Discover()
	ta.settle()
	return ta, e
}

// switcher clicks the switcher of the rail, whose name starts with the name of the
// environment that is shown.
func (ta *testApp) switcher(name string) {
	ta.t.Helper()
	for _, n := range ta.nodes() {
		if n.Role == kit.RoleButton && strings.HasPrefix(n.Name, name+",") && n.Click != nil {
			n.Click()
			ta.settle()
			return
		}
	}
	ta.t.Fatalf("no switcher of %q (%q)", name, ta.texts())
}

// show shows the pages of an environment, once its vfox is checked.
func (ta *testApp) show(id string) {
	ta.t.Helper()
	ta.app.selectEnvironment(id)
	ta.settle()
	ta.until("the vfox of "+id, func() bool {
		availability := ta.app.model().Vfox.Availability()
		return availability != state.VfoxUnknown && availability != state.VfoxChecking
	})
	ta.settle()
}

func TestAMachineWithoutOtherEnvironmentsHasNoSwitcher(t *testing.T) {
	ta := defaultApp(t)
	<-ta.app.workspace.Discover()
	ta.settle()
	if ta.app.environmentsShown() || ta.text("This computer") {
		t.Errorf("a switcher for one environment: %q", ta.texts())
	}
}

func TestTheRailSwitchesTheEnvironment(t *testing.T) {
	ta, e := environmentsApp(t, windowWidth, windowHeight)
	ta.switcher("This computer")
	for _, text := range []string{"Environments", "payments-api", "Ubuntu-24.04", "WSL distribution", "Not running", "Start"} {
		ta.mustText(text)
	}
	ta.snapshot("environments")
	if e.box.Starts() != 0 {
		t.Fatal("nothing starts without the user")
	}
	ta.click(kit.RoleListItem, "Ubuntu-24.04")
	if got := ta.app.model().ID(); got != ubuntuID {
		t.Fatalf("shown: %q", got)
	}
	ta.until("the vfox of the distribution", func() bool { return ta.app.model().Vfox.Availability() == state.VfoxOutdated })
	ta.until("its SDKs", func() bool { return ta.app.model().Installed.HasValue() })
	ta.settle()
	ta.mustText("vfox 1.0.13 is only read here")
	ta.snapshot("environment-outdated")
	ta.button("How to upgrade")
	if len(ta.desktop.opened) != 1 || ta.desktop.opened[0] != linkVfoxInstall {
		t.Errorf("opened %q", ta.desktop.opened)
	}
	// A change is not asked for.
	command, err := ta.app.model().Cli.Unuse("nodejs", core.UseScopeGlobal, "")
	ta.app.run(command, err)
	ta.settle()
	ta.mustText(ta.app.T("environmentReadOnly"))
	if len(ta.app.workspace.Tasks.Tasks()) != 0 {
		t.Error("a task for a vfox that is read only")
	}
	for _, call := range ta.runner.Invocations() {
		if call.Environment["INSIDE"] != "" {
			t.Errorf("the local runner ran the vfox of an environment: %+v", call)
		}
	}
	if len(e.ubuntuRunner.Calls("list")) == 0 {
		t.Error("the SDKs of the distribution were not listed by its vfox")
	}
	// Back to the machine.
	ta.switcher("Ubuntu-24.04")
	ta.click(kit.RoleListItem, "This computer")
	if !ta.app.model().Local() || ta.text("vfox 1.0.13 is only read here") {
		t.Errorf("the machine again: %q", ta.texts())
	}
}

func TestAStoppedEnvironmentStartsFromItsPage(t *testing.T) {
	ta, e := environmentsApp(t, windowWidth, windowHeight)
	ta.app.openEnvironments()
	ta.settle()
	ta.click(kit.RoleListItem, "payments-api")
	ta.until("the container to be seen stopped", func() bool { return ta.app.model().Vfox.Availability() == state.VfoxStopped })
	ta.settle()
	ta.mustText("payments-api is not running")
	ta.snapshot("environment-stopped")
	// The settings stay reachable, where another executable can be named.
	ta.button("Settings")
	ta.mustText("vfox in payments-api")
	ta.button("Change")
	field, ok := ta.find(kit.RoleTextField, "Executable")
	if !ok {
		t.Fatalf("no field of the executable: %q", ta.texts())
	}
	ta.fill(field, "/opt/vfox", true)
	if got := ta.app.model().Preference().VfoxExecutable; got != "/opt/vfox" {
		t.Errorf("executable %q", got)
	}
	if ta.app.workspace.Local.Preference().VfoxExecutable != "" {
		t.Error("the executable of the container is not that of the machine")
	}
	ta.button("Overview")
	ta.button("Start")
	ta.until("the container to be ready", func() bool { return ta.app.model().Vfox.Availability() == state.VfoxReady })
	ta.until("its SDKs", func() bool { return ta.app.model().Installed.HasValue() })
	ta.settle()
	if e.box.Starts() != 1 || !ta.text("vfox 1.1.0 · /opt/vfox") {
		t.Errorf("%d starts, %q", e.box.Starts(), ta.texts())
	}
	for _, call := range e.boxRunner.Invocations() {
		if call.Executable != "/opt/vfox" {
			t.Errorf("call %+v", call)
		}
	}
}

func TestAVersionIsUsedInAProjectOfTheEnvironment(t *testing.T) {
	ta, e := environmentsApp(t, windowWidth, windowHeight)
	e.box.Change(func(info *env.Info) { info.Running = true })
	<-ta.app.workspace.Discover()
	ta.app.selectEnvironment(boxID)
	ta.until("the SDKs of the container", func() bool { return ta.app.model().Installed.HasValue() })
	ta.settle()
	ta.button("Toolchain")
	ta.item("nodejs")
	ta.click(kit.RoleButton, "More ways to use this version")
	ta.click(kit.RoleMenuItem, "Use in a project…")
	field, ok := ta.find(kit.RoleTextField, "Project directory")
	if !ok {
		t.Fatalf("no field: %q", ta.texts())
	}
	// The field starts at the folder of the project of the container.
	connection := ta.app.model().Vfox.Connection()
	if connection == nil || field.Text != connection.Directory {
		t.Errorf("the field says %q", field.Text)
	}
	ta.mustText("A path inside payments-api")
	if _, browse := ta.find(kit.RoleButton, "Browse…"); browse {
		t.Error("no chooser for a container whose files this machine does not have")
	}
	ta.fill(field, field.Text+"/missing", true)
	ta.until("the problem", func() bool { return ta.text("Choose an existing directory.") })
	field, _ = ta.find(kit.RoleTextField, "Project directory")
	ta.fill(field, connection.Directory, true)
	ta.until("the task", func() bool { return len(ta.app.workspace.Tasks.Tasks()) == 1 })
	task := ta.app.workspace.Tasks.Tasks()[0]
	if task.Environment != boxID {
		t.Errorf("the task is of %q", task.Environment)
	}
	ta.until("the task to end", func() bool { return task.Status() == state.TaskSucceeded })
	used := e.boxRunner.Calls("use")
	if len(used) != 1 || used[0].WorkingDirectory != connection.Directory {
		t.Errorf("the use ran %+v", used)
	}
	// The tasks of every environment are listed, each with its place.
	ta.openTasks()
	ta.mustText("payments-api · " + ta.app.T("taskStatusSucceeded"))
}

func TestALinkTakesAPathThatTheChooserFindsInTheEnvironment(t *testing.T) {
	ta, e := environmentsApp(t, windowWidth, windowHeight)
	e.box.Change(func(info *env.Info) { info.Running = true })
	e.box.SetTargetPath(func(path string) (string, bool) {
		inside, found := strings.CutPrefix(path, "/mnt/project")
		return "/workspaces/project" + inside, found
	})
	<-ta.app.workspace.Discover()
	ta.app.selectEnvironment(boxID)
	ta.until("the SDKs of the container", func() bool { return ta.app.model().Installed.HasValue() })
	ta.settle()
	ta.openPlugin("nodejs")
	ta.addMore("Link one on this computer…")
	ta.button("Choose a folder…")
	ta.desktop.chosen = "/tmp/elsewhere"
	ta.button("Browse…")
	ta.until("the problem", func() bool { return ta.text("payments-api cannot see this folder or file.") })
	ta.desktop.chosen = "/mnt/project/jdk"
	ta.button("Browse…")
	ta.until("the path inside", func() bool {
		field, ok := ta.find(kit.RoleTextField, "SDK directory")
		return ok && field.Text == "/workspaces/project/jdk"
	})
}

// A failure of a task of another environment that ends after a newer one was
// dismissed is news all the same.
func TestAFailureAfterANewerOneWasDismissedIsNews(t *testing.T) {
	ta, e := environmentsApp(t, windowWidth, windowHeight)
	slow := testsupport.NewFakeRunningProcess()
	e.boxRunner.OnStart("install --yes maven@3.9.16", func() *testsupport.FakeRunningProcess { return slow })
	fast := testsupport.NewFakeRunningProcess()
	ta.runner.OnStart("install --yes nodejs@24.11.0", func() *testsupport.FakeRunningProcess { return fast })
	e.box.Change(func(info *env.Info) { info.Running = true })
	<-ta.app.workspace.Discover()
	ta.show(boxID)
	install := func(model *state.EnvModel, name, version string) *state.VfoxTask {
		command, err := model.Cli.Install(name, version)
		if err != nil {
			t.Fatal(err)
		}
		return model.Run(command)
	}
	older := install(ta.app.model(), "maven", "3.9.16")
	newer := install(ta.app.workspace.Local, "nodejs", "24.11.0")
	ta.button("Toolchain")
	fast.Exit(1)
	ta.until("the newer failure", func() bool { return newer.Status() == state.TaskFailed })
	ta.settle()
	// The running task comes first, so the failure is dismissed once the list of the tasks is seen.
	ta.openTasks()
	ta.button("Toolchain")
	slow.Exit(1)
	ta.until("the older failure", func() bool { return older.Status() == state.TaskFailed })
	ta.settle()
	if news := ta.app.news(); news == nil || news.task != older {
		t.Errorf("the dock does not say the older failure: %+v", news)
	}
}

// The storage directory of vfox in another environment is chosen there: a folder of this machine as the environment
// sees it, and none that it does not see.
func TestTheStorageDirectoryOfAnEnvironmentIsChosenThere(t *testing.T) {
	ta, e := environmentsApp(t, windowWidth, windowHeight)
	e.box.Change(func(info *env.Info) { info.Running = true })
	e.box.SetTargetPath(func(path string) (string, bool) {
		inside, found := strings.CutPrefix(path, "/mnt/project")
		return "/workspaces/project" + inside, found
	})
	<-ta.app.workspace.Discover()
	ta.show(boxID)
	ta.button("Settings")
	ta.until("the configuration", func() bool { return ta.app.model().VfoxConfig.HasValue() })
	ta.settle()
	ta.desktop.chosen = "/tmp/sdks"
	ta.button("Browse…")
	ta.until("the problem", func() bool { return ta.text("payments-api cannot see this folder or file.") })
	if calls := e.boxRunner.Calls("config storage.sdkPath"); len(calls) != 0 {
		t.Fatalf("a folder of this machine was set: %+v", calls)
	}
	ta.desktop.chosen = "/mnt/project/sdks"
	ta.button("Browse…")
	ta.until("the folder inside", func() bool {
		return len(e.boxRunner.Calls("config storage.sdkPath /workspaces/project/sdks")) == 1
	})
}

// heldFiles are the files of an environment whose look for a folder waits until
// it is released, as one through docker or wsl.exe takes a while.
type heldFiles struct {
	core.LocalFiles
	release, looked chan struct{}
}

func (h heldFiles) IsDir(path string) bool {
	<-h.release
	defer func() { h.looked <- struct{}{} }()
	return h.LocalFiles.IsDir(path)
}

// A dialog that looks for a folder of another environment changes nothing once
// it is closed: neither is a project added nor a version used there.
func TestAFolderFoundAfterItsDialogClosedChangesNothing(t *testing.T) {
	for _, c := range []struct {
		name, field, confirm string
		open                 func(ta *testApp)
	}{
		{"add a project", "Project folder", "Add", func(ta *testApp) {
			ta.button("Projects")
			ta.button("Add project")
		}},
		{"use in a project", "Project directory", "Use in project", func(ta *testApp) {
			ta.button("Toolchain")
			ta.item("nodejs")
			ta.click(kit.RoleButton, "More ways to use this version")
			ta.click(kit.RoleMenuItem, "Use in a project…")
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			ta, e := environmentsApp(t, windowWidth, windowHeight)
			held := heldFiles{release: make(chan struct{}), looked: make(chan struct{}, 4)}
			e.box.Change(func(info *env.Info) { info.Running = true })
			e.box.SetFiles(held)
			<-ta.app.workspace.Discover()
			ta.show(boxID)
			ta.until("the SDKs of the container", func() bool { return ta.app.model().Installed.HasValue() })
			ta.settle()
			c.open(ta)
			field, ok := ta.find(kit.RoleTextField, c.field)
			if !ok {
				t.Fatalf("no field: %q", ta.texts())
			}
			ta.fill(field, t.TempDir(), false)
			ta.button(c.confirm)
			ta.button("Cancel")
			close(held.release)
			<-held.looked
			// What was found is posted to the window right after.
			time.Sleep(50 * time.Millisecond)
			ta.settle()
			if tasks := ta.app.workspace.Tasks.Tasks(); len(tasks) != 0 {
				t.Errorf("a task ran: %+v", tasks[0].Command)
			}
			if projects := ta.app.model().Preference().Projects; len(projects) != 0 {
				t.Errorf("a project was added: %q", projects)
			}
		})
	}
}

func TestANarrowWindowNamesTheEnvironmentAboveThePages(t *testing.T) {
	ta, _ := environmentsApp(t, 412, 800)
	ta.mustText("This computer")
	ta.button("Switch environment")
	ta.click(kit.RoleListItem, "Ubuntu-24.04")
	ta.until("the banner", func() bool { return ta.text("vfox 1.0.13 is only read here") })
	ta.snapshot("environments-compact")
	// The tasks are those of every environment, so no strip names one.
	ta.openTasks()
	if ta.text("Ubuntu-24.04") {
		t.Errorf("the tasks page names an environment: %q", ta.texts())
	}
}
