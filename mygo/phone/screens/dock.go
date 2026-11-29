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

// The dock of the tasks, at the bottom of the pages (kit.TaskDock): what runs on the
// computer, in whatever environment, and the newest failure that the person has not
// seen. It opens the list of tasks, and it is on every page but the overview, whose
// activity says what runs, and the pages that show the tasks.

import (
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// dockContent is what the dock shows.
type dockContent struct {
	// task is the newest task that runs, the first that waits, or the newest failure
	// that the person has not seen.
	task remote.Task
	// failed says that task is that failure.
	failed bool
	// running counts the tasks that run besides task, and queued those that wait.
	running, queued int
}

// dockOf picks what the dock shows of tasks: the newest task that runs, or the first
// task that waits, or else the newest failure that unseen says the person has not
// seen. It reports false when there is nothing to show.
func dockOf(tasks []remote.Task, unseen func(remote.Task) bool) (dockContent, bool) {
	var running, waiting, failed *remote.Task
	runs, queued := 0, 0
	for i := range tasks {
		task := &tasks[i]
		switch task.Status {
		case remote.TaskRunning:
			runs++
			if running == nil || task.ID > running.ID {
				running = task
			}
		case remote.TaskQueued:
			queued++
			if waiting == nil || task.ID < waiting.ID {
				waiting = task
			}
		case remote.TaskFailed:
			if (failed == nil || task.ID > failed.ID) && unseen(*task) {
				failed = task
			}
		}
	}
	switch {
	case running != nil:
		return dockContent{task: *running, running: runs - 1, queued: queued}, true
	case waiting != nil:
		return dockContent{task: *waiting, queued: queued - 1}, true
	case failed != nil:
		return dockContent{task: *failed, failed: true}, true
	}
	return dockContent{}, false
}

// dockDetail says how the task that the dock shows stands: how far it has come, and
// how many tasks run and wait besides it.
func dockDetail(content dockContent) string {
	var state, running, waiting string
	switch {
	case content.task.Status == remote.TaskQueued:
		state = i18n.Text("statusQueued")
	case content.task.Progress != nil:
		percent := strconv.Itoa(int(math.Round(*content.task.Progress * 100)))
		state = strings.ReplaceAll(i18n.Text("dockDownloading"), "{n}", percent)
	default:
		state = i18n.Text("dockRunning")
	}
	if content.running > 0 {
		running = strings.ReplaceAll(i18n.Text("dockOthers"), "{n}", strconv.Itoa(content.running))
	}
	if content.queued > 0 {
		waiting = strings.ReplaceAll(i18n.Text("dockQueued"), "{n}", strconv.Itoa(content.queued))
	}
	return sdkJoin(" · ", state, running, waiting)
}

// dockProgress is how far the task of the dock has come, from 0 to 1, and negative
// for a task that does not say, or that waits.
func dockProgress(task remote.Task) float64 {
	if task.Status != remote.TaskRunning || task.Progress == nil {
		return -1
	}
	return *task.Progress
}

// dockNow reads the tasks, and returns what the dock shows of them now.
func (r *Root) dockNow() (dockContent, bool) {
	tasks, _ := r.service.Tasks().Value()
	return dockOf(tasks, r.service.Unseen)
}

// dockSays reports whether the page shown has a dock that says the failure of task,
// which a message would only say again.
func (r *Root) dockSays(task remote.Task) bool {
	if r.app.Screen() != app.ScreenTabs {
		return false
	}
	here := tabHasDock(r.app.Tab())
	if page, ok := r.app.Top(); ok {
		here = pageHasDock(page.Kind)
	}
	if !here {
		return false
	}
	content, shown := r.dockNow()
	return shown && content.failed && content.task.ID == task.ID && content.task.CreatedAt == task.CreatedAt
}

// taskDock draws the dock at the bottom of a page that has it, which opens when there
// is something to show and shuts when there is not. bottom is the room under it.
func (r *Root) taskDock(k kit.Ctx, here bool, bottom float32) {
	var content dockContent
	shown := false
	if here {
		content, shown = r.dockNow()
	}
	kit.Collapsible(k, "taskDock", shown, func() {
		dock := ui.Column(k.Context).Padding(8, 16, bottom, 16)
		dock.Children(func() {
			kit.TaskDock(k, r.dockSpec(k, content))
		})
		if box := dock.Bounds(); box.H > 0 {
			_, height := k.Size()
			r.dockRoom = max(r.dockRoom, height-box.Y)
		}
	})
}

// dockSpec describes the dock of content: for a task that runs or waits, with the
// button that cancels it, and for a failure, with the button that dismisses it. Both
// open the list of tasks.
func (r *Root) dockSpec(k kit.Ctx, content dockContent) kit.DockSpec {
	task := content.task
	view := func() {
		kit.Button(k, kit.ButtonSpec{ID: "dockView", Kind: kit.TextButton, Label: i18n.Text("view"), OnClick: r.openTasks})
	}
	spec := kit.DockSpec{ID: "dock", Progress: dockProgress(task), OnClick: r.openTasks}
	if content.failed {
		spec.Failed = true
		spec.Title = strings.ReplaceAll(i18n.Text("dockFailed"), "{title}", taskTitle(task))
		spec.Detail = taskFailureText(task)
		spec.Actions = []func(){view, func() {
			kit.IconButton(k, kit.IconButtonSpec{
				ID: "dockDismiss", Icon: "close", Tooltip: i18n.Text("dockDismiss"), OnClick: r.service.SeeFailures,
			})
		}}
		return spec
	}
	spec.Title = sdkJoin(" · ", taskTitle(task), r.taskPlace(task))
	spec.Detail = dockDetail(content)
	spec.Actions = []func(){func() {
		kit.Button(k, kit.ButtonSpec{
			ID: "dockCancel", Kind: kit.TextButton, Label: i18n.Text("cancel"),
			OnClick: func() { r.taskCancel(task.ID) },
		})
	}, view}
	return spec
}

// openTasks shows the list of tasks above the page shown.
func (r *Root) openTasks() {
	r.app.Push(app.Page{Kind: app.PageTasks})
}
