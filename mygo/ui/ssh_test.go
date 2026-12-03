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

package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/state"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// testSSHHosts make the environments of the SSH hosts of a test, which fail to
// connect as the test says for their destination.
type testSSHHosts struct {
	home string

	mu       sync.Mutex
	failures map[string]error
	made     map[string]*testsupport.FakeEnvironment
}

func newTestSSHHosts(t *testing.T) *testSSHHosts {
	return &testSSHHosts{home: t.TempDir(), failures: map[string]error{}, made: map[string]*testsupport.FakeEnvironment{}}
}

func (h *testSSHHosts) make(spec settings.SSHHost) env.Environment {
	h.mu.Lock()
	defer h.mu.Unlock()
	place := testsupport.NewFakeEnvironment(env.Info{
		ID: spec.ID, Kind: env.KindSSH, Name: spec.Name, Detail: spec.Address(), Instance: spec.Address() + spec.IdentityFile,
	}, testsupport.FixtureRunner(), h.home)
	if failure := h.failures[spec.Destination]; failure != nil {
		place.SetFailure(failure)
	}
	h.made[spec.Destination] = place
	return place
}

// of is the environment that was made for destination last.
func (h *testSSHHosts) of(destination string) *testsupport.FakeEnvironment {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.made[destination]
}

// fail makes the hosts of destination fail as failure says, or not at all.
func (h *testSSHHosts) fail(destination string, failure env.SSHFailure) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var err error
	if failure != "" {
		err = &env.SSHError{
			Failure: failure, Host: destination, Command: "ssh " + destination,
			Message: "No ED25519 host key is known for " + destination + " and you have requested strict checking.\nHost key verification failed.",
		}
	}
	if failure == "" {
		delete(h.failures, destination)
	} else {
		h.failures[destination] = err
	}
	if place := h.made[destination]; place != nil {
		place.SetFailure(err)
	}
}

// The SSH hosts of the tests: one with a port of its own, and one whose
// destination has no space to break at.
var (
	testBuild = settings.SSHHost{ID: "ssh:aaaaaaaaaaaa", Name: "Build box", Destination: "ci@build.example.com", Port: 2222}
	testData  = settings.SSHHost{ID: "ssh:bbbbbbbbbbbb", Name: "Data warehouse", Destination: "analytics-admin@data-warehouse-primary.internal.example.com"}
)

// sshApp is the application, started, with the hosts saved in its settings.
func sshApp(t *testing.T, width, height int, hosts ...settings.SSHHost) *testApp {
	t.Helper()
	saved := settings.DefaultSettings()
	saved.SSHHosts = hosts
	ta := newTestApp(t, testsupport.FixtureRunner(), width, height, settings.NewMemorySettingsStore(saved))
	ta.start()
	return ta
}

// field is the text field called name.
func (ta *testApp) field(name string) *kit.Node {
	ta.t.Helper()
	n, ok := ta.find(kit.RoleTextField, name)
	if !ok {
		ta.t.Fatalf("no field %q: %q", name, ta.texts())
	}
	return n
}

func TestAnSSHHostIsAddedFromTheSettings(t *testing.T) {
	ta := sshApp(t, windowWidth, windowHeight)
	if ta.app.environmentsShown() {
		t.Fatal("one environment has no switcher")
	}
	ta.openSettings()
	ta.reveal(kit.RoleListItem, "Add SSH host")
	ta.mustText("Linux and macOS machines")
	ta.item("Add SSH host")
	ta.mustText("Add SSH host")
	// What ssh would take for an option, or a shell for more, is refused.
	ta.fill(ta.field("Destination"), "-oProxyCommand=sh", true)
	ta.mustText("Use a host, user@host or a name of ~/.ssh/config")
	ta.fill(ta.field("Destination"), "ci@build.example.com", false)
	if ta.text("Use a host, user@host or a name of ~/.ssh/config") {
		t.Error("the problem stays after a change")
	}
	for _, port := range []string{"0", "70000", "ssh"} {
		ta.fill(ta.field("Port"), port, true)
		ta.mustText("Use a port from 1 to 65535")
	}
	ta.fill(ta.field("Port"), "2222", false)
	for _, identity := range []string{"id_ed25519", "~/%h", "~/${USER}"} {
		ta.fill(ta.field("Identity file"), identity, true)
		ta.mustText("Use a full path or one starting with ~, without % or variables")
	}
	ta.desktop.chosen = "/home/me/.ssh/build"
	ta.button("Browse…")
	ta.until("the chosen identity file", func() bool { return ta.field("Identity file").Text == "/home/me/.ssh/build" })
	if asked := ta.desktop.asked[len(ta.desktop.asked)-1]; asked.Title != "Choose the identity file" || !strings.HasSuffix(asked.Initial, ".ssh") {
		t.Errorf("asked %+v", asked)
	}
	ta.button("Add")
	hosts := ta.app.workspace.Settings.Settings().SSHHosts
	if len(hosts) != 1 || hosts[0].Name != "build.example.com" || hosts[0].Destination != "ci@build.example.com" ||
		hosts[0].Port != 2222 || hosts[0].IdentityFile != "/home/me/.ssh/build" || !strings.HasPrefix(hosts[0].ID, "ssh:") {
		t.Fatalf("saved %+v", hosts)
	}
	ta.mustText("build.example.com added")
	ta.mustText("ci@build.example.com:2222")
	if !ta.app.environmentsShown() || ta.ssh.of("ci@build.example.com").Starts() != 0 {
		t.Fatal("the host is listed, and not connected to")
	}
	// The snack bar offers to connect, which shows its pages.
	ta.button("Connect")
	ta.until("the host to be ready", func() bool { return ta.app.model().Vfox.Availability() == state.VfoxReady })
	if ta.app.model().ID() != hosts[0].ID || ta.ssh.of("ci@build.example.com").Starts() != 1 {
		t.Errorf("shown %q", ta.app.model().ID())
	}
}

