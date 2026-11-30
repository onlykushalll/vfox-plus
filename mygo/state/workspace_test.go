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

package state_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/profile"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/internal/fakemachine"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/state"
)

// containerWorkspace is a workspace with the machine of the application, whose
// vfox local plays, and the environments given, started, with the environments
// listed.
func containerWorkspace(t *testing.T, local *testsupport.FakeProcessRunner, store settings.SettingsStore, environments ...env.Environment) *state.Workspace {
	t.Helper()
	if store == nil {
		store = settings.NewMemorySettingsStore(settings.DefaultSettings())
	}
	workspace := state.NewWorkspace(state.WorkspaceOptions{
		Runner: local, SettingsStore: store, Environment: map[string]string{"HOME": "/home/u"},
		Locator:      vfox.NewVfoxLocator(map[string]string{}, func(path string) bool { return path == "/usr/bin/vfox" }),
		Discover:     testsupport.Discover(environments...),
		FindInstalls: fakemachine.None,
	})
	t.Cleanup(workspace.Dispose)
	workspace.Start()
	<-workspace.Discover()
	return workspace
}

func box(id string, running bool) env.Info {
	return env.Info{ID: id, Kind: env.KindContainer, Name: strings.TrimPrefix(id, "container:"), Running: running, Instance: "1"}
}

func model(t *testing.T, workspace *state.Workspace, id string) *state.EnvModel {
	t.Helper()
	m, ok := workspace.Model(id)
	if !ok {
		t.Fatalf("no model of %s", id)
	}
	return m
}

func TestEachEnvironmentRunsItsOwnVfox(t *testing.T) {
	local, inside := testsupport.FixtureRunner(), testsupport.FixtureRunner()
	container := testsupport.NewFakeEnvironment(box("container:a", true), inside, "/home/vscode")
	defaults := settings.DefaultSettings()
	defaults.ExtraEnvironment = map[string]string{"ONLY": "local"}
	defaults.Environments = map[string]settings.EnvironmentSettings{"container:a": {ExtraEnvironment: map[string]string{"ONLY": "container"}}}
	workspace := containerWorkspace(t, local, settings.NewMemorySettingsStore(defaults), container)
	ids := []string{}
	for _, info := range workspace.Environments() {
		ids = append(ids, info.ID)
	}
	if strings.Join(ids, " ") != "local container:a" || !workspace.Environments()[0].Running {
		t.Fatalf("environments %v", ids)
	}
	if _, ok := workspace.Model("container:none"); ok {
		t.Error("a model of an environment that is not listed")
	}
	m := model(t, workspace, "container:a")
	if again := model(t, workspace, "container:a"); again != m || len(workspace.Models()) != 2 {
		t.Error("one model per environment")
	}
	if container.Connections() != 0 || m.Local() || len(m.Activations()) != 0 {
		t.Fatal("nothing connects before vfox is checked")
	}
	m.Vfox.EnsureChecked()
	if m.Vfox.Availability() != state.VfoxReady {
		t.Fatalf("%v %v", m.Vfox.Availability(), m.Vfox.Error())
	}
	waitFor(t, "the installed SDKs", func() bool { return m.Installed.HasValue() })
	if executable, _ := m.Vfox.Executable(); executable != "/usr/local/bin/vfox" {
		t.Errorf("executable %q", executable)
	}
	if activations := m.Activations(); len(activations) == 0 || activations[0].Shell != "zsh" {
		t.Errorf("activations %+v", activations)
	}
	if platform := m.Profiles.Platform(); platform != (profile.Platform{OS: "linux", Arch: "arm64"}) {
		t.Errorf("platform %+v", platform)
	}
	for _, call := range inside.Invocations() {
		if call.Executable != "/usr/local/bin/vfox" || call.Environment["ONLY"] != "container" || call.Environment["INSIDE"] != "container:a" ||
			call.Environment["HOME"] != "/home/vscode" || call.WorkingDirectory != "/" {
			t.Errorf("call %+v", call)
		}
	}
	if len(local.Invocations()) != 0 {
		t.Errorf("the local vfox ran: %v", local.Invocations())
	}
	// The settings of one environment are its own.
	m.UpdatePreference(func(current settings.EnvironmentSettings) settings.EnvironmentSettings {
		current.VfoxExecutable = "/opt/vfox"
		return current
	})
	waitFor(t, "the executable of the container", func() bool {
		executable, _ := m.Vfox.Executable()
		return executable == "/opt/vfox" && m.Vfox.Availability() == state.VfoxReady && len(inside.Calls("--version")) == 2
	})
	if workspace.Local.Preference().VfoxExecutable != "" || m.Settings.Settings().Environments["container:a"].VfoxExecutable != "/opt/vfox" {
		t.Errorf("settings %+v", m.Settings.Settings())
	}
	if err := m.SetPluginVariable(profile.Profile{Plugin: "nodejs"}, "VFOX_NODEJS_MIRROR", "https://mirror.example/"); err != nil {
		t.Fatal(err)
	}
	if m.PluginVariable("VFOX_NODEJS_MIRROR") == "" || workspace.Local.PluginVariable("VFOX_NODEJS_MIRROR") != "" {
		t.Error("the variable is of the container")
	}
}

