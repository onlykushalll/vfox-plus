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
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/state"
)

// sshHosts makes the environments of the SSH hosts of the tests, and keeps the
// ones that it made, by the destination of each.
type sshHosts struct {
	mu     sync.Mutex
	made   map[string][]*testsupport.FakeEnvironment
	runner *testsupport.FakeProcessRunner
}

func newSSHHosts() *sshHosts {
	return &sshHosts{made: map[string][]*testsupport.FakeEnvironment{}, runner: testsupport.FixtureRunner()}
}

func (h *sshHosts) make(spec settings.SSHHost) env.Environment {
	h.mu.Lock()
	defer h.mu.Unlock()
	place := testsupport.NewFakeEnvironment(env.Info{
		ID: spec.ID, Kind: env.KindSSH, Name: spec.Name, Detail: spec.Address(), Instance: spec.Address(),
	}, h.runner, "/home/u")
	h.made[spec.Destination] = append(h.made[spec.Destination], place)
	return place
}

// of is the environment that was made for destination last.
func (h *sshHosts) of(t *testing.T, destination string) *testsupport.FakeEnvironment {
	t.Helper()
	h.mu.Lock()
	defer h.mu.Unlock()
	made := h.made[destination]
	if len(made) == 0 {
		t.Fatalf("no host of %s was made", destination)
	}
	return made[len(made)-1]
}

// sshWorkspace is a workspace with the hosts of the settings, and the containers
// given.
func sshWorkspace(t *testing.T, hosts *sshHosts, discoveries *atomic.Int32, saved []settings.SSHHost, environments ...env.Environment) *state.Workspace {
	t.Helper()
	defaults := settings.DefaultSettings()
	defaults.SSHHosts = saved
	workspace := state.NewWorkspace(state.WorkspaceOptions{
		Runner: testsupport.FixtureRunner(), SettingsStore: settings.NewMemorySettingsStore(defaults),
		Environment: map[string]string{"HOME": "/home/u"},
		Locator:     vfox.NewVfoxLocator(map[string]string{}, func(path string) bool { return path == "/usr/bin/vfox" }),
		Discover: func(ctx context.Context) ([]env.Environment, []error) {
			discoveries.Add(1)
			return testsupport.Discover(environments...)(ctx)
		},
		SSH: hosts.make,
	})
	t.Cleanup(workspace.Dispose)
	workspace.Start()
	<-workspace.Discover()
	return workspace
}

func listed(workspace *state.Workspace) string {
	var ids []string
	for _, info := range workspace.Environments() {
		ids = append(ids, info.ID)
	}
	return strings.Join(ids, " ")
}

var (
	build = settings.SSHHost{ID: "ssh:aaaaaaaaaaaa", Name: "Build box", Destination: "me@build"}
	db    = settings.SSHHost{ID: "ssh:bbbbbbbbbbbb", Name: "db", Destination: "db", Port: 2222}
)

func TestTheSSHHostsAreListedAfterTheOthers(t *testing.T) {
	hosts := newSSHHosts()
	var discoveries atomic.Int32
	container := testsupport.NewFakeEnvironment(box("container:a", true), testsupport.FixtureRunner(), "/root")
	workspace := sshWorkspace(t, hosts, &discoveries, []settings.SSHHost{build}, container)
	if got := listed(workspace); got != "local container:a ssh:aaaaaaaaaaaa" {
		t.Fatalf("listed %s", got)
	}
	var notified atomic.Int32
	defer workspace.AddListener(func() { notified.Add(1) })()
	// A host that is added is listed at once, without looking for the others.
	before := discoveries.Load()
	workspace.Settings.Update(func(s settings.AppSettings) settings.AppSettings {
		s.SetSSHHost(db)
		return s
	})
	if got := listed(workspace); got != "local container:a ssh:aaaaaaaaaaaa ssh:bbbbbbbbbbbb" || notified.Load() == 0 || discoveries.Load() != before {
		t.Fatalf("listed %s, %d notices, %d discoveries", got, notified.Load(), discoveries.Load()-before)
	}
	if info := workspace.Environments()[3]; info.Name != "db" || info.Detail != "db:2222" || info.Running {
		t.Errorf("info %+v", info)
	}
	// Other settings change nothing, and a discovery keeps the hosts.
	workspace.Settings.Update(func(s settings.AppSettings) settings.AppSettings {
		s.UpdateMirror = "https://mirror.example/"
		return s
	})
	<-workspace.Discover()
	if got := listed(workspace); got != "local container:a ssh:aaaaaaaaaaaa ssh:bbbbbbbbbbbb" || len(hosts.made["me@build"]) != 1 {
		t.Errorf("listed %s, %d made", got, len(hosts.made["me@build"]))
	}
}

