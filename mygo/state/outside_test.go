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
	"testing"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/installs"
	"github.com/version-fox/vfox-plus/mygo/core/profile"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/state"
)

// fakeInstalls are the installs that a test says the machine has.
type fakeInstalls struct {
	mu    sync.Mutex
	found []installs.Install
	err   error
	looks int
	asked []string
}

func (f *fakeInstalls) find(environment string, rules map[string][]profile.InstallRule) (installs.Machine, []installs.Install, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.looks++
	f.asked = append(f.asked, environment)
	if len(rules["nodejs"]) == 0 || len(rules["java"]) == 0 {
		return installs.Machine{}, nil, errors.New("the rules of the profiles are missing")
	}
	return installs.Machine{OS: "linux", Environment: map[string]string{"HOME": "/home/u"}}, slices.Clone(f.found), f.err
}

func install(plugin, source, version, path string) installs.Install {
	return installs.Install{Plugin: plugin, Sources: []string{source}, Version: version, Path: path, Resolved: path}
}

// outside are the SDKs of a snapshot, one install or command to a line.
func outside(snapshot state.SystemSDKs) []string {
	var lines []string
	for _, sdk := range snapshot.Outside {
		name := sdk.Plugin
		if !sdk.Added {
			name += " (not added)"
		}
		for _, one := range sdk.Installs {
			line := name + ": " + one.Version + " as " + one.Name + " in " + one.Path + " of " + strings.Join(one.Sources, "+")
			if one.Shared {
				line += " shared"
			}
			if one.Note != "" {
				line += " (" + one.Note + ")"
			}
			lines = append(lines, line)
		}
		for _, command := range sdk.Commands {
			lines = append(lines, name+": "+command.Name+" at "+command.Path)
		}
	}
	return lines
}

