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

package shells_test

// The script that looks into another machine, run for real by the shells of this
// one.

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/profile"
	"github.com/version-fox/vfox-plus/mygo/core/shells"
)

// shRunner runs sh as the program at sh, as another machine has it, and counts
// the processes.
type shRunner struct {
	core.OsProcessRunner
	sh string

	mu    sync.Mutex
	count int
}

// Start implements core.ProcessRunner.
func (r *shRunner) Start(executable string, args []string, options core.ProcessOptions, listener core.ProcessListener) (core.RunningProcess, error) {
	r.mu.Lock()
	r.count++
	r.mu.Unlock()
	if executable == "sh" {
		executable = r.sh
	}
	return r.OsProcessRunner.Start(executable, args, options, listener)
}

// countingFiles are the files of another machine that notes what it reads.
type countingFiles struct {
	core.LocalFiles
	mu    *sync.Mutex
	reads *[]string
}

// ReadFile implements core.Files.
func (f countingFiles) ReadFile(name string, limit int64) ([]byte, error) {
	f.mu.Lock()
	*f.reads = append(*f.reads, name)
	f.mu.Unlock()
	return f.LocalFiles.ReadFile(name, limit)
}

// scriptShells are the shells that a distribution or a container has as sh, which
// this machine has: its own, dash, bash and BusyBox.
func scriptShells(t *testing.T) map[string]string {
	t.Helper()
	own, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh")
	}
	found := map[string]string{"sh": own}
	for _, shell := range []string{"dash", "bash", "busybox"} {
		path, err := exec.LookPath(shell)
		if err != nil {
			continue
		}
		link := filepath.Join(t.TempDir(), "sh")
		if err := os.Symlink(path, link); err != nil {
			t.Fatal(err)
		}
		found[shell] = link
	}
	return found
}

func write(t *testing.T, name, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(content), mode); err != nil { //nolint:gosec // G306: the stand-ins of the test run.
		t.Fatal(err)
	}
}

