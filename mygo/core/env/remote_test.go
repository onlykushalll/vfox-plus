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

// The wrapper and the scripts, run for real by the shells of this machine.

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
)

// shells are the shells that a distribution or a container has as sh, and the
// SSH hosts whose login shells those of the machine stand for (see
// sshTransports).
func shells(t *testing.T) map[string]transport {
	t.Helper()
	system := map[string]string{}
	for _, entry := range os.Environ() {
		if name, value, ok := strings.Cut(entry, "="); ok {
			system[name] = value
		}
	}
	found := map[string]transport{
		"sh": {runner: core.OsProcessRunner{}, environment: system, directory: "/", program: "env", prefix: []string{}},
	}
	for _, shell := range []string{"dash", "busybox", "bash"} {
		path, err := exec.LookPath(shell)
		if err != nil {
			continue
		}
		// A directory that holds the shell as sh, first in PATH.
		directory := t.TempDir()
		if err := os.Symlink(path, filepath.Join(directory, "sh")); err != nil {
			t.Fatal(err)
		}
		environment := map[string]string{}
		for name, value := range system {
			environment[name] = value
		}
		environment["PATH"] = directory + ":" + system["PATH"]
		found[shell] = transport{runner: core.OsProcessRunner{}, environment: environment, directory: "/", program: "env", prefix: []string{}}
	}
	for name, transport := range sshTransports(t, system) {
		found[name] = transport
	}
	return found
}

func TestWrappedCommandsRunAsAsked(t *testing.T) {
	for shell, through := range shells(t) {
		t.Run(shell, func(t *testing.T) {
			runner := &remoteRunner{transport: through, native: through.environment}
			directory := t.TempDir()
			wanted := map[string]string{}
			for name, value := range through.environment {
				wanted[name] = value
			}
			delete(wanted, "HOME")
			wanted["VFOX_PLUS_SECRET"] = `p@ss "word" $(false) 'x' \n * `
			wanted["bad-name"] = "skipped"
			output, err := runner.Run("sh", []string{"-c", `pwd; printf '%s\n' "${HOME-unset}" "$VFOX_PLUS_SECRET" "$1" "${vfox_plus_line-}"; cat`, "x", "an argument; echo no"},
				core.ProcessOptions{WorkingDirectory: directory, Environment: wanted, Input: []byte("from the input\n")})
			if err != nil {
				t.Fatal(err)
			}
			want := directory + "\nunset\n" + wanted["VFOX_PLUS_SECRET"] + "\nan argument; echo no\n\nfrom the input\n"
			if output.ExitCode != 0 || output.Stdout != want || output.Stderr != "" {
				t.Errorf("exit %d, stdout %q, want %q, stderr %q", output.ExitCode, output.Stdout, want, output.Stderr)
			}
			// Without input, the command reads nothing, and its failures are its own.
			output, err = runner.Run("sh", []string{"-c", "cat; echo no >&2; exit 3"}, core.ProcessOptions{})
			if err != nil || output.ExitCode != 3 || output.Stdout != "" || output.Stderr != "no\n" {
				t.Errorf("exit %d, stdout %q, stderr %q, %v", output.ExitCode, output.Stdout, output.Stderr, err)
			}
			var start *core.ProcessStartError
			if _, err := runner.Run("/nowhere/vfox", nil, core.ProcessOptions{}); !errors.As(err, &start) || start.Executable != "/nowhere/vfox" {
				t.Errorf("a missing command: %v", err)
			}
			if _, err := runner.Run("true", nil, core.ProcessOptions{WorkingDirectory: "/nowhere"}); !errors.As(err, &start) {
				t.Errorf("a missing directory: %v", err)
			}
		})
	}
}

