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

// Package fakemachine is a machine that has SDKs besides those of vfox, installed
// by the tools that people use, for the tests, the pictures and the end-to-end
// build, whatever the machine that runs them has. Its files are written to a
// folder, which the application looks at as at its own machine (see
// installs.Local), with the places of the profiles. Its user is u, as that of the
// captures of vfox, whose paths it holds too (docs/en/dev/fixtures.md).
package fakemachine

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/version-fox/vfox-plus/mygo/core/installs"
	"github.com/version-fox/vfox-plus/mygo/core/profile"
)

// A program of the machine, and the start of a link.
const (
	program = "\x00program"
	link    = "->"
)

// Machine is the machine of goos, "windows" or else Linux.
func Machine(goos string) installs.Machine {
	if goos == "windows" {
		return installs.Machine{OS: "windows", Environment: map[string]string{
			"USERPROFILE": `C:\Users\u`, "APPDATA": `C:\Users\u\AppData\Roaming`, "LOCALAPPDATA": `C:\Users\u\AppData\Local`,
			"ProgramFiles": `C:\Program Files`,
		}}
	}
	return installs.Machine{OS: "linux", Environment: map[string]string{"HOME": "/home/u"}}
}

// files are the files of the machine of goos, by path, with `/` between its
// parts: a program, a link to the path after `->`, or what the file holds.
func files(goos string) map[string]string {
	found := map[string]string{}
	sdk := func(home string, programs ...string) {
		for _, name := range programs {
			found[home+"/"+name] = program
		}
	}
	file := func(path, content string) { found[path] = content }
	java := func(home, version, executable string) {
		sdk(home, executable)
		file(home+"/release", "JAVA_VERSION=\""+version+"\"\n")
	}
	golang := func(home, version, executable string) {
		sdk(home, executable)
		file(home+"/VERSION", "go"+version+"\n")
	}
	dotnet := func(home, executable string, runtimes ...string) {
		sdk(home, executable)
		for _, version := range runtimes {
			file(home+"/shared/Microsoft.NETCore.App/"+version+"/Microsoft.NETCore.App.deps.json", "{}")
		}
	}
	clang := func(home, version, executable string) {
		sdk(home, executable)
		file(home+"/lib/clang/"+version+"/include/stddef.h", "")
	}
	flutter := func(home, version, executable, dart, dartExecutable string) {
		sdk(home, executable)
		file(home+"/bin/cache/flutter.version.json", `{"flutterVersion": "`+version+`"}`)
		sdk(home+"/bin/cache/dart-sdk", dartExecutable)
		file(home+"/bin/cache/dart-sdk/version", dart+"\n")
	}
	if goos == "windows" {
		const h, local, roaming = "/Users/u", "/Users/u/AppData/Local", "/Users/u/AppData/Roaming"
		const programs = "/Program Files"
		sdk(roaming+"/nvm/v22.12.0", "node.exe")
		sdk(roaming+"/nvm/v18.20.4", "node.exe")
		sdk(local+"/Volta/tools/image/node/20.11.1", "node.exe")
		sdk(local+"/pnpm/nodejs/23.7.0", "node.exe")
		sdk(programs+"/nodejs", "node.exe")
		java(programs+"/Eclipse Adoptium/jdk-17.0.13.11-hotspot", "17.0.13", "bin/java.exe")
		java(programs+"/Microsoft/jdk-21.0.4.7-hotspot", "21.0.4", "bin/java.exe")
		java(h+"/.jdks/corretto-11.0.25", "11.0.25", "bin/java.exe")
		sdk(local+"/Programs/Python/Python312", "python.exe")
		sdk(h+"/.pyenv/pyenv-win/versions/3.11.9", "python.exe")
		sdk(h+"/miniconda3", "python.exe")
		file(h+"/miniconda3/conda-meta/python-3.13.1-h071d269_100.json", "{}")
		golang(programs+"/Go", "1.23.4", "bin/go.exe")
		golang(h+"/sdk/go1.22.10", "1.22.10", "bin/go.exe")
		dotnet(programs+"/dotnet", "dotnet.exe", "8.0.11", "9.0.0")
		clang(programs+"/LLVM", "19", "bin/clang.exe")
		clang(programs+"/Microsoft Visual Studio/2022/Community/VC/Tools/Llvm/x64", "18", "bin/clang.exe")
		sdk(programs+"/CMake", "bin/cmake.exe")
		file(programs+"/CMake/share/cmake-3.31/include/cmake.h", "")
		flutter("/src/flutter", "3.27.1", "bin/flutter.bat", "3.6.0", "bin/dart.exe")
		sdk(h+"/scoop/apps/maven/3.9.9", "bin/mvn.cmd")
		sdk(h+"/scoop/apps/gradle/8.11.1", "bin/gradle.bat")
		sdk(h+"/scoop/apps/scala/3.5.2", "bin/scala.bat")
		sdk(h+"/scoop/apps/deno/2.1.4", "deno.exe")
		sdk(h+"/.zvm/0.13.0", "zig.exe")
		sdk("/xampp/php", "php.exe")
		sdk(programs+"/Erlang OTP", "bin/erl.exe")
		file(programs+"/Erlang OTP/releases/27/OTP_VERSION", "27.2\n")
		return found
	}
	const h = "/home/u"
	var packages strings.Builder
	apt := func(name, version string, programs ...string) {
		for _, path := range programs {
			found[path] = program
		}
		packages.WriteString("Package: " + name + "\nStatus: install ok installed\nVersion: " + version + "\n\n")
	}
	// Node.js of nvm, of which the plugin finds one, of pnpm, Homebrew and apt.
	sdk(h+"/.nvm/versions/node/v22.12.0", "bin/node")
	sdk(h+"/.nvm/versions/node/v18.20.4", "bin/node")
	sdk(h+"/.local/share/pnpm/nodejs/23.7.0", "bin/node")
	sdk("/home/linuxbrew/.linuxbrew/Cellar/node/23.3.0", "bin/node")
	apt("nodejs", "18.19.1+dfsg-6ubuntu5", "/usr/bin/node")
	sdk("/opt/node-20", "bin/node")
	// JDKs of SDKMAN!, of the system and of the captures.
	sdk(h+"/.sdkman/candidates/java/21.0.5-tem", "bin/java")
	sdk(h+"/.sdkman/candidates/java/11.0.25-zulu", "bin/java")
	file(h+"/.sdkman/candidates/java/current", link+"21.0.5-tem")
	java("/usr/lib/jvm/java-17-openjdk-amd64", "17.0.13", "bin/java")
	file("/usr/lib/jvm/java-1.17.0-openjdk-amd64", link+"java-17-openjdk-amd64")
	java("/opt/jdk-21", "21.0.4", "bin/java")
	sdk(h+"/.pyenv/versions/3.13.1", "bin/python3")
	sdk(h+"/.pyenv/versions/3.11.11", "bin/python3")
	sdk(h+"/miniconda3", "bin/python")
	file(h+"/miniconda3/conda-meta/python-3.12.8-h071d269_100.json", "{}")
	apt("python3", "3.12.3-0ubuntu2", "/usr/bin/python3")
	golang("/usr/local/go", "1.23.4", "bin/go")
	golang(h+"/sdk/go1.22.10", "1.22.10", "bin/go")
	golang("/opt/go", "1.24.4", "bin/go")
	sdk(h+"/.sdkman/candidates/gradle/8.11.1", "bin/gradle")
	sdk(h+"/.gradle/wrapper/dists/gradle-8.10.2-bin/a04bxjujx95o3nb99gddekhwo/gradle-8.10.2", "bin/gradle")
	file(h+"/.gradle/wrapper/dists/gradle-8.10.2-bin/a04bxjujx95o3nb99gddekhwo/gradle-8.10.2/lib/gradle-launcher-8.10.2.jar", "")
	sdk(h+"/.sdkman/candidates/maven/3.9.9", "bin/mvn")
	sdk("/usr/share/maven", "bin/mvn")
	apt("maven", "3.8.7-2")
	sdk(h+"/.sdkman/candidates/kotlin/2.1.0", "bin/kotlinc")
	sdk(h+"/.sdkman/candidates/scala/3.5.2", "bin/scala")
	sdk(h+"/.sdkman/candidates/groovy/4.0.24", "bin/groovy")
	dotnet("/usr/share/dotnet", "dotnet", "8.0.11")
	clang("/usr/lib/llvm-18", "18", "bin/clang")
	clang("/usr/lib/llvm-19", "19", "bin/clang")
	apt("cmake", "3.28.3-1build7", "/usr/bin/cmake")
	sdk(h+"/fvm/versions/3.24.5", "bin/flutter")
	flutter("/opt/flutter", "3.27.1", "bin/flutter", "3.6.0", "bin/dart")
	sdk(h+"/.deno/bin", "deno")
	sdk(h+"/.zvm/0.13.0", "zig")
	sdk("/usr", "bin/php8.3")
	file("/usr/bin/php", link+"php8.3")
	sdk(h+"/.phpbrew/php/php-8.2.26", "bin/php")
	sdk("/usr/lib/erlang", "bin/erl")
	file("/usr/lib/erlang/releases/25/OTP_VERSION", "25.3.2.8\n")
	sdk(h+"/.elixir-install/installs/elixir/1.17.3-otp-27", "bin/elixir")
	sdk("/opt/etcd-v3.5.17-linux-amd64", "etcd")
	file("/var/lib/dpkg/status", packages.String())
	return found
}

