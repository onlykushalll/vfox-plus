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

package screenshots

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/version-fox/vfox-plus/shared/tooling/internal/automation"
)

func TestRunsAreNamedAndAskForOneKindOfMachine(t *testing.T) {
	names := map[string]bool{}
	for _, r := range runs {
		if r.name == "" || r.scenario == nil || names[r.name] {
			t.Errorf("run %+v is unnamed, without a scenario or repeated", r)
		}
		names[r.name] = true
		inventories := 0
		for _, assignment := range r.env {
			if !strings.Contains(assignment, "=") {
				t.Errorf("%s: %q is no NAME=value", r.name, assignment)
			}
			if strings.HasPrefix(assignment, "VFOX_PLUS_FAKE_INVENTORY=") {
				inventories++
			}
		}
		if inventories > 1 {
			t.Errorf("%s: more than one machine that the fake vfox plays", r.name)
		}
	}
}

// Every picture but those of the settings of other devices, which show no SDK, shows the machine of every official
// plugin with its projects.
func TestThePicturesShowTheMachineOfEveryOfficialPlugin(t *testing.T) {
	for _, r := range runs {
		if strings.HasPrefix(r.name, "web interface") {
			continue
		}
		if !slices.Contains(r.env, official) || !slices.Contains(r.env, otherTools) {
			t.Errorf("%s: the pictures do not show the machine of every official plugin and its SDKs of other tools: %q", r.name, r.env)
		}
		if folders, ok := r.settings["projects"].([]string); !ok || len(folders) != len(demoMachines[officialMachine]) {
			t.Errorf("%s: the settings do not list the projects of the pictures: %v", r.name, r.settings)
		}
	}
}

// A picture shows the window with a margin above and below it, within the screen.
func TestAPictureShowsTheScreenAroundTheWindow(t *testing.T) {
	for window, want := range map[automation.Rect]string{
		{Y: 20, Width: 1280, Height: 1120}:        "1280x1160+0+0",
		{Y: 110, Width: 1280, Height: 820}:        "1280x860+0+90",
		{Y: 100, X: 434, Width: 412, Height: 960}: "1280x1000+0+80",
		{Y: 0, Width: 1280, Height: 820}:          "1280x860+0+0",
		{Y: 340, Width: 1280, Height: 820}:        "1280x860+0+300",
		{Y: 0, Width: 1280, Height: 1200}:         "1280x1160+0+0",
	} {
		if got := around(window); got != want {
			t.Errorf("around(%+v) = %q, want %q", window, got, want)
		}
	}
}

// The window of a picture fits the screen that it is taken on.
func TestTheWindowsOfThePicturesFitTheScreen(t *testing.T) {
	width, height := screenSize()
	if !strings.HasSuffix(Screen, "x24") {
		t.Errorf("the screen %q has not 24 bits of colour", Screen)
	}
	for _, window := range []string{tallWindow, compactWindow} {
		var w, h int
		if _, err := fmt.Sscanf(window, "VFOX_PLUS_E2E_WINDOW=%dx%d", &w, &h); err != nil || w > width || h >= height {
			t.Errorf("%s does not fit the screen %s: %v", window, Screen, err)
		}
	}
}

// The projects of the pictures ask the machine of every official plugin for versions of its plugins: the first one for
// every plugin, and it misses those that the pictures show missing; the others for versions that are installed.
func TestTheDemoProjectsAskTheMachine(t *testing.T) {
	_, source, _, _ := runtime.Caller(0)
	list, err := os.ReadFile(filepath.Join(filepath.Dir(source), "..", "..", "..", "fixtures", "vfox-1.1.0", "list-official.stdout"))
	if err != nil {
		t.Fatal(err)
	}
	installed := installedVersions(string(list))
	if len(installed) != 20 {
		t.Fatalf("the machine has the plugins %v", installed)
	}
	for i, project := range demoMachines[officialMachine] {
		var plugins, missing []string
		for _, tool := range project.tools {
			plugin, version, _ := strings.Cut(tool, " ")
			plugins = append(plugins, plugin)
			versions, added := installed[plugin]
			if !added {
				t.Errorf("%s asks for %s, which the machine does not have", project.name, plugin)
			}
			if !slices.Contains(versions, version) {
				missing = append(missing, tool)
			}
		}
		var want []string
		if i == 0 {
			want = []string{"cmake 4.2", "erlang 29.1.3", "java 21", "php 8.2"}
			if len(plugins) != len(installed) {
				t.Errorf("%s asks for %d plugins, not every one: %q", project.name, len(plugins), plugins)
			}
		}
		if !slices.Equal(missing, want) {
			t.Errorf("%s misses %q, want %q", project.name, missing, want)
		}
	}
}

