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
	"reflect"
	"slices"
	"testing"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/shells"
)

const (
	zshLine  = `eval "$(vfox activate zsh)"`
	fishLine = `vfox activate fish | source`
	nuLine   = `source ($nu.default-config-dir | path join "vfox.nu")`
)

// unix is a machine with Unix whose home is /home/me.
type unix struct {
	disk    *fakeDisk
	runner  *fakeRunner
	machine shells.Machine
}

// newUnix is a machine with every shell that vfox knows, without any activation.
func newUnix(goos string) *unix {
	disk := newDisk(false, map[string]string{
		"/etc/shells":   "# valid login shells\n/bin/sh\n/bin/bash\n/usr/bin/fish\n/opt/shells/bash\n/opt/shells/tcsh\n",
		"/usr/bin/bash": "", "/usr/bin/zsh": "", "/usr/bin/fish": "", "/usr/local/bin/nu": "", "/usr/local/bin/pwsh": "",
		"/opt/shells/bash": "", "/opt/shells/tcsh": "", "/mnt/c/tools/bash": "", "/home/me/file": "",
	})
	disk.set("/bin/bash", "").link = "/usr/bin/bash"
	disk.set("/bin/zsh", "").link = "/usr/bin/zsh"
	u := &unix{disk: disk, runner: newRunner(false)}
	u.runner.says("/usr/bin/bash", "GNU bash, version 5.2.21(1)-release (x86_64-pc-linux-gnu)\n")
	u.runner.says("/opt/shells/bash", "GNU bash, version 3.2.57(1)-release\n")
	u.runner.says("/bin/zsh", "zsh 5.9 (x86_64-ubuntu-linux-gnu)\n")
	u.runner.says("/usr/bin/zsh", "zsh 5.9 (x86_64-ubuntu-linux-gnu)\n")
	u.runner.says("/usr/bin/fish", "fish, version 3.7.0\n")
	u.runner.says("/usr/local/bin/nu", "0.101.0\n/home/me/.config/nushell\n/home/me/.config/nushell/config.nu\n")
	u.runner.says("/usr/local/bin/pwsh", powerShellSays(
		"version", "7.4.6", "home", "/opt/microsoft/powershell/7",
		"profile", "/home/me/.config/powershell/Microsoft.PowerShell_profile.ps1",
		"allHosts", "/home/me/.config/powershell/profile.ps1",
		"machine", "/opt/microsoft/powershell/7/Microsoft.PowerShell_profile.ps1",
		"machineAllHosts", "/opt/microsoft/powershell/7/profile.ps1", "policy", "Unrestricted",
	))
	u.machine = shells.Machine{
		OS: goos, Runner: u.runner, Files: disk, Disk: disk, LoginShells: goos == "darwin",
		Environment: map[string]string{
			"HOME": "/home/me", "SHELL": "/bin/zsh", "PATH": "relative:/mnt/c/tools:/usr/local/bin:/usr/bin:/bin",
		},
	}
	return u
}

func TestTheShellsOfUnix(t *testing.T) {
	u := newUnix("linux")
	u.disk.set("/home/me/.bashrc", "# .bashrc\nif [ -f ~/.bash_aliases ]; then\n    . ~/.bash_aliases\nfi\n")
	u.disk.set("/home/me/.bash_aliases", "command -v vfox >/dev/null && eval \"$(vfox activate bash)\"\n")
	u.disk.set("/home/me/.zshenv", "export ZDOTDIR=\"${XDG_CONFIG_HOME:-$HOME/.config}/zsh\"\n")
	u.disk.set("/home/me/.config/zsh/.zshrc", "# "+zshLine+"\n")
	u.disk.set("/home/me/.config/fish/conf.d/vfox.fish", fishLine+"\n")
	u.disk.set("/home/me/.config/fish/conf.d/other.txt", fishLine+"\n")
	u.disk.set("/home/me/.config/nushell/config.nu", "# vfox configuration\n"+nuLine+"\n")
	u.disk.set("/home/me/.config/nushell/vfox.nu", "")
	found := detect(t, u.machine)
	want := []string{
		"zsh:/bin/zsh", "bash:/usr/bin/bash", "bash:/opt/shells/bash", "fish:/usr/bin/fish",
		"nushell:/usr/local/bin/nu", "pwsh:/usr/local/bin/pwsh",
	}
	if got := ids(found); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	for _, c := range []struct {
		id, name, version, file, in string
		state                       shells.State
	}{
		{"zsh:/bin/zsh", "Zsh", "5.9", "/home/me/.config/zsh/.zshrc", "", shells.StateInactive},
		{"bash:/usr/bin/bash", "Bash", "5.2.21", "/home/me/.bashrc", "/home/me/.bash_aliases", shells.StateActive},
		{"bash:/opt/shells/bash", "Bash", "3.2.57", "/home/me/.bashrc", "/home/me/.bash_aliases", shells.StateActive},
		{"fish:/usr/bin/fish", "fish", "3.7.0", "/home/me/.config/fish/config.fish", "/home/me/.config/fish/conf.d/vfox.fish", shells.StateActive},
		{
			"nushell:/usr/local/bin/nu", "Nushell", "0.101.0", "/home/me/.config/nushell/config.nu",
			"/home/me/.config/nushell/config.nu", shells.StateActive,
		},
		{"pwsh:/usr/local/bin/pwsh", "PowerShell", "7.4.6", "/home/me/.config/powershell/Microsoft.PowerShell_profile.ps1", "", shells.StateInactive},
	} {
		shell := shellOf(t, found, c.id)
		if shell.Name != c.name || shell.Version != c.version || shell.File != c.file || shell.ActivatedIn != c.in || shell.State != c.state ||
			len(shell.Notes) != 0 || shell.Default != (c.id == "zsh:/bin/zsh") {
			t.Errorf("%s: got %+v, want %+v", c.id, shell, c)
		}
	}
	if got := u.runner.ran("/mnt/c/tools/bash"); len(got) != 0 {
		t.Errorf("a program of Windows ran: %+v", got)
	}
}

