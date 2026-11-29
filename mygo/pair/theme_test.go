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

package pair_test

import (
	"fmt"
	"maps"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/pair"
	"github.com/version-fox/vfox-plus/mygo/ui/mcu"
)

// schemeOf is the light or the dark scheme of seed, as the answer of the theme writes it.
func schemeOf(seed uint32, dark bool) map[string]string {
	scheme := map[string]string{}
	for _, token := range mcu.Generate(seed, dark).Tokens() {
		scheme[token.Name] = fmt.Sprintf("#%06x", token.ARGB&0xFFFFFF)
	}
	return scheme
}

func themeFrom(t *testing.T, url, session string) pair.ThemeDTO {
	t.Helper()
	status, body := webGet(t, url, session)
	if status != http.StatusOK {
		t.Fatalf("got %d: %s", status, body)
	}
	var theme pair.ThemeDTO
	decodeJSON(t, body, &theme)
	return theme
}

// The page shows the colours of the application: every role of the scheme of its seed, light and dark.
func TestTheThemeIsTheSchemeOfTheSeedOfTheApplication(t *testing.T) {
	control := &fakeControl{seed: 0xFF3F6FD8}
	server, _, session := controlledServer(t, control)
	url := server.BaseURL() + "/api/theme"
	theme := themeFrom(t, url, session)
	if theme.Seed != "#3f6fd8" {
		t.Errorf("the seed is %q", theme.Seed)
	}
	for name, dark := range map[string]bool{"light": false, "dark": true} {
		got := theme.Light
		if dark {
			got = theme.Dark
		}
		want := schemeOf(0xFF3F6FD8, dark)
		if !maps.Equal(got, want) {
			t.Errorf("the %s scheme is not that of the seed: %v, want %v", name, got, want)
		}
		for _, role := range []string{"primary", "surface-container-low", "on-primary-fixed", "on-error-container"} {
			if len(got[role]) != len("#000000") {
				t.Errorf("the %s scheme has no %s: %q", name, role, got[role])
			}
		}
	}
	if theme.Light["surface"] == theme.Dark["surface"] {
		t.Errorf("the light and the dark scheme are the same: %s", theme.Light["surface"])
	}
	// The colours follow what the application says next.
	control.mu.Lock()
	control.seed = 0xFFD9473B
	control.mu.Unlock()
	if next := themeFrom(t, url, session); next.Seed != "#d9473b" || next.Light["primary"] == theme.Light["primary"] {
		t.Errorf("the colours did not follow: %s %s", next.Seed, next.Light["primary"])
	}
	if status, _ := webGet(t, url, ""); status != http.StatusUnauthorized {
		t.Errorf("a browser that is not paired is refused, got %d", status)
	}
	if status, _ := send(t, http.MethodPost, url, session, "{}", ""); status != http.StatusMethodNotAllowed {
		t.Errorf("the theme is only read, got %d", status)
	}
}

// A server that nothing controls says the colour that the settings choose: there is no desktop to take an accent from.
func TestTheThemeOfAServerThatNothingControlsIsThatOfTheSettings(t *testing.T) {
	model := testModel(t, testsupport.FixtureRunner())
	server := webServer(t, model)
	session := webSession(t, server)
	model.Settings.Update(func(current settings.AppSettings) settings.AppSettings {
		current.SeedColor = 0xFF3E8E41
		return current
	})
	if theme := themeFrom(t, server.BaseURL()+"/api/theme", session); theme.Seed != "#3e8e41" || !maps.Equal(theme.Dark, schemeOf(0xFF3E8E41, true)) {
		t.Errorf("got %s", theme.Seed)
	}
}

// The colour of the scheme is that which the desktop shows: the accent of the desktop while the settings follow it and
// the interface said one, and else the colour of the settings, as when the application starts without its window. The
// host tells its listeners, which the pages learn of by the event web, when it becomes another, and at no other time.
func TestTheColourOfTheSchemeFollowsTheAccentOfTheDesktopAndTheSettings(t *testing.T) {
	f := newHost(t)
	f.host.Start()
	var told atomic.Int32
	t.Cleanup(f.host.AddListener(func() { told.Add(1) }))
	expect := func(what string, seed uint32, times int32) {
		t.Helper()
		if got := f.host.Seed(); got != seed {
			t.Errorf("%s: the seed is %#x, want %#x", what, got, seed)
		}
		if got := told.Swap(0); got != times {
			t.Errorf("%s: the listeners were told %d times, want %d", what, got, times)
		}
	}
	expect("without a window, and so without an accent", settings.DefaultSeedColor, 0)
	f.host.SetAccent(0xFF8800CC)
	expect("the accent of the desktop", 0xFF8800CC, 1)
	f.host.SetAccent(0xFF8800CC)
	expect("the same accent again", 0xFF8800CC, 0)
	f.set(func(s *settings.AppSettings) { s.SeedColor = 0xFF3F6FD8 })
	expect("another colour in the settings while they follow the desktop", 0xFF8800CC, 0)
	f.set(func(s *settings.AppSettings) { s.UseSystemColor = false })
	expect("the colour of the settings", 0xFF3F6FD8, 1)
	f.host.SetAccent(0xFF123456)
	expect("an accent while the settings do not follow the desktop", 0xFF3F6FD8, 0)
	f.set(func(s *settings.AppSettings) { s.SeedColor = 0xFF3E8E41 })
	expect("another colour in the settings", 0xFF3E8E41, 1)
	f.set(func(s *settings.AppSettings) { s.UseSystemColor = true })
	expect("the desktop again", 0xFF123456, 1)
	f.host.SetAccent(0)
	expect("a desktop without an accent", 0xFF3E8E41, 1)
}
