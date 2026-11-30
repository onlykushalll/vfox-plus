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

// The shells of Windows, found where Windows Terminal finds them. The file names
// no operating system, so that its tests run everywhere with a fake machine.

package shells

import (
	"context"
	"slices"
	"strings"
	"sync"

	"github.com/version-fox/vfox-plus/mygo/core/env"
)

// windowsPlaces are the folders of Windows where shells are installed. One that
// the environment does not name is empty.
type windowsPlaces struct {
	system, programFiles, programFilesX86 string
	// programFilesArm is the folder of the 32-bit programs of Arm, which only a
	// Windows on Arm has.
	programFilesArm                string
	localAppData, appData, profile string
	// scoops are the roots of Scoop: that of the user, that of the machine, and
	// that of the profile where SCOOP names another.
	scoops []string
	// path is the folders of PATH.
	path []string
}

// places reads the folders from the environment of the machine.
func (m Machine) places() windowsPlaces {
	first := func(values ...string) string {
		for _, value := range values {
			if value != "" {
				return value
			}
		}
		return ""
	}
	p := windowsPlaces{
		system: first(m.variable("SystemRoot"), m.variable("windir"), `C:\Windows`),
		// The 64-bit folder, also for a program that Windows tells the 32-bit one.
		programFiles:    first(m.variable("ProgramW6432"), m.variable("ProgramFiles"), `C:\Program Files`),
		programFilesX86: first(m.variable("ProgramFiles(x86)"), `C:\Program Files (x86)`),
		programFilesArm: m.variable("ProgramFiles(Arm)"),
		profile:         m.variable("USERPROFILE"),
	}
	p.localAppData = first(m.variable("LOCALAPPDATA"), m.join(p.profile, "AppData", "Local"))
	p.appData = first(m.variable("APPDATA"), m.join(p.profile, "AppData", "Roaming"))
	for _, root := range []string{
		first(m.variable("SCOOP"), m.join(p.profile, "scoop")),
		first(m.variable("SCOOP_GLOBAL"), m.join(first(m.variable("ProgramData"), `C:\ProgramData`), "scoop")),
		m.join(p.profile, "scoop"),
	} {
		if root != "" && !slices.ContainsFunc(p.scoops, func(known string) bool { return strings.EqualFold(known, root) }) {
			p.scoops = append(p.scoops, root)
		}
	}
	for _, directory := range strings.Split(m.variable("PATH"), ";") {
		if directory = strings.Trim(strings.TrimSpace(directory), `"`); directory != "" {
			p.path = append(p.path, directory)
		}
	}
	return p
}

// join joins a folder with what is in it, and is empty without the folder.
func (m Machine) join(directory string, elements ...string) string {
	if directory == "" {
		return ""
	}
	return m.Files.Join(append([]string{directory}, elements...)...)
}

// onPath are the files called name in the folders of PATH.
func (m Machine) onPath(p windowsPlaces, name string) []string {
	candidates := make([]string, len(p.path))
	for i, directory := range p.path {
		candidates[i] = m.join(directory, name)
	}
	return candidates
}

// installed are the candidates that are files, in their order, each file once,
// whatever the case of its path and the links that lead to it.
func (m Machine) installed(candidates ...string) []string {
	var found []string
	seen := map[string]bool{}
	for _, candidate := range candidates {
		if candidate == "" || !m.Disk.File(candidate) {
			continue
		}
		if key := strings.ToLower(m.Disk.Resolve(candidate)); !seen[key] {
			seen[key] = true
			found = append(found, candidate)
		}
	}
	return found
}

// windowsShells are the shells of Windows, the PowerShells first, and the
// distributions of WSL, and its system.
func (m Machine) windowsShells(ctx context.Context) ([]Shell, System) {
	p := m.places()
	f := m.finder(newStartupFiles(m.Files, m.Disk.List))
	var clink bool
	families := []func() []Shell{
		func() []Shell { return m.windowsPowerShells(ctx, f, p) },
		func() []Shell {
			var cmd []Shell
			cmd, clink = m.commandPrompts(ctx, p)
			return cmd
		},
		func() []Shell { return m.gitBashes(ctx, f, p) },
		func() []Shell { return m.windowsNushells(ctx, f, p) },
	}
	found := make([][]Shell, len(families))
	var done sync.WaitGroup
	for i, family := range families {
		done.Go(func() { found[i] = family() })
	}
	done.Wait()
	shells := slices.Concat(found...)
	m.chooseDefault(shells)
	return append(shells, m.distributions()...), System{OS: m.OS, Clink: clink}
}

