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

// The pictures of the overview, which the desktop draws too
// (docs/en/dev/ui-spec.md#overview): that of the installations, in the mode that
// the person chooses, with its stages in words, and the map of what is in use.
// The conveyor and the map turn sideways only as a finger drags them, so that a
// swipe up or down scrolls the page. A computer with an older vfox+ has no
// pictures, and the overview then lists what is in use.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/scene"
	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/picture"
)

// The values of the choice between the map and the lists of what is in use, and
// the share of the width that the choice of the picture of the installations has
// at most before it becomes a button with a menu.
const (
	viewMap         = "map"
	viewList        = "list"
	modeChoiceShare = 0.45
)

// message is the message of key, with each name of the pairs of names and values
// of args put in.
func message(key string, args ...any) string {
	pairs := make([]string, 0, len(args))
	for i := 0; i+1 < len(args); i += 2 {
		pairs = append(pairs, "{"+fmt.Sprint(args[i])+"}", fmt.Sprint(args[i+1]))
	}
	return strings.NewReplacer(pairs...).Replace(i18n.Text(key))
}

// activityHeader is the title of what installs, with the choice of how it is
// pictured, which the phone keeps, and the button that shows all tasks.
func (r *Root) activityHeader(k kit.Ctx) {
	width, _ := k.Size()
	kit.GroupHeader(k, i18n.Text("activity"), func() {
		kit.ButtonGroup(k, kit.ButtonGroupSpec{
			ID: "activityView", Selected: string(r.activityMode()), MaxWidth: width * modeChoiceShare, Collapse: true,
			OnSelect:      r.chooseActivity,
			Segments:      picture.ModeSegments(i18n.Text),
			CollapsedName: func(name string) string { return message("activityView", "name", name) },
		}).Margin(0, 4, 0, 0)
		r.allTasksButton(k)
	}).AlignItems(ui.Center)
}

// activity is the picture of the installations of every environment, which opens
// the list of tasks, and under it the stages of the installation that it shows.
func (r *Root) activity(k kit.Ctx, pipeline scene.Pipeline) {
	parcel, shown := pipeline.Shown()
	description := message("conveyorQueued", "count", len(pipeline.Queue))
	if shown {
		description = message(picture.ParcelMessage(parcel), "name", parcel.Sdk, "version", parcel.Version)
	}
	words := picture.StageWords{
		Names: [5]string{
			i18n.Text("conveyorResolve"), i18n.Text("conveyorDownload"), i18n.Text("conveyorVerify"),
			i18n.Text("conveyorUnpack"), i18n.Text("conveyorInstalled"),
		},
		Percent: func(percent int) string { return message("conveyorPercent", "percent", percent) },
		Done:    i18n.Text("conveyorStepDone"), Current: i18n.Text("conveyorStepCurrent"), Waiting: i18n.Text("conveyorStepWaiting"),
		Failed: i18n.Text("conveyorFailed"), Cancelled: i18n.Text("statusCancelled"),
	}
	picture.Activity(k, picture.ActivitySpec{
		ID: "activity", Mode: r.activityMode(), Pipeline: pipeline, Description: description,
		Words: words, Shelf: i18n.Text("conveyorShelf"),
		Queued:   func(count int) string { return message("conveyorQueued", "count", count) },
		OnClick:  r.openTasks,
		Sideways: true,
	})
	if shown {
		picture.Stages(k, parcel, words).Margin(12, 4, 0, 4)
	}
}

// viewChoice chooses between the map and the lists of what is in use, which the
// phone keeps.
func (r *Root) viewChoice(k kit.Ctx, view string) {
	width, _ := k.Size()
	kit.ButtonGroup(k, kit.ButtonGroupSpec{
		ID: "overviewView", Selected: view, MaxWidth: min(240, width*0.55), Collapse: true,
		OnSelect: func(value string) { r.chooseList(value == viewList) },
		Segments: []kit.Segment{
			{Value: viewMap, Label: i18n.Text("viewMap"), Icon: "map"},
			{Value: viewList, Label: i18n.Text("viewList"), Icon: "list"},
		},
	})
}

