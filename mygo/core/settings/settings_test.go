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
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/version-fox/vfox-plus/mygo/core/settings"
)

func decode(t *testing.T, text string) interface{} {
	t.Helper()
	var data interface{}
	if err := json.Unmarshal([]byte(text), &data); err != nil {
		t.Fatal(err)
	}
	return data
}

func TestSettingsRoundTrip(t *testing.T) {
	original := settings.AppSettings{
		Theme: settings.ThemeDark, UseSystemColor: false, SeedColor: 0xFF123456,
		Motion:           settings.MotionReduced,
		Language:         settings.LanguageSimplifiedChinese,
		VfoxExecutable:   "/opt/vfox",
		ExtraEnvironment: map[string]string{"A": "1"},
		RailExpanded:     true,
		OverviewList:     true,
		ActivityView:     "loom",
		Lightweight:      true,
		WebRemote:        true,
		WebPort:          9000,
		WebCertificate:   "/etc/vfox/cert.pem",
		WebKey:           "/etc/vfox/key.pem",
		Searches:         map[string]string{"java": "tem"},
		UpdateMirror:     "https://gh-proxy.org/",
		Unknown:          map[string]interface{}{"future": true},
	}
	raw, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	if got := settings.SettingsFromJSON(decode(t, string(raw))); !got.Equal(original) {
		t.Errorf("got %#v", got)
	}
}

func TestSettingsWriteTheKeysOfTheSpecificationInOrder(t *testing.T) {
	withMirror := settings.DefaultSettings()
	withMirror.UpdateMirror = "https://gh-proxy.org/"
	raw, err := json.Marshal(withMirror)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	keys := []string{`"theme"`, `"useSystemColor"`, `"seedColor"`, `"motion"`, `"language"`, `"extraEnvironment"`, `"railExpanded"`, `"overviewList"`, `"lightweight"`, `"webRemote"`, `"searches"`, `"updateMirror"`}
	previous := -1
	for _, key := range keys {
		index := strings.Index(text, key)
		if index < 0 || index < previous {
			t.Fatalf("keys out of order in %s", text)
		}
		previous = index
	}
	for _, absent := range []string{"vfoxExecutable", "activityView", "webInterface", "webPort", "webCertificate", "webKey", "remoteAccess"} {
		if strings.Contains(text, absent) {
			t.Errorf("%s must be omitted while it is not set: %s", absent, text)
		}
	}
}

