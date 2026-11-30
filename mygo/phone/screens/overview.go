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

// The overview tab: what runs now, what needs the person, the versions in use, the
// shells of the computer, and what ran lately. What needs the person is in
// overview_attention.go, the pictures of what runs and of what is in use in
// overview_pictures.go, and the shells in overview_shell.go.

import (
	"cmp"
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// overviewRecent is how many finished tasks the overview lists while nothing runs.
const overviewRecent = 3

// overviewTab is the overview tab. Each part reads its resource without waiting; the
// reads load what they need. The tasks are those of every environment, so they stay
// while vfox cannot run in the chosen one, which the tab then says in place of the
// rest.
func (r *Root) overviewTab(k kit.Ctx) {
	view := r.readEnvironments()
	inventory := r.service.Inventory()
	column := ui.Column(k.Context).Fill()
	shell := ui.Local(column, "shell", func() shellState { return shellState{} })
	column.Children(func() {
		r.overviewHeader(k, view, inventory)
		ui.Scroll(k.Context).Grow(1).Shrink(1).Children(func() {
			ui.Column(k.Context).Padding(0, 16, 24, 16).Children(func() {
				tasks, _ := r.service.Tasks().Value()
				active := activeTasks(tasks)
				r.overviewActivity(k, active)
				if r.environmentDown(view) {
					// The overview scrolls already.
					r.environmentMessage(k, view, func(spec kit.StatusSpec) { kit.StatusMessage(k, spec) })
				} else {
					r.overviewAttention(k, view)
					r.overviewInUse(k, inventory)
					r.overviewTerminals(k, view, inventory, shell)
				}
				if recent := recentTasks(tasks); len(active) == 0 && len(recent) > 0 {
					r.overviewTasks(k, "recent", i18n.Text("recentTasks"), recent)
				}
			})
		})
	})
}

// overviewHeader is the title of the overview, with the version of vfox under it, and
// the button that refreshes everything.
func (r *Root) overviewHeader(k kit.Ctx, view environmentView, inventory app.Resource[remote.Inventory]) {
	version := ""
	if !r.environmentDown(view) {
		version = versionLine(inventory)
	}
	kit.PageHeader(k, tabTitle(app.TabOverview), version, nil, func() {
		kit.IconButton(k, kit.IconButtonSpec{
			ID:      "refresh",
			Icon:    "refresh",
			Tooltip: i18n.Text("refresh"),
			OnClick: func() { r.refreshOverview(view) },
		})
	})
}

// refreshOverview reads everything again, and has the computer check again a vfox
// that does not run, which an older vfox+ does only when asked for what needs
// vfox, as its health.
func (r *Root) refreshOverview(view environmentView) {
	r.service.Refresh()
	if view.vfox == nil || view.vfox.Availability != remote.AvailabilityNotFound && view.vfox.Availability != remote.AvailabilityBroken {
		return
	}
	r.service.Do(func(ctx context.Context) error {
		// The screen says how vfox is, and a notice would say no more.
		_ = r.service.CheckVfox(ctx)
		return nil
	})
}

// versionLine returns the line under the title of the overview: the version of vfox,
// or the message that vfox is missing. A failed inventory leaves the line empty: the
// parts below say why nothing is listed.
func versionLine(inventory app.Resource[remote.Inventory]) string {
	value, loaded := inventory.Value()
	switch {
	case loaded && value.Vfox.Version != "":
		return strings.ReplaceAll(i18n.Text("vfoxVersion"), "{version}", value.Vfox.Version)
	case loaded:
		return i18n.Text("vfoxMissing")
	case inventory.Err() != nil:
		return ""
	}
	return i18n.Text("loading")
}

// overviewTerminals is the shells of the environment, scrolled into view where the
// person asked to see them, once nothing above them is loading, so that they stay
// where they are scrolled to.
func (r *Root) overviewTerminals(k kit.Ctx, view environmentView, inventory app.Resource[remote.Inventory], state *shellState) {
	section := ui.Column(k.Key("shells")).Children(func() { r.terminals(k, inventory, state) })
	if r.terminalsAsked && !r.overviewLoading(view) {
		r.terminalsAsked = false
		section.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollStart})
	}
}

// overviewLoading reports whether what the overview shows, up to the shells, is
// loading.
func (r *Root) overviewLoading(view environmentView) bool {
	shells := r.service.Shells()
	found, loaded := shells.Value()
	if shells.Loading() || loaded && found.Loading || r.service.Inventory().Loading() || r.service.Scene().Loading() || r.service.Projects().Loading() {
		return true
	}
	// A vfox that does not run is not asked about its health, nor an outdated one,
	// which is not asked about the SDKs of the system either.
	return view.ready() && r.service.Doctor("", "").Loading() || !view.outdated() && r.service.System().Loading()
}

