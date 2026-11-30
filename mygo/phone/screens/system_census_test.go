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

// The census of the screens that list the SDKs besides those of vfox (kit.Census,
// docs/en/dev/design-system.md#budgets), on a computer with the SDKs of every
// official plugin (package fakemachine): in the windows of narrow and wide phones,
// with the text that the system makes larger, and in Chinese, at every place that a
// person scrolls to (see phoneWindows).

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/installs"
	"github.com/version-fox/vfox-plus/mygo/core/profile"
	"github.com/version-fox/vfox-plus/mygo/core/profile/profiletest"
	"github.com/version-fox/vfox-plus/mygo/internal/fakemachine"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
	"github.com/version-fox/vfox-plus/mygo/state"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// phoneWindow is the window of a phone that the census draws a screen in.
type phoneWindow struct {
	width, height int
	scale         float32
	language      i18n.Language
	dark          bool
}

// The windows of the census: a narrow and a wide phone, with the text of the system
// at 100 to 200 %, in English, the wide one in the dark theme, and the narrow one in
// Chinese. With the race detector, which makes drawing many times slower, only
// narrowestWindow, which leaves the least room.
var (
	narrowestWindow = phoneWindow{360, 780, 2, i18n.English, false}
	phoneWindows    = []phoneWindow{
		{360, 780, 1, i18n.English, false},
		{360, 780, 1.3, i18n.English, false},
		narrowestWindow,
		{412, 915, 1.5, i18n.English, false},
		{412, 915, 1, i18n.English, true},
		{360, 780, 1, i18n.Chinese, false},
		{360, 780, 2, i18n.Chinese, false},
	}
)

// censusWindows are the windows of the census that this run takes of windows.
func censusWindows(windows ...phoneWindow) []phoneWindow {
	if raceDetector {
		return []phoneWindow{narrowestWindow}
	}
	return windows
}

func (w phoneWindow) String() string {
	name := fmt.Sprintf("%dx%d-%.0f-%s", w.width, w.height, w.scale*100, w.language)
	if w.dark {
		name += "-dark"
	}
	return name
}

// officialSystem is what a computer of goos with the SDKs of every official plugin
// answers: those of fakemachine, some of whose plugins are added, with the names that
// linking them takes, the commands of plugins without an install, and plugins whose
// look failed, cannot run or leaves an SDK out.
func officialSystem(t *testing.T, goos string) remote.System {
	t.Helper()
	root := t.TempDir()
	if err := fakemachine.Write(root, goos); err != nil {
		t.Fatal(err)
	}
	rules := profiletest.Registry(t, profile.Platform{OS: goos, Arch: "amd64"}).Installs()
	_, found, err := fakemachine.Finder(root, goos, env.LocalID)(env.LocalID, rules)
	if err != nil {
		t.Fatal(err)
	}
	added := []string{"flutter", "golang", "java", "maven", "nodejs", "python"}
	system := remote.System{
		Vfox:    remote.VfoxStatus{Availability: remote.AvailabilityReady, Version: "1.1.0"},
		Outside: []remote.OutsideSDK{},
		Plugins: []remote.PluginDetection{
			{Plugin: "flutter", State: remote.DetectionDone, Skipped: []remote.Skipped{
				{Version: "3.47.7-x64", Reason: remote.SkippedLinked, Existing: "3.47.7-x64", Path: "/home/u/development/flutter"},
			}},
			{Plugin: "golang", State: remote.DetectionRunning},
			{Plugin: "java", State: remote.DetectionFailed, Error: "plugin [Detect] method error: attempt to index a non-table object(nil) with key 'home'"},
			{Plugin: "maven", State: remote.DetectionUnsupported},
			{Plugin: "nodejs", State: remote.DetectionDone},
			{Plugin: "python", State: remote.DetectionDone},
		},
	}
	for _, plugin := range testsupport.OfficialPlugins {
		sdk := remote.OutsideSDK{Plugin: plugin, Added: slices.Contains(added, plugin), Installs: []remote.OutsideInstall{}}
		taken := map[string]bool{}
		for _, install := range found {
			if install.Plugin != plugin {
				continue
			}
			one := remote.OutsideInstall{Version: install.Version, Path: install.Path, Shared: install.Shared}
			for _, id := range install.Sources {
				name, _ := installs.SourceName(id)
				one.Sources = append(one.Sources, remote.InstallSource{ID: id, Name: name})
			}
			if !install.Shared {
				for _, name := range state.LinkNames(install.Version, install.Sources) {
					if !taken[name] {
						one.Name, taken[name] = name, true
						break
					}
				}
			}
			if sdk.Added && len(sdk.Installs) == 0 {
				one.Note = "installed with the system"
			}
			sdk.Installs = append(sdk.Installs, one)
		}
		if len(sdk.Installs) == 0 {
			if sdk.Added {
				continue
			}
			sdk.Commands = []remote.Command{{Name: plugin, Path: "/usr/local/bin/" + plugin}}
		}
		system.Outside = append(system.Outside, sdk)
	}
	return system
}

