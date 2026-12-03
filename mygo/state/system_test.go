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
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/profile"
	"github.com/version-fox/vfox-plus/mygo/core/profile/profiletest"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/internal/fakemachine"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/state"
)

// systemRunner plays a vfox with maven, mvn2 and nodejs: nodejs finds an SDK and
// leaves one out, maven finds nothing and mvn2 cannot look.
func systemRunner() *testsupport.FakeProcessRunner {
	return testsupport.FixtureRunner().
		On("link --detect nodejs", core.ProcessOutput{ExitCode: 1,
			Stdout: "Skipping 22.21.0: a version of that name is already installed\nFound:\n  nodejs@system  /usr/local  (of the system)\n",
			Stderr: "Use the -y flag to link what was found in non-interactive environments\n"}).
		On("link --detect maven", core.ProcessOutput{Stdout: "No new maven installations found.\n"}).
		On("link --detect mvn2", core.ProcessOutput{ExitCode: 1, Stderr: "mvn2: the plugin cannot detect SDKs installed elsewhere\n"}).
		On("alias list nodejs", core.ProcessOutput{Stdout: "nodejs@lts -> nodejs@22.21.0\n"})
}

// systemModel is the model of the machine of the application with a ready vfox,
// whose commands on the PATH are those given, if any.
func systemModel(t *testing.T, runner *testsupport.FakeProcessRunner, options state.WorkspaceOptions, home string, commands ...vfox.CommandPath) *state.EnvModel {
	t.Helper()
	if options.FindCommands == nil {
		options.FindCommands = func(_ string, names []string) ([]vfox.CommandPath, error) {
			var found []vfox.CommandPath
			for _, command := range commands {
				if slices.Contains(names, command.Name) {
					found = append(found, command)
				}
			}
			return found, nil
		}
	}
	if options.Profiles == nil {
		options.Profiles = profiletest.Registry(t, profile.CurrentPlatform())
	}
	m := modelIn(t, runner, home, options)
	m.Workspace().Start()
	m.Vfox.Check()
	waitFor(t, "the installed SDKs", func() bool { return m.Installed.HasValue() && !m.Installed.IsLoading() })
	return m
}

// states are the states of the plugins of a snapshot, as `name=state`.
func states(snapshot state.SystemSDKs) string {
	var result []string
	for _, plugin := range snapshot.Plugins {
		result = append(result, plugin.Plugin+"="+string(plugin.State))
	}
	return strings.Join(result, " ")
}

func detections(runner *testsupport.FakeProcessRunner) []string {
	var names []string
	for _, call := range runner.Calls("link --detect") {
		names = append(names, call.Arguments[len(call.Arguments)-1])
	}
	slices.Sort(names)
	return names
}

func TestTheSystemSDKsAreFoundByEachPluginAndKept(t *testing.T) {
	runner := systemRunner()
	m := systemModel(t, runner, state.WorkspaceOptions{}, "/home/u",
		vfox.CommandPath{Name: "go", Path: "/usr/local/go/bin/go"}, vfox.CommandPath{Name: "node", Path: "/usr/bin/node"},
		vfox.CommandPath{Name: "python", Path: "/usr/bin/python"}, vfox.CommandPath{Name: "python3", Path: "/usr/bin/python3"})
	if got := m.System.Snapshot(); got.Scanning || got.Err != nil || states(got) != "maven=pending mvn2=pending nodejs=pending" || got.Suggestions != nil {
		t.Fatalf("before it looks: %+v", got)
	}
	if len(detections(runner)) != 0 {
		t.Fatal("a snapshot looks")
	}
	var changes atomic.Int32
	m.System.AddListener(func() { changes.Add(1) })
	<-m.System.Ensure()
	snapshot := m.System.Snapshot()
	// The SDK of /usr/local, which holds other programs, is not counted as one to
	// link.
	if snapshot.Scanning || states(snapshot) != "maven=done mvn2=unsupported nodejs=done" || snapshot.Found() != 0 ||
		len(snapshot.Outside) != 3 || !snapshot.Outside[1].Installs[0].Shared {
		t.Fatalf("%+v", snapshot)
	}
	node := snapshot.Plugins[2]
	if want := []vfox.DetectedInstall{{Version: "system", Path: "/usr/local", Note: "of the system"}}; !reflect.DeepEqual(node.Found, want) ||
		len(node.Skipped) != 1 || node.Skipped[0].Existing != "22.21.0" || node.Err != nil || node.Checked.IsZero() {
		t.Errorf("nodejs %+v", node)
	}
	// The plugins that are added are not suggested, whatever commands are there.
	want := []state.PluginSuggestion{
		{Plugin: "golang", Commands: []vfox.CommandPath{{Name: "go", Path: "/usr/local/go/bin/go"}}},
		{Plugin: "python", Commands: []vfox.CommandPath{{Name: "python3", Path: "/usr/bin/python3"}, {Name: "python", Path: "/usr/bin/python"}}},
	}
	if !reflect.DeepEqual(snapshot.Suggestions, want) {
		t.Errorf("suggestions %+v", snapshot.Suggestions)
	}
	if changes.Load() < 4 {
		t.Errorf("the changes told: %d", changes.Load())
	}
	if kept, ok := m.System.Plugin("nodejs"); !ok || len(kept.Found) != 1 {
		t.Errorf("%+v", kept)
	}
	// What is found stays: nothing looks again until something changes it, and a
	// person asks to.
	<-m.System.Ensure()
	if got := detections(runner); !slices.Equal(got, []string{"maven", "mvn2", "nodejs"}) {
		t.Errorf("looked with %v", got)
	}
	<-m.System.Rescan()
	if got := detections(runner); len(got) != 6 || states(m.System.Snapshot()) != "maven=done mvn2=unsupported nodejs=done" {
		t.Errorf("looked with %v", got)
	}
}