// activeTasks returns the tasks that wait or run, the newest first.
func activeTasks(tasks []remote.Task) []remote.Task {
	newest, _ := newestTasks(tasks)
	return slices.DeleteFunc(newest, func(task remote.Task) bool { return !taskActive(task.Status) })
}

// recentTasks returns the last tasks that ended, the latest first: at most
// overviewRecent of them. The times are written as RFC 3339 in UTC, so they sort as
// texts; tasks that ended at the same time, or do not say when, are in the order of
// their IDs.
func recentTasks(tasks []remote.Task) []remote.Task {
	ended := slices.DeleteFunc(slices.Clone(tasks), func(task remote.Task) bool { return taskActive(task.Status) })
	slices.SortFunc(ended, func(a, b remote.Task) int {
		return cmp.Or(strings.Compare(b.FinishedAt, a.FinishedAt), cmp.Compare(b.ID, a.ID))
	})
	return ended[:min(len(ended), overviewRecent)]
}

// overviewActivity is what installs, in its picture, and the tasks that wait or
// run; nothing without either.
func (r *Root) overviewActivity(k kit.Ctx, active []remote.Task) {
	pictured, loaded := r.service.Scene().Value()
	if !loaded || pictured.Pipeline.IsEmpty() {
		if len(active) > 0 {
			ui.Column(k.Key("activity")).Children(func() {
				r.tasksHeader(k, i18n.Text("activity"))
				r.atWork(k, active)
			})
		}
		return
	}
	ui.Column(k.Key("activity")).Children(func() {
		r.activityHeader(k)
		r.activity(k, pictured.Pipeline)
		if len(active) > 0 {
			r.atWork(k, active).Margin(12, 0, 0, 0)
		}
	})
}

// atWork is the list of the tasks that run and the first of those that wait, with
// how many more wait (core.AtWork).
func (r *Root) atWork(k kit.Ctx, active []remote.Task) ui.Element {
	listed, more := core.AtWork(active, taskStatus)
	return r.taskRowsAndMore(k, listed, more, waitingPlaces(core.OrderTasks(active, taskStatus)))
}

// overviewTasks is a group of the overview that lists tasks, as the list of tasks
// does, with the button that shows all of them.
func (r *Root) overviewTasks(k kit.Ctx, id, title string, tasks []remote.Task) {
	ui.Column(k.Key(id)).Children(func() {
		r.tasksHeader(k, title)
		r.taskRows(k, tasks)
	})
}

// tasksHeader is the title of a group of tasks, with the button that shows all of
// them.
func (r *Root) tasksHeader(k kit.Ctx, title string) {
	kit.GroupHeader(k, title, func() { r.allTasksButton(k) }).AlignItems(ui.Center)
}

// allTasksButton is the button that shows all tasks.
func (r *Root) allTasksButton(k kit.Ctx) {
	kit.Button(k, kit.ButtonSpec{ID: "allTasks", Kind: kit.TextButton, Label: i18n.Text("allTasks"), OnClick: r.openTasks})
}

// taskRows is the segmented list of tasks.
func (r *Root) taskRows(k kit.Ctx, tasks []remote.Task) ui.Element {
	return r.taskRowsAndMore(k, tasks, 0, nil)
}

// taskRowsAndMore is the segmented list of tasks, those that wait with their places
// in line, and at its end how many more are queued than it lists, which leads to
// all of them; none for 0.
func (r *Root) taskRowsAndMore(k kit.Ctx, tasks []remote.Task, more int, places map[int]int) ui.Element {
	rows := len(tasks)
	if more > 0 {
		rows++
	}
	return ui.Column(k.Context).Gap(2).Children(func() {
		for i, task := range tasks {
			r.taskRow(k, task, kit.PositionOf(i, rows), places[task.ID])
		}
		if more > 0 {
			title := message("tasksMoreQueued", "n", more)
			kit.ListItem(k, kit.ListItemSpec{
				ID: "queued-more", Position: kit.PositionOf(rows-1, rows), Title: title, Name: title,
				Leading: func(ui.Color) {
					ui.Box(k.Context).Size(32, 32).Shrink(0).Center().Children(func() {
						kit.Icon(k, "queued", 24, k.Colors().OnSurfaceVariant, 0)
					})
				},
				Trailing: func() { kit.Icon(k, "chevronRight", 24, k.Colors().OnSurfaceVariant, 0) },
				OnClick:  r.openTasks,
			})
		}
	})
}

