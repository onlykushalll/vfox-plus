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
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"testing"

	"github.com/version-fox/vfox-plus/mygo/phone/remote"
)

// serveInstaller answers where installing vfox stands in environment, and takes
// the install of the release that is planned there, as the desktop does.
func (d *desktop) serveInstaller(w http.ResponseWriter, r *http.Request, environment string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	current, ok := d.installers[environment]
	switch {
	case !ok:
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no such route " + r.URL.Path})
	case r.Method == http.MethodHead:
		w.WriteHeader(http.StatusMethodNotAllowed)
	case r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, current)
	default:
		var request struct {
			Version string `json:"version"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil || current.Plan == nil || current.Plan.Version != request.Version {
			http.Error(w, "the release to install is not the one that was planned: look for it again", http.StatusConflict)
			return
		}
		d.installs = append(d.installs, environment+" "+request.Version)
		current.Phase = remote.InstallDownloading
		d.installers[environment] = current
		writeJSON(w, http.StatusAccepted, current)
	}
}

// setInstaller sets what the computer says of installing vfox in environment.
func (d *desktop) setInstaller(environment string, installer remote.Installer) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.installers == nil {
		d.installers = map[string]remote.Installer{}
	}
	d.installers[environment] = installer
}

func (d *desktop) installed() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.Clone(d.installs)
}

// installerQuery is the query of the last read of the computer's installer.
func (d *desktop) installerQuery() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.queries["GET /api/vfox/installer"]
}

// plannedInstall is an installer that waits for the person.
func plannedInstall(version string) remote.Installer {
	return remote.Installer{
		Vfox: remote.VfoxStatus{Availability: remote.AvailabilityNotFound}, Phase: remote.InstallPlanned,
		Plan: &remote.InstallPlan{Version: version, Path: "/home/u/.local/bin/vfox", Commands: []remote.PackageCommand{}},
	}
}

// applied waits until the events that were sent before it are applied, the hello
// of the stream among them: an event of the environments, which has them read
// again, comes after them.
func applied(t *testing.T, d *desktop, svc *Service) {
	t.Helper()
	loaded(t, svc.Environments)
	before := d.count("/api/environments")
	d.emit(remote.EventEnvironments)
	waitFor(t, "another read of the environments", func() bool {
		svc.Environments()
		return d.count("/api/environments") > before
	})
}

// phaseOf returns the phase of the installer of environment, once it has loaded.
func phaseOf(t *testing.T, svc *Service, environment string) string {
	t.Helper()
	return loaded(t, func() Resource[remote.Installer] { return svc.Installer(environment) }).Phase
}

// Each environment has an installer of its own, which its events alone mark.
func TestTheInstallerIsReadByEnvironmentAndFollowsItsEvents(t *testing.T) {
	d := twoEnvironments(t)
	d.setInstaller(remote.LocalEnvironment, plannedInstall("1.1.0"))
	d.setInstaller(outdatedBox, plannedInstall("1.1.0"))
	svc := paired(t, d)
	startRun(t, svc)
	waitFor(t, "the connection", func() bool { return svc.Status().Session == Paired && d.openStreams() == 1 })
	applied(t, d, svc)
	inside := "/api/environments/" + outdatedBox + "/vfox/installer"
	for range 2 {
		if phaseOf(t, svc, remote.LocalEnvironment) != remote.InstallPlanned || phaseOf(t, svc, outdatedBox) != remote.InstallPlanned {
			t.Fatal("the installers are not planned")
		}
	}
	if computer, distribution := d.count("/api/vfox/installer"), d.count(inside); computer != 1 || distribution != 1 {
		t.Fatalf("%d reads of the computer's installer and %d of the distribution's, want 1 each", computer, distribution)
	}
	done := plannedInstall("1.1.0")
	done.Phase = remote.InstallDone
	d.setInstaller(outdatedBox, done)
	d.emitFor(remote.EventInstaller, outdatedBox)
	waitFor(t, "the install of the distribution", func() bool { return phaseOf(t, svc, outdatedBox) == remote.InstallDone })
	if phaseOf(t, svc, remote.LocalEnvironment); d.count("/api/vfox/installer") != 1 {
		t.Error("an event of the distribution marked the computer's installer")
	}
	// The computer's own events name no environment.
	d.setInstaller(remote.LocalEnvironment, done)
	d.emit(remote.EventInstaller)
	waitFor(t, "the install of the computer", func() bool { return phaseOf(t, svc, remote.LocalEnvironment) == remote.InstallDone })
}

// The phone asks once whether the computer installs vfox, which an older one does
// not say until a refresh asks it again, and has no release looked for to know.
func TestWhetherTheComputerInstallsVfoxIsAskedOnce(t *testing.T) {
	d := newDesktop(t)
	svc := paired(t, d)
	read := func() int { return d.countOf("HEAD", "/api/vfox/installer") }
	// answered waits until no load of whether the computer installs vfox runs.
	answered := func() {
		t.Helper()
		waitFor(t, "the answer", func() bool {
			svc.mu.Lock()
			defer svc.mu.Unlock()
			return !svc.offers.at(remote.LocalEnvironment).res.Loading()
		})
	}
	if svc.CanInstallVfox(remote.LocalEnvironment) {
		t.Fatal("the computer can install vfox before it answered")
	}
	answered()
	for range 3 {
		if svc.CanInstallVfox(remote.LocalEnvironment) {
			t.Fatal("an older computer can install vfox")
		}
	}
	d.setInstaller(remote.LocalEnvironment, plannedInstall("1.1.0"))
	if svc.CanInstallVfox(remote.LocalEnvironment) || read() != 1 {
		t.Fatalf("a failed read is read again before anything marks it: %d reads", read())
	}
	svc.Refresh()
	waitFor(t, "the answer of the computer", func() bool { return svc.CanInstallVfox(remote.LocalEnvironment) })
	// Once answered, nothing asks again.
	svc.Refresh()
	svc.CanInstallVfox(remote.LocalEnvironment)
	svc.touch(func() { svc.offers.mark(nil) })
	if !svc.CanInstallVfox(remote.LocalEnvironment) || read() != 2 {
		t.Errorf("%d reads, want 2", read())
	}
	if got := d.count("/api/vfox/installer"); got != 0 {
		t.Errorf("%d reads of the installer, which look for a release", got)
	}
}

func TestInstallingVfoxSetsTheAnswerAndReadsItAgain(t *testing.T) {
	d := twoEnvironments(t)
	d.setInstaller(outdatedBox, plannedInstall("1.1.0"))
	svc := paired(t, d)
	// A vfox that is too old to change anything with is updated all the same.
	svc.SelectEnvironment(outdatedBox)
	loaded(t, svc.Inventory)
	if phaseOf(t, svc, outdatedBox) != remote.InstallPlanned {
		t.Fatal("not planned")
	}
	inside := "/api/environments/" + outdatedBox + "/vfox/installer"
	if err := svc.InstallVfox(t.Context(), outdatedBox, "1.1.0"); err != nil {
		t.Fatal(err)
	}
	if got := d.installed(); !slices.Equal(got, []string{outdatedBox + " 1.1.0"}) {
		t.Fatalf("installs %q", got)
	}
	// The answer shows at once, and the next read asks again.
	if value, ok := svc.Installer(outdatedBox).Value(); !ok || value.Phase != remote.InstallDownloading {
		t.Errorf("after the install: %+v, %v", value, ok)
	}
	waitFor(t, "another read", func() bool { svc.Installer(outdatedBox); return d.count(inside) == 2 })

	// A conflict is no error: what the computer plans now is read.
	d.setInstaller(outdatedBox, plannedInstall("1.2.0"))
	if err := svc.InstallVfox(t.Context(), outdatedBox, "1.1.0"); err != nil {
		t.Errorf("a conflict is an error: %v", err)
	}
	waitFor(t, "the plan of now", func() bool {
		value, ok := svc.Installer(outdatedBox).Value()
		return ok && value.Plan.Version == "1.2.0"
	})
	d.fail("POST", inside, http.StatusInternalServerError)
	var api *remote.APIError
	if err := svc.InstallVfox(t.Context(), outdatedBox, "1.2.0"); !errors.As(err, &api) || api.Status != http.StatusInternalServerError {
		t.Errorf("a failed install: %v", err)
	}
}

func TestReplanningAndForgettingTheInstaller(t *testing.T) {
	d := newDesktop(t)
	d.setInstaller(remote.LocalEnvironment, plannedInstall("1.1.0"))
	svc := paired(t, d)
	phaseOf(t, svc, remote.LocalEnvironment)
	if q := d.installerQuery(); q != "" {
		t.Errorf("the first read asks %q", q)
	}
	svc.ReplanInstaller(remote.LocalEnvironment)
	phaseOf(t, svc, remote.LocalEnvironment)
	if q := d.installerQuery(); q != "refresh=true" {
		t.Errorf("the replan asks %q", q)
	}
	d.setInstaller(remote.LocalEnvironment, plannedInstall("1.2.0"))
	svc.ForgetInstaller(remote.LocalEnvironment)
	release := d.hold("GET", "/api/vfox/installer")
	if res := svc.Installer(remote.LocalEnvironment); res.Phase() != Loading {
		t.Errorf("a forgotten installer is %v with %v", res.Phase(), res.Err())
	}
	release()
	if got := loaded(t, func() Resource[remote.Installer] { return svc.Installer(remote.LocalEnvironment) }); got.Plan.Version != "1.2.0" {
		t.Errorf("after forgetting: %+v", got.Plan)
	}
	if q := d.installerQuery(); q != "" {
		t.Errorf("the read after forgetting asks %q", q)
	}
}

// Checking a vfox that does not run asks for its health once, and reads the
// inventory again, whether the computer answers or says why it cannot.
func TestCheckingVfoxAsksForItsHealthOnce(t *testing.T) {
	d := newDesktop(t)
	svc := paired(t, d)
	loaded(t, svc.Inventory)
	d.fail("GET", "/api/doctor", http.StatusBadGateway)
	if err := svc.CheckVfox(t.Context()); !errors.Is(err, remote.ErrUnavailable) {
		t.Errorf("checking a vfox that does not run: %v, want ErrUnavailable", err)
	}
	loaded(t, svc.Inventory)
	if doctors, inventories := d.count("/api/doctor"), d.count("/api/inventory"); doctors != 1 || inventories != 2 {
		t.Errorf("%d health checks and %d reads of the inventory, want 1 and 2", doctors, inventories)
	}
}

// Installing vfox changes which executable the environment runs, which its
// settings say.
func TestAnEventOfTheInstallerReadsTheSettingsAgain(t *testing.T) {
	d := newDesktop(t)
	svc := paired(t, d)
	startRun(t, svc)
	waitFor(t, "the connection", func() bool { return svc.Status().Session == Paired && d.openStreams() == 1 })
	applied(t, d, svc)
	loaded(t, svc.Settings)
	before := d.count("/api/settings")
	d.emit(remote.EventInstaller)
	waitFor(t, "another read of the settings", func() bool {
		svc.Settings()
		return d.count("/api/settings") > before
	})
}
