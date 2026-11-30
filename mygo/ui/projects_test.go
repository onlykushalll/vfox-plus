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

package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// projectRunner plays a vfox that has Node.js 22 and 24 and Maven 3.9.16, and in
// the project of the test uses that Maven only.
func projectRunner() *testsupport.FakeProcessRunner {
	return testsupport.FixtureRunner().
		On("list", core.ProcessOutput{Stdout: "All installed sdk versions\n├─┬nodejs\n│ ├──24.11.1\n│ └──22.21.0\n└─┬maven\n  └──3.9.16\n"}).
		On("current", core.ProcessOutput{Stdout: "nodejs -> N/A \nmaven -> 3.9.16\n"})
}

// projectFolder is a folder of a project called my-app, whose .vfox.toml holds
// content.
func projectFolder(t *testing.T, content string) string {
	t.Helper()
	folder := filepath.Join(t.TempDir(), "my-app")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if content != "" {
		if err := os.WriteFile(filepath.Join(folder, ".vfox.toml"), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return folder
}

// addProject adds the project in folder in the dialog of the projects, and waits
// for what vfox says of it.
func (ta *testApp) addProject(folder string) {
	ta.t.Helper()
	ta.button("Add project")
	field, ok := ta.find(kit.RoleTextField, "Project folder")
	if !ok {
		ta.t.Fatalf("no field of the folder: %q", ta.texts())
	}
	ta.fill(field, folder, true)
	ta.until("the project", func() bool { return ta.app.shell.selectedProject == folder })
	ta.until("what vfox says of the project", func() bool {
		resource := ta.app.model().Projects.Status(folder)
		return resource.HasValue() && !resource.IsLoading()
	})
	ta.settle()
}

func TestAProjectShowsWhatItAsksForAndPutsItRight(t *testing.T) {
	ta := newTestApp(t, projectRunner(), windowWidth, windowHeight, settings.NewMemorySettingsStore(settings.DefaultSettings()))
	ta.start()
	folder := projectFolder(t, "[tools]\nnodejs = \"22\"\nmaven = \"3.9.16\"\ngolang = \"1.27.0\"\n")
	ta.button("Projects")
	ta.mustText("No projects yet")
	ta.snapshot("projects-empty")
	// A path that is not the folder of the machine is refused in the dialog.
	ta.button("Add project")
	field, _ := ta.find(kit.RoleTextField, "Project folder")
	ta.fill(field, "relative/app", true)
	ta.until("the reason", func() bool { return ta.text("Enter the full path of a folder.") })
	ta.button("Cancel")

	ta.addProject(folder)
	for _, text := range []string{
		"my-app", folder, "golang 1.27.0", "Plugin not added", "maven 3.9.16", "Uses 3.9.16", "nodejs 22", "Installed: 22.21.0",
	} {
		ta.mustText(text)
	}
	ta.snapshot("project")
	// Only what installing puts right is installed.
	ta.button("Install missing (1)")
	ta.until("the installation", func() bool { return len(ta.runner.Calls("install --yes golang@1.27.0")) == 1 })
	ta.until("it to end", func() bool { return ta.app.model().Tasks.ActiveCount() == 0 })
	ta.settle()
	// An installed version that the name stands for is used in the project.
	ta.buttonNear("nodejs 22", "Use 22.21.0")
	ta.until("the use", func() bool { return len(ta.runner.Calls("use --project nodejs@22.21.0")) == 1 })
	if call := ta.runner.Calls("use --project")[0]; call.WorkingDirectory != folder {
		t.Errorf("used in %q", call.WorkingDirectory)
	}
	ta.until("it to end", func() bool { return ta.app.model().Tasks.ActiveCount() == 0 })
	ta.settle()
	// vfox takes a tool of an added plugin out of the file; one of a plugin that is
	// not added has no menu.
	ta.buttonNear("maven 3.9.16", "More actions")
	ta.snapshot("project-tool-menu")
	ta.click(kit.RoleMenuItem, "Remove from project")
	ta.until("the removal", func() bool { return len(ta.runner.Calls("unuse --project maven")) == 1 })
	if call := ta.runner.Calls("unuse --project")[0]; call.WorkingDirectory != folder {
		t.Errorf("removed in %q", call.WorkingDirectory)
	}
	ta.until("it to end", func() bool { return ta.app.model().Tasks.ActiveCount() == 0 })
	ta.settle()
	for _, n := range ta.nodes() {
		if n.Role == kit.RoleButton && n.Name == "More actions" && n.Scope == "golang 1.27.0" {
			t.Error("a plugin that is not added has a menu")
		}
	}

	// The overview says what is missing and what the project uses.
	ta.button("Overview")
	ta.until("the project", func() bool { return ta.text("my-app: 2 versions are missing") })
	ta.mustText("golang 1.27.0, nodejs 22")
	ta.button("List")
	ta.mustText("golang 1.27.0 ✕ · nodejs 22 ✕ · maven 3.9.16")
	ta.snapshot("overview-project")
	ta.item("my-app: 2 versions are missing")
	if ta.app.shell.destination != destProjects || ta.app.shell.selectedProject != folder {
		t.Errorf("the project is open: %v %q", ta.app.shell.destination, ta.app.shell.selectedProject)
	}

	// The version that the project uses says so where the versions are listed.
	ta.openPlugin("maven")
	ta.mustText("In my-app")

	// Removing it keeps its files.
	ta.button("Projects")
	ta.button("More actions")
	ta.click(kit.RoleMenuItem, "Remove from list")
	ta.mustText("No projects yet")
	if _, err := os.Stat(filepath.Join(folder, ".vfox.toml")); err != nil {
		t.Errorf("the file is gone: %v", err)
	}
}

func TestAToolIsAddedToAProject(t *testing.T) {
	ta := newTestApp(t, projectRunner(), windowWidth, windowHeight, settings.NewMemorySettingsStore(settings.DefaultSettings()))
	ta.start()
	folder := projectFolder(t, "")
	ta.button("Projects")
	ta.addProject(folder)
	ta.mustText("No .vfox.toml yet")
	ta.snapshot("project-without-file")
	ta.button("Add tool")
	ta.mustText("Add a tool to my-app")
	ta.snapshot("project-add-tool")
	// The dialog starts at a version of a plugin, which another one replaces.
	ta.click(kit.RoleButton, "nodejs")
	ta.click(kit.RoleMenuItem, "maven")
	ta.button("Use in project")
	ta.until("the use", func() bool { return len(ta.runner.Calls("use --project maven@3.9.16")) == 1 })
}

func TestANarrowWindowShowsOneProjectAtATime(t *testing.T) {
	ta := newTestApp(t, projectRunner(), 412, 800, settings.NewMemorySettingsStore(settings.DefaultSettings()))
	ta.start()
	folder := projectFolder(t, "[tools]\nmaven = \"3.9.16\"\n")
	ta.button("Projects")
	ta.addProject(folder)
	ta.mustText("maven 3.9.16")
	ta.button("Back")
	ta.mustText("1 tool")
	ta.item("my-app, 1 tool")
	ta.mustText("maven 3.9.16")
}

func TestTheFoldersOfDevelopmentContainersAreSuggested(t *testing.T) {
	folder := projectFolder(t, "")
	box := testsupport.NewFakeEnvironment(env.Info{
		ID: boxID, Kind: env.KindContainer, Name: "payments-api", Project: folder, Instance: "1",
	}, testsupport.FixtureRunner(), t.TempDir())
	ta := newTestAppOn(t, "linux", projectRunner(), windowWidth, windowHeight, settings.NewMemorySettingsStore(settings.DefaultSettings()), box)
	ta.start()
	<-ta.app.workspace.Discover()
	ta.button("Projects")
	ta.mustText("Found in development containers")
	ta.snapshot("projects-suggested")
	ta.button("Add")
	ta.until("the project", func() bool { return ta.app.shell.selectedProject == folder })
	if text := ta.text("Found in development containers"); text {
		t.Errorf("a listed folder is suggested: %q", ta.texts())
	}
	for _, text := range []string{"my-app", folder} {
		if !strings.Contains(strings.Join(ta.texts(), "\n"), text) {
			t.Errorf("no %q: %q", text, ta.texts())
		}
	}
}
