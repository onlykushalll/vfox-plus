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

package state

import (
	"maps"
	"testing"
)

// The package managers of Homebrew are looked for where it installs them, also where the PATH leaves them out.
func TestWithHomebrew(t *testing.T) {
	for _, c := range []struct {
		goos string
		path string
		want string
	}{
		{"darwin", "/usr/bin:/bin", "/usr/bin:/bin:/opt/homebrew/bin:/usr/local/bin"},
		{"darwin", "", "/opt/homebrew/bin:/usr/local/bin"},
		{"linux", "/usr/bin", "/usr/bin:/home/linuxbrew/.linuxbrew/bin"},
		{"windows", `C:\Windows`, `C:\Windows`},
	} {
		environment := map[string]string{"PATH": c.path}
		original := maps.Clone(environment)
		if got := withHomebrew(c.goos, environment)["PATH"]; got != c.want || !maps.Equal(environment, original) {
			t.Errorf("%s: %q, want %q, from %v", c.goos, got, c.want, environment)
		}
	}
}