func TestSettingsIgnoreMalformedValuesAndKeepUnknownKeys(t *testing.T) {
	parsed := settings.SettingsFromJSON(decode(t, `{"theme":"purple","useSystemColor":"yes",`+
		`"seedColor":"#fff","motion":"wild","language":42,"vfoxExecutable":"",`+
		`"extraEnvironment":{"A":"1","B":2},"railExpanded":1,"overviewList":1,"webInterface":"yes","lightweight":1,`+
		`"webRemote":"on","webPort":"8080","webCertificate":7,"remoteAccess":"yes","activityView":2,"future":true}`))
	if parsed.Theme != settings.ThemeSystem || !parsed.UseSystemColor ||
		parsed.SeedColor != settings.DefaultSeedColor || parsed.Motion != settings.MotionSystem ||
		parsed.Language != settings.LanguageSystem ||
		parsed.VfoxExecutable != "" || !reflect.DeepEqual(parsed.ExtraEnvironment, map[string]string{"A": "1"}) ||
		parsed.RailExpanded || parsed.OverviewList || parsed.Lightweight || parsed.WebRemote ||
		parsed.WebPort != 0 || parsed.WebCertificate != "" || parsed.ActivityView != "" {
		t.Errorf("got %#v", parsed)
	}
	raw, err := json.Marshal(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"future":true`) {
		t.Errorf("unknown keys must survive: %s", raw)
	}
	if got := settings.SettingsFromJSON(decode(t, `[1,2]`)); !got.Equal(settings.DefaultSettings()) {
		t.Errorf("got %#v", got)
	}
	if got := settings.SettingsFromJSON(decode(t, `{"extraEnvironment":["x"]}`)); len(got.ExtraEnvironment) != 0 {
		t.Errorf("got %#v", got)
	}
	if got := settings.SettingsFromJSON(decode(t, `{"seedColor":true}`)); got.SeedColor != settings.DefaultSeedColor {
		t.Errorf("a boolean is not a colour: %#v", got)
	}
}

func TestSettingsKeepHowMuchTheInterfaceMoves(t *testing.T) {
	for text, want := range map[string]settings.MotionPreference{
		`{}`:                   settings.MotionSystem,
		`{"motion":"system"}`:  settings.MotionSystem,
		`{"motion":"full"}`:    settings.MotionFull,
		`{"motion":"reduced"}`: settings.MotionReduced,
		`{"motion":true}`:      settings.MotionSystem,
	} {
		if got := settings.SettingsFromJSON(decode(t, text)).Motion; got != want {
			t.Errorf("%s: got %q, want %q", text, got, want)
		}
	}
	if settings.DefaultSettings().Equal(settings.SettingsFromJSON(decode(t, `{"motion":"full"}`))) {
		t.Error("settings that differ in motion are not equal")
	}
}

func TestSettingsKeepTheSearchOfEachPlugin(t *testing.T) {
	parsed := settings.SettingsFromJSON(decode(t, `{"searches":{"java":"tem","jdk":"zulu","empty":"","number":1}}`))
	if want := map[string]string{"java": "tem", "jdk": "zulu"}; !reflect.DeepEqual(parsed.Searches, want) {
		t.Errorf("only the choices that are text count: %#v", parsed.Searches)
	}
	if got := settings.SettingsFromJSON(decode(t, `{"searches":["java"]}`)); len(got.Searches) != 0 {
		t.Errorf("a list is no map of choices: %#v", got.Searches)
	}
	raw, err := json.Marshal(settings.DefaultSettings())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"searches":{}`) {
		t.Errorf("no choice is written as an empty object: %s", raw)
	}
	var nothing settings.AppSettings
	if raw, err := json.Marshal(nothing); err != nil || !strings.Contains(string(raw), `"searches":{}`) {
		t.Errorf("a nil map is written as an empty object too: %s %v", raw, err)
	}

	changed := parsed.Clone()
	changed.Searches["java"] = "open"
	if parsed.Searches["java"] != "tem" {
		t.Error("a clone shares no map with its original")
	}
	if parsed.Equal(changed) {
		t.Error("another choice is a difference")
	}
	delete(changed.Searches, "jdk")
	changed.Searches["java"] = "tem"
	if parsed.Equal(changed) {
		t.Error("a forgotten choice is a difference")
	}
}

func TestSettingsCompareByValue(t *testing.T) {
	base := settings.DefaultSettings()
	if base.Lightweight || base.WebRemote {
		t.Error("the lightweight mode and the access of other devices are off by default")
	}
	other := base
	other.ExtraEnvironment = map[string]string{}
	if !base.Equal(other) {
		t.Error("empty and missing environments are equal")
	}
	other.RailExpanded = true
	if base.Equal(other) {
		t.Error("expected a difference")
	}
	for name, change := range map[string]func(*settings.AppSettings){
		"the lightweight mode":        func(s *settings.AppSettings) { s.Lightweight = true },
		"the list of the overview":    func(s *settings.AppSettings) { s.OverviewList = true },
		"the picture of the tasks":    func(s *settings.AppSettings) { s.ActivityView = "orbit" },
		"the access of other devices": func(s *settings.AppSettings) { s.WebRemote = true },
		"the port":                    func(s *settings.AppSettings) { s.WebPort = 9000 },
		"the certificate":             func(s *settings.AppSettings) { s.WebCertificate = "cert.pem" },
		"the key":                     func(s *settings.AppSettings) { s.WebKey = "key.pem" },
	} {
		changed := base.Clone()
		change(&changed)
		if base.Equal(changed) {
			t.Errorf("%s is a difference", name)
		}
	}
	// The default port is the port of a setting that was never made, so that choosing it
	// again is no difference.
	same := base.Clone()
	same.WebPort = settings.DefaultWebPort
	if !base.Equal(same) {
		t.Error("the default port and no port are the same port")
	}
}

