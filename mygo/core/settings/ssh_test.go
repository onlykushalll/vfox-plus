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

package settings_test

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/version-fox/vfox-plus/mygo/core/settings"
)

// Nothing that ssh or a shell would read as something else than a destination
// passes: ssh gets the destination as it is.
func TestDestinationsOfSSHAreValidated(t *testing.T) {
	for _, valid := range []string{
		"build", "build-box", "host.example.com", "me@host", "me.name@10.0.0.2", "user@example.com@host", `DOMAIN\me@host`,
		"me@::1", "fe80::1%eth0", "my_alias", "web+db", "主机", "用户@host",
	} {
		if !settings.ValidDestination(valid) {
			t.Errorf("%q is a destination", valid)
		}
	}
	for _, invalid := range []string{
		"", "-oProxyCommand=sh", "me@-oProxyCommand=sh", "-me@host", "me@", "@host", "ho st", "host\n", "host;id",
		"host&", "$(id)", "`id`", "host|x", "me;id@host", "me@host:22/x", "ssh://me@host", "[::1]", "me\\@host", "h'ost",
		`h"ost`, "a<b", "a>b", "a*", "a?", "!a", "a(b)", "a{b}", "a#b", "a=b", "a,b", strings.Repeat("a", 321), "host\x00", "\xff",
	} {
		if settings.ValidDestination(invalid) {
			t.Errorf("%q is no destination", invalid)
		}
	}
}

func TestPortsAndIdentityFilesOfSSHAreValidated(t *testing.T) {
	for port, want := range map[int]bool{0: true, 1: true, 22: true, 65535: true, -1: false, 65536: false} {
		if settings.ValidSSHPort(port) != want {
			t.Errorf("port %d: %v", port, !want)
		}
	}
	for path, want := range map[string]bool{
		"": true, "~/.ssh/id_ed25519": true, `C:\Users\me\.ssh\id`: true, "/home/me/a key": true,
		"-i": false, "a\nb": false, strings.Repeat("a", 4097): false, "/keys/%h": false, "${HOME}/key": false, "/keys/$a": true,
	} {
		if settings.ValidIdentityFile(path) != want {
			t.Errorf("identity file %q: %v", path, !want)
		}
	}
	for name, want := range map[string]bool{"Build box": true, "构建机": true, "": false, "a\tb": false, strings.Repeat("长", 129): false} {
		if settings.ValidSSHName(name) != want {
			t.Errorf("name %q: %v", name, !want)
		}
	}
}

func TestTheIDsOfSSHHostsAreTheirOwn(t *testing.T) {
	first, second := settings.NewSSHHostID(), settings.NewSSHHostID()
	if first == second || !regexp.MustCompile(`^ssh:[0-9a-f]{12}$`).MatchString(first) {
		t.Errorf("%q %q", first, second)
	}
}

func TestTheAddressOfAnSSHHost(t *testing.T) {
	for _, c := range []struct {
		host settings.SSHHost
		want string
	}{
		{settings.SSHHost{Destination: "build"}, "build"},
		{settings.SSHHost{Destination: "me@build", Port: 2222}, "me@build:2222"},
		{settings.SSHHost{Destination: "me@::1", Port: 2222}, "me@[::1]:2222"},
		{settings.SSHHost{Destination: "::1"}, "::1"},
	} {
		if got := c.host.Address(); got != c.want {
			t.Errorf("%+v: %q, want %q", c.host, got, c.want)
		}
	}
}

