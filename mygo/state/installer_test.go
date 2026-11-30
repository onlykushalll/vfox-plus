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
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/internal/fakemachine"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/state"
)

// onDisk runs the vfox of the fake runner for the executables that exist, as the
// machine would.
type onDisk struct{ *testsupport.FakeProcessRunner }

func (r onDisk) Run(executable string, args []string, options core.ProcessOptions) (core.ProcessOutput, error) {
	if _, err := os.Stat(executable); err != nil {
		return core.ProcessOutput{}, &core.ProcessStartError{Executable: executable, Err: err}
	}
	return r.FakeProcessRunner.Run(executable, args, options)
}

// scripts runs the scripts of an environment, which end well and say nothing,
// and keeps them with their input; the vfox of the fake runner runs the others.
type scripts struct {
	*testsupport.FakeProcessRunner
	mu  *sync.Mutex
	ran *[]ran
}

type ran struct {
	args  []string
	input []byte
}

func (r scripts) keep(args []string, options core.ProcessOptions) {
	r.mu.Lock()
	defer r.mu.Unlock()
	*r.ran = append(*r.ran, ran{slices.Clone(args), slices.Clone(options.Input)})
}

func (r scripts) Run(executable string, args []string, options core.ProcessOptions) (core.ProcessOutput, error) {
	if executable == "sh" {
		r.keep(args, options)
		return core.ProcessOutput{}, nil
	}
	return r.FakeProcessRunner.Run(executable, args, options)
}

func (r scripts) Start(executable string, args []string, options core.ProcessOptions, listener core.ProcessListener) (core.RunningProcess, error) {
	if executable == "sh" {
		r.keep(args, options)
		return testsupport.CompletedProcess(core.ProcessOutput{}), nil
	}
	return r.FakeProcessRunner.Start(executable, args, options, listener)
}

// scripted is an environment whose connections run scripts.
type scripted struct {
	*testsupport.FakeEnvironment
	runner core.ProcessRunner
}

func (s scripted) Connect(ctx context.Context) (*env.Connection, error) {
	connection, err := s.FakeEnvironment.Connect(ctx)
	if connection != nil {
		connection.Runner = s.runner
	}
	return connection, err
}

// installerApp is a workspace on a machine whose home is home, that finds vfox
// only in its home and no package manager, whatever the machine that runs the
// test has, and reads the releases of server.
func installerApp(t *testing.T, home, path string, server *httptest.Server) *state.Workspace {
	t.Helper()
	environment := map[string]string{"HOME": home, "PATH": path}
	workspace := state.NewWorkspace(state.WorkspaceOptions{
		Runner: onDisk{testsupport.FixtureRunner()}, SettingsStore: settings.NewMemorySettingsStore(settings.DefaultSettings()),
		Environment: environment, OS: "linux", FindInstalls: fakemachine.None,
		FindCommands: func(string, []string) ([]vfox.CommandPath, error) { return nil, nil },
		Locator: vfox.NewVfoxLocatorFor("linux", environment, func(candidate string) bool {
			return strings.HasPrefix(candidate, home+"/") && vfox.IsExecutableFile(candidate)
		}),
		VfoxReleases: server.URL + "/latest", HTTPClient: server.Client(),
	})
	t.Cleanup(workspace.Dispose)
	workspace.Start()
	return workspace
}

func TestInstallingVfoxPutsItIntoTheHomeOfTheUser(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the program of the test is a script")
	}
	program := []byte("#!/bin/sh\necho vfox version 1.1.0\n")
	server := testsupport.VfoxReleases(t, runtime.GOARCH, program, nil)
	home := t.TempDir()
	// A vfox that does not run is on the PATH before the folder of the user.
	older := filepath.Join(home, "old", "bin")
	m := installerApp(t, home, older, server).Local
	m.Vfox.Check()
	if m.Vfox.Availability() != state.VfoxNotFound {
		t.Fatalf("%v", m.Vfox.Availability())
	}
	m.UpdatePreference(func(current settings.EnvironmentSettings) settings.EnvironmentSettings {
		current.VfoxExecutable = "/opt/chosen/vfox"
		return current
	})
	if _, err := m.Installer.Install("1.1.0"); !errors.Is(err, state.ErrNotPlanned) {
		t.Errorf("installing without a plan: %v", err)
	}
	var mu sync.Mutex
	var phases []state.InstallPhase
	m.Installer.AddListener(func() {
		mu.Lock()
		defer mu.Unlock()
		if phase := m.Installer.State().Phase; len(phases) == 0 || phases[len(phases)-1] != phase {
			phases = append(phases, phase)
		}
	})
	<-m.Installer.Plan(false)
	planned := m.Installer.State()
	path := home + "/.local/bin/vfox"
	if planned.Phase != state.InstallPlanned || planned.Plan.Version != "1.1.0" || planned.Plan.Path != path || planned.Plan.Replaces ||
		len(planned.Plan.Commands) != 0 || planned.Err != nil {
		t.Fatalf("%+v %+v", planned, planned.Plan)
	}
	if _, err := m.Installer.Install("1.2.0"); !errors.Is(err, state.ErrNotPlanned) {
		t.Errorf("another release: %v", err)
	}
	if err := os.MkdirAll(older, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(older, "vfox"), []byte("#!/bin/sh\nexit 1\n"), 0o700); err != nil { //nolint:gosec // The vfox of the test.
		t.Fatal(err)
	}
	done, err := m.Installer.Install("1.1.0")
	if err != nil {
		t.Fatal(err)
	}
	<-done
	got := m.Installer.State()
	if got.Phase != state.InstallDone {
		t.Fatalf("%+v %v", got, got.Err)
	}
	if content, err := os.ReadFile(path); err != nil || !bytes.Equal(content, program) { //nolint:gosec // A file of the test.
		t.Errorf("%q %v", content, err)
	}
	// The environment runs what was installed, and no longer what was chosen.
	if executable, _ := m.Vfox.Executable(); executable != path || m.Vfox.Availability() != state.VfoxReady || m.Preference().VfoxExecutable != path {
		t.Errorf("%q %v, chosen %q", executable, m.Vfox.Availability(), m.Preference().VfoxExecutable)
	}
	mu.Lock()
	defer mu.Unlock()
	want := []state.InstallPhase{state.InstallPlanning, state.InstallPlanned, state.InstallDownloading, state.InstallWriting, state.InstallDone}
	if !strings.Contains(joinPhases(phases), joinPhases(want)) {
		t.Errorf("phases %v", phases)
	}
}

