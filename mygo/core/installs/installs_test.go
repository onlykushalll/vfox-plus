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

package installs

import (
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/version-fox/vfox-plus/mygo/core/profile"
)

func TestExpand(t *testing.T) {
	linux := Machine{OS: "linux", Environment: map[string]string{
		"HOME": "/home/me/", "NVM_DIR": "/data/nvm/", "EMPTY": "", "STAR": "/a/*", "UP": "/a/../b", "REL": "here",
		"SPACE": "/my tools",
	}}
	windows := Machine{OS: "windows", Environment: map[string]string{
		"USERPROFILE": `C:\Users\me`, "AppData": `C:\Users\me\AppData\Roaming`, "ProgramFiles(x86)": `C:\Program Files (x86)`,
	}}
	for _, c := range []struct {
		machine Machine
		pattern string
		want    string
		ok      bool
	}{
		{linux, "~", "/home/me", true},
		{linux, "~/sdk/go*", "/home/me/sdk/go*", true},
		{linux, "/usr/", "/usr", true},
		{linux, "/", "/", true},
		{linux, "${NVM_DIR:-~/.nvm}/versions/node/*", "/data/nvm/versions/node/*", true},
		{linux, "${EMPTY:-~/.nvm}/versions", "/home/me/.nvm/versions", true},
		{linux, "${UNSET:-${NVM_DIR}/more}/x", "/data/nvm/more/x", true},
		{linux, "${UNSET:-${ALSO_UNSET:-/last}}", "/last", true},
		{linux, "${SPACE}/x", "/my tools/x", true},
		{linux, "${UNSET}/x", "", false},
		{linux, "${STAR}/x", "", false},
		{linux, "${UP}/x", "", false},
		{linux, "${REL}/x", "", false},
		{linux, "${NVM_DIR", "", false},
		{linux, "C:/Go", "", false},
		{Machine{OS: "linux"}, "~/x", "", false},
		{windows, "~/scoop/apps/go/*", "C:/Users/me/scoop/apps/go/*", true},
		{windows, "${APPDATA}/nvm/v*", "C:/Users/me/AppData/Roaming/nvm/v*", true},
		{windows, "${NVM_HOME:-${APPDATA}/nvm}/v*", "C:/Users/me/AppData/Roaming/nvm/v*", true},
		{windows, "${ProgramFiles(x86)}/LLVM", "C:/Program Files (x86)/LLVM", true},
		{windows, "C:/src/flutter", "C:/src/flutter", true},
		{windows, "//server/share/go", "//server/share/go", true},
		{windows, "/usr", "", false},
	} {
		got, ok := c.machine.Expand(c.pattern)
		if got != c.want || ok != c.ok {
			t.Errorf("%s: %q: got %q, %v, want %q, %v", c.machine.OS, c.pattern, got, ok, c.want, c.ok)
		}
	}
}

func TestQueriesNameTheProgramsOfWindows(t *testing.T) {
	rules := map[string][]profile.InstallRule{
		"b": {{Source: "x", Path: "~/b", Programs: []string{"bin/b"}}, {Source: "y", Path: "${NONE}/b", Programs: []string{"b"}}},
		"a": {{Source: "x", Path: "~/a", Homes: []string{"h"}, Programs: []string{"a.exe", "v1.0/a"}}},
	}
	got := Queries(Machine{OS: "windows", Environment: map[string]string{"USERPROFILE": `C:\me`}}, rules)
	if len(got) != 2 || got[0].Plugin != "a" || got[1].Plugin != "b" || !slices.Equal(got[0].Homes, []string{"h"}) ||
		!slices.Equal(got[1].Homes, []string{"."}) {
		t.Fatalf("queries = %+v", got)
	}
	if want := []string{"a.exe", "v1.0/a", "v1.0/a.exe", "v1.0/a.bat", "v1.0/a.cmd"}; !slices.Equal(got[0].Programs, want) {
		t.Errorf("programs = %q, want %q", got[0].Programs, want)
	}
	linux := Queries(Machine{OS: "linux", Environment: map[string]string{"HOME": "/me"}}, rules)
	if len(linux) != 2 || !slices.Equal(linux[1].Programs, []string{"bin/b"}) {
		t.Errorf("linux queries = %+v", linux)
	}
}

