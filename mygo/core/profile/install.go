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

// Where the SDK of a plugin is installed besides vfox, such as by a version
// manager or by the package manager of the system (see
// docs/en/dev/profiles.md#installs). The application reads folders and files
// there; it runs nothing.

package profile

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// InstallRule says where installs of an SDK are, and how their version shows.
type InstallRule struct {
	// Source is what installs there, such as `nvm` or `apt`.
	Source string
	// Path names the folders that may hold an install, with `/` between its
	// parts: it starts with `~`, `/`, a drive of Windows or a variable,
	// `${NAME}` or `${NAME:-default}`, and a part may hold `*`.
	Path string
	// Homes are folders of an install that may be its home, relative to it; the
	// first that holds a program is. Without one, the folder itself is.
	Homes []string
	// Programs are files of the home of an install, relative to it, one of which
	// it takes to count.
	Programs []string
	// Version says where the version of an install shows.
	Version InstallVersion
}

// VersionSource is where the version of an install shows.
type VersionSource string

// The sources.
const (
	// VersionInName: the name of the folder that the path matched says it.
	VersionInName VersionSource = "name"
	// VersionInFile: the content of a file of the home says it.
	VersionInFile VersionSource = "file"
	// VersionInFileNames: the names of files of the home say it.
	VersionInFileNames VersionSource = "names"
	// VersionOfPackage: the database of the package manager of the system says
	// it.
	VersionOfPackage VersionSource = "package"
	// VersionNone: nothing says it without running a program.
	VersionNone VersionSource = "none"
)

// InstallVersion is how the version of an install is read.
type InstallVersion struct {
	From VersionSource
	// File is the file or the files of the home, relative to it, whose parts may
	// hold `*`, for VersionInFile and VersionInFileNames.
	File string
	// Package is the name of the package, for VersionOfPackage.
	Package string
	// Pattern takes the version out of the name, the content or the file names:
	// its group `version`, or its groups `major`, `minor` and `patch`, joined
	// with dots. Without it, a name is the version.
	Pattern *regexp.Regexp
}

// The sizes of the parts of an install rule.
const (
	maxInstalls    = 100
	maxPathPattern = 512
	maxRelative    = 256
	maxHomes       = 8
	maxPrograms    = 8
)

