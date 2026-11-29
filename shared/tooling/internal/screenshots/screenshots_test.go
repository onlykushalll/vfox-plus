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
	"os"
	"path/filepath"
	"strings"
	"testing"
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
			if strings.HasPrefix(assignment, "VFOX_PLUS_FAKE_DELAY=") || strings.HasPrefix(assignment, "VFOX_PLUS_FAKE_INVENTORY=") {
				inventories++
			}
		}
		if inventories > 1 {
			t.Errorf("%s: more than one thing that the fake vfox plays", r.name)
		}
	}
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
	directory := filepath.Join(t.TempDir(), "demo")
	settings := filepath.Join(t.TempDir(), "settings.json")
	if err := DemoProjects([]string{directory, settings}); err != nil {
		t.Fatalf("DemoProjects: %v", err)
	}
	content, err := os.ReadFile(settings)
	if err != nil {
		t.Fatal(err)
	}
	var written struct {
		Projects []string `json:"projects"`
	}
	if err := json.Unmarshal(content, &written); err != nil || len(written.Projects) != len(demoProjects) {
		t.Fatalf("the settings are %s: %v", content, err)
	}
	for i, folder := range written.Projects {
		file, err := os.ReadFile(filepath.Join(folder, ".vfox.toml"))
		if err != nil || string(file) != demoProjects[i].file {
			t.Errorf("the .vfox.toml of %s is %q: %v", folder, file, err)
		}
	}
	// Neither the folders nor the settings of an earlier run are written over.
	for _, args := range [][]string{{directory, filepath.Join(t.TempDir(), "new.json")}, {filepath.Join(t.TempDir(), "new"), settings}} {
		if err := DemoProjects(args); err == nil {
			t.Errorf("DemoProjects(%q) writes over what is there", args)
		}
	}
	if err := DemoProjects([]string{directory}); err == nil || !strings.Contains(err.Error(), "Usage") {
		t.Errorf("DemoProjects with one argument = %v, want the usage", err)
	}
}
