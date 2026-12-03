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

//go:build integration

package state_test

// The latest release of vfox, from GitHub, installed on the machine of the test
// into a home of the test, as the application installs it on a computer without
// vfox: on the runners of Linux, macOS and Windows (see
// .github/workflows/mygo.yml).

import (
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/core/vfoxinstall"
	"github.com/version-fox/vfox-plus/mygo/state"
)

// withToken asks the API of GitHub with the token of CI, whose runners share
// their addresses and the requests that GitHub allows those without one.
type withToken string

func (t withToken) RoundTrip(request *http.Request) (*http.Response, error) {
	if t != "" && request.URL.Host == "api.github.com" {
		request = request.Clone(request.Context())
		request.Header.Set("Authorization", "Bearer "+string(t))
	}
	return http.DefaultTransport.RoundTrip(request)
}

// temporaryHome is a new folder for the home of the test, removed once what the
// application still runs there, such as a vfox that reads the SDKs after the
// installation, lets go of it, which Windows insists on.
func temporaryHome(t *testing.T) string {
	t.Helper()
	home, err := os.MkdirTemp("", "vfox-plus-test-home-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for deadline := time.Now().Add(time.Minute); ; time.Sleep(200 * time.Millisecond) {
			err := os.RemoveAll(home)
			if err == nil {
				return
			}
			if time.Now().After(deadline) {
				t.Error(err)
				return
			}
		}
	})
	return home
}

func TestInstallingTheLatestVfoxOnThisMachine(t *testing.T) {
	if os.Getenv("VFOX_PLUS_TEST_INSTALL") == "" {
		t.Skip("set VFOX_PLUS_TEST_INSTALL=1 to install the latest vfox from GitHub into a home of the test")
	}
	home := temporaryHome(t)
	own := map[string]string{
		"HOME": home, "USERPROFILE": home, "LOCALAPPDATA": filepath.Join(home, "AppData", "Local"),
		"APPDATA": filepath.Join(home, "AppData", "Roaming"), "XDG_CONFIG_HOME": filepath.Join(home, ".config"),
		"XDG_DATA_HOME": filepath.Join(home, ".local", "share"), "XDG_CACHE_HOME": filepath.Join(home, ".cache"),
	}
	environment := maps.Clone(own)
	for _, entry := range os.Environ() {
		name, value, ok := strings.Cut(entry, "=")
		// Windows does not tell the cases of the names apart.
		upper := strings.ToUpper(name)
		if _, replaced := own[upper]; ok && name != "" && !replaced && !strings.HasPrefix(upper, "VFOX_") {
			environment[name] = value
		}
	}
	workspace := state.NewWorkspace(state.WorkspaceOptions{
		Runner: core.OsProcessRunner{}, SettingsStore: settings.NewMemorySettingsStore(settings.DefaultSettings()),
		Environment: environment, HTTPClient: &http.Client{Transport: withToken(os.Getenv("GH_TOKEN"))},
	})
	t.Cleanup(workspace.Dispose)
	workspace.Start()
	m := workspace.Local
	wait := func(done <-chan struct{}) state.InstallState {
		t.Helper()
		select {
		case <-done:
		case <-time.After(10 * time.Minute):
			t.Fatalf("%+v", m.Installer.State())
		}
		return m.Installer.State()
	}
	planned := wait(m.Installer.Plan(false))
	if planned.Phase != state.InstallPlanned {
		t.Fatalf("%+v %v", planned, planned.Err)
	}
	t.Logf("vfox %s into %s; package managers: %+v", planned.Plan.Version, planned.Plan.Path, planned.Plan.Commands)
	if !strings.HasPrefix(planned.Plan.Path, home) {
		t.Fatalf("%s is not in the home of the test", planned.Plan.Path)
	}
	// The package managers that a shell finds, which the plan names too, besides
	// those of the folders that it adds, such as that of Homebrew.
	named := map[string]bool{}
	for _, command := range planned.Plan.Commands {
		named[command.Manager] = true
	}
	for _, command := range vfoxinstall.Commands(runtime.GOOS, func(program string) bool {
		path, err := exec.LookPath(program)
		t.Logf("%s on the PATH: %q %v", program, path, err)
		return err == nil
	}) {
		if !named[command.Manager] {
			t.Errorf("the plan names no %s", command.Manager)
		}
	}
	for _, manager := range strings.Fields(os.Getenv("VFOX_PLUS_TEST_MANAGERS")) {
		if !named[manager] {
			t.Errorf("the plan names no %s", manager)
		}
	}
	done, err := m.Installer.Install(planned.Plan.Version)
	if err != nil {
		t.Fatal(err)
	}
	if got := wait(done); got.Phase != state.InstallDone {
		t.Fatalf("%+v %v", got, got.Err)
	}
	if executable, _ := m.Vfox.Executable(); executable != planned.Plan.Path || m.Vfox.Availability() != state.VfoxReady {
		t.Errorf("the environment runs %q, %v", executable, m.Vfox.Availability())
	}
	output, err := core.OsProcessRunner{}.Run(planned.Plan.Path, []string{"--version"}, core.ProcessOptions{Environment: environment})
	if err != nil || output.ExitCode != 0 || !strings.Contains(output.Stdout, planned.Plan.Version) {
		t.Errorf("%+v %v", output, err)
	}
	t.Log(strings.TrimSpace(output.Stdout))
	// What the environment reads of the new vfox, which writes into its home, ends
	// before the home of the test goes.
	for deadline := time.Now().Add(time.Minute); m.Installed.IsLoading() || m.Doctor.IsLoading(); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the environment still reads")
		}
	}
}
