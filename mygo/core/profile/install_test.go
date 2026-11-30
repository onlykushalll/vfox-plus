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

package profile

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// Every plugin of the organisation says where its SDK is installed besides vfox,
// on each operating system.
func TestEveryPluginSaysWhereItsSDKIsInstalled(t *testing.T) {
	for _, platform := range []Platform{linux(), {OS: "darwin", Arch: "arm64"}, {OS: "windows", Arch: "amd64"}} {
		registry := sourceRegistry(t, platform)
		installs := registry.Installs()
		for name := range registry.Commands() {
			if len(installs[name]) == 0 {
				t.Errorf("%s: no install of %s", platform.OS, name)
			}
		}
		for name, rules := range installs {
			for _, rule := range rules {
				windows := slices.ContainsFunc(rule.Programs, func(program string) bool {
					return strings.HasSuffix(program, ".exe") || strings.HasSuffix(program, ".bat") || strings.HasSuffix(program, ".cmd")
				})
				if windows != (platform.OS == "windows") {
					t.Errorf("%s: %s: %s is a rule of the wrong platform: %q", platform.OS, name, rule.Path, rule.Programs)
				}
			}
		}
	}
}

func TestInstallRules(t *testing.T) {
	profile, d, problems := parse(t, `{"installs": [
		{"source": "nvm", "path": "${NVM_DIR:-~/.nvm}/versions/node/*", "program": "bin/node"},
		{"source": "apt", "path": "/usr", "program": ["bin/x", "bin/y"], "home": [".", "libexec"], "version": {"package": "x"}},
		{"source": "a", "path": "C:/a/*", "program": "x.exe", "version": "none"},
		{"source": "b", "path": "${ProgramFiles(x86)}/b", "program": "b.exe", "version": {"file": "release", "pattern": "^(?P<version>.+)"}},
		{"source": "c", "path": "~/c/*", "program": "c", "version": {"names": "lib/c-*.jar", "pattern": "^c-(?P<major>[0-9]+)-(?P<minor>[0-9]+)"}},
		{"source": "d", "path": "/d/*", "program": "d", "version": {"pattern": "^d-(?P<version>.+)"}},
		{"when": {"os": "windows"}, "source": "w", "path": "C:/w", "program": "w.exe"}]}`)
	if len(problems) != 0 || !d.Sections().Has(SectionInstalls) {
		t.Fatalf("problems = %q", problems)
	}
	got := profile.Installs
	if len(got) != 6 {
		t.Fatalf("installs = %+v", got)
	}
	if got[0].Source != "nvm" || got[0].Version.From != VersionInName || got[0].Version.Pattern != nil || got[0].Homes != nil {
		t.Errorf("nvm = %+v", got[0])
	}
	if !slices.Equal(got[1].Programs, []string{"bin/x", "bin/y"}) || !slices.Equal(got[1].Homes, []string{".", "libexec"}) ||
		got[1].Version.From != VersionOfPackage || got[1].Version.Package != "x" {
		t.Errorf("apt = %+v", got[1])
	}
	var from []VersionSource
	for _, rule := range got {
		from = append(from, rule.Version.From)
	}
	want := []VersionSource{VersionInName, VersionOfPackage, VersionNone, VersionInFile, VersionInFileNames, VersionInName}
	if !reflect.DeepEqual(from, want) {
		t.Errorf("sources of versions = %q", from)
	}
	if windows := d.Resolve(Platform{OS: "windows", Arch: "amd64"}).Installs; len(windows) != 7 {
		t.Errorf("windows = %+v", windows)
	}
}

func TestInstallRulesStayInTheirFolders(t *testing.T) {
	for _, rule := range []string{
		`{"path": "/a", "program": "a"}`,
		`{"source": "A b", "path": "/a", "program": "a"}`,
		`{"source": "a", "path": "relative/a", "program": "a"}`,
		`{"source": "a", "path": "/a/../b", "program": "a"}`,
		`{"source": "a", "path": "$HOME/a", "program": "a"}`,
		`{"source": "a", "path": "C:\\a", "program": "a"}`,
		`{"source": "a", "path": "/a?", "program": "a"}`,
		`{"source": "a", "path": "/a[1]", "program": "a"}`,
		`{"source": "a", "path": "/a|b", "program": "a"}`,
		"{\"source\": \"a\", \"path\": \"/a\\n\", \"program\": \"a\"}",
		`{"source": "a", "path": "/a"}`,
		`{"source": "a", "path": "/a", "program": []}`,
		`{"source": "a", "path": "/a", "program": "/bin/a"}`,
		`{"source": "a", "path": "/a", "program": "../a"}`,
		`{"source": "a", "path": "/a", "program": "~/a"}`,
		`{"source": "a", "path": "/a", "program": "${X}"}`,
		`{"source": "a", "path": "/a", "program": "bin/*"}`,
		`{"source": "a", "path": "/a", "program": "C:/a"}`,
		`{"source": "a", "path": "/a", "program": "a", "home": "../b"}`,
		`{"source": "a", "path": "/a", "program": "a", "home": "b|c"}`,
		`{"source": "a", "path": "/a", "program": "a", "version": "file"}`,
		`{"source": "a", "path": "/a", "program": "a", "version": {"file": "v"}}`,
		`{"source": "a", "path": "/a", "program": "a", "version": {"names": "v-*"}}`,
		`{"source": "a", "path": "/a", "program": "a", "version": {"file": "v", "package": "a", "pattern": "(?P<version>.)"}}`,
		`{"source": "a", "path": "/a", "program": "a", "version": {"file": "../v", "pattern": "(?P<version>.)"}}`,
		`{"source": "a", "path": "/a", "program": "a", "version": {"package": "a b"}}`,
		`{"source": "a", "path": "/a", "program": "a", "version": {"pattern": "[0-9]+"}}`,
		`{"source": "a", "path": "/a", "program": "a", "version": {"pattern": "("}}`,
	} {
		profile, d, problems := parse(t, `{"installs": [`+rule+`]}`)
		if len(profile.Installs) != 0 || d.Sections().Has(SectionInstalls) || len(problems) == 0 {
			t.Errorf("%s: installs = %+v, problems = %q", rule, profile.Installs, problems)
		}
	}
}

func TestTheRegistryGivesTheInstallsOfEverySource(t *testing.T) {
	document := func(content string) Document {
		d, _, err := ParseDocument([]byte(content))
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	registry := NewRegistry(linux(), map[string]Document{
		"a": document(`{"plugin": "a", "installs": [{"source": "a", "path": "/a", "program": "a"}]}`),
		"b": document(`{"plugin": "b", "guide": "no installs"}`),
	})
	registry.SetUser(map[string]Document{"c": document(`{"plugin": "c", "installs": [{"source": "c", "path": "/c", "program": "c"}]}`)})
	got := registry.Installs()
	if len(got) != 2 || got["a"][0].Path != "/a" || got["c"][0].Path != "/c" {
		t.Errorf("installs = %+v", got)
	}
	var none *Registry
	if none.Installs() != nil {
		t.Error("a nil registry names nothing")
	}
}

func TestLintFindsAnInstallListedTwice(t *testing.T) {
	got := lintStrings(`{"installs": [{"source": "a", "path": "/a", "program": "a"}, {"source": "b", "path": "/a", "program": "a"},
		{"source": "c", "path": "/a", "program": "a", "version": {"file": "v", "pattern": "(?P<version>.)"}}]}`, LintOptions{})
	if !slices.Equal(got, []string{`error: installs: "/a a" is listed twice for one platform`}) {
		t.Errorf("problems = %q", got)
	}
}
