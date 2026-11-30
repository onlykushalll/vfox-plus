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
	"bufio"
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/internal/fakemachine"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/pair"
	"github.com/version-fox/vfox-plus/mygo/state"
)

func TestWebEnvironments(t *testing.T) {
	inside := testsupport.FixtureRunner()
	distribution := testsupport.NewFakeEnvironment(
		env.Info{ID: "wsl:Debian 测试", Kind: env.KindWSL, Name: "Debian 测试"}, inside, t.TempDir())
	old := testsupport.NewFakeEnvironment(
		env.Info{ID: "container:0123456789ab", Kind: env.KindContainer, Name: "old", Detail: "debian", Project: "/code/old", Running: true},
		testsupport.FixtureRunner().On("--version", core.ProcessOutput{Stdout: "vfox version 1.0.13"}), t.TempDir())
	model := testModel(t, testsupport.FixtureRunner(), distribution, old)
	server := webServer(t, model)
	session := webSession(t, server)
	route := func(id, rest string) string { return "/api/environments/" + url.PathEscape(id) + rest }

	list := func() pair.EnvironmentsDTO {
		t.Helper()
		status, body := webGet(t, server.BaseURL()+"/api/environments", session)
		if status != http.StatusOK {
			t.Fatalf("got %d: %s", status, body)
		}
		var environments pair.EnvironmentsDTO
		decodeJSON(t, body, &environments)
		return environments
	}
	listed := list()
	if len(listed.Environments) != 3 || listed.Environments[0].ID != "local" || listed.Environments[0].Vfox == nil ||
		listed.Environments[1].Name != "Debian 测试" || listed.Environments[1].Running || listed.Environments[1].Vfox != nil ||
		listed.Environments[2].Project != "/code/old" || listed.Environments[2].Detail != "debian" {
		t.Fatalf("environments %+v", listed)
	}
	if status, _ := webGet(t, server.BaseURL()+"/api/environments", ""); status != http.StatusUnauthorized {
		t.Errorf("unpaired: %d", status)
	}
	if status, _ := webGet(t, server.BaseURL()+route("container:none", "/inventory"), session); status != http.StatusNotFound {
		t.Errorf("unknown: %d", status)
	}
	if status, _ := webGet(t, server.BaseURL()+route("container:0123456789ab", "/web"), session); status != http.StatusNotFound {
		t.Errorf("a route of the application: %d", status)
	}

	// A stopped distribution has nothing to list, until it is started.
	status, body := webGet(t, server.BaseURL()+route("wsl:Debian 测试", "/inventory"), session)
	if status != http.StatusOK || !strings.Contains(body, `"availability":"stopped"`) || !strings.Contains(body, `"installed":{"loading":false,"value":[]}`) {
		t.Fatalf("stopped: %d %s", status, body)
	}
	if status, body := webPost(t, server, session, route("wsl:Debian 测试", "/start"), "", "https://evil.example"); status != http.StatusForbidden {
		t.Errorf("cross-site: %d %s", status, body)
	}
	if status, body := webPost(t, server, session, route(env.LocalID, "/start"), "", ""); status != http.StatusNotFound {
		t.Errorf("the machine of the application: %d %s", status, body)
	}
	if status, body := webPost(t, server, session, route("wsl:Debian 测试", "/start"), "", ""); status != http.StatusOK || distribution.Starts() != 1 {
		t.Fatalf("start: %d %s", status, body)
	}
	if listed := list(); !listed.Environments[1].Running || listed.Environments[1].Vfox == nil || listed.Environments[1].Vfox.Availability != "ready" {
		t.Errorf("started: %+v", listed.Environments[1])
	}
	status, body = webGet(t, server.BaseURL()+route("wsl:Debian 测试", "/inventory"), session)
	if status != http.StatusOK || !strings.Contains(body, `"availability":"ready"`) || !strings.Contains(body, `"Name":"nodejs"`) {
		t.Errorf("inventory: %d %s", status, body)
	}

	// Its tasks and its settings are its own.
	status, body = webPost(t, server, session, route("wsl:Debian 测试", "/tasks"), `{"operation":"update"}`, "")
	if status != http.StatusCreated || !strings.Contains(body, `"environment":"wsl:Debian 测试"`) {
		t.Fatalf("task: %d %s", status, body)
	}
	var task pair.TaskDTO
	decodeJSON(t, body, &task)
	status, body = webPost(t, server, session, "/api/tasks", `{"operation":"update"}`, "")
	if status != http.StatusCreated || !strings.Contains(body, `"environment":"local"`) {
		t.Fatalf("local task: %d %s", status, body)
	}
	var local pair.TaskDTO
	decodeJSON(t, body, &local)
	listedTasks := func(path string) []pair.TaskDTO {
		t.Helper()
		status, body := webGet(t, server.BaseURL()+path, session)
		if status != http.StatusOK {
			t.Fatalf("%s: %d %s", path, status, body)
		}
		var tasks []pair.TaskDTO
		decodeJSON(t, body, &tasks)
		return tasks
	}
	if tasks := listedTasks("/api/tasks"); len(tasks) != 1 || tasks[0].ID != local.ID {
		t.Errorf("local tasks %+v", tasks)
	}
	if tasks := listedTasks("/api/tasks?environment=all"); len(tasks) != 2 {
		t.Errorf("all tasks %+v", tasks)
	}
	if tasks := listedTasks(route("wsl:Debian 测试", "/tasks")); len(tasks) != 1 || tasks[0].ID != task.ID {
		t.Errorf("tasks of the distribution %+v", tasks)
	}
	if status, _ := webGet(t, server.BaseURL()+route("wsl:Debian 测试", "/tasks/"+strconv.Itoa(local.ID)), session); status != http.StatusNotFound {
		t.Errorf("a task of another environment: %d", status)
	}
	if status, _ := webGet(t, server.BaseURL()+"/api/tasks/"+strconv.Itoa(task.ID), session); status != http.StatusOK {
		t.Errorf("any task by its id: %d", status)
	}
	if status, body := send(t, http.MethodPut, server.BaseURL()+route("wsl:Debian 测试", "/settings"), session,
		`{"extraEnvironment":{"A":"1"},"language":"english"}`, ""); status != http.StatusOK || !strings.Contains(body, `"extraEnvironment":{"A":"1"}`) {
		t.Errorf("settings: %d %s", status, body)
	}
	stored := model.Settings.Settings()
	if stored.Environments["wsl:Debian 测试"].ExtraEnvironment["A"] != "1" || len(stored.ExtraEnvironment) != 0 || stored.Language != "english" {
		t.Errorf("stored %+v", stored)
	}
	if status, body := webGet(t, server.BaseURL()+"/api/settings", session); status != http.StatusOK || !strings.Contains(body, `"extraEnvironment":{}`) {
		t.Errorf("local settings: %d %s", status, body)
	}

	// An outdated vfox refuses changes, with the reason.
	if status, body := webGet(t, server.BaseURL()+route("container:0123456789ab", "/inventory"), session); status != http.StatusOK || !strings.Contains(body, `"availability":"outdated"`) {
		t.Errorf("outdated: %d %s", status, body)
	}
	if status, body := webPost(t, server, session, route("container:0123456789ab", "/tasks"), `{"operation":"update"}`, ""); status != http.StatusBadRequest || !strings.Contains(body, "too old") {
		t.Errorf("outdated task: %d %s", status, body)
	}
	if status, body := webPost(t, server, session, route("container:0123456789ab", "/plugins"), `{"source":"https://example.com/p.zip"}`, ""); status != http.StatusBadRequest || !strings.Contains(body, "too old") {
		t.Errorf("outdated plugin: %d %s", status, body)
	}
}

