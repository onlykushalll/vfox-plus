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

package fakemachine_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/profile"
	"github.com/version-fox/vfox-plus/mygo/core/profile/profiletest"
	"github.com/version-fox/vfox-plus/mygo/internal/fakemachine"
)

// The machine of the pictures has SDKs of every official plugin.
func TestEveryOfficialPluginFindsAnSDKOfTheMachine(t *testing.T) {
	for _, goos := range []string{"linux", "windows"} {
		root := t.TempDir()
		if err := fakemachine.Write(root, goos); err != nil {
			t.Fatal(err)
		}
		platform := profile.Platform{OS: goos, Arch: "amd64"}
		rules := profiletest.Registry(t, platform).Installs()
		_, found, err := fakemachine.Finder(root, goos, env.LocalID)(env.LocalID, rules)
		if err != nil {
			t.Fatal(err)
		}
		plugins := map[string]bool{}
		var lines []string
		for _, install := range found {
			plugins[install.Plugin] = true
			lines = append(lines, fmt.Sprintf("%s %s %s %s %v", install.Plugin, strings.Join(install.Sources, "+"), install.Version, install.Path, install.Shared))
		}
		t.Logf("%s:\n%s", goos, strings.Join(lines, "\n"))
		for plugin := range rules {
			if !plugins[plugin] && (goos == "linux" || plugin != "kotlin" && plugin != "groovy" && plugin != "etcd" && plugin != "elixir" && plugin != "dart") {
				t.Errorf("%s: no SDK of %s", goos, plugin)
			}
		}
		if _, other, err := fakemachine.Finder(root, goos, env.LocalID)("wsl:x", rules); other != nil || err != nil {
			t.Errorf("another environment: %+v %v", other, err)
		}
	}
}
