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
	"testing"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/internal/fakemachine"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/state"
)

// The web page reads the pictures again on every change that it is told of, which
// the load of a list that fails is: it is not run again at once.
func TestTheSceneDoesNotReadAListThatFailedAgainAtOnce(t *testing.T) {
	runner := testsupport.FixtureRunner().On("list", core.ProcessOutput{ExitCode: 1, Stderr: "broken config\n"})
	workspace := state.NewWorkspace(state.WorkspaceOptions{
		Runner: runner, SettingsStore: settings.NewMemorySettingsStore(settings.DefaultSettings()),
		Environment: map[string]string{"HOME": t.TempDir()}, OS: "linux",
		Locator:      vfox.NewVfoxLocator(map[string]string{}, func(path string) bool { return path == "/usr/bin/vfox" }),
		Discover:     testsupport.Discover(),
		FindInstalls: fakemachine.None,
	})
	t.Cleanup(workspace.Dispose)
	workspace.Start()
	<-workspace.Discover()
	server := webServer(t, workspace.Local)
	session := webSession(t, server)
	before := len(runner.Calls("list"))
	for range 3 {
		if status, text := webGet(t, server.BaseURL()+"/api/scene", session); status != http.StatusOK {
			t.Fatalf("%d %s", status, text)
		}
	}
	if got := len(runner.Calls("list")) - before; got != 1 {
		t.Errorf("vfox list ran %d times for 3 reads of the scene, want once", got)
	}
}