// Looking for the environments again checks a vfox of the machine of the application that did not work, which is how
// another device has the application see one that was installed meanwhile: it searches for it anew.
func TestWebRefreshChecksAVfoxOfTheComputerThatDidNotWork(t *testing.T) {
	var installed atomic.Bool
	runner := testsupport.FixtureRunner()
	runner.SetMissingExecutable(true)
	workspace := state.NewWorkspace(state.WorkspaceOptions{
		Runner: runner, SettingsStore: settings.NewMemorySettingsStore(settings.DefaultSettings()),
		Environment: map[string]string{"HOME": t.TempDir()}, OS: "linux", FindInstalls: fakemachine.None,
		Locator:  vfox.NewVfoxLocator(map[string]string{}, func(path string) bool { return installed.Load() && path == "/usr/local/bin/vfox" }),
		Discover: testsupport.Discover(),
	})
	t.Cleanup(workspace.Dispose)
	workspace.Start()
	server := webServer(t, workspace.Local)
	session := webSession(t, server)
	workspace.Local.Vfox.EnsureChecked()
	if availability := workspace.Local.Vfox.Availability(); availability != state.VfoxNotFound {
		t.Fatalf("%v", availability)
	}
	installed.Store(true)
	runner.SetMissingExecutable(false)
	if status, body := webPost(t, server, session, "/api/environments/refresh", "", ""); status != http.StatusOK {
		t.Fatalf("%d %s", status, body)
	}
	deadline := time.Now().Add(5 * time.Second)
	for workspace.Local.Vfox.Availability() != state.VfoxReady {
		if time.Now().After(deadline) {
			t.Fatalf("%v %v", workspace.Local.Vfox.Availability(), workspace.Local.Vfox.Error())
		}
		time.Sleep(5 * time.Millisecond)
	}
	if executable, _ := workspace.Local.Vfox.Executable(); executable != "/usr/local/bin/vfox" {
		t.Errorf("%q", executable)
	}
}

// The events say which environment changed, other than the machine of the
// application.
func TestWebEventsNameTheEnvironment(t *testing.T) {
	container := testsupport.NewFakeEnvironment(
		env.Info{ID: "container:fedcba987654", Kind: env.KindContainer, Name: "web", Running: true}, testsupport.FixtureRunner(), t.TempDir())
	model := testModel(t, testsupport.FixtureRunner(), container)
	server := webServer(t, model)
	session := webSession(t, server)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.BaseURL()+"/api/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.AddCookie(&http.Cookie{Name: "vfox-plus-session", Value: session, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	reader := bufio.NewReader(response.Body)
	line := func() string {
		t.Helper()
		text, err := reader.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(text)
	}
	if first := line(); first != "event: hello" {
		t.Fatalf("got %q", first)
	}
	// The model is made after the stream: it is listened to all the same.
	other, ok := model.Workspace().Model("container:fedcba987654")
	if !ok {
		t.Fatal("no model")
	}
	go other.Vfox.Check()
	kind := ""
	for {
		text := line()
		if rest, ok := strings.CutPrefix(text, "event: "); ok {
			kind = rest
		}
		if rest, ok := strings.CutPrefix(text, "data: "); ok && kind == "vfox" {
			if rest != `{"environment":"container:fedcba987654"}` {
				t.Fatalf("data %q", rest)
			}
			return
		}
	}
}
