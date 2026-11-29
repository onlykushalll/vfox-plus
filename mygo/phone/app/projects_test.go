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

package app

import (
	"errors"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/version-fox/vfox-plus/mygo/phone/remote"
)

// folders are the folders of the projects.
func folders(list remote.Projects) []string {
	var paths []string
	for _, project := range list.Projects {
		paths = append(paths, project.Path)
	}
	return paths
}

func TestTheProjectsAndWhatAPluginDetectsAreRead(t *testing.T) {
	d := newDesktop(t)
	svc := paired(t, d)
	listed := loaded(t, svc.Projects)
	if !slices.Equal(folders(listed), []string{"/work/app"}) || !slices.Equal(listed.Suggestions, []string{"/work/web"}) {
		t.Fatalf("the projects are %+v", listed)
	}
	found := loaded(t, func() Resource[remote.Detection] { return svc.Detection("nodejs") })
	if found.Unsupported || len(found.Found) != 1 || found.Found[0].Version != "system" {
		t.Errorf("what nodejs detects is %+v", found)
	}
	if none := loaded(t, func() Resource[remote.Detection] { return svc.Detection("none") }); !none.Unsupported {
		t.Errorf("what a plugin that cannot look detects is %+v", none)
	}
	// Reading again asks the computer nothing new.
	loaded(t, svc.Projects)
	loaded(t, func() Resource[remote.Detection] { return svc.Detection("nodejs") })
	if projects, detections := d.count("/api/projects"), d.count("/api/sdks/nodejs/detect"); projects != 1 || detections != 1 {
		t.Errorf("%d reads of the projects and %d of the detection, want 1 each", projects, detections)
	}
}

func TestTheProjectsOfAnEnvironmentFollowItsEvents(t *testing.T) {
	d := twoEnvironments(t)
	svc := paired(t, d)
	startRun(t, svc)
	waitFor(t, "the connection", func() bool { return svc.Status().Session == Paired && d.openStreams() == 1 })
	loaded(t, svc.Environments)
	svc.SelectEnvironment(outdatedBox)
	if got := folders(loaded(t, svc.Projects)); !slices.Equal(got, []string{"/in/" + outdatedBox}) {
		t.Fatalf("the projects of the distribution are %q", got)
	}
	path := "/api/environments/" + outdatedBox + "/projects"
	// settled waits until the events that were sent are applied, in their order.
	settled := func() {
		before := d.count("/api/environments")
		d.emit(remote.EventEnvironments)
		waitFor(t, "another read of the environments", func() bool {
			svc.Environments()
			return d.count("/api/environments") > before
		})
	}
	// The projects of the computer are not those of the distribution.
	d.emit(remote.EventProjects)
	settled()
	reads := d.count(path)
	loaded(t, svc.Projects)
	if got := d.count(path); got != reads {
		t.Errorf("%d reads of the projects after the event of another environment", got-reads)
	}
	d.emitFor(remote.EventProjects, outdatedBox)
	waitFor(t, "another read of the projects", func() bool {
		svc.Projects()
		return d.count(path) > reads
	})
}

// A refresh has the computer ask vfox again about the installed plugins and the
// projects, and a refresh of the registry read it again too, once each.
func TestARefreshHasTheComputerAskAnew(t *testing.T) {
	d := newDesktop(t)
	svc := paired(t, d)
	loaded(t, svc.Projects)
	loaded(t, svc.Inventory)
	query := func(path string) string { return d.query("GET", path) }
	reread := func(read func()) {
		before := d.count("/api/inventory") + d.count("/api/projects")
		read()
		waitFor(t, "both to be read again", func() bool {
			svc.Inventory()
			svc.Projects()
			return d.count("/api/inventory")+d.count("/api/projects") >= before+2
		})
	}
	reread(svc.Refresh)
	if inventory, projects := query("/api/inventory"), query("/api/projects"); inventory != "refresh=installed" || projects != "refresh=true" {
		t.Errorf("a refresh asked %q and %q", inventory, projects)
	}
	reread(svc.RefreshRegistry)
	if inventory := query("/api/inventory"); inventory != "refresh=installed&refresh=registry" {
		t.Errorf("a refresh of the registry asked %q", inventory)
	}
	reread(func() { svc.touch(func() { svc.markAllLocked() }) })
	if inventory, projects := query("/api/inventory"), query("/api/projects"); inventory != "" || projects != "" {
		t.Errorf("the next reads asked %q and %q", inventory, projects)
	}
}

func TestAddingAndRemovingAProjectSetTheList(t *testing.T) {
	d := newDesktop(t)
	svc := paired(t, d)
	loaded(t, svc.Projects)
	ctx := t.Context()

	if err := svc.AddProject(ctx, "/elsewhere"); KindOf(err) != KindRejected {
		t.Errorf("adding a folder that the computer does not suggest: %v, want a rejection", err)
	}
	if err := svc.AddProject(ctx, "/work/web"); err != nil {
		t.Fatal(err)
	}
	listed, _ := svc.Projects().Value()
	if !slices.Equal(folders(listed), []string{"/work/app", "/work/web"}) || len(listed.Suggestions) != 0 {
		t.Errorf("the projects after the add are %+v", listed)
	}
	if err := svc.RemoveProject(ctx, "/work/app"); err != nil {
		t.Fatal(err)
	}
	listed, _ = svc.Projects().Value()
	if !slices.Equal(folders(listed), []string{"/work/web"}) {
		t.Errorf("the projects after the removal are %+v", listed)
	}
	if err := svc.RemoveProject(ctx, "/work/app"); !errors.Is(err, remote.ErrNotFound) {
		t.Errorf("removing a project twice: %v, want ErrNotFound", err)
	}
	// The answers set the list: no read of it followed.
	time.Sleep(10 * time.Millisecond)
	if n := d.count("/api/projects"); n != 1 {
		t.Errorf("%d reads of the projects, want the first one only", n)
	}
	svc.RefreshProjects()
	loaded(t, svc.Projects)
	if n := d.count("/api/projects"); n != 2 {
		t.Errorf("%d reads of the projects after a refresh, want 2", n)
	}
	// A refresh has the computer ask vfox again; the next read does not.
	if q := d.query("GET", "/api/projects"); q != "refresh=true" {
		t.Errorf("the refresh asked with %q, want refresh=true", q)
	}
	svc.Resume()
	loaded(t, svc.Projects)
	if q := d.query("GET", "/api/projects"); q != "" {
		t.Errorf("a read that follows asked with %q", q)
	}
}

