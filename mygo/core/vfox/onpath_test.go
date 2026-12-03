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

package vfox_test

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/version-fox/vfox-plus/mygo/core/vfox"
)

func TestFindCommandsOnLinux(t *testing.T) {
	present := []string{
		"/home/u/.vfox/sdks/nodejs/bin/node", "/opt/node/bin/node", "/usr/bin/node", "/shared/vfox/sdks/go/bin/go",
		"/usr/local/go/bin/go", "relative/mvn",
	}
	environment := map[string]string{
		"PATH":      ":relative:/home/u/.vfox/sdks/nodejs/bin:/opt/node/bin:/usr/bin:/shared/vfox/sdks/go/bin:/usr/local/go/bin/",
		"VFOX_HOME": "/shared/vfox/",
	}
	got := vfox.FindCommands("linux", environment, []string{"node", "go", "mvn"}, func(path string) bool { return slices.Contains(present, path) })
	want := []vfox.CommandPath{{Name: "node", Path: "/opt/node/bin/node"}, {Name: "go", Path: "/usr/local/go/bin/go"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%+v", got)
	}
}

func TestFindCommandsOnWindows(t *testing.T) {
	present := []string{
		`C:\Users\u\AppData\Local\Microsoft\WindowsApps\python.exe`, `C:\Python\python.exe`, `C:\Program Files\nodejs\node.exe`,
		`C:\Go\bin\go.CMD`, `C:\Go\bin\go.bat`, `C:\Users\u\.version-fox\shims\mvn.cmd`, `D:\maven\bin\mvn.cmd`,
	}
	environment := map[string]string{
		"Path": `C:\Users\u\AppData\Local\Microsoft\WindowsApps;C:\Python;"C:\Program Files\nodejs";C:\Go\bin;` +
			`C:\Users\u\.version-fox\shims;relative;D:\maven\bin`,
		"PathExt": ".EXE;.BAT;.CMD",
	}
	found := func(path string) bool {
		return slices.ContainsFunc(present, func(one string) bool { return strings.EqualFold(one, path) })
	}
	got := vfox.FindCommands("windows", environment, []string{"python", "node", "go", "mvn", "javac"}, found)
	want := []vfox.CommandPath{
		{Name: "python", Path: `C:\Python\python.exe`},
		{Name: "node", Path: `C:\Program Files\nodejs\node.exe`},
		{Name: "go", Path: `C:\Go\bin\go.bat`},
		{Name: "mvn", Path: `D:\maven\bin\mvn.cmd`},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%+v", got)
	}
	// Without PATHEXT, the programs of Windows are those it names by default.
	delete(environment, "PathExt")
	if got := vfox.FindCommands("windows", environment, []string{"node"}, found); len(got) != 1 {
		t.Errorf("%+v", got)
	}
}

// A package manager that a shell finds counts wherever it is: Windows runs WinGet
// through an app execution alias in the folder of the Store, which is none of the
// commands of the SDKs of the machine.
func TestFindProgramsTakesTheAliasesOfTheStore(t *testing.T) {
	alias := `C:\Users\u\AppData\Local\Microsoft\WindowsApps\winget.exe`
	environment := map[string]string{"Path": `C:\Users\u\AppData\Local\Microsoft\WindowsApps`}
	present := func(path string) bool { return strings.EqualFold(path, alias) }
	if got := vfox.FindPrograms("windows", environment, []string{"winget", "scoop"}, present); !reflect.DeepEqual(got, []vfox.CommandPath{{Name: "winget", Path: alias}}) {
		t.Errorf("%+v", got)
	}
	if got := vfox.FindCommands("windows", environment, []string{"winget"}, present); len(got) != 0 {
		t.Errorf("the alias counts as a command of an SDK: %+v", got)
	}
}

func TestTheStandInOfJavaOnMacOSNeedsAJDK(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("the JDKs of this machine count")
	}
	home := t.TempDir()
	present := func(path string) bool { return path == "/usr/bin/java" || path == "/opt/homebrew/bin/java" }
	environment := map[string]string{"PATH": "/usr/bin:/opt/homebrew/bin", "HOME": home}
	if got := vfox.FindCommands("darwin", environment, []string{"java"}, present); len(got) != 1 || got[0].Path != "/opt/homebrew/bin/java" {
		t.Errorf("without a JDK: %+v", got)
	}
	if err := os.MkdirAll(filepath.Join(home, "Library", "Java", "JavaVirtualMachines", "temurin-21.jdk"), 0o700); err != nil {
		t.Fatal(err)
	}
	if got := vfox.FindCommands("darwin", environment, []string{"java"}, present); len(got) != 1 || got[0].Path != "/usr/bin/java" {
		t.Errorf("with a JDK: %+v", got)
	}
	if !vfox.IsCommandOfTheMachine("linux", nil, "/usr/bin/java") {
		t.Error("the java of Linux counts")
	}
}

// The command lookup of the machine of the application looks at its files.
func TestFindCommandsLooksAtTheFiles(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("executability is a matter of the extension on Windows")
	}
	folder := t.TempDir()
	node := filepath.Join(folder, "vfoxtest-node")
	if err := os.WriteFile(node, []byte("#!/bin/sh\n"), 0o755); err != nil { //nolint:gosec // A command of the test.
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "vfoxtest-go"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, find := range []func(string, map[string]string, []string, func(string) bool) []vfox.CommandPath{vfox.FindCommands, vfox.FindPrograms} {
		got := find(runtime.GOOS, map[string]string{"PATH": folder}, []string{"vfoxtest-node", "vfoxtest-go"}, nil)
		if !reflect.DeepEqual(got, []vfox.CommandPath{{Name: "vfoxtest-node", Path: node}}) {
			t.Errorf("%+v", got)
		}
	}
}
