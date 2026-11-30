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

package shells_test

import (
	"context"
	"encoding/binary"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"unicode/utf16"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/shells"
)

const marker = "# vfox-plus added the next line to activate vfox (https://vfox.dev)."

func activate(t *testing.T, machine shells.Machine, shell shells.Shell) shells.Result {
	t.Helper()
	result, err := machine.Activate(context.Background(), shell)
	if err != nil {
		t.Fatalf("activate %s: %v", shell.ID, err)
	}
	return result
}

// The line goes into a new startup file with its folders, and activating again
// changes nothing.
func TestActivatingMakesTheStartupFileOnce(t *testing.T) {
	home := t.TempDir()
	machine := shells.Machine{OS: "linux", Files: core.LocalFiles{}}
	for _, c := range []struct{ shell, file, line string }{
		{"bash", ".bashrc", bashLine},
		{"zsh", "dots/.zshrc", zshLine},
		{"fish", ".config/fish/config.fish", fishLine},
		{"pwsh", ".config/powershell/Microsoft.PowerShell_profile.ps1", powerShellLine},
	} {
		shell := shells.Shell{ID: c.shell, VfoxShell: c.shell, File: filepath.Join(home, c.file), State: shells.StateInactive, Command: "rm -rf /"}
		result := activate(t, machine, shell)
		if !result.Changed || result.Manual || result.Shell.State != shells.StateActive || result.Shell.ActivatedIn != shell.File ||
			result.Shell.CanActivate() {
			t.Errorf("%s: got %+v", c.shell, result)
		}
		want := marker + "\n" + c.line + "\n"
		if content, err := os.ReadFile(shell.File); err != nil || string(content) != want { //nolint:gosec // The file of the test.
			t.Errorf("%s: %q %v, want %q", c.shell, content, err, want)
		}
		if info, err := os.Stat(shell.File); err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0o600) {
			t.Errorf("%s: %v %v", c.shell, info, err)
		}
		if again := activate(t, machine, result.Shell); again.Changed || again.Shell.State != shells.StateActive {
			t.Errorf("%s again: %+v", c.shell, again)
		}
		// The shell as it was before activating, too: the file is read again.
		if again := activate(t, machine, shell); again.Changed {
			t.Errorf("%s from before: %+v", c.shell, again)
		}
		if content, err := os.ReadFile(shell.File); err != nil || string(content) != want { //nolint:gosec // The file of the test.
			t.Errorf("%s: %q %v", c.shell, content, err)
		}
	}
}

func utf16Text(text string, order binary.ByteOrder, mark []byte) string {
	units := utf16.Encode([]rune(text))
	content := make([]byte, 2*len(units))
	for i, unit := range units {
		order.PutUint16(content[2*i:], unit)
	}
	return string(mark) + string(content)
}

// What a startup file holds stays, in its encoding and with its line endings.
func TestActivatingKeepsWhatTheFileHolds(t *testing.T) {
	little := []byte{0xFF, 0xFE}
	profile := profileOf("WindowsPowerShell")
	for _, c := range []struct{ name, before, added string }{
		{"CRLF", "$a = 1\r\n", "\r\n" + marker + "\r\n" + powerShellLine + "\r\n"},
		{"LF without an end", "$a = 1\n$b = 2", "\n\n" + marker + "\n" + powerShellLine + "\n"},
		{"a mark", "\ufeff$a = 1\r\n\r\n", marker + "\r\n" + powerShellLine + "\r\n"},
		{"empty", "", marker + "\r\n" + powerShellLine + "\r\n"},
		{"a commented line", "# " + powerShellLine + "\r\n", "\r\n" + marker + "\r\n" + powerShellLine + "\r\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newWindows()
			w.disk.set(profile, c.before)
			result := activate(t, w.machine, shellOf(t, detect(t, w.machine), "windows-powershell"))
			if !result.Changed || w.disk.content(profile) != c.before+c.added {
				t.Errorf("got %q, want %q (%+v)", w.disk.content(profile), c.before+c.added, result)
			}
			if after := shellOf(t, detect(t, w.machine), "windows-powershell"); after.State != shells.StateActive {
				t.Errorf("after: %+v", after)
			}
		})
	}
	t.Run("UTF-16 of Windows PowerShell", func(t *testing.T) {
		w := newWindows()
		before := utf16Text("$a = 1\r\n", binary.LittleEndian, little)
		w.disk.set(profile, before)
		activate(t, w.machine, shellOf(t, detect(t, w.machine), "windows-powershell"))
		want := before + utf16Text("\r\n"+marker+"\r\n"+powerShellLine+"\r\n", binary.LittleEndian, nil)
		if w.disk.content(profile) != want {
			t.Errorf("got %q", w.disk.content(profile))
		}
		shell := shellOf(t, detect(t, w.machine), "windows-powershell")
		if shell.State != shells.StateActive {
			t.Errorf("after: %+v", shell)
		}
		if again := activate(t, w.machine, shell); again.Changed || w.disk.content(profile) != want {
			t.Errorf("again: %+v", again)
		}
	})
	t.Run("an encoding that it does not write", func(t *testing.T) {
		w := newWindows()
		before := "\xff\xfe\x00\x00#\x00\x00\x00"
		w.disk.set(profile, before)
		shell := shellOf(t, detect(t, w.machine), "windows-powershell")
		if shell.State != shells.StateUnknown || shell.CanActivate() {
			t.Errorf("got %+v", shell)
		}
		if result, err := w.machine.Activate(t.Context(), shell); err == nil || result.Changed || w.disk.content(profile) != before {
			t.Errorf("got %+v %v", result, err)
		}
	})
}