// A program that fails before the wrapper runs is the reason.
func TestTheFailureOfTheProgramIsUnreachable(t *testing.T) {
	through := shells(t)["sh"]
	through.program, through.prefix = "sh", []string{"-c", "echo 'Error: No such container: abc' >&2; exit 1", "docker"}
	runner := &remoteRunner{transport: through}
	var unreachable *UnreachableError
	_, err := runner.Run("true", nil, core.ProcessOptions{})
	if !errors.As(err, &unreachable) || unreachable.Message != "Error: No such container: abc" {
		t.Fatalf("got %v", err)
	}
	var output buffers
	process, err := runner.Start("true", nil, core.ProcessOptions{}, &output)
	if err != nil {
		t.Fatal(err)
	}
	if code := process.Wait(); code != 1 || output.stderr.String() != "Error: No such container: abc\n" {
		t.Errorf("exit %d, stderr %q", code, output.stderr.String())
	}
	through.program = "/nowhere/docker"
	var start *core.ProcessStartError
	if _, err := (&remoteRunner{transport: through}).Run("true", nil, core.ProcessOptions{}); !errors.As(err, &start) {
		t.Errorf("a missing program: %v", err)
	}
}

// lines collects the lines of a process as they come, and signals each.
type lines struct {
	mu      sync.Mutex
	text    strings.Builder
	arrived chan struct{}
}

func (l *lines) Stdout(chunk []byte) { l.add(chunk) }
func (l *lines) Stderr(chunk []byte) { l.add(chunk) }

func (l *lines) add(chunk []byte) {
	l.mu.Lock()
	l.text.Write(chunk)
	l.mu.Unlock()
	select {
	case l.arrived <- struct{}{}:
	default:
	}
}

func (l *lines) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.text.String()
}

func (l *lines) waitFor(t *testing.T, text string) {
	t.Helper()
	deadline := time.After(10 * time.Second)
	for !strings.Contains(l.String(), text) {
		select {
		case <-l.arrived:
		case <-deadline:
			t.Fatalf("no %q in %q", text, l.String())
		}
	}
}

func TestACommandIsAskedToEnd(t *testing.T) {
	for shell, through := range shells(t) {
		t.Run(shell, func(t *testing.T) {
			// The command inside notes the signal, which only the wrapper sends.
			runner := &remoteRunner{transport: through, grace: time.Minute}
			output := &lines{arrived: make(chan struct{}, 1)}
			process, err := runner.Start("sh", []string{"-c", `trap 'echo asked; exit 7' TERM; echo ready; while :; do sleep 0.05; done`}, core.ProcessOptions{}, output)
			if err != nil {
				t.Fatal(err)
			}
			output.waitFor(t, "ready")
			process.Kill()
			process.Kill()
			if code := process.Wait(); code != 7 || output.String() != "ready\nasked\n" {
				t.Errorf("exit %d, output %q", code, output.String())
			}
		})
	}
}

// A command that ignores the signal is ended with the program, after the grace.
func TestTheProgramIsEndedAfterTheGrace(t *testing.T) {
	// The program is a process of its own, which takes the command with it when
	// it ends, as docker and wsl.exe close the streams.
	through := shells(t)["sh"]
	through.program, through.prefix = "sh", []string{"-c", `exec 3<&0; "$0" "$@" <&3 & trap 'kill -9 $!; exit 143' TERM; wait $!`}
	runner := &remoteRunner{transport: through, grace: 200 * time.Millisecond}
	output := &lines{arrived: make(chan struct{}, 1)}
	process, err := runner.Start("sh", []string{"-c", `trap '' TERM; echo ready; exec sleep 30`}, core.ProcessOptions{}, output)
	if err != nil {
		t.Fatal(err)
	}
	output.waitFor(t, "ready")
	started := time.Now()
	process.Kill()
	if code := process.Wait(); code != 143 || time.Since(started) > 20*time.Second {
		t.Errorf("exit %d after %v", code, time.Since(started))
	}
}

// A command that is cancelled before the wrapper said its process is asked once
// it has.
func TestACommandCancelledAtOnceEnds(t *testing.T) {
	runner := &remoteRunner{transport: shells(t)["sh"], grace: time.Minute}
	process, err := runner.Start("sleep", []string{"30"}, core.ProcessOptions{}, discard{})
	if err != nil {
		t.Fatal(err)
	}
	started := time.Now()
	process.Kill()
	if code := process.Wait(); code == 0 || time.Since(started) > 20*time.Second {
		t.Errorf("exit %d after %v", code, time.Since(started))
	}
}

