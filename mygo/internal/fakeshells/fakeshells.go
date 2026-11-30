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

// Package fakeshells plays the shells of a machine for the tests and the
// end-to-end build, whatever the machine that runs them has.
package fakeshells

import (
	"context"
	"slices"
	"strings"
	"sync"

	"github.com/version-fox/vfox-plus/mygo/core/shells"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
)

// Finder is a shells.Finder of a list of shells, which Activate changes as a
// machine would, and of what is offered to a machine that lacks it.
type Finder struct {
	mu        sync.Mutex
	shells    []shells.Shell
	available []shells.Offer
	err       error
	activated []string
}

// New is a finder of list.
func New(list ...shells.Shell) *Finder { return &Finder{shells: list} }

// On is a finder of the shells played for a machine of goos, and of what it lacks.
func On(goos string) *Finder { return &Finder{shells: Of(goos), available: Available(goos)} }

// Available are the offers for the machine played for goos: what vfox works with
// and the shells of Of(goos) are not, on a Linux that is an Ubuntu.
func Available(goos string) []shells.Offer {
	system := shells.System{OS: goos}
	if goos == "linux" {
		system.Release = "ID=ubuntu\nID_LIKE=debian\n"
	}
	return shells.Offers(system, Of(goos))
}

// Detect implements shells.Finder.
func (f *Finder) Detect(context.Context) (shells.Detection, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return shells.Detection{}, f.err
	}
	list := slices.Clone(f.shells)
	for i := range list {
		list[i].Notes = slices.Clone(list[i].Notes)
	}
	return shells.Detection{Shells: list, Available: slices.Clone(f.available)}, nil
}

// Activate implements shells.Finder: the shell of the ID of shell is activated,
// unless its activation is the person's to make.
func (f *Finder) Activate(_ context.Context, shell shells.Shell) (shells.Result, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return shells.Result{Shell: shell}, f.err
	}
	i := slices.IndexFunc(f.shells, func(s shells.Shell) bool { return s.ID == shell.ID })
	switch {
	case i < 0:
		return shells.Result{Shell: shell}, shells.ErrNotActivatable
	case f.shells[i].Kind == vfox.ActivationScript:
		return shells.Result{Shell: f.shells[i], Manual: true}, nil
	}
	f.activated = append(f.activated, shell.ID)
	f.shells[i].State, f.shells[i].ActivatedIn = shells.StateActive, f.shells[i].File
	return shells.Result{Shell: f.shells[i], Changed: true}, nil
}

// Activated are the IDs of the shells that Activate changed, in turn.
func (f *Finder) Activated() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.activated)
}

// Fail makes the finder fail with err from now on, and work again with nil.
func (f *Finder) Fail(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
}

// shell is a shell of a family with the activation that vfox has for it.
func shell(family shells.Family, vfoxShell, name, path string, state shells.State) shells.Shell {
	s := shells.Shell{ID: string(family) + ":" + path, Family: family, Name: name, Path: path, State: state, VfoxShell: vfoxShell}
	if activation, ok := vfox.ActivationOf(vfoxShell); ok {
		s.Kind, s.Command, s.URL = activation.Kind, activation.Command, activation.URL
	}
	return s
}

// Of are the shells played for a machine of goos, as runtime.GOOS names it.
func Of(goos string) []shells.Shell {
	switch goos {
	case "windows":
		pwsh := shell(shells.FamilyPowerShell, "pwsh", "PowerShell 7", `C:\Program Files\PowerShell\7\pwsh.exe`, shells.StateActive)
		pwsh.ID, pwsh.Version, pwsh.Default = "pwsh:"+strings.ToLower(pwsh.Path), "7.5.4", true
		pwsh.File = `C:\Users\u\Documents\PowerShell\Microsoft.PowerShell_profile.ps1`
		pwsh.ActivatedIn = pwsh.File
		windows := shell(shells.FamilyWindowsPowerShell, "pwsh", "Windows PowerShell",
			`C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe`, shells.StateInactive)
		windows.ID, windows.Version = "windows-powershell", "5.1"
		windows.File = `C:\Users\u\Documents\WindowsPowerShell\Microsoft.PowerShell_profile.ps1`
		windows.Notes = []shells.Note{{
			Kind: shells.NoteExecutionPolicy, Value: "Restricted", Command: "Set-ExecutionPolicy -Scope CurrentUser RemoteSigned",
		}}
		cmd := shell(shells.FamilyCommandPrompt, "clink", "Command Prompt", `C:\Windows\System32\cmd.exe`, shells.StateNotNeeded)
		cmd.ID = "cmd"
		cmd.Notes = []shells.Note{{Kind: shells.NoteGlobalOnly}}
		gitBash := shell(shells.FamilyGitBash, "bash", "Git Bash", `C:\Program Files\Git\bin\bash.exe`, shells.StateInactive)
		gitBash.ID, gitBash.Version = `git-bash:c:\program files\git`, "2.51.0"
		gitBash.File = `C:\Users\u\.bashrc`
		gitBash.Notes = []shells.Note{
			{Kind: shells.NoteLoginFile, File: `C:\Users\u\.bash_profile`, Command: `test -f ~/.bashrc && . ~/.bashrc`},
			{Kind: shells.NoteMintty, Value: "1.1.0"},
		}
		ubuntu := shells.Shell{ID: "wsl:Ubuntu", Family: shells.FamilyWSL, Name: "Ubuntu", State: shells.StateUnknown, Environment: "wsl:Ubuntu"}
		return []shells.Shell{pwsh, windows, cmd, gitBash, ubuntu}
	case "darwin":
		zsh := shell(shells.FamilyZsh, "zsh", "Zsh", "/bin/zsh", shells.StateActive)
		zsh.Default, zsh.Version, zsh.File, zsh.ActivatedIn = true, "5.9", "/Users/u/.zshrc", "/Users/u/.zshrc"
		bash := shell(shells.FamilyBash, "bash", "Bash", "/bin/bash", shells.StateInactive)
		bash.Version, bash.File = "3.2.57", "/Users/u/.bash_profile"
		return []shells.Shell{zsh, bash}
	}
	bash := shell(shells.FamilyBash, "bash", "Bash", "/usr/bin/bash", shells.StateInactive)
	bash.Default, bash.Version, bash.File = true, "5.2.37", "/home/u/.bashrc"
	zsh := shell(shells.FamilyZsh, "zsh", "Zsh", "/usr/bin/zsh", shells.StateActive)
	zsh.Version, zsh.File, zsh.ActivatedIn = "5.9", "/home/u/.zshrc", "/home/u/.zshrc"
	nushell := shell(shells.FamilyNushell, "nushell", "Nushell", "/usr/bin/nu", shells.StateInactive)
	nushell.Version, nushell.File = "0.109.1", "/home/u/.config/nushell/config.nu"
	return []shells.Shell{bash, zsh, nushell}
}
