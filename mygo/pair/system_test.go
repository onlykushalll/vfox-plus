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
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/installs"
	"github.com/version-fox/vfox-plus/mygo/core/profile"
	"github.com/version-fox/vfox-plus/mygo/core/profile/profiletest"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/internal/fakemachine"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/pair"
	"github.com/version-fox/vfox-plus/mygo/state"
)

// systemRunner plays a vfox whose nodejs finds an SDK, whose maven breaks as
// vfox 1.1.0 does on Windows and whose mvn2 cannot look.
func systemRunner() *testsupport.FakeProcessRunner {
	return testsupport.FixtureRunner().
		On("link --detect nodejs", core.ProcessOutput{ExitCode: 1,
			Stdout: "Skipping 22.21.0: a version of that name is already installed\nFound:\n  nodejs@system  /usr/local  (of the system)\n",
			Stderr: "Use the -y flag to link what was found in non-interactive environments\n"}).
		On("link --detect maven", core.ProcessOutput{ExitCode: 1,
			Stderr: "plugin [Detect] method error: x\\detect.lua:7: attempt to call a non-function object\n"}).
		On("link --detect mvn2", core.ProcessOutput{ExitCode: 1, Stderr: "mvn2: the plugin cannot detect SDKs installed elsewhere\n"}).
		On("alias list nodejs", core.ProcessOutput{Stdout: "nodejs@lts -> nodejs@22.21.0\n"})
}

// systemModel is the model of a started workspace on Windows, which has found
// the installed SDKs and that has python among the commands of the PATH.
func systemModel(t *testing.T, runner *testsupport.FakeProcessRunner, environments ...env.Environment) *state.EnvModel {
	t.Helper()
	return systemModelWith(t, runner, fakemachine.None, environments...)
}

// systemModelWith is systemModel on a machine that has the SDKs that find finds
// besides those of vfox.
func systemModelWith(
	t *testing.T, runner *testsupport.FakeProcessRunner,
	find func(string, map[string][]profile.InstallRule) (installs.Machine, []installs.Install, error), environments ...env.Environment,
) *state.EnvModel {
	t.Helper()
	workspace := state.NewWorkspace(state.WorkspaceOptions{
		Runner:        runner,
		SettingsStore: settings.NewMemorySettingsStore(settings.DefaultSettings()),
		Environment:   map[string]string{"HOME": t.TempDir()},
		OS:            "windows",
		Profiles:      profiletest.Registry(t, profile.CurrentPlatform()),
		Locator:       vfox.NewVfoxLocator(map[string]string{}, func(path string) bool { return path == "/usr/bin/vfox" }),
		Discover:      testsupport.Discover(environments...),
		FindCommands: func(_ string, names []string) ([]vfox.CommandPath, error) {
			if slices.Contains(names, "python") {
				return []vfox.CommandPath{{Name: "python", Path: `C:\Python\python.exe`}}, nil
			}
			return nil, nil
		},
		FindInstalls: find,
	})
	t.Cleanup(workspace.Dispose)
	workspace.Start()
	<-workspace.Discover()
	model := workspace.Local
	model.Vfox.EnsureChecked()
	deadline := time.Now().Add(5 * time.Second)
	for !model.Installed.HasValue() {
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for the installed SDKs")
		}
		time.Sleep(2 * time.Millisecond)
	}
	return model
}

// readSystem asks for the system SDKs until nothing is being looked for.
func readSystem(t *testing.T, url, session string) (pair.SystemDTO, string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		status, text := webGet(t, url, session)
		if status != http.StatusOK {
			t.Fatalf("%d %s", status, text)
		}
		var system pair.SystemDTO
		decodeJSON(t, text, &system)
		if !system.Scanning {
			return system, text
		}
		if time.Now().After(deadline) {
			t.Fatalf("it keeps looking: %s", text)
		}
		time.Sleep(5 * time.Millisecond)
		// A refresh asks again once: the next requests only read.
		url, _, _ = strings.Cut(url, "?")
	}
}