// Nothing connects to a host before the user does, which connects it for good.
func TestAHostConnectsOnRequestAndStaysConnected(t *testing.T) {
	hosts := newSSHHosts()
	var discoveries atomic.Int32
	workspace := sshWorkspace(t, hosts, &discoveries, []settings.SSHHost{build})
	m := model(t, workspace, build.ID)
	m.Vfox.EnsureChecked()
	place := hosts.of(t, build.Destination)
	if m.Vfox.Availability() != state.VfoxStopped || !errors.Is(m.Vfox.Error(), env.ErrNotRunning) || place.Starts() != 0 {
		t.Fatalf("%v %v", m.Vfox.Availability(), m.Vfox.Error())
	}
	// A connection that fails says why, until the next one is tried.
	refused := &env.SSHError{Failure: env.SSHAuthentication, Host: "me@build", Command: "ssh me@build", Message: "Permission denied (publickey)."}
	place.SetFailure(refused)
	err := <-workspace.StartEnvironment(build.ID)
	if !errors.Is(err, refused) || !errors.Is(m.StartFailure(), refused) || m.Starting() || m.Info().Running {
		t.Fatalf("%v %v", err, m.StartFailure())
	}
	place.SetFailure(nil)
	before := discoveries.Load()
	if err := <-workspace.StartEnvironment(build.ID); err != nil {
		t.Fatal(err)
	}
	if m.StartFailure() != nil || !m.Info().Running || discoveries.Load() != before {
		t.Fatalf("failure %v, %+v, %d discoveries", m.StartFailure(), m.Info(), discoveries.Load()-before)
	}
	if m.Vfox.Availability() != state.VfoxReady {
		t.Fatalf("%v %v", m.Vfox.Availability(), m.Vfox.Error())
	}
	waitFor(t, "the installed SDKs", func() bool { return m.Installed.HasValue() })
	<-workspace.Discover()
	if !m.Info().Running || m.Vfox.Availability() != state.VfoxReady || !m.Installed.HasValue() {
		t.Fatalf("after a discovery: %v %+v", m.Vfox.Availability(), m.Info())
	}
	// A connected host that cannot be reached stays connected, and a check or a
	// discovery tries it again.
	place.SetFailure(&env.SSHError{Failure: env.SSHUnreachable, Host: "me@build", Message: "Connection refused"})
	m.Vfox.Check()
	var failure *env.SSHError
	if m.Vfox.Availability() != state.VfoxBroken || !errors.As(m.Vfox.Error(), &failure) || !m.Info().Running {
		t.Fatalf("%v %v", m.Vfox.Availability(), m.Vfox.Error())
	}
	place.SetFailure(nil)
	<-workspace.Discover()
	waitFor(t, "vfox to be checked again", func() bool { return m.Vfox.Availability() == state.VfoxReady })
}

