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
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/vfoxinstall"
	"github.com/version-fox/vfox-plus/mygo/internal/fakeshells"
	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
)

const (
	installPage = "https://github.com/version-fox/vfox/releases/tag/v1.1.0"
	installPath = "/home/u/.local/bin/vfox"
	envBroken   = "container:aaaaaaaaaaaa"
	envLost     = "container:bbbbbbbbbbbb"
)

// serveInstaller answers where installing vfox stands on the computer.
func (fd *pairDesktop) serveInstaller(w http.ResponseWriter, r *http.Request) {
	fd.mu.Lock()
	defer fd.mu.Unlock()
	fd.serveInstallerLocked(w, r, remote.LocalEnvironment)
}

// serveInstallerLocked answers where installing vfox stands in environment, and
// takes the install of the release that is planned there, as the desktop does.
// fd.mu is held.
func (fd *pairDesktop) serveInstallerLocked(w http.ResponseWriter, r *http.Request, environment string) {
	current, ok := fd.installers[environment]
	if r.Method == http.MethodHead {
		fd.installerAsks = append(fd.installerAsks, environment)
		switch {
		case fd.installerStatus != 0:
			w.WriteHeader(fd.installerStatus)
		case !ok:
			w.WriteHeader(http.StatusNotFound)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
		return
	}
	if r.Method == http.MethodGet {
		fd.installerReads = append(fd.installerReads, environment+" "+r.URL.RawQuery)
		switch {
		case fd.installerStatus != 0:
			http.Error(w, "the test asked for this failure", fd.installerStatus)
		case fd.lookStatus != 0 && r.URL.Query().Get("refresh") == "true":
			http.Error(w, "the test asked for this failure of a look", fd.lookStatus)
		case !ok:
			http.NotFound(w, r)
		default:
			installWrite(w, http.StatusOK, current)
		}
		return
	}
	var request struct {
		Version string `json:"version"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil || !ok || current.Plan == nil || current.Plan.Version != request.Version {
		http.Error(w, "the release to install is not the one that was planned: look for it again", http.StatusConflict)
		return
	}
	fd.installs = append(fd.installs, environment+" "+request.Version)
	current.Phase = remote.InstallDownloading
	fd.installers[environment] = current
	installWrite(w, http.StatusAccepted, current)
}

func installWrite(w http.ResponseWriter, status int, installer remote.Installer) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(installer)
}

// setInstaller sets where installing vfox stands in environment.
func (fd *pairDesktop) setInstaller(environment string, installer remote.Installer) {
	fd.mu.Lock()
	defer fd.mu.Unlock()
	if fd.installers == nil {
		fd.installers = map[string]remote.Installer{}
	}
	fd.installers[environment] = installer
}

// set changes what the computer answers.
func (fd *pairDesktop) set(change func()) {
	fd.mu.Lock()
	defer fd.mu.Unlock()
	change()
}

// emit sends an event of kind of the environment, which "" names none of, to the
// stream of the phone.
func (fd *pairDesktop) emit(kind, environment string) {
	data := "{}"
	if environment != "" {
		data = `{"environment":` + strconv.Quote(environment) + `}`
	}
	fd.events <- [2]string{kind, data}
}

func (fd *pairDesktop) installed() []string {
	fd.mu.Lock()
	defer fd.mu.Unlock()
	return slices.Clone(fd.installs)
}

func (fd *pairDesktop) readsOfInstaller() []string {
	fd.mu.Lock()
	defer fd.mu.Unlock()
	return slices.Clone(fd.installerReads)
}

// asksOfInstaller are the environments that the phone asked whether vfox can be
// installed there.
func (fd *pairDesktop) asksOfInstaller() []string {
	fd.mu.Lock()
	defer fd.mu.Unlock()
	return slices.Clone(fd.installerAsks)
}

// installPlanned is an installer of an environment of goos whose vfox is
// availability, which waits for the person.
func installPlanned(goos, availability string) remote.Installer {
	var commands []remote.PackageCommand
	for _, command := range vfoxinstall.Commands(goos, func(string) bool { return true }) {
		commands = append(commands, remote.PackageCommand{Manager: command.Manager, Script: command.Script, Unsigned: command.Unsigned})
	}
	path := installPath
	if goos == "windows" {
		path = `C:\Users\someone\AppData\Local\Programs\vfox\vfox.exe`
	}
	return remote.Installer{
		Vfox: remote.VfoxStatus{Availability: availability}, Phase: remote.InstallPlanned,
		Plan: &remote.InstallPlan{Version: "1.1.0", Page: installPage, Path: path, Commands: commands},
	}
}

// installAt is installer in phase.
func installAt(installer remote.Installer, phase string) remote.Installer {
	installer.Phase = phase
	return installer
}

// installSaying is the message of key with the version and the path of the
// plan of an environment of Linux.
func installSaying(key string) string {
	return message(key, "version", "1.1.0", "path", installPath)
}

// installPaired is the window of a phone paired with fd, with its connection
// running.
func installPaired(t *testing.T, fd *pairDesktop, width, height int, options ...ui.TesterOptions) (*Root, *ui.Tester) {
	t.Helper()
	root := pairSavedRoot(t, fd.server.URL, fd.certificate, true)
	pairStartService(t, root)
	var o ui.TesterOptions
	if len(options) > 0 {
		o = options[0]
	}
	tt := ui.NewTesterWith(root.View, width, height, o)
	pairWaitUntil(t, tt, "the connection", func() bool { return root.Service().Status().Session == app.Paired })
	return root, tt
}

// installGone draws frames until text is gone, once the transitions are over.
func installGone(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	pairWaitUntil(t, tt, "the end of "+strconv.Quote(text), func() bool {
		settle(tt)
		return !hasText(tt, text)
	})
}

// A computer without vfox offers to install it in place of the tabs about vfox:
// the dialog says what goes where, installs once the person agrees, goes on when
// it is closed, and leads to the terminals when done.
func TestAComputerWithoutVfoxIsInstalledFromThePhone(t *testing.T) {
	fd := newPairDesktop(t)
	fd.greets = true
	fd.inventory = envInventory("", remote.AvailabilityNotFound, "")
	fd.shells = systemJSON(t, remote.Shells{Loaded: true, Shells: fakeshells.Of("linux")})
	fd.setInstaller(remote.LocalEnvironment, installPlanned("linux", remote.AvailabilityNotFound))
	root, tt := installPaired(t, fd, 480, 900)
	missing := i18n.TextIn(i18n.English, "vfoxMissingTitle")
	pairWaitFor(t, tt, missing)
	for _, tab := range []app.Tab{app.TabProjects, app.TabToolchain} {
		root.App().SelectTab(tab)
		tt.Frame()
		pairWaitFor(t, tt, missing)
		settle(tt)
		if !hasText(tt, tabTitle(tab)) || !hasText(tt, "Install vfox") || !hasText(tt, "Retry") || hasText(tt, "Add plugin") {
			t.Errorf("the tab %v of a computer without vfox shows %q", tab, tt.Texts())
		}
	}
	root.App().SelectTab(app.TabOverview)
	settle(tt)
	if hasText(tt, i18n.TextIn(i18n.English, "vfoxMissing")) {
		t.Errorf("the overview says twice that vfox is missing: %q", tt.Texts())
	}
	pairSavePicture(t, tt, "vfox-missing")
	envClick(t, tt, "Installation guide")
	if got := tt.OpenedURLs(); !slices.Equal(got, []string{vfoxGuide}) {
		t.Errorf("the guide opened %q", got)
	}

	envClick(t, tt, "Install vfox")
	plan := installSaying("installVfoxPlan")
	pairWaitFor(t, tt, plan)
	settle(tt)
	for _, text := range []string{"Or run in a terminal", "apt (its packages are not signed)", "brew install vfox", "Release page", "Cancel", "Install"} {
		if !hasText(tt, text) {
			t.Errorf("the plan has no %q; the frame shows %q", text, tt.Texts())
		}
	}
	if hasText(tt, installSaying("installVfoxInsteadOf")) || hasText(tt, i18n.TextIn(i18n.English, "installVfoxReplaces")) {
		t.Errorf("the plan says what does not apply: %q", tt.Texts())
	}
	pairSavePicture(t, tt, "install-planned")
	// The first command is that of Homebrew.
	brew := vfoxinstall.Commands("linux", func(program string) bool { return program == "brew" })[0].Script
	envClick(t, tt, i18n.TextIn(i18n.English, "copyCommand"))
	if got := tt.Clipboard(); got != brew {
		t.Errorf("the clipboard holds %q, want %q", got, brew)
	}
	systemTap(t, tt, "Release page")
	if got := tt.OpenedURLs(); !slices.Equal(got, []string{vfoxGuide, installPage}) {
		t.Errorf("the release page opened %q", got)
	}

	envClick(t, tt, "Install")
	pairWaitUntil(t, tt, "the install", func() bool { return slices.Equal(fd.installed(), []string{"local 1.1.0"}) })
	downloading := installSaying("installVfoxDownloading")
	pairWaitFor(t, tt, downloading)
	progress := 0.425
	half := installAt(installPlanned("linux", remote.AvailabilityNotFound), remote.InstallDownloading)
	half.Progress = &progress
	fd.setInstaller(remote.LocalEnvironment, half)
	fd.emit(remote.EventInstaller, "")
	pairWaitFor(t, tt, downloading+" 42%")
	settle(tt)
	if !hasText(tt, "Close") || hasText(tt, "Cancel") || hasText(tt, "Install") {
		t.Errorf("a download is closed, and not installed again: %q", tt.Texts())
	}
	pairSavePicture(t, tt, "install-downloading")

	// Closed, the install goes on; opened again, the dialog says where it is.
	envClick(t, tt, "Close")
	installGone(t, tt, downloading+" 42%")
	fd.setInstaller(remote.LocalEnvironment, installAt(half, remote.InstallWriting))
	envClick(t, tt, "Install vfox")
	pairWaitFor(t, tt, installSaying("installVfoxWriting"))
	if got := fd.installed(); len(got) != 1 {
		t.Errorf("installs %q", got)
	}

	done := installAt(half, remote.InstallDone)
	done.Vfox = remote.VfoxStatus{Availability: remote.AvailabilityReady, Version: "1.1.0"}
	fd.setInstaller(remote.LocalEnvironment, done)
	fd.set(func() { fd.inventory = installInventoryInUse(12) })
	fd.emit(remote.EventInstaller, "")
	fd.emit(remote.EventVfox, "")
	pairWaitFor(t, tt, installSaying("installVfoxDone"))
	pairWaitFor(t, tt, "vfox 1.1.0")
	settle(tt)
	for _, text := range []string{i18n.TextIn(i18n.English, "installVfoxActivate"), "Show terminals", "Close"} {
		if !hasText(tt, text) {
			t.Errorf("the end has no %q; the frame shows %q", text, tt.Texts())
		}
	}
	pairSavePicture(t, tt, "install-done")
	root.App().SelectTab(app.TabProjects)
	envClick(t, tt, "Show terminals")
	// The shells are below the 12 SDKs in use, out of view until scrolled to.
	shells := i18n.TextIn(i18n.English, "shellsTitle")
	inView := func() bool {
		r, ok := tt.Find(shells)
		return ok && r.Y > 0 && r.Y+r.H < 900-80
	}
	pairWaitUntil(t, tt, "the terminals in view", func() bool {
		settle(tt)
		return inView()
	})
	if root.App().Tab() != app.TabOverview || hasText(tt, installSaying("installVfoxDone")) {
		t.Errorf("the terminals are not shown on the overview: tab %v, %q", root.App().Tab(), tt.Texts())
	}
	pairSavePicture(t, tt, "install-terminals")
	// The phone scrolls there once: the person may scroll away.
	tt.Scroll(240, 450, 0, -2000)
	root.Service().Refresh()
	pairWaitUntil(t, tt, "the overview read again", func() bool {
		return !root.Service().Inventory().Loading() && !root.Service().Shells().Loading()
	})
	settle(tt)
	if inView() {
		r, _ := tt.Find(shells)
		t.Errorf("the overview scrolled to the terminals again: %v", r)
	}
}

// installInventoryInUse is the inventory of a computer with vfox 1.1.0 and n SDKs
// in use, which fill more than a window.
func installInventoryInUse(n int) string {
	sdks := make([]string, n)
	for i := range sdks {
		name := strconv.Quote("sdk" + strconv.Itoa(i))
		sdks[i] = `{"Name":` + name + `,"Versions":["1.0.0"],"Current":"1.0.0","HasCurrent":true}`
	}
	return `{"vfox":{"availability":"ready","version":"1.1.0"},"installed":{"loading":false,"value":[` + strings.Join(sdks, ",") + `]},` +
		`"registry":{"loading":false,"value":[]},"config":{"loading":false,"value":[]},"complete":true}`
}

// installEnvironments gives the computer distributions without vfox and with one
// that is too old, and containers whose vfox does not work: one that the computer
// reached, and one that it cannot reach.
func installEnvironments(fd *pairDesktop) *pairDesktop {
	fd.environments = []remote.Environment{
		{ID: remote.LocalEnvironment, Kind: remote.EnvironmentLocal, Running: true},
		{ID: envUbuntu, Kind: remote.EnvironmentWSL, Name: "Ubuntu", Running: true},
		{ID: envBroken, Kind: remote.EnvironmentContainer, Name: "api", Running: true},
		{ID: envLost, Kind: remote.EnvironmentContainer, Name: "db", Running: true},
		{ID: "wsl:Debian", Kind: remote.EnvironmentWSL, Name: "Debian", Running: true},
	}
	broken := func(activations string) string {
		return `{"vfox":{"availability":"broken","error":"exec /usr/local/lib/vfox/bin/vfox: exec format error"` + activations + `},` +
			`"installed":{"loading":false,"value":[]},"registry":{"loading":false,"value":[]},"config":{"loading":false,"value":[]},"complete":true}`
	}
	fd.inventories = map[string]string{
		envUbuntu:    envInventory("", remote.AvailabilityNotFound, ""),
		envBroken:    broken(`,"activations":[{"shell":"bash","name":"Bash","kind":"startup","command":"eval"}]`),
		envLost:      broken(""),
		"wsl:Debian": envInventory("1.0.13", remote.AvailabilityOutdated, "rust"),
	}
	for id, availability := range map[string]string{
		envUbuntu: remote.AvailabilityNotFound, envBroken: remote.AvailabilityBroken, "wsl:Debian": remote.AvailabilityOutdated,
	} {
		fd.setInstaller(id, installPlanned("linux", availability))
	}
	return fd
}

// Another environment without a vfox that can run offers to install it inside,
// where the computer reached it, and one with a vfox that is too old offers to
// update it from every tab.
func TestAnotherEnvironmentInstallsOrUpdatesItsVfox(t *testing.T) {
	fd := installEnvironments(newPairDesktop(t))
	root, tt := installPaired(t, fd, 480, 900)
	root.Service().SelectEnvironment(envUbuntu)
	root.App().SelectTab(app.TabToolchain)
	pairWaitFor(t, tt, "vfox is not installed in Ubuntu")
	pairWaitFor(t, tt, "Install vfox")
	if !hasText(tt, "Retry") {
		t.Errorf("the environment is not tried again: %q", tt.Texts())
	}
	pairSavePicture(t, tt, "environment-without-vfox")
	envClick(t, tt, "Install vfox")
	pairWaitFor(t, tt, installSaying("installVfoxPlan"))
	pairWaitFor(t, tt, message("installVfoxInsteadOf", "path", "/opt/vfox"))
	envClick(t, tt, "Install")
	pairWaitUntil(t, tt, "the install", func() bool { return slices.Equal(fd.installed(), []string{envUbuntu + " 1.1.0"}) })
	pairWaitFor(t, tt, installSaying("installVfoxDownloading"))
	done := installAt(installPlanned("linux", remote.AvailabilityReady), remote.InstallDone)
	fd.setInstaller(envUbuntu, done)
	// The events of another environment leave the dialog as it is.
	reads := len(fd.readsOfInstaller())
	fd.emit(remote.EventInstaller, "wsl:Debian")
	fd.emit(remote.EventInstaller, envUbuntu)
	pairWaitFor(t, tt, installSaying("installVfoxDone"))
	settle(tt)
	if hasText(tt, "Show terminals") || hasText(tt, i18n.TextIn(i18n.English, "installVfoxActivate")) {
		t.Errorf("a distribution is offered the terminals of the computer: %q", tt.Texts())
	}
	for _, read := range fd.readsOfInstaller()[reads:] {
		if !strings.HasPrefix(read, envUbuntu) {
			t.Errorf("an event of another environment read %q", read)
		}
	}
	envClick(t, tt, "Close")
	installGone(t, tt, installSaying("installVfoxDone"))

	root.Service().SelectEnvironment(envBroken)
	pairWaitFor(t, tt, "vfox does not work in api")
	pairWaitFor(t, tt, "Install vfox")
	pairSavePicture(t, tt, "environment-broken-vfox")
	root.Service().SelectEnvironment(envLost)
	pairWaitFor(t, tt, "vfox does not work in db")
	settle(tt)
	if hasText(tt, "Install vfox") || !hasText(tt, "Retry") {
		t.Errorf("an environment that is not reached shows %q", tt.Texts())
	}
	if slices.ContainsFunc(fd.readsOfInstaller(), func(read string) bool { return strings.HasPrefix(read, envLost) }) {
		t.Error("the installer of an environment that is not reached is read")
	}

	root.Service().SelectEnvironment("wsl:Debian")
	pairWaitFor(t, tt, "vfox 1.0.13 is older than 1.1.0: read only")
	for _, tab := range []app.Tab{app.TabOverview, app.TabToolchain, app.TabSettings} {
		root.App().SelectTab(tab)
		pairWaitFor(t, tt, "Update vfox")
	}
	root.App().SelectTab(app.TabOverview)
	settle(tt)
	pairSavePicture(t, tt, "environment-update-vfox")
	envClick(t, tt, "Update vfox")
	pairWaitFor(t, tt, installSaying("installVfoxPlan"))
	settle(tt)
	if !hasText(tt, "Update vfox") || hasText(tt, "Environments") {
		t.Errorf("the update opens %q", tt.Texts())
	}
	envClick(t, tt, "Install")
	pairWaitUntil(t, tt, "the update", func() bool { return len(fd.installed()) == 2 })
	if got := fd.installed()[1]; got != "wsl:Debian 1.1.0" {
		t.Errorf("installed %q", got)
	}
}

// A computer on its own whose vfox is too old is offered the update in the strip
// that says so, and its settings say nothing of another environment.
func TestAComputerWithAnOldVfoxUpdatesIt(t *testing.T) {
	fd := newPairDesktop(t)
	fd.inventory = envInventory("1.0.13", remote.AvailabilityOutdated, "go")
	fd.setInstaller(remote.LocalEnvironment, installPlanned("windows", remote.AvailabilityOutdated))
	_, tt := installPaired(t, fd, 480, 900)
	pairWaitFor(t, tt, "vfox 1.0.13 is older than 1.1.0: read only")
	envClick(t, tt, "Update vfox")
	pairWaitFor(t, tt, "winget install --id version-fox.vfox -e")
	settle(tt)
	if !hasText(tt, "scoop install vfox") || hasText(tt, "Environments") {
		t.Errorf("the update shows %q", tt.Texts())
	}
	envClick(t, tt, "Install")
	pairWaitUntil(t, tt, "the update", func() bool { return slices.Equal(fd.installed(), []string{"local 1.1.0"}) })
}

// An environment that the computer lists no longer takes its dialog with it.
func TestTheDialogOfAnEnvironmentThatIsGoneCloses(t *testing.T) {
	fd := installEnvironments(newPairDesktop(t))
	root, tt := installPaired(t, fd, 480, 900)
	root.Service().SelectEnvironment(envUbuntu)
	envClick(t, tt, "Install vfox")
	pairWaitFor(t, tt, installSaying("installVfoxPlan"))
	fd.set(func() { fd.environments = fd.environments[:1] })
	root.Service().Refresh()
	pairWaitFor(t, tt, i18n.TextIn(i18n.English, "envGone"))
	installGone(t, tt, installSaying("installVfoxPlan"))
}

// A computer with an older vfox+ installs nothing: the tabs say what they said.
func TestAnOlderComputerOffersNoInstallOfVfox(t *testing.T) {
	fd := installEnvironments(newPairDesktop(t))
	fd.set(func() {
		fd.installers = nil
		fd.inventory = envInventory("", remote.AvailabilityNotFound, "")
	})
	root, tt := installPaired(t, fd, 480, 900)
	asked := func(environment string) {
		t.Helper()
		pairWaitUntil(t, tt, "the question about "+environment, func() bool {
			return slices.Contains(fd.asksOfInstaller(), environment)
		})
		settle(tt)
		for _, text := range []string{"Install vfox", "Update vfox", i18n.TextIn(i18n.English, "vfoxMissingTitle")} {
			if hasText(tt, text) {
				t.Errorf("an older computer shows %q in %s: %q", text, environment, tt.Texts())
			}
		}
	}
	pairWaitFor(t, tt, i18n.TextIn(i18n.English, "vfoxMissing"))
	asked(remote.LocalEnvironment)
	root.Service().SelectEnvironment(envUbuntu)
	pairWaitFor(t, tt, "vfox is not installed in Ubuntu")
	asked(envUbuntu)
	if !hasText(tt, "Retry") {
		t.Errorf("the environment is not tried again: %q", tt.Texts())
	}
	root.Service().SelectEnvironment("wsl:Debian")
	pairWaitFor(t, tt, "vfox 1.0.13 is older than 1.1.0: read only")
	asked("wsl:Debian")
}

// What goes wrong is said, and tried again: a plan that changed meanwhile is read
// anew, a failed install is run again, and a look that failed looks again.
func TestAFailedInstallOfVfoxIsTriedAgain(t *testing.T) {
	fd := newPairDesktop(t)
	fd.greets = true
	fd.inventory = envInventory("", remote.AvailabilityNotFound, "")
	fd.setInstaller(remote.LocalEnvironment, installPlanned("linux", remote.AvailabilityNotFound))
	_, tt := installPaired(t, fd, 480, 900)
	envClick(t, tt, "Install vfox")
	pairWaitFor(t, tt, installSaying("installVfoxPlan"))

	// The computer planned another release meanwhile: the plan of now is shown,
	// with no message of a failure.
	newer := installPlanned("linux", remote.AvailabilityNotFound)
	newer.Plan.Version = "1.2.0"
	fd.setInstaller(remote.LocalEnvironment, newer)
	envClick(t, tt, "Install")
	pairWaitFor(t, tt, message("installVfoxPlan", "version", "1.2.0", "path", installPath))
	settle(tt)
	if got := fd.installed(); len(got) != 0 || hasText(tt, i18n.TextIn(i18n.English, "errRejected")) {
		t.Errorf("a conflict installed %q and shows %q", got, tt.Texts())
	}

	const reason = "installing vfox into /home/u/.local/bin/vfox: open /home/u/.local/bin/.vfox-plus-1: permission denied"
	failed := installAt(newer, remote.InstallFailed)
	failed.Error = reason
	fd.setInstaller(remote.LocalEnvironment, failed)
	fd.emit(remote.EventInstaller, "")
	pairWaitFor(t, tt, reason)
	settle(tt)
	for _, text := range []string{"brew install vfox", "Release page", "Close", "Retry"} {
		if !hasText(tt, text) {
			t.Errorf("a failure has no %q; the frame shows %q", text, tt.Texts())
		}
	}
	if hasText(tt, message("installVfoxPlan", "version", "1.2.0", "path", installPath)) {
		t.Errorf("a failure says the plan: %q", tt.Texts())
	}
	pairSavePicture(t, tt, "install-failed")
	envClick(t, tt, "Retry")
	pairWaitUntil(t, tt, "another install", func() bool { return slices.Equal(fd.installed(), []string{"local 1.2.0"}) })
	pairWaitFor(t, tt, message("installVfoxDownloading", "version", "1.2.0"))

	// A look that failed has no plan: Retry has the computer look again.
	lost := remote.Installer{
		Vfox: remote.VfoxStatus{Availability: remote.AvailabilityNotFound}, Phase: remote.InstallFailed,
		Error: "looking for the latest release of vfox: github api: 403 Forbidden",
	}
	fd.setInstaller(remote.LocalEnvironment, lost)
	fd.emit(remote.EventInstaller, "")
	pairWaitFor(t, tt, lost.Error)
	settle(tt)
	if hasText(tt, "Release page") {
		t.Errorf("a failure without a plan offers its release: %q", tt.Texts())
	}
	// A failure that comes while the dialog is open is not looked for again on its
	// own.
	if slices.Contains(fd.readsOfInstaller(), "local refresh=true") {
		t.Errorf("looked again unasked: %q", fd.readsOfInstaller())
	}
	fd.setInstaller(remote.LocalEnvironment, remote.Installer{Vfox: lost.Vfox, Phase: remote.InstallPlanning})
	envClick(t, tt, "Retry")
	pairWaitFor(t, tt, i18n.TextIn(i18n.English, "installVfoxLooking"))
	pairWaitUntil(t, tt, "another look", func() bool { return slices.Contains(fd.readsOfInstaller(), "local refresh=true") })
	pairSavePicture(t, tt, "install-looking")
}

// A look for a release that failed before the dialog opened is made again as it
// opens; a computer answers such a failure until it is asked to look again.
func TestALookThatFailedBeforeIsMadeAgainAsTheDialogOpens(t *testing.T) {
	fd := newPairDesktop(t)
	fd.greets = true
	fd.inventory = envInventory("", remote.AvailabilityNotFound, "")
	failed := remote.Installer{
		Vfox: remote.VfoxStatus{Availability: remote.AvailabilityNotFound}, Phase: remote.InstallFailed,
		Error: "looking for the latest release of vfox: github api: 403 Forbidden",
	}
	fd.setInstaller(remote.LocalEnvironment, failed)
	_, tt := installPaired(t, fd, 480, 900)
	envClick(t, tt, "Install vfox")
	pairWaitUntil(t, tt, "another look", func() bool { return slices.Contains(fd.readsOfInstaller(), "local refresh=true") })
	// The look fails again, which is said now: the dialog asked.
	pairWaitFor(t, tt, failed.Error)
	settle(tt)
	looks := func() int {
		return len(slices.DeleteFunc(fd.readsOfInstaller(), func(read string) bool { return read != "local refresh=true" }))
	}
	if !hasText(tt, "Retry") || looks() != 1 {
		t.Errorf("%d looks; the frame shows %q", looks(), tt.Texts())
	}
	fd.setInstaller(remote.LocalEnvironment, installPlanned("linux", remote.AvailabilityNotFound))
	envClick(t, tt, "Retry")
	pairWaitFor(t, tt, installSaying("installVfoxPlan"))
	if looks() != 2 {
		t.Errorf("%d looks, want 2", looks())
	}
}

// The dialog says that the computer did not answer, and asks again; and an
// install done before, which vfox did not outlive, is planned anew.
func TestTheInstallDialogAsksAgain(t *testing.T) {
	fd := newPairDesktop(t)
	fd.greets = true
	fd.inventory = envInventory("", remote.AvailabilityNotFound, "")
	done := installAt(installPlanned("linux", remote.AvailabilityNotFound), remote.InstallDone)
	fd.setInstaller(remote.LocalEnvironment, done)
	_, tt := installPaired(t, fd, 480, 900)
	pairWaitFor(t, tt, "Install vfox")
	fd.set(func() { fd.installerStatus = http.StatusInternalServerError })
	envClick(t, tt, "Install vfox")
	pairWaitFor(t, tt, "the test asked for this failure")
	settle(tt)
	if !hasText(tt, "Close") {
		t.Errorf("the dialog without an answer shows %q", tt.Texts())
	}
	// The look for the install done before fails too, and is tried again.
	fd.set(func() { fd.installerStatus, fd.lookStatus = 0, http.StatusBadGateway })
	looks := func() int {
		return len(slices.DeleteFunc(fd.readsOfInstaller(), func(read string) bool { return read != "local refresh=true" }))
	}
	envClick(t, tt, "Retry")
	pairWaitFor(t, tt, "the test asked for this failure of a look")
	if n := looks(); n != 1 {
		t.Errorf("%d looks for an install done before", n)
	}
	fd.set(func() { fd.lookStatus = 0 })
	settle(tt)
	envClick(t, tt, "Retry")
	pairWaitUntil(t, tt, "another look", func() bool { return looks() == 2 })
	// The computer answers its plan of now to the look.
	fd.setInstaller(remote.LocalEnvironment, installPlanned("linux", remote.AvailabilityNotFound))
	fd.emit(remote.EventInstaller, "")
	pairWaitFor(t, tt, installSaying("installVfoxPlan"))
	if n := looks(); n != 2 {
		t.Errorf("%d looks, want 2", n)
	}
}
