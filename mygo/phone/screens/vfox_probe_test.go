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
	"net/http"
	"path"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
)

// withPlugins answers the routes of the plugins while the test gave them a
// profile, fd.profile, which has them know no aliases, versions or installs to
// find; and leaves every other request to next.
func (fd *pairDesktop) withPlugins(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fd.mu.Lock()
		profile := fd.profile
		fd.mu.Unlock()
		if profile == "" || !strings.HasPrefix(r.URL.Path, "/api/sdks/") {
			next.ServeHTTP(w, r)
			return
		}
		switch path.Base(r.URL.Path) {
		case "profile":
			pairWriteJSON(w, profile)
		case "aliases", "detect":
			fd.mu.Lock()
			fd.probeLocked(r.URL.Path)
			fd.mu.Unlock()
			pairWriteJSON(w, `[]`)
		case "versions":
			pairWriteJSON(w, `[]`)
		default:
			pairWriteJSON(w, `{}`)
		}
	})
}

// probeLocked takes a request, to route, for what a vfox that does not run is
// checked for. fd.mu is held.
func (fd *pairDesktop) probeLocked(route string) {
	fd.probes = append(fd.probes, route)
	if fd.probed != nil {
		fd.probed()
	}
	if fd.checksAgain {
		// As the computer tells that it checked: an event of vfox.
		select {
		case fd.events <- [2]string{remote.EventVfox, "{}"}:
		default:
		}
	}
}

func (fd *pairDesktop) probesMade() []string {
	fd.mu.Lock()
	defer fd.mu.Unlock()
	return slices.Clone(fd.probes)
}

// installStay draws frames for a moment, as a window does as events come: long
// enough for a loop of requests and events to show.
func installStay(tt *ui.Tester) {
	for end := time.Now().Add(300 * time.Millisecond); time.Now().Before(end); {
		time.Sleep(5 * time.Millisecond)
		tt.Frame()
	}
}

// installInventoryWithoutVfox is the inventory of a computer without vfox, which
// still lists the plugins that it knew: go with a version, and java with none.
const installInventoryWithoutVfox = `{"vfox":{"availability":"notFound"},"installed":{"loading":false,"value":[` +
	`{"Name":"go","Versions":["1.22.0"],"Current":"1.22.0","HasCurrent":true},{"Name":"java","Versions":[]}]},` +
	`"registry":{"loading":false,"value":[]},"config":{"loading":false,"value":[]},"complete":true}`

// A vfox that was installed by hand on the computer is noticed once the person
// asks: Retry has the computer look for its environments again, which checks its
// vfox again, and on an older computer, whose status offers no install, checking
// the health does, once, as the refresh button of the overview does.
func TestAVfoxInstalledByHandIsNoticed(t *testing.T) {
	for name, c := range map[string]struct {
		installs bool
		button   string
	}{
		"an older computer":             {false, "Check health"},
		"an older computer, read again": {false, "Refresh"},
		"a computer that installs vfox": {true, "Retry"},
	} {
		t.Run(name, func(t *testing.T) {
			fd := newPairDesktop(t)
			fd.greets = true
			fd.checksAgain = true
			fd.inventory = installInventoryWithoutVfox
			fd.environments = []remote.Environment{{ID: remote.LocalEnvironment, Kind: remote.EnvironmentLocal, Running: true}}
			// The computer finds the vfox as it checks again.
			found := func() {
				fd.inventory, fd.checksAgain = pairTestInventory, false
				fd.probed, fd.refreshed = nil, nil
				fd.events <- [2]string{remote.EventVfox, "{}"}
			}
			if c.installs {
				fd.setInstaller(remote.LocalEnvironment, installPlanned("linux", remote.AvailabilityNotFound))
				fd.refreshed = found
			} else {
				fd.probed = found
			}
			_, tt := installPaired(t, fd, 480, 900)
			if c.installs {
				pairWaitFor(t, tt, "Install vfox")
			} else {
				pairWaitFor(t, tt, "Check health")
			}
			installStay(tt)
			if probes := fd.probesMade(); len(probes) != 0 {
				t.Fatalf("asked %q before the person did", probes)
			}
			envClick(t, tt, c.button)
			pairWaitFor(t, tt, "vfox 0.6.0")
			installStay(tt)
			// The person's check, where it is one, and the health of the vfox that
			// runs, read again at most once for each thing that told of it.
			if probes := fd.probesMade(); len(probes) > 4 {
				t.Errorf("asked %d times: %q", len(probes), probes)
			}
			if hasText(tt, "Install vfox") {
				t.Errorf("the computer still offers to install vfox: %q", tt.Texts())
			}
		})
	}
}

// A computer whose vfox does not run checks it again each time it is asked for
// its health, the aliases or what a plugin finds, and tells of it: the phone asks
// for none of them on its own, which it would do again and again, without end.
func TestAVfoxThatDoesNotRunIsNotAskedWhatNeedsIt(t *testing.T) {
	for name, installs := range map[string]bool{"an older computer": false, "a computer that installs vfox": true} {
		t.Run(name, func(t *testing.T) {
			fd := newPairDesktop(t)
			fd.greets = true
			fd.checksAgain = true
			fd.profile = `{"plugin":"java","capabilities":{"detect":true}}`
			fd.inventory = installInventoryWithoutVfox
			if installs {
				fd.setInstaller(remote.LocalEnvironment, installPlanned("linux", remote.AvailabilityNotFound))
			}
			root, tt := installPaired(t, fd, 480, 900)
			pairWaitUntil(t, tt, "the inventory", func() bool {
				inventory, loaded := root.Service().Inventory().Value()
				return loaded && inventory.Vfox.Availability == remote.AvailabilityNotFound
			})
			installStay(tt)
			// The pages of the plugins: the versions of one, what the other finds, and
			// the options with the aliases.
			for _, sdk := range []string{"go", "java"} {
				root.App().Push(app.Page{Kind: app.PageSDK, Name: sdk})
				settle(tt)
				installStay(tt)
				envClick(t, tt, i18n.TextIn(i18n.English, "optionsTab"))
				installStay(tt)
				root.App().Pop()
				settle(tt)
			}
			if probes := fd.probesMade(); len(probes) != 0 {
				t.Errorf("a computer without vfox is asked %d times, for %q first", len(probes), probes[0])
			}
		})
	}
}
