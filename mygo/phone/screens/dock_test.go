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
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

func TestTheDockShowsTheRunningTaskOrTheFirstThatWaitsOrTheNewestFailure(t *testing.T) {
	task := func(id int, status string) remote.Task { return remote.Task{ID: id, Status: status} }
	all := func(remote.Task) bool { return true }
	none := func(remote.Task) bool { return false }
	cases := []struct {
		name            string
		tasks           []remote.Task
		unseen          func(remote.Task) bool
		want            int
		failed          bool
		running, queued int
		shown           bool
	}{
		{name: "nothing", unseen: all},
		{name: "what ended well", tasks: []remote.Task{task(1, remote.TaskSucceeded), task(2, remote.TaskCancelled)}, unseen: all},
		{
			name:  "the newest running task before those that wait and a failure",
			tasks: []remote.Task{task(4, remote.TaskQueued), task(3, remote.TaskRunning), task(2, remote.TaskFailed), task(5, remote.TaskQueued), task(6, remote.TaskRunning)}, unseen: all,
			want: 6, running: 1, queued: 2, shown: true,
		},
		{
			name:  "the first that waits, which is not among those behind it",
			tasks: []remote.Task{task(8, remote.TaskQueued), task(7, remote.TaskQueued), task(2, remote.TaskFailed)}, unseen: all,
			want: 7, queued: 1, shown: true,
		},
		{
			name:  "the newest failure",
			tasks: []remote.Task{task(2, remote.TaskFailed), task(9, remote.TaskFailed), task(5, remote.TaskFailed), task(10, remote.TaskSucceeded)}, unseen: all,
			want: 9, failed: true, shown: true,
		},
		{name: "failures that were seen", tasks: []remote.Task{task(2, remote.TaskFailed)}, unseen: none},
		{
			name:  "the newest failure that was not seen",
			tasks: []remote.Task{task(2, remote.TaskFailed), task(9, remote.TaskFailed)}, unseen: func(x remote.Task) bool { return x.ID == 2 },
			want: 2, failed: true, shown: true,
		},
	}
	for _, tc := range cases {
		got, shown := dockOf(tc.tasks, tc.unseen)
		if shown != tc.shown || got.task.ID != tc.want || got.failed != tc.failed || got.running != tc.running || got.queued != tc.queued {
			t.Errorf("%s: the dock shows task %d (failed %v, %d running, %d queued, shown %v), want %d (failed %v, %d running, %d queued, shown %v)",
				tc.name, got.task.ID, got.failed, got.running, got.queued, shown, tc.want, tc.failed, tc.running, tc.queued, tc.shown)
		}
	}
}

func TestTheDockSaysHowItsTaskStands(t *testing.T) {
	tasksInEnglish(t)
	progress := 0.619
	running := remote.Task{Status: remote.TaskRunning}
	downloading := remote.Task{Status: remote.TaskRunning, Progress: &progress}
	queued := remote.Task{Status: remote.TaskQueued, Progress: &progress}
	for _, tc := range []struct {
		content  dockContent
		want     string
		progress float64
	}{
		{dockContent{task: running}, "Running", -1},
		{dockContent{task: downloading, queued: 2}, "Downloading 62% · 2 queued", 0.619},
		{dockContent{task: downloading, running: 1, queued: 2}, "Downloading 62% · 1 more running · 2 queued", 0.619},
		{dockContent{task: queued}, "Queued", -1},
		{dockContent{task: queued, queued: 1}, "Queued · 1 queued", -1},
	} {
		if got := dockDetail(tc.content); got != tc.want {
			t.Errorf("the detail of %+v is %q, want %q", tc.content, got, tc.want)
		}
		if got := dockProgress(tc.content.task); got != tc.progress {
			t.Errorf("the progress of %+v is %v, want %v", tc.content, got, tc.progress)
		}
	}
	i18n.SetLanguage(i18n.Chinese)
	if got := dockDetail(dockContent{task: downloading, queued: 2}); got != "下载中 62% · 还有 2 个排队" {
		t.Errorf("the detail in Chinese is %q", got)
	}
}

