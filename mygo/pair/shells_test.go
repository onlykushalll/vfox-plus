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
	"context"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/profile"
	"github.com/version-fox/vfox-plus/mygo/core/profile/profiletest"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/core/shells"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/internal/fakemachine"
	"github.com/version-fox/vfox-plus/mygo/internal/fakeshells"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/pair"
	"github.com/version-fox/vfox-plus/mygo/state"
)

// readShells asks for the shells until they were looked for.
func readShells(t *testing.T, url, session string) (pair.ShellsDTO, string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		status, text := webGet(t, url, session)
		if status != http.StatusOK {
			t.Fatalf("%d %s", status, text)
		}
		var found pair.ShellsDTO
		decodeJSON(t, text, &found)
		if found.Loaded && !found.Loading {
			return found, text
		}
		if time.Now().After(deadline) {
			t.Fatalf("no shells: %s", text)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// Other devices see the shells of the computer and of the environments that run,
// and look again when they ask to; they activate none.
func TestWebShells(t *testing.T) {
	finder := fakeshells.On("windows")
	container := testsupport.NewFakeEnvironment(env.Info{ID: "container:cccccccccccc", Kind: env.KindContainer, Name: "box"},
		testsupport.FixtureRunner(), t.TempDir())
	workspace := state.NewWorkspace(state.WorkspaceOptions{
		Runner: testsupport.FixtureRunner(), SettingsStore: settings.NewMemorySettingsStore(settings.DefaultSettings()),
		Environment: map[string]string{"HOME": t.TempDir()}, OS: "windows", Profiles: profiletest.Registry(t, profile.CurrentPlatform()),
		Locator:      vfox.NewVfoxLocator(map[string]string{}, func(path string) bool { return path == "/usr/bin/vfox" }),
		Discover:     testsupport.Discover(container),
		Shells:       func(string) shells.Finder { return finder },
		FindInstalls: fakemachine.None,
	})
	t.Cleanup(workspace.Dispose)
	workspace.Start()
	<-workspace.Discover()
	server := webServer(t, workspace.Local)
	session := webSession(t, server)
	url := server.BaseURL() + "/api/shells"
	if status, _ := webGet(t, url, ""); status != http.StatusUnauthorized {
		t.Errorf("without a session: %d", status)
	}
	if status, _ := webPost(t, server, session, "/api/shells", "{}", ""); status != http.StatusMethodNotAllowed {
		t.Errorf("a POST: %d", status)
	}
	found, text := readShells(t, url, session)
	if len(found.Shells) != 5 || found.Shells[0].Family != shells.FamilyPowerShell || found.Error != "" {
		t.Fatalf("%s", text)
	}
	// What the computer lacks is a list of its own, which a client that knows
	// nothing of it does not read, and none of its shells.
	if !reflect.DeepEqual(found.Available, fakeshells.Available("windows")) || len(found.Available) == 0 {
		t.Errorf("%s", text)
	}
	for _, want := range []string{
		`"available":[`, `"id":"clink"`, `"url":"https://chrisant996.github.io/clink/"`,
		`"commands":["winget install --id chrisant996.Clink -e"]`, `"notes":[{"kind":"minimumVersion","value":"1.3.10"}]`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("no %s in %s", want, text)
		}
	}
	for _, shell := range found.Shells {
		if shell.State == "" || shell.ID == "" {
			t.Errorf("a shell without a state or an ID: %+v", shell)
		}
	}
	finder.Fail(context.DeadlineExceeded)
	_, _ = webGet(t, url+"?refresh=true", session)
	deadline := time.Now().Add(5 * time.Second)
	for {
		_, text = webGet(t, url, session)
		var again pair.ShellsDTO
		decodeJSON(t, text, &again)
		if again.Error != "" && again.Loaded && len(again.Shells) == 5 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("a failed look keeps what was found: %s", text)
		}
		time.Sleep(5 * time.Millisecond)
	}
	// An environment that does not run is not looked into.
	status, text := webGet(t, server.BaseURL()+"/api/environments/container%3Acccccccccccc/shells?refresh=true", session)
	var inside pair.ShellsDTO
	decodeJSON(t, text, &inside)
	if status != http.StatusOK || inside.Loaded || inside.Loading || len(inside.Shells) != 0 || container.Starts() != 0 ||
		!strings.Contains(text, `"available":[]`) {
		t.Errorf("%d %s", status, text)
	}
}
