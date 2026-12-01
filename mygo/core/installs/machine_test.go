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
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/version-fox/vfox-plus/mygo/core/profile"
)

// machineFiles writes the files of a machine below root: a value starting with
// `->` is a link to the path after it, `x` a program, and any other value the
// content of a file.
func machineFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for _, path := range slices.Sorted(func(yield func(string) bool) {
		for path := range files {
			if !yield(path) {
				return
			}
		}
	}) {
		content := files[path]
		file := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(file), 0o750); err != nil {
			t.Fatal(err)
		}
		var err error
		switch target, link := strings.CutPrefix(content, "->"); {
		case link:
			err = os.Symlink(target, file)
		case content == "x":
			err = os.WriteFile(file, []byte("#!/bin/sh\n"), 0o750) //nolint:gosec // A program of the test.
		default:
			err = os.WriteFile(file, []byte(content), 0o600)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
}

// repositoryRules are the install rules of the profiles of the repository for
// goos.
func repositoryRules(t *testing.T, goos string) map[string][]profile.InstallRule {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "shared", "profile", "plugins", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no profiles: %v", err)
	}
	documents := map[string]profile.Document{}
	for _, file := range files {
		content, err := os.ReadFile(file) //nolint:gosec // A profile of the repository.
		if err != nil {
			t.Fatal(err)
		}
		d, _, err := profile.ParseDocument(content)
		if err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		documents[strings.TrimSuffix(filepath.Base(file), ".json")] = d
	}
	return profile.NewRegistry(profile.Platform{OS: goos, Arch: "amd64"}, documents).Installs()
}

// lines are the installs, one to a line.
func lines(installs []Install) []string {
	var result []string
	for _, install := range installs {
		line := fmt.Sprintf("%s %s %s %s", install.Plugin, strings.Join(install.Sources, "+"), install.Version, install.Path)
		if install.Resolved != install.Path {
			line += " -> " + install.Resolved
		}
		if install.Shared {
			line += " shared"
		}
		result = append(result, line)
	}
	return result
}

// find looks for the installs of the profiles of the repository on a machine of
// goos with files, whose user is tester. The paths of a machine of Windows are
// those of its drive C.
func find(t *testing.T, goos string, files map[string]string, environment map[string]string) []string {
	t.Helper()
	root := t.TempDir()
	machineFiles(t, root, files)
	if environment == nil {
		environment = map[string]string{}
	}
	if goos == "windows" {
		for name, value := range map[string]string{
			"USERPROFILE": `C:\Users\tester`, "APPDATA": `C:\Users\tester\AppData\Roaming`,
			"LOCALAPPDATA": `C:\Users\tester\AppData\Local`, "ProgramFiles": `C:\Program Files`,
		} {
			environment[name] = value
		}
	} else {
		environment["HOME"] = "/home/tester"
	}
	m := Machine{OS: goos, Environment: environment}
	queries := Queries(m, repositoryRules(t, goos))
	return lines(Results(m, queries, Local{Machine: m, Root: root}.Find(queries)))
}

func expect(t *testing.T, got, want []string) {
	t.Helper()
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		var missing, more []string
		for _, line := range want {
			if !slices.Contains(got, line) {
				missing = append(missing, line)
			}
		}
		for _, line := range got {
			if !slices.Contains(want, line) {
				more = append(more, line)
			}
		}
		t.Errorf("missing:\n  %s\nnot expected:\n  %s", strings.Join(missing, "\n  "), strings.Join(more, "\n  "))
	}
}

