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

package state_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/version-fox/vfox-plus/mygo/core/profile"
	"github.com/version-fox/vfox-plus/mygo/core/profile/profiletest"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/core/shells"
	"github.com/version-fox/vfox-plus/mygo/internal/fakemachine"
	"github.com/version-fox/vfox-plus/mygo/internal/fakeshells"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/state"
)

// The shells of an environment are looked for when they are shown, activating one
// looks for them again, and so do the refresh and a window that comes back once
// they are old; before they are looked for, nothing does.
func TestTheShellsOfAnEnvironmentAreLookedForAndActivated(t *testing.T) {
	finder := fakeshells.On("linux")
	workspace := state.NewWorkspace(state.WorkspaceOptions{
		Runner: testsupport.FixtureRunner(), SettingsStore: settings.NewMemorySettingsStore(settings.DefaultSettings()),
		Environment: map[string]string{"HOME": "/home/u"}, Discover: testsupport.Discover(),
		Profiles:     profiletest.Registry(t, profile.CurrentPlatform()),
		Shells:       func(string) shells.Finder { return finder },
		FindInstalls: fakemachine.None,
	})
	t.Cleanup(workspace.Dispose)
	m := workspace.Local
	<-m.RefreshShells()
	<-m.RefreshShellsOlderThan(0)
	if _, ok := m.Shells.Settled(); ok || m.Shells.IsLoading() {
		t.Fatal("shells that nothing showed are looked for")
	}
	if _, err := m.ActivateShell("bash:/usr/bin/bash"); !errors.Is(err, state.ErrNoShell) {
		t.Errorf("activating before looking: %v", err)
	}
	<-m.Shells.EnsureLoaded()
	found, _ := m.Shells.Value()
	if got := ids(found.Shells); !slices.Equal(got, []string{"bash:/usr/bin/bash", "zsh:/usr/bin/zsh", "nushell:/usr/bin/nu"}) {
		t.Fatalf("%q", got)
	}
	if got := offers(found.Available); !slices.Equal(got, []shells.OfferID{shells.OfferFish, shells.OfferPowerShell}) {
		t.Errorf("offered %q", got)
	}
	result, err := m.ActivateShell("bash:/usr/bin/bash")
	if err != nil || !result.Changed || result.Shell.State != shells.StateActive {
		t.Fatalf("%+v %v", result, err)
	}
	waitFor(t, "the shells after the activation", func() bool {
		found, _ := m.Shells.Value()
		return !m.Shells.IsLoading() && found.Shells[0].State == shells.StateActive
	})
	if got := finder.Activated(); !slices.Equal(got, []string{"bash:/usr/bin/bash"}) {
		t.Errorf("%q", got)
	}
	finder.Fail(errors.New("no shells"))
	<-m.RefreshShells()
	if err := m.Shells.Error(); err == nil || !m.Shells.HasValue() {
		t.Errorf("a failed look keeps what it found before: %v", err)
	}
	finder.Fail(nil)
	settled, _ := m.Shells.Settled()
	<-m.RefreshShellsOlderThan(time.Hour)
	if again, _ := m.Shells.Settled(); again != settled {
		t.Error("shells looked for a moment ago are looked for again")
	}
	time.Sleep(time.Millisecond)
	<-m.RefreshShellsOlderThan(time.Nanosecond)
	if err := m.Shells.Error(); err != nil {
		t.Errorf("old shells are not looked for again: %v", err)
	}
}

// The shells of another environment are looked for inside it, with a script, once
// it runs.
func TestTheShellsOfAnotherEnvironmentAreLookedForInside(t *testing.T) {
	inside := testsupport.FixtureRunner()
	container := testsupport.NewFakeEnvironment(box("container:s", true), inside, "/root")
	workspace := state.NewWorkspace(state.WorkspaceOptions{
		Runner: testsupport.FixtureRunner(), SettingsStore: settings.NewMemorySettingsStore(settings.DefaultSettings()),
		Environment: map[string]string{"HOME": "/home/u"}, Discover: testsupport.Discover(container),
		Profiles:     profiletest.Registry(t, profile.CurrentPlatform()),
		FindInstalls: fakemachine.None,
	})
	t.Cleanup(workspace.Dispose)
	workspace.Start()
	<-workspace.Discover()
	m := model(t, workspace, "container:s")
	<-m.Shells.EnsureLoaded()
	if !slices.ContainsFunc(inside.Invocations(), func(call testsupport.ProcessCall) bool {
		return call.Executable == "sh" || strings.HasSuffix(call.Executable, "/sh")
	}) {
		t.Errorf("no script ran in the environment: %+v %v", inside.Invocations(), m.Shells.Error())
	}
}

func ids(found []shells.Shell) []string {
	var out []string
	for _, s := range found {
		out = append(out, s.ID)
	}
	return out
}

func offers(available []shells.Offer) []shells.OfferID {
	var out []shells.OfferID
	for _, o := range available {
		out = append(out, o.ID)
	}
	return out
}