func TestTheFilesOfAnEnvironment(t *testing.T) {
	for shell, through := range shells(t) {
		t.Run(shell, func(t *testing.T) {
			files := remoteFiles{&remoteRunner{transport: through}}
			root := t.TempDir()
			if err := os.MkdirAll(filepath.Join(root, "plugin", "hooks"), 0o700); err != nil {
				t.Fatal(err)
			}
			for name, content := range map[string]string{"metadata.lua": "PLUGIN = {}\n", "hooks/detect.lua": "-- \xff binary", "README.md": "no"} {
				if err := os.WriteFile(filepath.Join(root, "plugin", name), []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Symlink(filepath.Join(root, "plugin"), filepath.Join(root, "linked")); err != nil {
				t.Fatal(err)
			}
			if !files.IsDir(root) || files.IsDir(filepath.Join(root, "plugin", "README.md")) || files.IsDir(filepath.Join(root, "missing")) {
				t.Error("IsDir")
			}
			readme := filepath.Join(root, "plugin", "hooks", "detect.lua")
			if content, err := files.ReadFile(readme, 64); err != nil || string(content) != "-- \xff binary" {
				t.Errorf("ReadFile: %q %v", content, err)
			}
			if _, err := files.ReadFile(readme, 4); !errors.Is(err, core.ErrTooLarge) {
				t.Errorf("a large file: %v", err)
			}
			for _, missing := range []string{filepath.Join(root, "missing"), root} {
				if _, err := files.ReadFile(missing, 4); !errors.Is(err, fs.ErrNotExist) {
					t.Errorf("%s: %v", missing, err)
				}
			}
			tree, err := files.Tree(files.Join(root, "linked"), "metadata.lua", "main.lua", "hooks", "lib")
			if err != nil {
				t.Fatal(err)
			}
			var names []string
			if err := fs.WalkDir(tree, ".", func(name string, entry fs.DirEntry, err error) error {
				if err == nil && !entry.IsDir() {
					names = append(names, name)
				}
				return err
			}); err != nil {
				t.Fatal(err)
			}
			if want := []string{"hooks/detect.lua", "metadata.lua"}; !reflect.DeepEqual(names, want) {
				t.Errorf("files %q, want %q", names, want)
			}
			if content, err := fs.ReadFile(tree, "hooks/detect.lua"); err != nil || string(content) != "-- \xff binary" {
				t.Errorf("content %q %v", content, err)
			}
			if _, err := fs.Stat(tree, "hooks"); err != nil {
				t.Errorf("hooks: %v", err)
			}
			if empty, err := files.Tree(root, "missing"); err != nil {
				t.Errorf("no entries: %v", err)
			} else if entries, err := fs.ReadDir(empty, "."); err != nil || len(entries) != 0 {
				t.Errorf("entries %v %v", entries, err)
			}
			if _, err := files.Tree(filepath.Join(root, "missing"), "metadata.lua"); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("a missing directory: %v", err)
			}
			temporary := filepath.Join(root, "a home", ".vfox", "tmp")
			path, dispose, err := files.TemporaryCopy(temporary, `C:\plugins\mine's.lua`, []byte("PLUGIN\n$x\n"))
			if err != nil {
				t.Fatal(err)
			}
			if filepath.Base(path) != "mine's.lua" || !strings.HasPrefix(path, temporary+"/"+core.TemporaryPrefix) {
				t.Errorf("path %q", path)
			}
			if content, err := os.ReadFile(path); err != nil || string(content) != "PLUGIN\n$x\n" { //nolint:gosec // The copy of the test.
				t.Errorf("content %q %v", content, err)
			}
			if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
				t.Errorf("mode %v %v", info.Mode(), err)
			}
			dispose()
			if entries, err := os.ReadDir(temporary); err != nil || len(entries) != 0 {
				t.Errorf("entries %v %v", entries, err)
			}
			if path, _, err := files.TemporaryCopy(temporary, "empty.lua", nil); err != nil {
				t.Error(err)
			} else if content, err := os.ReadFile(path); err != nil || len(content) != 0 { //nolint:gosec // The copy of the test.
				t.Errorf("content %q %v", content, err)
			}
			// What is appended goes into a new file with its folders, for the user
			// only, and after what a file holds.
			startup := filepath.Join(root, "new $HOME", "-config", "file's.fish")
			for _, content := range []string{"one\r\n", "two $(false) \xff\n"} {
				if err := files.Append(startup, []byte(content)); err != nil {
					t.Fatal(err)
				}
			}
			if err := files.Append(startup, nil); err != nil {
				t.Fatal(err)
			}
			if content, err := os.ReadFile(startup); err != nil || string(content) != "one\r\ntwo $(false) \xff\n" { //nolint:gosec // The file of the test.
				t.Errorf("content %q %v", content, err)
			}
			if info, err := os.Stat(startup); err != nil || info.Mode().Perm() != 0o600 {
				t.Errorf("mode %v %v", info, err)
			}
			if err := files.Append(filepath.Join(startup, "below"), []byte("x")); err == nil {
				t.Error("a file is no folder")
			}
		})
	}
}