func joinPhases(phases []state.InstallPhase) string {
	var words []string
	for _, phase := range phases {
		words = append(words, string(phase))
	}
	return strings.Join(words, " ")
}

func TestADownloadThatDoesNotMatchIsNotInstalled(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the program of the test is a script")
	}
	server := testsupport.VfoxReleases(t, runtime.GOARCH, []byte("#!/bin/sh\n"), func([]byte) []byte { return []byte("other") })
	home := t.TempDir()
	m := installerApp(t, home, "", server).Local
	<-m.Installer.Plan(false)
	done, err := m.Installer.Install("1.1.0")
	if err != nil {
		t.Fatal(err)
	}
	<-done
	got := m.Installer.State()
	if got.Phase != state.InstallFailed || got.Err == nil || !strings.Contains(got.Err.Error(), "sha256") || got.Plan == nil {
		t.Fatalf("%+v %v", got, got.Err)
	}
	if _, err := os.Stat(home + "/.local/bin/vfox"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("%v", err)
	}
	// The same plan may be tried again, and planning again keeps nothing of it.
	if done, err := m.Installer.Install("1.1.0"); err != nil {
		t.Error(err)
	} else {
		<-done
	}
	<-m.Installer.Plan(true)
	if got := m.Installer.State(); got.Phase != state.InstallPlanned || got.Err != nil {
		t.Errorf("%+v", got)
	}
}

// While the latest release is looked for again, nothing is installed, which the
// caller is told: the release may be another.
func TestNothingIsInstalledWhileTheReleaseIsLookedForAgain(t *testing.T) {
	releases := testsupport.VfoxReleases(t, runtime.GOARCH, []byte("#!/bin/sh\n"), nil)
	looking := make(chan struct{})
	var held atomic.Bool
	source := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if held.Load() {
			<-looking
		}
		releases.Config.Handler.ServeHTTP(writer, request)
	}))
	t.Cleanup(source.Close)
	m := installerApp(t, t.TempDir(), "", source).Local
	<-m.Installer.Plan(false)
	held.Store(true)
	again := m.Installer.Plan(true)
	if _, err := m.Installer.Install("1.1.0"); !errors.Is(err, state.ErrNotPlanned) {
		t.Errorf("installing while looking: %v", err)
	}
	close(looking)
	<-again
	if got := m.Installer.State(); got.Phase != state.InstallPlanned {
		t.Errorf("%+v %v", got, got.Err)
	}
}

func TestInstallingVfoxInAnotherEnvironment(t *testing.T) {
	server := testsupport.VfoxReleases(t, "arm64", []byte("#!/bin/sh\n"), nil)
	var mu sync.Mutex
	var ranInside []ran
	inside := scripts{FakeProcessRunner: testsupport.FixtureRunner(), mu: &mu, ran: &ranInside}
	fake := testsupport.NewFakeEnvironment(
		env.Info{ID: "container:b", Kind: env.KindContainer, Name: "b", Running: true}, inside.FakeProcessRunner, "/root")
	fake.SetExecutable("")
	box := scripted{fake, inside}
	workspace := state.NewWorkspace(state.WorkspaceOptions{
		Runner: testsupport.FixtureRunner(), SettingsStore: settings.NewMemorySettingsStore(settings.DefaultSettings()),
		Environment: map[string]string{"HOME": "/home/u"}, Discover: testsupport.Discover(box), FindInstalls: fakemachine.None,
		VfoxReleases: server.URL + "/latest", HTTPClient: server.Client(),
	})
	t.Cleanup(workspace.Dispose)
	workspace.Start()
	<-workspace.Discover()
	m := model(t, workspace, "container:b")
	m.Vfox.EnsureChecked()
	if m.Vfox.Availability() != state.VfoxNotFound {
		t.Fatalf("%v %v", m.Vfox.Availability(), m.Vfox.Error())
	}
	<-m.Installer.Plan(false)
	planned := m.Installer.State()
	if planned.Phase != state.InstallPlanned || planned.Plan.Path != "/root/.local/bin/vfox" {
		t.Fatalf("%+v %v", planned.Plan, planned.Err)
	}
	done, err := m.Installer.Install("1.1.0")
	if err != nil {
		t.Fatal(err)
	}
	<-done
	got := m.Installer.State()
	if got.Phase != state.InstallDone || m.Vfox.Availability() != state.VfoxReady || m.Preference().VfoxExecutable != "/root/.local/bin/vfox" {
		t.Fatalf("%+v %v %v", got, got.Err, m.Preference())
	}
	mu.Lock()
	defer mu.Unlock()
	written := slices.IndexFunc(ranInside, func(r ran) bool { return len(r.args) == 6 && r.args[3] == "/root/.local/bin" })
	if written < 0 || ranInside[written].args[4] != "vfox" || ranInside[written].args[5] != "10" || string(ranInside[written].input) != "#!/bin/sh\n" {
		t.Errorf("%+v", ranInside)
	}
}