func TestTheScriptFindsTheShellsOfAnotherMachine(t *testing.T) {
	for name, sh := range scriptShells(t) {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			// Paths with spaces and quotes pass as they are.
			bin, home := filepath.Join(root, "it's bin"), filepath.Join(root, "home dir")
			for shell, said := range map[string]string{ //nolint:gosec // G101: versions, not credentials.
				"bash": "GNU bash, version 9.1.2(1)-release", "zsh": "zsh 9.2 (x)", "fish": "fish, version 9.3.0",
				"nu": "9.4.0", "pwsh": "PowerShell 9.5.0",
			} {
				write(t, filepath.Join(bin, shell), "#!/bin/sh\n[ \"$1\" = --version ] && cat <<'EOF'\n"+said+"\nmore\nEOF\n", 0o700)
			}
			// A shell found twice, through a link, is one.
			linked := filepath.Join(root, "linked", "bash")
			if err := os.MkdirAll(filepath.Dir(linked), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(bin, "bash"), linked); err != nil {
				t.Fatal(err)
			}
			// Shells that one program runs, as the links of Snap do, are each listed.
			snap := filepath.Join(root, "snap")
			write(t, filepath.Join(root, "snapd"), "#!/bin/sh\necho 1.0\n", 0o700)
			if err := os.MkdirAll(snap, 0o700); err != nil {
				t.Fatal(err)
			}
			for _, shell := range []string{"fish", "nu"} {
				if err := os.Symlink(filepath.Join(root, "snapd"), filepath.Join(snap, shell)); err != nil {
					t.Fatal(err)
				}
			}
			write(t, filepath.Join(bin, "profile.ps1"), "# "+powerShellLine+"\n", 0o600)
			write(t, filepath.Join(home, ".bashrc"), ". ~/.extra\r\n", 0o600)
			write(t, filepath.Join(home, ".extra"), bashLine+"\n", 0o600)
			write(t, filepath.Join(home, ".zshenv"), `export ZDOTDIR="$HOME/.config/zsh"`+"\n", 0o600)
			write(t, filepath.Join(home, ".config", "zsh", ".zshrc"), zshLine+"\n", 0o600)
			write(t, filepath.Join(home, ".config", "fish", "conf.d", "0 vfox.fish"), fishLine+"\n", 0o600)
			write(t, filepath.Join(home, ".config", "nushell", "config.nu"), nuLine+"\n", 0o600)
			write(t, filepath.Join(home, ".config", "nushell", "vfox.nu"), "", 0o600)
			write(t, filepath.Join(home, ".config", "powershell", "Microsoft.PowerShell_profile.ps1"), powerShellLine+"\n", 0o600)
			write(t, filepath.Join(home, ".config", "powershell", "profile.ps1"), "secret", 0)

			var reads []string
			runner := &shRunner{sh: sh}
			machine := shells.Machine{
				OS: "linux", Runner: runner, Files: countingFiles{mu: &sync.Mutex{}, reads: &reads},
				Environment: map[string]string{
					"HOME": home, "PATH": "relative:" + bin + ":" + filepath.Dir(linked) + ":" + snap + ":" + os.Getenv("PATH"),
					"SHELL": filepath.Join(bin, "zsh"),
				},
			}
			found := detect(t, machine)
			for _, c := range []struct {
				id, version, file, in string
				state                 shells.State
			}{
				{"bash:" + filepath.Join(bin, "bash"), "9.1.2", filepath.Join(home, ".bashrc"), filepath.Join(home, ".extra"), shells.StateActive},
				{"zsh:" + filepath.Join(bin, "zsh"), "9.2", filepath.Join(home, ".config/zsh/.zshrc"), filepath.Join(home, ".config/zsh/.zshrc"), shells.StateActive},
				{
					"fish:" + filepath.Join(bin, "fish"), "9.3.0", filepath.Join(home, ".config/fish/config.fish"),
					filepath.Join(home, ".config/fish/conf.d/0 vfox.fish"), shells.StateActive,
				},
				{
					"nushell:" + filepath.Join(bin, "nu"), "9.4.0", filepath.Join(home, ".config/nushell/config.nu"),
					filepath.Join(home, ".config/nushell/config.nu"), shells.StateActive,
				},
				{
					"pwsh:" + filepath.Join(bin, "pwsh"), "9.5.0", filepath.Join(home, ".config/powershell/Microsoft.PowerShell_profile.ps1"),
					filepath.Join(home, ".config/powershell/Microsoft.PowerShell_profile.ps1"), shells.StateActive,
				},
			} {
				shell := shellOf(t, found, c.id)
				if shell.Version != c.version || shell.File != c.file || shell.ActivatedIn != c.in || shell.State != c.state {
					t.Errorf("%s: got %+v, want %+v", c.id, shell, c)
				}
			}
			if slices.ContainsFunc(found, func(s shells.Shell) bool { return s.Path == linked }) {
				t.Errorf("a shell is listed twice: %q", ids(found))
			}
			for _, id := range []string{"fish:" + filepath.Join(snap, "fish"), "nushell:" + filepath.Join(snap, "nu")} {
				if shellOf(t, found, id).Version != "1.0" {
					t.Errorf("%s: %q", id, ids(found))
				}
			}
			// One script looks; only what it was not asked for is read after it.
			if runner.count != 1 {
				t.Errorf("%d processes", runner.count)
			}
			if want := []string{filepath.Join(home, ".extra")}; !reflect.DeepEqual(reads, want) {
				t.Errorf("read %q, want %q", reads, want)
			}
		})
	}
}

// A file that the script cannot read leaves the shell unknown.
func TestTheScriptSaysWhatItCannotRead(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads every file")
	}
	root := t.TempDir()
	bin, home := filepath.Join(root, "bin"), filepath.Join(root, "home")
	write(t, filepath.Join(bin, "zsh"), "#!/bin/sh\necho zsh 9.2\n", 0o700)
	write(t, filepath.Join(home, ".zshrc"), zshLine, 0)
	machine := shells.Machine{
		OS: "linux", Runner: core.OsProcessRunner{}, Files: core.LocalFiles{},
		Environment: map[string]string{"HOME": home, "PATH": bin + ":" + os.Getenv("PATH"), "ZDOTDIR": ""},
	}
	shell := shellOf(t, detect(t, machine), "zsh:"+filepath.Join(bin, "zsh"))
	if note, ok := shell.NoteOf(shells.NoteUnreadable); shell.State != shells.StateUnknown || !ok || note.File != filepath.Join(home, ".zshrc") {
		t.Errorf("got %+v", shell)
	}
}