// The links of Snap lead to snap, which runs them: each is a shell of its own.
func TestShellsThatOneProgramRunsAreEachListed(t *testing.T) {
	u := newUnix("linux")
	u.disk.set("/usr/bin/snap", "")
	u.disk.remove("/usr/local/bin/nu")
	u.disk.remove("/usr/local/bin/pwsh")
	u.disk.set("/snap/bin/nu", "").link = "/usr/bin/snap"
	u.disk.set("/snap/bin/pwsh", "").link = "/usr/bin/snap"
	got := ids(detect(t, u.machine))
	for _, id := range []string{"nushell:/snap/bin/nu", "pwsh:/snap/bin/pwsh"} {
		if !slices.Contains(got, id) {
			t.Errorf("no %s in %q", id, got)
		}
	}
}

func TestTheLoginShellOfThePasswordDatabaseIsTheDefault(t *testing.T) {
	u := newUnix("linux")
	delete(u.machine.Environment, "SHELL")
	u.disk.set("/etc/passwd", "root:x:0:0:root:/root:/bin/bash\nme:x:1000:1000::/home/me:/usr/bin/fish\n")
	u.machine.Environment["LOGNAME"] = "me"
	if found := detect(t, u.machine); found[0].ID != "fish:/usr/bin/fish" || !found[0].Default {
		t.Errorf("got %q", ids(found))
	}
	// A login shell that vfox does not know leaves no default.
	u.machine.Environment["SHELL"] = "/bin/sh"
	for _, shell := range detect(t, u.machine) {
		if shell.Default {
			t.Errorf("%s is the default", shell.ID)
		}
	}
}

func TestBashOfLoginShells(t *testing.T) {
	rc := "/home/me/.bashrc"
	for _, c := range []struct {
		name, goos string
		files      map[string]string
		state      shells.State
		note       string
	}{
		{"macOS without a login file", "darwin", map[string]string{rc: bashLine}, shells.StateInactive, "/home/me/.bash_profile"},
		{
			"macOS with a login file that loads .bashrc", "darwin",
			map[string]string{rc: bashLine, "/home/me/.bash_profile": "[[ -r ~/.bashrc ]] && . ~/.bashrc\n"}, shells.StateActive, "",
		},
		{"macOS with the line for the system", "darwin", map[string]string{"/etc/profile": bashLine}, shells.StateActive, ""},
		{"a distribution of WSL without a login file", "linux", map[string]string{rc: bashLine}, shells.StateActive, ""},
		{
			"a distribution of WSL with a login file that loads nothing", "linux",
			map[string]string{rc: bashLine, "/home/me/.profile": "# umask 022\n"}, shells.StateInactive, "/home/me/.profile",
		},
		{
			"the .profile of Ubuntu", "linux", map[string]string{rc: bashLine, "/home/me/.profile": `
if [ -n "$BASH_VERSION" ]; then
    # include .bashrc if it exists
    if [ -f "$HOME/.bashrc" ]; then
	. "$HOME/.bashrc"
    fi
fi
`}, shells.StateActive, "",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			u := newUnix(c.goos)
			u.machine.LoginShells = true
			for name, content := range c.files {
				u.disk.set(name, content)
			}
			shell := shellOf(t, detect(t, u.machine), "bash:/usr/bin/bash")
			note, _ := shell.NoteOf(shells.NoteLoginFile)
			if shell.State != c.state || note.File != c.note {
				t.Errorf("got %+v, want %s with a note of %q", shell, c.state, c.note)
			}
		})
	}
	// Terminals of Linux start shells that read ~/.bashrc, whatever the login
	// files say.
	u := newUnix("linux")
	u.disk.set(rc, bashLine)
	u.disk.set("/home/me/.profile", "# nothing\n")
	if shell := shellOf(t, detect(t, u.machine), "bash:/usr/bin/bash"); shell.State != shells.StateActive {
		t.Errorf("got %+v", shell)
	}
}