func TestWebSystem(t *testing.T) {
	runner := systemRunner()
	model := systemModel(t, runner)
	server := webServer(t, model)
	session := webSession(t, server)
	url := server.BaseURL() + "/api/system"
	if status, _ := webGet(t, url, ""); status != http.StatusUnauthorized {
		t.Errorf("without a session: %d", status)
	}
	if status, _ := webPost(t, server, session, "/api/system", "{}", ""); status != http.StatusMethodNotAllowed {
		t.Errorf("a POST: %d", status)
	}
	system, text := readSystem(t, url, session)
	if system.Vfox.Availability != "ready" || system.Error != "" {
		t.Fatalf("%s", text)
	}
	var plugins []string
	for _, plugin := range system.Plugins {
		plugins = append(plugins, plugin.Plugin+"="+plugin.State)
	}
	if got := strings.Join(plugins, " "); got != "maven=failed mvn2=unsupported nodejs=done" {
		t.Fatalf("%s", got)
	}
	maven, node := system.Plugins[0], system.Plugins[2]
	if maven.Reason != pair.ReasonBrokenOnWindows || maven.Error == "" || maven.CheckedAt == "" {
		t.Errorf("%+v", maven)
	}
	if want := []pair.DetectedDTO{{Version: "system", Path: "/usr/local", Note: "of the system"}}; !reflect.DeepEqual(node.Found, want) ||
		node.Reason != "" || len(node.Skipped) != 1 {
		t.Errorf("%+v", node)
	}
	if want := (pair.SkippedDTO{Version: "22.21.0", Reason: "installed", Existing: "22.21.0", Message: "22.21.0: a version of that name is already installed"}); node.Skipped[0] != want {
		t.Errorf("%+v", node.Skipped[0])
	}
	if want := []pair.SuggestionDTO{{Plugin: "python", Commands: []pair.CommandDTO{{Name: "python", Path: `C:\Python\python.exe`}}}}; !reflect.DeepEqual(system.Suggestions, want) {
		t.Errorf("%+v", system.Suggestions)
	}
	for _, empty := range []string{`"found":[]`, `"skipped":[]`} {
		if !strings.Contains(text, empty) {
			t.Errorf("no %s in %s", empty, text)
		}
	}
	// Reading again looks at nothing again, a refresh at everything.
	asked := len(runner.Calls("link --detect"))
	readSystem(t, url, session)
	if got := len(runner.Calls("link --detect")); got != asked || asked != 3 {
		t.Errorf("looked %d times, then %d", asked, got)
	}
	readSystem(t, url+"?refresh=true", session)
	if got := len(runner.Calls("link --detect")); got != 6 {
		t.Errorf("looked %d times after a refresh", got)
	}
	// A link checks the name first, as vfox 1.1.0 does not.
	status, text := webPost(t, server, session, "/api/tasks", `{"operation":"link","sdk":"nodejs","version":"lts","path":"/usr/local"}`, "")
	if status != http.StatusBadRequest || !strings.Contains(text, "alias") {
		t.Errorf("a name that is an alias: %d %s", status, text)
	}
	status, text = webPost(t, server, session, "/api/tasks", `{"operation":"link","sdk":"nodejs","version":"latest","path":"/usr/local"}`, "")
	if status != http.StatusBadRequest {
		t.Errorf("a name that vfox does not take: %d %s", status, text)
	}
	status, text = webPost(t, server, session, "/api/tasks", `{"operation":"link","sdk":"nodejs","version":"system","path":"/usr/local"}`, "")
	if status != http.StatusCreated || !strings.Contains(text, `"commandLine":"vfox link nodejs@system /usr/local"`) {
		t.Errorf("a free name: %d %s", status, text)
	}
}