// A list that a change answered goes to the environment that the change was made
// in, and not to one that was chosen while it ran.
func TestTheListOfAChangeGoesToItsEnvironment(t *testing.T) {
	d := twoEnvironments(t)
	svc := paired(t, d)
	loaded(t, svc.Environments)
	loaded(t, svc.Projects)
	release := d.hold("POST", "/api/projects")
	done := make(chan error, 1)
	go func() { done <- svc.AddProject(t.Context(), "/work/web") }()
	waitFor(t, "the change to arrive", func() bool { return d.countOf("POST", "/api/projects") == 1 })
	svc.SelectEnvironment(outdatedBox)
	release()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if got := folders(loaded(t, svc.Projects)); !slices.Equal(got, []string{"/in/" + outdatedBox}) {
		t.Errorf("the projects of the distribution after a change of the computer are %q", got)
	}
}

func TestInstallingTheMissingVersionsOfAProjectQueuesThem(t *testing.T) {
	d := newDesktop(t)
	svc := paired(t, d)
	loaded(t, svc.Inventory)
	loaded(t, svc.Tasks)
	tasks, err := svc.InstallProject(t.Context(), "/work/app")
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].Sdk != "golang" || tasks[0].Version != "1.27.0" {
		t.Fatalf("the installation queued %+v", tasks)
	}
	if listed := loaded(t, svc.Tasks); !slices.ContainsFunc(listed, func(x remote.Task) bool { return x.ID == tasks[0].ID }) {
		t.Errorf("the list of tasks lacks the installation: %+v", listed)
	}
	if _, err := svc.InstallProject(t.Context(), "/no/project"); !errors.Is(err, remote.ErrNotFound) {
		t.Errorf("installing a folder that is no project: %v, want ErrNotFound", err)
	}
}

func TestAnOutdatedVfoxInstallsAndLinksNothingForAProject(t *testing.T) {
	d := twoEnvironments(t)
	svc := paired(t, d)
	svc.SelectEnvironment(outdatedBox)
	loaded(t, svc.Inventory)
	ctx := t.Context()
	_, installErr := svc.InstallProject(ctx, "/in/"+outdatedBox)
	_, useErr := svc.StartTask(ctx, remote.TaskRequest{
		Operation: remote.RequestUse, Sdk: "golang", Version: "1.27.0", Scope: remote.ScopeProject, Path: "/in/" + outdatedBox,
	})
	_, linkErr := svc.StartTask(ctx, remote.TaskRequest{Operation: remote.RequestLink, Sdk: "golang", Version: "system", Path: "/usr/local/go"})
	for what, err := range map[string]error{"an installation": installErr, "a use": useErr, "a link": linkErr} {
		if !errors.Is(err, ErrReadOnly) {
			t.Errorf("%s: %v, want ErrReadOnly", what, err)
		}
	}
	if n := d.countOf("POST", "/api/environments/"+outdatedBox+"/projects/install"); n != 0 {
		t.Errorf("%d installations went to the computer", n)
	}
}

func TestTheHealthCheckRunsAgainWhenItIsAskedFor(t *testing.T) {
	d := newDesktop(t)
	svc := paired(t, d)
	doctor := func() Resource[remote.DoctorReport] { return svc.Doctor("", "") }
	loaded(t, doctor)
	d.fail(http.MethodGet, "/api/doctor", http.StatusBadGateway)
	svc.RefreshDoctor()
	if r := settle(t, doctor); KindOf(r.Err()) != KindUnavailable {
		t.Errorf("the check that was asked for again: %v, want it to fail", r.Err())
	}
	if n := d.count("/api/doctor"); n != 2 {
		t.Errorf("%d health checks, want 2", n)
	}
}

func TestAFailureIsNewsUntilItIsSeen(t *testing.T) {
	d := newDesktop(t)
	svc := paired(t, d)
	// Nothing is read yet, so nothing is seen.
	svc.SeeFailures()
	tasks := loaded(t, svc.Tasks)
	failed := tasks[0]
	if !svc.Unseen(failed) {
		t.Fatalf("the failure of the computer %+v is not news", failed)
	}
	svc.SeeFailures()
	if svc.Unseen(failed) {
		t.Error("the failure is news after it was seen")
	}
	// A task that did not fail is no failure, and one of another run of the computer's
	// application, with the same number, is another failure.
	if running := (remote.Task{ID: 9, Status: remote.TaskRunning}); svc.Unseen(running) {
		t.Error("a task that runs is news as a failure")
	}
	again := failed
	again.CreatedAt = "2026-11-29T10:00:00Z"
	if !svc.Unseen(again) {
		t.Error("another failure with the number of a seen one is not news")
	}
	// Another computer has failures of its own.
	if err := svc.Disconnect(); err != nil {
		t.Fatal(err)
	}
	if !svc.Unseen(failed) {
		t.Error("a failure is seen after the phone forgot the computer")
	}
}