// overviewInUse is what is in use, as the map of the environment or as lists,
// which the header chooses between: the global version of each SDK, which opens the
// SDK, and then each project with the versions that its .vfox.toml puts in effect,
// which opens the project. Where there is nothing to draw, the lists are shown
// without the choice.
func (r *Root) overviewInUse(k kit.Ctx, inventory app.Resource[remote.Inventory]) {
	cs := k.Colors()
	pictures := r.service.Scene()
	pictured, drawn := pictures.Value()
	// A map of nothing says less than the list, which says that nothing is in use.
	drawable := drawn && len(pictured.Map.Links) > 0
	view := viewList
	if drawable && !r.prefersList() {
		view = viewMap
	}
	// The map that the person chose comes with the pictures: no list shows in its
	// place while they are read.
	waiting := !drawn && pictures.Err() == nil && !r.prefersList()
	ui.Column(k.Key("inUse")).Gap(8).Children(func() {
		var choice func()
		if drawable {
			choice = func() { r.viewChoice(k, view) }
		}
		kit.GroupHeader(k, i18n.Text("inUse"), choice)
		value, loaded := inventory.Value()
		switch {
		case !loaded && inventory.Err() != nil:
			kit.Label(k, noticeText(app.KindOf(inventory.Err())), kit.Type(kit.BodyMedium), cs.Error).Margin(0, 16)
			return
		case !loaded:
			kit.Label(k, i18n.Text("loading"), kit.Type(kit.BodyMedium), cs.OnSurfaceVariant).Margin(0, 16)
			return
		case value.Installed.Error != "":
			kit.Label(k, value.Installed.Error, kit.Type(kit.BodyMedium), cs.Error).Margin(0, 16)
			return
		case waiting:
			kit.Label(k, i18n.Text("loading"), kit.Type(kit.BodyMedium), cs.OnSurfaceVariant).Margin(0, 16)
			return
		case view == viewMap:
			r.mapCard(k, pictured.Map)
			return
		}
		var global []kit.ListItemSpec
		for _, sdk := range value.Installed.Value {
			if sdk.HasCurrent {
				global = append(global, r.inUseSdk(k, sdk))
			}
		}
		if len(global) == 0 {
			kit.Label(k, i18n.Text("activeEmpty"), kit.Type(kit.BodyMedium), cs.OnSurfaceVariant).Margin(0, 16)
		} else {
			kit.ListGroup(k, global...)
		}
		projects, _ := r.service.Projects().Value()
		var used []kit.ListItemSpec
		for _, project := range projects.Projects {
			if project.File {
				used = append(used, r.inUseProject(k, project))
			}
		}
		if len(used) > 0 {
			kit.ListGroup(k, used...)
		}
	})
}

// inUseSdk is the item of the global version of an SDK, which opens the SDK.
func (r *Root) inUseSdk(k kit.Ctx, sdk remote.InstalledSdk) kit.ListItemSpec {
	name := sdk.Name
	return kit.ListItemSpec{
		ID:       "sdk/" + name,
		Name:     name,
		Leading:  func(ui.Color) { sdkAvatar(k, name, 40) },
		Title:    name,
		Subtitle: sdk.Current,
		Trailing: func() { kit.Icon(k, "chevronRight", 24, k.Colors().OnSurfaceVariant, 0) },
		OnClick:  func() { r.app.Push(app.Page{Kind: app.PageSDK, Name: name}) },
	}
}

// inUseProject is the item of the versions that a project uses, which opens the
// project.
func (r *Root) inUseProject(k kit.Ctx, project remote.Project) kit.ListItemSpec {
	return kit.ListItemSpec{
		ID:       "project/" + project.Path,
		Name:     project.Name,
		Leading:  func(ui.Color) { projectBadge(k, project.Name, 40) },
		Title:    project.Name,
		Subtitle: toolsInUse(project),
		Trailing: func() { kit.Icon(k, "chevronRight", 24, k.Colors().OnSurfaceVariant, 0) },
		OnClick:  r.openProject(project.Path),
	}
}

// toolsInUse names the versions that a project asks for, as vfox answers it: the
// versions that are missing first, marked with a cross, then those in effect; with
// many, the first of them and how many more.
func toolsInUse(project remote.Project) string {
	var missing, there []string
	for _, tool := range project.Tools {
		if tool.Missing() {
			missing = append(missing, unbroken(tool.Sdk, tool.Required, "✕"))
		} else {
			there = append(there, unbroken(tool.Sdk, tool.Current))
		}
	}
	// A line breaks after a dot between two tools, and not before it.
	return summary(append(missing, there...), "\u00a0· ")
}

// toolsNamed is how many tools of a project a row names before it counts the
// rest.
const toolsNamed = 3

// summary joins the first tools of a row that names many with separator, and counts
// the others (core.Summarize).
func summary(tools []string, separator string) string {
	named, more := core.Summarize(tools, toolsNamed)
	text := strings.Join(named, separator)
	if more > 0 {
		text += "\u00a0+" + strconv.Itoa(more)
	}
	return text
}

// unbroken joins words with spaces at which a line does not break, so that a version
// stays on the line of its plugin.
func unbroken(words ...string) string {
	return strings.Join(words, " ")
}