func TestTheProfilesFindTheSDKsOfWindows(t *testing.T) {
	const h = "/Users/tester"
	files := map[string]string{
		h + "/AppData/Roaming/nvm/v22.12.0/node.exe":                            "x",
		h + "/AppData/Roaming/fnm/node-versions/v20.18.1/installation/node.exe": "x",
		h + "/AppData/Local/Volta/tools/image/node/18.20.5/node.exe":            "x",
		h + "/scoop/apps/nodejs-lts/22.11.0/node.exe":                           "x",
		"/Program Files/nodejs/node.exe":                                        "x",
		"/Program Files/Eclipse Adoptium/jdk-17.0.13.11-hotspot/bin/java.exe":   "x",
		"/Program Files/Eclipse Adoptium/jdk-17.0.13.11-hotspot/release":        "JAVA_VERSION=\"17.0.13\"\r\n",
		h + "/.jdks/corretto-21.0.5/bin/java.exe":                               "x",
		h + "/.jdks/corretto-21.0.5/release":                                    "JAVA_VERSION=\"21.0.5\"",
		h + "/AppData/Local/Programs/Python/Python312/python.exe":               "x",
		h + "/.pyenv/pyenv-win/versions/3.11.9/python.exe":                      "x",
		"/Program Files/Go/bin/go.exe":                                          "x",
		"/Program Files/Go/VERSION":                                             "go1.23.4\r\n",
		"/Program Files/dotnet/dotnet.exe":                                      "x",
		"/Program Files/dotnet/shared/Microsoft.NETCore.App/9.0.0/x":            "",
		"/Program Files/LLVM/bin/clang.exe":                                     "x",
		"/Program Files/LLVM/lib/clang/19/include/x":                            "",
		"/Program Files/CMake/bin/cmake.exe":                                    "x",
		"/Program Files/CMake/share/cmake-3.31/x":                               "",
		"/src/flutter/bin/flutter.bat":                                          "x",
		"/src/flutter/version":                                                  "3.24.5",
		"/xampp/php/php.exe":                                                    "x",
		h + "/scoop/apps/maven/3.9.9/bin/mvn.cmd":                               "x",
		h + "/scoop/apps/gradle/8.11.1/bin/gradle.bat":                          "x",
		// Gradle wherever vfox-gradle looks for it: any folder of C:\Gradle, the
		// installer's folder, the other apps of Scoop and its global ones,
		// Chocolatey, and mise, whose default backend keeps the home one level down.
		"/Gradle/tools/bin/gradle.bat":                                                             "x",
		"/Gradle/tools/lib/gradle-launcher-8.14.7.jar":                                             "",
		"/Program Files/Gradle/gradle-9.1.0/bin/gradle.bat":                                        "x",
		"/Program Files/Gradle/gradle-9.1.0/lib/gradle-launcher-9.1.0.jar":                         "",
		h + "/scoop/apps/gradle-bin/9.9.3/bin/gradle.bat":                                          "x",
		h + "/scoop/apps/gradle-bin/current":                                                       "->9.9.3",
		"/ProgramData/scoop/apps/gradle7/7.6.6/bin/gradle.bat":                                     "x",
		"/ProgramData/chocolatey/lib/gradle/tools/gradle-9.9.1/bin/gradle.bat":                     "x",
		"/ProgramData/chocolatey/lib/gradle/tools/gradle-9.9.1/lib/gradle-launcher-9.9.1.jar":      "",
		h + "/AppData/Local/mise/installs/gradle/9.8.0/gradle-9.8.0/bin/gradle.bat":                "x",
		h + "/AppData/Local/mise/installs/gradle/9.8.0/gradle-9.8.0/lib/gradle-launcher-9.8.0.jar": "",
		// A Gradle that GRADLE_HOME names.
		"/tools/gradle-home/bin/gradle.bat":               "x",
		"/tools/gradle-home/lib/gradle-launcher-8.12.jar": "",
	}
	const p = `C:\Program Files`
	const u = `C:\Users\tester`
	expect(t, find(t, "windows", files, map[string]string{"GRADLE_HOME": `C:\tools\gradle-home`}), []string{
		`nodejs nvm-windows 22.12.0 ` + u + `\AppData\Roaming\nvm\v22.12.0`,
		`nodejs fnm 20.18.1 ` + u + `\AppData\Roaming\fnm\node-versions\v20.18.1\installation`,
		`nodejs volta 18.20.5 ` + u + `\AppData\Local\Volta\tools\image\node\18.20.5`,
		`nodejs scoop 22.11.0 ` + u + `\scoop\apps\nodejs-lts\22.11.0`,
		`nodejs installer  ` + p + `\nodejs`,
		`java installer 17.0.13 ` + p + `\Eclipse Adoptium\jdk-17.0.13.11-hotspot`,
		`java intellij 21.0.5 ` + u + `\.jdks\corretto-21.0.5`,
		`python python-org 3.12 ` + u + `\AppData\Local\Programs\Python\Python312`,
		`python pyenv 3.11.9 ` + u + `\.pyenv\pyenv-win\versions\3.11.9`,
		`golang golang-org 1.23.4 ` + p + `\Go`,
		`dotnet installer 9.0.0 ` + p + `\dotnet`,
		`clang llvm 19 ` + p + `\LLVM`,
		`cmake kitware 3.31 ` + p + `\CMake`,
		`flutter manual 3.24.5 C:\src\flutter`,
		`php xampp  C:\xampp\php`,
		`maven scoop 3.9.9 ` + u + `\scoop\apps\maven\3.9.9`,
		`gradle scoop 8.11.1 ` + u + `\scoop\apps\gradle\8.11.1`,
		`gradle manual 8.14.7 C:\Gradle\tools`,
		`gradle installer 9.1.0 ` + p + `\Gradle\gradle-9.1.0`,
		`gradle scoop 9.9.3 ` + u + `\scoop\apps\gradle-bin\9.9.3`,
		`gradle scoop 7.6.6 C:\ProgramData\scoop\apps\gradle7\7.6.6`,
		`gradle chocolatey 9.9.1 C:\ProgramData\chocolatey\lib\gradle\tools\gradle-9.9.1`,
		`gradle mise 9.8.0 ` + u + `\AppData\Local\mise\installs\gradle\9.8.0\gradle-9.8.0`,
		`gradle manual 8.12 C:\tools\gradle-home`,
	})
}
