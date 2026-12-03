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

//go:build integration

package shells_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/shells"
)

// wantedFamilies are the families that VFOX_PLUS_TEST_SHELLS names, separated by
// commas, which the machine has to have; CI names those of each system
// (.github/workflows/mygo.yml).
func wantedFamilies() []shells.Family {
	var families []shells.Family
	for _, name := range strings.FieldsFunc(os.Getenv("VFOX_PLUS_TEST_SHELLS"), func(r rune) bool { return r == ',' || r == ' ' }) {
		families = append(families, shells.Family(name))
	}
	return families
}

// testEnvironment is the environment of the test.
func testEnvironment() map[string]string {
	environment := map[string]string{}
	for _, variable := range os.Environ() {
		if name, value, ok := strings.Cut(variable, "="); ok && name != "" {
			environment[name] = value
		}
	}
	return environment
}

// logged finds the shells of machine, and logs them.
func logged(t *testing.T, machine shells.Machine) shells.Detection {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	started := time.Now()
	found, err := machine.Detect(ctx)
	if err != nil {
		t.Fatalf("detect: %v", err)
	}
	listed, err := json.MarshalIndent(found, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("found in %v:\n%s", time.Since(started).Round(time.Millisecond), listed)
	return found
}

// TestTheShellsOfTheMachine finds the shells of the machine that runs it, which
// only reads, and checks that those of VFOX_PLUS_TEST_SHELLS are there, with
// their versions and startup files, and that nothing found is offered. On Unix the
// script that looks into another machine looks into this one too, which has to
// find the same.
func TestTheShellsOfTheMachine(t *testing.T) {
	machine := shells.Local(testEnvironment(), core.OsProcessRunner{})
	found := logged(t, machine)
	check(t, found.Shells)
	checkOffers(t, found)
	if runtime.GOOS == "windows" {
		return
	}
	script := machine
	script.Disk = nil
	remote := logged(t, script)
	check(t, remote.Shells)
	for _, shell := range found.Shells {
		i := slices.IndexFunc(remote.Shells, func(s shells.Shell) bool { return s.ID == shell.ID })
		if i < 0 {
			t.Errorf("the script does not find %s", shell.ID)
			continue
		}
		if other := remote.Shells[i]; other.File != shell.File || other.State != shell.State || other.Default != shell.Default {
			t.Errorf("%s: the script finds %+v, the application %+v", shell.ID, other, shell)
		}
	}
	if !reflect.DeepEqual(remote.Available, found.Available) {
		t.Errorf("the script offers %+v, the application %+v", remote.Available, found.Available)
	}
}

// checkOffers checks that nothing that the machine has is offered, and that every
// offer says where to get it.
func checkOffers(t *testing.T, found shells.Detection) {
	t.Helper()
	families := map[shells.OfferID][]shells.Family{
		shells.OfferBash: {shells.FamilyBash}, shells.OfferZsh: {shells.FamilyZsh}, shells.OfferFish: {shells.FamilyFish},
		shells.OfferPowerShell: {shells.FamilyPowerShell}, shells.OfferNushell: {shells.FamilyNushell},
		shells.OfferGitBash: {shells.FamilyGitBash},
	}
	for _, offer := range found.Available {
		if !strings.HasPrefix(offer.URL, "https://") || offer.Name == "" {
			t.Errorf("incomplete: %+v", offer)
		}
		if i := slices.IndexFunc(found.Shells, func(s shells.Shell) bool { return slices.Contains(families[offer.ID], s.Family) }); i >= 0 {
			t.Errorf("%s is offered, and %s is there", offer.ID, found.Shells[i].ID)
		}
	}
}

func check(t *testing.T, found []shells.Shell) {
	t.Helper()
	defaults := 0
	for i, shell := range found {
		if shell.Default {
			if defaults++; i != 0 {
				t.Errorf("%s is the default, and not first", shell.ID)
			}
		}
		if shell.ID == "" || shell.Name == "" || shell.State == "" {
			t.Errorf("incomplete: %+v", shell)
		}
		if shell.Family == shells.FamilyWSL {
			continue
		}
		if shell.Path == "" || shell.VfoxShell == "" || shell.Command == "" || shell.Kind == "" {
			t.Errorf("incomplete: %+v", shell)
		}
		if _, err := os.Lstat(shell.Path); err != nil { //nolint:gosec // A program that was found.
			t.Errorf("%s: %v", shell.ID, err)
		}
	}
	if defaults > 1 {
		t.Errorf("%d default shells", defaults)
	}
	for _, family := range wantedFamilies() {
		i := slices.IndexFunc(found, func(s shells.Shell) bool { return s.Family == family })
		if i < 0 {
			t.Errorf("no %s", family)
			continue
		}
		shell := found[i]
		if shell.Version == "" {
			t.Errorf("%s has no version: %+v", family, shell)
		}
		if shell.File == "" || !filepath.IsAbs(shell.File) {
			t.Errorf("%s has no startup file: %+v", family, shell)
		}
		if shell.State == shells.StateUnknown {
			t.Errorf("whether %s activates vfox is unknown: %+v", family, shell)
		}
		suffix := map[shells.Family]string{
			shells.FamilyBash: ".bashrc", shells.FamilyGitBash: ".bashrc", shells.FamilyZsh: ".zshrc",
			shells.FamilyFish: "config.fish", shells.FamilyNushell: "config.nu",
			shells.FamilyPowerShell: "Microsoft.PowerShell_profile.ps1", shells.FamilyWindowsPowerShell: "Microsoft.PowerShell_profile.ps1",
			shells.FamilyCommandPrompt: "clink_vfox.lua",
		}[family]
		if !strings.HasSuffix(shell.File, suffix) {
			t.Errorf("%s: %s is not its %s", family, shell.File, suffix)
		}
	}
}

// TestActivatingTheShellsOfTheMachine activates vfox, the one that
// VFOX_PLUS_TEST_ACTIVATION_VFOX names, in each shell whose startup file is in a
// home of the test, as the application does, and finds them activated after.
// Shells whose files are elsewhere, such as the profile of PowerShell on
// Windows, are left alone. With VFOX_PLUS_TEST_REAL_HOME, for a runner of CI that
// nothing else uses, it activates every shell in the home of the user, with the
// startup files where the system and the shells put them.
func TestActivatingTheShellsOfTheMachine(t *testing.T) {
	executable := os.Getenv("VFOX_PLUS_TEST_ACTIVATION_VFOX")
	if executable == "" {
		t.Skip("VFOX_PLUS_TEST_ACTIVATION_VFOX names no vfox to activate (see .github/workflows/mygo.yml)")
	}
	inUserHome := os.Getenv("VFOX_PLUS_TEST_REAL_HOME") != ""
	environment := testEnvironment()
	for name := range environment {
		upper := strings.ToUpper(name)
		if strings.HasPrefix(upper, "VFOX_") || strings.HasPrefix(upper, "__VFOX_") {
			delete(environment, name)
		}
	}
	home := ""
	if !inUserHome {
		home = t.TempDir()
		// PowerShell on Windows names its profile among the documents, where there
		// are some.
		if err := os.MkdirAll(filepath.Join(home, "Documents"), 0o700); err != nil {
			t.Fatal(err)
		}
		for name := range environment {
			upper := strings.ToUpper(name)
			if strings.HasPrefix(upper, "XDG_") ||
				upper == "HOME" || upper == "USERPROFILE" || upper == "APPDATA" || upper == "LOCALAPPDATA" || upper == "ZDOTDIR" {
				delete(environment, name)
			}
		}
		for name, value := range map[string]string{
			"HOME": home, "USERPROFILE": home, "ZDOTDIR": home, "XDG_CONFIG_HOME": filepath.Join(home, ".config"),
			"XDG_DATA_HOME": filepath.Join(home, ".local", "share"), "XDG_CACHE_HOME": filepath.Join(home, ".cache"),
			"APPDATA": filepath.Join(home, "AppData", "Roaming"), "LOCALAPPDATA": filepath.Join(home, "AppData", "Local"),
		} {
			environment[name] = value
		}
	}
	machine := shells.Local(environment, core.OsProcessRunner{})
	machine.Vfox = executable
	inHome := func(shell shells.Shell) bool {
		if inUserHome {
			return shell.File != ""
		}
		relative, err := filepath.Rel(home, shell.File)
		return shell.File != "" && err == nil && !strings.HasPrefix(relative, "..")
	}
	activated := 0
	for _, shell := range logged(t, machine).Shells {
		// A shell of the runner that activates vfox already, as one of an earlier
		// step may, takes none.
		if !shell.CanActivate() || !inHome(shell) {
			continue
		}
		t.Run(string(shell.Family), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			result, err := machine.Activate(ctx, shell)
			if err != nil || !result.Changed {
				t.Fatalf("activate %+v: %+v %v", shell, result, err)
			}
			content, err := os.ReadFile(shell.File) //nolint:gosec // A startup file of the home of the test.
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%s:\n%s", shell.File, content)
			found := logged(t, machine).Shells
			i := slices.IndexFunc(found, func(s shells.Shell) bool { return s.ID == shell.ID })
			if i < 0 {
				t.Fatalf("%s is not found any more", shell.ID)
			}
			after := found[i]
			if !sameFile(after.ActivatedIn, shell.File) || after.State != result.Shell.State || after.CanActivate() {
				t.Errorf("after activating: %+v, activation said %+v", after, result.Shell)
			}
			// What a person has to do besides the line keeps the shell inactive,
			// such as a login file of Bash on macOS that does not load ~/.bashrc.
			_, login := after.NoteOf(shells.NoteLoginFile)
			_, policy := after.NoteOf(shells.NoteExecutionPolicy)
			if after.State != shells.StateActive && !login && !policy {
				t.Errorf("after activating: %+v", after)
			}
			again, err := machine.Activate(ctx, after)
			if err != nil || again.Changed {
				t.Errorf("activating again: %+v %v", again, err)
			}
			if repeated, err := os.ReadFile(shell.File); err != nil || !bytes.Equal(repeated, content) { //nolint:gosec // The same file.
				t.Errorf("activating again changed the file: %q %v", repeated, err)
			}
		})
		activated++
	}
	if activated == 0 && len(wantedFamilies()) > 0 {
		t.Error("no shell has its startup file in the home of the test")
	}
}

// sameFile reports whether two paths name the same file. A system may spell one in
// more than one way: Nushell names its configuration folder as it is on disk once
// it exists, such as C:\Users\runneradmin for the C:\Users\RUNNER~1 of the folder of
// the test on Windows, and /private/var for /var on macOS.
func sameFile(a, b string) bool {
	x, errA := os.Stat(a)
	y, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(x, y)
}
