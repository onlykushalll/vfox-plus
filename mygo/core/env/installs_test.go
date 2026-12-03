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

//go:build !windows

package env

// The script that looks for installs, run for real by the shells of this
// machine, finds what the application finds on its own machine.

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/version-fox/vfox-plus/mygo/core/installs"
	"github.com/version-fox/vfox-plus/mygo/core/profile"
)

func TestFindInstallsFindsWhatTheApplicationFindsOnItsOwnMachine(t *testing.T) {
	// The folders of tests of macOS lie behind the link /var, and the script
	// names where a link leads as it is on disk.
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"/home/me/.nvm/versions/node/v22.1.0/bin/node": "x",
		"/home/me/.nvm/versions/node/v20.0.0/bin/node": "x",
		// A program that may not be run is no program.
		"/home/me/.nvm/versions/node/v18.0.0/bin/node":             "data",
		"/home/me/my tools/zig/0.13.0/zig":                         "x",
		"/home/me/.local/share/mise/installs/node/22.2.0/bin/node": "x",
		"/home/me/.local/share/mise/installs/node/22":              "->22.2.0",
		"/home/me/a * folder/zig-1.0.0/zig":                        "x",
		"/usr/lib/jvm/java-17/bin/java":                            "x",
		"/usr/lib/jvm/java-17/release":                             "JAVA_VERSION=\"17.0.1\"\n",
		"/usr/lib/jvm/default-java":                                "->java-17",
		"/usr/share/dotnet/dotnet":                                 "x",
		"/usr/share/dotnet/shared/Microsoft.NETCore.App/8.0.1/x":   "",
		"/usr/share/dotnet/shared/Microsoft.NETCore.App/9.0.0/x":   "",
		"/usr/bin/node":                                      "x",
		"/var/lib/status":                                    "Package: nodejs\nStatus: install ok installed\nVersion: 18.19.1-1\n\nPackage: cmake\nStatus: install ok installed\nVersion: 3.0-1\n",
		"/opt/gradle/gradle-8.0/bin/gradle":                  "x",
		"/opt/gradle/gradle-8.0/lib/gradle-launcher-8.0.jar": "",
		"/opt/gradle/gradle-9.0":                             "data",
	}
	for path, content := range files {
		file := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		var err error
		switch target, link := strings.CutPrefix(content, "->"); {
		case link:
			err = os.Symlink(target, file)
		case content == "x":
			err = os.WriteFile(file, []byte("#!/bin/sh\n"), 0o755) //nolint:gosec // A program of the test.
		default:
			err = os.WriteFile(file, []byte(content), 0o600)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	name := regexp.MustCompile(`^zig-(?P<version>.+)`)
	rules := map[string][]profile.InstallRule{
		"nodejs": {
			{Source: "nvm", Path: "~/.nvm/versions/node/*", Programs: []string{"bin/node"}, Version: profile.InstallVersion{From: profile.VersionInName}},
			{Source: "mise", Path: "~/.local/share/mise/installs/node/*", Programs: []string{"bin/node"}, Version: profile.InstallVersion{From: profile.VersionInName}},
			{Source: "apt", Path: "/usr", Programs: []string{"bin/node"}, Version: profile.InstallVersion{From: profile.VersionOfPackage, Package: "nodejs"}},
		},
		"java": {{
			Source: "system", Path: "/usr/lib/jvm/*", Homes: []string{"jre", "."}, Programs: []string{"bin/javac", "bin/java"},
			Version: profile.InstallVersion{From: profile.VersionInFile, File: "release", Pattern: regexp.MustCompile(`JAVA_VERSION="(?P<version>[^"]+)"`)},
		}},
		"dotnet": {{
			Source: "system", Path: "/usr/share/dotnet", Programs: []string{"dotnet"},
			Version: profile.InstallVersion{From: profile.VersionInFileNames, File: "shared/Microsoft.NETCore.App/*", Pattern: regexp.MustCompile(`^(?P<version>[0-9.]+)$`)},
		}},
		"zig": {
			{Source: "manual", Path: "${ZIG_DIR:-~/zig}/*", Programs: []string{"zig"}, Version: profile.InstallVersion{From: profile.VersionInName}},
			{Source: "manual", Path: "~/a */zig-*", Programs: []string{"zig"}, Version: profile.InstallVersion{From: profile.VersionInName, Pattern: name}},
		},
		"gradle": {{
			Source: "manual", Path: "/opt/gradle/gradle-*", Programs: []string{"bin/gradle"},
			Version: profile.InstallVersion{From: profile.VersionInFileNames, File: "lib/gradle-launcher-*.jar", Pattern: regexp.MustCompile(`^gradle-launcher-(?P<version>[0-9.]+)\.jar`)},
		}},
		"cmake": {{Source: "apt", Path: "/usr", Programs: []string{"bin/cmake"}, Version: profile.InstallVersion{From: profile.VersionOfPackage, Package: "cmake"}}},
		// More queries than one run of the script takes.
		"many": slices.Repeat([]profile.InstallRule{{Source: "a", Path: "~/none/*", Programs: []string{"x"}}}, 3*installsBatch),
	}
	for i := range rules["many"] {
		rules["many"][i].Path = "~/none/" + strconv.Itoa(i)
	}
	machine := installs.Machine{OS: "linux", Environment: map[string]string{"HOME": "/home/me", "ZIG_DIR": "/home/me/my tools/zig"}}
	queries := installs.Queries(machine, rules)
	local := installs.Local{Machine: machine, Root: root}.Find(queries)
	// The database of dpkg has another place in the test.
	status, err := os.ReadFile(filepath.Join(root, "var/lib/status")) //nolint:gosec // The database of the test.
	if err != nil {
		t.Fatal(err)
	}
	local.Packages = installs.ReadPackages(strings.NewReader(string(status)), installs.Packages(queries))
	want := installs.Results(machine, queries, local)
	if len(want) != 9 {
		t.Fatalf("the application found %+v", want)
	}

	previous := dpkgDatabase
	dpkgDatabase = filepath.Join(root, "var/lib/status")
	defer func() { dpkgDatabase = previous }()
	// The script looks below the root, whose name a shell takes as it is.
	rooted := slices.Clone(queries)
	for i := range rooted {
		rooted[i].Pattern = root + rooted[i].Pattern
	}
	logical := func(path string) string { return strings.TrimPrefix(path, root) }
	for shell, through := range shells(t) {
		t.Run(shell, func(t *testing.T) {
			runner := &remoteRunner{transport: through, native: through.environment}
			connection := &Connection{Platform: profile.Platform{OS: "linux", Arch: "amd64"}, Runner: runner}
			found, err := FindInstalls(context.Background(), connection, through.environment, rooted)
			if err != nil {
				t.Fatal(err)
			}
			for i := range found.Hits {
				hit := &found.Hits[i]
				hit.Match, hit.Home, hit.Resolved = logical(hit.Match), logical(hit.Home), logical(hit.Resolved)
			}
			if got := installs.Results(machine, queries, found); !reflect.DeepEqual(got, want) {
				t.Errorf("the script found\n%+v\nwant\n%+v", got, want)
			}
			// Those that vfox would not see are left out.
			connection.Foreign = func(path string) bool { return strings.HasPrefix(path, root+"/usr/") }
			foreign, err := FindInstalls(context.Background(), connection, through.environment, rooted)
			if err != nil {
				t.Fatal(err)
			}
			if slices.ContainsFunc(foreign.Hits, func(hit installs.Hit) bool { return strings.HasPrefix(hit.Home, root+"/usr/") }) {
				t.Errorf("foreign: %+v", foreign.Hits)
			}
		})
	}
}

func TestFindInstallsLooksForNothingWithoutRules(t *testing.T) {
	stopped := &remoteRunner{transport: shells(t)["sh"]}
	found, err := FindInstalls(context.Background(), &Connection{Runner: stopped}, nil, nil)
	if err != nil || len(found.Hits) != 0 {
		t.Errorf("%+v %v", found, err)
	}
}

func TestParseInstallsLeavesOutWhatIsNotAHit(t *testing.T) {
	found := installs.Found{Packages: map[string]string{}}
	parseInstalls(&found, "F\teA==\nH\t1\t/a\t/a\t/a\nF\t!\nF\teA==\nN\tn\nH\t2\t/b\t/b\t/b\nN\torphan\nH\tx\t/c\t/c\t/c\nP\tp\t1\nP\tq\nnoise\n", 10, 2, nil)
	if len(found.Hits) != 1 || found.Hits[0].Query != 11 || string(found.Hits[0].Content) != "x" || !slices.Equal(found.Hits[0].Names, []string{"n"}) {
		t.Errorf("hits = %+v", found.Hits)
	}
	if !reflect.DeepEqual(found.Packages, map[string]string{"p": "1"}) {
		t.Errorf("packages = %v", found.Packages)
	}
}