// chooseDefault marks the shell to offer first: Git Bash for an application that
// Git Bash started, which sets SHELL, and the first PowerShell otherwise, as the
// activations of vfox say it (vfox.Activations).
func (m Machine) chooseDefault(shells []Shell) {
	order := []Family{FamilyPowerShell, FamilyWindowsPowerShell, FamilyCommandPrompt}
	name := strings.ToLower(m.variable("SHELL"))
	name = strings.TrimSuffix(name[strings.LastIndexAny(name, `/\`)+1:], ".exe")
	if name == "bash" {
		order = append([]Family{FamilyGitBash}, order...)
	}
	for _, family := range order {
		if i := slices.IndexFunc(shells, func(s Shell) bool { return s.Family == family }); i >= 0 {
			shells[i].Default = true
			return
		}
	}
}

// distributions are the distributions of WSL that discovery found: environments
// of their own, whose shells are found in them, and which finding shells does not
// start.
func (m Machine) distributions() []Shell {
	var shells []Shell
	for _, info := range m.Distributions {
		if info.Kind != env.KindWSL {
			continue
		}
		state := StateNotRunning
		if info.Running {
			state = StateUnknown
		}
		shells = append(shells, Shell{ID: info.ID, Family: FamilyWSL, Name: info.Name, State: state, Environment: info.ID})
	}
	return shells
}

// origin is what installed the program at path, to tell apart shells that are
// installed more than once; empty for an installer of the processor of the
// machine.
func origin(path string) string {
	lower := strings.ToLower(path)
	for _, known := range []struct{ folder, name string }{
		{`\windowsapps\` + powerShellLTSPackage + `\`, "Store LTS"}, {`\windowsapps\`, "Store"},
		{`\program files (x86)\`, "x86"}, {`\program files (arm)\`, "Arm"},
		{`\scoop\`, "Scoop"}, {`\.dotnet\tools\`, ".NET tool"}, {`\winget\`, "WinGet"}, {`\.cargo\`, "Cargo"},
	} {
		if strings.Contains(lower, strings.ToLower(known.folder)) {
			return known.name
		}
	}
	return ""
}

// tellApart adds what installed them to the names that more than one of the
// shells has.
func tellApart(shells []Shell) {
	count := map[string]int{}
	for _, shell := range shells {
		count[shell.Name]++
	}
	for i := range shells {
		if from := origin(shells[i].Path); from != "" && count[shells[i].Name] > 1 {
			shells[i].Name += " (" + from + ")"
		}
	}
}

// The packages of the Store that PowerShell comes in, by their family names. Each
// has the aliases of its programs in a folder of its own in WindowsApps, besides
// the one in WindowsApps itself that runs one of them. Windows Terminal looks for
// the stable one and the preview.
const (
	powerShellPackage        = "Microsoft.PowerShell_8wekyb3d8bbwe"
	powerShellLTSPackage     = "Microsoft.PowerShell-LTS_8wekyb3d8bbwe"
	powerShellPreviewPackage = "Microsoft.PowerShellPreview_8wekyb3d8bbwe"
)

// storeAlias is the alias of PowerShell in WindowsApps, which runs the program of
// one of its packages.
func (m Machine) storeAlias(p windowsPlaces) string {
	return m.join(p.localAppData, "Microsoft", "WindowsApps", "pwsh.exe")
}

// packageAliases are the aliases of PowerShell in the folders of its packages.
func (m Machine) packageAliases(p windowsPlaces) []string {
	var aliases []string
	for _, name := range []string{powerShellPackage, powerShellLTSPackage, powerShellPreviewPackage} {
		aliases = append(aliases, m.join(p.localAppData, "Microsoft", "WindowsApps", name, "pwsh.exe"))
	}
	return aliases
}

// powerShellInstallations are the PowerShells that an installer put into folder,
// such as `C:\Program Files\PowerShell`, each in a folder of its major version:
// the newest first, and a preview, such as 7-preview, after its release.
func (m Machine) powerShellInstallations(folder string) []string {
	if folder == "" {
		return nil
	}
	versions := m.Disk.List(folder)
	// 7 before 7-preview, and both before 6.
	slices.SortFunc(versions, func(a, b string) int {
		majorA, restA, _ := strings.Cut(a, "-")
		majorB, restB, _ := strings.Cut(b, "-")
		if len(majorA) != len(majorB) {
			return len(majorB) - len(majorA)
		}
		if order := strings.Compare(majorB, majorA); order != 0 {
			return order
		}
		return strings.Compare(restA, restB)
	})
	programs := make([]string, len(versions))
	for i, version := range versions {
		programs[i] = m.join(folder, version, "pwsh.exe")
	}
	return programs
}

// powerShellCandidates are where PowerShell 6 and newer may be, which includes
// every place that Windows Terminal looks in: the installations of Program Files,
// then PATH, the aliases of the Store, Scoop, the tools of .NET, and last the
// installations for another processor, those of the folders of Arm and of x86.
func (m Machine) powerShellCandidates(p windowsPlaces) []string {
	candidates := m.powerShellInstallations(m.join(p.programFiles, "PowerShell"))
	candidates = append(candidates, m.onPath(p, "pwsh.exe")...)
	candidates = append(candidates, m.storeAlias(p))
	candidates = append(candidates, m.packageAliases(p)...)
	for _, scoop := range p.scoops {
		candidates = append(candidates, m.join(scoop, "shims", "pwsh.exe"))
	}
	candidates = append(candidates, m.join(p.profile, ".dotnet", "tools", "pwsh.exe"))
	for _, files := range []string{p.programFilesArm, p.programFilesX86} {
		candidates = append(candidates, m.powerShellInstallations(m.join(files, "PowerShell"))...)
	}
	return m.installed(candidates...)
}

// windowsPowerShells are the PowerShells of Windows: PowerShell 6 and newer
// first, then Windows PowerShell.
func (m Machine) windowsPowerShells(ctx context.Context, f *finder, p windowsPlaces) []Shell {
	candidates := m.powerShellCandidates(p)
	own := m.installed(m.join(p.system, "System32", "WindowsPowerShell", "v1.0", "powershell.exe"))
	paths := append(slices.Clone(candidates), own...)
	answers := make([]powerShellAnswer, len(paths))
	answered := make([]bool, len(paths))
	var asked sync.WaitGroup
	for i, path := range paths {
		asked.Go(func() { answers[i], answered[i] = m.askPowerShell(ctx, path) })
	}
	asked.Wait()
	var newer, windows []Shell
	// Two programs of one installation, such as a shim and what it runs, say the
	// same folder.
	installations := map[string]bool{}
	// The alias of the Store runs a package that has an alias of its own: where it
	// does not say which one, those of the packages stand for it.
	alias := m.storeAlias(p)
	packaged := len(m.installed(m.packageAliases(p)...)) > 0
	for i, path := range paths {
		if packaged && !answered[i] && strings.EqualFold(path, alias) {
			continue
		}
		answer := answers[i]
		family, folder, name := FamilyPowerShell, "PowerShell", ""
		if i >= len(candidates) {
			family, folder, name = FamilyWindowsPowerShell, "WindowsPowerShell", "Windows PowerShell"
		}
		if answered[i] && answer.home != "" {
			key := strings.ToLower(answer.home)
			if installations[key] {
				continue
			}
			installations[key] = true
		}
		if name == "" {
			name = powerShellName(path, answer.version)
		}
		shell := newShell(family, name, path)
		shell.ID = "windows-powershell"
		if family == FamilyPowerShell {
			shell.ID = "pwsh:" + strings.ToLower(path)
		}
		shell.Version = answer.version
		if answered[i] {
			f.powerShell(&shell, answer.profiles(), answer.policy)
		} else {
			f.powerShell(&shell, m.guessedProfiles(p, folder, path), "")
		}
		if family == FamilyPowerShell {
			newer = append(newer, shell)
		} else {
			windows = append(windows, shell)
		}
	}
	tellApart(newer)
	return append(newer, windows...)
}

// powerShellName is what a PowerShell 6 or newer is called, by its version or the
// folder of its installation, such as "PowerShell 7".
func powerShellName(path, version string) string {
	major, _, _ := strings.Cut(version, ".")
	lower := strings.ToLower(path)
	if major == "" {
		if _, after, found := strings.Cut(lower, `\powershell\`); found {
			major, _, _ = strings.Cut(after, `\`)
			major, _, _ = strings.Cut(major, "-")
		}
	}
	name := "PowerShell"
	if major != "" && strings.Trim(major, "0123456789") == "" {
		name += " " + major
	}
	if strings.Contains(strings.ToLower(version), "preview") || strings.Contains(lower, "-preview") ||
		strings.Contains(lower, strings.ToLower(powerShellPreviewPackage)) {
		name += " Preview"
	}
	return name
}

// guessedProfiles are the profiles of a PowerShell that did not say them in
// time: those of the user in the folder of documents, and those of the
// installation that its program is in.
func (m Machine) guessedProfiles(p windowsPlaces, folder, program string) []string {
	documents := m.join(p.profile, "Documents")
	if m.Windows != nil {
		if known, ok := m.Windows.DocumentsFolder(); ok {
			documents = known
		}
	}
	own := m.join(documents, folder)
	installation := program[:max(strings.LastIndexAny(program, `/\`), 0)]
	return []string{
		m.join(own, powerShellProfile), m.join(own, allHostsProfile),
		m.join(installation, powerShellProfile), m.join(installation, allHostsProfile),
	}
}