func TestMatches(t *testing.T) {
	for _, c := range []struct {
		goos, part, name string
		want             bool
	}{
		{"linux", "v*", "v1.0", true},
		{"linux", "v*", "V1.0", false},
		{"windows", "v*", "V1.0", true},
		{"linux", "*", ".hidden", false},
		{"linux", ".*", ".hidden", true},
		{"linux", "apache-maven-*", "apache-maven-3.9.9", true},
		{"linux", "lib-*.jar", "lib-1.jar", true},
		{"linux", "lib-*.jar", "lib-1.jar.sha1", false},
		{"linux", "*jdk*", "temurin-jdk-17", true},
		{"linux", "a*b*c", "abc", true},
		{"linux", "a*b*c", "acb", false},
		{"linux", "a*a", "a", false},
		{"linux", "go", "gopher", false},
	} {
		if got := matches(c.goos, c.part, c.name); got != c.want {
			t.Errorf("matches(%s, %q, %q) = %v", c.goos, c.part, c.name, got)
		}
	}
}

func TestUpstreamVersion(t *testing.T) {
	for packaged, want := range map[string]string{
		"18.19.1+dfsg-6ubuntu5":    "18.19.1",
		"1:3.28.3-1build7":         "3.28.3",
		"3.12.3-0ubuntu2":          "3.12.3",
		"2:8.3.6-0ubuntu0.24.04.3": "8.3.6",
		"1.0~rc1-1":                "1.0",
		"4.2+ds-1":                 "4.2",
		"1.2.3":                    "1.2.3",
	} {
		if got := upstreamVersion(packaged); got != want {
			t.Errorf("upstreamVersion(%q) = %q, want %q", packaged, got, want)
		}
	}
}

func TestReadPackages(t *testing.T) {
	status := "Package: nodejs\nStatus: install ok installed\nVersion: 18.1-1\nDescription: Node\n more\n\n" +
		"Package: cmake\nStatus: deinstall ok config-files\nVersion: 3.0-1\n\n" +
		"Package: other\nStatus: install ok installed\nVersion: 1\n\n" +
		"Package: golang-go\nVersion: 2:1.22~2build1\nStatus: install ok installed"
	got := ReadPackages(strings.NewReader(status), []string{"cmake", "golang-go", "nodejs"})
	if want := map[string]string{"nodejs": "18.1-1", "golang-go": "2:1.22~2build1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("packages = %v, want %v", got, want)
	}
}

func TestShared(t *testing.T) {
	for _, c := range []struct {
		machine Machine
		home    string
		want    bool
	}{
		{Machine{OS: "linux", Environment: map[string]string{"HOME": "/home/me"}}, "/usr", true},
		{Machine{OS: "linux", Environment: map[string]string{"HOME": "/home/me"}}, "/usr/local", true},
		{Machine{OS: "linux", Environment: map[string]string{"HOME": "/home/me"}}, "/home/me", true},
		{Machine{OS: "linux", Environment: map[string]string{"HOME": "/home/me"}}, "/home/me/.local", true},
		{Machine{OS: "linux", Environment: map[string]string{"HOME": "/home/me"}}, "/usr/local/go", false},
		{Machine{OS: "linux", Environment: map[string]string{"HOME": "/home/me"}}, "/usr/lib/jvm/java-17", false},
		{Machine{OS: "linux"}, "/home/linuxbrew/.linuxbrew", true},
		{Machine{OS: "darwin"}, "/opt/homebrew", true},
		{Machine{OS: "darwin"}, "/opt/homebrew/Cellar/go/1.2", false},
		{Machine{OS: "freebsd"}, "/usr", true},
		{Machine{OS: "windows"}, "C:/", true},
		{Machine{OS: "windows"}, "C:/ProgramData/chocolatey", true},
		{Machine{OS: "windows"}, "C:/msys64/ucrt64", true},
		{Machine{OS: "windows"}, "C:/Program Files/Go", false},
		{Machine{OS: "windows", Environment: map[string]string{"USERPROFILE": `C:\Users\Me`}}, "c:/users/me", true},
	} {
		if got := c.machine.Shared(c.home); got != c.want {
			t.Errorf("%s: shared(%q) = %v", c.machine.OS, c.home, got)
		}
	}
}