// dockFixture is a computer with a task that runs half way and one that waits.
func dockFixture(t *testing.T) (*tsFake, *Root, *ui.Tester) {
	t.Helper()
	f := tsNewFake(t)
	half := 0.5
	running := tsTask(4, remote.OperationInstall, "go", "1.24", remote.TaskRunning)
	running.Progress = &half
	f.tsSetTasks(running, tsTask(5, remote.OperationInstall, "nodejs", "24", remote.TaskQueued))
	root := tsRoot(t, f)
	root.App().SetSession(root.seen)
	return f, root, ui.NewTester(root.View, 480, 900)
}

func TestTheDockIsOnEveryPageButTheOverviewAndTheTasks(t *testing.T) {
	_, root, tt := dockFixture(t)
	const detail = "Downloading 50% · 1 queued"
	// The overview lists the tasks itself.
	tsWaitText(t, tt, "Install go@1.24")
	tsSettle(tt)
	if tsHas(tt, detail) {
		t.Errorf("the overview has a dock; the frame shows %q", tt.Texts())
	}
	for _, tab := range []app.Tab{app.TabProjects, app.TabToolchain, app.TabSettings} {
		root.App().SelectTab(tab)
		tsWaitText(t, tt, detail)
	}
	for _, page := range []app.Page{
		{Kind: app.PageSDK, Name: "go"}, {Kind: app.PageDownload, Name: "go"}, {Kind: app.PagePlugins},
		{Kind: app.PageProject, Name: "/work/app"}, {Kind: app.PagePair},
	} {
		root.App().SelectTab(app.TabToolchain)
		root.App().Push(page)
		tsSettle(tt)
		tsWaitText(t, tt, detail)
	}
	for _, page := range []app.Page{{Kind: app.PageTasks}, {Kind: app.PageTask, Name: "4"}, {Kind: app.PageLog, Name: "4"}} {
		root.App().SelectTab(app.TabToolchain)
		root.App().Push(page)
		tsSettle(tt)
		if tsHas(tt, detail) {
			t.Errorf("the page %v has a dock; the frame shows %q", page, tt.Texts())
		}
	}
	tsShot(t, tt, "dock-pages")
}

func TestTheDockCancelsItsTaskAndOpensTheList(t *testing.T) {
	f, root, tt := dockFixture(t)
	root.App().SelectTab(app.TabToolchain)
	tsWaitText(t, tt, "Downloading 50% · 1 queued")
	tsShot(t, tt, "dock-running")
	if err := tt.Click("Cancel"); err != nil {
		t.Fatalf("Click(Cancel): %v", err)
	}
	tsWaitCall(t, tt, f, "POST /api/tasks/4/cancel")
	if pages := root.App().Pages(); len(pages) != 0 {
		t.Errorf("the button that cancels opened %v", pages)
	}
	// The task that waited is shown next.
	tsWaitText(t, tt, "Install nodejs@24")
	for _, click := range []string{"View", "Install nodejs@24"} {
		tsSettle(tt)
		if err := tt.Click(click); err != nil {
			t.Fatalf("Click(%s): %v; the frame shows %q", click, err, tt.Texts())
		}
		tsSettle(tt)
		if top, ok := root.App().Top(); !ok || top != (app.Page{Kind: app.PageTasks}) {
			t.Fatalf("after a click on %s the page is %v (%v), want the list of tasks", click, top, ok)
		}
		root.App().Pop()
	}
}

