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

package shells

import (
	"context"
	"strings"
	"sync"
)

// nushellQuestion asks a Nushell, which reads no configuration, for its version,
// its folder of configuration and the path of config.nu, one to a line.
const nushellQuestion = `print (version).version; print $nu.default-config-dir; print $nu.config-path`

// nushellAnswer is what a Nushell says about itself.
type nushellAnswer struct {
	version, directory, config string
}

// askNushell asks the Nushell at program about itself.
func (m Machine) askNushell(ctx context.Context, program string) (nushellAnswer, bool) {
	said, ok := m.said(ctx, probeTimeout, program, []string{"--no-config-file", "--commands", nushellQuestion}, m.Environment)
	if !ok {
		return nushellAnswer{}, false
	}
	var lines []string
	for line := range strings.Lines(said) {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	if len(lines) != 3 || !m.absolute(lines[1]) || !m.absolute(lines[2]) {
		return nushellAnswer{}, false
	}
	return nushellAnswer{version: lines[0], directory: lines[1], config: lines[2]}, true
}

// nushellDirectory is where Nushell keeps its configuration: nushell in
// XDG_CONFIG_HOME where that is set to a whole path, or else in the usual folder
// of the system.
func (m Machine) nushellDirectory() string {
	configuration := m.variable("XDG_CONFIG_HOME")
	switch {
	case m.absolute(configuration):
		return m.join(configuration, "nushell")
	case m.OS == "windows":
		return m.join(m.places().appData, "nushell")
	case m.OS == "darwin":
		return m.join(m.variable("HOME"), "Library", "Application Support", "nushell")
	}
	return m.join(m.variable("HOME"), ".config", "nushell")
}

// nushellCandidates are where Nushell may be on Windows: PATH, the folders of its
// installers, WinGet, Cargo and Scoop.
func (m Machine) nushellCandidates(p windowsPlaces) []string {
	candidates := m.onPath(p, "nu.exe")
	for _, base := range []string{p.programFiles, m.join(p.localAppData, "Programs")} {
		for _, folder := range []string{"nu", "nushell"} {
			candidates = append(candidates, m.join(base, folder, "bin", "nu.exe"), m.join(base, folder, "nu.exe"))
		}
	}
	candidates = append(candidates,
		m.join(p.localAppData, "Microsoft", "WinGet", "Links", "nu.exe"), m.join(p.profile, ".cargo", "bin", "nu.exe"))
	for _, scoop := range p.scoops {
		// The shim runs the program of the app, which is the same installation.
		program := m.join(scoop, "shims", "nu.exe")
		if !m.Disk.File(program) {
			program = m.join(scoop, "apps", "nu", "current", "nu.exe")
		}
		candidates = append(candidates, program)
	}
	return m.installed(candidates...)
}

// windowsNushells are the Nushells of Windows.
func (m Machine) windowsNushells(ctx context.Context, f *finder, p windowsPlaces) []Shell {
	programs := m.nushellCandidates(p)
	answers := make([]nushellAnswer, len(programs))
	answered := make([]bool, len(programs))
	var asked sync.WaitGroup
	for i, program := range programs {
		asked.Go(func() { answers[i], answered[i] = m.askNushell(ctx, program) })
	}
	asked.Wait()
	shells := make([]Shell, len(programs))
	for i, program := range programs {
		shell := newShell(FamilyNushell, "Nushell", program)
		shell.ID = "nushell:" + strings.ToLower(program)
		shell.Version = answers[i].version
		directory := m.nushellDirectory()
		config := m.join(directory, "config.nu")
		if answered[i] {
			directory, config = answers[i].directory, answers[i].config
		}
		if config != "" {
			f.nushell(&shell, directory, config)
		}
		shells[i] = shell
	}
	tellApart(shells)
	return shells
}