// What keeps an activation from taking effect stays after it.
func TestActivatingABlockedShellLeavesItInactive(t *testing.T) {
	w := newWindows()
	w.disk.set(windowsHome+`\.profile`, "# nothing\n")
	w.answers(windowsPowerShell, "5.1", `C:\Windows\System32\WindowsPowerShell\v1.0`, "WindowsPowerShell", "Restricted")
	found := detect(t, w.machine)
	for _, id := range []string{gitBashID, "windows-powershell"} {
		result := activate(t, w.machine, shellOf(t, found, id))
		if !result.Changed || result.Shell.State != shells.StateInactive || result.Shell.CanActivate() || result.Shell.ActivatedIn == "" {
			t.Errorf("%s: got %+v", id, result)
		}
	}
	if got := w.disk.content(windowsHome + `\.bashrc`); got != marker+"\n"+bashLine+"\n" {
		t.Errorf("got %q", got)
	}
	// The login file is left to the person.
	if got := w.disk.content(windowsHome + `\.profile`); got != "# nothing\n" {
		t.Errorf("got %q", got)
	}
}

// A file that the shell reads may activate vfox already.
func TestActivatingLeavesAShellActiveThroughAnotherFile(t *testing.T) {
	w := newWindows()
	all := documents + `\PowerShell\profile.ps1`
	w.disk.set(all, powerShellLine)
	found := detect(t, w.machine)
	shell := shellOf(t, found, pwshID)
	shell.State = shells.StateInactive // As an interface that has not looked again might.
	if result := activate(t, w.machine, shell); result.Changed || result.Shell.ActivatedIn != all || result.Shell.State != shells.StateActive {
		t.Errorf("got %+v", result)
	}
}

func TestWhatCannotBeActivated(t *testing.T) {
	w := newWindows()
	w.machine.Distributions = nil
	for _, shell := range []shells.Shell{
		{ID: "wsl:Ubuntu", Family: shells.FamilyWSL, Environment: "wsl:Ubuntu", State: shells.StateUnknown},
		{ID: "bash:", VfoxShell: "bash"},
		{ID: "tcsh", VfoxShell: "tcsh", File: windowsHome + `\.tcshrc`},
	} {
		if result, err := w.machine.Activate(t.Context(), shell); !errors.Is(err, shells.ErrNotActivatable) || result.Changed {
			t.Errorf("%+v: %+v %v", shell, result, err)
		}
	}
	// The script of Clink is the person's to put there.
	cmd := shellOf(t, detect(t, w.machine), "cmd")
	if result := activate(t, w.machine, cmd); !result.Manual || result.Changed || !reflect.DeepEqual(result.Shell, cmd) {
		t.Errorf("got %+v", result)
	}
	file := windowsHome + `\.bashrc`
	shell := shellOf(t, detect(t, w.machine), gitBashID)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := w.machine.Activate(ctx, shell); !errors.Is(err, context.Canceled) {
		t.Errorf("a caller that gave up: %v", err)
	}
	w.disk.set(file, "secret").unreadable = true
	if _, err := w.machine.Activate(t.Context(), shell); !errors.Is(err, fs.ErrPermission) {
		t.Errorf("a file that cannot be read: %v", err)
	}
	w.disk.remove(file)
	w.machine.Files = readOnly{w.disk}
	if result, err := w.machine.Activate(t.Context(), shell); !errors.Is(err, fs.ErrPermission) || result.Changed {
		t.Errorf("a file that cannot be written: %+v %v", result, err)
	}
}

// readOnly are files that nothing can be appended to.
type readOnly struct{ *fakeDisk }

