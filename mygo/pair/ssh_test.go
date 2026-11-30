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
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/pair"
	"github.com/version-fox/vfox-plus/mygo/state"
)

// Other devices list the SSH hosts of the computer and connect to them, and see
// why a host cannot be reached; they neither add nor remove them.
func TestWebSSHHosts(t *testing.T) {
	host := settings.SSHHost{ID: "ssh:0123456789ab", Name: "Build box", Destination: "me@build", Port: 2222}
	var place *testsupport.FakeEnvironment
	saved := settings.DefaultSettings()
	saved.SSHHosts = []settings.SSHHost{host}
	workspace := state.NewWorkspace(state.WorkspaceOptions{
		Runner: testsupport.FixtureRunner(), SettingsStore: settings.NewMemorySettingsStore(saved), Environment: map[string]string{"HOME": t.TempDir()},
		OS: "linux", Locator: vfox.NewVfoxLocator(map[string]string{}, func(path string) bool { return path == "/usr/bin/vfox" }),
		SSH: func(spec settings.SSHHost) env.Environment {
			place = testsupport.NewFakeEnvironment(env.Info{ID: spec.ID, Kind: env.KindSSH, Name: spec.Name, Detail: spec.Address()},
				testsupport.FixtureRunner(), t.TempDir())
			return place
		},
	})
	t.Cleanup(workspace.Dispose)
	workspace.Start()
	server := webServer(t, workspace.Local)
	session := webSession(t, server)
	route := func(rest string) string { return "/api/environments/" + url.PathEscape(host.ID) + rest }
	list := func() pair.EnvironmentDTO {
		t.Helper()
		status, body := webGet(t, server.BaseURL()+"/api/environments", session)
		if status != http.StatusOK {
			t.Fatalf("got %d: %s", status, body)
		}
		var environments pair.EnvironmentsDTO
		decodeJSON(t, body, &environments)
		if len(environments.Environments) != 2 {
			t.Fatalf("environments %+v", environments)
		}
		return environments.Environments[1]
	}
	if got := list(); !reflect.DeepEqual(got, pair.EnvironmentDTO{ID: host.ID, Kind: "ssh", Name: "Build box", Detail: "me@build:2222"}) {
		t.Fatalf("listed %+v", got)
	}
	// Nothing connects before a device asks to.
	status, body := webGet(t, server.BaseURL()+route("/inventory"), session)
	if status != http.StatusOK || !strings.Contains(body, `"availability":"stopped"`) || place.Starts() != 0 {
		t.Fatalf("%d %s, %d starts", status, body, place.Starts())
	}
	refused := &env.SSHError{Failure: env.SSHUnknownHostKey, Host: "me@build:2222", Command: "ssh -p 2222 me@build", Message: "Host key verification failed."}
	place.SetFailure(refused)
	status, body = webPost(t, server, session, route("/start"), "", "")
	if status != http.StatusBadGateway || !strings.Contains(body, "Connect once in a terminal to verify it: ssh -p 2222 me@build") {
		t.Fatalf("%d %s", status, body)
	}
	want := &pair.SSHFailureDTO{Reason: "unknownHostKey", Command: "ssh -p 2222 me@build", Message: "Host key verification failed."}
	if got := list(); !reflect.DeepEqual(got.Failure, want) || got.Running {
		t.Errorf("listed %+v %+v", got, got.Failure)
	}
	place.SetFailure(nil)
	if status, body = webPost(t, server, session, route("/start"), "", ""); status != http.StatusOK || !strings.Contains(body, `"running":true`) {
		t.Fatalf("%d %s", status, body)
	}
	if got := list(); got.Failure != nil || !got.Running || got.Vfox == nil || got.Vfox.Availability != "ready" {
		t.Errorf("connected %+v", got)
	}
	// A connected host that cannot be reached any more says why.
	place.SetFailure(&env.SSHError{Failure: env.SSHUnreachable, Host: "me@build:2222", Message: "Connection refused"})
	model, _ := workspace.Model(host.ID)
	model.Vfox.Check()
	if got := list(); got.Failure == nil || got.Failure.Reason != "unreachable" || !got.Running || got.Vfox.Availability != "broken" {
		t.Errorf("lost %+v", got)
	}
	place.SetFailure(&env.UnreachableError{Message: "vfox failed"})
	model.Vfox.Check()
	if got := list(); got.Failure != nil {
		t.Errorf("a host whose vfox fails is reached: %+v", got.Failure)
	}
	// The settings of the environment are its own; the hosts are the computer's
	// to change.
	if status, body := send(t, http.MethodPut, server.BaseURL()+route("/settings"), session,
		`{"vfoxExecutable":"/opt/vfox","sshHosts":[]}`, ""); status != http.StatusOK || !strings.Contains(body, `"vfoxExecutable":"/opt/vfox"`) {
		t.Errorf("settings: %d %s", status, body)
	}
	if got := workspace.Settings.Settings().SSHHosts; !reflect.DeepEqual(got, []settings.SSHHost{host}) {
		t.Errorf("hosts %+v", got)
	}
	if status, _ := webPost(t, server, session, "/api/environments", `{"destination":"x"}`, ""); status != http.StatusMethodNotAllowed {
		t.Errorf("adding a host: %d", status)
	}
}
