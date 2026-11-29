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

package pair_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/pair"
	"github.com/version-fox/vfox-plus/mygo/state"
)

func TestWebProjects(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "app")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, ".vfox.toml"), []byte("[tools]\nnodejs = \"20\"\ngolang = \"1.27.0\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// A container of the computer made the project.
	container := testsupport.NewFakeEnvironment(env.Info{ID: "container:aaaaaaaaaaaa", Kind: env.KindContainer, Name: "app", Project: folder, Running: true},
		testsupport.FixtureRunner(), t.TempDir())
	runner := testsupport.FixtureRunner().
		On("list", core.ProcessOutput{Stdout: "All installed sdk versions\n└─┬nodejs\n  └──20.19.0\n"}).
		On("current", core.ProcessOutput{Stdout: "nodejs -> N/A \n"}).
		On("link --detect nodejs", core.ProcessOutput{ExitCode: 1, Stdout: "Found:\n  nodejs@system  /usr/local\n",
			Stderr: "Use the -y flag to link what was found in non-interactive environments\n"}).
		On("link --detect golang", core.ProcessOutput{ExitCode: 1, Stderr: "golang: the plugin cannot detect SDKs installed elsewhere\n"})
	model := testModel(t, runner, container)
	server := webServer(t, model)
	session := webSession(t, server)
	listed := func(method, path, body string) (int, pair.ProjectsDTO, string) {
		t.Helper()
		status, text := send(t, method, server.BaseURL()+path, session, body, "")
		var projects pair.ProjectsDTO
		if status == http.StatusOK {
			decodeJSON(t, text, &projects)
		}
		return status, projects, text
	}
	status, projects, text := listed(http.MethodGet, "/api/projects", "")
	if status != http.StatusOK || len(projects.Projects) != 0 || len(projects.Suggestions) != 1 || projects.Suggestions[0] != folder {
		t.Fatalf("%d %s", status, text)
	}
	body, err := json.Marshal(map[string]string{"path": folder})
	if err != nil {
		t.Fatal(err)
	}
	if status, _, text := listed(http.MethodPost, "/api/projects", `{"path":"/etc"}`); status != http.StatusBadRequest {
		t.Errorf("a folder that the computer does not suggest: %d %s", status, text)
	}
	if status, _ := send(t, http.MethodPost, server.BaseURL()+"/api/projects", session, string(body), "https://evil.example"); status != http.StatusForbidden {
		t.Errorf("cross-site: %d", status)
	}
	status, projects, text = listed(http.MethodPost, "/api/projects", string(body))
	if status != http.StatusOK || len(projects.Projects) != 1 || len(projects.Suggestions) != 0 {
		t.Fatalf("%d %s", status, text)
	}
	project := projects.Projects[0]
	if project.Name != "app" || project.Source != "added" || !project.File || project.Missing != 2 || len(project.Tools) != 2 ||
		project.Tools[1].Sdk != "nodejs" || !project.Tools[1].Plugin || len(project.Tools[1].Candidates) != 1 || project.Tools[0].Plugin {
		t.Fatalf("%+v", project)
	}
	// Only what installing puts right is installed.
	status, text = webPost(t, server, session, "/api/projects/install", string(body), "")
	if status != http.StatusCreated || !strings.Contains(text, `"commandLine":"vfox install --yes golang@1.27.0"`) || strings.Contains(text, "nodejs@20") {
		t.Errorf("install: %d %s", status, text)
	}
	use, err := json.Marshal(map[string]string{"operation": "use", "sdk": "nodejs", "version": "20.19.0", "scope": "project", "path": folder})
	if err != nil {
		t.Fatal(err)
	}
	quoted, err := json.Marshal(folder)
	if err != nil {
		t.Fatal(err)
	}
	if status, text = webPost(t, server, session, "/api/tasks", string(use), ""); status != http.StatusCreated || !strings.Contains(text, "--project") ||
		!strings.Contains(text, `"path":`+string(quoted)) {
		t.Errorf("use in the project: %d %s", status, text)
	}
	if status, text = webPost(t, server, session, "/api/tasks", `{"operation":"use","sdk":"nodejs","version":"20.19.0","scope":"project","path":"/etc"}`, ""); status != http.StatusBadRequest {
		t.Errorf("use elsewhere: %d %s", status, text)
	}
	unuse, err := json.Marshal(map[string]string{"operation": "unuse", "sdk": "nodejs", "scope": "project", "path": folder})
	if err != nil {
		t.Fatal(err)
	}
	if status, text = webPost(t, server, session, "/api/tasks", string(unuse), ""); status != http.StatusCreated ||
		!strings.Contains(text, `"commandLine":"vfox unuse --project nodejs"`) || !strings.Contains(text, `"path":`+string(quoted)) {
		t.Errorf("leave the project: %d %s", status, text)
	}
	if status, text = webPost(t, server, session, "/api/tasks", `{"operation":"unuse","sdk":"nodejs","scope":"project","path":"/etc"}`, ""); status != http.StatusBadRequest {
		t.Errorf("leave another folder: %d %s", status, text)
	}
	status, text = webGet(t, server.BaseURL()+"/api/sdks/nodejs/detect", session)
	if status != http.StatusOK || !strings.Contains(text, `{"version":"system","path":"/usr/local"}`) {
		t.Errorf("detect: %d %s", status, text)
	}
	if status, text = webGet(t, server.BaseURL()+"/api/sdks/golang/detect", session); status != http.StatusNotFound {
		t.Errorf("a plugin that cannot detect: %d %s", status, text)
	}
	// A file that changed by hand shows once the page asks for it to be read again.
	if err := os.WriteFile(filepath.Join(folder, ".vfox.toml"), []byte("[tools]\nmaven = \"3.9.16\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	status, projects, text = listed(http.MethodGet, "/api/projects?refresh=true", "")
	if status != http.StatusOK || len(projects.Projects) != 1 || len(projects.Projects[0].Tools) != 1 || projects.Projects[0].Tools[0].Sdk != "maven" {
		t.Errorf("read again: %d %s", status, text)
	}
	if status, _, text := listed(http.MethodDelete, "/api/projects?path=%2Fetc", ""); status != http.StatusNotFound {
		t.Errorf("forget another: %d %s", status, text)
	}
	status, projects, text = listed(http.MethodDelete, "/api/projects?path="+url.QueryEscape(folder), "")
	if status != http.StatusOK || len(projects.Projects) != 0 {
		t.Errorf("forget: %d %s", status, text)
	}
}

// While vfox is probed, which another request may have begun, the projects are
// being read, rather than without a .vfox.toml.
func TestWebProjectsAreBeingReadWhileVfoxIsProbed(t *testing.T) {
	runner := testsupport.FixtureRunner()
	model := testModel(t, runner)
	if _, err := model.Projects.Add(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	server := webServer(t, model)
	session := webSession(t, server)
	runner.SlowDown("--version", time.Second)
	// A first probe, of an environment that changed.
	model.Vfox.Reset()
	done := make(chan struct{})
	go func() {
		model.Vfox.Check()
		close(done)
	}()
	deadline := time.Now().Add(5 * time.Second)
	for model.Vfox.Availability() != state.VfoxChecking {
		if time.Now().After(deadline) {
			t.Fatal("vfox is not probed")
		}
		time.Sleep(time.Millisecond)
	}
	status, text := webGet(t, server.BaseURL()+"/api/projects", session)
	if status != http.StatusOK || !strings.Contains(text, `"loading":true`) || strings.Contains(text, `"error"`) {
		t.Errorf("%d %s", status, text)
	}
	<-done
}

func TestWebScene(t *testing.T) {
	model := testModel(t, testsupport.FixtureRunner())
	server := webServer(t, model)
	session := webSession(t, server)
	status, text := send(t, http.MethodGet, server.BaseURL()+"/api/scene", session, "", "")
	if status != http.StatusOK || !strings.Contains(text, `"pipeline":{"queue":[],"ended":[]}`) ||
		!strings.Contains(text, `"id":"plugin:maven"`) || !strings.Contains(text, `"kind":"global"`) {
		t.Errorf("%d %s", status, text)
	}
	if status, _ := send(t, http.MethodPost, server.BaseURL()+"/api/scene", session, "{}", ""); status != http.StatusMethodNotAllowed {
		t.Errorf("post: %d", status)
	}
}
