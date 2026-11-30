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
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// installScene is a screen of installing vfox, as the census takes it: the
// environment shown and the tab, what the computer says of installing, and, for a
// dialog, the text that it shows once it is there.
type installScene struct {
	name string
	// computer is the inventory of the computer, whose vfox is missing where it is
	// "".
	computer    string
	environment string
	tab         app.Tab
	// installer changes what the computer says of installing, planned at first.
	installer func(remote.Installer) remote.Installer
	// open is the key of the button that opens the dialog, "" for a page, and
	// shows the text that the screen shows.
	open  string
	shows func() string
}

// installWindow is a window of the census of installing vfox. A dialog is opened
// in a window as tall as it needs, which is then made as short as shrunk, as a
// person makes it, where shrunk is not 0.
type installWindow struct {
	name          string
	width, height int
	scale         float32
	language      i18n.Language
	dark          bool
	shrunk        int
}

// The windows of a phone: narrow ones with large text and in Chinese, tall enough
// for all of a page or a dialog, a dark one, and a short one, where a dialog keeps
// its actions where they can be pressed. With the race detector, which makes
// drawing many times slower, only the first, which leaves little room.
var (
	installPages = []installWindow{
		{name: "narrow-200", width: 360, height: 1600, scale: 2},
		{name: "narrow-zh", width: 360, height: 900, language: i18n.Chinese},
		{name: "dark", width: 412, height: 900, dark: true},
	}
	installDialogs = []installWindow{
		{name: "narrow-200", width: 360, height: 2400, scale: 2},
		{name: "dark", width: 412, height: 1600, dark: true},
		{name: "least-200-zh", width: 360, height: 2400, scale: 2, language: i18n.Chinese, shrunk: 480},
	}
)

func installSays(key string, args ...any) func() string {
	return func() string { return message(key, args...) }
}

// The screens of installing vfox are within the budgets of the design system
// (docs/en/dev/design-system.md#budgets).
func TestTheScreensOfInstallingVfoxAreWithinTheBudgetsOfTheCensus(t *testing.T) {
	progress := 0.5
	phase := func(phase string) func(remote.Installer) remote.Installer {
		return func(i remote.Installer) remote.Installer {
			i = installAt(i, phase)
			if phase == remote.InstallDownloading {
				i.Progress = &progress
			}
			if phase == remote.InstallDone {
				i.Vfox = remote.VfoxStatus{Availability: remote.AvailabilityReady, Version: "1.1.0"}
			}
			return i
		}
	}
	scenes := []installScene{
		{name: "computer-missing", shows: installSays("vfoxMissingTitle")},
		{
			name: "computer-broken", tab: app.TabToolchain, shows: installSays("vfoxBrokenTitle"),
			computer: `{"vfox":{"availability":"broken","error":"fork/exec /home/someone/.version-fox/bin/vfox-1.0.0-linux-x86_64: permission denied"},` +
				`"installed":{"loading":false,"value":[]},"registry":{"loading":false,"value":[]},"config":{"loading":false,"value":[]},"complete":true}`,
		},
		{
			name: "computer-outdated", computer: envInventory("1.0.13", remote.AvailabilityOutdated, "go"),
			shows: installSays("installVfoxUpdate"),
		},
		{name: "environment-broken", environment: envBroken, tab: app.TabProjects, shows: installSays("installVfox")},
		{name: "looking", open: "installVfox", installer: phase(remote.InstallPlanning), shows: installSays("installVfoxLooking")},
		{
			name: "planned", open: "installVfox", environment: envUbuntu, tab: app.TabToolchain,
			installer: func(i remote.Installer) remote.Installer {
				plan := *i.Plan
				plan.Replaces = true
				i.Plan = &plan
				return i
			},
			shows: installSays("installVfoxInsteadOf", "path", "/opt/vfox"),
		},
		{name: "planned-windows", open: "installVfox", installer: func(remote.Installer) remote.Installer {
			return installPlanned("windows", remote.AvailabilityNotFound)
		}, shows: installSays("installVfoxRelease")},
		{name: "downloading", open: "installVfox", installer: phase(remote.InstallDownloading), shows: func() string {
			return installSaying("installVfoxDownloading") + " 50%"
		}},
		{name: "done", open: "installVfox", installer: phase(remote.InstallDone), shows: installSays("installVfoxTerminals")},
		{name: "failed", open: "installVfox", installer: func(i remote.Installer) remote.Installer {
			i = installAt(i, remote.InstallFailed)
			i.Error = "installing vfox into /home/u/.local/bin/vfox: vfox 1.1.0 is installed, but cannot be used: exit status 126"
			return i
		}, shows: installSays("installVfoxRelease")},
	}
	for _, scene := range scenes {
		windows := installPages
		if scene.open != "" {
			windows = installDialogs
		}
		if raceDetector {
			windows = windows[:1]
		}
		for _, window := range windows {
			t.Run(scene.name+"."+window.name, func(t *testing.T) { takeInstallCensus(t, scene, window) })
		}
	}
}

// takeInstallCensus shows the screen of scene in window, and fails for each budget
// that it is over.
func takeInstallCensus(t *testing.T, scene installScene, window installWindow) {
	t.Helper()
	fd := installEnvironments(newPairDesktop(t))
	computer := scene.computer
	if computer == "" {
		computer = envInventory("", remote.AvailabilityNotFound, "")
	}
	fd.set(func() { fd.inventory = computer })
	environment := scene.environment
	if environment == "" {
		environment = remote.LocalEnvironment
	}
	installer := installPlanned("linux", remote.AvailabilityNotFound)
	if scene.installer != nil {
		installer = scene.installer(installer)
	}
	fd.setInstaller(environment, installer)
	root, tt := installPaired(t, fd, window.width, window.height, ui.TesterOptions{
		Dark: window.dark, Preferences: ui.Preferences{TextScale: window.scale},
	})
	if window.language != "" {
		i18n.SetLanguage(window.language)
	}
	root.env.Reg.CollectText = true
	root.Service().SelectEnvironment(environment)
	root.App().SelectTab(scene.tab)
	// The frame starts the transition to the tab, which settle ends: the text that
	// the screen shows may be on the view that leaves, too.
	tt.Frame()
	settle(tt)
	if scene.open != "" {
		pairWaitFor(t, tt, i18n.Text(scene.open))
		settle(tt)
		envClick(t, tt, i18n.Text(scene.open))
	}
	pairWaitFor(t, tt, scene.shows())
	if window.shrunk != 0 {
		tt.SetSize(window.width, window.shrunk)
	}
	settle(tt)
	pairSavePicture(t, tt, "census-"+scene.name+"."+window.name)
	img := tt.Image()
	census := kit.TakeCensus(root.env.Reg.Nodes(), ui.Rect{W: float32(img.Bounds().Dx()), H: float32(img.Bounds().Dy())}, img)
	over := census.Over()
	if window.language == i18n.Chinese {
		over = census.OverLayout()
	}
	for _, budget := range over {
		t.Error(budget)
	}
}