func TestMacOSOffersZshFirstAndReadsItsLoginFiles(t *testing.T) {
	u := newUnix("darwin")
	delete(u.machine.Environment, "SHELL")
	u.disk.set("/home/me/.zprofile", zshLine+"\n")
	u.runner.on("/usr/local/bin/nu", func([]string, core.ProcessOptions) reply { return reply{code: 1} })
	found := detect(t, u.machine)
	if found[0].Family != shells.FamilyZsh {
		t.Errorf("got %q", ids(found))
	}
	if zsh := found[0]; zsh.State != shells.StateActive || zsh.ActivatedIn != "/home/me/.zprofile" {
		t.Errorf("got %+v", zsh)
	}
	// Nushell keeps its configuration where macOS has it.
	nushell := shellOf(t, found, "nushell:/usr/local/bin/nu")
	if nushell.File != "/home/me/Library/Application Support/nushell/config.nu" || nushell.Version != "" {
		t.Errorf("got %+v", nushell)
	}
}

func TestZshDirectories(t *testing.T) {
	for _, c := range []struct {
		name, zshenv, environment, file string
		state                           shells.State
	}{
		{"the home", "", "", "/home/me/.zshrc", shells.StateInactive},
		{"the environment", "", "/home/me/z", "/home/me/z/.zshrc", shells.StateInactive},
		{"relative to the home", "ZDOTDIR=.z", "", "/home/me/.z/.zshrc", shells.StateInactive},
		{"emptied", "ZDOTDIR=", "", "/home/me/.zshrc", shells.StateInactive},
		{"a default", `: ${ZDOTDIR:=$HOME/dots}`, "", "/home/me/dots/.zshrc", shells.StateInactive},
		{"a command", `ZDOTDIR=$(dirname "$0")`, "", "", shells.StateUnknown},
	} {
		t.Run(c.name, func(t *testing.T) {
			u := newUnix("linux")
			u.machine.Environment["ZDOTDIR"] = c.environment
			directory := "/home/me"
			if c.environment != "" {
				directory = c.environment
			}
			if c.zshenv != "" {
				u.disk.set(directory+"/.zshenv", c.zshenv+"\n")
			}
			shell := shellOf(t, detect(t, u.machine), "zsh:/bin/zsh")
			note, noted := shell.NoteOf(shells.NoteZDotDir)
			if shell.File != c.file || shell.State != c.state || noted != (c.state == shells.StateUnknown) || (noted && note.File != directory+"/.zshenv") {
				t.Errorf("got %+v", shell)
			}
		})
	}
}

func TestWhatCannotBeReadIsUnknown(t *testing.T) {
	u := newUnix("linux")
	u.disk.set("/home/me/.bashrc", "secret").unreadable = true
	u.disk.set("/home/me/.config/fish/config.fish", string([]byte{'a', 0}))
	found := detect(t, u.machine)
	for id, file := range map[string]string{"bash:/usr/bin/bash": "/home/me/.bashrc", "fish:/usr/bin/fish": "/home/me/.config/fish/config.fish"} {
		shell := shellOf(t, found, id)
		note, ok := shell.NoteOf(shells.NoteUnreadable)
		if shell.State != shells.StateUnknown || !ok || note.File != file || note.Value == "" || shell.CanActivate() {
			t.Errorf("%s: got %+v", id, shell)
		}
	}
	// A line elsewhere settles it all the same.
	u.disk.set("/etc/bash.bashrc", bashLine)
	if shell := shellOf(t, detect(t, u.machine), "bash:/usr/bin/bash"); shell.State != shells.StateActive {
		t.Errorf("got %+v", shell)
	}
}

func TestWithoutAHomeNothingIsKnown(t *testing.T) {
	u := newUnix("linux")
	delete(u.machine.Environment, "HOME")
	for _, shell := range detect(t, u.machine) {
		if shell.State != shells.StateUnknown || shell.File != "" || shell.CanActivate() {
			t.Errorf("got %+v", shell)
		}
	}
}

func TestPowerShellAndNushellThatDoNotAnswer(t *testing.T) {
	u := newUnix("linux")
	u.machine.Environment["XDG_CONFIG_HOME"] = "/home/me/xdg"
	failing := func([]string, core.ProcessOptions) reply { return reply{code: 1} }
	u.runner.on("/usr/local/bin/pwsh", failing)
	u.runner.on("/usr/local/bin/nu", failing)
	u.disk.set("/usr/local/bin/profile.ps1", powerShellLine+"\n")
	found := detect(t, u.machine)
	pwsh := shellOf(t, found, "pwsh:/usr/local/bin/pwsh")
	if pwsh.File != "/home/me/xdg/powershell/Microsoft.PowerShell_profile.ps1" || pwsh.State != shells.StateActive || pwsh.Version != "" {
		t.Errorf("got %+v", pwsh)
	}
	if nushell := shellOf(t, found, "nushell:/usr/local/bin/nu"); nushell.File != "/home/me/xdg/nushell/config.nu" {
		t.Errorf("got %+v", nushell)
	}
}
