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
	mui "github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/state"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// The window opens with this size in dp, unless the end-to-end tests ask for another.
const defaultWidth, defaultHeight = 1280, 820

// compactWidth is the width in dp below which the navigation moves to the bottom
// (docs/en/dev/ui-spec.md#window-and-navigation).
const compactWidth = 600

// The gaps between elements, on a grid of 4 dp.
const (
	hairline float32 = 2
	gapXS    float32 = 4
	gapS     float32 = 8
	gapM     float32 = 12
	gapL     float32 = 16
	gapXL    float32 = 24
	gapXXL   float32 = 32
)

// destination is a top-level page of the navigation.
type destination int

const (
	destOverview destination = iota
	destProjects
	destToolchain
	destSettings
	// destTasks is the list of the tasks, which the dock and the overview open: no
	// destination of the navigation.
	destTasks
)

// shellState is where the user is.
type shellState struct {
	destination destination
	// environment is the ID of the environment that the pages show, empty for the
	// machine of the application.
	environment string
	// selectedSdk is the plugin whose versions the toolchain shows.
	selectedSdk string
	// registry shows the plugin registry in place of the installed plugins of the
	// toolchain, and system the SDKs of the system.
	registry, system bool
	// selectedProject is the folder of the project that the projects page shows.
	selectedProject string
	// back is where the list of the tasks was opened from.
	back destination
	// seenFailures are the failed tasks that were seen, by ID, in the list of the
	// tasks or by dismissing the dock: other failures are news. Tasks of other
	// environments can fail after ones with greater IDs.
	seenFailures map[int]bool
}

// navigate opens a page of the navigation, or the list of the tasks.
func (a *App) navigate(d destination) {
	if d == destTasks {
		a.showTasks()
		return
	}
	if a.shell.destination != d || (a.shell.registry || a.shell.system) && d == destToolchain {
		a.shell.destination = d
		a.shell.registry, a.shell.system = false, false
		a.invalidate()
	}
}

// showSdk opens the toolchain with the plugin selected, or without any.
func (a *App) showSdk(name string) {
	a.shell.destination = destToolchain
	a.shell.selectedSdk, a.shell.registry, a.shell.system = name, false, false
	// Choosing a plugin shows its versions, also when the ones to download were open.
	if d := a.pages.detail; d != nil && d.name == name {
		d.browsing = false
	}
	a.invalidate()
}

// showRegistry opens the registry of the plugins in the toolchain.
func (a *App) showRegistry() {
	a.shell.destination = destToolchain
	a.shell.registry, a.shell.system = true, false
	a.invalidate()
}

// showSystem opens the SDKs of the system in the toolchain.
func (a *App) showSystem() {
	a.shell.destination = destToolchain
	a.shell.registry, a.shell.system = false, true
	a.invalidate()
}

// showProject opens the projects with the project in folder selected, or without
// any.
func (a *App) showProject(folder string) {
	a.shell.destination = destProjects
	a.shell.selectedProject = folder
	a.invalidate()
}

// showTasks opens the list of the tasks, to come back from to where it was opened.
func (a *App) showTasks() {
	if a.shell.destination != destTasks {
		a.shell.back = a.shell.destination
		a.shell.destination = destTasks
	}
	a.seeTasks()
	a.invalidate()
}

// pageKey tells pages apart for the transition between them.
type pageKey struct {
	destination destination
	unavailable bool
	// environment is that of the pages that are of one.
	environment string
	// registry shows the registry of the plugins in the toolchain, and system the
	// SDKs of the system.
	registry, system bool
}

// railWidth is the width in dp of the navigation rail once it has settled.
func (a *App) railWidth() float32 {
	if a.env.Compact {
		return 0
	}
	if a.workspace.Settings.Settings().RailExpanded {
		return 240
	}
	return 96
}

// pageWidth is the width in dp that a page is built in: the window without the
// navigation rail and the space around the page.
func (a *App) pageWidth(k kit.Ctx) float32 {
	width, _ := k.Size()
	if a.env.Compact {
		return width
	}
	return width - a.railWidth() - gapL
}

