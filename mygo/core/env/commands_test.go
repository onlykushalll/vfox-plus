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

//go:build !windows

package env

// The script that looks for commands, run for real by the shells of this machine.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/profile"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
)

func executable(t *testing.T, path string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755); err != nil { //nolint:gosec // A command of the test.
		t.Fatal(err)
	}
	return path
}

func TestFindCommandsLooksAlongThePathWithOneScript(t *testing.T) {
	for shell, through := range shells(t) {
		t.Run(shell, func(t *testing.T) {
			root := t.TempDir()
			// A command of vfox and one of a drive of Windows are no SDKs of the machine.
			shim := executable(t, filepath.Join(root, ".vfox", "sdks", "node", "bin", "vfoxtest-node"))
			windows := executable(t, filepath.Join(root, "mnt", "c", "nodejs", "vfoxtest-node"))
			system := executable(t, filepath.Join(root, "usr", "bin", "vfoxtest-node"))
			executable(t, filepath.Join(root, "later", "vfoxtest-node"))
			// A folder with a name that a shell could expand, and one with a space.
			starred := executable(t, filepath.Join(root, "a * folder", "vfoxtest-go"))
			if err := os.WriteFile(filepath.Join(root, "usr", "bin", "vfoxtest-data"), nil, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Join(root, "usr", "bin", "vfoxtest-folder"), 0o700); err != nil {
				t.Fatal(err)
			}
			path := []string{
				"", "relative", filepath.Dir(shim), filepath.Dir(windows), filepath.Dir(system) + "/", filepath.Dir(starred),
				filepath.Join(root, "later"), through.environment["PATH"],
			}
			runner := &remoteRunner{transport: through, native: through.environment}
			connection := &Connection{
				Platform: profile.Platform{OS: "linux", Arch: "amd64"}, Runner: runner,
				Foreign: func(path string) bool { return strings.HasPrefix(path, filepath.Join(root, "mnt")+"/") },
			}
			environment := map[string]string{"PATH": strings.Join(path, ":"), "HOME": root}
			found, err := FindCommands(context.Background(), connection, environment,
				[]string{"vfoxtest-go", "vfoxtest-node", "vfoxtest-data", "vfoxtest-folder", "vfoxtest-missing"})
			if err != nil {
				t.Fatal(err)
			}
			want := []vfox.CommandPath{{Name: "vfoxtest-go", Path: starred}, {Name: "vfoxtest-node", Path: system}}
			if !reflect.DeepEqual(found, want) {
				t.Errorf("found %+v, want %+v", found, want)
			}
			if found, err := FindCommands(context.Background(), connection, environment, nil); found != nil || err != nil {
				t.Errorf("nothing to look for: %v %v", found, err)
			}
		})
	}
}

func TestFindCommandsSaysWhenTheEnvironmentCannotBeAsked(t *testing.T) {
	stopped := &remoteRunner{transport: shells(t)["sh"]}
	stopped.transport.before = func(context.Context) error { return ErrNotRunning }
	connection := &Connection{Platform: profile.Platform{OS: "linux"}, Runner: stopped}
	if _, err := FindCommands(context.Background(), connection, nil, []string{"sh"}); !errors.Is(err, ErrNotRunning) {
		t.Errorf("a stopped environment: %v", err)
	}
	failing := &Connection{Platform: profile.Platform{OS: "linux"}, Runner: failingRunner{}}
	if _, err := FindCommands(context.Background(), failing, nil, []string{"sh"}); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Errorf("a script that fails: %v", err)
	}
}

// failingRunner runs a script that fails.
type failingRunner struct{ core.ProcessRunner }

func (failingRunner) Start(_ string, _ []string, _ core.ProcessOptions, listener core.ProcessListener) (core.RunningProcess, error) {
	listener.Stderr([]byte("boom\n"))
	return exited(2), nil
}

type exited int

func (e exited) Wait() int { return int(e) }
func (exited) Kill()       {}
