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
	"encoding/json"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/internal/fakeshells"
	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
)

// systemJSON is the answer of the fake computer for value.
func systemJSON(t *testing.T, value any) string {
	t.Helper()
	body, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

// systemTap taps the element that shows text, once the screen is at rest, scrolling
// the window down until it can be.
func systemTap(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	settle(tt)
	var err error
	for range 40 {
		if err = tt.Click(text); err == nil {
			tt.Frame()
			return
		}
		tt.Scroll(240, 450, 0, 200)
		settle(tt)
	}
	t.Fatalf("%q cannot be tapped: %v; the frame shows %q", text, err, tt.Texts())
}

// systemDesktop is a computer with the shells of Windows and those that it lacks,
// SDKs of its system and a version that changed since it was linked.
func systemDesktop(t *testing.T) *pairDesktop {
	t.Helper()
	ready := remote.VfoxStatus{Availability: remote.AvailabilityReady, Version: "1.1.0"}
	fd := newPairDesktop(t)
	fd.shells = systemJSON(t, remote.Shells{
		Vfox: ready, Loaded: true, Shells: fakeshells.Of("windows"), Available: fakeshells.Available("windows"),
	})
	fd.system = systemJSON(t, remote.System{
		Vfox: ready,
		Plugins: []remote.PluginDetection{
			{
				Plugin: "flutter", State: remote.DetectionDone,
				Found:   []remote.Detected{{Version: "3.38.5", Path: "/home/u/flutter", Note: "FLUTTER_ROOT"}},
				Skipped: []remote.Skipped{{Version: "3.47.7-x64", Reason: remote.SkippedInstalled, Existing: "3.47.7-x64"}},
			},
			{Plugin: "golang", State: remote.DetectionDone, Found: []remote.Detected{{Version: "1.26.4", Path: "/opt/go"}}},
			{Plugin: "mvn2", State: remote.DetectionUnsupported},
			{Plugin: "ruby", State: remote.DetectionFailed, Reason: remote.ReasonBrokenOnWindows, Error: "attempt to call a non-function object"},
		},
		Suggestions: []remote.Suggestion{{Plugin: "cmake", Commands: []remote.Command{{Name: "cmake", Path: "/usr/bin/cmake"}}}},
	})
	fd.doctor = `{"ok":true,"findings":[{"id":"sdk.drift","severity":"info","sdk":"flutter","version":"system",` +
		`"message":"flutter@system has changed since it was linked.","detail":{"head":"3b62efc -> a1b2c3d"},` +
		`"hints":["vfox does not own a linked SDK; this is the owner's change."],"action":"none"}]}`
	return fd
}

// The overview lists the shells of the computer, whether vfox is activated in each,
// and what activates it once one is opened; a distribution of WSL opens its
// environment.
func TestTheOverviewListsTheShellsOfTheComputer(t *testing.T) {
	fd := systemDesktop(t)
	fd.environments = []remote.Environment{
		{ID: remote.LocalEnvironment, Kind: remote.EnvironmentLocal, Running: true},
		{ID: envUbuntu, Kind: remote.EnvironmentWSL, Name: "Ubuntu", Running: true},
	}
	fd.inventories = map[string]string{envUbuntu: envInventory("1.0.13", "outdated", "rust")}
	tt := overviewPaired(t, fd)
	pairWaitFor(t, tt, "PowerShell 7 7.5.4")
	for _, text := range []string{
		"Activated · Default", "Windows PowerShell 5.1", "Not activated · Needs a step", "Command Prompt", "Global versions only",
		"Git Bash 2.51.0", "Ubuntu (WSL)", "WSL distribution",
	} {
		if !hasText(tt, text) {
			t.Errorf("the overview has no %q; the frame shows %q", text, tt.Texts())
		}
	}
	systemTap(t, tt, "Command Prompt")
	const clink = "clink info | findstr scripts"
	pairWaitFor(t, tt, clink)
	for _, text := range []string{
		`C:\Windows\System32\cmd.exe`, "Only global versions reach cmd; project and session versions need Clink.",
	} {
		if !hasText(tt, text) {
			t.Errorf("Command Prompt has no %q; the frame shows %q", text, tt.Texts())
		}
	}
	systemTap(t, tt, "Copy")
	if got := tt.Clipboard(); got != clink {
		t.Errorf("the clipboard holds %q", got)
	}
	pairSavePicture(t, tt, "overview-terminals")
	// A distribution of WSL has shells of its own: a press shows its environment.
	systemTap(t, tt, "Ubuntu (WSL)")
	pairWaitFor(t, tt, "vfox 1.0.13 is older than 1.1.0: read only")
}

// The shells that the computer lacks are offered after those that it has, folded
// away until a person opens them, with their official pages, which the phone opens,
// and the commands that install them on the computer, which it copies.
func TestTheOverviewOffersTheShellsThatTheComputerLacks(t *testing.T) {
	fd := systemDesktop(t)
	tt := overviewPaired(t, fd)
	pairWaitFor(t, tt, "More shells")
	const nushell = "winget install Nushell.Nushell"
	if !hasText(tt, "Nushell, Clink") || hasText(tt, nushell) {
		t.Errorf("the shells that are not there are folded away; the frame shows %q", tt.Texts())
	}
	systemTap(t, tt, "More shells")
	pairWaitFor(t, tt, nushell)
	for _, text := range []string{
		"Version 0.106.0 or newer", "For Command Prompt · Version 1.3.10 or newer", "winget install --id chrisant996.Clink -e",
	} {
		if !hasText(tt, text) {
			t.Errorf("the shells that are not there have no %q; the frame shows %q", text, tt.Texts())
		}
	}
	tt.Scroll(240, 450, 0, 600)
	pairSavePicture(t, tt, "overview-more-shells")
	systemTap(t, tt, "Download")
	if got := tt.OpenedURLs(); !slices.Equal(got, []string{"https://www.nushell.sh/book/installation.html"}) {
		t.Errorf("the official page is opened, got %q", got)
	}
	systemTap(t, tt, "Copy")
	if got := tt.Clipboard(); got != nushell {
		t.Errorf("the clipboard holds %q", got)
	}
	systemTap(t, tt, "More shells")
	pairWaitUntil(t, tt, "the shells folded away again", func() bool { return !hasText(tt, nushell) })
}

// The shells that the computer lacks stay in a narrow window with text twice as
// large.
func TestTheShellsThatAreNotThereStayInANarrowWindowWithLargeText(t *testing.T) {
	const width = 360
	fd := systemDesktop(t)
	root := pairSavedRoot(t, fd.server.URL, fd.certificate, true)
	pairStartService(t, root)
	tt := ui.NewTesterWith(root.View, width, 4000, ui.TesterOptions{Preferences: ui.Preferences{TextScale: 2}})
	pairWaitUntil(t, tt, "the connection", func() bool { return root.Service().Status().Session == app.Paired })
	pairWaitFor(t, tt, "More shells")
	systemTap(t, tt, "More shells")
	pairWaitFor(t, tt, "winget install --id chrisant996.Clink -e")
	pairSavePicture(t, tt, "overview-more-shells-narrow-200")
	for _, name := range []string{
		"More shells", "Download", "Copy", "For Command Prompt · Version 1.3.10 or newer",
		"winget install Nushell.Nushell", "winget install --id chrisant996.Clink -e",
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
}

// A computer without any shell that vfox knows, such as a container of Alpine, is
// offered them, and one whose vfox+ says nothing of those it lacks is offered none.
func TestWhatTheShellsOfAComputerLackIsOfferedWhereTheComputerSaysIt(t *testing.T) {
	ready := remote.VfoxStatus{Availability: remote.AvailabilityReady, Version: "1.1.0"}
	t.Run("a computer without shells", func(t *testing.T) {
		fd := newPairDesktop(t)
		fd.shells = systemJSON(t, remote.Shells{Vfox: ready, Loaded: true, Available: fakeshells.Available("linux")})
		tt := overviewPaired(t, fd)
		pairWaitFor(t, tt, "More shells")
		if !hasText(tt, "No shells were found.") || !hasText(tt, "fish, PowerShell") {
			t.Errorf("the frame shows %q", tt.Texts())
		}
	})
	t.Run("an older computer", func(t *testing.T) {
		fd := newPairDesktop(t)
		fd.shells = systemJSON(t, remote.Shells{Vfox: ready, Loaded: true, Shells: fakeshells.Of("linux")})
		tt := overviewPaired(t, fd)
		pairWaitFor(t, tt, "Bash 5.2.37")
		settle(tt)
		if hasText(tt, "More shells") {
			t.Errorf("the frame shows %q", tt.Texts())
		}
	})
}

// The overview says how many SDKs of the system vfox does not manage, and their page
// links one or all of them, adds a plugin for commands that are there, and says what
// cannot be looked for or linked.
func TestThePageOfTheSDKsOfTheComputerLinksThem(t *testing.T) {
	fd := systemDesktop(t)
	tt := overviewPaired(t, fd)
	pairWaitFor(t, tt, "2 SDKs not managed by vfox")
	systemTap(t, tt, "View")
	pairWaitFor(t, tt, "Ready to link")
	settle(tt)
	for _, text := range []string{
		"flutter 3.38.5", "/home/u/flutter · FLUTTER_ROOT", "golang 1.26.4", "Plugins to add", "Found cmake (/usr/bin/cmake)",
		"Looking failed", "vfox 1.1.0 cannot look with this plugin on Windows: link its folder.",
		"Plugins that cannot look", "This plugin cannot look for installs.",
		"Left out", "3.47.7-x64 is installed already",
	} {
		if !hasText(tt, text) {
			t.Errorf("the page has no %q; the frame shows %q", text, tt.Texts())
		}
	}
	pairSavePicture(t, tt, "system")
	systemTap(t, tt, "Link")
	pairWaitUntil(t, tt, "the link", func() bool { return len(fd.tasksStarted()) == 1 })
	want := remote.TaskRequest{Operation: remote.RequestLink, Sdk: "flutter", Version: "3.38.5", Path: "/home/u/flutter"}
	if got := fd.tasksStarted()[0]; got != want {
		t.Errorf("the link is %+v, want %+v", got, want)
	}
	systemTap(t, tt, "Link all (2)")
	pairWaitFor(t, tt, "Link 2 SDKs?")
	pairSavePicture(t, tt, "system-link-all")
	envClick(t, tt, "Link")
	pairWaitUntil(t, tt, "both links", func() bool { return len(fd.tasksStarted()) == 3 })
	systemTap(t, tt, "Add plugin")
	pairWaitUntil(t, tt, "the plugin", func() bool { return len(fd.tasksStarted()) == 4 })
	if got := fd.tasksStarted()[3]; got.Operation != remote.RequestAdd || got.Source != "cmake" {
		t.Errorf("the plugin is %+v", got)
	}
	before := fd.rescans()
	envClick(t, tt, "Refresh")
	pairWaitUntil(t, tt, "another look", func() bool { return fd.rescans() > before })
}

// A finding says what changed since vfox linked the version, and what vfox suggests;
// there is nothing to run for it.
func TestAFindingSaysWhatChanged(t *testing.T) {
	fd := systemDesktop(t)
	tt := overviewPaired(t, fd)
	pairWaitFor(t, tt, "flutter@system changed")
	systemTap(t, tt, "flutter@system changed")
	pairWaitFor(t, tt, "What changed")
	for _, text := range []string{"head: 3b62efc → a1b2c3d", "vfox does not own a linked SDK; this is the owner's change."} {
		if !hasText(tt, text) {
			t.Errorf("the finding has no %q; the frame shows %q", text, tt.Texts())
		}
	}
	if hasText(tt, "Reinstall") {
		t.Error("a linked version is offered a reinstall, which vfox refuses")
	}
	pairSavePicture(t, tt, "finding-drift")
}

// An older vfox+ says nothing of the SDKs of the system: the overview says nothing of
// them, and the shells are the activations of the inventory.
func TestAnOlderComputerHasNoPageOfItsSDKs(t *testing.T) {
	fd := newPairDesktop(t)
	tt := overviewPaired(t, fd)
	pairWaitFor(t, tt, "Use the versions in a terminal")
	pairWaitFor(t, tt, i18n.TextIn(i18n.English, "doctorNoProblems"))
	settle(tt)
	if hasText(tt, "View") || hasText(tt, "Terminals") {
		t.Errorf("the overview offers what the computer cannot say: %q", tt.Texts())
	}
}