// layoutShell builds the navigation and the page.
func (a *App) layoutShell(k kit.Ctx) {
	current := a.shell.destination
	model := a.model()
	// The tasks are those of every environment; the other pages are of the one that
	// is shown.
	ofEnvironment := current != destTasks
	// The model starts without probing vfox; the first page that needs it
	// triggers the probe here, off the drawing goroutine. Settings opens
	// without it and only probes for its version and configuration section.
	if ofEnvironment && current != destSettings && model.Vfox.Availability() == state.VfoxUnknown {
		go model.Vfox.EnsureChecked()
	}
	unavailable := ofEnvironment && current != destSettings && !model.Vfox.Availability().Usable()
	key := pageKey{destination: current, unavailable: unavailable}
	if ofEnvironment {
		key.environment = model.ID()
	}
	if current == destToolchain {
		key.registry, key.system = a.shell.registry, a.shell.system
	}
	body := func() {
		if unavailable {
			a.unavailablePage(k)
			return
		}
		switch current {
		case destOverview:
			a.overviewPage(k)
		case destProjects:
			a.projectsPage(k)
		case destToolchain:
			switch {
			case a.shell.registry:
				a.pluginsPage(k)
				return
			case a.shell.system:
				a.systemPage(k)
				return
			}
			a.toolchainPage(k)
		case destTasks:
			a.tasksPage(k)
		default:
			a.settingsPage(k)
		}
	}
	page := func() {
		if !ofEnvironment || model.Vfox.Availability() != state.VfoxOutdated {
			body()
			return
		}
		mui.Column(k.Context).Grow(1).Shrink(1).Gap(gapS).Children(func() {
			banner := a.readOnlyBanner(k)
			if a.env.Compact {
				// A narrow window has no rail beside the pages, whose margins the banner
				// takes.
				banner.Margin(gapS, gapL, 0, gapL)
			}
			mui.Column(k.Context).Grow(1).Shrink(1).Children(body)
		})
	}
	destinations := []kit.NavDestination{
		{Icon: "overview", Label: a.T("navOverview")},
		{Icon: "projects", Label: a.T("navProjects")},
		{Icon: "toolchain", Label: a.T("navToolchain")},
		{Icon: "settings", Label: a.T("navSettings")},
	}
	onSelect := func(index int) { a.navigate(destination(index)) }
	selected := current
	if current == destTasks {
		// The list of the tasks is over the page that it was opened from.
		selected = a.shell.back
	}
	if a.env.Compact {
		mui.Column(k.Context).Fill().Draw(a.noteRenderer).Children(func() {
			kit.Collapsible(k, "environments", ofEnvironment && a.environmentsShown(), func() { a.environmentStrip(k) })
			kit.SwitchView(k, kit.FadeThrough, 0, key, page).Grow(1).Shrink(1)
			a.taskDock(k, gapS)
			kit.NavBar(k, kit.NavBarSpec{ID: "bar", Destinations: destinations, Selected: int(selected), OnSelect: onSelect})
		})
		return
	}
	rail := kit.NavRailSpec{
		ID: "rail", Destinations: destinations, Selected: int(selected), OnSelect: onSelect,
		Expanded: a.workspace.Settings.Settings().RailExpanded,
		OnExpandedChange: func(expanded bool) {
			a.workspace.Settings.Update(func(s settings.AppSettings) settings.AppSettings {
				s.RailExpanded = expanded
				return s
			})
		},
		ExpandTooltip: a.T("navExpand"), CollapseTooltip: a.T("navCollapse"),
	}
	if a.environmentsShown() {
		rail.Switcher = a.environmentSwitcher()
	}
	mui.Row(k.Context).Fill().AlignItems(mui.Stretch).Draw(a.noteRenderer).Children(func() {
		kit.NavRail(k, rail)
		mui.Column(k.Context).Grow(1).Shrink(1).Padding(gapL, gapL, gapL, 0).Children(func() {
			kit.SwitchView(k, kit.FadeThrough, 0, key, page).Grow(1).Shrink(1)
			a.taskDock(k, 0)
		})
	})
}

// noteRenderer records whether the frame is drawn by a GPU, for the transitions
// that the next builds start (kit.Env.Software). The painter tells only while
// it paints, so the first build assumes a GPU.
func (a *App) noteRenderer(p *mui.Painter, _ mui.Rect) { a.env.Software = !p.Accelerated() }

// headerAndBody puts a header above a body that takes the rest of the space, for
// pages that show a message instead of their content.
func headerAndBody(k kit.Ctx, header, body func()) {
	header()
	mui.Column(k.Context).Grow(1).Shrink(1).Children(body)
}
