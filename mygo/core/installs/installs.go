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

// Package installs finds the SDKs that a machine has besides those that vfox
// installed, such as those of nvm, SDKMAN!, Homebrew or apt, in the places that
// the profiles of the plugins name (profile.InstallRule). It reads folders and
// files and runs no program: Queries turns the rules into the places of one
// machine, Find looks at them on the machine of the application (an environment
// looks with a script of its own, see env.FindInstalls), and Results reads the
// versions out of what was found (see docs/en/dev/vfox-cli-contract.md#sdks-on-the-machine).
package installs

import (
	"slices"
	"strings"

	"github.com/version-fox/vfox-plus/mygo/core/profile"
)

// Machine is the machine whose installs are looked for.
type Machine struct {
	// OS names its operating system as GOOS does.
	OS string
	// Environment holds the variables of its processes, such as HOME.
	Environment map[string]string
}

// variable is the value of name, and whether it is set; Windows takes names
// whatever their case.
func (m Machine) variable(name string) (string, bool) {
	if value, ok := m.Environment[name]; ok || m.OS != "windows" {
		return value, ok
	}
	for key, value := range m.Environment {
		if strings.EqualFold(key, name) {
			return value, true
		}
	}
	return "", false
}

// home is the home folder, with `/` between its parts, empty when unknown.
func (m Machine) home() string {
	name := "HOME"
	if m.OS == "windows" {
		name = "USERPROFILE"
	}
	value, _ := m.variable(name)
	return trimSlash(m.slashed(value))
}

// slashed is path with `/` between its parts.
func (m Machine) slashed(path string) string {
	if m.OS == "windows" {
		return strings.ReplaceAll(path, `\`, "/")
	}
	return path
}

// native is a path written with `/`, as the machine writes its paths.
func (m Machine) native(path string) string {
	if m.OS == "windows" {
		return strings.ReplaceAll(path, "/", `\`)
	}
	return path
}

// trimSlash is path without a `/` at its end, unless it is the root.
func trimSlash(path string) string {
	if trimmed := strings.TrimRight(path, "/"); trimmed != "" {
		return trimmed
	}
	return path
}

// absolute reports whether path, with `/` between its parts, is absolute on the
// machine.
func (m Machine) absolute(path string) bool {
	if m.OS == "windows" {
		return len(path) > 2 && path[1] == ':' && path[2] == '/' || strings.HasPrefix(path, "//")
	}
	return strings.HasPrefix(path, "/")
}

// Expand is the path pattern of an install rule on the machine, with `/` between
// its parts: `~` is the home folder, and `${NAME}` and `${NAME:-default}` are
// the variables. It is false for a variable that is not set and has no default,
// for a value that would name other folders than one, and for a pattern that
// does not end up absolute.
func (m Machine) Expand(pattern string) (string, bool) {
	expanded, ok := m.expand(pattern, 0)
	if !ok {
		return "", false
	}
	if expanded == "~" || strings.HasPrefix(expanded, "~/") {
		home := m.home()
		if home == "" {
			return "", false
		}
		expanded = trimSlash(home) + strings.TrimPrefix(expanded, "~")
	}
	expanded = trimSlash(expanded)
	if !m.absolute(expanded) || slices.Contains(strings.Split(expanded, "/"), "..") {
		return "", false
	}
	return expanded, true
}

func (m Machine) expand(pattern string, depth int) (string, bool) {
	var out strings.Builder
	for {
		before, after, found := strings.Cut(pattern, "${")
		out.WriteString(before)
		if !found {
			return out.String(), true
		}
		end, level := -1, 0
		for i := 0; i < len(after); i++ {
			if strings.HasPrefix(after[i:], "${") {
				level++
				i++
				continue
			}
			if after[i] == '}' {
				if level == 0 {
					end = i
					break
				}
				level--
			}
		}
		if end < 0 || depth > 4 {
			return "", false
		}
		name, fallback, hasFallback := strings.Cut(after[:end], ":-")
		value, _ := m.variable(name)
		value = trimSlash(m.slashed(value))
		switch {
		case value != "":
			// A value stands for itself: it names no further folders with `*`.
			if strings.Contains(value, "*") {
				return "", false
			}
			out.WriteString(value)
		case hasFallback:
			expanded, ok := m.expand(fallback, depth+1)
			if !ok {
				return "", false
			}
			out.WriteString(expanded)
		default:
			return "", false
		}
		pattern = after[end+1:]
	}
}

// Query is one rule of a plugin on a machine.
type Query struct {
	// Plugin is the name of the plugin that the rule is of.
	Plugin string
	// Rule is the rule.
	Rule profile.InstallRule
	// Pattern is the path of the rule on the machine, with `/` between its parts.
	Pattern string
	// Homes are the folders of a match that may be the home of an install, "."
	// for the match itself.
	Homes []string
	// Programs are the files of a home, one of which it takes to count.
	Programs []string
}

// windowsPrograms are the endings of the programs of Windows that a rule may
// name without one.
var windowsPrograms = []string{".exe", ".bat", ".cmd"}

// Queries are the rules of the plugins on the machine, by plugin name and in
// the order of each profile, without those whose paths the machine does not
// have.
func Queries(m Machine, rules map[string][]profile.InstallRule) []Query {
	var plugins []string
	for plugin := range rules {
		plugins = append(plugins, plugin)
	}
	slices.Sort(plugins)
	var queries []Query
	for _, plugin := range plugins {
		for _, rule := range rules[plugin] {
			pattern, ok := m.Expand(rule.Path)
			if !ok {
				continue
			}
			homes := rule.Homes
			if len(homes) == 0 {
				homes = []string{"."}
			}
			var programs []string
			for _, program := range rule.Programs {
				programs = append(programs, program)
				if m.OS == "windows" && !strings.Contains(program[strings.LastIndex(program, "/")+1:], ".") {
					for _, ending := range windowsPrograms {
						programs = append(programs, program+ending)
					}
				}
			}
			queries = append(queries, Query{Plugin: plugin, Rule: rule, Pattern: pattern, Homes: homes, Programs: programs})
		}
	}
	return queries
}

// Hit is a folder that a query matched, which holds a program of its rule.
type Hit struct {
	// Query is the index of the query.
	Query int
	// Match is the folder that the pattern matched, Home the home of the install
	// in it, and Resolved Home with its links followed; all with `/` between
	// their parts.
	Match, Home, Resolved string
	// Content is what the file of the version holds, for VersionInFile.
	Content []byte
	// Names are the names of the files of the version, for VersionInFileNames.
	Names []string
}

// Found is what looking at the places of the queries found.
type Found struct {
	Hits []Hit
	// Packages are the versions of the installed packages of the system that the
	// queries name, by name.
	Packages map[string]string
}

// Packages are the packages of the system whose versions the queries read.
func Packages(queries []Query) []string {
	var names []string
	for _, query := range queries {
		if query.Rule.Version.From == profile.VersionOfPackage {
			names = append(names, query.Rule.Version.Package)
		}
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// The most that looking reads of one file, names of one folder and hits of one
// query: installs are few, and their version files small.
const (
	// MaxContent is the most of a version file that is read.
	MaxContent = 64 << 10
	// MaxNames is the most names of version files of one folder that are read.
	MaxNames = 100
	// MaxHits is the most folders that one query counts.
	MaxHits = 200
)