var (
	// The names of sources and of packages, whose longest are the limits of
	// their fields: a count in a pattern, as {0,127}, compiles into that many
	// copies of its class, which stay in memory.
	sourcePattern  = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	packagePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9+.-]*$`)
	// pathStart is how an install path begins: an absolute path, one of the home
	// folder or one that a variable gives.
	pathStart = regexp.MustCompile(`^(/|~/|[A-Za-z]:/|\$\{[A-Za-z_][A-Za-z0-9_]*(\(x86\))?[}:])`)
)

func (p *parser) install(path string, raw json.RawMessage) (conditional[InstallRule], bool) {
	var none conditional[InstallRule]
	object, ok := p.object(path, raw, "when", "source", "path", "home", "program", "version")
	if !ok {
		return none, false
	}
	when, ok := p.condition(path, object)
	if !ok {
		return none, false
	}
	rule := InstallRule{Source: p.stringField(path, object, "source", 32), Path: p.stringField(path, object, "path", maxPathPattern)}
	if !sourcePattern.MatchString(rule.Source) {
		p.errorf(field(path, "source"), "is not the name of a source, such as nvm")
		return none, false
	}
	if !pathStart.MatchString(rule.Path) || !validPath(rule.Path, true) {
		p.errorf(field(path, "path"), "is not an absolute path, one of the home folder or one of a variable, written with `/`")
		return none, false
	}
	if raw, ok := object["home"]; ok {
		if rule.Homes, ok = p.relativePaths(field(path, "home"), raw, maxHomes, false); !ok {
			return none, false
		}
	}
	raw, ok = object["program"]
	if !ok {
		p.errorf(field(path, "program"), "is missing")
		return none, false
	}
	if rule.Programs, ok = p.relativePaths(field(path, "program"), raw, maxPrograms, false); !ok {
		return none, false
	}
	if len(rule.Programs) == 0 {
		p.errorf(field(path, "program"), "names no file")
		return none, false
	}
	rule.Version = InstallVersion{From: VersionInName}
	if raw, ok := object["version"]; ok {
		if rule.Version, ok = p.installVersion(field(path, "version"), raw); !ok {
			return none, false
		}
	}
	return conditional[InstallRule]{when: when, value: rule}, true
}

func (p *parser) installVersion(path string, raw json.RawMessage) (InstallVersion, bool) {
	var word string
	if json.Unmarshal(raw, &word) == nil {
		switch VersionSource(word) {
		case VersionInName, VersionNone:
			return InstallVersion{From: VersionSource(word)}, true
		}
		p.errorf(path, `is "name", "none" or an object`)
		return InstallVersion{}, false
	}
	object, ok := p.object(path, raw, "file", "names", "package", "pattern")
	if !ok {
		return InstallVersion{}, false
	}
	version := InstallVersion{From: VersionInName}
	kinds := 0
	for _, kind := range []struct {
		field string
		from  VersionSource
	}{{"file", VersionInFile}, {"names", VersionInFileNames}, {"package", VersionOfPackage}} {
		if _, ok := object[kind.field]; ok {
			version.From = kind.from
			kinds++
		}
	}
	if kinds > 1 {
		p.errorf(path, "names more than one of file, names and package")
		return InstallVersion{}, false
	}
	switch version.From {
	case VersionInFile, VersionInFileNames:
		name := p.stringField(path, object, string(version.From), maxRelative)
		if !validRelative(name, true) {
			p.errorf(field(path, string(version.From)), "is not a path in the folder of the install")
			return InstallVersion{}, false
		}
		version.File = name
	case VersionOfPackage:
		if version.Package = p.stringField(path, object, "package", 128); !packagePattern.MatchString(version.Package) {
			p.errorf(field(path, "package"), "is not the name of a package")
			return InstallVersion{}, false
		}
	}
	if raw, ok := object["pattern"]; ok {
		var pattern string
		if err := json.Unmarshal(raw, &pattern); err != nil {
			p.errorf(field(path, "pattern"), "is not a string")
			return InstallVersion{}, false
		}
		compiled, ok := p.compile(field(path, "pattern"), pattern)
		if !ok {
			return InstallVersion{}, false
		}
		if compiled.SubexpIndex("version") < 0 && compiled.SubexpIndex("major") < 0 {
			p.errorf(field(path, "pattern"), "has no group named version or major")
			return InstallVersion{}, false
		}
		version.Pattern = compiled
	}
	if version.Pattern == nil && (version.From == VersionInFile || version.From == VersionInFileNames) {
		p.errorf(path, "needs a pattern")
		return InstallVersion{}, false
	}
	return version, true
}

// relativePaths reads one path of a folder of an install, or a list of them.
func (p *parser) relativePaths(path string, raw json.RawMessage, limit int, glob bool) ([]string, bool) {
	values, ok := p.stringList(path, raw, limit, maxRelative)
	if !ok {
		return nil, false
	}
	if slices.ContainsFunc(values, func(value string) bool { return !validRelative(value, glob) }) {
		p.errorf(path, "is not a path in the folder of the install")
		return nil, false
	}
	return values, true
}

// validRelative reports whether value is a path in a folder, such as
// `bin/node`.
func validRelative(value string, glob bool) bool {
	return value != "" && !strings.HasPrefix(value, "/") && !strings.HasPrefix(value, "~") && !strings.Contains(value, "$") &&
		!strings.Contains(value, ":") && validPath(value, glob)
}

// validPath reports whether the parts of value are those of a path that stays
// where it starts: none is `..`, and none holds a character that a shell or
// Windows reads otherwise, besides `*` where glob allows it.
func validPath(value string, glob bool) bool {
	if len(value) > maxPathPattern || strings.ContainsFunc(value, unicode.IsControl) || strings.ContainsAny(value, `\?[]|`) ||
		!glob && strings.Contains(value, "*") {
		return false
	}
	return !slices.Contains(strings.Split(value, "/"), "..")
}
