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

package core_test

import (
	"testing"

	core "github.com/version-fox/vfox-plus/mygo/core"
)

// Windows takes the names of variables whatever their case, and other systems do
// not.
func TestVariable(t *testing.T) {
	environment := map[string]string{"Path": `C:\tools`, "SYSTEMROOT": `C:\Windows`, "HOME": "/home/me"}
	for _, c := range []struct{ goos, name, want string }{
		{"windows", "PATH", `C:\tools`},
		{"windows", "SystemRoot", `C:\Windows`},
		{"windows", "HOME", "/home/me"},
		{"windows", "ProgramFiles", ""},
		{"linux", "Path", `C:\tools`},
		{"linux", "PATH", ""},
		{"darwin", "home", ""},
	} {
		if got := core.Variable(c.goos, environment, c.name); got != c.want {
			t.Errorf("%s %s: %q, want %q", c.goos, c.name, got, c.want)
		}
	}
	// The variable of the very name counts first.
	if got := core.Variable("windows", map[string]string{"PATH": "a", "Path": "b"}, "Path"); got != "b" {
		t.Errorf("got %q", got)
	}
}
