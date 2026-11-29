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

// The pictures of the overview: the conveyor of the installations with its
// stages in words, and the map of what is in use
// (docs/en/dev/ui-spec.md#overview).

import (
	mui "github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/state"
	"github.com/version-fox/vfox-plus/mygo/state/scene"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/picture"
)

// The values of the choice between the map and the lists of what is in use,
// which gives up its icons, and at last becomes a dropdown, where it would be
// wider than viewChoiceWidth dp or than viewChoiceShare of the page.
const (
	viewMap         = "map"
	viewList        = "list"
	viewChoiceWidth = 240
	viewChoiceShare = 0.55
)

// conveyorCard is the conveyor of the installations and, under it, the stages
// of the one that it shows.
func (a *App) conveyorCard(k kit.Ctx, pipeline scene.Pipeline) {
	parcel, shown := pipeline.Shown()
	description := a.T("conveyorQueued", "count", len(pipeline.Queue))
	if shown {
		description = a.parcelSays(parcel)
	}
	picture.Conveyor(k, picture.ConveyorSpec{
		ID: "conveyor", Pipeline: pipeline, Description: description,
		Stations: [4]string{a.T("conveyorResolve"), a.T("conveyorDownload"), a.T("conveyorVerify"), a.T("conveyorUnpack")},
		Failed:   a.T("conveyorFailed"), Shelf: a.T("conveyorShelf"),
		Percent: func(percent int) string { return a.T("conveyorPercent", "percent", percent) },
		Queued:  func(count int) string { return a.T("conveyorQueued", "count", count) },
		OnClick: a.showTasks,
	})
	if shown {
		a.conveyorSteps(k, parcel)
	}
}

// parcelSays says what an installation does, or did.
func (a *App) parcelSays(parcel scene.Parcel) string {
	key := "conveyorInstalling"
	switch state.TaskStatus(parcel.Status) {
	case state.TaskSucceeded:
		key = "conveyorDone"
	case state.TaskFailed:
		key = "conveyorBroke"
	case state.TaskCancelled:
		key = "conveyorCancelled"
	}
	return a.T(key, "name", parcel.Sdk, "version", parcel.Version)
}

// conveyorSteps are the stages of an installation in a row of chips: those that
// are over, the one that it is at, and those to come.
func (a *App) conveyorSteps(k kit.Ctx, parcel scene.Parcel) {
	cs := k.Colors()
	steps := []struct{ name, icon string }{
		{a.T("conveyorResolve"), "search"}, {a.T("conveyorDownload"), "install"}, {a.T("conveyorVerify"), "verified"},
		{a.T("conveyorUnpack"), "unpack"}, {a.T("conveyorInstalled"), "succeeded"},
	}
	at, status := parcel.Station(), state.TaskStatus(parcel.Status)
	mui.Row(k.Key("steps")).Wrap().Gap(gapS).GapY(gapXS).Margin(gapM, gapXS, 0, gapXS).Children(func() {
		for i, step := range steps {
			name, icon, said := step.name, step.icon, a.T("conveyorStepWaiting")
			background, foreground := cs.SurfaceContainerHigh, cs.OnSurfaceVariant
			switch {
			case i < at || status == state.TaskSucceeded:
				background, foreground, icon, said = cs.TertiaryContainer, cs.OnTertiaryContainer, "check", a.T("conveyorStepDone")
			case i != at:
			case status == state.TaskRunning:
				background, foreground, said = cs.PrimaryContainer, cs.OnPrimaryContainer, a.T("conveyorStepCurrent")
				if i == scene.StationDownload && parcel.Progress != nil {
					name += " " + a.T("conveyorPercent", "percent", int(*parcel.Progress*100+0.5))
				}
			case status == state.TaskFailed:
				background, foreground, icon, said = cs.ErrorContainer, cs.OnErrorContainer, "error", a.T("conveyorFailed")
			case status == state.TaskCancelled:
				icon, said = "cancel", a.T("taskStatusCancelled")
			}
			mui.Row(k.Context).Key(i).AlignItems(mui.Center).Gap(gapXS).Padding(gapXS, gapM, gapXS, gapS).
				Radius(kit.CornerSmall).Background(background).Label(name + ", " + said).Children(func() {
				kit.Icon(k, icon, 18, foreground, 0)
				kit.Label(k, name, kit.Type(kit.LabelLarge), foreground)
			})
		}
	})
}

