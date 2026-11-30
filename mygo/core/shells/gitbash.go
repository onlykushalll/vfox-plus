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

// Git Bash, the Bash of Git for Windows. The bash.exe of System32, which starts
// WSL, is not it, so PATH is not searched for bash.

package shells

import (
	"context"
	"strings"
	"sync"
)

// gitRegistry are the keys whose InstallPath names where Git for Windows is.
var gitRegistry = []struct {
	hive Hive
	path string
}{
	{LocalMachine, `SOFTWARE\GitForWindows`},
	{CurrentUser, `SOFTWARE\GitForWindows`},
	{LocalMachine, `SOFTWARE\WOW6432Node\GitForWindows`},
	{CurrentUser, `SOFTWARE\WOW6432Node\GitForWindows`},
}

// minttyVersion is the vfox whose commands ask nothing in the terminal of Git
// Bash, which a later release changes.
const minttyVersion = "1.1.0"

// gitRoots are the folders of the installations of Git for Windows, those that
// have its Bash, each once.
func (m Machine) gitRoots(p windowsPlaces) []string {
	var roots []string
	if m.Windows != nil {
		for _, key := range gitRegistry {
			if root, ok := m.Windows.RegistryString(key.hive, key.path, "InstallPath"); ok {
				roots = append(roots, root)
			}
		}
	}
	roots = append(roots, m.join(p.programFiles, "Git"), m.join(p.programFilesX86, "Git"), m.join(p.localAppData, "Programs", "Git"))
	for _, scoop := range p.scoops {
		roots = append(roots, m.join(scoop, "apps", "git", "current"))
	}
	// A portable Git whose folder of commands, cmd or bin, is on PATH.
	for _, directory := range p.path {
		if i := strings.LastIndexAny(strings.TrimSuffix(directory, `\`), `/\`); i > 0 && m.Disk.File(m.join(directory, "git.exe")) {
			if root := directory[:i]; m.Disk.File(m.join(root, "git-bash.exe")) {
				roots = append(roots, root)
			}
		}
	}
	var found []string
	seen := map[string]bool{}
	for _, root := range roots {
		root = strings.TrimSuffix(root, `\`)
		bash := m.join(root, "bin", "bash.exe")
		if bash == "" || !m.Disk.File(bash) {
			continue
		}
		if key := strings.ToLower(m.Disk.Resolve(bash)); !seen[key] {
			seen[key] = true
			found = append(found, root)
		}
	}
	return found
}

// gitHome is the home of Git Bash, where its startup files are, as the launcher
// of Git for Windows works it out: HOME, else HOMEDRIVE and HOMEPATH where they
// name a folder other than System32, else the profile of the user.
func (m Machine) gitHome(p windowsPlaces) string {
	if home := m.variable("HOME"); home != "" {
		return home
	}
	if path := m.variable("HOMEPATH"); path != "" {
		home := m.variable("HOMEDRIVE") + path
		if !strings.EqualFold(strings.TrimSuffix(home, `\`), m.join(p.system, "System32")) && m.Files.IsDir(home) {
			return home
		}
	}
	return p.profile
}

// gitBashes are the Git Bashes of Windows.
func (m Machine) gitBashes(ctx context.Context, f *finder, p windowsPlaces) []Shell {
	roots := m.gitRoots(p)
	versions := make([]string, len(roots))
	var asked sync.WaitGroup
	for i, root := range roots {
		asked.Go(func() {
			if said, ok := m.said(ctx, probeTimeout, m.join(root, "bin", "bash.exe"), []string{"--version"}, m.Environment); ok {
				versions[i] = versionIn(said)
			}
		})
	}
	asked.Wait()
	home := m.gitHome(p)
	shells := make([]Shell, len(roots))
	for i, root := range roots {
		shell := newShell(FamilyGitBash, "Git Bash", m.join(root, "bin", "bash.exe"))
		shell.ID = "git-bash:" + strings.ToLower(root)
		shell.Version = versions[i]
		shell.Notes = []Note{{Kind: NoteMintty, Value: minttyVersion}}
		if home != "" {
			variables := map[string]string{
				"HOME": f.resolve(home, home), "USERPROFILE": p.profile, "XDG_CONFIG_HOME": m.variable("XDG_CONFIG_HOME"),
			}
			// Terminals start Git Bash as a login shell, and Git for Windows
			// makes a ~/.bash_profile that loads ~/.bashrc where there is no
			// login file.
			f.bash(&shell, bashFiles{
				home: variables["HOME"], variables: variables, login: true, loads: true,
				system: []string{m.join(root, "etc", "bash.bashrc"), m.join(root, "etc", "profile")},
			})
		}
		shells[i] = shell
	}
	tellApart(shells)
	return shells
}
