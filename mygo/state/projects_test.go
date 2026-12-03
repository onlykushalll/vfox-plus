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

package state_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/state"
)

// projectRunner plays a vfox that has Node.js 22 and 24 and Maven 3.9.16, and in
// the project of the test uses that Maven only.
func projectRunner() *testsupport.FakeProcessRunner {
	return testsupport.FixtureRunner().
		On("list", core.ProcessOutput{Stdout: "All installed sdk versions\n├─┬nodejs\n│ ├──24.11.1\n│ └──22.21.0 [alias: lts]\n└─┬maven\n  └──3.9.16\n"}).
		On("current", core.ProcessOutput{Stdout: "nodejs -> N/A \nmaven -> 3.9.16\n"})
}

func projectFolder(t *testing.T, content string) string {
	t.Helper()
	folder := filepath.Join(t.TempDir(), "my app")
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

func TestTheStatusOfAProject(t *testing.T) {
	runner := projectRunner()
	store := settings.NewMemorySettingsStore(settings.DefaultSettings())
	workspace := containerWorkspace(t, runner, store)
	projects := workspace.Local.Projects
	workspace.Local.Vfox.Check()
	folder := projectFolder(t, "[tools]\nnodejs = \"22\"\nmaven = \"3.9.16\"\ngolang = \"1.27.0\"\njava = \"lts\"\n")
	if added, err := projects.Add(folder + string(os.PathSeparator)); err != nil || added != folder {
		t.Fatalf("%q %v", added, err)
	}
	if _, err := projects.Add(folder); err != nil {
		t.Fatal(err)
	}
	want := []state.ProjectRef{{Path: folder, Source: state.ProjectAdded}}
	if got := projects.List(); !reflect.DeepEqual(got, want) || got[0].Name() != "my app" {
		t.Fatalf("%+v", got)
	}
	if saved := store.Load().Projects; !reflect.DeepEqual(saved, []string{folder}) {
		t.Errorf("saved %v", saved)
	}
	status := projects.Status(folder)
	<-status.EnsureLoaded()
	project, ok := status.Value()
	if !ok || !project.File || status.Error() != nil {
		t.Fatalf("%+v %v", project, status.Error())
	}
	wantTools := []state.ProjectTool{
		{Sdk: "golang", Required: "1.27.0"},
		{Sdk: "java", Required: "lts"},
		{Sdk: "maven", Required: "3.9.16", Current: "3.9.16", Plugin: true},
		{Sdk: "nodejs", Required: "22", Plugin: true, Candidates: []string{"22.21.0"}},
	}
	if !reflect.DeepEqual(project.Tools, wantTools) || project.Missing() != 3 {
		t.Fatalf("%+v", project.Tools)
	}
	// The check of vfox has the installed SDKs read meanwhile, which asks what is
	// current outside of the project: only what ran in its folder is of the project.
	inFolder := func() int {
		count := 0
		for _, call := range runner.Calls("current") {
			if call.WorkingDirectory == folder {
				count++
			}
		}
		return count
	}
	asked := inFolder()
	if asked != 1 {
		t.Errorf("%+v", runner.Calls("current"))
	}
	// Only what installing puts right is installed: vfox adds a missing plugin.
	tasks, err := projects.InstallMissing(folder)
	if err != nil || len(tasks) != 2 || tasks[0].Command.CommandLine() != "vfox install --yes golang@1.27.0" ||
		tasks[1].Command.CommandLine() != "vfox install --yes java@lts" {
		t.Fatalf("%v %v", tasks, err)
	}
	// InstallMissing reads the project itself, and a task that finishes has it read again.
	waitFor(t, "the project to be asked about again", func() bool {
		return !tasks[1].Status().IsActive() && inFolder() > asked+1 && !status.IsLoading()
	})
	projects.Remove(folder)
	if len(projects.List()) != 0 || len(store.Load().Projects) != 0 {
		t.Error("the project is listed")
	}
	if _, err := os.Stat(filepath.Join(folder, ".vfox.toml")); err != nil {
		t.Error("removing a project keeps its files")
	}
}

func TestProjectsThatCannotBeRead(t *testing.T) {
	workspace := containerWorkspace(t, projectRunner(), nil)
	projects := workspace.Local.Projects
	if _, err := projects.Add("relative/app"); !errors.Is(err, state.ErrNotAbsolute) {
		t.Errorf("%v", err)
	}
	if _, err := projects.Add(filepath.Join(t.TempDir(), "gone")); !errors.Is(err, state.ErrNoDirectory) {
		t.Errorf("%v", err)
	}
	for content, check := range map[string]func(state.Project, error) bool{
		"": func(p state.Project, err error) bool { return err == nil && !p.File },
		"[tools": func(_ state.Project, err error) bool {
			return err != nil && strings.HasPrefix(err.Error(), ".vfox.toml")
		},
		"[tools]\n":     func(p state.Project, err error) bool { return err == nil && p.File && len(p.Tools) == 0 },
		"missing-after": func(_ state.Project, err error) bool { return errors.Is(err, state.ErrNoDirectory) },
	} {
		folder := projectFolder(t, content)
		if content == "missing-after" {
			if err := os.RemoveAll(folder); err != nil {
				t.Fatal(err)
			}
		}
		status := projects.Status(folder)
		<-status.EnsureLoaded()
		project, _ := status.Value()
		if !check(project, status.Error()) {
			t.Errorf("%q: %+v %v", content, project, status.Error())
		}
	}
}

// A development container lists the project that it has mounted, and the computer
// suggests the folders of the containers that it made.
func TestProjectsOfDevelopmentContainers(t *testing.T) {
	info := box("container:p", true)
	info.Project = "/home/u/app"
	container := testsupport.NewFakeEnvironment(info, projectRunner(), t.TempDir())
	container.SetWorkspace("/workspaces/app")
	inDistribution := box("container:q", true)
	inDistribution.Via, inDistribution.Project = "Ubuntu", "/home/me/own"
	distribution := testsupport.NewFakeEnvironment(env.Info{ID: "wsl:Ubuntu", Kind: env.KindWSL, Name: "Ubuntu", Running: true}, projectRunner(), "/home/me")
	workspace := containerWorkspace(t, testsupport.FixtureRunner(), nil, distribution, container,
		testsupport.NewFakeEnvironment(inDistribution, projectRunner(), "/root"))
	if got := workspace.Local.Projects.Suggestions(); !reflect.DeepEqual(got, []string{"/home/u/app"}) {
		t.Errorf("the computer suggests %v", got)
	}
	if got := model(t, workspace, "wsl:Ubuntu").Projects.Suggestions(); !reflect.DeepEqual(got, []string{"/home/me/own"}) {
		t.Errorf("the distribution suggests %v", got)
	}
	m := model(t, workspace, "container:p")
	if len(m.Projects.List()) != 0 || m.Projects.Suggestions() != nil {
		t.Errorf("before it is connected to: %v", m.Projects.List())
	}
	m.Vfox.Check()
	want := []state.ProjectRef{{Path: "/workspaces/app", Source: state.ProjectContainer}}
	if got := m.Projects.List(); !reflect.DeepEqual(got, want) {
		t.Errorf("%+v", got)
	}
}
