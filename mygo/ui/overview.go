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
	"strings"

	mui "github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/state"
	layout "github.com/version-fox/vfox-plus/mygo/state/scene"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// The links that the user interface opens.
const (
	linkVfoxInstall = "https://vfox.dev/guides/quick-start.html"
	linkVfoxDocs    = "https://vfox.dev/"
	linkRepository  = "https://github.com/version-fox/vfox-plus"
)

// overviewTasks is how many finished tasks the overview shows when none runs.
const overviewTasks = 3

// doctorShown is how many findings of vfox the overview shows.
const doctorShown = 5

// overviewPage is what the environment does and uses, drawn and in words, what
// needs attention, and its shells with what activates vfox in them.
func (a *App) overviewPage(k kit.Ctx) {
	kit.Pane(k, func() {
		model := a.model()
		sdks, ok := model.Installed.Value()
		if !ok {
			a.loadingOrError(k, a.T("sdksLoadError"), model.Installed.Error(), func() { model.Installed.Load() })
			return
		}
		projects := a.projectViews(model)
		subtitle := a.T("homeSubtitle", "version", orQuestionMark(model.Vfox.Version))
		if executable, ok := model.Vfox.Executable(); ok {
			subtitle += " · " + executable
		}
		mui.Scroll(k.Context).Grow(1).Children(func() {
			kit.PageHeader(k, a.T("navOverview"), subtitle, nil, func() {
				a.refreshButton(k, "refresh", model.Installed.IsLoading(), func() {
					model.Installed.Load()
					model.RefreshDoctor()
					model.RefreshShells()
					for _, view := range projects {
						model.Projects.Status(view.ref.Path).Load()
					}
				})
			})
			kit.ContentWidth(k, 1080, func() {
				mui.Column(k.Context).Padding(0, gapXL, gapXL, gapXL).Children(func() {
					var active, finished []*state.VfoxTask
					for _, task := range a.workspace.Tasks.Tasks() {
						if task.Status().IsActive() {
							active = append(active, task)
						} else if len(finished) < overviewTasks {
							finished = append(finished, task)
						}
					}
					a.activitySection(k, active)
					a.attentionSection(k, model, projects)
					a.inUseSection(k, model, sdks, projects)
					a.terminalsSection(k, model)
					if len(active) == 0 {
						a.taskSection(k, "recent", a.T("overviewRecent"), finished)
					}
				})
			})
		})
	}).Grow(1)
}

// activitySection is what installs, in its picture, and the tasks that run and
// wait; none without either.
func (a *App) activitySection(k kit.Ctx, active []*state.VfoxTask) {
	pipeline := layout.NewPipeline(a.workspace.Tasks.Tasks())
	if pipeline.IsEmpty() {
		if len(active) > 0 {
			mui.Column(k.Key("activity")).Children(func() {
				a.tasksHeader(k, a.T("overviewActivity"))
				a.atWork(k, active)
			})
		}
		return
	}
	mui.Column(k.Key("activity")).Children(func() {
		a.activityHeader(k)
		a.activityCard(k, pipeline)
		if len(active) > 0 {
			a.atWork(k, active).Margin(gapM, 0, 0, 0)
		}
	})
}

// atWork is the list of the tasks that run and the first of those that wait, with
// how many more wait (core.AtWork).
func (a *App) atWork(k kit.Ctx, active []*state.VfoxTask) mui.Element {
	listed, more := core.AtWork(active, taskStatus)
	return a.taskListAndMore(k, listed, more)
}

// taskSection is a group of tasks of the overview, under the way to all of them;
// none without a task.
func (a *App) taskSection(k kit.Ctx, id, title string, tasks []*state.VfoxTask) {
	if len(tasks) == 0 {
		return
	}
	mui.Column(k.Key(id)).Children(func() {
		a.tasksHeader(k, title)
		a.taskList(k, tasks)
	})
}

// tasksHeader is the title of a group of tasks, with the way to all of them.
func (a *App) tasksHeader(k kit.Ctx, title string) {
	kit.GroupHeader(k, title, func() { a.allTasksButton(k) })
}

// allTasksButton is the way to all tasks.
func (a *App) allTasksButton(k kit.Ctx) {
	kit.Button(k, kit.ButtonSpec{ID: "all-tasks", Kind: kit.TextButton, Label: a.T("tasksAll"), OnClick: a.showTasks})
}

// taskList is the segmented list of tasks.
func (a *App) taskList(k kit.Ctx, tasks []*state.VfoxTask) mui.Element {
	return a.taskListAndMore(k, tasks, 0)
}