func TestResultsAppearAsTheyComeAndFewPluginsLookAtOnce(t *testing.T) {
	var running, most, started atomic.Int32
	release := make(chan struct{})
	slow := func(name string) func() core.ProcessOutput {
		return func() core.ProcessOutput {
			now := running.Add(1)
			for {
				seen := most.Load()
				if now <= seen || most.CompareAndSwap(seen, now) {
					break
				}
			}
			// The first look ends at once, the others once they are let go.
			if started.Add(1) > 1 {
				<-release
			}
			running.Add(-1)
			return core.ProcessOutput{Stdout: "No new " + name + " installations found.\n"}
		}
	}
	list := "All installed sdk versions\n"
	runner := testsupport.FixtureRunner()
	for i := range 9 {
		name := fmt.Sprintf("p%02d", i)
		list += "├──" + name + "\n"
		runner.OnDynamic("link --detect "+name, slow(name))
	}
	runner.On("list", core.ProcessOutput{Stdout: list}).On("current", core.ProcessOutput{})
	m := systemModel(t, runner, state.WorkspaceOptions{}, "/home/u")
	done := m.System.Ensure()
	// One plugin ends while the others wait: what it found shows.
	count := func(snapshot state.SystemSDKs, wanted state.DetectionState) int {
		n := 0
		for _, plugin := range snapshot.Plugins {
			if plugin.State == wanted {
				n++
			}
		}
		return n
	}
	waitFor(t, "the first result and the others to run", func() bool {
		got := m.System.Snapshot()
		return got.Scanning && count(got, state.DetectionDone) == 1 && count(got, state.DetectionRunning) == 4 && running.Load() == 4
	})
	if got := m.System.Snapshot(); count(got, state.DetectionPending) != 4 {
		t.Errorf("waiting: %s", states(got))
	}
	// Asking again while it looks starts nothing, and closes when all is done.
	again := m.System.Ensure()
	select {
	case <-again:
		t.Fatal("it is done while plugins wait")
	default:
	}
	close(release)
	<-done
	<-again
	if most.Load() != 4 || len(detections(runner)) != 9 || m.System.Snapshot().Scanning {
		t.Errorf("at once %d, looked %d times", most.Load(), len(detections(runner)))
	}
}

func TestAPluginWithoutTheHookIsNotAsked(t *testing.T) {
	home := pluginHome(t, "mvn2", map[string]string{"metadata.lua": `PLUGIN.name = "maven"`, "hooks/available.lua": ""})
	runner := systemRunner()
	m := systemModel(t, runner, state.WorkspaceOptions{}, home, vfox.CommandPath{Name: "mvn", Path: "/usr/bin/mvn"})
	<-m.System.Ensure()
	if got := detections(runner); !slices.Equal(got, []string{"maven", "nodejs"}) {
		t.Errorf("looked with %v", got)
	}
	if got := states(m.System.Snapshot()); got != "maven=done mvn2=unsupported nodejs=done" {
		t.Errorf("%s", got)
	}
}