func TestAStoppedEnvironmentStartsOnRequestOnly(t *testing.T) {
	inside := testsupport.FixtureRunner()
	container := testsupport.NewFakeEnvironment(box("container:b", false), inside, "/root")
	workspace := containerWorkspace(t, testsupport.FixtureRunner(), nil, container)
	m := model(t, workspace, "container:b")
	m.Vfox.EnsureChecked()
	if m.Vfox.Availability() != state.VfoxStopped || !errors.Is(m.Vfox.Error(), env.ErrNotRunning) || container.Starts() != 0 {
		t.Fatalf("%v %v", m.Vfox.Availability(), m.Vfox.Error())
	}
	if err := <-workspace.StartEnvironment("container:b"); err != nil {
		t.Fatal(err)
	}
	if m.Vfox.Availability() != state.VfoxReady || !m.Info().Running || m.Starting() || container.Starts() != 1 {
		t.Fatalf("%v %+v", m.Vfox.Availability(), m.Info())
	}
	if err := <-workspace.StartEnvironment(env.LocalID); err == nil {
		t.Error("the machine of the application is not started")
	}
}

// An old vfox that nothing checked yet changes nothing, such as one that a
// request of another device asks to.
func TestAnOldVfoxThatNothingCheckedChangesNothing(t *testing.T) {
	inside := testsupport.FixtureRunner().On("--version", core.ProcessOutput{Stdout: "vfox version 1.0.13\n"})
	container := testsupport.NewFakeEnvironment(box("container:b", true), inside, "/root")
	workspace := containerWorkspace(t, testsupport.FixtureRunner(), nil, container)
	m := model(t, workspace, "container:b")
	command, err := m.Cli.Install("nodejs", "24.11.1")
	if err != nil {
		t.Fatal(err)
	}
	task := m.Run(command)
	waitFor(t, "the task to fail", func() bool { return task.Status() == state.TaskFailed })
	var outdated *vfox.OutdatedError
	if err := m.Cli.SetConfig("proxy.enable", "true"); !errors.As(err, &outdated) {
		t.Errorf("a setting: %v", err)
	}
	if changes := append(inside.Calls("install"), inside.Calls("config proxy.enable")...); len(changes) != 0 {
		t.Errorf("the old vfox ran %+v", changes)
	}
	if m.Vfox.Availability() != state.VfoxOutdated {
		t.Errorf("got %v", m.Vfox.Availability())
	}
}

// A command that finds its environment stopped since vfox was checked there
// says so at once, as the pages do.
func TestACommandThatFindsItsEnvironmentStoppedChecksVfoxAgain(t *testing.T) {
	inside := testsupport.FixtureRunner()
	container := testsupport.NewFakeEnvironment(box("container:b", true), inside, "/root")
	workspace := containerWorkspace(t, testsupport.FixtureRunner(), nil, container)
	m := model(t, workspace, "container:b")
	m.Vfox.EnsureChecked()
	if m.Vfox.Availability() != state.VfoxReady {
		t.Fatalf("%v %v", m.Vfox.Availability(), m.Vfox.Error())
	}
	container.Change(func(info *env.Info) { info.Running = false })
	inside.SetFailure(env.ErrNotRunning)
	// The versions and those in use are asked at once: where one finds the stop
	// first, the other finds the environment disconnected.
	var disconnected *env.UnreachableError
	if _, err := m.Cli.InstalledSdks(); !errors.Is(err, env.ErrNotRunning) && !errors.As(err, &disconnected) {
		t.Fatalf("got %v", err)
	}
	waitFor(t, "the stop to be seen", func() bool { return m.Vfox.Availability() == state.VfoxStopped })
	if container.Starts() != 0 {
		t.Error("it was started")
	}
}

