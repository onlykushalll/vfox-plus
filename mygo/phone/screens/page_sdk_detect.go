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

// What a plugin finds on the computer, which vfox can link, and the installs of its
// SDK that other tools made and that it does not report (remote.System.Outside): the
// part of an SDK's page that has no version installed, and the dialog that links one.

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// canDetect reports whether the computer can be asked what the plugin of the profile
// finds: a plugin that can look, in an environment whose vfox runs and is new enough
// (see environmentView.ready).
func (r *Root) canDetect(profile *remote.Profile) bool {
	return profile.CanDetect() && r.readEnvironments().ready()
}

// detectionOf is what the plugin name finds, which is asked for only where it can
// look, and whether it can: the computer may answer that it cannot, too.
func (r *Root) detectionOf(name string, canDetect bool) (app.Resource[remote.Detection], bool) {
	if !canDetect {
		return app.Resource[remote.Detection]{}, false
	}
	detection := r.service.Detection(name)
	found, loaded := detection.Value()
	return detection, !loaded || !found.Unsupported
}

// outsideOf are the installs of the plugin name that the SDKs of the system list and
// that the plugin does not report in detection.
func (r *Root) outsideOf(name string, detection app.Resource[remote.Detection]) []remote.OutsideInstall {
	system, _ := r.service.System().Value()
	found, _ := detection.Value()
	return outsideBesides(system, name, found.Found)
}

// outsideBesides are the installs of the plugin name among the SDKs of system whose
// folder none of found names.
func outsideBesides(system remote.System, name string, found []remote.Detected) []remote.OutsideInstall {
	var besides []remote.OutsideInstall
	for _, sdk := range system.Outside {
		if sdk.Plugin != name {
			continue
		}
		for _, install := range sdk.Installs {
			if !slices.ContainsFunc(found, func(d remote.Detected) bool { return samePath(d.Path, install.Path) }) {
				besides = append(besides, install)
			}
		}
	}
	return besides
}

// samePath reports whether two paths of the computer name one folder: they are
// written alike but for a separator at the end, and on Windows, whose paths begin
// with a drive or a share, whatever their case and separators.
func samePath(a, b string) bool {
	return comparedPath(a) == comparedPath(b)
}