// taskListAndMore is the segmented list of tasks, with the places of those that
// wait, and at its end how many more are queued than it lists, which leads to all
// of them; none for 0.
func (a *App) taskListAndMore(k kit.Ctx, tasks []*state.VfoxTask, more int) mui.Element {
	places := waitingPlaces(core.OrderTasks(a.workspace.Tasks.Tasks(), taskStatus))
	rows := len(tasks)
	if more > 0 {
		rows++
	}
	return mui.Column(k.Context).Gap(hairline).Children(func() {
		for i, task := range tasks {
			a.taskRow(k, task, kit.PositionOf(i, rows), places[task.ID])
		}
		if more > 0 {
			kit.ListItem(k, kit.ListItemSpec{
				ID: "queued-more", Position: kit.PositionOf(rows-1, rows), Title: a.T("tasksMoreQueued", "count", more),
				Leading: func(mui.Color) {
					mui.Box(k.Context).Size(32, 32).Shrink(0).Center().Children(func() { kit.Icon(k, "queued", 24, k.Colors().OnSurfaceVariant, 0) })
				},
				Trailing: func() { kit.Icon(k, "chevronRight", 24, k.Colors().OnSurfaceVariant, 0) },
				OnClick:  a.showTasks,
			})
		}
	})
}

// activeList is the segmented list of the plugins that have a version in use.
func (a *App) activeList(k kit.Ctx, active []core.InstalledSdk) {
	cs := k.Colors()
	if len(active) == 0 {
		kit.ListGroup(k, kit.ListItemSpec{
			ID: "empty", Title: a.T("homeActiveEmpty"), OnClick: func() { a.showSdk("") },
			Leading: func(foreground mui.Color) { kit.Icon(k, "info", 24, foreground, 0) },
		})
		return
	}
	items := make([]kit.ListItemSpec, len(active))
	for i, sdk := range active {
		items[i] = kit.ListItemSpec{
			ID: "sdk:" + sdk.Name, Title: sdk.Name, Subtitle: sdk.Current,
			Leading:  func(mui.Color) { avatar(k, sdk.Name, 40) },
			Trailing: func() { kit.Icon(k, "chevronRight", 24, cs.OnSurfaceVariant, 0) },
			OnClick:  func() { a.showSdk(sdk.Name) },
		}
	}
	kit.ListGroup(k, items...)
}

// inUseList lists what is in use: the global version of each plugin, and the
// versions that each project uses.
func (a *App) inUseList(k kit.Ctx, sdks []core.InstalledSdk, projects []projectView) {
	cs := k.Colors()
	var active []core.InstalledSdk
	for _, sdk := range sdks {
		if sdk.HasCurrent {
			active = append(active, sdk)
		}
	}
	a.activeList(k, active)
	var items []kit.ListItemSpec
	for _, view := range projects {
		if !view.project.File || len(view.project.Tools) == 0 {
			continue
		}
		// What is missing comes first, as a row of many tools names only the first
		// of them.
		var missing, there []string
		for _, tool := range view.project.Tools {
			if tool.Missing() {
				missing = append(missing, tool.Sdk+" "+tool.Required+" ✕")
			} else {
				there = append(there, tool.Sdk+" "+tool.Current)
			}
		}
		tools := append(missing, there...)
		items = append(items, kit.ListItemSpec{
			ID: "project:" + view.ref.Path, Title: view.ref.Name(), Subtitle: summary(tools, " · "),
			Name:     view.ref.Name() + ", " + strings.Join(tools, " · "),
			Leading:  func(mui.Color) { projectTile(k, view.ref.Name(), 40) },
			Trailing: func() { kit.Icon(k, "chevronRight", 24, cs.OnSurfaceVariant, 0) },
			OnClick:  func() { a.showProject(view.ref.Path) },
		})
	}
	if len(items) > 0 {
		kit.ListGroup(k, items...).Margin(gapS, 0, 0, 0)
	}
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
		text += " +" + itoa(more)
	}
	return text
}

