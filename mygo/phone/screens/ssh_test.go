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

package screens

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
)

const (
	envBuild   = "ssh:0123456789ab"
	envStaging = "ssh:ba9876543210"
)

// buildCommand connects to the host that the computer cannot reach in a terminal.
const buildCommand = "ssh -p 2222 ci@build.example.com"

// withSSHHosts gives the computer an SSH host whose connection it refuses, for the
// key of the host, and one that it connects to.
func (fd *pairDesktop) withSSHHosts() *pairDesktop {
	fd.environments = []remote.Environment{
		{ID: remote.LocalEnvironment, Kind: remote.EnvironmentLocal, Running: true},
		{ID: envBuild, Kind: remote.EnvironmentSSH, Name: "Build box", Detail: "ci@build.example.com:2222"},
		{ID: envStaging, Kind: remote.EnvironmentSSH, Name: "staging", Detail: "deploy@staging.example.com"},
	}
	fd.inventories = map[string]string{
		envBuild:   envInventory("", "stopped", ""),
		envStaging: envInventory("", "stopped", ""),
	}
	fd.unreached = map[string]remote.SSHFailure{
		envBuild: {Reason: remote.SSHUnknownHostKey, Command: buildCommand, Message: "Host key verification failed."},
	}
	return fd
}

// chooseEnvironment chooses the environment named name in the dialog of the
// environments.
func chooseEnvironment(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	envClick(t, tt, i18n.TextIn(i18n.English, "envSwitch"))
	envClick(t, tt, name)
}

// An SSH host says that it is not connected, in the dialog and in place of the tab,
// and the computer connects to it only on the user's button.
func TestAnSSHHostConnectsOnlyOnRequest(t *testing.T) {
	fd := newPairDesktop(t).withSSHHosts()
	tt := overviewPaired(t, fd)
	pairWaitFor(t, tt, "go")
	envClick(t, tt, i18n.TextIn(i18n.English, "envSwitch"))
	for _, text := range []string{"staging", "SSH host · deploy@staging.example.com", "Not connected", "Connect"} {
		pairWaitFor(t, tt, text)
	}
	pairSavePicture(t, tt, "ssh-picker")
	envClick(t, tt, "staging")
	pairWaitFor(t, tt, "staging is not connected")
	pairWaitFor(t, tt, i18n.TextIn(i18n.English, "envNotConnectedBody"))
	settle(tt)
	if len(fd.started()) != 0 {
		t.Fatalf("connected without the user: %q", fd.started())
	}
	pairSavePicture(t, tt, "ssh-not-connected")
	envClick(t, tt, "Connect")
	pairWaitFor(t, tt, "deno")
	pairWaitFor(t, tt, "vfox 1.1.0")
	if got := fd.started(); len(got) != 1 || got[0] != envStaging {
		t.Errorf("connected to %q", got)
	}
}

// While the computer connects, the phone says that a password or a code is
// entered there.
func TestAConnectingSSHHostSaysWhereToAnswer(t *testing.T) {
	fd := newPairDesktop(t).withSSHHosts()
	fd.holdStart = make(chan struct{})
	tt := overviewPaired(t, fd)
	pairWaitFor(t, tt, "go")
	chooseEnvironment(t, tt, "staging")
	pairWaitFor(t, tt, "staging is not connected")
	settle(tt) // The dialog closes.
	envClick(t, tt, "Connect")
	pairWaitFor(t, tt, i18n.TextIn(i18n.English, "sshConnectingBody"))
	pairSavePicture(t, tt, "ssh-connecting")
	close(fd.holdStart)
	pairWaitFor(t, tt, "deno")
}