// A failure that the dock does not say, such as while another task runs, is said in a
// message, which stays until it is dismissed; a success is not said on the list of the
// tasks.
func TestWhatTheDockDoesNotSayIsSaidInAMessage(t *testing.T) {
	f := tsNewFake(t)
	first := tsTask(4, remote.OperationInstall, "go", "1.24", remote.TaskRunning)
	second := tsTask(5, remote.OperationInstall, "nodejs", "24", remote.TaskRunning)
	second.ErrorMessage = "disk full"
	third := tsTask(6, remote.OperationInstall, "deno", "2", remote.TaskRunning)
	f.tsSetTasks(first, second, third)
	root := tsRoot(t, f)
	tt := ui.NewTester(root.View, 480, 900)
	root.App().SetSession(root.seen)
	root.App().SelectTab(app.TabToolchain)
	tsWaitUntil(t, tt, "the window to record the running tasks", func() bool { return root.tasks.looked })
	f.tsSetStatus(5, remote.TaskFailed)
	root.Service().Refresh()
	tsWaitText(t, tt, "disk full")
	tt.Advance(time.Minute)
	tsSettle(tt)
	if !tsHas(tt, "disk full") {
		t.Errorf("the message of the failure went by itself; the frame shows %q", tt.Texts())
	}
	if err := tt.Click("Close"); err != nil {
		t.Fatalf("Click(Close): %v; the frame shows %q", err, tt.Texts())
	}
	root.App().Push(app.Page{Kind: app.PageTasks})
	tsSettle(tt)
	f.tsSetStatus(6, remote.TaskSucceeded)
	root.Service().Refresh()
	tsWaitText(t, tt, "Done")
	if tsHas(tt, "Task succeeded.") {
		t.Errorf("a success is said on the list of the tasks; the frame shows %q", tt.Texts())
	}
}

func TestAFailureStaysOnTheDockUntilItIsSeen(t *testing.T) {
	f := tsNewFake(t)
	failed := tsTask(4, remote.OperationInstall, "go", "1.24", remote.TaskFailed)
	failed.ErrorMessage = "disk full"
	f.tsSetTasks(failed)
	root := tsRoot(t, f)
	root.App().SetSession(root.seen)
	root.App().SelectTab(app.TabToolchain)
	tt := ui.NewTester(root.View, 480, 900)
	tsWaitText(t, tt, "Install go@1.24 failed")
	if !tsHas(tt, "disk full") {
		t.Errorf("the dock does not say why the task failed; the frame shows %q", tt.Texts())
	}
	tsShot(t, tt, "dock-failed")
	if err := tt.Click("Dismiss"); err != nil {
		t.Fatalf("Click(Dismiss): %v", err)
	}
	tsSettle(tt)
	if tsHas(tt, "Install go@1.24 failed") {
		t.Errorf("the failure stays after it was dismissed; the frame shows %q", tt.Texts())
	}

	// Another failure is news, until the person looks at the list of tasks.
	again := tsTask(5, remote.OperationInstall, "nodejs", "24", remote.TaskFailed)
	f.tsSetTasks(failed, again)
	root.Service().Refresh()
	tsWaitText(t, tt, "Install nodejs@24 failed")
	if !tsHas(tt, "Task failed.") {
		t.Errorf("a failure without a message of its own says nothing; the frame shows %q", tt.Texts())
	}
	if err := tt.Click("View"); err != nil {
		t.Fatalf("Click(View): %v", err)
	}
	tsSettle(tt)
	if top, ok := root.App().Top(); !ok || top.Kind != app.PageTasks {
		t.Fatalf("the page is %v (%v), want the list of tasks", top, ok)
	}
	root.App().Pop()
	tsSettle(tt)
	if tsHas(tt, "Install nodejs@24 failed") {
		t.Errorf("the failure stays after the list of tasks was opened; the frame shows %q", tt.Texts())
	}
}