func TestWebSystemListsTheSDKsBesidesThoseOfVfoxBySDK(t *testing.T) {
	runner := systemRunner().On("available", testsupport.FixtureOutput("available", 0)).
		On("add golang", core.ProcessOutput{}).On("alias list golang", core.ProcessOutput{}).
		On("link golang@1.23.4 /usr/local/go", core.ProcessOutput{})
	model := systemModelWith(t, runner, func(string, map[string][]profile.InstallRule) (installs.Machine, []installs.Install, error) {
		return installs.Machine{OS: "linux"}, []installs.Install{
			{Plugin: "golang", Sources: []string{"golang-org"}, Version: "1.23.4", Path: "/usr/local/go", Resolved: "/usr/local/go"},
			{Plugin: "python", Sources: []string{"apt"}, Version: "3.12.3", Path: "/usr", Resolved: "/usr", Shared: true},
			{Plugin: "nodejs", Sources: []string{"installer"}, Path: "/opt/node", Resolved: "/opt/node"},
		}, nil
	})
	server := webServer(t, model)
	session := webSession(t, server)
	system, text := readSystem(t, server.BaseURL()+"/api/system", session)
	want := []pair.OutsideDTO{
		{Plugin: "golang", Installs: []pair.InstallDTO{{
			Version: "1.23.4", Name: "1.23.4", Path: "/usr/local/go", Sources: []pair.SourceDTO{{ID: "golang-org", Name: "go.dev"}},
		}}, Commands: []pair.CommandDTO{}},
		{Plugin: "nodejs", Added: true, Installs: []pair.InstallDTO{
			{Name: "system", Path: "/opt/node", Sources: []pair.SourceDTO{{ID: "installer"}}},
			{Version: "system", Path: "/usr/local", Sources: []pair.SourceDTO{{ID: "vfox"}}, Note: "of the system", Shared: true},
		}, Commands: []pair.CommandDTO{}},
		{Plugin: "python", Installs: []pair.InstallDTO{{
			Version: "3.12.3", Path: "/usr", Sources: []pair.SourceDTO{{ID: "apt", Name: "apt"}}, Shared: true,
		}}, Commands: []pair.CommandDTO{{Name: "python", Path: `C:\Python\python.exe`}}},
	}
	if !reflect.DeepEqual(system.Outside, want) {
		t.Errorf("%s", text)
	}
	post := func(body string) (int, string) { return webPost(t, server, session, "/api/tasks", body, "") }
	for _, refused := range []string{
		`{"operation":"addAndLink","source":"golang"}`,
		`{"operation":"addAndLink","links":[{"version":"1","path":"/x"}]}`,
		`{"operation":"addAndLink","source":"/tmp/plugin.lua","links":[{"version":"1","path":"/x"}]}`,
		`{"operation":"addAndLink","source":"golang","links":[{"version":"1 2","path":"/x"}]}`,
		`{"operation":"addAndLink","source":"golang","links":[{"version":"1","path":""}]}`,
	} {
		if status, text := post(refused); status != http.StatusBadRequest {
			t.Errorf("%s: %d %s", refused, status, text)
		}
	}
	status, answer := post(`{"operation":"addAndLink","source":"golang","links":[{"version":"1.23.4","path":"/usr/local/go"}]}`)
	if status != http.StatusCreated || !strings.Contains(answer, `"commandLine":"vfox add golang"`) {
		t.Fatalf("%d %s", status, answer)
	}
	deadline := time.Now().Add(5 * time.Second)
	for len(runner.Calls("link golang@1.23.4 /usr/local/go")) == 0 {
		if time.Now().After(deadline) {
			t.Fatalf("not linked: %+v", runner.Invocations())
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestWebSystemOfAnEnvironmentStartsNothing(t *testing.T) {
	inside := systemRunner()
	container := testsupport.NewFakeEnvironment(env.Info{ID: "container:cccccccccccc", Kind: env.KindContainer, Name: "box"}, inside, t.TempDir())
	model := systemModel(t, systemRunner(), container)
	server := webServer(t, model)
	session := webSession(t, server)
	system, text := readSystem(t, server.BaseURL()+"/api/environments/container%3Acccccccccccc/system?refresh=true", session)
	if system.Vfox.Availability != "stopped" || len(system.Plugins) != 0 || len(system.Suggestions) != 0 || container.Starts() != 0 || len(inside.Invocations()) != 0 {
		t.Errorf("%s: %d starts, %+v", text, container.Starts(), inside.Invocations())
	}
	if status, _ := webGet(t, server.BaseURL()+"/api/environments/container%3Anone/system", session); status != http.StatusNotFound {
		t.Errorf("an environment that is not listed: %d", status)
	}
}

// The events tell when more is found, and of which environment.
func TestWebSystemEvents(t *testing.T) {
	release := make(chan struct{})
	runner := systemRunner().OnDynamic("link --detect nodejs", func() core.ProcessOutput {
		<-release
		return core.ProcessOutput{Stdout: "No new nodejs installations found.\n"}
	})
	model := systemModel(t, runner)
	server := webServer(t, model)
	session := webSession(t, server)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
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
	await := func(kind string) {
		t.Helper()
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				t.Fatalf("waiting for %s: %v", kind, err)
			}
			if strings.TrimSpace(line) == "event: "+kind {
				return
			}
		}
	}
	await("hello")
	status, text := webGet(t, server.BaseURL()+"/api/system", session)
	if status != http.StatusOK || !strings.Contains(text, `"scanning":true`) {
		t.Fatalf("%d %s", status, text)
	}
	await("system")
	close(release)
	deadline := time.Now().Add(5 * time.Second)
	for {
		await("system")
		_, text := webGet(t, server.BaseURL()+"/api/system", session)
		if strings.Contains(text, `"scanning":false`) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("it keeps looking: %s", text)
		}
	}
}

func TestWebDoctorSaysWhatEachFindingAllows(t *testing.T) {
	runner := testsupport.FixtureRunner().On("doctor --json", testsupport.FixtureOutput("doctor-json-system-not-activated", 1)).
		On("doctor --json nodejs", core.ProcessOutput{Stdout: `{"ok": true, "findings": [{"id": "alias.dangling", "severity": "warn", "sdk": "nodejs", ` +
			`"version": "20.0.0", "message": "m", "fix": ["vfox alias unset nodejs lts"]}]}`})
	model := testModel(t, runner)
	server := webServer(t, model)
	session := webSession(t, server)
	status, text := webGet(t, server.BaseURL()+"/api/doctor", session)
	if status != http.StatusOK {
		t.Fatalf("%d %s", status, text)
	}
	var report pair.DoctorDTO
	decodeJSON(t, text, &report)
	var actions []string
	for _, finding := range report.Findings {
		actions = append(actions, finding.ID+" "+string(finding.Action))
	}
	want := "sdk.no-receipt adopt,sdk.drift reinstall,sdk.drift none,sdk.link-dangling unlink"
	if got := strings.Join(actions, ","); got != want || report.OK {
		t.Errorf("%s", got)
	}
	for _, part := range []string{`"detail":{"head":"9e4f1c0a`, `"detail":{"target":"/opt/jdk-11"}`, `"action":"reinstall"`} {
		if !strings.Contains(text, part) {
			t.Errorf("no %s in %s", part, text)
		}
	}
	status, text = webGet(t, server.BaseURL()+"/api/doctor?sdk=nodejs", session)
	if status != http.StatusOK || !strings.Contains(text, `"action":"unsetAlias","alias":"lts"`) {
		t.Errorf("%d %s", status, text)
	}
}