func (readOnly) Append(name string, _ []byte) error {
	return &fs.PathError{Op: "open", Path: name, Err: fs.ErrPermission}
}

// nushellOf is the Nushell of a machine of Linux whose Nushell writes the files
// of vfox as vfox does, when run runs.
func nushellOf(t *testing.T, config string, run func(u *unix, command string) reply) (*unix, shells.Shell) {
	t.Helper()
	u := newUnix("linux")
	u.machine.Vfox = "/opt/vfox/bin/vfox"
	u.machine.Environment["__VFOX_SHELL"] = "bash"
	if config != "(none)" {
		u.disk.set("/home/me/.config/nushell/config.nu", config)
	}
	u.runner.on("/usr/local/bin/nu", func(args []string, _ core.ProcessOptions) reply {
		if strings.HasPrefix(args[len(args)-1], "print") {
			return reply{stdout: "0.101.0\n/home/me/.config/nushell\n/home/me/.config/nushell/config.nu\n"}
		}
		return run(u, args[len(args)-1])
	})
	return u, shellOf(t, detect(t, u.machine), "nushell:/usr/local/bin/nu")
}

// vfoxWrites does what the once command of vfox does.
func vfoxWrites(u *unix, command string) reply {
	u.disk.set("/home/me/.config/nushell/vfox.nu", "# script")
	if strings.HasSuffix(command, "| save --append $nu.config-path") {
		if err := u.disk.Append("/home/me/.config/nushell/config.nu", []byte("# vfox configuration\n"+nuLine+"\n")); err != nil {
			return reply{code: 1, stderr: err.Error()}
		}
	}
	return reply{}
}

func TestActivatingNushellRunsItsOnceCommand(t *testing.T) {
	config := "/home/me/.config/nushell/config.nu"
	for before, want := range map[string]string{
		"(none)":     "# vfox configuration\n" + nuLine + "\n",
		"let a = 1":  "let a = 1\n# vfox configuration\n" + nuLine + "\n",
		"let a\r\n1": "let a\r\n1\r\n# vfox configuration\n" + nuLine + "\n",
	} {
		u, shell := nushellOf(t, before, vfoxWrites)
		result := activate(t, u.machine, shell)
		if !result.Changed || result.Shell.State != shells.StateActive || u.disk.content(config) != want {
			t.Errorf("%q: got %+v with %q, want %q", before, result, u.disk.content(config), want)
		}
		calls := u.runner.ran("/usr/local/bin/nu")
		call := calls[len(calls)-1]
		if got := call.Arguments; !reflect.DeepEqual(got, []string{
			"--no-config-file", "--commands",
			"mkdir $nu.default-config-dir; vfox activate nushell $nu.default-config-dir | save --append $nu.config-path",
		}) {
			t.Errorf("ran %q", got)
		}
		if call.Environment["PATH"] != "/opt/vfox/bin:relative:/mnt/c/tools:/usr/local/bin:/usr/bin:/bin" ||
			call.Environment["__VFOX_SHELL"] != "" || call.Environment["NO_COLOR"] != "1" {
			t.Errorf("ran with %v", call.Environment)
		}
		if u.machine.Environment["PATH"] != "relative:/mnt/c/tools:/usr/local/bin:/usr/bin:/bin" {
			t.Error("the environment of the machine changed")
		}
		if again := activate(t, u.machine, result.Shell); again.Changed || len(u.runner.ran("/usr/local/bin/nu")) != len(calls) {
			t.Errorf("again: %+v", again)
		}
	}
}

func TestActivatingNushellWritesAMissingScriptAgain(t *testing.T) {
	config := "/home/me/.config/nushell/config.nu"
	u, shell := nushellOf(t, nuLine+"\n", vfoxWrites)
	if !shell.CanActivate() {
		t.Fatalf("got %+v", shell)
	}
	result := activate(t, u.machine, shell)
	if !result.Changed || result.Shell.State != shells.StateActive || len(result.Shell.Notes) != 0 || u.disk.content(config) != nuLine+"\n" {
		t.Errorf("got %+v with %q", result, u.disk.content(config))
	}
	calls := u.runner.ran("/usr/local/bin/nu")
	if got := calls[len(calls)-1].Arguments[2]; got != "mkdir $nu.default-config-dir; vfox activate nushell $nu.default-config-dir | ignore" {
		t.Errorf("ran %q", got)
	}
	// A script that is read from elsewhere is taken to be there.
	u, shell = nushellOf(t, "source /opt/vfox.nu\n", vfoxWrites)
	if result := activate(t, u.machine, shell); result.Changed || result.Shell.State != shells.StateActive {
		t.Errorf("got %+v", result)
	}
}