func TestResultsOfWindows(t *testing.T) {
	m := Machine{OS: "windows", Environment: map[string]string{"USERPROFILE": `C:\Users\me`}}
	rule := func(source string, pattern *profile.InstallVersion) profile.InstallRule {
		r := profile.InstallRule{Source: source, Version: profile.InstallVersion{From: profile.VersionInName}}
		if pattern != nil {
			r.Version = *pattern
		}
		return r
	}
	queries := []Query{
		{Plugin: "nodejs", Rule: rule("nvm-windows", nil)},
		{Plugin: "nodejs", Rule: rule("scoop", nil)},
		{Plugin: "python", Rule: rule("python-org", &profile.InstallVersion{
			From: profile.VersionInName, Pattern: regexp.MustCompile(`^Python(?P<major>[0-9])(?P<minor>[0-9]+)`),
		})},
	}
	got := Results(m, queries, Found{Hits: []Hit{
		{Query: 0, Match: "C:/nvm/v22.1.0", Home: "C:/nvm/v22.1.0", Resolved: "C:/nvm/v22.1.0"},
		// A junction of Scoop names no version; the folder that it leads to does.
		{Query: 1, Match: "C:/Users/me/scoop/apps/nodejs/current", Home: "C:/Users/me/scoop/apps/nodejs/current",
			Resolved: "C:/Users/me/scoop/apps/nodejs/23.0.0"},
		{Query: 1, Match: "C:/Users/me/scoop/apps/nodejs/23.0.0", Home: "C:/Users/me/scoop/apps/nodejs/23.0.0",
			Resolved: "C:/Users/me/scoop/apps/nodejs/23.0.0"},
		// The same folder, written otherwise, is one install.
		{Query: 0, Match: "C:/NVM/v22.1.0", Home: "C:/NVM/v22.1.0", Resolved: "C:/NVM/v22.1.0"},
		{Query: 2, Match: "C:/Users/me/AppData/Local/Programs/Python/Python312", Home: "C:/Users/me/AppData/Local/Programs/Python/Python312",
			Resolved: "C:/Users/me/AppData/Local/Programs/Python/Python312"},
		{Query: 9},
	}})
	want := []Install{
		{Plugin: "nodejs", Sources: []string{"scoop"}, Version: "23.0.0", Path: `C:\Users\me\scoop\apps\nodejs\23.0.0`,
			Resolved: `C:\Users\me\scoop\apps\nodejs\23.0.0`},
		{Plugin: "nodejs", Sources: []string{"nvm-windows"}, Version: "22.1.0", Path: `C:\nvm\v22.1.0`, Resolved: `C:\nvm\v22.1.0`},
		{Plugin: "python", Sources: []string{"python-org"}, Version: "3.12", Path: `C:\Users\me\AppData\Local\Programs\Python\Python312`,
			Resolved: `C:\Users\me\AppData\Local\Programs\Python\Python312`},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("results = %+v, want %+v", got, want)
	}
}

// Every source of the profiles of the repository has a name.
func TestEverySourceHasAName(t *testing.T) {
	for _, goos := range []string{"linux", "darwin", "windows"} {
		for plugin, rules := range repositoryRules(t, goos) {
			for _, rule := range rules {
				if _, known := sourceNames[rule.Source]; !known {
					if name, ok := SourceName(rule.Source); ok && name == rule.Source {
						t.Errorf("%s: %s has no name", plugin, rule.Source)
					}
				}
			}
		}
	}
	for _, generic := range []string{SourceSystem, SourceManual, SourceInstaller, SourcePlugin} {
		if _, ok := SourceName(generic); ok {
			t.Errorf("%s has a name of its own", generic)
		}
	}
	if name, ok := SourceName("my-tool"); !ok || name != "my-tool" {
		t.Errorf("my-tool: %q", name)
	}
}