func TestLookingIntoAnotherMachineFails(t *testing.T) {
	shells.ShortenScriptTimeout(t, 100*time.Millisecond)
	for name, c := range map[string]struct {
		answer reply
		want   string
		is     error
	}{
		"the script fails":     {reply{code: 2, stderr: "sh: broken\n"}, "sh: broken", nil},
		"without saying why":   {reply{code: 2}, "exit code 2", nil},
		"unexpected output":    {reply{stdout: "hello\n"}, "unexpected output", nil},
		"the script hangs":     {reply{hang: true}, "looking for shells", context.DeadlineExceeded},
		"it no longer runs":    {reply{err: env.ErrNotRunning}, "not running", env.ErrNotRunning},
		"it cannot be reached": {reply{err: &env.UnreachableError{Message: "no such container"}}, "no such container", nil},
	} {
		t.Run(name, func(t *testing.T) {
			runner := newRunner(false)
			runner.on("sh", func([]string, core.ProcessOptions) reply { return c.answer })
			machine := shells.Machine{OS: "linux", Runner: runner, Files: core.LocalFiles{}, Environment: map[string]string{"HOME": "/root"}}
			found, err := machine.Detect(t.Context())
			if err == nil || found.Shells != nil || found.Available != nil || !strings.Contains(err.Error(), c.want) ||
				(c.is != nil && !errors.Is(err, c.is)) {
				t.Errorf("got %v %v", found, err)
			}
		})
	}
}

// A connection says how to reach the machine, and whether its terminals start
// login shells.
func TestRemoteMachinesAreThoseOfConnections(t *testing.T) {
	runner := newRunner(false)
	connection := &env.Connection{
		Platform: profile.Platform{OS: "linux", Arch: "amd64"}, Runner: runner, Files: core.LocalFiles{},
		Environment: map[string]string{"HOME": "/root"}, Executable: "/usr/local/bin/vfox",
	}
	wsl := shells.Remote(env.Info{Kind: env.KindWSL}, connection)
	if wsl.OS != "linux" || wsl.Vfox != "/usr/local/bin/vfox" || !wsl.LoginShells || wsl.Disk != nil || wsl.Runner == nil {
		t.Errorf("got %+v", wsl)
	}
	if host := shells.Remote(env.Info{Kind: env.KindSSH}, connection); !host.LoginShells {
		t.Error("a session over SSH starts a login shell")
	}
	if container := shells.Remote(env.Info{Kind: env.KindContainer}, connection); container.LoginShells {
		t.Errorf("got %+v", container)
	}
	// The script gets the search folders and the startup files as arguments, and
	// none of them is part of it.
	runner.on("sh", func(args []string, options core.ProcessOptions) reply {
		if args[1] != shells.DetectScript || !slices.Contains(args, "/root/.config/zsh/.zshrc") ||
			!slices.Contains(args, "/root/.local/bin") || options.Environment["HOME"] != "/root" {
			return reply{code: 1, stderr: "arguments"}
		}
		return reply{stdout: "login\t/bin/ash\n"}
	})
	if found := detect(t, wsl); len(found) != 0 {
		t.Errorf("got %q", ids(found))
	}
}

// The machine of the application is Local, which finds its own shells.
func TestTheLocalMachine(t *testing.T) {
	machine := shells.Local(map[string]string{"HOME": "/home/me"}, core.OsProcessRunner{})
	if machine.OS == "" || machine.Disk == nil || machine.Files == nil || machine.Windows != nil {
		t.Errorf("got %+v", machine)
	}
	disk := machine.Disk
	directory := t.TempDir()
	program, plain := filepath.Join(directory, "program"), filepath.Join(directory, "plain")
	write(t, program, "#!/bin/sh\n", 0o700)
	write(t, plain, "text", 0o600)
	link := filepath.Join(directory, "link")
	if err := os.Symlink(program, link); err != nil {
		t.Fatal(err)
	}
	if !disk.File(plain) || disk.File(directory) || disk.File(filepath.Join(directory, "missing")) {
		t.Error("File")
	}
	if !disk.Executable(program) || !disk.Executable(link) || disk.Executable(plain) || disk.Executable(directory) {
		t.Error("Executable")
	}
	resolved, err := filepath.EvalSymlinks(program)
	if err != nil {
		t.Fatal(err)
	}
	if disk.Resolve(link) != resolved || disk.Resolve("/nowhere/x") != "/nowhere/x" {
		t.Errorf("Resolve: %q", disk.Resolve(link))
	}
	if got := disk.List(directory); !reflect.DeepEqual(got, []string{"link", "plain", "program"}) || disk.List(plain) != nil {
		t.Errorf("List: %q", got)
	}
}