// Where env.nu reads the script, or the autoload folder holds it, config.nu is
// left alone.
func TestActivatingNushellLeavesWhatActivatesItAlready(t *testing.T) {
	config, environment := "/home/me/.config/nushell/config.nu", "/home/me/.config/nushell/env.nu"
	autoload := "/home/me/.config/nushell/autoload/vfox.nu"
	for name, c := range map[string]struct {
		files   map[string]string
		changed bool
		in      string
	}{
		"env.nu":                  {map[string]string{environment: nuLine, "/home/me/.config/nushell/vfox.nu": ""}, false, environment},
		"env.nu without a script": {map[string]string{environment: nuLine}, true, environment},
		"autoload":                {map[string]string{autoload: ""}, false, autoload},
	} {
		t.Run(name, func(t *testing.T) {
			u, shell := nushellOf(t, "let a = 1\n", vfoxWrites)
			for file, content := range c.files {
				u.disk.set(file, content)
			}
			shell = shellOf(t, detect(t, u.machine), shell.ID)
			shell.State = shells.StateInactive // As an interface that has not looked again might.
			result := activate(t, u.machine, shell)
			if result.Changed != c.changed || result.Shell.ActivatedIn != c.in || result.Shell.State != shells.StateActive {
				t.Errorf("got %+v", result)
			}
			if got := u.disk.content(config); got != "let a = 1\n" {
				t.Errorf("config.nu holds %q", got)
			}
		})
	}
	// A file that activated it no longer.
	u, shell := nushellOf(t, "", vfoxWrites)
	shell.ActivatedIn = environment
	if result := activate(t, u.machine, shell); !result.Changed || result.Shell.ActivatedIn != config {
		t.Errorf("got %+v", result)
	}
	// A repair that writes no script fails.
	u, shell = nushellOf(t, nuLine+"\n", func(*unix, string) reply { return reply{} })
	if result, err := u.machine.Activate(t.Context(), shell); err == nil || !strings.Contains(err.Error(), "did not write") || result.Changed {
		t.Errorf("got %+v %v", result, err)
	}
}

func TestActivatingNushellFails(t *testing.T) {
	for name, c := range map[string]struct {
		run  func(*unix, string) reply
		want string
	}{
		"the command fails":        {func(*unix, string) reply { return reply{code: 1, stderr: "\x1b[31mCommand `vfox` not found\x1b[0m\n"} }, "Command `vfox` not found"},
		"without saying why":       {func(*unix, string) reply { return reply{code: 3} }, "exit code 3"},
		"saying why on its output": {func(*unix, string) reply { return reply{code: 1, stdout: "no\n"} }, "no"},
		"nothing is written":       {func(*unix, string) reply { return reply{} }, "did not write"},
		"it cannot start":          {func(*unix, string) reply { return reply{err: errors.New("gone")} }, "gone"},
	} {
		u, shell := nushellOf(t, "(none)", c.run)
		if result, err := u.machine.Activate(t.Context(), shell); err == nil || !strings.Contains(err.Error(), c.want) || result.Changed {
			t.Errorf("%s: %+v %v", name, result, err)
		}
	}
	u, shell := nushellOf(t, "(none)", vfoxWrites)
	shell.Path = ""
	if _, err := u.machine.Activate(t.Context(), shell); !errors.Is(err, shells.ErrNotActivatable) {
		t.Errorf("without nu: %v", err)
	}
	u, shell = nushellOf(t, "let a", vfoxWrites)
	u.machine.Files = readOnly{u.disk}
	if _, err := u.machine.Activate(t.Context(), shell); !errors.Is(err, fs.ErrPermission) {
		t.Errorf("a file that cannot be written: %v", err)
	}
}

func TestTheFolderOfVfoxIsFoundOnWindows(t *testing.T) {
	w := newWindows()
	w.machine.Vfox = `C:\Users\me\scoop\shims\vfox.exe`
	w.runner.on(nushell, func(args []string, _ core.ProcessOptions) reply {
		if strings.HasPrefix(args[len(args)-1], "print") {
			return reply{stdout: "0.101.0\n" + `C:\n` + "\n" + `C:\n\config.nu` + "\n"}
		}
		w.disk.set(`C:\n\config.nu`, nuLine)
		return reply{}
	})
	shell := shellOf(t, detect(t, w.machine), nushellID)
	activate(t, w.machine, shell)
	calls := w.runner.ran(nushell)
	environment := calls[len(calls)-1].Environment
	if !strings.HasPrefix(environment["Path"], `C:\Users\me\scoop\shims;C:\Windows\System32;`) || environment["PATH"] != "" {
		t.Errorf("ran with %v", environment)
	}
}
