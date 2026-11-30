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
	"strings"
	"testing"
	"time"

	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/internal/fakemachine"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/pair"
	"github.com/version-fox/vfox-plus/mygo/state"
)

func TestWebInstallerInstallsTheReleaseThatItPlanned(t *testing.T) {
	releases := testsupport.VfoxReleases(t, "amd64", []byte("#!/bin/sh\n"), nil)
	home := t.TempDir()
	workspace := state.NewWorkspace(state.WorkspaceOptions{
		Runner: testsupport.FixtureRunner(), SettingsStore: settings.NewMemorySettingsStore(settings.DefaultSettings()),
		Environment: map[string]string{"HOME": home}, OS: "linux", FindInstalls: fakemachine.None,
		VfoxReleases: releases.URL + "/latest", HTTPClient: releases.Client(),
	})
	t.Cleanup(workspace.Dispose)
	workspace.Start()
	server := webServer(t, workspace.Local)
	session := webSession(t, server)
	url := server.BaseURL() + "/api/vfox/installer"
	if status, _ := webGet(t, url, ""); status != http.StatusUnauthorized {
		t.Errorf("without a session: %d", status)
	}
	read := func(wanted string) (pair.InstallerDTO, string) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for {
			status, text := webGet(t, url, session)
			var dto pair.InstallerDTO
			if status == http.StatusOK {
				decodeJSON(t, text, &dto)
			}
			if dto.Phase == wanted {
				return dto, text
			}
			if status != http.StatusOK || time.Now().After(deadline) {
				t.Fatalf("waiting for %s: %d %s", wanted, status, text)
			}
			time.Sleep(5 * time.Millisecond)
		}
	}
	planned, text := read("planned")
	if planned.Plan == nil || planned.Plan.Version != "1.1.0" || planned.Plan.Path != home+"/.local/bin/vfox" || planned.Plan.Replaces ||
		!strings.Contains(text, `"commands":[`) || planned.Progress != nil {
		t.Fatalf("%s", text)
	}
	for body, want := range map[string]int{"{}": http.StatusBadRequest, `{"version":"1.0.0"}`: http.StatusConflict} {
		if status, answer := webPost(t, server, session, "/api/vfox/installer", body, ""); status != want {
			t.Errorf("%s: %d %s", body, status, answer)
		}
	}
	if status, answer := webPost(t, server, session, "/api/vfox/installer", `{"version":"1.1.0"}`, "http://evil.example"); status == http.StatusAccepted {
		t.Errorf("from another origin: %d %s", status, answer)
	}
	if status, answer := webPost(t, server, session, "/api/vfox/installer", `{"version":"1.1.0"}`, ""); status != http.StatusAccepted {
		t.Fatalf("%d %s", status, answer)
	}
	if done, text := read("done"); done.Vfox.Availability != "ready" {
		t.Errorf("%s", text)
	}
}