// takePhoneCensus draws the screen as it settles, and fails where its census is over
// a budget, which a Chinese screen is not for the words of its copy.
func takePhoneCensus(t *testing.T, root *Root, tt *ui.Tester, window phoneWindow, name string) {
	t.Helper()
	settle(tt)
	img := tt.Image()
	census := kit.TakeCensus(root.env.Reg.Nodes(), ui.Rect{W: float32(window.width), H: float32(window.height)}, img)
	census.Scrolls = true
	over := census.Over()
	if window.language != i18n.English {
		over = census.OverLayout()
	}
	if len(over) > 0 {
		pairSavePicture(t, tt, "census-"+name+"-"+window.String())
		t.Errorf("%s is over the budgets of the design system:\n  %s", name, strings.Join(over, "\n  "))
	}
}

// censusScrolled takes the census of the screen at each place of its list, from where
// it is to its end.
func censusScrolled(t *testing.T, root *Root, tt *ui.Tester, window phoneWindow, name string) {
	t.Helper()
	var last []byte
	for step := range 80 {
		takePhoneCensus(t, root, tt, window, fmt.Sprintf("%s-%d", name, step))
		shown := tt.Image().Pix
		if bytes.Equal(shown, last) {
			return
		}
		last = slices.Clone(shown)
		tt.Scroll(float32(window.width)/2, float32(window.height)/2, 0, float32(window.height)/3)
	}
	t.Errorf("%s: the list does not end", name)
}

// censusPhone is the window of a phone paired with the computer fd, whose labels
// register what they show.
func censusPhone(t *testing.T, fd *pairDesktop, window phoneWindow) (*Root, *ui.Tester) {
	t.Helper()
	root := pairSavedRoot(t, fd.server.URL, fd.certificate, true)
	i18n.SetLanguage(window.language)
	root.env.Reg.CollectText = true
	pairStartService(t, root)
	tt := ui.NewTesterWith(root.View, window.width, window.height, ui.TesterOptions{
		Preferences: ui.Preferences{TextScale: window.scale, ReduceMotion: true}, Dark: window.dark,
	})
	pairWaitUntil(t, tt, "the connection", func() bool { return root.Service().Status().Session == app.Paired })
	return root, tt
}

func TestTheSDKsOfTheSystemAreWithinTheBudgetsOfTheCensus(t *testing.T) {
	systems := map[string]string{}
	for _, goos := range []string{"linux", "windows"} {
		systems[goos] = systemJSON(t, officialSystem(t, goos))
	}
	for _, window := range censusWindows(phoneWindows...) {
		goos := "linux"
		if window.width > 400 {
			goos = "windows"
		}
		t.Run(window.String(), func(t *testing.T) {
			fd := newPairDesktop(t)
			fd.system = systems[goos]
			root, tt := censusPhone(t, fd, window)
			root.App().Push(app.Page{Kind: app.PageSystem})
			pairWaitUntil(t, tt, "the SDKs of the system", func() bool {
				_, loaded := root.Service().System().Value()
				return loaded
			})
			censusScrolled(t, root, tt, window, "system")
			// Two installs selected, and the toolbar that links them.
			root.App().Pop()
			settle(tt)
			root.App().Push(app.Page{Kind: app.PageSystem})
			settle(tt)
			selected := 0
			for _, n := range root.env.Reg.Nodes() {
				if n.Role == kit.RoleListItem && n.Click != nil && selected < 2 {
					n.Click()
					selected++
				}
			}
			censusScrolled(t, root, tt, window, "selected")
			// The question that lists everything that is ready to link.
			press(t, root, tt, "", i18n.Text("systemSelectAll"))
			system, _ := root.Service().System().Value()
			press(t, root, tt, "", message("systemLinkSelected", "count", unmanaged(system)))
			if !root.env.HasDialog() {
				t.Fatalf("no question asks to link the SDKs: %q", shownTexts(root))
			}
			censusScrolled(t, root, tt, window, "link-selected")
		})
	}
}

// The page of a plugin that lists the installs of its SDK that it does not report,
// and the dialog that links one, are within the budgets of the census.
func TestThePageOfAPluginWithOtherInstallsIsWithinTheBudgetsOfTheCensus(t *testing.T) {
	system := officialSystem(t, "linux")
	windows := censusWindows(phoneWindow{360, 780, 1, i18n.English, false}, narrowestWindow, phoneWindow{360, 780, 2, i18n.Chinese, false})
	for _, window := range windows {
		t.Run(window.String(), func(t *testing.T) {
			fake := detectFake(t)
			fake.System = &system
			fake.Inventory.Installed.Value = []remote.InstalledSdk{{Name: "python"}}
			fake.Found["python"] = []remote.Detected{{Version: "3.12.3", Path: "/usr", Note: "of the system"}}
			root := sdkRoot(t, fake)
			i18n.SetLanguage(window.language)
			root.env.Reg.CollectText = true
			tt := ui.NewTesterWith(root.View, window.width, window.height, ui.TesterOptions{
				Preferences: ui.Preferences{TextScale: window.scale, ReduceMotion: true},
			})
			root.App().SelectTab(app.TabToolchain)
			root.App().Push(app.Page{Kind: app.PageSDK, Name: "python"})
			sdkWait(t, tt, "the installs", func() bool { return countText(root, "/home/u/miniconda3 · Conda") == 1 })
			censusScrolled(t, root, tt, window, "sdk-page")
			root.openLinkDialog("python")
			settle(tt)
			censusScrolled(t, root, tt, window, "sdk-dialog")
		})
	}
}
