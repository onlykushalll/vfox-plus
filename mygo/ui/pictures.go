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

// The pictures of the overview: that of the installations, in the mode that the
// user chooses, with its stages in words, and the map of what is in use
// (docs/en/dev/ui-spec.md#overview).

import (
	mui "github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/scene"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/state"
	layout "github.com/version-fox/vfox-plus/mygo/state/scene"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/picture"
)

// The values of the choice between the map and the lists of what is in use,
// which gives up its icons, and at last becomes a dropdown, where it would be
// wider than viewChoiceWidth dp or than viewChoiceShare of the page. The choice
// of the picture of the installations gives up its icons too, and becomes a
// button with a menu beyond modeChoiceShare of the page.
const (
	viewMap         = "map"
	viewList        = "list"
	viewChoiceWidth = 240
	viewChoiceShare = 0.55
	modeChoiceShare = 0.6
)

// activityHeader is the title of what installs, with the choice of how it is
// pictured, which the settings keep, and the way to all tasks.
func (a *App) activityHeader(k kit.Ctx) {
	kit.GroupHeader(k, a.T("overviewActivity"), func() {
		kit.ButtonGroup(k, kit.ButtonGroupSpec{
			ID: "activity-view", Selected: string(a.activityMode()), MaxWidth: a.pageWidth(k) * modeChoiceShare, Collapse: true,
			OnSelect: func(value string) {
				a.updateSettings(func(s *settings.AppSettings) { s.ActivityView = value })
			},
			Segments:      picture.ModeSegments(func(key string) string { return a.T(key) }),
			CollapsedName: func(name string) string { return a.T("activityView", "name", name) },
		}).Margin(0, gapS, 0, 0)
		a.allTasksButton(k)
	}).AlignItems(mui.Center)
}

// activityMode is the mode of the picture of the installations.
func (a *App) activityMode() picture.Mode {
	return picture.ParseMode(a.workspace.Settings.Settings().ActivityView)
}

// activityCard is the picture of the installations on their way and, under it,
// the stages of the one that it shows.
func (a *App) activityCard(k kit.Ctx, pipeline scene.Pipeline) {
	parcel, shown := pipeline.Shown()
	description := a.T("conveyorQueued", "count", len(pipeline.Queue))
	if shown {
		description = a.parcelSays(parcel)
	}
	picture.Activity(k, picture.ActivitySpec{
		ID: "activity", Mode: a.activityMode(), Pipeline: pipeline, Description: description,
		Words: a.stageWords(), Shelf: a.T("conveyorShelf"),
		Queued:  func(count int) string { return a.T("conveyorQueued", "count", count) },
		OnClick: a.showTasks,
	})
	if shown {
		picture.Stages(k, parcel, a.stageWords()).Margin(gapM, gapXS, 0, gapXS)
	}
}

// parcelSays says what an installation does, or did.
func (a *App) parcelSays(parcel scene.Parcel) string {
	return a.T(picture.ParcelMessage(parcel), "name", parcel.Sdk, "version", parcel.Version)
}

// stageWords are the words of the stages of an installation.
func (a *App) stageWords() picture.StageWords {
	return picture.StageWords{
		Names: [5]string{
			a.T("conveyorResolve"), a.T("conveyorDownload"), a.T("conveyorVerify"), a.T("conveyorUnpack"), a.T("conveyorInstalled"),
		},
		Percent: func(percent int) string { return a.T("conveyorPercent", "percent", percent) },
		Done:    a.T("conveyorStepDone"), Current: a.T("conveyorStepCurrent"), Waiting: a.T("conveyorStepWaiting"),
		Failed: a.T("conveyorFailed"), Cancelled: a.T("taskStatusCancelled"),
	}
}

// inUseSection is what is in use: the global version of each plugin, and the
// versions that each project uses, drawn as a map or listed.
func (a *App) inUseSection(k kit.Ctx, model *state.EnvModel, sdks []core.InstalledSdk, projects []projectView) {
	m := layout.Of(model, a.workspace.Tasks.Tasks()).Map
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
		Bands: [3]string{a.T("mapProjects"), a.T("mapVersions"), a.T("mapPlugins")}, Global: a.T("mapGlobal"),
		Description: a.T("mapDescription", "projects", count[scene.KindProject], "versions", count[scene.KindVersion], "plugins", count[scene.KindPlugin]),
		Describe:    a.nodeSays,
		OnOpen:      func(n scene.Node) { a.openNode(m, n) },
	})
}

// nodeSays says what a node of the map stands for.
func (a *App) nodeSays(n scene.Node) string {
	key, args := picture.NodeMessage(n)
	said := a.T(key, args...)
	if more := picture.NodeMore(n); more > 0 {
		said = a.T("mapNodeMore", "node", said, "count", more)
	}
	return said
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
		if project, ok := m.MissedBy(n); ok {
			a.showProject(project.Path)
			return
		}
	}
	a.showSdk(n.Sdk)
}
