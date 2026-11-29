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
	"slices"
	"testing"

	"github.com/version-fox/vfox-plus/mygo/phone/remote"
)

const (
	stoppedBox  = "container:000000000001"
	outdatedBox = "wsl:Ubuntu"
)

// twoEnvironments is a computer with a stopped container and a distribution whose
// vfox is too old, besides its own.
func twoEnvironments(t *testing.T) *desktop {
	t.Helper()
	d := newDesktop(t)
	d.environments = []remote.Environment{
		{ID: remote.LocalEnvironment, Kind: remote.EnvironmentLocal, Running: true},
		{ID: stoppedBox, Kind: remote.EnvironmentContainer, Name: "web"},
		{ID: outdatedBox, Kind: remote.EnvironmentWSL, Name: "Ubuntu", Running: true},
	}
	d.inventories[stoppedBox] = remote.VfoxStatus{Availability: remote.AvailabilityStopped}
	d.inventories[outdatedBox] = remote.VfoxStatus{Availability: remote.AvailabilityOutdated, Version: "1.0.13"}
	return d
}

func TestTheChosenEnvironmentIsRead(t *testing.T) {
	d := twoEnvironments(t)
	svc := paired(t, d)
	listed := loaded(t, svc.Environments)
	if len(listed.Environments) != 3 || svc.Selected() != remote.LocalEnvironment {
		t.Fatalf("the environments are %+v, and %q is chosen", listed, svc.Selected())
	}
	if got := loaded(t, svc.Inventory); got.Vfox.Availability != remote.AvailabilityReady {
		t.Fatalf("the computer's vfox is %+v", got.Vfox)
	}
	if got := loaded(t, svc.Settings); got.VfoxExecutable != "" {
		t.Fatalf("the computer's executable is %q", got.VfoxExecutable)
	}
	svc.SelectEnvironment(outdatedBox)
	if svc.Selected() != outdatedBox {
		t.Fatalf("%q is chosen", svc.Selected())
	}
	if got := loaded(t, svc.Inventory); got.Vfox.Version != "1.0.13" {
		t.Errorf("the vfox of the distribution is %+v", got.Vfox)
	}
	if got := loaded(t, svc.Settings); got.VfoxExecutable != "/opt/"+outdatedBox {
		t.Errorf("the executable of the distribution is %q", got.VfoxExecutable)
	}
	// The tasks are those of the computer, whatever is chosen.
	if tasks := loaded(t, svc.Tasks); len(tasks) != 1 || tasks[0].ID != 1 {
		t.Errorf("the tasks are %+v", tasks)
	}
	svc.SelectEnvironment(remote.LocalEnvironment)
	if got := loaded(t, svc.Inventory); got.Vfox.Availability != remote.AvailabilityReady || svc.Selected() != remote.LocalEnvironment {
		t.Errorf("after choosing the computer again: %+v", got.Vfox)
	}
}

func TestAnOutdatedVfoxChangesNothing(t *testing.T) {
	d := twoEnvironments(t)
	svc := paired(t, d)
	svc.SelectEnvironment(outdatedBox)
	loaded(t, svc.Inventory)
	ctx := t.Context()
	install := remote.TaskRequest{Operation: remote.RequestInstall, Sdk: "nodejs", Version: "20.19.0"}
	_, taskErr := svc.StartTask(ctx, install)
	_, addErr := svc.AddPlugin(ctx, "https://example.test/plugin.lua", "")
	_, uploadErr := svc.UploadPlugin(ctx, writePluginFile(t, "p.lua", "x", 0), "")
	for name, err := range map[string]error{
		"a task": taskErr, "a plugin": addErr, "an upload": uploadErr,
		"a configuration": svc.PutConfig(ctx, "proxy.url", "http://proxy.example"), "a reset": svc.DeleteConfig(ctx, "proxy.url"),
	} {
		if !errors.Is(err, ErrReadOnly) || KindOf(err) != KindReadOnly {
			t.Errorf("%s: %v, want ErrReadOnly", name, err)
		}
	}
	if n := d.countOf("POST", "/api/environments/"+outdatedBox+"/tasks"); n != 0 {
		t.Errorf("%d requests of tasks went to the computer", n)
	}
	// The computer's own vfox still changes.
	svc.SelectEnvironment(remote.LocalEnvironment)
	loaded(t, svc.Inventory)
	if _, err := svc.StartTask(ctx, install); err != nil {
		t.Errorf("a task of the computer: %v", err)
	}
}

func TestStartingAnEnvironmentReadsItAgain(t *testing.T) {
	d := twoEnvironments(t)
	svc := paired(t, d)
	svc.SelectEnvironment(stoppedBox)
	if got := loaded(t, svc.Inventory); got.Vfox.Availability != remote.AvailabilityStopped {
		t.Fatalf("the vfox of the stopped container is %+v", got.Vfox)
	}
	if err := svc.StartEnvironment(t.Context(), stoppedBox); err != nil {
		t.Fatal(err)
	}
	if listed := loaded(t, svc.Environments); !listed.Environments[1].Running {
		t.Errorf("the environments after the start are %+v", listed)
	}
	waitFor(t, "the vfox of the started container", func() bool {
		inventory, ok := svc.Inventory().Value()
		return ok && inventory.Vfox.Availability == remote.AvailabilityReady
	})
	task, err := svc.StartTask(t.Context(), remote.TaskRequest{Operation: remote.RequestInstall, Sdk: "nodejs", Version: "20.19.0"})
	if err != nil || task.Environment != stoppedBox {
		t.Errorf("a task of the container: %+v, %v", task, err)
	}
	if tasks := loaded(t, svc.Tasks); !slices.ContainsFunc(tasks, func(x remote.Task) bool { return x.ID == task.ID }) {
		t.Errorf("the tasks lack that of the container: %+v", tasks)
	}
	if err := svc.RefreshEnvironments(t.Context()); err != nil {
		t.Fatal(err)
	}
	if n := d.countOf("POST", "/api/environments/refresh"); n != 1 {
		t.Errorf("%d looks for the environments", n)
	}
}

func TestEventsOfAnotherEnvironmentLeaveTheChosenOne(t *testing.T) {
	d := twoEnvironments(t)
	svc := paired(t, d)
	startRun(t, svc)
	waitFor(t, "the connection", func() bool { return svc.Status().Session == Paired && d.openStreams() == 1 })
	loaded(t, svc.Environments)
	loaded(t, svc.Inventory)
	read := func(path string) int { return d.countOf("GET", path) }
	inventories := read("/api/inventory")
	// anotherLook waits until the environments are read again, after the events that
	// were sent: the events are applied in their order.
	anotherLook := func() {
		before := read("/api/environments")
		d.emit(remote.EventEnvironments)
		waitFor(t, "another read of the environments", func() bool {
			svc.Environments()
			return read("/api/environments") > before
		})
	}

	// A change of the vfox, or of the inventory, of another environment leaves the
	// chosen one as it is.
	d.emitFor(remote.EventVfox, outdatedBox)
	d.emitFor(remote.EventInventory, outdatedBox)
	anotherLook()
	svc.Inventory()
	loaded(t, svc.Inventory)
	if got := read("/api/inventory"); got != inventories {
		t.Errorf("%d reads of the computer's inventory after the events of another environment", got-inventories)
	}
	d.emit(remote.EventInventory)
	waitFor(t, "another read of the inventory", func() bool {
		svc.Inventory()
		return read("/api/inventory") > inventories
	})
}