// A new name keeps a host connected, with what was read of it; another machine
// under the same entry is connected to anew, and a removed host is gone.
func TestEditingAndRemovingAHost(t *testing.T) {
	hosts := newSSHHosts()
	var discoveries atomic.Int32
	workspace := sshWorkspace(t, hosts, &discoveries, []settings.SSHHost{build, db})
	m := model(t, workspace, build.ID)
	if err := <-workspace.StartEnvironment(build.ID); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the installed SDKs", func() bool { return m.Installed.HasValue() })
	original := hosts.of(t, build.Destination)
	connections := original.Connections()
	m.UpdatePreference(func(current settings.EnvironmentSettings) settings.EnvironmentSettings {
		current.ExtraEnvironment["MIRROR"] = "x"
		return current
	})
	// vfox is checked again in the background, which connects to the host anew.
	waitFor(t, "the check of the new variables", func() bool {
		return original.Connections() > connections && m.Vfox.Availability() == state.VfoxReady && !m.Vfox.Checking()
	})
	renamed := build
	renamed.Name = "Builder"
	workspace.Settings.Update(func(s settings.AppSettings) settings.AppSettings {
		s.SetSSHHost(renamed)
		return s
	})
	if info := m.Info(); info.Name != "Builder" || !info.Running || !m.Installed.HasValue() || m.Vfox.Availability() != state.VfoxReady {
		t.Fatalf("renamed: %v %+v", m.Vfox.Availability(), info)
	}
	if original.Forgotten() || hosts.of(t, build.Destination) == original || m.Preference().ExtraEnvironment["MIRROR"] != "x" {
		t.Errorf("the renamed host: forgotten %v, settings %+v", original.Forgotten(), m.Preference())
	}
	// Another machine: the connection is gone, and what the entry kept stays.
	before := hosts.of(t, build.Destination)
	moved := renamed
	moved.Destination = "me@other"
	workspace.Settings.Update(func(s settings.AppSettings) settings.AppSettings {
		s.SetSSHHost(moved)
		return s
	})
	if info := m.Info(); info.Running || m.Vfox.Availability() != state.VfoxUnknown || m.Installed.HasValue() || !before.Forgotten() {
		t.Fatalf("moved: %v %+v, forgotten %v", m.Vfox.Availability(), info, before.Forgotten())
	}
	m.Vfox.Check()
	if m.Vfox.Availability() != state.VfoxStopped || m.Preference().ExtraEnvironment["MIRROR"] != "x" {
		t.Fatalf("moved: %v %+v", m.Vfox.Availability(), m.Preference())
	}
	if err := <-workspace.StartEnvironment(build.ID); err != nil {
		t.Fatal(err)
	}
	// Removing a host forgets it with its settings; its model stays, with its
	// tasks.
	current := hosts.of(t, "me@other")
	workspace.Settings.Update(func(s settings.AppSettings) settings.AppSettings {
		s.RemoveSSHHost(build.ID)
		return s
	})
	if got := listed(workspace); got != "local ssh:bbbbbbbbbbbb" || !current.Forgotten() {
		t.Fatalf("listed %s, forgotten %v", got, current.Forgotten())
	}
	if again, ok := workspace.Model(build.ID); !ok || again != m || m.Info().Running {
		t.Errorf("the model of the removed host: %v %+v", ok, m.Info())
	}
	if !workspace.Settings.Settings().Environment(build.ID).IsEmpty() {
		t.Errorf("settings %+v", workspace.Settings.Settings().Environments)
	}
	if err := <-workspace.StartEnvironment(build.ID); !errors.Is(err, env.ErrForgotten) {
		t.Errorf("starting a removed host: %v", err)
	}
	// The settings of the host went too, so that vfox may be checked again in the
	// background.
	m.Vfox.Check()
	waitFor(t, "vfox of a removed host to fail", func() bool {
		return m.Vfox.Availability() == state.VfoxBroken && errors.Is(m.Vfox.Error(), env.ErrForgotten)
	})
	// A model of a host that was never asked for goes with it.
	workspace.Settings.Update(func(s settings.AppSettings) settings.AppSettings {
		s.RemoveSSHHost(db.ID)
		return s
	})
	if _, ok := workspace.Model(db.ID); ok || listed(workspace) != "local" {
		t.Errorf("listed %s", listed(workspace))
	}
}

