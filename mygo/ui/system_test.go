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
	"slices"
	"strings"
	"testing"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// systemApp is the application against a vfox whose plugins find SDKs of the
// system and whose doctor finds what changed since they were installed.
func systemApp(t *testing.T, runner *testsupport.FakeProcessRunner) *testApp {
	t.Helper()
	ta := newTestApp(t, runner, windowWidth, 900, settings.NewMemorySettingsStore(settings.DefaultSettings()))
	ta.start()
	return ta
}

// openSystem goes from the overview to the SDKs of the system once the plugins
// have looked.
func (ta *testApp) openSystem() {
	ta.t.Helper()
	ta.until("what the plugins find", func() bool { return ta.text("5 SDKs not managed by vfox") })
	ta.button("View")
	ta.until("the page", func() bool { return ta.text("Ready to link") && !ta.app.model().System.Snapshot().Scanning })
	ta.settle()
}

// ran reports whether vfox was run with the arguments.
func (ta *testApp) ran(args string) bool {
	return slices.ContainsFunc(ta.runner.Invocations(), func(call testsupport.ProcessCall) bool {
		return strings.Join(call.Arguments, " ") == args
	})
}

// The overview says how many SDKs of the system vfox does not manage, and their
// page lists them, with the plugins that cannot look and what vfox leaves out.
// One of them is linked by its button, and several once they are selected and the
// person agreed.
func TestTheSDKsOfTheSystemAreLinkedOneOrSeveralAtOnce(t *testing.T) {
	runner := testsupport.SystemRunner()
	for _, link := range []string{
		"link flutter@3.38.5 /home/u/development/flutter", "link golang@1.26.4 /opt/go", "link java@21.0.4-ms /opt/jdk-21",
	} {
		runner.On(link, core.ProcessOutput{Stdout: "Linked.\n"})
	}
	ta := systemApp(t, runner)
	ta.openSystem()
	for _, text := range []string{
		"SDKs on this computer", "flutter 3.38.5", "golang 1.26.4", "nodejs 18.20.4", "Plugins that cannot look", "mvn2",
		"Left out", "Linked as system already · /opt/flutter", "3.47.7-x64 is installed already",
	} {
		ta.mustText(text)
	}
	ta.snapshot("system")
	ta.button("Link")
	ta.until("the link", func() bool { return ta.ran("link flutter@3.38.5 /home/u/development/flutter") })
	ta.settle()
	ta.item("Select golang 1.26.4")
	ta.item("Select java 21.0.4-ms")
	ta.button("Link 2 selected")
	ta.mustText("Link 2 SDKs?")
	ta.snapshot("system-link-selected")
	ta.button("Link")
	ta.until("the links", func() bool {
		return ta.ran("link golang@1.26.4 /opt/go") && ta.ran("link java@21.0.4-ms /opt/jdk-21")
	})
	ta.settle()
	if _, ok := ta.find(kit.RoleButton, "Link 2 selected"); ok {
		t.Error("the SDKs that were linked stay selected")
	}
	// Selecting all, and nothing.
	ta.button("Select all")
	ta.button("Clear")
	if len(ta.app.selectedFound(found(ta.app.model().System.Snapshot()))) != 0 {
		t.Error("clearing leaves SDKs selected")
	}
	// A plugin that cannot look has its folder linked by hand.
	ta.button("Link a folder")
	ta.mustText("Link mvn2 at a directory")
}

// A name that an alias has cannot be linked: the dialog that asks for another
// one says why.
func TestAFoundSDKWhoseNameIsTakenIsLinkedUnderAnother(t *testing.T) {
	runner := testsupport.SystemRunner()
	runner.On("alias list flutter", core.ProcessOutput{Stdout: "flutter@3.38.5 -> flutter@3.47.7-x64\n"})
	runner.On("link flutter@3.38.5-system /home/u/development/flutter", core.ProcessOutput{Stdout: "Linked.\n"})
	ta := systemApp(t, runner)
	ta.openSystem()
	ta.button("Link")
	ta.until("the question", func() bool {
		return ta.text("3.38.5 is an alias of flutter@3.47.7-x64: remove the alias, or choose another name.")
	})
	ta.mustText("Link flutter at a directory")
	ta.snapshot("system-link-name")
	// The dialog starts with another name and the directory that was found.
	ta.button("Link")
	ta.until("the link", func() bool { return ta.ran("link flutter@3.38.5-system /home/u/development/flutter") })
}

// What the doctor finds says what the application can do about it, which asks
// before it removes anything, and its details say what changed.
func TestTheFindingsOfTheDoctorSayWhatCanBeDone(t *testing.T) {
	runner := testsupport.SystemRunner()
	runner.On("uninstall java@11-system", core.ProcessOutput{Stdout: "Uninstalled.\n"})
	ta := systemApp(t, runner)
	ta.until("the report", func() bool { return ta.text("java@11-system lost its folder") })
	ta.button("Unlink")
	ta.mustText("Unlink java@11-system?")
	ta.button("Unlink")
	ta.until("the unlink", func() bool { return ta.ran("uninstall java@11-system") })
	ta.item("flutter@system changed")
	ta.mustText("What changed")
	ta.mustText("head: 3b62efc2a3da49882f43c9aa3b1d2d3f4a1c0f9e → a1b2c3d4e5f60718293a4b5c6d7e8f9012345678")
	ta.mustText("vfox does not own a linked SDK; this is the owner's change.")
	ta.snapshot("finding-drift")
	if _, ok := ta.find(kit.RoleButton, "Reinstall"); ok {
		t.Error("a linked SDK that changed is offered to be reinstalled, which vfox refuses")
	}
	ta.button("Close")
	ta.button("Reinstall")
	ta.mustText("Reinstall flutter@3.47.7-x64?")
	ta.mustText("vfox removes the copy that is there first: if the download fails, no version is left.")
}
