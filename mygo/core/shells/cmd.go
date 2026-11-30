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

// cmd.exe, which takes part of vfox through Clink (https://chrisant996.github.io/clink/)
// and the script of vfox for it.

package shells

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"sync"
)

// clinkScript is the script of vfox for Clink, which is not part of vfox: see the
// activation of clink in package vfox.
const clinkScript = "clink_vfox.lua"

// commandProcessor is the key whose AutoRun values cmd runs as it starts.
const commandProcessor = `Software\Microsoft\Command Processor`

// clinkInstall is a Clink that cmd may use.
type clinkInstall struct {
	// directory holds its programs, empty when there is none.
	directory string
	// autorun reports that the AutoRun of cmd starts it with new windows, with
	// the profile folder that it names.
	autorun bool
	profile string
	// scripts are the folders whose Lua scripts it loads.
	scripts []string
}

// commandPrompts is the Command Prompt of Windows, and whether Clink is installed
// for it.
func (m Machine) commandPrompts(ctx context.Context, p windowsPlaces) ([]Shell, bool) {
	found := m.installed(m.join(p.system, "System32", "cmd.exe"), m.variable("ComSpec"))
	if len(found) == 0 {
		return nil, false
	}
	cmd := found[0]
	var version string
	var clink clinkInstall
	var done sync.WaitGroup
	// Without its AutoRun, which /d leaves out.
	done.Go(func() {
		if said, ok := m.said(ctx, probeTimeout, cmd, []string{"/d", "/c", "ver"}, m.Environment); ok {
			version = versionIn(strings.TrimSpace(said))
		}
	})
	done.Go(func() { clink = m.findClink(ctx, p, cmd) })
	done.Wait()
	shell := newShell(FamilyCommandPrompt, "Command Prompt", cmd)
	shell.ID = "cmd"
	shell.Version = version
	m.clinkActivation(&shell, p, clink)
	return []Shell{shell}, clink.directory != ""
}

// clinkActivation says whether vfox is activated in cmd through clink. Without
// Clink, the global versions of vfox reach cmd all the same, as `vfox use
// --global` writes them to the PATH of the user.
func (m Machine) clinkActivation(shell *Shell, p windowsPlaces, clink clinkInstall) {
	profile := m.clinkProfile(p, clink)
	// The script goes into the profile folder, which the user may write.
	destination := profile
	if len(clink.scripts) > 0 && !slices.ContainsFunc(clink.scripts, func(d string) bool { return strings.EqualFold(d, profile) }) {
		destination = clink.scripts[0]
	}
	shell.File = m.join(destination, clinkScript)
	if clink.directory == "" {
		shell.State = StateNotNeeded
		shell.Notes = []Note{{Kind: NoteGlobalOnly}}
		return
	}
	for _, directory := range append(slices.Clone(clink.scripts), destination) {
		if script := m.join(directory, clinkScript); script != "" && m.Disk.File(script) {
			shell.ActivatedIn = script
			break
		}
	}
	if !clink.autorun {
		shell.Notes = append(shell.Notes, Note{Kind: NoteClinkNotStarted, Command: m.autorunCommand(p, clink)})
	}
	shell.State = StateActive
	if shell.ActivatedIn == "" || shell.Blocked() {
		shell.State = StateInactive
		shell.Notes = append(shell.Notes, Note{Kind: NoteGlobalOnly})
	}
}