func TestProbeAndLocate(t *testing.T) {
	for shell, through := range shells(t) {
		t.Run(shell, func(t *testing.T) {
			home := t.TempDir()
			bin := filepath.Join(home, ".local", "bin")
			if err := os.MkdirAll(bin, 0o700); err != nil {
				t.Fatal(err)
			}
			vfox := filepath.Join(bin, "vfox")
			if err := os.WriteFile(vfox, []byte("#!/bin/sh\n"), 0o700); err != nil { //nolint:gosec // A stand-in for vfox.
				t.Fatal(err)
			}
			through.environment["HOME"] = home
			through.environment["VFOX_PLUS_PROBE"] = "a=b\nsecond line"
			runner := &remoteRunner{transport: through}
			ctx := context.Background()
			found, err := probe(ctx, runner)
			if err != nil {
				t.Fatal(err)
			}
			// macOS keeps its users in its directory service, not in /etc/passwd;
			// SSH sets HOME and SHELL there.
			unnamed := runtime.GOOS != "darwin" && (found.home == "" || found.shell == "")
			if found.platform.OS != runtime.GOOS || found.platform.Arch == "" || found.native["VFOX_PLUS_PROBE"] != "a=b\nsecond line" ||
				found.native["HOME"] != home || unnamed {
				t.Errorf("found %+v", found)
			}
			for _, name := range shellVariables {
				if _, ok := found.native[name]; ok {
					t.Errorf("%s is of the probe", name)
				}
			}
			value := "added"
			path := "/nowhere"
			connection, err := connection(ctx, runner, found, map[string]*string{"ADDED": &value, "PATH": &path, "VFOX_PLUS_PROBE": nil}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if connection.Executable != vfox && !strings.HasSuffix(connection.Executable, "/vfox") {
				t.Errorf("vfox at %q", connection.Executable)
			}
			if connection.Environment["ADDED"] != "added" || connection.Directory != home || connection.Environment["VFOX_PLUS_PROBE"] != "" {
				t.Errorf("environment %v", connection.Environment)
			}
			// The variables that the connection adds reach the commands.
			output, err := connection.Runner.Run("/bin/sh", []string{"-c", `echo "$ADDED $PATH ${VFOX_PLUS_PROBE-unset}"`}, core.ProcessOptions{Environment: connection.Environment})
			if err != nil || output.Stdout != "added /nowhere unset\n" {
				t.Errorf("got %q %v", output.Stdout, err)
			}
			skipped, err := locate(ctx, runner, "linux", map[string]string{"HOME": home}, func(path string) bool { return strings.HasPrefix(path, home) || !strings.HasPrefix(path, "/nowhere") })
			if err != nil || skipped != "" {
				t.Errorf("found %q %v", skipped, err)
			}
		})
	}
}

func TestChanges(t *testing.T) {
	native := map[string]string{"A": "1", "B": "2", "bad-one": "3"}
	if got := changes(native, nil); got != nil {
		t.Errorf("nil: %q", got)
	}
	got := changes(native, map[string]string{"A": "1", "C": "x=y", "D": "two\nlines", "bad-two": "4"})
	if want := []string{"-B", "C=x=y"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q", got)
	}
}

func TestCutMarker(t *testing.T) {
	process, rest, found := cutMarker([]byte("wsl: a warning\r\n" + marker + "42\r\nerror\n"))
	if !found || process != 42 || string(rest) != "error\n" {
		t.Errorf("%d %q %v", process, rest, found)
	}
	for _, none := range []string{"", marker + "42", marker + "x\n", "other\n"} {
		if _, _, found := cutMarker([]byte(none)); found {
			t.Errorf("found in %q", none)
		}
	}
}