func TestAnEnvironmentThatCannotRunVfox(t *testing.T) {
	inside := testsupport.FixtureRunner()
	container := testsupport.NewFakeEnvironment(box("container:c", true), inside, "/root")
	container.SetExecutable("")
	workspace := containerWorkspace(t, testsupport.FixtureRunner(), nil, container)
	m := model(t, workspace, "container:c")
	m.Vfox.Check()
	var missing *vfox.VfoxNotFoundError
	if m.Vfox.Availability() != state.VfoxNotFound || !errors.As(m.Vfox.Error(), &missing) {
		t.Fatalf("%v %v", m.Vfox.Availability(), m.Vfox.Error())
	}
	if _, found := m.Vfox.Executable(); found {
		t.Error("no executable")
	}
	container.SetFailure(&env.UnreachableError{Message: "Cannot connect to the Docker daemon"})
	m.Vfox.Check()
	if m.Vfox.Availability() != state.VfoxBroken || m.Vfox.Error().Error() != "Cannot connect to the Docker daemon" {
		t.Fatalf("%v %v", m.Vfox.Availability(), m.Vfox.Error())
	}
	// A query connects by itself, and fails with the reason.
	if _, err := m.Cli.AvailablePlugins(); err == nil || len(inside.Invocations()) != 0 {
		t.Errorf("%v %v", err, inside.Invocations())
	}
	container.SetFailure(nil)
	container.SetExecutable("/usr/bin/vfox")
	if _, err := m.Cli.AvailablePlugins(); err != nil {
		t.Errorf("a query after the failure: %v", err)
	}
}

// Looking for the environments again checks vfox again where it did not work, as
// after installing it there.
func TestADiscoveryChecksABrokenVfoxAgain(t *testing.T) {
	container := testsupport.NewFakeEnvironment(box("container:f", true), testsupport.FixtureRunner(), "/root")
	container.SetExecutable("")
	workspace := containerWorkspace(t, testsupport.FixtureRunner(), nil, container)
	m := model(t, workspace, "container:f")
	m.Vfox.Check()
	if m.Vfox.Availability() != state.VfoxNotFound {
		t.Fatalf("%v %v", m.Vfox.Availability(), m.Vfox.Error())
	}
	container.SetExecutable("/usr/local/bin/vfox")
	<-workspace.Discover()
	waitFor(t, "vfox of the container", func() bool { return m.Vfox.Availability() == state.VfoxReady })
}

func TestAnOutdatedVfoxIsReadOnly(t *testing.T) {
	inside := testsupport.FixtureRunner().On("--version", core.ProcessOutput{Stdout: "vfox version 1.0.13"})
	container := testsupport.NewFakeEnvironment(box("container:d", true), inside, "/root")
	workspace := containerWorkspace(t, testsupport.FixtureRunner(), nil, container)
	m := model(t, workspace, "container:d")
	m.Vfox.Check()
	var outdated *vfox.OutdatedError
	if m.Vfox.Availability() != state.VfoxOutdated || !m.Vfox.Availability().Usable() || !errors.As(m.Vfox.Error(), &outdated) {
		t.Fatalf("%v %v", m.Vfox.Availability(), m.Vfox.Error())
	}
	if version, _ := m.Vfox.Version(); version != "1.0.13" {
		t.Errorf("version %q", version)
	}
	waitFor(t, "the installed SDKs", func() bool { return m.Installed.HasValue() })
	task := m.Run(m.Cli.UpdateAllPlugins())
	waitFor(t, "the refusal", func() bool { return task.Status() == state.TaskFailed })
	if message, _ := task.ErrorMessage(); !strings.Contains(message, "too old") || len(inside.Calls("update")) != 0 {
		t.Errorf("%q %v", message, inside.Calls("update"))
	}
}