// mapCard is the map of what is in use.
func (r *Root) mapCard(k kit.Ctx, m scene.Map) {
	count := map[scene.NodeKind]int{}
	for _, n := range m.Nodes {
		count[n.Kind]++
	}
	picture.Atlas(k, picture.AtlasSpec{
		ID: "atlas", Map: m,
		Bands:  [3]string{i18n.Text("mapProjects"), i18n.Text("mapVersions"), i18n.Text("mapPlugins")},
		Global: i18n.Text("mapGlobal"),
		Description: message("mapDescription", "projects", count[scene.KindProject], "versions", count[scene.KindVersion],
			"plugins", count[scene.KindPlugin]),
		Describe: nodeSays,
		OnOpen:   func(n scene.Node) { r.openNode(m, n) },
		Sideways: true,
	})
}

// nodeSays says what a node of the map stands for.
func nodeSays(n scene.Node) string {
	key, args := picture.NodeMessage(n)
	said := message(key, args...)
	if more := picture.NodeMore(n); more > 0 {
		said = message("mapNodeMore", "node", said, "count", more)
	}
	return said
}

// openNode opens what a node stands for: a project, the toolchain for the global
// versions, the page of a plugin, or, for what is missing, the project that
// misses it.
func (r *Root) openNode(m scene.Map, n scene.Node) {
	switch n.Kind {
	case scene.KindProject:
		r.app.Push(app.Page{Kind: app.PageProject, Name: n.Path})
		return
	case scene.KindGlobal:
		r.app.SelectTab(app.TabToolchain)
		return
	}
	if n.State == scene.StateMissing {
		if project, ok := m.MissedBy(n); ok {
			r.app.Push(app.Page{Kind: app.PageProject, Name: project.Path})
			return
		}
	}
	r.app.Push(app.Page{Kind: app.PageSDK, Name: n.Sdk})
}

// overviewViewFile is the file of the choices of how the overview shows, which
// the phone keeps in its configuration directory.
const overviewViewFile = "overview-view.json"

// overviewView is what the file holds: whether what is in use is listed rather
// than drawn as a map, and how the installations are pictured.
type overviewView struct {
	List     bool   `json:"list"`
	Activity string `json:"activity,omitempty"`
}

// overviewChoices are the choices of how the overview shows. The file is read
// once.
func (r *Root) overviewChoices() *overviewView {
	if r.overview == nil {
		view := loadOverviewView()
		r.overview = &view
	}
	return r.overview
}

// prefersList reports whether the person chose the lists of what is in use over
// the map.
func (r *Root) prefersList() bool { return r.overviewChoices().List }

// chooseList keeps the choice between the map and the lists. A choice that cannot
// be saved holds while the app runs.
func (r *Root) chooseList(list bool) {
	view := r.overviewChoices()
	view.List = list
	_ = saveOverviewView(*view)
}

// activityMode is the mode of the picture of the installations.
func (r *Root) activityMode() picture.Mode { return picture.ParseMode(r.overviewChoices().Activity) }

// chooseActivity keeps the mode of the picture of the installations, as
// chooseList keeps its choice.
func (r *Root) chooseActivity(mode string) {
	view := r.overviewChoices()
	view.Activity = mode
	_ = saveOverviewView(*view)
}

func overviewViewPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, configDirName, overviewViewFile), nil
}

// loadOverviewView returns the saved choices; the map and the conveyor where none
// are saved, or the file is damaged.
func loadOverviewView() overviewView {
	path, err := overviewViewPath()
	if err != nil {
		return overviewView{}
	}
	// The path joins the configuration directory and the name of the file.
	data, err := os.ReadFile(filepath.Clean(path))
	var saved overviewView
	if err != nil || json.Unmarshal(data, &saved) != nil {
		return overviewView{}
	}
	return saved
}

// saveOverviewView keeps the choices, in a file that replaces the old one whole.
func saveOverviewView(view overviewView) error {
	path, err := overviewViewPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(view)
	if err != nil {
		return err
	}
	temp := path + ".tmp"
	if err := os.WriteFile(temp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(temp, path)
}