func TestTheSDKsBesidesThoseOfVfoxAreOfEachSDK(t *testing.T) {
	apt := install("nodejs", "apt", "18.19.1", "/usr")
	apt.Shared = true
	// A folder that a link leads to, which a linked version names.
	linked := install("nodejs", "manual", "16.0.0", "/opt/node")
	linked.Resolved = "/opt/node-16.0.0"
	machine := &fakeInstalls{found: []installs.Install{
		install("java", "sdkman", "21.0.4", "/home/u/.sdkman/candidates/java/21.0.4-tem"),
		// A version of that name is installed, so that the link takes another name.
		install("nodejs", "nvm", "22.21.0", "/home/u/.nvm/versions/node/v22.21.0"),
		install("nodejs", "fnm", "22.21.0", "/home/u/.local/share/fnm/22.21.0/installation"),
		install("nodejs", "system", "", "/opt/unknown"),
		linked, apt,
		// The plugin finds this one too.
		install("nodejs", "manual", "20.0.0", "/usr/local"),
	}}
	list := "All installed sdk versions\n├─┬maven\n│ └──3.9.16\n└─┬nodejs\n  ├──linked (linked → /opt/node-16.0.0)\n  └──22.21.0\n"
	runner := systemRunner().On("list", core.ProcessOutput{Stdout: list}).On("current", core.ProcessOutput{})
	m := systemModel(t, runner, state.WorkspaceOptions{FindInstalls: machine.find}, "/home/u",
		vfox.CommandPath{Name: "java", Path: "/usr/bin/java"}, vfox.CommandPath{Name: "go", Path: "/usr/local/go/bin/go"},
		vfox.CommandPath{Name: "node", Path: "/usr/bin/node"})
	<-m.System.Ensure()
	snapshot := m.System.Snapshot()
	want := []string{
		"golang (not added): go at /usr/local/go/bin/go",
		"java (not added): 21.0.4 as 21.0.4 in /home/u/.sdkman/candidates/java/21.0.4-tem of sdkman",
		"java (not added): java at /usr/bin/java",
		"nodejs: 22.21.0 as 22.21.0-fnm in /home/u/.local/share/fnm/22.21.0/installation of fnm",
		"nodejs: 22.21.0 as 22.21.0-nvm in /home/u/.nvm/versions/node/v22.21.0 of nvm",
		// /usr/local holds other programs, so that it is not to be linked, whatever
		// name the plugin proposes.
		"nodejs: 20.0.0 as  in /usr/local of manual shared (of the system)",
		"nodejs: 18.19.1 as  in /usr of apt shared",
		"nodejs:  as system in /opt/unknown of system",
	}
	if got := outside(snapshot); !slices.Equal(got, want) {
		t.Errorf("outside:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if got := snapshot.Found(); got != 4 {
		t.Errorf("%d found", got)
	}
	if !slices.Equal(machine.asked, []string{"local"}) {
		t.Errorf("asked %q", machine.asked)
	}
	// What is found stays until the person asks to look again, or the profiles
	// change.
	<-m.System.Ensure()
	if machine.looks != 1 {
		t.Errorf("%d looks", machine.looks)
	}
	m.Profiles.SetUser(nil)
	<-m.System.Ensure()
	if machine.looks != 2 {
		t.Errorf("%d looks after the profiles changed", machine.looks)
	}
	// A look that fails keeps what was found.
	machine.mu.Lock()
	machine.err = errors.New("unreadable")
	machine.mu.Unlock()
	<-m.System.Rescan()
	if got := outside(m.System.Snapshot()); machine.looks != 3 || !slices.Equal(got, want) {
		t.Errorf("%d looks:\n%s", machine.looks, strings.Join(got, "\n"))
	}
}

func TestAPluginAddedUnderAnotherNameHasTheInstallsOfItsSDK(t *testing.T) {
	machine := &fakeInstalls{found: []installs.Install{install("nodejs", "nvm", "20.0.0", "/n")}}
	list := "All installed sdk versions\n└──node\n"
	home := pluginHome(t, "node", map[string]string{"metadata.lua": `PLUGIN = { name = "nodejs", version = "1" }`})
	runner := testsupport.FixtureRunner().On("list", core.ProcessOutput{Stdout: list}).On("current", core.ProcessOutput{}).
		On("link --detect node", core.ProcessOutput{Stdout: "No new node installations found.\n"})
	m := systemModel(t, runner, state.WorkspaceOptions{FindInstalls: machine.find}, home)
	<-m.System.Ensure()
	want := []string{"node: 20.0.0 as 20.0.0 in /n of nvm"}
	waitFor(t, "the install under the added name", func() bool { return reflect.DeepEqual(outside(m.System.Snapshot()), want) })
}

func TestLinkNames(t *testing.T) {
	for _, c := range []struct {
		version string
		sources []string
		want    []string
	}{
		{"1.0", []string{"nvm"}, []string{"1.0", "1.0-nvm", "1.0-nvm-2"}},
		{"1.0", []string{installs.SourcePlugin}, []string{"1.0", "1.0-system", "1.0-system-2"}},
		{"", []string{"installer", "x"}, []string{"system", "installer", "installer-2"}},
		{"", nil, []string{"system", "system-2"}},
		{"latest", []string{"a"}, []string{"latest-a", "latest-a-2"}},
		{"1 0", []string{"a"}, nil},
	} {
		got := state.LinkNames(c.version, c.sources)
		if len(got) > len(c.want) {
			got = got[:len(c.want)]
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("LinkNames(%q, %q) = %q", c.version, c.sources, got)
		}
	}
}

func TestAddingAPluginLinksItsInstalls(t *testing.T) {
	var mu sync.Mutex
	list := "All installed sdk versions\n└─┬maven\n  └──3.9.16\n"
	runner := testsupport.FixtureRunner().OnDynamic("list", func() core.ProcessOutput {
		mu.Lock()
		defer mu.Unlock()
		return core.ProcessOutput{Stdout: list}
	}).On("current", core.ProcessOutput{}).
		OnDynamic("add golang", func() core.ProcessOutput {
			mu.Lock()
			defer mu.Unlock()
			list = "All installed sdk versions\n├──golang\n└─┬maven\n  └──3.9.16\n"
			return core.ProcessOutput{}
		}).
		On("alias list golang", core.ProcessOutput{Stdout: "golang@1.23.4 -> golang@1.0\n"}).
		On("link golang@1.23.4-golang-org /usr/local/go", core.ProcessOutput{Stdout: "Linked\n"}).
		On("add ruby", core.ProcessOutput{ExitCode: 1, Stderr: "no such plugin\n"})
	m := systemModel(t, runner, state.WorkspaceOptions{}, "/home/u")
	type outcome struct {
		linked   int
		problems []error
	}
	told := make(chan outcome, 1)
	task, err := m.AddAndLink("golang", []state.LinkRequest{
		{Names: state.LinkNames("1.23.4", []string{"golang-org"}), Path: "/usr/local/go"},
		{Names: []string{"1.23.4"}, Path: "/opt/go"},
	}, func(linked int, problems []error) { told <- outcome{linked, problems} })
	if err != nil || task.Command.Operation != vfox.OperationAddPlugin {
		t.Fatalf("%+v %v", task, err)
	}
	select {
	case got := <-told:
		var problem *state.LinkNameError
		if got.linked != 1 || len(got.problems) != 1 || !errors.As(got.problems[0], &problem) || problem.Problem != state.LinkNameAlias {
			t.Fatalf("%+v", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the links are not made")
	}
	waitFor(t, "the link", func() bool { return len(runner.Calls("link golang@")) == 1 })
	if got := runner.Calls("link golang@")[0].Arguments; !slices.Equal(got, []string{"link", "golang@1.23.4-golang-org", "/usr/local/go"}) {
		t.Errorf("linked with %q", got)
	}
	// A plugin that cannot be added links nothing.
	task, err = m.AddAndLink("ruby", []state.LinkRequest{{Names: []string{"1"}, Path: "/r"}}, func(int, []error) { t.Error("ruby linked") })
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the failure", func() bool { return task.Status() == state.TaskFailed })
	<-m.System.Ensure()
	if len(runner.Calls("link ruby")) != 0 {
		t.Error("ruby linked")
	}
	for _, links := range [][]state.LinkRequest{nil, {{Path: "/x"}}, {{Names: []string{"a b"}, Path: "/x"}}, {{Names: []string{"a"}}}} {
		if _, err := m.AddAndLink("golang", links, nil); err == nil {
			t.Errorf("%+v is accepted", links)
		}
	}
}

func TestAddingAPluginAgainWhileItIsAddedLinksTheInstallsOfEveryCall(t *testing.T) {
	var mu sync.Mutex
	list := "All installed sdk versions\n└─┬maven\n  └──3.9.16\n"
	adding := make(chan struct{})
	runner := testsupport.FixtureRunner().OnDynamic("list", func() core.ProcessOutput {
		mu.Lock()
		defer mu.Unlock()
		return core.ProcessOutput{Stdout: list}
	}).On("current", core.ProcessOutput{}).
		OnDynamic("add golang", func() core.ProcessOutput {
			<-adding
			mu.Lock()
			defer mu.Unlock()
			list = "All installed sdk versions\n├──golang\n└─┬maven\n  └──3.9.16\n"
			return core.ProcessOutput{}
		}).
		On("link golang@1.23.4 /usr/local/go", core.ProcessOutput{Stdout: "Linked\n"}).
		On("link golang@1.22.0 /opt/go", core.ProcessOutput{Stdout: "Linked\n"})
	m := systemModel(t, runner, state.WorkspaceOptions{}, "/home/u")
	told := make(chan string, 2)
	tell := func(call string) func(int, []error) {
		return func(linked int, problems []error) { told <- fmt.Sprintf("%s: %d %v", call, linked, problems) }
	}
	first, err := m.AddAndLink("golang", []state.LinkRequest{{Names: []string{"1.23.4"}, Path: "/usr/local/go"}}, tell("first"))
	if err != nil {
		t.Fatal(err)
	}
	// Asked again, as for another install of the plugin, and for the same one.
	second, err := m.AddAndLink("golang", []state.LinkRequest{
		{Names: []string{"1.22.0"}, Path: "/opt/go"},
		{Names: []string{"1.23.4", "1.23.4-golang-org"}, Path: "/usr/local/go"},
	}, tell("second"))
	if err != nil || second != first {
		t.Fatalf("%v: a second task", err)
	}
	close(adding)
	for _, want := range []string{"first: 1 []", "second: 2 []"} {
		select {
		case got := <-told:
			if got != want {
				t.Errorf("told %q, want %q", got, want)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("the links are not made")
		}
	}
	waitFor(t, "the links", func() bool { return len(runner.Calls("link golang@")) == 2 })
	if calls := runner.Calls("add golang"); len(calls) != 1 {
		t.Errorf("added %d times", len(calls))
	}
}