// A container that was made again is connected to anew, and one that stopped is
// stopped.
func TestADiscoveryUpdatesTheModels(t *testing.T) {
	inside := testsupport.FixtureRunner()
	container := testsupport.NewFakeEnvironment(box("container:e", true), inside, "/root")
	workspace := containerWorkspace(t, testsupport.FixtureRunner(), nil, container)
	m := model(t, workspace, "container:e")
	m.Vfox.Check()
	waitFor(t, "the installed SDKs", func() bool { return m.Installed.HasValue() })
	<-workspace.Discover()
	if m.Vfox.Availability() != state.VfoxReady {
		t.Fatalf("nothing changed: %v", m.Vfox.Availability())
	}
	container.Change(func(info *env.Info) { info.Instance = "2" })
	<-workspace.Discover()
	if m.Vfox.Availability() != state.VfoxUnknown || m.Installed.HasValue() {
		t.Fatalf("made again: %v", m.Vfox.Availability())
	}
	container.Change(func(info *env.Info) { info.Running = false })
	<-workspace.Discover()
	m.Vfox.EnsureChecked()
	if m.Vfox.Availability() != state.VfoxStopped || m.Info().Running {
		t.Fatalf("stopped: %v %+v", m.Vfox.Availability(), m.Info())
	}
}

// WSL stops a distribution that nothing runs in: one that the user started counts
// as running, and a connection starts it again. One that the user did not start is
// as discovery says.
func TestAStartedDistributionStaysStarted(t *testing.T) {
	info := func(name string, running bool) env.Info {
		return env.Info{ID: "wsl:" + name, Kind: env.KindWSL, Name: name, Running: running}
	}
	started := testsupport.NewFakeEnvironment(info("Ubuntu", false), testsupport.FixtureRunner(), "/home/u")
	other := testsupport.NewFakeEnvironment(info("Debian", true), testsupport.FixtureRunner(), "/home/u")
	workspace := containerWorkspace(t, testsupport.FixtureRunner(), nil, started, other)
	m, n := model(t, workspace, "wsl:Ubuntu"), model(t, workspace, "wsl:Debian")
	n.Vfox.Check()
	if err := <-workspace.StartEnvironment("wsl:Ubuntu"); err != nil {
		t.Fatal(err)
	}
	for _, distribution := range []*testsupport.FakeEnvironment{started, other} {
		distribution.Change(func(info *env.Info) { info.Running = false })
	}
	<-workspace.Discover()
	if !m.Info().Running || m.Vfox.Availability() != state.VfoxReady || !workspace.Environments()[1].Running {
		t.Fatalf("started: %v %+v", m.Vfox.Availability(), m.Info())
	}
	if n.Info().Running || workspace.Environments()[2].Running {
		t.Fatalf("not started: %+v", n.Info())
	}
	m.Vfox.Check()
	if m.Vfox.Availability() != state.VfoxReady || started.Starts() != 2 {
		t.Fatalf("%v %v after %d starts", m.Vfox.Availability(), m.Vfox.Error(), started.Starts())
	}
	n.Vfox.Check()
	if n.Vfox.Availability() != state.VfoxStopped || other.Starts() != 0 {
		t.Fatalf("%v after %d starts", n.Vfox.Availability(), other.Starts())
	}
	// A distribution that cannot start again says why.
	started.Change(func(info *env.Info) { info.Running = false })
	started.SetFailure(&env.UnreachableError{Message: "There is no distribution with the supplied name."})
	m.Vfox.Check()
	if m.Vfox.Availability() != state.VfoxBroken {
		t.Fatalf("%v %v", m.Vfox.Availability(), m.Vfox.Error())
	}
}