func TestTheRetiredWebInterfaceSwitchIsReadAndNeverWritten(t *testing.T) {
	// The switches of the first versions, webInterface and remoteAccess, turned on a server on this computer. Neither
	// does any more: they are not kept as unknown keys, and what was written before is not written again.
	for _, text := range []string{`{"webInterface":true}`, `{"remoteAccess":true}`} {
		parsed := settings.SettingsFromJSON(decode(t, text))
		if parsed.WebRemote || parsed.Lightweight {
			t.Errorf("%s changes no other setting: %#v", text, parsed)
		}
		raw, err := json.Marshal(parsed)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), "webInterface") || strings.Contains(string(raw), "remoteAccess") {
			t.Errorf("%s is written again: %s", text, raw)
		}
		if _, kept := parsed.Unknown[strings.Trim(strings.Split(text, ":")[0], `{"`)]; kept {
			t.Errorf("%s is kept as an unknown key", text)
		}
	}
}

func TestThePortOfTheWebInterfaceIsOneThatAnApplicationMayListenOn(t *testing.T) {
	for _, port := range []int{settings.MinWebPort, 8080, settings.MaxWebPort} {
		if !settings.ValidWebPort(port) {
			t.Errorf("%d is a port to listen on", port)
		}
	}
	for _, port := range []int{-1, 0, 80, settings.MinWebPort - 1, settings.MaxWebPort + 1} {
		if settings.ValidWebPort(port) {
			t.Errorf("%d is no port to listen on", port)
		}
	}
	if got := (settings.AppSettings{}).EffectiveWebPort(); got != settings.DefaultWebPort {
		t.Errorf("no choice is the default port, got %d", got)
	}
	if got := (settings.AppSettings{WebPort: 9000}).EffectiveWebPort(); got != 9000 {
		t.Errorf("a choice is the port, got %d", got)
	}
	for _, text := range []string{`{"webPort":80}`, `{"webPort":70000}`, `{"webPort":8080.5}`, `{"webPort":"8080"}`, `{"webPort":null}`} {
		if got := settings.SettingsFromJSON(decode(t, text)); got.WebPort != 0 {
			t.Errorf("%s: a port that cannot be one is no choice, got %d", text, got.WebPort)
		}
	}
	if got := settings.SettingsFromJSON(decode(t, `{"webPort":8080}`)); got.WebPort != 8080 {
		t.Errorf("got %d", got.WebPort)
	}
}

func TestThePublicAddressOfTheWebInterface(t *testing.T) {
	for _, good := range []string{"https://vfox.example.com", "http://vfox.example.com:8080", "https://vfox.example.com/"} {
		if !settings.ValidWebAddress(good) {
			t.Errorf("%q is a URL to publish the interface at", good)
		}
	}
	for _, bad := range []string{"", "vfox.example.com", "ftp://vfox.example.com", "https://", "https://vfox.example.com/app"} {
		if settings.ValidWebAddress(bad) {
			t.Errorf("%q is no URL of the interface", bad)
		}
	}
	if got := (settings.AppSettings{WebPublicAddress: "https://vfox.example.com/"}).EffectiveWebAddress(); got != "https://vfox.example.com" {
		t.Errorf("the address has no trailing slash, got %q", got)
	}
	// A settings file with the address keeps it, and one with a bad address ignores it.
	got := settings.SettingsFromJSON(decode(t, `{"webPublicAddress":"https://vfox.example.com"}`))
	if got.WebPublicAddress != "https://vfox.example.com" {
		t.Errorf("the address is read, got %q", got.WebPublicAddress)
	}
	if got := settings.SettingsFromJSON(decode(t, `{"webPublicAddress":"not a URL"}`)); got.WebPublicAddress != "" {
		t.Errorf("an address that is not a URL is ignored, got %q", got.WebPublicAddress)
	}
	// Equal sees it, so a change of only the address is saved.
	base := settings.DefaultSettings()
	other := base.Clone()
	other.WebPublicAddress = "https://vfox.example.com"
	if base.Equal(other) {
		t.Error("a settings with another public address is not the same")
	}
}