func TestSettingsKeepTheSSHHosts(t *testing.T) {
	parsed := settings.SettingsFromJSON(decode(t, `{"sshHosts":[
		{"id":"ssh:aaaaaaaaaaaa","name":"Build box","destination":"me@build","port":2222,"identityFile":"~/.ssh/build"},
		{"id":"ssh:bbbbbbbbbbbb","destination":"me@db"},
		{"id":"ssh:aaaaaaaaaaaa","name":"again","destination":"other"},
		{"id":"wsl:Ubuntu","name":"not ssh","destination":"x"},
		{"id":"ssh:cccccccccccc","name":"option","destination":"-oProxyCommand=sh"},
		{"id":"ssh:dddddddddddd","name":"port","destination":"x","port":2.5},
		{"id":"ssh:eeeeeeeeeeee","name":"far","destination":"x","port":70000},
		{"id":"ssh:","name":"empty","destination":"x"},
		{"id":"ssh:a/b","name":"slash","destination":"x"},
		"text", 3
	],"environments":{"ssh:aaaaaaaaaaaa":{"vfoxExecutable":"/opt/vfox"}}}`))
	want := []settings.SSHHost{
		{ID: "ssh:aaaaaaaaaaaa", Name: "Build box", Destination: "me@build", Port: 2222, IdentityFile: "~/.ssh/build"},
		{ID: "ssh:bbbbbbbbbbbb", Name: "db", Destination: "me@db"},
	}
	if !reflect.DeepEqual(parsed.SSHHosts, want) {
		t.Fatalf("got %+v", parsed.SSHHosts)
	}
	raw, err := json.Marshal(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if text := string(raw); !strings.Contains(text, `"sshHosts":[{"id":"ssh:aaaaaaaaaaaa","name":"Build box","destination":"me@build","port":2222,"identityFile":"~/.ssh/build"},{"id":"ssh:bbbbbbbbbbbb","name":"db","destination":"me@db"}]`) ||
		strings.Index(text, `"environments"`) > strings.Index(text, `"sshHosts"`) {
		t.Errorf("written %s", text)
	}
	if got := settings.SettingsFromJSON(decode(t, string(raw))); !got.Equal(parsed) {
		t.Errorf("read again %+v", got.SSHHosts)
	}
	if got, ok := parsed.SSHHost("ssh:bbbbbbbbbbbb"); !ok || got.Destination != "me@db" {
		t.Errorf("the second host: %+v %v", got, ok)
	}
	if _, ok := parsed.SSHHost("ssh:missing"); ok {
		t.Error("a host that is not there")
	}
	// A copy changes on its own.
	changed := parsed.Clone()
	host := changed.SSHHosts[0]
	host.Name = "Renamed"
	changed.SetSSHHost(host)
	changed.SetSSHHost(settings.SSHHost{ID: "ssh:ffffffffffff", Name: "new", Destination: "new"})
	if changed.Equal(parsed) || parsed.SSHHosts[0].Name != "Build box" || len(changed.SSHHosts) != 3 || changed.SSHHosts[0].Name != "Renamed" {
		t.Errorf("changed %+v, was %+v", changed.SSHHosts, parsed.SSHHosts)
	}
	// Removing a host removes the settings of its environment with it.
	changed.RemoveSSHHost("ssh:aaaaaaaaaaaa")
	if len(changed.SSHHosts) != 2 || !changed.Environment("ssh:aaaaaaaaaaaa").IsEmpty() || parsed.Environment("ssh:aaaaaaaaaaaa").VfoxExecutable == "" {
		t.Errorf("removed %+v %+v", changed.SSHHosts, changed.Environments)
	}
	changed.RemoveSSHHost("ssh:bbbbbbbbbbbb")
	changed.RemoveSSHHost("ssh:ffffffffffff")
	if raw, err := json.Marshal(changed); err != nil || strings.Contains(string(raw), "sshHosts") {
		t.Errorf("no host is written: %s %v", raw, err)
	}
}

func TestMachinesOfSSHHostsCompare(t *testing.T) {
	host := settings.SSHHost{ID: "ssh:a", Name: "a", Destination: "me@a", Port: 1, IdentityFile: "k"}
	renamed := host
	renamed.Name = "b"
	if !host.SameMachine(renamed) {
		t.Error("a new name is the same machine")
	}
	for _, change := range []func(*settings.SSHHost){
		func(h *settings.SSHHost) { h.Destination = "me@b" },
		func(h *settings.SSHHost) { h.Port = 2 },
		func(h *settings.SSHHost) { h.IdentityFile = "" },
	} {
		other := host
		change(&other)
		if host.SameMachine(other) {
			t.Errorf("%+v is another machine than %+v", other, host)
		}
	}
}