// Without a way to make them, a workspace lists no SSH hosts.
func TestAWorkspaceWithoutSSH(t *testing.T) {
	defaults := settings.DefaultSettings()
	defaults.SSHHosts = []settings.SSHHost{build}
	workspace := state.NewWorkspace(state.WorkspaceOptions{Runner: testsupport.FixtureRunner(), SettingsStore: settings.NewMemorySettingsStore(defaults)})
	t.Cleanup(workspace.Dispose)
	workspace.Start()
	if got := listed(workspace); got != "local" {
		t.Errorf("listed %s", got)
	}
}

// The projects of a host are those that the user added; the development
// containers of this machine are not on it.
func TestAHostSuggestsNoProjects(t *testing.T) {
	hosts := newSSHHosts()
	var discoveries atomic.Int32
	info := box("container:a", true)
	info.Project = "/home/me/project"
	container := testsupport.NewFakeEnvironment(info, testsupport.FixtureRunner(), "/root")
	workspace := sshWorkspace(t, hosts, &discoveries, []settings.SSHHost{build}, container)
	if got := model(t, workspace, build.ID).Projects.Suggestions(); len(got) != 0 {
		t.Errorf("suggested %q", got)
	}
	if got := workspace.Local.Projects.Suggestions(); len(got) != 1 {
		t.Errorf("the computer suggests %q", got)
	}
}

// releasedHost is the environment of an SSH host that notes when the application
// releases what it holds of it.
type releasedHost struct {
	*testsupport.FakeEnvironment
	release func()
}

// Release notes the release of the host (see env.Release).
func (h releasedHost) Release() { h.release() }

// Quitting ends the tasks of a host, whose commands are ended over the connection
// that the application holds, before it releases that connection.
func TestQuittingEndsTheTasksBeforeTheConnections(t *testing.T) {
	hosts := newSSHHosts()
	process := testsupport.NewFakeRunningProcess()
	hosts.runner.OnStart("install --yes nodejs@22.21.0", func() *testsupport.FakeRunningProcess { return process })
	var task atomic.Pointer[state.VfoxTask]
	var releases atomic.Int32
	defaults := settings.DefaultSettings()
	defaults.SSHHosts = []settings.SSHHost{build}
	workspace := state.NewWorkspace(state.WorkspaceOptions{
		Runner: testsupport.FixtureRunner(), SettingsStore: settings.NewMemorySettingsStore(defaults),
		Environment: map[string]string{"HOME": "/home/u"},
		Locator:     vfox.NewVfoxLocator(map[string]string{}, func(path string) bool { return path == "/usr/bin/vfox" }),
		Discover:    testsupport.Discover(),
		SSH: func(spec settings.SSHHost) env.Environment {
			return releasedHost{hosts.make(spec).(*testsupport.FakeEnvironment), func() {
				running := task.Load()
				if running == nil {
					return
				}
				releases.Add(1)
				select {
				case <-running.Done():
				default:
					t.Error("the connection is released while the task runs")
				}
				if !process.IsKilled() {
					t.Error("the connection is released before the task is ended")
				}
			}}
		},
	})
	t.Cleanup(workspace.Dispose)
	workspace.Start()
	<-workspace.Discover()
	if err := <-workspace.StartEnvironment(build.ID); err != nil {
		t.Fatal(err)
	}
	m := model(t, workspace, build.ID)
	waitFor(t, "vfox", func() bool { return m.Vfox.Availability() == state.VfoxReady })
	command, err := m.Cli.Install("nodejs", "22.21.0")
	if err != nil {
		t.Fatal(err)
	}
	running := m.Run(command)
	waitFor(t, "the installation", func() bool { _, started := running.StartedAt(); return started })
	task.Store(running)
	workspace.Quit()
	if releases.Load() != 1 || running.Status().IsActive() {
		t.Errorf("%d releases, the task %s", releases.Load(), running.Status())
	}
}
