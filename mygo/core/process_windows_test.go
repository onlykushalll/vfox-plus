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

//go:build windows

package core_test

import (
	"os"
	"strings"
	"testing"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
)

func TestRunCollectsOutputWindows(t *testing.T) {
	runner := core.OsProcessRunner{}
	output, err := runner.Run("cmd", []string{"/c", "echo hello"},
		core.ProcessOptions{WorkingDirectory: "C:\\", Environment: map[string]string{"SystemRoot": "C:\\Windows"}})
	if err != nil {
		t.Fatal(err)
	}
	if output.ExitCode != 0 {
		t.Errorf("got %#v", output)
	}
}

// windowsEnvironment is the environment of the test, whose PATH finds the
// programs of Windows.
func windowsEnvironment() map[string]string {
	environment := map[string]string{}
	for _, entry := range os.Environ() {
		if name, value, ok := strings.Cut(entry, "="); ok && name != "" {
			environment[name] = value
		}
	}
	return environment
}

// killed starts a command that runs for half a minute, kills it after a while,
// and waits for it to end.
func killed(t *testing.T, executable string, args []string, tree bool) {
	t.Helper()
	collected := &collector{}
	process, err := core.OsProcessRunner{}.Start(executable, args,
		core.ProcessOptions{WorkingDirectory: `C:\`, Environment: windowsEnvironment(), Tree: tree}, collected)
	if err != nil {
		t.Fatal(err)
	}
	// What it starts runs meanwhile.
	time.Sleep(2 * time.Second)
	process.Kill()
	done := make(chan int, 1)
	go func() { done <- process.Wait() }()
	select {
	case code := <-done:
		if code == 0 {
			t.Errorf("killed processes fail, got %d", code)
		}
	case <-time.After(10 * time.Second):
		stdout, stderr := collected.output()
		t.Errorf("the process did not end: %q %q", stdout, stderr)
	}
}

func TestKillTerminatesWindows(t *testing.T) {
	killed(t, "ping", []string{"-n", "30", "127.0.0.1"}, false)
}

// A process that another started holds its output, which Wait reads to its end:
// killing the tree ends it too.
func TestKillEndsTheTreeWindows(t *testing.T) {
	killed(t, "cmd", []string{"/c", "ping -n 30 127.0.0.1"}, true)
}