// Write writes the files of the machine of goos below root.
func Write(root, goos string) error {
	machine := files(goos)
	paths := make([]string, 0, len(machine))
	for path := range machine {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	for _, path := range paths {
		content := machine[path]
		target := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
			return err
		}
		var err error
		switch to, linked := strings.CutPrefix(content, link); {
		case linked:
			// A link keeps its place without privileges where it cannot be made, as
			// on Windows.
			if err = os.Symlink(filepath.FromSlash(to), target); err != nil && goos == "windows" {
				err = nil
			}
		case content == program:
			err = os.WriteFile(target, []byte("#!/bin/sh\n"), 0o750) //nolint:gosec // A program of the fake machine.
		default:
			err = os.WriteFile(target, []byte(content), 0o600)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// None finds no SDK: it stands for a machine without any besides those of vfox,
// whatever the machine that runs a test has (see
// state.WorkspaceOptions.FindInstalls).
func None(string, map[string][]profile.InstallRule) (installs.Machine, []installs.Install, error) {
	return installs.Machine{OS: "linux"}, nil, nil
}

// Finder looks for the SDKs of the machine of goos that Write wrote below root,
// as the application does for the environment called local; other environments
// have none (see state.WorkspaceOptions.FindInstalls).
func Finder(root, goos, local string) func(string, map[string][]profile.InstallRule) (installs.Machine, []installs.Install, error) {
	machine := Machine(goos)
	return func(environment string, rules map[string][]profile.InstallRule) (installs.Machine, []installs.Install, error) {
		if environment != local {
			return installs.Machine{OS: "linux"}, nil, nil
		}
		queries := installs.Queries(machine, rules)
		return machine, installs.Results(machine, queries, installs.Local{Machine: machine, Root: root}.Find(queries)), nil
	}
}
