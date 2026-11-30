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
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/state"
)

// serveReleases serves the releases of vfox that installing it reads, whose archive holds a script; digested says what the
// release says the archive is, the archive itself when nil.
func (ta *testApp) serveReleases(digested func([]byte) []byte) {
	ta.t.Helper()
	ta.releases.Store(testsupport.VfoxReleases(ta.t, runtime.GOARCH, []byte("#!/bin/sh\n"), digested))
}

// withHome gives the machine of the application the home folder home, such as a path of Linux: the folder of a test on
// a host of Windows is none, and no folder of the user is known to install vfox into.
func (ta *testApp) withHome(home string) { ta.environment["HOME"] = home }

// withPrograms puts programs of the names onto the PATH of the machine of the application, such as those of package
// managers.
func (ta *testApp) withPrograms(names ...string) {
	ta.t.Helper()
	directory := ta.t.TempDir()
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(directory, name), []byte("#!/bin/sh\n"), 0o700); err != nil { //nolint:gosec // A program of the test.
			ta.t.Fatal(err)
		}
	}
	ta.environment["PATH"] = directory
}

// missingApp is the application on a machine without vfox, which a release server answers.
func missingApp(t *testing.T, digested func([]byte) []byte) *testApp {
	t.Helper()
	runner := testsupport.FixtureRunner()
	runner.SetMissingExecutable(true)
	ta := newTestApp(t, runner, windowWidth, windowHeight, settings.NewMemorySettingsStore(settings.DefaultSettings()))
	ta.serveReleases(digested)
	ta.app.workspace.Start()
	ta.until("vfox to be missing", func() bool { return ta.app.model().Vfox.Availability() == state.VfoxNotFound })
	ta.settle()
	return ta
}

// openInstall opens the dialog that installs vfox, once it says what it would install.
func (ta *testApp) openInstall() {
	ta.t.Helper()
	ta.button("Install vfox")
	ta.until("the plan", func() bool { return ta.app.model().Installer.State().Phase == state.InstallPlanned })
	ta.settle()
}

// A machine without vfox installs it from the page that says so: the dialog says what goes where, installs it once the
// person agrees, and the application then uses it.
func TestAMachineWithoutVfoxInstallsIt(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the program of the test is a script")
	}
	ta := missingApp(t, nil)
	ta.withPrograms("apt-get", "brew")
	ta.openInstall()
	ta.mustContain("vfox 1.1.0 from github.com/version-fox/vfox goes to ")
	ta.mustContain("/.local/bin/vfox")
	ta.mustText("apt (its packages are not signed)")
	ta.mustText("brew install vfox")
	ta.snapshot("install-vfox")
	// What is installed runs.
	ta.runner.SetMissingExecutable(false)
	ta.button("Install")
	ta.until("vfox to be ready", func() bool {
		return ta.app.model().Installer.State().Phase == state.InstallDone && ta.app.model().Vfox.Availability() == state.VfoxReady
	})
	ta.settle()
	ta.mustContain("vfox 1.1.0 is installed at ")
	ta.mustText("Activate it in your shells to use it in a terminal.")
	ta.snapshot("install-vfox-done")
	ta.button("Show terminals")
	ta.mustText("Terminals")
}

func TestAnInstallThatDoesNotMatchSaysSoAndMayBeTriedAgain(t *testing.T) {
	ta := missingApp(t, func([]byte) []byte { return []byte("other") })
	ta.withHome("/home/u")
	ta.openInstall()
	ta.button("Install")
	ta.until("the failure", func() bool { return ta.app.model().Installer.State().Phase == state.InstallFailed })
	ta.settle()
	ta.mustContain("does not match the sha256")
	ta.snapshot("install-vfox-failed")
	ta.releases.Store(nil)
	ta.button("Retry")
	ta.until("the second failure", func() bool { return ta.app.model().Installer.State().Phase == state.InstallFailed })
	ta.button("Close")
}