// attentionSection is what needs attention: the projects that miss versions, and
// what vfox finds wrong with itself and the installed SDKs.
func (a *App) attentionSection(k kit.Ctx, model *state.EnvModel, projects []projectView) {
	var items []kit.ListItemSpec
	for _, view := range projects {
		if view.project.Missing() == 0 {
			continue
		}
		var missing []string
		installable := false
		for _, tool := range view.project.Tools {
			if tool.Missing() {
				missing = append(missing, tool.Sdk+" "+tool.Required)
				installable = installable || tool.Installable()
			}
		}
		title := a.T("overviewMissing", "name", view.ref.Name(), "count", len(missing))
		item := kit.ListItemSpec{
			ID: "missing:" + view.ref.Path, Wrap: a.pageWidth(k) < a.wrapItemWidth(),
			Title: title, Subtitle: summary(missing, ", "), Name: title + ", " + strings.Join(missing, ", "),
			Leading: func(mui.Color) { kit.Icon(k, "warning", 24, k.Colors().Error, 0) },
			OnClick: func() { a.showProject(view.ref.Path) },
		}
		if installable {
			item.Trailing = func() {
				kit.Button(k, kit.ButtonSpec{
					ID: "install:" + view.ref.Path, Kind: kit.TonalButton, Icon: "install", Label: a.T("overviewInstall"),
					OnClick: func() { a.installMissing(model, view.ref.Path) },
				})
			}
		}
		items = append(items, item)
	}
	// The SDKs of the system that vfox does not manage yet are worth a look.
	if model.Vfox.Availability() == state.VfoxReady {
		model.System.Ensure()
		if n := model.System.Snapshot().Found(); n > 0 {
			items = append(items, kit.ListItemSpec{
				ID: "system-found", Title: a.T("systemOverview", "count", n), Wrap: a.pageWidth(k) < a.wrapItemWidth(),
				Leading: icon(k, "detect"), OnClick: a.showSystem,
				Trailing: func() {
					kit.Button(k, kit.ButtonSpec{ID: "system-view", Kind: kit.TonalButton, Label: a.T("systemView"), OnClick: a.showSystem})
				},
			})
		}
	}
	// A vfox that is too old has no `doctor --json`.
	if model.Vfox.Availability() != state.VfoxReady {
		if len(items) > 0 {
			kit.GroupHeader(k, a.T("overviewAttention"), nil)
			kit.ListGroup(k, items...)
		}
		return
	}
	doctor := model.Doctor
	if !doctor.HasValue() && doctor.Error() == nil && !doctor.IsLoading() {
		doctor.EnsureLoaded()
	}
	kit.GroupHeader(k, a.T("overviewAttention"), func() {
		if !doctor.IsLoading() {
			kit.IconButton(k, kit.IconButtonSpec{ID: "doctor-refresh", Icon: "health", Tooltip: a.T("doctorCheck"), OnClick: func() { doctor.Load() }})
		}
	})
	findings := 0
	switch {
	case doctor.IsLoading() && !doctor.HasValue():
		items = append(items, kit.ListItemSpec{
			ID: "doctor-loading", Title: a.T("doctorCheck"), Leading: icon(k, "health"),
			Trailing: func() { kit.LoadingIndicator(k, kit.LoadingSpec{ID: "doctor-loading", Size: 24}) },
		})
	case doctor.Error() != nil:
		items = append(items, kit.ListItemSpec{
			ID: "doctor-error", Title: a.T("doctorCheck"), Subtitle: describeError(doctor.Error()),
			Leading: icon(k, "health"),
			Trailing: func() {
				kit.Button(k, kit.ButtonSpec{ID: "doctor-retry", Kind: kit.TonalButton, Label: a.T("doctorCheck"), OnClick: func() { doctor.Load() }})
			},
		})
	default:
		report, _ := doctor.Value()
		attention := report.Attention()
		findings = len(attention)
		if findings > doctorShown && !a.pages.allFindings {
			attention = attention[:doctorShown]
		}
		for _, finding := range attention {
			items = append(items, a.findingItem(k, model, finding))
		}
		if len(items) == 0 {
			items = append(items, kit.ListItemSpec{
				ID: "doctor-ok", Title: a.T("doctorNoProblems"), Leading: icon(k, "health"),
				Trailing: func() {
					kit.Button(k, kit.ButtonSpec{ID: "doctor-check", Kind: kit.TextButton, Label: a.T("doctorCheck"), OnClick: func() { doctor.Load() }})
				},
			})
		}
	}
	kit.ListGroup(k, items...)
	switch {
	case findings > doctorShown:
		label, icon := a.T("findingsShowAll", "count", findings), "expandMore"
		if a.pages.allFindings {
			label, icon = a.T("findingsShowFewer"), "expandLess"
		}
		mui.Row(k.Context).Margin(gapS, 0, 0, 0).Children(func() {
			kit.Button(k, kit.ButtonSpec{
				ID: "findings-all", Kind: kit.TextButton, Icon: icon, Label: label,
				OnClick: func() { a.pages.allFindings = !a.pages.allFindings },
			})
		})
	case findings > 0:
		kit.Label(k, a.T("doctorProblems", "count", findings), kit.Type(kit.BodySmall), k.Colors().OnSurfaceVariant).Margin(gapS, 0, 0, gapL)
	}
}
