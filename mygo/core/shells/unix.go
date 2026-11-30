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

// The shells of Linux and macOS, on the machine of the application and on the
// others.

package shells

import (
	"context"
	"path"
	"regexp"
	"slices"
	"strings"
	"sync"
)

// unixShellNames are the shells of Unix that vfox activates, by the name of their
// program, with the family and the name of each.
var unixShellNames = []struct {
	program string
	family  Family
	name    string
}{
	{"bash", FamilyBash, "Bash"},
	{"zsh", FamilyZsh, "Zsh"},
	{"fish", FamilyFish, "fish"},
	{"nu", FamilyNushell, "Nushell"},
	{"pwsh", FamilyPowerShell, "PowerShell"},
}

// windowsMount is a drive of Windows as a distribution of WSL mounts it, whose
// programs are not those of the distribution.
var windowsMount = regexp.MustCompile(`^/mnt/[a-z]/`)

// program is a shell of a machine with Unix.
type program struct {
	family Family
	// path is where it was found, and resolved what that leads to.
	path, resolved string
	version        string
	// powerShell and nushell are what those two said about themselves.
	powerShell *powerShellAnswer
	nushell    *nushellAnswer
}

// familyOf is the family of the shell whose program is at path.
func familyOf(programPath string) (Family, bool) {
	name := path.Base(programPath)
	for _, shell := range unixShellNames {
		if shell.program == name {
			return shell.family, true
		}
	}
	return "", false
}

// localShells are the shells of the machine of the application with Unix, those
// that /etc/shells and PATH name, and its system.
func (m Machine) localShells(ctx context.Context) ([]Shell, System) {
	login := m.loginShell()
	programs := m.localPrograms(login)
	var asked sync.WaitGroup
	for i := range programs {
		asked.Go(func() { m.ask(ctx, &programs[i]) })
	}
	asked.Wait()
	system := System{OS: m.OS, Release: m.localRelease(), Root: m.Root}
	return m.unixShells(m.finder(newStartupFiles(m.Files, m.Disk.List)), login, programs), system
}

// localRelease is what the Linux of the machine of the application says it is,
// empty on other systems and where it cannot be read.
func (m Machine) localRelease() string {
	if m.OS != "linux" {
		return ""
	}
	for _, name := range releaseFiles {
		if content, err := m.Files.ReadFile(name, maxStartupFile); err == nil {
			return string(content)
		}
	}
	return ""
}

// loginShell is the login shell of the person: SHELL, or else the one of their
// entry in the password database.
func (m Machine) loginShell() string {
	if shell := m.variable("SHELL"); shell != "" {
		return shell
	}
	user := m.variable("USER")
	if user == "" {
		user = m.variable("LOGNAME")
	}
	if user == "" {
		return ""
	}
	content, err := m.Files.ReadFile("/etc/passwd", maxStartupFile)
	if err != nil {
		return ""
	}
	for line := range strings.Lines(string(content)) {
		// name:password:uid:gid:gecos:home:shell
		if fields := strings.Split(strings.TrimSpace(line), ":"); len(fields) >= 7 && fields[0] == user {
			return fields[6]
		}
	}
	return ""
}

// searchDirectories are the folders besides PATH that shells are looked for in,
// which desktop launchers often leave out of PATH.
func (m Machine) searchDirectories() []string {
	directories := []string{"/usr/local/bin", "/opt/homebrew/bin", "/home/linuxbrew/.linuxbrew/bin"}
	if home := m.variable("HOME"); home != "" {
		directories = append(directories,
			path.Join(home, ".linuxbrew", "bin"), path.Join(home, ".local", "bin"), path.Join(home, ".cargo", "bin"))
	}
	return append(directories, "/snap/bin", "/usr/bin", "/bin")
}

// localPrograms are the shells of the machine of the application, each file once:
// the login shell, those of PATH and of the usual folders, and those that
// /etc/shells names.
func (m Machine) localPrograms(login string) []program {
	candidates := []string{login}
	for _, directory := range append(strings.Split(m.variable("PATH"), ":"), m.searchDirectories()...) {
		if !path.IsAbs(directory) {
			continue
		}
		for _, shell := range unixShellNames {
			candidates = append(candidates, path.Join(directory, shell.program))
		}
	}
	if content, err := m.Files.ReadFile("/etc/shells", maxStartupFile); err == nil {
		for line := range strings.Lines(string(content)) {
			if line = strings.TrimSpace(line); path.IsAbs(line) {
				candidates = append(candidates, line)
			}
		}
	}
	var programs []program
	// A shell is the file that every path to it leads to. Different shells can
	// lead to one file, which runs them, as the links of Snap lead to snap.
	type file struct {
		family   Family
		resolved string
	}
	seen := map[file]bool{}
	for _, candidate := range candidates {
		family, ok := familyOf(candidate)
		if !ok || windowsMount.MatchString(candidate) || !m.Disk.Executable(candidate) {
			continue
		}
		if found := (file{family, m.Disk.Resolve(candidate)}); !seen[found] {
			seen[found] = true
			programs = append(programs, program{family: family, path: candidate, resolved: found.resolved})
		}
	}
	return programs
}

