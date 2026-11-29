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

// The dock of the work that runs, under every page but the overview and the list
// of the tasks, which show it themselves (docs/en/dev/ui-spec.md#task-dock).

import (
	"math"
	"slices"
	"strings"

	mui "github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/state"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// dockNews is what the dock says: the task that it shows, how many other tasks run
// and wait, and whether the task failed.
type dockNews struct {
	task            *state.VfoxTask
	running, queued int
	failed          bool
}

// news is what the dock says now: the newest task that runs, or else the newest
// failure that was not seen; nil without either.
func (a *App) news() *dockNews {
	var news dockNews
	var failure *state.VfoxTask
	for _, task := range a.workspace.Tasks.Tasks() {
		switch task.Status() {
		case state.TaskRunning:
			if news.task == nil {
				news.task = task
			} else {
				news.running++
			}
		case state.TaskQueued:
			news.queued++
		case state.TaskFailed:
			if failure == nil && !a.shell.seenFailures[task.ID] {
				failure = task
			}
		}
	}
	switch {
	case news.task != nil:
		return &news
	case news.queued > 0:
		// The oldest task that waits for its turn is about to run.
		for _, task := range slices.Backward(a.workspace.Tasks.Tasks()) {
			if task.Status() == state.TaskQueued {
				news.task = task
				news.queued--
				return &news
			}
		}
	}
	if failure == nil {
		return nil
	}
	return &dockNews{task: failure, failed: true}
}

// seeTasks takes every failure there is as seen.
func (a *App) seeTasks() {
	seen := map[int]bool{}
	for _, task := range a.workspace.Tasks.Tasks() {
		if task.Status() == state.TaskFailed {
			seen[task.ID] = true
		}
	}
	a.shell.seenFailures = seen
}

// docked reports whether the page that shows has the dock: the overview and the
// list of the tasks show the work themselves.
func (a *App) docked() bool {
	return a.shell.destination != destOverview && a.shell.destination != destTasks
}

// dockSays reports whether the dock of the page that shows says that task failed,
// which a snack bar would only say again.
func (a *App) dockSays(task *state.VfoxTask) bool {
	if !a.docked() {
		return false
	}
	news := a.news()
	return news != nil && news.failed && news.task == task
}

// taskDock shows the dock under a page, where the page has one and there is news,
// with the margin in dp at its sides. It goes on saying the last news while it
// closes.
func (a *App) taskDock(k kit.Ctx, margin float32) {
	var news *dockNews
	if a.docked() {
		news = a.news()
	}
	if news != nil {
		a.pages.dock = news
	} else {
		a.env.Dock = 0
	}
	last := a.pages.dock
	dock := kit.Collapsible(k, "dock", news != nil, func() {
		if last != nil {
			a.dock(k, last).Margin(gapS, margin, 0, margin)
		}
	})
	dock.Shrink(0)
	if news != nil {
		dock.Draw(func(_ *mui.Painter, r mui.Rect) { a.env.Dock = r.H })
	}
}

// dock is the dock that says news.
func (a *App) dock(k kit.Ctx, news *dockNews) mui.Element {
	task := news.task
	title := a.taskTitle(task.Command)
	if place := a.taskPlace(task); place != "" {
		title = a.T("taskInEnvironment", "title", title, "name", place)
	}
	spec := kit.DockSpec{ID: "task-dock", Title: title, Progress: -1, OnClick: a.showTasks}
	view := func() {
		kit.Button(k, kit.ButtonSpec{ID: "dock-view", Kind: kit.TextButton, Label: a.T("taskView"), OnClick: a.showTasks})
	}
	if news.failed {
		message, _ := task.ErrorMessage()
		spec.Failed, spec.Title = true, a.T("taskFailed", "title", title)
		spec.Detail = strings.TrimSpace(message)
		spec.Actions = []func(){view, func() {
			kit.IconButton(k, kit.IconButtonSpec{ID: "dock-dismiss", Icon: "close", Tooltip: a.T("tasksDockDismiss"), OnClick: a.seeTasks})
		}}
		return kit.TaskDock(k, spec)
	}
	detail := a.T("taskStatusRunning")
	switch task.Status() {
	case state.TaskQueued:
		detail = a.T("taskStatusQueued")
	case state.TaskSucceeded:
		// The task of a dock that closes.
		detail = a.T("taskStatusSucceeded")
	case state.TaskCancelled:
		detail = a.T("taskStatusCancelled")
	}
	if progress, ok := task.Progress(); ok && task.Status() == state.TaskRunning {
		detail = a.T("taskDownloading", "percent", int(math.Round(progress*100)))
		spec.Progress = progress
	}
	if news.running > 0 {
		detail += " · " + a.T("tasksDockRunning", "count", news.running)
	}
	if news.queued > 0 {
		detail += " · " + a.T("tasksDockQueued", "count", news.queued)
	}
	spec.Detail = detail
	spec.Actions = []func(){view}
	if task.Status().IsActive() {
		spec.Actions = []func(){func() {
			kit.IconButton(k, kit.IconButtonSpec{
				ID: "dock-cancel", Icon: "cancel", Tooltip: a.T("actionCancel"), OnClick: func() { a.workspace.Tasks.Cancel(task) },
			})
		}, view}
	}
	return kit.TaskDock(k, spec)
}