// A plugin added under an alias declares what it is, which is not suggested.
func TestAnAliasedPluginIsNotSuggested(t *testing.T) {
	home := pluginHome(t, "mvn2", map[string]string{"metadata.lua": "PLUGIN = {}\nPLUGIN.name = \"golang\"\n", "hooks/detect.lua": ""})
	m := systemModel(t, systemRunner(), state.WorkspaceOptions{}, home, vfox.CommandPath{Name: "go", Path: "/usr/bin/go"},
		vfox.CommandPath{Name: "gradle", Path: "/usr/bin/gradle"})
	<-m.System.Ensure()
	var suggested []string
	for _, suggestion := range m.System.Snapshot().Suggestions {
		suggested = append(suggested, suggestion.Plugin)
	}
	if !slices.Equal(suggested, []string{"gradle"}) {
		t.Errorf("suggested %v", suggested)
	}
}

func TestTheFailureOfAPluginIsKeptAndTold(t *testing.T) {
	runner := systemRunner().On("link --detect maven", core.ProcessOutput{ExitCode: 1,
		Stderr: "plugin [Detect] method error: C:\\x\\detect.lua:7: attempt to call a non-function object\n"})
	m := systemModel(t, runner, state.WorkspaceOptions{OS: "windows"}, t.TempDir())
	<-m.System.Ensure()
	maven, _ := m.System.Plugin("maven")
	if maven.State != state.DetectionFailed || !errors.Is(maven.Err, vfox.ErrDetectBrokenOnWindows) {
		t.Fatalf("%+v", maven)
	}
	// It is not tried again until a person asks.
	<-m.System.Ensure()
	if got := detections(runner); len(got) != 3 {
		t.Errorf("looked with %v", got)
	}
}

func TestAnOldVfoxIsNeverAskedForTheSystemSDKs(t *testing.T) {
	runner := systemRunner().On("--version", core.ProcessOutput{Stdout: "vfox version 1.0.13\n"})
	var looked atomic.Int32
	m := modelIn(t, runner, "/home/u", state.WorkspaceOptions{FindCommands: func(string, []string) ([]vfox.CommandPath, error) {
		looked.Add(1)
		return nil, nil
	}})
	m.Workspace().Start()
	m.Vfox.Check()
	waitFor(t, "the installed SDKs", func() bool { return m.Installed.HasValue() })
	if m.Vfox.Availability() != state.VfoxOutdated {
		t.Fatal(m.Vfox.Availability())
	}
	<-m.System.Ensure()
	<-m.System.Rescan()
	if got := m.System.Snapshot(); got.Plugins != nil || got.Scanning || len(detections(runner)) != 0 || looked.Load() != 0 {
		t.Errorf("%+v %v", got, detections(runner))
	}
}

// What a task changes is looked for again, and only that.
func TestTasksPutOutOfDateWhatTheyChange(t *testing.T) {
	var installed atomic.Value
	installed.Store("All installed sdk versions\n├──maven\n└─┬nodejs\n  └──22.21.0\n")
	runner := systemRunner().
		OnDynamic("list", func() core.ProcessOutput { return core.ProcessOutput{Stdout: installed.Load().(string)} }).
		On("current", core.ProcessOutput{}).
		On("link --detect deno", core.ProcessOutput{Stdout: "No new deno installations found.\n"})
	m := systemModel(t, runner, state.WorkspaceOptions{}, "/home/u", vfox.CommandPath{Name: "deno", Path: "/usr/bin/deno"})
	<-m.System.Ensure()
	asked := func() []string {
		got := detections(runner)
		return got
	}
	if got := asked(); !slices.Equal(got, []string{"maven", "nodejs"}) {
		t.Fatalf("looked with %v", got)
	}
	run := func(command vfox.VfoxCommand, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		task := m.Run(command)
		// What the task changed is put out of date as the queue tells of its end.
		<-task.Done()
		waitFor(t, "the installed SDKs", func() bool { return !m.Installed.IsLoading() })
	}
	run(m.Cli.Link("nodejs", "system", "/usr/local", false))
	if got := asked(); !slices.Equal(got, []string{"maven", "nodejs"}) {
		t.Fatalf("a task looks by itself: %v", got)
	}
	<-m.System.Ensure()
	if got := asked(); !slices.Equal(got, []string{"maven", "nodejs", "nodejs"}) {
		t.Fatalf("after a link: %v", got)
	}
	// A plugin that is added is looked with, and no longer suggested; one that is
	// removed is gone.
	if got := m.System.Snapshot().Suggestions; len(got) != 1 || got[0].Plugin != "deno" {
		t.Fatalf("%+v", got)
	}
	installed.Store("All installed sdk versions\n├──deno\n└─┬nodejs\n  └──22.21.0\n")
	run(m.Cli.AddPlugin("deno", "", ""))
	run(m.Cli.RemovePlugin("maven"))
	<-m.System.Ensure()
	if got := states(m.System.Snapshot()); got != "deno=done nodejs=done" || m.System.Snapshot().Suggestions != nil {
		t.Errorf("%s %+v", got, m.System.Snapshot().Suggestions)
	}
	if got := asked(); !slices.Equal(got, []string{"deno", "maven", "nodejs", "nodejs"}) {
		t.Errorf("after adding and removing: %v", got)
	}
	// Using a version changes nothing of the SDKs.
	run(m.Cli.Use("nodejs", "22.21.0", core.UseScopeGlobal, ""))
	<-m.System.Ensure()
	run(m.Cli.UpdateAllPlugins(), nil)
	<-m.System.Ensure()
	if got := asked(); !slices.Equal(got, []string{"deno", "deno", "maven", "nodejs", "nodejs", "nodejs"}) {
		t.Errorf("after updating all: %v", got)
	}
}