// A connection that fails says why in place of the tab, with the command that
// connects in a terminal of the computer, which can be copied, and what ssh said.
func TestAFailedSSHConnectionSaysWhy(t *testing.T) {
	fd := newPairDesktop(t).withSSHHosts()
	root := pairSavedRoot(t, fd.server.URL, fd.certificate, true)
	pairStartService(t, root)
	tt := ui.NewTester(root.View, 480, 900)
	pairWaitUntil(t, tt, "the connection", func() bool { return root.Service().Status().Session == app.Paired })
	pairWaitFor(t, tt, "go")
	chooseEnvironment(t, tt, "Build box")
	pairWaitFor(t, tt, "Build box is not connected")
	envClick(t, tt, "Connect")
	pairWaitFor(t, tt, "Cannot connect to Build box")
	pairWaitFor(t, tt, i18n.TextIn(i18n.English, "sshFailureUnknownHostKey"))
	pairWaitFor(t, tt, buildCommand)
	pairWaitFor(t, tt, "Unknown host key")
	settle(tt)
	// The page explains the failure, so that no snack bar repeats it.
	if said := "Cannot connect to Build box: Unknown host key"; hasText(tt, said) {
		t.Errorf("a snack bar says %q; the frame shows %q", said, tt.Texts())
	}
	if hasText(tt, "Host key verification failed.") {
		t.Error("what ssh said shows before it is asked for")
	}
	pairSavePicture(t, tt, "ssh-failure")
	envClick(t, tt, i18n.TextIn(i18n.English, "copyCommand"))
	if got := tt.Clipboard(); got != buildCommand {
		t.Errorf("the clipboard holds %q", got)
	}
	envClick(t, tt, "Details")
	pairWaitFor(t, tt, "Host key verification failed.")
	pairSavePicture(t, tt, "ssh-failure-details")
	envClick(t, tt, "Details")
	pairWaitUntil(t, tt, "the details close", func() bool { return !hasText(tt, "Host key verification failed.") })
	if got := root.Service().Selected(); got != envBuild {
		t.Errorf("the phone shows %q", got)
	}
}

// A connection that the dialog asks for to another host than the one that is shown
// fails with a snack bar, which no page would explain.
func TestAFailedSSHConnectionOfTheDialogIsTold(t *testing.T) {
	fd := newPairDesktop(t).withSSHHosts()
	tt := overviewPaired(t, fd)
	pairWaitFor(t, tt, "go")
	envClick(t, tt, i18n.TextIn(i18n.English, "envSwitch"))
	pairWaitFor(t, tt, "Build box")
	// The first host of the dialog is the one that the computer cannot reach.
	envClick(t, tt, "Connect")
	pairWaitFor(t, tt, "Cannot connect to Build box: Unknown host key")
	pairWaitFor(t, tt, "Unknown host key")
	if got := fd.started(); len(got) != 1 || got[0] != envBuild {
		t.Errorf("connected to %q", got)
	}
}

// The settings say nothing of a host that cannot be connected to, so that a snack
// bar does, also for the host that is shown.
func TestAFailedSSHConnectionOfTheSettingsIsTold(t *testing.T) {
	fd := newPairDesktop(t).withSSHHosts()
	root := pairSavedRoot(t, fd.server.URL, fd.certificate, true)
	pairStartService(t, root)
	tt := ui.NewTester(root.View, 480, 900)
	pairWaitUntil(t, tt, "the connection", func() bool { return root.Service().Status().Session == app.Paired })
	pairWaitFor(t, tt, "go")
	chooseEnvironment(t, tt, "Build box")
	root.App().SelectTab(app.TabSettings)
	settle(tt)
	envClick(t, tt, i18n.TextIn(i18n.English, "envSwitch"))
	envClick(t, tt, "Connect")
	pairWaitFor(t, tt, "Cannot connect to Build box: Unknown host key")
}

