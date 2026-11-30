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

// What a plugin finds on the computer, which vfox can link: the part of an SDK's page
// that has no version installed, and the dialog that links one.

import (
	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// canDetect reports whether the computer can be asked what the plugin of the profile
// finds: a plugin that can look, in an environment whose vfox is new enough.
func (r *Root) canDetect(profile *remote.Profile) bool {
	return profile.CanDetect() && !r.readEnvironments().outdated()
}

// sdkNoVersions is what the page shows of a plugin with no version installed, which
// its tab counts: what the plugin finds on the computer, when it can look, and
// otherwise the way to download one. It waits for the profile, which says whether the
// plugin can look.
func (r *Root) sdkNoVersions(k kit.Ctx, name string, profile app.Resource[*remote.Profile]) {
	value, loaded := profile.Value()
	if !loaded && profile.Err() == nil {
		sdkLoading(k)
		return
	}
	if !r.canDetect(value) {
		r.sdkDownloadFirst(k, name)
		return
	}
	detection := r.service.Detection(name)
	if found, ok := detection.Value(); ok && found.Unsupported {
		r.sdkDownloadFirst(k, name)
		return
	}
	ui.Scroll(k.Context).Grow(1).Shrink(1).Children(func() {
		ui.Column(k.Context).Padding(0, 16, 16, 16).Gap(8).Children(func() {
			kit.GroupHeader(k, i18n.Text("foundHere"), func() {
				kit.IconButton(k, kit.IconButtonSpec{
					ID: "detectAgain", Icon: "refresh", Tooltip: i18n.Text("refresh"), Disabled: detection.Loading(),
					OnClick: func() { r.service.RefreshDetection(name) },
				})
			})
			r.detected(k, name, detection, true, func() {})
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

// detected lists what the plugin name finds on the computer, each with the button
// that links it, or says that the computer looks, that it found nothing, or why it
// cannot look. offerFolder adds the button that chooses a folder where nothing was
// found. done runs when a link was queued, and before the folder is chosen.
func (r *Root) detected(k kit.Ctx, name string, detection app.Resource[remote.Detection], offerFolder bool, done func()) {
	cs := k.Colors()
	env := k.Env
	found, loaded := detection.Value()
	switch {
	case !loaded && detection.Err() != nil:
		ui.Column(k.Context).Gap(8).Padding(0, 16).AlignItems(ui.Start).Children(func() {
			kit.Label(k, sdkErrorText(detection.Err()), kit.Type(kit.BodyMedium), cs.Error, kit.Breakable())
			kit.Button(k, kit.ButtonSpec{ID: "detectRetry", Kind: kit.TonalButton, Label: i18n.Text("retry"), OnClick: r.service.Refresh})
		})
	case !loaded:
		ui.Row(k.Context).Gap(12).Padding(0, 16).AlignItems(ui.Center).Children(func() {
			kit.LoadingIndicator(k, kit.LoadingSpec{ID: "detecting", Size: 32, Label: i18n.Text("detecting")})
			kit.Label(k, i18n.Text("detecting"), kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Breakable()).Shrink(1)
		})
	case len(found.Found) == 0:
		ui.Column(k.Context).Gap(8).Padding(0, 16).AlignItems(ui.Start).Children(func() {
			none := "nothingFound"
			if found.Unsupported {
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
	default:
		rows := make([]kit.ListItemSpec, 0, len(found.Found))
		for _, install := range found.Found {
			rows = append(rows, r.detectedRow(k, name, install, done))
		}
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
					r.runTask(remote.TaskRequest{Operation: remote.RequestLink, Sdk: name, Version: install.Version, Path: install.Path})
					done()
				},
			})
		},
	}
}

// openLinkDialog opens the dialog that links an SDK which is on the computer already:
// what the plugin finds there, and the way to choose a folder. A plugin that cannot
// look goes to the folder at once.
func (r *Root) openLinkDialog(name string) {
	profile, _ := r.service.Profile(name).Value()
	if !r.canDetect(profile) {
		r.availOpenLink(r.env, name)
		return
	}
	r.env.ShowDialog("linkOne/"+name, func(c kit.Ctx, close func()) kit.DialogSpec {
		detection := r.service.Detection(name)
		return kit.DialogSpec{
			Icon:  "link",
			Title: i18n.Text("linkOneTitle"),
			Content: func() {
				// The list takes the width of the dialog, which otherwise fits its
				// widest row.
				ui.Scroll(c.Context).Width(kit.DialogContentWidth(c, 0)).MaxHeight(360).Children(func() {
					ui.Column(c.Context).Children(func() {
						r.detected(c, name, detection, false, close)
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