// comparedPath is a path as samePath compares it.
func comparedPath(path string) string {
	if len(path) > 1 && path[1] == ':' || strings.HasPrefix(path, `\\`) {
		path = strings.ToLower(strings.ReplaceAll(path, "/", `\`))
		return strings.TrimRight(path, `\`)
	}
	if trimmed := strings.TrimRight(path, "/"); trimmed != "" {
		return trimmed
	}
	return path
}

// sdkNoVersions is what the page shows of a plugin with no version installed, which
// its tab counts: what the plugin finds on the computer, when it can look, and the
// installs of its SDK that it does not report; without either, the way to download
// one. It waits for the profile, which says whether the plugin can look.
func (r *Root) sdkNoVersions(k kit.Ctx, name string, profile app.Resource[*remote.Profile]) {
	value, loaded := profile.Value()
	if !loaded && profile.Err() == nil {
		sdkLoading(k)
		return
	}
	detection, looks := r.detectionOf(name, r.canDetect(value))
	besides := r.outsideOf(name, detection)
	if !looks && len(besides) == 0 {
		r.sdkDownloadFirst(k, name)
		return
	}
	loading, again := detection.Loading(), func() { r.service.RefreshDetection(name) }
	if !looks {
		// A plugin that cannot look has nothing to look with again: the computer looks
		// for the installs of every SDK.
		system := r.service.System()
		found, _ := system.Value()
		loading, again = system.Loading() || found.Scanning, r.service.RescanSystem
	}
	ui.Scroll(k.Context).Grow(1).Shrink(1).Children(func() {
		ui.Column(k.Context).Padding(0, 16, 16, 16).Gap(8).Children(func() {
			kit.GroupHeader(k, i18n.Text("foundHere"), func() {
				kit.IconButton(k, kit.IconButtonSpec{
					ID: "detectAgain", Icon: "refresh", Tooltip: i18n.Text("refresh"), Disabled: loading, OnClick: again,
				})
			})
			r.detected(k, name, detection, looks, besides, true, func() {})
		})
	})
}

// sdkDownloadFirst says that no version of the plugin is installed, and offers the
// versions that can be downloaded.
func (r *Root) sdkDownloadFirst(k kit.Ctx, name string) {
	statusView(k, kit.StatusSpec{
		Icon:  "install",
		Title: i18n.Text("noVersions"),
		Actions: []func(){func() {
			kit.Button(k, kit.ButtonSpec{
				ID:      "sdkDownload",
				Kind:    kit.TonalButton,
				Icon:    "install",
				Label:   i18n.Text("downloadTitle"),
				OnClick: func() { r.openDownload(name) },
			})
		}},
	})
}

// detected lists what the plugin name finds on the computer, where it looks, and the
// installs of besides, each with the button that links it, or says that the computer
// looks, that it found nothing, or why it cannot look. offerFolder adds the button
// that chooses a folder where nothing was found. done runs when a link was queued, and
// before the folder is chosen or the versions to download are shown.
func (r *Root) detected(
	k kit.Ctx, name string, detection app.Resource[remote.Detection], looks bool, besides []remote.OutsideInstall,
	offerFolder bool, done func(),
) {
	cs := k.Colors()
	env := k.Env
	found, loaded := detection.Value()
	rows := make([]kit.ListItemSpec, 0, len(found.Found)+len(besides))
	for _, install := range found.Found {
		rows = append(rows, r.detectedRow(k, name, install, done))
	}
	busy := r.systemBusy()
	for _, install := range besides {
		rows = append(rows, r.outsideRow(k, systemPick{plugin: name, added: true, install: install}, busy, done))
	}
	switch {
	case looks && !loaded && detection.Err() != nil:
		ui.Column(k.Context).Gap(8).Padding(0, 16).AlignItems(ui.Start).Children(func() {
			kit.Label(k, sdkErrorText(detection.Err()), kit.Type(kit.BodyMedium), cs.Error, kit.Breakable())
			kit.Button(k, kit.ButtonSpec{ID: "detectRetry", Kind: kit.TonalButton, Label: i18n.Text("retry"), OnClick: r.service.Refresh})
		})
	case looks && !loaded:
		ui.Row(k.Context).Gap(12).Padding(0, 16).AlignItems(ui.Center).Children(func() {
			kit.LoadingIndicator(k, kit.LoadingSpec{ID: "detecting", Size: 32, Label: i18n.Text("detecting")})
			kit.Label(k, i18n.Text("detecting"), kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Breakable()).Shrink(1)
		})
	case len(rows) == 0:
		ui.Column(k.Context).Gap(8).Padding(0, 16).AlignItems(ui.Start).Children(func() {
			none := "nothingFound"
			if !looks {
				none = "systemCannotLook"
			}
			kit.Label(k, i18n.Text(none), kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Breakable())
			if offerFolder {
				kit.Button(k, kit.ButtonSpec{
					ID: "chooseFolder", Kind: kit.TonalButton, Icon: "folder", Label: i18n.Text("chooseFolder"),
					OnClick: func() {
						done()
						r.availOpenLink(env, name)
					},
				})
			}
		})
	}
	if hasShared(besides) {
		systemSharedNote(k)
	}
	if len(rows) > 0 {
		kit.ListGroup(k, rows...)
	}
}

// detectedRow is the item of an SDK that the plugin name found: its version, its
// folder and what the plugin says about it, with the button that links it.
func (r *Root) detectedRow(k kit.Ctx, name string, install remote.Detected, done func()) kit.ListItemSpec {
	return kit.ListItemSpec{
		ID:   install.Version + " " + install.Path,
		Name: install.Version,
		TitleWidget: func(foreground ui.Color) {
			kit.Label(k, install.Version, kit.Type(kit.BodyLarge), foreground, kit.Monospace(), kit.Breakable())
		},
		Subtitle: sdkJoin(" · ", install.Path, install.Note),
		Trailing: func() {
			kit.Button(k, kit.ButtonSpec{
				ID: "linkFound", Kind: kit.TonalButton, Label: i18n.Text("link"),
				OnClick: func() {
					r.linkPicks([]systemPick{{plugin: name, added: true, install: remote.OutsideInstall{
						Version: install.Version, Name: install.Version, Path: install.Path,
						Sources: []remote.InstallSource{{ID: sourcePlugin}},
					}}}, "")
					done()
				},
			})
		},
	}
}

// outsideRow is the item of an install of a plugin that it does not report, on its
// page: as the SDKs of the system list it, with the button that links it, or that
// installs its version with vfox instead.
func (r *Root) outsideRow(k kit.Ctx, pick systemPick, busy systemBusy, done func()) kit.ListItemSpec {
	item := outsideItem(k, pick.install)
	item.ID = "outside/" + pick.install.Path
	// A long button goes under the text, which it would squeeze beside it.
	item.Wrap = pick.install.Shared
	item.Trailing = func() {
		r.outsideAction(k, pick, busy, func() {
			r.linkPicks([]systemPick{pick}, "")
			done()
		}, done)
	}
	return item
}

// openLinkDialog opens the dialog that links an SDK which is on the computer already:
// what the plugin finds there and the installs of its SDK that it does not report,
// and the way to choose a folder. A plugin that cannot look, without any of those,
// goes to the folder at once.
func (r *Root) openLinkDialog(name string) {
	profile, _ := r.service.Profile(name).Value()
	if !r.canDetect(profile) && len(r.outsideOf(name, app.Resource[remote.Detection]{})) == 0 {
		r.availOpenLink(r.env, name)
		return
	}
	r.env.ShowDialog("linkOne/"+name, func(c kit.Ctx, close func()) kit.DialogSpec {
		profile, _ := r.service.Profile(name).Value()
		detection, looks := r.detectionOf(name, r.canDetect(profile))
		return kit.DialogSpec{
			Icon:  "link",
			Title: i18n.Text("linkOneTitle"),
			Content: func() {
				// The list takes the width of the dialog, which otherwise fits its
				// widest row.
				ui.Scroll(c.Context).Width(kit.DialogContentWidth(c, 0)).MaxHeight(360).Children(func() {
					ui.Column(c.Context).Children(func() {
						r.detected(c, name, detection, looks, r.outsideOf(name, detection), false, close)
					})
				})
			},
			Actions: []func(){
				func() {
					kit.Button(c, kit.ButtonSpec{
						ID: "dialogChooseFolder", Kind: kit.TextButton, Label: i18n.Text("chooseFolder"),
						OnClick: func() {
							close()
							r.availOpenLink(c.Env, name)
						},
					})
				},
				func() {
					kit.Button(c, kit.ButtonSpec{ID: "close", Kind: kit.TextButton, Label: i18n.Text("close"), OnClick: close})
				},
			},
		}
	})
}