func TestPluginFilesReachAnotherEnvironment(t *testing.T) {
	inside := testsupport.FixtureRunner()
	home := t.TempDir()
	container := testsupport.NewFakeEnvironment(box("container:f", true), inside, home)
	workspace := containerWorkspace(t, testsupport.FixtureRunner(), nil, container)
	m := model(t, workspace, "container:f")
	source := filepath.Join(t.TempDir(), "mine.zip")
	if err := os.WriteFile(source, []byte("PK"), 0o600); err != nil {
		t.Fatal(err)
	}
	task, err := m.AddPluginFromSource(source, "")
	if err != nil {
		t.Fatal(err)
	}
	copied := task.Command.Arguments[len(task.Command.Arguments)-1]
	if !strings.HasPrefix(copied, filepath.Join(home, ".vfox", "tmp", core.TemporaryPrefix)) || filepath.Base(copied) != "mine.zip" || task.Environment != "container:f" {
		t.Errorf("copied %q, task of %q", copied, task.Environment)
	}
	waitFor(t, "the end of the task", func() bool { return !task.Status().IsActive() })
	waitFor(t, "the copy to be deleted", func() bool {
		_, err := os.Stat(copied)
		return os.IsNotExist(err)
	})
	upload, err := m.AddPluginUpload(`C:\uploads\up.lua`, []byte("PLUGIN = {}"), "up")
	if err != nil {
		t.Fatal(err)
	}
	if got := upload.Command.Arguments; !strings.HasSuffix(got[2], "up.lua") || got[len(got)-1] != "up" {
		t.Errorf("arguments %q", got)
	}
	if _, err := m.AddPluginUpload("up.lua", nil, "-bad"); err == nil {
		t.Error("a bad alias")
	}
	if _, err := m.AddPluginFromSource(filepath.Join(home, "missing.lua"), ""); err == nil {
		t.Error("a missing file")
	}
}

// Commands of one environment wait for each other, and not for those of others.
func TestEnvironmentsRunTheirTasksSideBySide(t *testing.T) {
	local, inside := testsupport.FixtureRunner(), testsupport.FixtureRunner()
	processes := make(chan *testsupport.FakeRunningProcess, 4)
	running := func() *testsupport.FakeRunningProcess {
		process := testsupport.NewFakeRunningProcess()
		processes <- process
		return process
	}
	local.OnStart("update --all", running)
	inside.OnStart("update --all", running)
	inside.OnStart("update nodejs", running)
	container := testsupport.NewFakeEnvironment(box("container:g", true), inside, "/root")
	workspace := containerWorkspace(t, local, nil, container)
	m := model(t, workspace, "container:g")
	m.Vfox.Check()
	here := workspace.Local.Run(workspace.Local.Cli.UpdateAllPlugins())
	there := m.Run(m.Cli.UpdateAllPlugins())
	next := m.Run(mustCommand(m.Cli.UpdatePlugin("nodejs")))
	first, second := <-processes, <-processes
	if here.Status() != state.TaskRunning || there.Status() != state.TaskRunning || next.Status() != state.TaskQueued || here == there {
		t.Fatalf("%v %v %v", here.Status(), there.Status(), next.Status())
	}
	if m.Tasks.ActiveTask(vfox.OperationUpdateAllPlugins, "", "") != there || workspace.Local.Tasks.ActiveTask("", "", "") != here {
		t.Error("each environment finds its own tasks")
	}
	if len(m.Tasks.Tasks()) != 2 || m.Tasks.ActiveCount() != 2 || len(workspace.Tasks.Tasks()) != 3 || workspace.Tasks.ActiveCount() != 3 {
		t.Errorf("tasks %d %d", len(m.Tasks.Tasks()), len(workspace.Tasks.Tasks()))
	}
	finished := make(chan *state.VfoxTask, 4)
	defer m.Tasks.OnFinished(func(task *state.VfoxTask) { finished <- task })()
	first.Exit(0)
	second.Exit(0)
	third := <-processes
	third.Exit(0)
	waitFor(t, "the end of the tasks", func() bool { return !next.Status().IsActive() && !here.Status().IsActive() })
	for range 2 {
		if task := <-finished; task.Environment != "container:g" {
			t.Errorf("a task of %s", task.Environment)
		}
	}
	retried := m.Tasks.Retry(there)
	if retried.Environment != "container:g" {
		t.Errorf("retried in %s", retried.Environment)
	}
	(<-processes).Exit(0)
}