// Another vfox, or another configuration of it, answers anew.
func TestAChangeOfVfoxForgetsTheSystemSDKs(t *testing.T) {
	runner := systemRunner()
	m := systemModel(t, runner, state.WorkspaceOptions{}, "/home/u")
	<-m.System.Ensure()
	m.UpdatePreference(func(current settings.EnvironmentSettings) settings.EnvironmentSettings {
		current.VfoxExecutable = "/opt/vfox"
		return current
	})
	waitFor(t, "the results to be forgotten", func() bool {
		_, kept := m.System.Plugin("nodejs")
		return !kept && m.Vfox.Availability() == state.VfoxReady && !m.Vfox.Checking() && !m.Installed.IsLoading()
	})
	<-m.System.Ensure()
	if got := detections(runner); len(got) != 6 {
		t.Errorf("looked with %v", got)
	}
}

func TestDetectKeepsWhatTheSystemSDKsShow(t *testing.T) {
	runner := systemRunner()
	m := systemModel(t, runner, state.WorkspaceOptions{}, "/home/u")
	detail := m.SdkDetail("nodejs")
	defer detail.Dispose()
	<-detail.Detected.EnsureLoaded()
	found, ok := detail.Detected.Value()
	if !ok || len(found) != 1 || len(detail.Skipped()) != 1 || detail.Skipped()[0].Reason != vfox.SkipInstalled {
		t.Fatalf("%+v %v", found, detail.Skipped())
	}
	if kept, ok := m.System.Plugin("nodejs"); !ok || kept.State != state.DetectionDone || len(kept.Found) != 1 {
		t.Errorf("%+v", kept)
	}
	// What the detail found is not looked for again.
	<-m.System.Ensure()
	if got := detections(runner); !slices.Equal(got, []string{"maven", "mvn2", "nodejs"}) {
		t.Errorf("looked with %v", got)
	}
	if _, err := m.System.Detect("mvn2"); !errors.Is(err, vfox.ErrDetectUnsupported) {
		t.Errorf("%v", err)
	}
	// A name of no added plugin is not kept.
	if _, err := m.System.Detect("ruby"); err == nil {
		t.Error("ruby answers")
	}
	if _, ok := m.System.Plugin("ruby"); ok {
		t.Error("ruby is kept")
	}
}

// The machine of the captures of vfox 1.1.0 that has SDKs of its own, which the
// screens show.
func TestTheSystemSDKsOfTheCapturedMachine(t *testing.T) {
	m := systemModel(t, testsupport.SystemRunner(), state.WorkspaceOptions{}, "/home/u")
	<-m.System.Ensure()
	<-m.RefreshDoctor()
	snapshot := m.System.Snapshot()
	if got := states(snapshot); got != "flutter=done golang=done java=done maven=done mvn2=unsupported nodejs=done" || snapshot.Found() != 5 {
		t.Errorf("%s with %d finds", got, snapshot.Found())
	}
	flutter, _ := m.System.Plugin("flutter")
	if len(flutter.Skipped) != 2 || flutter.Skipped[0].Reason != vfox.SkipLinked || flutter.Skipped[1].Reason != vfox.SkipInstalled {
		t.Errorf("%+v", flutter.Skipped)
	}
	if report, _ := m.Doctor.Value(); len(report.Findings) != 4 || len(report.Drifted("flutter")) != 2 {
		t.Errorf("%+v %v", report, m.Doctor.Error())
	}
}