// installedVersions are the installed versions of each plugin of the tree that `vfox list` prints.
func installedVersions(tree string) map[string][]string {
	installed := map[string][]string{}
	plugin := ""
	for _, line := range strings.Split(tree, "\n") {
		item := strings.TrimLeft(line, "│ ")
		switch {
		case strings.HasPrefix(item, "├─┬"), strings.HasPrefix(item, "└─┬"):
			plugin = strings.TrimSpace(string([]rune(item)[3:]))
		case strings.HasPrefix(item, "├──"), strings.HasPrefix(item, "└──"):
			version, _, _ := strings.Cut(strings.TrimSpace(string([]rune(item)[3:])), " ")
			installed[plugin] = append(installed[plugin], version)
		}
	}
	return installed
}

func TestRunFailsWhenTheApplicationCannotBeStarted(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	out := filepath.Join(t.TempDir(), "new", "screenshots")
	if err := Run([]string{out, "/nonexistent/application"}); err == nil || !strings.Contains(err.Error(), "start the application") {
		t.Fatalf("got %v, want a failure to start the application", err)
	}
	if info, err := os.Stat(out); err != nil || !info.IsDir() {
		t.Errorf("the directory of the screenshots is not made: %v", err)
	}
}

func TestRunWithoutAnApplication(t *testing.T) {
	if err := Run([]string{t.TempDir()}); err == nil || !strings.Contains(err.Error(), "Usage") {
		t.Fatalf("Run without an application = %v, want the usage", err)
	}
}

func TestDemoProjectsAreMadeAndListed(t *testing.T) {
	for _, c := range []struct {
		args    []string
		machine string
	}{
		{nil, officialMachine},
		{[]string{"--machine", "official"}, officialMachine},
		{[]string{"--machine", "profiles"}, profilesMachine},
	} {
		directory := filepath.Join(t.TempDir(), "demo")
		settings := filepath.Join(t.TempDir(), "settings.json")
		if err := DemoProjects(append(slices.Clone(c.args), directory, settings)); err != nil {
			t.Fatalf("DemoProjects %q: %v", c.args, err)
		}
		content, err := os.ReadFile(settings)
		if err != nil {
			t.Fatal(err)
		}
		projects := demoMachines[c.machine]
		var written struct {
			Projects []string `json:"projects"`
		}
		if err := json.Unmarshal(content, &written); err != nil || len(written.Projects) != len(projects) {
			t.Fatalf("%q: the settings are %s: %v", c.args, content, err)
		}
		for i, folder := range written.Projects {
			file, err := os.ReadFile(filepath.Join(folder, ".vfox.toml"))
			if filepath.Base(folder) != projects[i].name || err != nil || string(file) != projects[i].file() {
				t.Errorf("%q: the .vfox.toml of %s is %q: %v", c.args, folder, file, err)
			}
		}
		// Neither the folders nor the settings of an earlier run are written over.
		for _, args := range [][]string{{directory, filepath.Join(t.TempDir(), "new.json")}, {filepath.Join(t.TempDir(), "new"), settings}} {
			if err := DemoProjects(args); err == nil {
				t.Errorf("DemoProjects(%q) writes over what is there", args)
			}
		}
	}
	for _, args := range [][]string{
		{filepath.Join(t.TempDir(), "demo")},
		{"--machine", "system", filepath.Join(t.TempDir(), "demo"), filepath.Join(t.TempDir(), "settings.json")},
		{"--unknown", filepath.Join(t.TempDir(), "demo"), filepath.Join(t.TempDir(), "settings.json")},
	} {
		if err := DemoProjects(args); err == nil || !strings.Contains(err.Error(), "Usage") {
			t.Errorf("DemoProjects(%q) = %v, want the usage", args, err)
		}
	}
	file := demoMachines[profilesMachine][1].file()
	if want := "[tools]\nflutter = \"3.47.7-x64\"\nnodejs = \"24.11.1\"\n"; file != want {
		t.Errorf("the .vfox.toml of a project is %q, want %q", file, want)
	}
}
