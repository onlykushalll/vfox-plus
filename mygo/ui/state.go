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

	"github.com/version-fox/vfox-plus/mygo/assets"
	"github.com/version-fox/vfox-plus/mygo/core/update"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// pageStates is what the pages remember while the user moves between them.
type pageStates struct {
	sdksQuery string
	sdksList  mui.ListState
	detail    *detailState
	// detailWidth is the width in dp that the details of a plugin are built in.
	detailWidth float32

	pluginsRequested bool
	pluginsQuery     string
	pluginsFilter    string
	pluginsList      mui.ListState

	tasksList mui.ListState
	// dock is the news that the task dock said last, which it goes on saying while
	// it closes.
	dock *dockNews

	// sshDetails is the SSH host whose page shows what ssh said, if one does.
	sshDetails string

	// openShell is the shell whose activation the overview shows, if one is open.
	openShell string
	// moreShells is whether the overview shows the shells that the environment
	// lacks, which are folded away at first.
	moreShells bool
	// allFindings is whether the overview shows every finding of vfox, not only
	// the first ones.
	allFindings bool

	// systemSelected are the SDKs of the system that are selected, by their key.
	systemSelected map[string]bool
	// systemSource is the source whose installs the page of the SDKs of the system
	// shows, empty for all, and systemAllSources whether its filter shows every
	// source.
	systemSource     string
	systemAllSources bool

	configRequested  bool
	configFields     map[string]*configField
	environmentReady bool
	environmentText  string
	environmentError string

	// portReady says that portText was filled with the port of the settings, which was portSeen.
	portReady bool
	portSeen  int
	portText  string
	// publicAddressReady says that publicAddressText was filled with the address of the settings.
	publicAddressReady bool
	publicAddressSeen  string
	publicAddressText  string
	// publishing says that the tunnel program is being downloaded or the
	// tunnel started.
	publishing bool
	// pairing is the link and the code that the dialog of the pairing shows.
	pairing *pairingState

	updateMirrorReady bool
	updateMirrorText  string
	updateChecking    bool
	updateChecked     bool
	updateError       string
	updateRelease     update.Release
	updateHasRelease  bool
	updateDownloading bool
	updateProgress    float64
	updatePath        string

	licenses []string
}

// resetEnvironmentPages forgets what the pages remember of the environment that
// they showed: another one has other plugins, configuration and shells.
func (a *App) resetEnvironmentPages() {
	if a.pages.detail != nil {
		a.pages.detail.dispose()
		a.pages.detail = nil
	}
	p := &a.pages
	p.sdksQuery, p.sdksList = "", mui.ListState{}
	a.shell.selectedProject = ""
	p.pluginsRequested, p.pluginsQuery, p.pluginsFilter, p.pluginsList = false, "", "", mui.ListState{}
	p.openShell, p.moreShells, p.systemSelected, p.systemSource, p.systemAllSources, p.sshDetails = "", false, nil, "", false, ""
	p.configRequested, p.configFields = false, nil
	p.environmentReady, p.environmentText, p.environmentError = false, "", ""
}

// licenseChunk is how many lines of the licenses are one item of the list that
// shows them.
const licenseChunk = 40

// showLicenses opens the licenses of everything the application is built from.
func (a *App) showLicenses() {
	if a.pages.licenses == nil {
		content, err := assets.Files.ReadFile("licenses.txt")
		if err != nil {
			a.notify(describeError(err))
			return
		}
		lines := strings.Split(strings.ReplaceAll(string(content), "\r", ""), "\n")
		for start := 0; start < len(lines); start += licenseChunk {
			end := min(start+licenseChunk, len(lines))
			a.pages.licenses = append(a.pages.licenses, strings.Join(lines[start:end], "\n"))
		}
	}
	chunks := a.pages.licenses
	var list mui.ListState
	a.env.ShowDialog("licenses", func(k kit.Ctx, closeDialog func()) kit.DialogSpec {
		cs := k.Colors()
		style := kit.Type(kit.BodySmall)
		list.Key = func(i int) any { return i }
		return kit.DialogSpec{
			Title: a.T("aboutLicenses"), MaxWidth: 760, Tall: true,
			Content: func() {
				mui.List(k.Context, &list, len(chunks), func(i int) {
					kit.Label(k, chunks[i], style, cs.OnSurfaceVariant, kit.Selectable(), kit.Monospace())
				}).Grow(1)
			},
			Actions: []func(){func() {
				kit.Button(k, kit.ButtonSpec{ID: "close", Kind: kit.TextButton, Label: a.T("actionClose"), OnClick: closeDialog})
			}},
		}
	})
}