func TestTheHostsOfTheConfigurationOfSSHAreSuggested(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".ssh"), 0o700); err != nil {
		t.Fatal(err)
	}
	config := "Host build build-2\nHost *.lan\nHost db\n"
	if err := os.WriteFile(filepath.Join(home, ".ssh", "config"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	ta := newTestAppAt(t, home, "linux", testsupport.FixtureRunner(), windowWidth, windowHeight, settings.NewMemorySettingsStore(settings.DefaultSettings()))
	ta.start()
	ta.app.addSSHHost()
	ta.until("the suggestions", func() bool { return ta.text("In ~/.ssh/config") })
	ta.settle()
	ta.snapshot("ssh-add")
	for _, alias := range []string{"build", "build-2", "db"} {
		if _, ok := ta.find(kit.RoleButton, alias); !ok {
			t.Fatalf("%s is not suggested: %q", alias, ta.texts())
		}
	}
	// Typing narrows the suggestions down; one that is chosen fills the field.
	ta.fill(ta.field("Destination"), "bui", false)
	if _, ok := ta.find(kit.RoleButton, "db"); ok {
		t.Error("db does not hold what is typed")
	}
	ta.button("build-2")
	if got := ta.field("Destination").Text; got != "build-2" {
		t.Errorf("destination %q", got)
	}
	// All are offered again for a name that is chosen.
	if _, ok := ta.find(kit.RoleButton, "db"); !ok {
		t.Error("the others are offered once one is chosen")
	}
	ta.fill(ta.field("Name"), "Second builder", true)
	if hosts := ta.app.workspace.Settings.Settings().SSHHosts; len(hosts) != 1 || hosts[0].Destination != "build-2" || hosts[0].Name != "Second builder" || hosts[0].Port != 0 {
		t.Errorf("saved %+v", hosts)
	}
}

func TestAnSSHHostIsEditedAndRemovedFromTheSettings(t *testing.T) {
	ta := sshApp(t, windowWidth, windowHeight, testBuild, testData)
	ta.show(testBuild.ID)
	ta.until("the host to be asked about", func() bool { return ta.app.model().Vfox.Availability() == state.VfoxStopped })
	ta.button("Settings")
	ta.reveal(kit.RoleButton, "Actions for Build box")
	ta.click(kit.RoleButton, "Actions for Build box")
	ta.click(kit.RoleMenuItem, "Edit")
	ta.mustText("Edit Build box")
	if got := ta.field("Port").Text; got != "2222" {
		t.Errorf("port %q", got)
	}
	ta.fill(ta.field("Name"), "Builder", false)
	ta.button("Save")
	if host, ok := ta.app.workspace.Settings.Settings().SSHHost(testBuild.ID); !ok || host.Name != "Builder" || host.Port != 2222 {
		t.Fatalf("saved %+v %v", host, ok)
	}
	ta.mustText("vfox in Builder")
	ta.reveal(kit.RoleButton, "Actions for Builder")
	ta.click(kit.RoleButton, "Actions for Builder")
	ta.click(kit.RoleMenuItem, "Remove")
	ta.mustText("Remove Builder?")
	ta.button("Cancel")
	if len(ta.app.workspace.Settings.Settings().SSHHosts) != 2 {
		t.Fatal("cancelled")
	}
	ta.reveal(kit.RoleButton, "Actions for Builder")
	ta.click(kit.RoleButton, "Actions for Builder")
	ta.click(kit.RoleMenuItem, "Remove")
	ta.button("Remove")
	if hosts := ta.app.workspace.Settings.Settings().SSHHosts; len(hosts) != 1 || hosts[0] != testData {
		t.Fatalf("left %+v", hosts)
	}
	// The pages were of the removed host.
	if !ta.app.model().Local() || !ta.ssh.of(testBuild.Destination).Forgotten() {
		t.Errorf("shown %q", ta.app.model().ID())
	}
}

func TestAnSSHHostIsConnectedToOnRequest(t *testing.T) {
	ta := sshApp(t, windowWidth, windowHeight, testBuild)
	ta.switcher("This computer")
	for _, text := range []string{"Build box", "SSH host · ci@build.example.com:2222", "Not connected", "Connect"} {
		ta.mustText(text)
	}
	ta.click(kit.RoleListItem, "Build box")
	ta.until("the host to be seen unconnected", func() bool { return ta.app.model().Vfox.Availability() == state.VfoxStopped })
	ta.settle()
	ta.mustText("Build box is not connected")
	ta.snapshot("ssh-not-connected")
	place := ta.ssh.of(testBuild.Destination)
	if place.Starts() != 0 || place.Connections() == 0 {
		t.Fatalf("%d starts, %d connections", place.Starts(), place.Connections())
	}
	ta.ssh.fail(testBuild.Destination, env.SSHUnknownHostKey)
	ta.button("Connect")
	ta.until("the failure", func() bool { return ta.text("Cannot connect to Build box") })
	ta.settle()
	ta.mustText("Its host key is not known yet. Connect once in a terminal to check and accept it:")
	ta.mustText("ssh ci@build.example.com")
	// The page says it all: no snack bar repeats it.
	if ta.text("Cannot connect to Build box: Unknown host key") {
		t.Error("a snack bar repeats the page")
	}
	ta.snapshot("ssh-failure")
	ta.button("Copy")
	if got := ta.desktop.copied[len(ta.desktop.copied)-1]; got != "ssh ci@build.example.com" {
		t.Errorf("copied %q", got)
	}
	// What ssh said is behind Details.
	if _, ok := ta.textWith("No ED25519"); ok {
		t.Error("the details are shown unasked")
	}
	ta.button("Details")
	ta.mustTextWith("No ED25519 host key is known for ci@build.example.com")
	ta.button("Details")
	if _, ok := ta.textWith("No ED25519"); ok {
		t.Error("the details stay")
	}
	// The switcher says the failure too.
	if _, ok := ta.find(kit.RoleButton, "Build box, Unknown host key"); !ok {
		t.Errorf("the switcher: %q", ta.texts())
	}
	// The host is edited from the page that says why it failed.
	ta.button("Edit")
	ta.mustText("Edit Build box")
	ta.button("Cancel")
	ta.ssh.fail(testBuild.Destination, "")
	ta.button("Connect")
	ta.until("the host to be ready", func() bool { return ta.app.model().Vfox.Availability() == state.VfoxReady })
	ta.until("its SDKs", func() bool { return ta.app.model().Installed.HasValue() })
	ta.settle()
	ta.mustText("vfox 1.1.0 · /usr/local/bin/vfox")
	// A connected host that cannot be reached any more says so, and is tried again.
	ta.ssh.fail(testBuild.Destination, env.SSHUnreachable)
	go ta.app.model().Vfox.Check()
	ta.until("the host to be lost", func() bool { return ta.text("Check its address, the network and that an SSH server runs there.") })
	ta.settle()
	if _, ok := ta.find(kit.RoleButton, "Build box, Unreachable"); !ok {
		t.Errorf("the switcher: %q", ta.texts())
	}
	ta.ssh.fail(testBuild.Destination, "")
	ta.button("Retry")
	ta.until("the host to be ready again", func() bool { return ta.app.model().Vfox.Availability() == state.VfoxReady })
}

// A connection that fails while the pages show another environment is told in a
// snack bar.
func TestAFailedConnectionIsToldWhereNoPageSaysIt(t *testing.T) {
	ta := sshApp(t, windowWidth, windowHeight, testBuild)
	ta.ssh.fail(testBuild.Destination, env.SSHUnreachable)
	ta.switcher("This computer")
	ta.button("Connect")
	ta.until("the snack bar", func() bool { return ta.text("Cannot connect to Build box: Unreachable") })
	if _, ok := ta.find(kit.RoleListItem, "Build box"); !ok {
		t.Error("the dialog stays")
	}
	ta.mustText("Unreachable")
}

// The failures of SSH say what to do, each in its own words; the command that
// connects in a terminal is shown where it helps.
func TestEachFailureOfSSHSaysWhatToDo(t *testing.T) {
	for failure, want := range map[env.SSHFailure]struct {
		short   string
		text    string
		command bool
	}{
		env.SSHAuthentication: {"Sign-in failed", "The host refused the sign-in. Check the password or verification response, or configure an SSH key or agent, then retry:", true},
		env.SSHChangedHostKey: {"Host key changed", "Its host key changed: someone may be in the way, or it was reinstalled. Check it in a terminal:", true},
		env.SSHUnsupported:    {"Unsupported system", "vfox+ manages Linux and macOS over SSH, not Windows or other systems.", false},
		env.SSHNoClient:       {"ssh not found", "Install the OpenSSH client on this computer, then try again.", false},
		env.SSHFailed:         {"Connection failed", "ssh failed. The details say why.", true},
	} {
		ta := sshApp(t, windowWidth, windowHeight, testBuild)
		ta.ssh.fail(testBuild.Destination, failure)
		ta.show(testBuild.ID)
		ta.button("Connect")
		ta.until("the failure "+want.short, func() bool { return ta.text(want.text) })
		ta.settle()
		if got := ta.text("ssh ci@build.example.com"); got != want.command {
			t.Errorf("%s: the command is shown %v", failure, got)
		}
		if text, health := ta.app.environmentState(ta.app.environmentInfo(ta.app.model()), ta.app.model()); text != want.short || health != kit.HealthError {
			t.Errorf("%s: %q %v", failure, text, health)
		}
	}
}

func TestSSHAuthenticationDialogMasksAndDoesNotSaveTheAnswer(t *testing.T) {
	ta := sshApp(t, windowWidth, windowHeight, testBuild)
	response := ""
	answer := ""
	submitted := false
	ta.app.env.ShowDialog("ssh-auth-test", func(k kit.Ctx, closeDialog func()) kit.DialogSpec {
		spec := ta.app.sshAuthDialog(k, env.SSHAuthPrompt{Host: testBuild.Name, Text: "Verification code:", Kind: env.SSHAuthSecret}, &response, func(value string) {
			answer, submitted = value, true
		}, closeDialog)
		spec.OnClose = func() {
			if !submitted {
				answer = "cancelled"
			}
		}
		return spec
	})
	ta.frame()
	ta.mustText("Verification code:")
	ta.fill(ta.field("Password or verification code"), "123456", false)
	field := ta.field("Password or verification code")
	if field.Value() == "123456" || field.Text == "123456" || ta.text("123456") {
		t.Fatal("the response is masked from the field registry and screen text")
	}
	ta.button("Continue")
	if answer != "123456" || !submitted {
		t.Fatalf("submitted %t, answer %q", submitted, answer)
	}
	if strings.Contains(fmt.Sprint(ta.app.workspace.Settings.Settings()), "123456") {
		t.Fatal("the response is not kept in settings")
	}
}

func TestTheDialogOfTheEnvironmentsAddsAHost(t *testing.T) {
	ta := sshApp(t, windowWidth, windowHeight, testBuild)
	ta.switcher("This computer")
	ta.button("Add SSH host")
	if _, ok := ta.find(kit.RoleListItem, "This computer"); ok {
		t.Error("the dialog of the environments gives way to that of the host")
	}
	ta.fill(ta.field("Destination"), "me@db", true)
	if hosts := ta.app.workspace.Settings.Settings().SSHHosts; len(hosts) != 2 || hosts[1].Destination != "me@db" {
		t.Errorf("saved %+v", hosts)
	}
}

func TestANarrowWindowNamesAnSSHHost(t *testing.T) {
	ta := sshApp(t, 412, 800, testData)
	ta.button("Switch environment")
	ta.click(kit.RoleListItem, "Data warehouse")
	ta.until("the host to be seen unconnected", func() bool { return ta.app.model().Vfox.Availability() == state.VfoxStopped })
	ta.settle()
	ta.snapshot("ssh-compact")
	ta.mustText("Not connected")
	ta.button("Connect")
	ta.until("the host to be ready", func() bool { return ta.app.model().Vfox.Availability() == state.VfoxReady })
}