// An environment that is stopped is not looked into, which would start it; once it
// runs, the commands are looked for with one script.
func TestTheSystemSDKsOfAnotherEnvironment(t *testing.T) {
	inside := systemRunner()
	container := testsupport.NewFakeEnvironment(box("container:s", false), inside, "/root")
	workspace := state.NewWorkspace(state.WorkspaceOptions{
		Runner: testsupport.FixtureRunner(), SettingsStore: settings.NewMemorySettingsStore(settings.DefaultSettings()),
		Environment: map[string]string{"HOME": "/home/u"}, Discover: testsupport.Discover(container),
		Profiles:     profiletest.Registry(t, profile.CurrentPlatform()),
		FindInstalls: fakemachine.None,
	})
	t.Cleanup(workspace.Dispose)
	workspace.Start()
	<-workspace.Discover()
	m := model(t, workspace, "container:s")
	m.Vfox.EnsureChecked()
	<-m.System.Ensure()
	<-m.System.Rescan()
	if m.Vfox.Availability() != state.VfoxStopped || container.Starts() != 0 || len(inside.Invocations()) != 0 {
		t.Fatalf("%v %+v", m.Vfox.Availability(), inside.Invocations())
	}
	if err := <-workspace.StartEnvironment("container:s"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the installed SDKs", func() bool { return m.Installed.HasValue() })
	<-m.System.Ensure()
	var scripts []testsupport.ProcessCall
	for _, call := range inside.Invocations() {
		if call.Executable == "sh" {
			scripts = append(scripts, call)
		}
	}
	if len(scripts) != 1 || !slices.Contains(scripts[0].Arguments, "python3") || !slices.Contains(scripts[0].Arguments, "javac") {
		t.Errorf("the scripts %+v", scripts)
	}
	if got := states(m.System.Snapshot()); got != "maven=done mvn2=unsupported nodejs=done" {
		t.Errorf("%s", got)
	}
}

func TestEnsureReadsTheInstalledSDKsFirstAndKeepsAFailureAWhile(t *testing.T) {
	var broken sync.Mutex
	failing := true
	runner := systemRunner().OnDynamic("list", func() core.ProcessOutput {
		broken.Lock()
		defer broken.Unlock()
		if failing {
			return core.ProcessOutput{ExitCode: 1, Stderr: "no list"}
		}
		return testsupport.FixtureOutput("list", 0)
	}).On("current", core.ProcessOutput{Stdout: "maven -> 3.9.16\n"})
	m := modelIn(t, runner, "/home/u", state.WorkspaceOptions{FindCommands: func(string, []string) ([]vfox.CommandPath, error) { return nil, nil }})
	m.Workspace().Start()
	m.Vfox.Check()
	waitFor(t, "the failure", func() bool { return m.Installed.Error() != nil && !m.Installed.IsLoading() })
	var changes atomic.Int32
	// A listener that is slow, as on a busy machine: the looks end once it was told.
	m.System.AddListener(func() {
		time.Sleep(5 * time.Millisecond)
		changes.Add(1)
	})
	<-m.System.Ensure()
	if got := m.System.Snapshot(); got.Err == nil || got.Plugins != nil || len(runner.Calls("list")) != 1 {
		t.Fatalf("%+v after %d lists", got, len(runner.Calls("list")))
	}
	// Asking again at once, as what listens does, neither reads the list again nor
	// tells of anything.
	before := changes.Load()
	for range 5 {
		<-m.System.Ensure()
	}
	time.Sleep(10 * time.Millisecond)
	if changes.Load() != before || len(runner.Calls("list")) != 1 {
		t.Errorf("%d more changes, %d lists", changes.Load()-before, len(runner.Calls("list")))
	}
	broken.Lock()
	failing = false
	broken.Unlock()
	<-m.System.Rescan()
	if got := m.System.Snapshot(); got.Err != nil || len(got.Plugins) != 3 {
		t.Errorf("%+v", got)
	}
}

func TestAStoppedWorkspaceEndsTheLooks(t *testing.T) {
	release := make(chan struct{})
	runner := systemRunner().OnDynamic("link --detect nodejs", func() core.ProcessOutput {
		<-release
		return core.ProcessOutput{}
	})
	workspace := state.NewWorkspace(state.WorkspaceOptions{
		Runner: runner, SettingsStore: settings.NewMemorySettingsStore(settings.DefaultSettings()),
		Environment: map[string]string{"HOME": "/home/u"}, Locator: vfox.NewVfoxLocator(map[string]string{}, func(string) bool { return true }),
		FindCommands: func(string, []string) ([]vfox.CommandPath, error) { return nil, env.ErrNotRunning },
		FindInstalls: fakemachine.None,
	})
	m := workspace.Local
	workspace.Start()
	m.Vfox.Check()
	done := m.System.Ensure()
	waitFor(t, "the look of nodejs", func() bool { return len(runner.Calls("link --detect nodejs")) == 1 })
	workspace.Dispose()
	close(release)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the looks do not end")
	}
}