// ask asks a program for its version, and PowerShell and Nushell for where their
// files are.
func (m Machine) ask(ctx context.Context, p *program) {
	switch p.family {
	case FamilyPowerShell:
		if answer, ok := m.askPowerShell(ctx, p.path); ok {
			p.powerShell, p.version = &answer, answer.version
		}
	case FamilyNushell:
		if answer, ok := m.askNushell(ctx, p.path); ok {
			p.nushell, p.version = &answer, answer.version
		}
	default:
		if said, ok := m.said(ctx, probeTimeout, p.path, []string{"--version"}, m.Environment); ok {
			p.version = versionIn(said)
		}
	}
}

// finder looks into the startup files of the machine.
func (m Machine) finder(files *startupFiles) *finder {
	return &finder{files: files, join: m.Files.Join, windows: m.OS == "windows"}
}

// unixShells are the shells that programs are, in the order of the families, whose
// startup files f reads. login is the login shell, which is the default one.
func (m Machine) unixShells(f *finder, login string, programs []program) []Shell {
	order := []Family{FamilyBash, FamilyZsh, FamilyFish, FamilyNushell, FamilyPowerShell}
	if m.OS == "darwin" {
		order = []Family{FamilyZsh, FamilyBash, FamilyFish, FamilyNushell, FamilyPowerShell}
	}
	slices.SortStableFunc(programs, func(a, b program) int {
		return slices.Index(order, a.family) - slices.Index(order, b.family)
	})
	shells := make([]Shell, len(programs))
	for i, p := range programs {
		var name string
		for _, shell := range unixShellNames {
			if shell.family == p.family {
				name = shell.name
			}
		}
		shell := newShell(p.family, name, p.path)
		shell.ID = string(p.family) + ":" + p.path
		shell.Version = p.version
		shell.Default = p.path == login
		m.unixActivation(f, &shell, p)
		shells[i] = shell
	}
	return shells
}

// configurationHome is where the programs of Unix keep the configuration of the
// user whose home is home: XDG_CONFIG_HOME where it is a whole path, or else
// .config in the home.
func (m Machine) configurationHome(home string) string {
	if configuration := m.variable("XDG_CONFIG_HOME"); path.IsAbs(configuration) {
		return configuration
	}
	return m.Files.Join(home, ".config")
}

// unixActivation says whether vfox is activated in a shell of a machine with Unix.
func (m Machine) unixActivation(f *finder, shell *Shell, p program) {
	home := m.variable("HOME")
	if home == "" {
		return
	}
	configuration := m.configurationHome(home)
	variables := map[string]string{
		"HOME": home, "XDG_CONFIG_HOME": m.variable("XDG_CONFIG_HOME"), "ZDOTDIR": m.variable("ZDOTDIR"),
	}
	switch p.family {
	case FamilyBash:
		system := []string{"/etc/bash.bashrc", "/etc/bashrc"}
		if m.LoginShells {
			system = append(system, "/etc/profile")
		}
		// Terminals of macOS read no ~/.bashrc without a login file that loads
		// it; what the files of the system of a distribution of WSL load is not
		// followed.
		f.bash(shell, bashFiles{home: home, variables: variables, system: system, login: m.LoginShells, loads: m.OS != "darwin"})
	case FamilyZsh:
		system := []string{"/etc/zshenv", "/etc/zsh/zshenv", "/etc/zshrc", "/etc/zsh/zshrc"}
		if m.LoginShells {
			system = append(system, "/etc/zprofile", "/etc/zsh/zprofile")
		}
		f.zsh(shell, zshFiles{home: home, variables: variables, system: system, login: m.LoginShells})
	case FamilyFish:
		f.fish(shell, configuration, home, variables)
	case FamilyNushell:
		directory := m.nushellDirectory()
		config := f.join(directory, "config.nu")
		if p.nushell != nil {
			directory, config = p.nushell.directory, p.nushell.config
		}
		f.nushell(shell, directory, config)
	case FamilyPowerShell:
		if answer := p.powerShell; answer != nil {
			f.powerShell(shell, answer.profiles(), answer.policy)
			return
		}
		own := f.join(configuration, "powershell")
		installation := path.Dir(p.resolved)
		f.powerShell(shell, []string{
			f.join(own, powerShellProfile), f.join(own, allHostsProfile),
			f.join(installation, powerShellProfile), f.join(installation, allHostsProfile),
		}, "")
	}
}