// The colour scheme follows the accent of the desktop while the settings say so and there is one, and else the colour
// that the settings choose.
func TestTheSeedOfTheColourScheme(t *testing.T) {
	s := settings.DefaultSettings()
	s.SeedColor = 0xFF3F6FD8
	for _, check := range []struct {
		name         string
		system       bool
		accent, want uint32
	}{
		{"the accent of the desktop", true, 0xFF8800CC, 0xFF8800CC},
		{"an accent is opaque", true, 0x808800CC, 0xFF8800CC},
		{"a desktop without an accent", true, 0, 0xFF3F6FD8},
		{"a transparent accent is none", true, 0x008800CC, 0xFF3F6FD8},
		{"the colour of the settings", false, 0xFF8800CC, 0xFF3F6FD8},
	} {
		s.UseSystemColor = check.system
		if got := s.ColorSeed(check.accent); got != check.want {
			t.Errorf("%s: %#x, want %#x", check.name, got, check.want)
		}
	}
}

func TestLanguageCodes(t *testing.T) {
	if settings.LanguageSystem.LanguageCode() != "" || settings.LanguageEnglish.LanguageCode() != "en" ||
		settings.LanguageSimplifiedChinese.LanguageCode() != "zh" {
		t.Error("wrong language codes")
	}
}

func TestEnvironmentLines(t *testing.T) {
	parsed := settings.ParseEnvironmentLines("# mirrors\nA=1\n\n B = x=y \nnot valid\n1X=2\n")
	if !reflect.DeepEqual(parsed.Variables, map[string]string{"A": "1", "B": "x=y"}) ||
		!reflect.DeepEqual(parsed.InvalidLines, []int{5, 6}) {
		t.Errorf("got %#v", parsed)
	}
	if got := settings.FormatEnvironmentLines(map[string]string{"B": "2", "A": "1"}); got != "A=1\nB=2" {
		t.Errorf("got %q", got)
	}
}

func TestSettingsPath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix paths; see store_windows_test.go")
	}
	if got := settings.SettingsPath(map[string]string{"XDG_CONFIG_HOME": "/x", "HOME": "/h"}, "/fallback"); got != "/x/vfox-plus/settings.json" {
		t.Errorf("got %q", got)
	}
	if got := settings.SettingsPath(map[string]string{"XDG_CONFIG_HOME": "relative", "HOME": "/h"}, "/fallback"); got != "/h/.config/vfox-plus/settings.json" {
		t.Errorf("got %q", got)
	}
	if got := settings.SettingsPath(map[string]string{}, "/fallback"); got != "/fallback/.config/vfox-plus/settings.json" {
		t.Errorf("got %q", got)
	}
}

func TestJsonStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "settings.json")
	store := settings.JSONFileSettingsStore{Path: path}
	if got := store.Load(); !got.Equal(settings.DefaultSettings()) {
		t.Errorf("got %#v", got)
	}
	want := settings.DefaultSettings()
	want.Theme = settings.ThemeLight
	want.ExtraEnvironment = map[string]string{"K": "é"}
	if err := store.Save(want); err != nil {
		t.Fatal(err)
	}
	if got := store.Load(); !got.Equal(want) {
		t.Errorf("got %#v", got)
	}
	content, err := os.ReadFile(path) //nolint:gosec // The path is a file of the test.
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(string(content), "}\n") || !strings.Contains(string(content), `"K": "é"`) {
		t.Errorf("got %q", content)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 {
		t.Errorf("temporary files must not be left behind: %v %v", entries, err)
	}
}

func TestJsonStoreCorruptedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := (settings.JSONFileSettingsStore{Path: path}.Load()); !got.Equal(settings.DefaultSettings()) {
		t.Errorf("got %#v", got)
	}
}