// A failure of SSH that the command cannot help with shows none, and the failure of
// a newer computer is told as a failure.
func TestTheOtherFailuresOfSSH(t *testing.T) {
	for _, c := range []struct{ reason, short string }{
		{remote.SSHUnreachable, "Unreachable"},
		{remote.SSHUnsupported, "Unsupported system"},
		{remote.SSHNoClient, "ssh not found"},
		{"reasonOfANewerComputer", "Connection failed"},
	} {
		t.Run(c.reason, func(t *testing.T) {
			fd := newPairDesktop(t).withSSHHosts()
			failure := remote.SSHFailure{Reason: c.reason, Command: buildCommand, Message: "ssh said so"}
			fd.environments[1].Failure = &failure
			tt := overviewPaired(t, fd)
			pairWaitFor(t, tt, "go")
			chooseEnvironment(t, tt, "Build box")
			pairWaitFor(t, tt, "Cannot connect to Build box")
			pairWaitFor(t, tt, c.short)
			settle(tt)
			if shown, wanted := hasText(tt, buildCommand), c.reason == "reasonOfANewerComputer"; shown != wanted {
				t.Errorf("the command shows: %v, want %v", shown, wanted)
			}
			envClick(t, tt, "Details")
			pairWaitFor(t, tt, "ssh said so")
		})
	}
}

// The page of an SSH host that cannot be reached stays in a narrow window with text
// twice as large, in both languages.
func TestAnSSHFailureStaysInANarrowWindowWithLargeText(t *testing.T) {
	const width = 360
	for _, language := range []i18n.Language{i18n.English, i18n.Chinese} {
		t.Run(string(language), func(t *testing.T) {
			fd := newPairDesktop(t).withSSHHosts()
			failure := remote.SSHFailure{
				Reason:  remote.SSHChangedHostKey,
				Command: "ssh -p 2222 -i /home/me/.ssh/a-very-long-identity-file-name-of-a-key analytics-admin@data-warehouse-primary.internal.example.com",
				Message: "@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@\nWARNING: REMOTE HOST IDENTIFICATION HAS CHANGED!",
			}
			fd.environments[1].Failure = &failure
			fd.environments[1].Name = "analytics-admin@data-warehouse-primary.internal.example.com"
			root := pairSavedRoot(t, fd.server.URL, fd.certificate, true)
			i18n.SetLanguage(language)
			pairStartService(t, root)
			tt := ui.NewTesterWith(root.View, width, 2400, ui.TesterOptions{Preferences: ui.Preferences{TextScale: 2}})
			pairWaitUntil(t, tt, "the connection", func() bool { return root.Service().Status().Session == app.Paired })
			root.Service().SelectEnvironment(envBuild)
			title := message("sshFailureTitle", "name", fd.environments[1].Name)
			pairWaitFor(t, tt, title)
			envClick(t, tt, i18n.TextIn(language, "sshDetails"))
			pairWaitFor(t, tt, failure.Message)
			settle(tt)
			pairSavePicture(t, tt, "ssh-failure-narrow-200-"+string(language))
			for _, name := range []string{
				title, i18n.TextIn(language, "sshFailureChangedHostKey"), failure.Command, failure.Message,
				i18n.TextIn(language, "copyCommand"), i18n.TextIn(language, "sshDetails"), i18n.TextIn(language, "envConnect"),
			} {
				r, ok := tt.Find(name)
				if !ok {
					t.Errorf("there is no %q; the frame shows %q", name, tt.Texts())
					continue
				}
				if r.X < 0 || r.X+r.W > width {
					t.Errorf("%q is drawn from %v to %v, outside of the window of %d", name, r.X, r.X+r.W, width)
				}
			}
			// The dialog of the environments and its buttons stay in the window too.
			envClick(t, tt, i18n.TextIn(language, "envSwitch"))
			pairWaitFor(t, tt, "staging")
			settle(tt)
			pairSavePicture(t, tt, "ssh-picker-narrow-200-"+string(language))
			for _, name := range []string{"staging", i18n.TextIn(language, "envConnect")} {
				r, ok := tt.Find(name)
				if !ok {
					t.Errorf("the dialog has no %q; the frame shows %q", name, tt.Texts())
					continue
				}
				if r.X < 0 || r.X+r.W > width {
					t.Errorf("%q of the dialog is drawn from %v to %v, outside of the window of %d", name, r.X, r.X+r.W, width)
				}
			}
		})
	}
}