// inUseSection is what is in use: the global version of each plugin, and the
// versions that each project uses, drawn as a map or listed.
func (a *App) inUseSection(k kit.Ctx, model *state.EnvModel, sdks []core.InstalledSdk, projects []projectView) {
	m := scene.Of(model, a.workspace.Tasks.Tasks()).Map
	// A map of nothing says less than the list, which says that nothing is in use.
	drawable := len(m.Links) > 0
	view := viewMap
	if a.workspace.Settings.Settings().OverviewList || !drawable {
		view = viewList
	}
	kit.GroupHeader(k, a.T("overviewInUse"), func() {
		if !drawable {
			return
		}
		kit.ButtonGroup(k, kit.ButtonGroupSpec{
			ID: "overview-view", Selected: view, MaxWidth: min(viewChoiceWidth, a.pageWidth(k)*viewChoiceShare), Collapse: true,
			OnSelect: func(value string) {
				a.updateSettings(func(s *settings.AppSettings) { s.OverviewList = value == viewList })
			},
			Segments: []kit.Segment{
				{Value: viewMap, Label: a.T("viewMap"), Icon: "map"},
				{Value: viewList, Label: a.T("viewList"), Icon: "list"},
			},
		})
	})
	if view == viewList {
		a.inUseList(k, sdks, projects)
		return
	}
	a.mapCard(k, m)
}

// mapCard is the map of what is in use.
func (a *App) mapCard(k kit.Ctx, m scene.Map) {
	count := map[scene.NodeKind]int{}
	for _, n := range m.Nodes {
		count[n.Kind]++
	}
	picture.Atlas(k, picture.AtlasSpec{
		ID: "atlas", Map: m,
		Planes: [3]string{a.T("mapProjects"), a.T("mapVersions"), a.T("mapPlugins")}, Global: a.T("mapGlobal"),
		Description: a.T("mapDescription", "projects", count[scene.KindProject], "versions", count[scene.KindVersion], "plugins", count[scene.KindPlugin]),
		Describe:    a.nodeSays,
		OnOpen:      func(n scene.Node) { a.openNode(m, n) },
	})
}

// nodeSays says what a node of the map stands for.
func (a *App) nodeSays(n scene.Node) string {
	var key string
	switch n.Kind {
	case scene.KindGlobal:
		return a.T("mapNodeGlobal")
	case scene.KindProject:
		key = "mapNodeProject"
		if n.State == scene.StateMissing {
			key = "mapNodeProjectMissing"
		}
		return a.T(key, "name", n.Label)
	case scene.KindVersion:
		key = "mapNodeVersion"
		switch n.State {
		case scene.StateMissing:
			key = "mapNodeVersionMissing"
		case scene.StateInstalling:
			key = "mapNodeVersionInstalling"
		}
		return a.T(key, "name", n.Sdk, "version", n.Label)
	}
	if n.State == scene.StateMissing {
		return a.T("mapNodePluginMissing", "name", n.Sdk)
	}
	return a.T("mapNodePlugin", "name", n.Sdk, "count", n.Versions)
}

// openNode opens the page of what a node stands for: a project, the versions of
// a plugin, or, for what is missing, the project that misses it.
func (a *App) openNode(m scene.Map, n scene.Node) {
	switch n.Kind {
	case scene.KindProject:
		a.showProject(n.Path)
		return
	case scene.KindGlobal:
		a.showSdk("")
		return
	}
	if n.State == scene.StateMissing {
		if project, ok := missedBy(m, n); ok {
			a.showProject(project.Path)
			return
		}
	}
	a.showSdk(n.Sdk)
}

// missedBy is the first project that uses what a node stands for, a version or
// a plugin, and misses it.
func missedBy(m scene.Map, missing scene.Node) (scene.Node, bool) {
	nodes := make(map[string]scene.Node, len(m.Nodes))
	for _, n := range m.Nodes {
		nodes[n.ID] = n
	}
	for _, link := range m.Links {
		from, to := nodes[link.From], nodes[link.To]
		if from.Kind != scene.KindProject || link.State != scene.StateMissing {
			continue
		}
		if to.ID == missing.ID || missing.Kind == scene.KindPlugin && to.Sdk == missing.Sdk {
			return from, true
		}
	}
	return scene.Node{}, false
}