// The settings of other environments are kept by their ID, besides those of the
// machine of the application, which stay at the top level.
func TestSettingsOfEnvironments(t *testing.T) {
	var decoded interface{}
	if err := json.Unmarshal([]byte(`{"vfoxExecutable": "/usr/bin/vfox", "environments": {
		"wsl:Ubuntu": {"vfoxExecutable": "/opt/vfox", "extraEnvironment": {"A": "1", "B": 2}},
		"container:0123456789ab": {}, "local": {"vfoxExecutable": "/x"}, "": {"vfoxExecutable": "/y"}, "bad": 1}}`), &decoded); err != nil {
		t.Fatal(err)
	}
	s := settings.SettingsFromJSON(decoded)
	want := map[string]settings.EnvironmentSettings{"wsl:Ubuntu": {VfoxExecutable: "/opt/vfox", ExtraEnvironment: map[string]string{"A": "1"}}}
	if !maps.EqualFunc(s.Environments, want, settings.EnvironmentSettings.Equal) {
		t.Fatalf("environments %+v", s.Environments)
	}
	if s.Environment(settings.LocalEnvironment).VfoxExecutable != "/usr/bin/vfox" || s.Environment("wsl:Ubuntu").VfoxExecutable != "/opt/vfox" {
		t.Errorf("environment %+v", s)
	}
	encoded, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var again interface{}
	if err := json.Unmarshal(encoded, &again); err != nil {
		t.Fatal(err)
	}
	if !settings.SettingsFromJSON(again).Equal(s) {
		t.Errorf("read back %s", encoded)
	}
	changed := s.Clone()
	e := changed.Environment("wsl:Ubuntu")
	e.ExtraEnvironment["A"] = "2"
	changed.SetEnvironment("wsl:Ubuntu", e)
	if changed.Equal(s) || s.Environments["wsl:Ubuntu"].ExtraEnvironment["A"] != "1" {
		t.Errorf("a change of a clone: %+v", s.Environments)
	}
	changed.SetEnvironment("wsl:Ubuntu", settings.EnvironmentSettings{})
	changed.SetEnvironment(settings.LocalEnvironment, settings.EnvironmentSettings{})
	if len(changed.Environments) != 0 || changed.VfoxExecutable != "" || changed.ExtraEnvironment == nil {
		t.Errorf("forgotten: %+v", changed)
	}
}

// The folders of the projects of each environment are kept with its settings, each
// once.
func TestTheProjectsOfEnvironments(t *testing.T) {
	var decoded interface{}
	if err := json.Unmarshal([]byte(`{"projects": ["/work/a", "/work/a", "", 3, "/work/b"],
		"environments": {"wsl:Ubuntu": {"projects": ["/home/me/c"]}}}`), &decoded); err != nil {
		t.Fatal(err)
	}
	s := settings.SettingsFromJSON(decoded)
	if !reflect.DeepEqual(s.Projects, []string{"/work/a", "/work/b"}) ||
		!reflect.DeepEqual(s.Environment("wsl:Ubuntu").Projects, []string{"/home/me/c"}) {
		t.Fatalf("%+v %+v", s.Projects, s.Environments)
	}
	encoded, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var again interface{}
	if err := json.Unmarshal(encoded, &again); err != nil {
		t.Fatal(err)
	}
	if !settings.SettingsFromJSON(again).Equal(s) {
		t.Errorf("read back %s", encoded)
	}
	changed := s.Clone()
	local := changed.Environment(settings.LocalEnvironment)
	local.Projects = append(local.Projects[:1], "/work/c")
	changed.SetEnvironment(settings.LocalEnvironment, local)
	if changed.Equal(s) || s.Projects[1] != "/work/b" {
		t.Errorf("a change of a clone: %+v", s.Projects)
	}
	if local.SameLaunch(s.Environment(settings.LocalEnvironment)) == false || local.Equal(s.Environment(settings.LocalEnvironment)) {
		t.Error("projects change nothing about how vfox runs")
	}
}
