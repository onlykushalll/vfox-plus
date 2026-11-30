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

package remote

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
)

// The calls of the client of an environment reach it: its inventory and its tasks
// are those of its vfox, while the list of tasks is that of every environment.
func TestTheCallsOfAnEnvironmentReachIt(t *testing.T) {
	inside := testsupport.FixtureRunner().
		On("--version", core.ProcessOutput{Stdout: "vfox version 1.1.0\n"}).
		On("install --yes nodejs@20.19.0", core.ProcessOutput{})
	const id = "container:0123456789ab"
	container := testsupport.NewFakeEnvironment(
		env.Info{ID: id, Kind: env.KindContainer, Name: "web", Detail: "debian:13", Instance: "1"}, inside, t.TempDir())
	s := startServer(t, container)
	client, _ := s.paired(t)
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	listed, err := client.Environments(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed.Environments) != 2 || listed.Environments[0].ID != LocalEnvironment || !listed.Environments[0].Running {
		t.Fatalf("the environments are %+v", listed)
	}
	if got := listed.Environments[1]; got.ID != id || got.Kind != EnvironmentContainer || got.Name != "web" || got.Detail != "debian:13" || got.Running {
		t.Fatalf("the container is %+v", got)
	}
	// Nothing starts it but the user.
	scoped := client.In(id)
	stopped, err := scoped.Inventory(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stopped.Vfox.Availability != AvailabilityStopped || container.Starts() != 0 {
		t.Fatalf("the vfox of a stopped container is %+v after %d starts", stopped.Vfox, container.Starts())
	}
	listed, err = client.StartEnvironment(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if got := listed.Environments[1]; !got.Running || got.Vfox == nil || got.Vfox.Version != "1.1.0" {
		t.Fatalf("the started container is %+v", got)
	}
	inventory, err := scoped.Inventory(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if inventory.Vfox.Availability != AvailabilityReady || inventory.Vfox.Version != "1.1.0" {
		t.Fatalf("the vfox of the container is %+v", inventory.Vfox)
	}
	// The SDKs of the system are those that its plugins find: it has no Java, which
	// the computer has.
	system, err := scoped.System(ctx)
	for wait := time.Now().Add(5 * time.Second); err == nil && system.Scanning && time.Now().Before(wait); {
		time.Sleep(5 * time.Millisecond)
		system, err = scoped.System(ctx)
	}
	if err != nil || system.Scanning || len(inside.Calls("link --detect")) == 0 ||
		slices.ContainsFunc(system.Plugins, func(p PluginDetection) bool { return p.Plugin == "java" }) {
		t.Fatalf("the system SDKs of the container: %+v, %v", system, err)
	}
	// The projects of the container are its own: that of the folder it was made for.
	projects, err := scoped.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(projects.Suggestions) != 0 {
		t.Errorf("the projects of the container suggest %q, which is for the computer", projects.Suggestions)
	}
	if _, err := scoped.InstallProject(ctx, "/no/such/folder"); !errors.Is(err, ErrNotFound) {
		t.Errorf("installing a folder that is no project of the container: %v, want ErrNotFound", err)
	}
	task, err := scoped.StartTask(ctx, TaskRequest{Operation: RequestInstall, Sdk: "nodejs", Version: "20.19.0"})
	if err != nil {
		t.Fatal(err)
	}
	if task.Environment != id {
		t.Errorf("the task is of %q, want %q", task.Environment, id)
	}
	deadline := time.Now().Add(5 * time.Second)
	for len(inside.Calls("install")) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the install did not run in the container")
		}
		time.Sleep(5 * time.Millisecond)
	}
	// The tasks are those of every environment, whatever the client is of.
	for name, c := range map[string]*Client{"the computer": client, "the container": scoped} {
		tasks, err := c.Tasks(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(tasks, func(x Task) bool { return x.ID == task.ID && x.Environment == id }) {
			t.Errorf("the tasks of %s lack that of the container: %+v", name, tasks)
		}
	}
	if got, err := scoped.Task(ctx, task.ID); err != nil || got.ID != task.ID {
		t.Errorf("the task of the container: %+v, %v", got, err)
	}
	if again, err := client.RefreshEnvironments(ctx); err != nil || len(again.Environments) != 2 {
		t.Errorf("the environments after another look: %+v, %v", again, err)
	}
	for _, unknown := range []string{"container:none", "a/b", ""} {
		if _, err := client.StartEnvironment(ctx, unknown); !errors.Is(err, ErrNotFound) {
			t.Errorf("starting %q: %v, want ErrNotFound", unknown, err)
		}
	}
	if _, err := client.In("container:none").Inventory(ctx); !errors.Is(err, ErrNotFound) {
		t.Errorf("the inventory of an environment that is not listed: %v", err)
	}
}