func TestAPageWithTheDockSaysNoMessageOfATaskThatEnds(t *testing.T) {
	f := tsNewFake(t)
	f.tsSetTasks(tsTask(9, remote.OperationInstall, "node", "20", remote.TaskRunning))
	root := tsRoot(t, f)
	root.App().SetSession(root.seen)
	root.App().SelectTab(app.TabSettings)
	tt := ui.NewTester(root.View, 480, 900)
	tsWaitUntil(t, tt, "the window to record the running task", func() bool { return root.tasks.looked })
	tsWaitText(t, tt, "Running")
	f.tsSetStatus(9, remote.TaskFailed)
	root.Service().Refresh()
	tsWaitText(t, tt, "Install node@20 failed")
	// The dock says that the task failed, and no snack bar lies over it.
	for range 5 {
		tsSettle(tt)
		if tsHas(tt, i18n.TextIn(i18n.English, "taskSucceeded")) || countOf(tt, i18n.TextIn(i18n.English, "taskFailed")) > 1 {
			t.Fatalf("a message of the task is shown with the dock; the frame shows %q", tt.Texts())
		}
	}
}

func TestSnackBarsStayAboveTheDock(t *testing.T) {
	_, root, tt := dockFixture(t)
	for _, tab := range []app.Tab{app.TabToolchain, app.TabSettings} {
		root.App().SelectTab(tab)
		tsWaitText(t, tt, "Downloading 50% · 1 queued")
		root.env.ShowSnackbar(kit.Snack{Text: "Saved", Persist: true})
		tsSettle(tt)
		above := func(upper, lower string) bool {
			u, ok := tt.Find(upper)
			l, found := tt.Find(lower)
			return ok && found && u.Y+u.H <= l.Y
		}
		if !above("Saved", "Install go@1.24") {
			saved, _ := tt.Find("Saved")
			title, _ := tt.Find("Install go@1.24")
			t.Errorf("on %v the snack bar %v lies over the dock %v", tab, saved, title)
		}
	}
	// Above a page, the dock is lower, and the snack bar still over it.
	root.App().Push(app.Page{Kind: app.PagePlugins})
	tsSettle(tt)
	tsSettle(tt)
	saved, ok := tt.Find("Saved")
	title, found := tt.Find("Install go@1.24")
	if !ok || !found || saved.Y+saved.H > title.Y {
		t.Errorf("on a page the snack bar %v lies over the dock %v", saved, title)
	}
	// Without a dock the snack bar goes back to its place.
	root.App().SelectTab(app.TabOverview)
	tsSettle(tt)
	tsSettle(tt)
	if root.env.SnackbarRoom != 0 {
		t.Errorf("a page without a dock leaves %v dp under the snack bars", root.env.SnackbarRoom)
	}
}

// The room of the snack bars asks for a frame when it changes, and only then: a dock
// that stands still does not keep the window drawing.
func TestADockThatStandsStillDrawsNoMoreFrames(t *testing.T) {
	fake := newSDKFake(t)
	fake.Inventory = sdkInventoryFixture()
	fake.Tasks = []remote.Task{
		{ID: 4, Operation: remote.OperationInstall, Sdk: "go", Version: "1.24", Status: remote.TaskFailed, Log: []string{}},
	}
	root := sdkRoot(t, fake)
	root.App().SelectTab(app.TabToolchain)
	frames := 0
	tt := ui.NewTester(func(c *ui.Context) {
		frames++
		root.View(c)
	}, 480, 900)
	// A page that loads moves, so the tab is read first.
	sdkWaitText(t, tt, "Install go@1.24 failed")
	sdkWaitText(t, tt, "2 versions")
	sdkSettle(tt)
	sdkSettle(tt)
	if root.env.SnackbarRoom <= 0 {
		t.Fatal("the dock leaves no room under the snack bars")
	}
	before := frames
	tt.Frame()
	if drawn := frames - before; drawn > 3 {
		t.Errorf("%d frames were drawn for one", drawn)
	}
}

// countOf counts the texts of the frame that are s.
func countOf(tt *ui.Tester, s string) int {
	n := 0
	for _, text := range tt.Texts() {
		if text == s {
			n++
		}
	}
	return n
}