// autorunCommand is the command that makes new windows of cmd start clink.
func (m Machine) autorunCommand(p windowsPlaces, clink clinkInstall) string {
	if slices.ContainsFunc(p.path, func(d string) bool { return strings.EqualFold(strings.TrimSuffix(d, `\`), clink.directory) }) {
		return "clink autorun install"
	}
	return `"` + m.join(clink.directory, "clink.bat") + `" autorun install`
}

// findClink finds the Clink that the AutoRun of cmd starts, or else one that is
// installed, and the folders whose scripts it loads.
func (m Machine) findClink(ctx context.Context, p windowsPlaces, cmd string) clinkInstall {
	var clink clinkInstall
	var started string
	// cmd runs the AutoRun of the machine before that of the user, and the Clink
	// that is injected first stays.
	for _, hive := range []Hive{LocalMachine, CurrentUser} {
		if m.Windows == nil {
			break
		}
		value, ok := m.Windows.RegistryString(hive, commandProcessor, "AutoRun")
		if !ok {
			continue
		}
		directory, profile, found := m.autorunClink(value)
		if !found {
			continue
		}
		clink.autorun = true
		if started == "" {
			started = directory
		}
		if clink.profile == "" {
			clink.profile = profile
		}
	}
	candidates := append([]string{started}, p.path...)
	candidates = append(candidates, m.join(p.programFilesX86, "clink"), m.join(p.programFiles, "clink"), m.join(p.localAppData, "clink"))
	for _, scoop := range p.scoops {
		candidates = append(candidates, m.join(scoop, "apps", "clink", "current"))
	}
	for _, directory := range candidates {
		if m.clinkProgram(directory) != "" {
			clink.directory = strings.TrimSuffix(directory, `\`)
			clink.scripts = m.clinkScripts(ctx, p, clink, cmd)
			break
		}
	}
	return clink
}

// clinkProgram is the program of Clink in directory for the processor of the
// machine, or one that there is, or empty.
func (m Machine) clinkProgram(directory string) string {
	processor := "x64"
	switch strings.ToUpper(m.variable("PROCESSOR_ARCHITECTURE")) {
	case "ARM64":
		processor = "arm64"
	case "X86":
		processor = "x86"
	}
	for _, name := range []string{"clink_" + processor + ".exe", "clink_x64.exe", "clink_arm64.exe", "clink_x86.exe", "clink.exe", "clink.bat"} {
		if program := m.join(directory, name); program != "" && m.Disk.File(program) {
			return program
		}
	}
	return ""
}

// clinkScripts are the folders whose scripts clink loads, as `clink info` says
// them, or else the usual ones: its own, its profile folder and CLINK_PATH.
func (m Machine) clinkScripts(ctx context.Context, p windowsPlaces, clink clinkInstall, cmd string) []string {
	program := m.clinkProgram(clink.directory)
	args := []string{"info"}
	if clink.profile != "" {
		args = []string{"--profile", clink.profile, "info"}
	}
	if strings.HasSuffix(strings.ToLower(program), ".bat") {
		// `call` keeps cmd from taking the quotes of a path with parentheses.
		args = append([]string{"/d", "/c", "call", program}, args...)
		program = cmd
	}
	if said, ok := m.said(ctx, probeTimeout, program, args, m.Environment); ok {
		if scripts := parseClinkInfo(said); len(scripts) > 0 {
			return scripts
		}
	}
	scripts := []string{m.clinkProfile(p, clink), clink.directory}
	for _, directory := range strings.Split(m.variable("CLINK_PATH"), ";") {
		if directory = strings.TrimSpace(directory); directory != "" {
			scripts = append(scripts, directory)
		}
	}
	return slices.DeleteFunc(scripts, func(d string) bool { return d == "" })
}

// clinkProfile is the profile folder of Clink: the one that the AutoRun names,
// else CLINK_PROFILE, else clink in the local application data.
func (m Machine) clinkProfile(p windowsPlaces, clink clinkInstall) string {
	profile := clink.profile
	if profile == "" {
		profile = m.variable("CLINK_PROFILE")
	}
	switch {
	case profile == "":
		return m.join(p.localAppData, "clink")
	// Clink takes ~ for the local application data.
	case profile == "~":
		return p.localAppData
	case strings.HasPrefix(profile, `~\`), strings.HasPrefix(profile, "~/"):
		return m.join(p.localAppData, profile[2:])
	}
	return profile
}

// parseClinkInfo reads the folders of the line `scripts : A ; B` of `clink info`.
func parseClinkInfo(output string) []string {
	for line := range strings.Lines(output) {
		name, value, found := strings.Cut(line, ":")
		if !found || strings.TrimSpace(name) != "scripts" {
			continue
		}
		var scripts []string
		for _, directory := range strings.Split(value, ";") {
			if directory = strings.TrimSpace(directory); directory != "" {
				scripts = append(scripts, directory)
			}
		}
		return scripts
	}
	return nil
}

// clinkWord is the program of Clink as a command of the AutoRun names it.
var clinkWord = regexp.MustCompile(`(?i)(?:^|\\|/)clink(?:_x64|_x86|_arm64)?(?:\.exe|\.bat)?$`)

// autorunClink looks in a value of AutoRun, commands that `&` separates, for one
// that injects Clink, such as `"C:\Program Files (x86)\clink\clink.bat" inject
// --autorun`, and returns the folder of its program, empty for one of PATH, and
// the profile folder that it names.
func (m Machine) autorunClink(value string) (directory, profile string, found bool) {
	for _, command := range strings.Split(value, "&") {
		words := commandWords(m.expandPercent(command))
		injects := slices.IndexFunc(words, func(w string) bool { return strings.EqualFold(w, "inject") })
		if injects < 0 {
			continue
		}
		program := -1
		for i := range injects {
			if clinkWord.MatchString(words[i]) {
				program = i
			}
		}
		if program < 0 {
			continue
		}
		for i, word := range words[program+1:] {
			if name, argument, joined := strings.Cut(word, "="); strings.EqualFold(name, "--profile") {
				switch {
				case joined:
					profile = argument
				case program+i+2 < len(words):
					profile = words[program+i+2]
				}
			}
		}
		directory = words[program][:max(strings.LastIndexAny(words[program], `\/`), 0)]
		return directory, profile, true
	}
	return "", "", false
}

// commandWords splits a command of cmd into its words, without the quotes around
// them.
func commandWords(command string) []string {
	var words []string
	var word strings.Builder
	quoted, started := false, false
	for _, r := range command {
		switch {
		case r == '"':
			quoted, started = !quoted, true
		case !quoted && (r == ' ' || r == '\t' || r == '\r' || r == '\n'):
			if started {
				words = append(words, word.String())
				word.Reset()
				started = false
			}
		default:
			word.WriteRune(r)
			started = true
		}
	}
	if started {
		words = append(words, word.String())
	}
	return words
}

// percentVariable is a variable as cmd writes it.
var percentVariable = regexp.MustCompile(`%([^%]+)%`)

// expandPercent writes out the variables of value that the environment has.
func (m Machine) expandPercent(value string) string {
	return percentVariable.ReplaceAllStringFunc(value, func(match string) string {
		if found := m.variable(match[1 : len(match)-1]); found != "" {
			return found
		}
		return match
	})
}
