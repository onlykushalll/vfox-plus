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

package env_test

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/version-fox/vfox-plus/mygo/core/env"
)

// write writes a file of the home with its directories.
func write(t *testing.T, home, name, content string) {
	t.Helper()
	path := filepath.Join(home, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestTheHostsOfTheConfigurationOfSSHAreSuggested(t *testing.T) {
	home := t.TempDir()
	absolute := filepath.ToSlash(filepath.Join(home, "elsewhere", "team"))
	write(t, home, ".ssh/config", "\uFEFF# my hosts\r\n"+
		"Include conf.d/*.conf ~/more\r\n"+
		"Include \""+absolute+"\" %h ${HOME}/x ~other/y missing\n"+
		"Host build build.example.com *.lan !secret db?  # a comment\n"+
		"  HostName 10.0.0.2\n"+
		"host=staging\n"+
		"HOST = \"quoted\" me@host -oProxy a;b\n"+
		"Match host *.example.com\n"+
		"Hostname ignored\n"+
		"Host build\n"+
		"Include config\n")
	write(t, home, ".ssh/conf.d/b.conf", "Host from-b\n")
	write(t, home, ".ssh/conf.d/a.conf", "Host from-a\n")
	write(t, home, ".ssh/conf.d/c.txt", "Host not-included\n")
	write(t, home, "more", "Host from-home\n")
	write(t, home, "elsewhere/team", "Host from-team\nInclude ~/loop\n")
	write(t, home, "loop", "Host from-loop\nInclude ~/loop\n")
	environment := map[string]string{"HOME": home, "USERPROFILE": ""}
	want := []string{"from-a", "from-b", "from-home", "from-team", "from-loop", "build", "build.example.com", "staging", "quoted"}
	if got := env.SSHConfigAliases(runtime.GOOS, environment); !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	// Windows has the home of USERPROFILE.
	if got := env.SSHConfigAliases("windows", map[string]string{"HOME": t.TempDir(), "USERPROFILE": home}); !reflect.DeepEqual(got, want) {
		t.Errorf("windows: %q", got)
	}
}

func TestAMachineWithoutAConfigurationOfSSHSuggestsNothing(t *testing.T) {
	for _, environment := range []map[string]string{nil, {"HOME": t.TempDir()}} {
		if got := env.SSHConfigAliases("linux", environment); len(got) != 0 {
			t.Errorf("%v: %q", environment, got)
		}
	}
	// A folder is not read as a file, and a large configuration is read in part.
	home := t.TempDir()
	write(t, home, ".ssh/config/nested", "Host x\n")
	if got := env.SSHConfigAliases("linux", map[string]string{"HOME": home}); len(got) != 0 {
		t.Errorf("a folder: %q", got)
	}
	home = t.TempDir()
	var many strings.Builder
	for i := range 1000 {
		many.WriteString("Host h" + strconv.Itoa(i) + "\n")
	}
	write(t, home, ".ssh/config", many.String())
	if got := env.SSHConfigAliases("linux", map[string]string{"HOME": home}); len(got) != 500 || got[499] != "h499" {
		t.Errorf("%d names", len(got))
	}
}
