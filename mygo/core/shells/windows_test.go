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
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/shells"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
)

const (
	windowsPowerShell = `C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe`
	commandPrompt     = `C:\Windows\System32\cmd.exe`
	powerShell7       = `C:\Program Files\PowerShell\7\pwsh.exe`
	gitBash           = `C:\Program Files\Git\bin\bash.exe`
	nushell           = `C:\Program Files\nu\bin\nu.exe`
	documents         = `C:\Users\me\OneDrive\Documents`
	windowsHome       = `C:\Users\me`

	powerShellLine = `Invoke-Expression "$(vfox activate pwsh)"`
	bashLine       = `eval "$(vfox activate bash)"`
)

// windows is a machine with Windows, where OneDrive moved the documents.
type windows struct {
	disk     *fakeDisk
	runner   *fakeRunner
	registry fakeWindows
	machine  shells.Machine
}

// profileOf is the profile that the PowerShell whose folder of documents is
// called folder keeps for its console.
func profileOf(folder string) string {
	return documents + `\` + folder + `\Microsoft.PowerShell_profile.ps1`
}

// answers makes the PowerShell at path say its version, its home, the profiles of
// folder and policy.
func (w *windows) answers(path, version, home, folder, policy string) {
	w.runner.says(path, powerShellSays(
		"version", version, "home", home,
		"profile", profileOf(folder), "allHosts", documents+`\`+folder+`\profile.ps1`,
		"machine", home+`\Microsoft.PowerShell_profile.ps1`, "machineAllHosts", home+`\profile.ps1`,
		"policy", policy,
	))
}

// newWindows is a machine with the shells that GitHub runners of Windows have, and
// Nushell, without any activation.
func newWindows() *windows {
	disk := newDisk(true, map[string]string{
		windowsPowerShell:                      "",
		commandPrompt:                          "",
		powerShell7:                            "",
		gitBash:                                "",
		nushell:                                "",
		`C:\Windows\System32\bash.exe`:         "", // The launcher of WSL.
		`C:\Program Files\Git\git-bash.exe`:    "",
		`C:\Users\me\Documents\readme.txt`:     "",
		`C:\Program Files\Git\etc\bash.bashrc`: "# system\r\n",
	})
	w := &windows{disk: disk, runner: newRunner(true), registry: fakeWindows{documents: documents, values: map[string]string{
		registryKey(shells.LocalMachine, `SOFTWARE\GitForWindows`, "InstallPath"): `C:\Program Files\Git`,
	}}}
	w.answers(powerShell7, "7.4.6", `C:\Program Files\PowerShell\7`, "PowerShell", "RemoteSigned")
	w.answers(windowsPowerShell, "5.1.22621.4391", `C:\Windows\System32\WindowsPowerShell\v1.0`, "WindowsPowerShell", "RemoteSigned")
	w.runner.says(commandPrompt, "\r\nMicrosoft Windows [Version 10.0.22631.4317]\r\n")
	w.runner.says(gitBash, "GNU bash, version 5.2.26(1)-release (x86_64-pc-msys)\nCopyright (C) 2022\n")
	w.runner.says(nushell, "0.101.0\n"+`C:\Users\me\AppData\Roaming\nushell`+"\n"+`C:\Users\me\AppData\Roaming\nushell\config.nu`+"\n")
	w.machine = shells.Machine{
		OS: "windows", Runner: w.runner, Files: disk, Disk: disk, Windows: w.registry,
		Environment: map[string]string{
			"SystemRoot": `C:\Windows`, "SystemDrive": "C:", "ProgramFiles": `C:\Program Files`,
			"ProgramFiles(x86)": `C:\Program Files (x86)`, "ProgramData": `C:\ProgramData`, "USERPROFILE": windowsHome,
			"LOCALAPPDATA": `C:\Users\me\AppData\Local`, "APPDATA": `C:\Users\me\AppData\Roaming`,
			"HOMEDRIVE": "C:", "HOMEPATH": `\Users\me`, "PROCESSOR_ARCHITECTURE": "AMD64",
			"PSModulePath": `C:\Program Files\PowerShell\7\Modules`, "PSExecutionPolicyPreference": "Bypass",
			"Path": `C:\Windows\System32;C:\Program Files\PowerShell\7\;"C:\Program Files\nu\bin";C:\Program Files\Git\cmd`,
		},
	}
	return w
}

const (
	pwshID    = `pwsh:c:\program files\powershell\7\pwsh.exe` //nolint:gosec // G101: an ID, not a password.
	gitBashID = `git-bash:c:\program files\git`
	nushellID = `nushell:c:\program files\nu\bin\nu.exe`
)

func TestTheShellsOfWindowsAreFoundWhereWindowsTerminalFindsThem(t *testing.T) {
	w := newWindows()
	w.disk.set(profileOf("PowerShell"), "\ufeff# the profile\r\n"+powerShellLine+"\r\n")
	w.machine.Distributions = []env.Info{
		{ID: "wsl:Ubuntu", Kind: env.KindWSL, Name: "Ubuntu", Running: true},
		{ID: "wsl:Debian", Kind: env.KindWSL, Name: "Debian"},
		{ID: "container:abc", Kind: env.KindContainer, Name: "project", Running: true},
	}
	found := detect(t, w.machine)
	want := []string{pwshID, "windows-powershell", "cmd", gitBashID, nushellID, "wsl:Ubuntu", "wsl:Debian"}
	if got := ids(found); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	for _, c := range []struct {
		id, name, version, file string
		family                  shells.Family
		state                   shells.State
		notes                   []shells.NoteKind
		can                     bool
	}{
		{pwshID, "PowerShell 7", "7.4.6", profileOf("PowerShell"), shells.FamilyPowerShell, shells.StateActive, nil, false},
		{
			"windows-powershell", "Windows PowerShell", "5.1.22621.4391", profileOf("WindowsPowerShell"),
			shells.FamilyWindowsPowerShell, shells.StateInactive, nil, true,
		},
		{
			"cmd", "Command Prompt", "10.0.22631.4317", `C:\Users\me\AppData\Local\clink\clink_vfox.lua`,
			shells.FamilyCommandPrompt, shells.StateNotNeeded, []shells.NoteKind{shells.NoteGlobalOnly}, false,
		},
		{
			gitBashID, "Git Bash", "5.2.26", `C:\Users\me\.bashrc`, shells.FamilyGitBash, shells.StateInactive,
			[]shells.NoteKind{shells.NoteMintty}, true,
		},
		{
			nushellID, "Nushell", "0.101.0", `C:\Users\me\AppData\Roaming\nushell\config.nu`, shells.FamilyNushell,
			shells.StateInactive, nil, true,
		},
	} {
		shell := shellOf(t, found, c.id)
		if shell.Name != c.name || shell.Version != c.version || shell.File != c.file || shell.Family != c.family ||
			shell.State != c.state || !reflect.DeepEqual(notes(shell), c.notes) || shell.CanActivate() != c.can {
			t.Errorf("%s: got %+v (can activate: %v), want %+v", c.id, shell, shell.CanActivate(), c)
		}
		if shell.Default != (c.id == pwshID) {
			t.Errorf("%s: default %v", c.id, shell.Default)
		}
	}
	pwsh := shellOf(t, found, pwshID)
	if pwsh.ActivatedIn != profileOf("PowerShell") || pwsh.Command != powerShellLine || pwsh.VfoxShell != "pwsh" ||
		pwsh.Kind != vfox.ActivationStartup || pwsh.Path != powerShell7 {
		t.Errorf("got %+v", pwsh)
	}
	cmd := shellOf(t, found, "cmd")
	if cmd.VfoxShell != "clink" || cmd.Kind != vfox.ActivationScript || !strings.HasPrefix(cmd.URL, "https://") ||
		cmd.Command != "clink info | findstr scripts" {
		t.Errorf("got %+v", cmd)
	}
	for id, state := range map[string]shells.State{"wsl:Ubuntu": shells.StateUnknown, "wsl:Debian": shells.StateNotRunning} {
		shell := shellOf(t, found, id)
		if shell.State != state || shell.Environment != id || shell.Family != shells.FamilyWSL || shell.VfoxShell != "" || shell.CanActivate() {
			t.Errorf("%s: got %+v", id, shell)
		}
	}
	// PowerShell is asked without profiles and without what another PowerShell
	// passes on; nothing starts a distribution of WSL or takes its launcher for
	// Bash.
	calls := w.runner.ran(powerShell7)
	if len(calls) != 1 || !slices.Contains(calls[0].Arguments, "-NoProfile") || !slices.Contains(calls[0].Arguments, "-NonInteractive") {
		t.Fatalf("PowerShell was asked %+v", calls)
	}
	asked := calls[0].Environment
	if asked["PSModulePath"] != "" || asked["PSExecutionPolicyPreference"] != "" || asked["POWERSHELL_TELEMETRY_OPTOUT"] != "1" {
		t.Errorf("PowerShell was asked with %v", asked)
	}
	if calls[0].WorkingDirectory != `C:\` {
		t.Errorf("PowerShell ran in %q", calls[0].WorkingDirectory)
	}
	if cmd := w.runner.ran(commandPrompt); len(cmd) != 1 || !reflect.DeepEqual(cmd[0].Arguments, []string{"/d", "/c", "ver"}) {
		t.Errorf("cmd ran %+v", cmd)
	}
	for _, program := range []string{`C:\Windows\System32\bash.exe`, `C:\Windows\System32\wsl.exe`} {
		if calls := w.runner.ran(program); len(calls) != 0 {
			t.Errorf("%s ran: %+v", program, calls)
		}
	}
}

func TestAnExecutionPolicyThatBlocksProfilesIsReported(t *testing.T) {
	w := newWindows()
	w.answers(windowsPowerShell, "5.1.19041.1", `C:\Windows\System32\WindowsPowerShell\v1.0`, "WindowsPowerShell", "Restricted")
	found := detect(t, w.machine)
	shell := shellOf(t, found, "windows-powershell")
	note, ok := shell.NoteOf(shells.NoteExecutionPolicy)
	if !ok || note.Value != "Restricted" || !strings.Contains(note.Command, "RemoteSigned") || shell.State != shells.StateInactive || !shell.CanActivate() {
		t.Errorf("got %+v", shell)
	}
	// With the line there, the shell is inactive all the same.
	w.disk.set(profileOf("WindowsPowerShell"), powerShellLine+"\n")
	shell = shellOf(t, detect(t, w.machine), "windows-powershell")
	if shell.State != shells.StateInactive || shell.ActivatedIn != profileOf("WindowsPowerShell") || shell.CanActivate() {
		t.Errorf("got %+v", shell)
	}
	w.answers(windowsPowerShell, "5.1.19041.1", `C:\Windows\System32\WindowsPowerShell\v1.0`, "WindowsPowerShell", "AllSigned")
	if shell = shellOf(t, detect(t, w.machine), "windows-powershell"); shell.State != shells.StateInactive {
		t.Errorf("AllSigned: got %+v", shell)
	}
}

func TestTheProfilesOfAllHostsAndOfTheInstallationCount(t *testing.T) {
	for _, profile := range []string{
		documents + `\PowerShell\profile.ps1`,
		`C:\Program Files\PowerShell\7\profile.ps1`,
		`C:\Program Files\PowerShell\7\Microsoft.PowerShell_profile.ps1`,
	} {
		w := newWindows()
		w.disk.set(profile, powerShellLine+"\r\n")
		shell := shellOf(t, detect(t, w.machine), pwshID)
		if shell.State != shells.StateActive || shell.ActivatedIn != profile || shell.File != profileOf("PowerShell") {
			t.Errorf("%s: got %+v", profile, shell)
		}
	}
}

// A PowerShell that does not answer in time is looked at in the folder of
// documents that Windows names.
func TestAPowerShellThatDoesNotAnswerIsGuessed(t *testing.T) {
	shells.ShortenPowerShellTimeout(t, 50*time.Millisecond)
	for name, handler := range map[string]func([]string, core.ProcessOptions) reply{
		"hangs":        func([]string, core.ProcessOptions) reply { return reply{hang: true} },
		"fails":        func([]string, core.ProcessOptions) reply { return reply{code: 1, stderr: "constrained"} },
		"says nothing": func([]string, core.ProcessOptions) reply { return reply{stdout: "vfox-plus profile not-base64!\n"} },
		"names no whole path": func([]string, core.ProcessOptions) reply {
			return reply{stdout: powerShellSays("profile", `PowerShell\Microsoft.PowerShell_profile.ps1`)}
		},
		"cannot start": func([]string, core.ProcessOptions) reply {
			return reply{err: &core.ProcessStartError{Err: errors.New("denied")}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWindows()
			w.runner.on(powerShell7, handler)
			w.runner.on(windowsPowerShell, handler)
			w.disk.set(profileOf("WindowsPowerShell"), powerShellLine+"\r\n")
			started := time.Now()
			found := detect(t, w.machine)
			if time.Since(started) > 20*time.Second {
				t.Errorf("took %v", time.Since(started))
			}
			pwsh := shellOf(t, found, pwshID)
			if pwsh.File != profileOf("PowerShell") || pwsh.State != shells.StateInactive || pwsh.Name != "PowerShell 7" || pwsh.Version != "" {
				t.Errorf("got %+v", pwsh)
			}
			if old := shellOf(t, found, "windows-powershell"); old.State != shells.StateActive || old.File != profileOf("WindowsPowerShell") {
				t.Errorf("got %+v", old)
			}
			for _, process := range w.runner.hung {
				if !process.IsKilled() {
					t.Error("a PowerShell that hangs is left running")
				}
			}
		})
	}
}

// Without an answer from Windows either, the documents are in the profile of the
// user.
func TestTheDocumentsOfTheProfileAreGuessedLast(t *testing.T) {
	w := newWindows()
	w.machine.Windows = nil
	w.runner.on(powerShell7, func([]string, core.ProcessOptions) reply { return reply{code: 1} })
	shell := shellOf(t, detect(t, w.machine), pwshID)
	if shell.File != `C:\Users\me\Documents\PowerShell\Microsoft.PowerShell_profile.ps1` {
		t.Errorf("got %+v", shell)
	}
	// Without a profile of the user there is nowhere to look.
	w.machine.Environment = map[string]string{"SystemRoot": `C:\Windows`, "Path": `C:\Program Files\PowerShell\7`}
	if shell = shellOf(t, detect(t, w.machine), pwshID); shell.File != "" || shell.State != shells.StateUnknown || shell.CanActivate() {
		t.Errorf("got %+v", shell)
	}
}

func TestEveryInstallationOfPowerShellIsListedOnce(t *testing.T) {
	w := newWindows()
	store := `C:\Users\me\AppData\Local\Microsoft\WindowsApps\pwsh.exe`
	shim := `C:\Users\me\scoop\shims\pwsh.exe`
	dotnet := `C:\Users\me\.dotnet\tools\pwsh.exe`
	preview := `C:\Program Files\PowerShell\7-preview\pwsh.exe`
	six := `C:\Program Files\PowerShell\6\pwsh.exe`
	for _, program := range []string{store, shim, dotnet, preview, six} {
		w.disk.set(program, "")
	}
	w.machine.Environment["Path"] += `;C:\Users\me\scoop\shims;C:\Users\me\AppData\Local\Microsoft\WindowsApps;C:\link`
	// A link to the installation of Program Files is the same program.
	w.disk.set(`C:\link\pwsh.exe`, "").link = powerShell7
	w.answers(store, "7.5.0", `C:\Program Files\WindowsApps\Microsoft.PowerShell_7.5.0.0_x64`, "PowerShell", "RemoteSigned")
	// The shim runs the same installation as the .NET tool of this test.
	w.answers(shim, "7.5.1", `C:\Users\me\scoop\apps\pwsh\current`, "PowerShell", "RemoteSigned")
	w.answers(dotnet, "7.5.1", `C:\Users\me\scoop\apps\pwsh\current`, "PowerShell", "RemoteSigned")
	w.answers(preview, "7.6.0-preview.2", `C:\Program Files\PowerShell\7-preview`, "PowerShell", "RemoteSigned")
	w.answers(six, "6.2.7", `C:\Program Files\PowerShell\6`, "PowerShell", "RemoteSigned")
	found := detect(t, w.machine)
	var got []string
	for _, shell := range found {
		if shell.Family == shells.FamilyPowerShell {
			got = append(got, shell.Name+" at "+shell.Path)
		}
	}
	// The installations of Program Files first, then those of PATH, in its order.
	want := []string{
		"PowerShell 7 at " + powerShell7,
		"PowerShell 7 Preview at " + preview,
		"PowerShell 6 at " + six,
		"PowerShell 7 (Scoop) at " + shim,
		"PowerShell 7 (Store) at " + store,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// Windows Terminal looks for PowerShell in the folders of Program Files for other
// processors, and for the packages of the Store, each of which has the aliases of
// its programs in a folder of its own; PowerShell has a package for its LTS too.
func TestPowerShellOfTheStoreAndOfOtherProcessorsIsFound(t *testing.T) {
	const apps = `C:\Users\me\AppData\Local\Microsoft\WindowsApps`
	var (
		alias   = apps + `\pwsh.exe`
		stable  = apps + `\Microsoft.PowerShell_8wekyb3d8bbwe\pwsh.exe`
		lts     = apps + `\Microsoft.PowerShell-LTS_8wekyb3d8bbwe\pwsh.exe`
		preview = apps + `\Microsoft.PowerShellPreview_8wekyb3d8bbwe\pwsh.exe`
		x86     = `C:\Program Files (x86)\PowerShell\7\pwsh.exe`
		x86Next = `C:\Program Files (x86)\PowerShell\7-preview\pwsh.exe`
		arm     = `C:\Program Files (Arm)\PowerShell\7\pwsh.exe`
	)
	found := func(w *windows) []string {
		var got []string
		for _, shell := range detect(t, w.machine) {
			if shell.Family == shells.FamilyPowerShell {
				got = append(got, shell.Name+" at "+shell.Path)
			}
		}
		return got
	}
	newStore := func() *windows {
		w := newWindows()
		w.machine.Environment["ProgramFiles(Arm)"] = `C:\Program Files (Arm)`
		w.machine.Environment["Path"] += ";" + apps
		for _, program := range []string{alias, stable, lts, preview, x86, x86Next, arm} {
			w.disk.set(program, "")
		}
		return w
	}

	// Each says where it is installed: the alias of WindowsApps runs the stable
	// package, which lists it once.
	w := newStore()
	home := func(name string) string { return `C:\Program Files\WindowsApps\` + name }
	w.answers(alias, "7.5.4", home("stable"), "PowerShell", "RemoteSigned")
	w.answers(stable, "7.5.4", home("stable"), "PowerShell", "RemoteSigned")
	w.answers(lts, "7.4.12", home("lts"), "PowerShell", "RemoteSigned")
	w.answers(preview, "7.6.0-preview.5", home("preview"), "PowerShell", "RemoteSigned")
	w.answers(x86, "7.5.4", `C:\Program Files (x86)\PowerShell\7`, "PowerShell", "RemoteSigned")
	w.answers(x86Next, "7.6.0-preview.5", `C:\Program Files (x86)\PowerShell\7-preview`, "PowerShell", "RemoteSigned")
	w.answers(arm, "7.5.4", `C:\Program Files (Arm)\PowerShell\7`, "PowerShell", "RemoteSigned")
	want := []string{
		"PowerShell 7 at " + powerShell7,
		"PowerShell 7 (Store) at " + alias,
		"PowerShell 7 (Store LTS) at " + lts,
		"PowerShell 7 Preview (Store) at " + preview,
		"PowerShell 7 (Arm) at " + arm,
		"PowerShell 7 (x86) at " + x86,
		"PowerShell 7 Preview (x86) at " + x86Next,
	}
	if got := found(w); !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	// A PowerShell that does not answer, such as in the constrained language of
	// PowerShell, is listed by the alias of its package, not by the one that the
	// packages share.
	w = newStore()
	for _, program := range []string{powerShell7, lts, x86, x86Next, arm} {
		w.disk.remove(program)
	}
	for _, program := range []string{alias, stable, preview} {
		w.runner.on(program, func([]string, core.ProcessOptions) reply { return reply{code: 1} })
	}
	want = []string{"PowerShell at " + stable, "PowerShell Preview at " + preview}
	if got := found(w); !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	// Without a folder of a package, the alias is all there is.
	w = newStore()
	for _, program := range []string{powerShell7, stable, lts, preview, x86, x86Next, arm} {
		w.disk.remove(program)
	}
	w.runner.on(alias, func([]string, core.ProcessOptions) reply { return reply{code: 1} })
	want = []string{"PowerShell at " + alias}
	if got := found(w); !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// The scoop of the profile is looked in even where SCOOP names another, as
// Windows Terminal looks in it.
func TestTheScoopOfTheProfileIsLookedInToo(t *testing.T) {
	w := newWindows()
	shim := `C:\Users\me\scoop\shims\pwsh.exe`
	other := `D:\scoop\shims\pwsh.exe`
	w.disk.set(shim, "")
	w.disk.set(other, "")
	w.machine.Environment["SCOOP"] = `D:\scoop`
	w.answers(shim, "7.4.1", `C:\Users\me\scoop\apps\pwsh\current`, "PowerShell", "RemoteSigned")
	w.answers(other, "7.4.2", `D:\scoop\apps\pwsh\current`, "PowerShell", "RemoteSigned")
	found := detect(t, w.machine)
	for _, program := range []string{shim, other} {
		shellOf(t, found, "pwsh:"+strings.ToLower(program))
	}
}

func TestGitBashIsTheDefaultOfAnApplicationThatItStarted(t *testing.T) {
	w := newWindows()
	w.machine.Environment["SHELL"] = `C:\Program Files\Git\usr\bin\bash.exe`
	found := detect(t, w.machine)
	if found[0].ID != gitBashID || !found[0].Default || shellOf(t, found, pwshID).Default {
		t.Errorf("got %q", ids(found))
	}
}

func TestWithoutPowerShellCommandPromptIsTheDefault(t *testing.T) {
	w := newWindows()
	w.disk.remove(powerShell7)
	w.disk.remove(windowsPowerShell)
	found := detect(t, w.machine)
	if found[0].ID != "cmd" || !found[0].Default {
		t.Errorf("got %q", ids(found))
	}
	// Nothing at all is not an error.
	empty := shells.Machine{OS: "windows", Runner: newRunner(true), Files: newDisk(true, nil), Disk: newDisk(true, nil)}
	if found := detect(t, empty); len(found) != 0 {
		t.Errorf("got %q", ids(found))
	}
}

func TestTheShellsOfWindowsAreFoundOnTheMachineOnly(t *testing.T) {
	w := newWindows()
	w.machine.Disk = nil
	if found, err := w.machine.Detect(t.Context()); err == nil || found.Shells != nil || found.Available != nil {
		t.Errorf("the shells of Windows were looked for elsewhere: %+v %v", found, err)
	}
}

func TestGitBashReadsItsLoginFile(t *testing.T) {
	rc, profile, bashProfile := windowsHome+`\.bashrc`, windowsHome+`\.profile`, windowsHome+`\.bash_profile`
	for _, c := range []struct {
		name  string
		files map[string]string
		state shells.State
		in    string
		// login is the login file that the note of one that does not load
		// ~/.bashrc names.
		login string
	}{
		{"no login file", map[string]string{rc: bashLine + "\n"}, shells.StateActive, rc, ""},
		{
			"a login file that Git wrote", map[string]string{
				rc:          bashLine + "\n",
				bashProfile: "# generated by Git for Windows\ntest -f ~/.profile && . ~/.profile\ntest -f ~/.bashrc && . ~/.bashrc\n",
			}, shells.StateActive, rc, "",
		},
		{
			"a .profile that loads nothing", map[string]string{rc: bashLine, profile: "export PATH=$PATH:~/bin\r\n"},
			shells.StateInactive, rc, profile,
		},
		{
			"a .profile that loads nothing, before the line", map[string]string{profile: "# nothing\n"},
			shells.StateInactive, "", profile,
		},
		{
			"a login file with a commented load", map[string]string{rc: bashLine, bashProfile: "# . ~/.bashrc\n"},
			shells.StateInactive, rc, bashProfile,
		},
		{
			"a .bash_login", map[string]string{rc: bashLine, windowsHome + `\.bash_login`: `. "$HOME/.bashrc"`},
			shells.StateActive, rc, "",
		},
		{
			"a path of MSYS", map[string]string{rc: bashLine, bashProfile: "source /c/users/me/.bashrc\n"},
			shells.StateActive, rc, "",
		},
		{
			"through another file", map[string]string{
				rc: bashLine, bashProfile: "source ~/.profile\n", profile: `if [ -f "${HOME}/.bashrc" ]; then . "${HOME}/.bashrc"; fi`,
			}, shells.StateActive, rc, "",
		},
		{
			"a loop over files", map[string]string{rc: bashLine, bashProfile: "for f in ~/.{path,bashrc}; do\n  . \"$f\"\ndone\n"},
			shells.StateActive, rc, "",
		},
		{
			"the line in the login file", map[string]string{bashProfile: bashLine + "\n"},
			shells.StateActive, bashProfile, "",
		},
		{
			"the line in a file that .bashrc reads", map[string]string{rc: ". ~/.bash_aliases\n", windowsHome + `\.bash_aliases`: bashLine},
			shells.StateActive, windowsHome + `\.bash_aliases`, "",
		},
		{
			"the line for the system", map[string]string{`C:\Program Files\Git\etc\bash.bashrc`: bashLine, profile: ""},
			shells.StateActive, `C:\Program Files\Git\etc\bash.bashrc`, "",
		},
		{"a login file that cannot be read", map[string]string{rc: bashLine, bashProfile: "?"}, shells.StateActive, rc, ""},
		{"files that read each other", map[string]string{rc: ". ~/.profile", profile: ". ~/.bashrc"}, shells.StateInactive, "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newWindows()
			for name, content := range c.files {
				file := w.disk.set(name, content)
				file.unreadable = content == "?"
			}
			shell := shellOf(t, detect(t, w.machine), gitBashID)
			if shell.State != c.state || shell.ActivatedIn != c.in || shell.File != rc {
				t.Errorf("got %+v, want %s in %q", shell, c.state, c.in)
			}
			note, noted := shell.NoteOf(shells.NoteLoginFile)
			if noted != (c.login != "") || note.File != c.login || (noted && note.Command != "test -f ~/.bashrc && . ~/.bashrc") {
				t.Errorf("notes %+v, want one of %q", shell.Notes, c.login)
			}
		})
	}
}

func TestTheHomeOfGitBash(t *testing.T) {
	for _, c := range []struct {
		name string
		set  map[string]string
		want string
	}{
		{"HOME", map[string]string{"HOME": "/d/home"}, `D:\home\.bashrc`},
		{"HOME with forward slashes", map[string]string{"HOME": "D:/home"}, `D:\home\.bashrc`},
		{"HOMEDRIVE and HOMEPATH", map[string]string{"HOMEDRIVE": "H:", "HOMEPATH": `\me`}, `H:\me\.bashrc`},
		{"a HOMEPATH that is missing", map[string]string{"HOMEDRIVE": "Z:", "HOMEPATH": `\gone`}, `C:\Users\me\.bashrc`},
		{"System32", map[string]string{"HOMEDRIVE": "C:", "HOMEPATH": `\Windows\System32`}, `C:\Users\me\.bashrc`},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newWindows()
			w.disk.set(`H:\me\file`, "")
			delete(w.machine.Environment, "HOMEDRIVE")
			delete(w.machine.Environment, "HOMEPATH")
			for name, value := range c.set {
				w.machine.Environment[name] = value
			}
			if shell := shellOf(t, detect(t, w.machine), gitBashID); shell.File != c.want {
				t.Errorf("got %q, want %q", shell.File, c.want)
			}
		})
	}
}

func TestEveryGitForWindowsIsListedOnce(t *testing.T) {
	w := newWindows()
	for _, program := range []string{
		`C:\Users\me\scoop\apps\git\current\bin\bash.exe`, `D:\portable\git\bin\bash.exe`, `D:\portable\git\git-bash.exe`,
		`D:\portable\git\cmd\git.exe`, `E:\git\bin\bash.exe`,
		// Not a Git for Windows: no git-bash.exe beside it.
		`D:\msys\usr\bin\git.exe`, `D:\msys\bin\bash.exe`,
	} {
		w.disk.set(program, "")
	}
	w.registry.values[registryKey(shells.CurrentUser, `SOFTWARE\WOW6432Node\GitForWindows`, "InstallPath")] = `E:\git\`
	w.registry.values[registryKey(shells.CurrentUser, `SOFTWARE\GitForWindows`, "InstallPath")] = `c:\program files\git`
	w.registry.values[registryKey(shells.LocalMachine, `SOFTWARE\WOW6432Node\GitForWindows`, "InstallPath")] = `F:\gone`
	w.machine.Environment["Path"] += `;D:\portable\git\cmd\;D:\msys\usr\bin`
	var got []string
	for _, shell := range detect(t, w.machine) {
		if shell.Family == shells.FamilyGitBash {
			got = append(got, shell.Name+" at "+shell.Path)
		}
	}
	want := []string{
		"Git Bash at " + gitBash,
		`Git Bash at E:\git\bin\bash.exe`,
		`Git Bash (Scoop) at C:\Users\me\scoop\apps\git\current\bin\bash.exe`,
		`Git Bash at D:\portable\git\bin\bash.exe`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// clinkInfo is what `clink info` prints.
func clinkInfo(scripts string) string {
	return "version          : 1.6.21.7c9e68\r\nsession          : 4120\r\nbinaries         : C:\\Program Files (x86)\\clink\r\n" +
		"state            : C:\\Users\\me\\AppData\\Local\\clink\r\nscripts          : " + scripts + "\r\n" +
		"inputrc          : %userprofile%\r\n"
}

const (
	clinkDirectory = `C:\Program Files (x86)\clink`
	clinkExe       = clinkDirectory + `\clink_x64.exe`
	autoRun        = `"C:\Program Files (x86)\clink\clink.bat" inject --autorun`
)

// withClink installs Clink on w, which its AutoRun starts.
func withClink(w *windows, autorun string) {
	w.disk.set(clinkExe, "")
	w.disk.set(clinkDirectory+`\clink.bat`, "")
	if autorun != "" {
		w.registry.values[registryKey(shells.CurrentUser, `Software\Microsoft\Command Processor`, "AutoRun")] = autorun
	}
	w.runner.says(clinkExe, clinkInfo(`C:\Program Files (x86)\clink ; C:\Users\me\AppData\Local\clink ; D:\scripts`))
}

func TestCommandPromptActivatesThroughClink(t *testing.T) {
	script := `C:\Users\me\AppData\Local\clink\clink_vfox.lua`
	t.Run("without the script", func(t *testing.T) {
		w := newWindows()
		withClink(w, autoRun)
		shell := shellOf(t, detect(t, w.machine), "cmd")
		if shell.State != shells.StateInactive || shell.File != script || !reflect.DeepEqual(notes(shell), []shells.NoteKind{shells.NoteGlobalOnly}) {
			t.Errorf("got %+v", shell)
		}
		if shell.CanActivate() {
			t.Error("the person puts the script there")
		}
		if calls := w.runner.ran(clinkExe); len(calls) != 1 || !reflect.DeepEqual(calls[0].Arguments, []string{"info"}) {
			t.Errorf("clink ran %+v", calls)
		}
	})
	t.Run("with the script in one of the folders", func(t *testing.T) {
		w := newWindows()
		withClink(w, autoRun)
		w.disk.set(`D:\scripts\clink_vfox.lua`, "")
		shell := shellOf(t, detect(t, w.machine), "cmd")
		if shell.State != shells.StateActive || shell.ActivatedIn != `D:\scripts\clink_vfox.lua` || len(shell.Notes) != 0 {
			t.Errorf("got %+v", shell)
		}
	})
	t.Run("that cmd does not start", func(t *testing.T) {
		w := newWindows()
		withClink(w, "")
		w.disk.set(script, "")
		shell := shellOf(t, detect(t, w.machine), "cmd")
		note, ok := shell.NoteOf(shells.NoteClinkNotStarted)
		if shell.State != shells.StateInactive || !ok || note.Command != `"C:\Program Files (x86)\clink\clink.bat" autorun install` {
			t.Errorf("got %+v", shell)
		}
		w.machine.Environment["Path"] += `;C:\Program Files (x86)\clink\`
		shell = shellOf(t, detect(t, w.machine), "cmd")
		if note, _ := shell.NoteOf(shells.NoteClinkNotStarted); note.Command != "clink autorun install" {
			t.Errorf("got %+v", note)
		}
	})
	t.Run("with a profile of its own", func(t *testing.T) {
		w := newWindows()
		withClink(w, `echo hi & if exist "%ProgramFiles(x86)%\clink\clink.bat" "%ProgramFiles(x86)%\clink\clink.bat" inject --autorun --profile "D:\clink profile"`)
		w.runner.on(clinkExe, func(args []string, _ core.ProcessOptions) reply {
			if !reflect.DeepEqual(args, []string{"--profile", `D:\clink profile`, "info"}) {
				return reply{code: 1}
			}
			return reply{stdout: clinkInfo(`D:\clink profile`)}
		})
		w.disk.set(`D:\clink profile\clink_vfox.lua`, "")
		shell := shellOf(t, detect(t, w.machine), "cmd")
		if shell.State != shells.StateActive || shell.File != `D:\clink profile\clink_vfox.lua` {
			t.Errorf("got %+v", shell)
		}
	})
	t.Run("whose info fails", func(t *testing.T) {
		w := newWindows()
		withClink(w, `clink inject --profile=~\own`)
		w.machine.Environment["CLINK_PATH"] = `E:\lua; F:\lua`
		w.runner.on(clinkExe, func([]string, core.ProcessOptions) reply { return reply{code: 1} })
		w.disk.set(`F:\lua\clink_vfox.lua`, "")
		shell := shellOf(t, detect(t, w.machine), "cmd")
		if shell.State != shells.StateActive || shell.ActivatedIn != `F:\lua\clink_vfox.lua` || shell.File != `C:\Users\me\AppData\Local\own\clink_vfox.lua` {
			t.Errorf("got %+v", shell)
		}
	})
	t.Run("with CLINK_PROFILE and only clink.bat", func(t *testing.T) {
		w := newWindows()
		w.disk.set(`D:\clink\clink.bat`, "")
		w.machine.Environment["CLINK_PROFILE"] = "~"
		w.machine.Environment["Path"] += `;D:\clink`
		shell := shellOf(t, detect(t, w.machine), "cmd")
		if shell.State != shells.StateInactive || shell.File != `C:\Users\me\AppData\Local\clink_vfox.lua` {
			t.Errorf("got %+v", shell)
		}
		var ran []string
		for _, call := range w.runner.ran(commandPrompt) {
			ran = append(ran, strings.Join(call.Arguments, " "))
		}
		if !slices.Contains(ran, `/d /c call D:\clink\clink.bat info`) {
			t.Errorf("cmd ran %q", ran)
		}
	})
}

func TestNushellOnWindows(t *testing.T) {
	config := `C:\Users\me\AppData\Roaming\nushell\config.nu`
	line := `source ($nu.default-config-dir | path join "vfox.nu")`
	t.Run("without an answer", func(t *testing.T) {
		w := newWindows()
		w.runner.says(nushell, "one line\n")
		w.disk.set(config, "# vfox configuration\r\n"+line+"\r\n")
		w.disk.set(`C:\Users\me\AppData\Roaming\nushell\vfox.nu`, "")
		shell := shellOf(t, detect(t, w.machine), nushellID)
		if shell.File != config || shell.State != shells.StateActive || shell.Version != "" {
			t.Errorf("got %+v", shell)
		}
	})
	t.Run("with XDG_CONFIG_HOME", func(t *testing.T) {
		w := newWindows()
		w.runner.on(nushell, func([]string, core.ProcessOptions) reply { return reply{code: 1} })
		w.machine.Environment["XDG_CONFIG_HOME"] = `D:\config`
		if shell := shellOf(t, detect(t, w.machine), nushellID); shell.File != `D:\config\nushell\config.nu` {
			t.Errorf("got %+v", shell)
		}
	})
	t.Run("without its script", func(t *testing.T) {
		w := newWindows()
		w.disk.set(config, line+"\r\n")
		shell := shellOf(t, detect(t, w.machine), nushellID)
		note, ok := shell.NoteOf(shells.NoteScriptMissing)
		if shell.State != shells.StateInactive || !ok || note.File != `C:\Users\me\AppData\Roaming\nushell\vfox.nu` ||
			shell.ActivatedIn != config || !shell.CanActivate() {
			t.Errorf("got %+v", shell)
		}
	})
	t.Run("from its autoload folder", func(t *testing.T) {
		w := newWindows()
		autoload := `C:\Users\me\AppData\Roaming\nushell\autoload\vfox.nu`
		w.disk.set(autoload, "")
		if shell := shellOf(t, detect(t, w.machine), nushellID); shell.State != shells.StateActive || shell.ActivatedIn != autoload {
			t.Errorf("got %+v", shell)
		}
	})
	t.Run("installed more than once", func(t *testing.T) {
		w := newWindows()
		for _, program := range []string{
			`C:\Users\me\scoop\shims\nu.exe`, `C:\Users\me\scoop\apps\nu\current\nu.exe`, `C:\ProgramData\scoop\apps\nu\current\nu.exe`,
			`C:\Users\me\AppData\Local\Programs\nu\bin\nu.exe`, `C:\Users\me\.cargo\bin\nu.exe`,
		} {
			w.disk.set(program, "")
		}
		var got []string
		for _, shell := range detect(t, w.machine) {
			if shell.Family == shells.FamilyNushell {
				got = append(got, shell.Name+" at "+shell.Path)
			}
		}
		want := []string{
			"Nushell at " + nushell,
			`Nushell at C:\Users\me\AppData\Local\Programs\nu\bin\nu.exe`,
			`Nushell (Cargo) at C:\Users\me\.cargo\bin\nu.exe`,
			`Nushell (Scoop) at C:\Users\me\scoop\shims\nu.exe`,
			`Nushell (Scoop) at C:\ProgramData\scoop\apps\nu\current\nu.exe`,
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	})
}

// A caller that gave up gets no shells, whatever was found.
func TestFindingShellsEndsWithItsContext(t *testing.T) {
	w := newWindows()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if found, err := w.machine.Detect(ctx); !errors.Is(err, context.Canceled) || found.Shells != nil || found.Available != nil {
		t.Errorf("got %v %v", found, err)
	}
}
