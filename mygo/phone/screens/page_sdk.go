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
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// The tabs of the page of an SDK.
const (
	sdkTabVersions = "versions"
	sdkTabOptions  = "options"
)

// sdkPage is the page of an SDK: its header, the button that adds a version, and the
// versions that are installed, or, in a second tab, the options of the plugin, which
// only a plugin with a profile has. This file holds the page, its header and the
// button; the tabs are in page_sdk_versions.go, page_sdk_options.go and
// page_sdk_dialogs.go, and what the plugin finds on the computer is in
// page_sdk_detect.go. The name and the way back are the bar of the page (pageScreen
// in pages.go), which the window draws, or the system draws in its own stack of
// screens.
func (r *Root) sdkPage(k kit.Ctx, page app.Page) {
	column := ui.Column(k.Context).Fill()
	tab := ui.Local(column, "sdkTab", func() string { return sdkTabVersions })
	column.Children(func() {
		profile := r.service.Profile(page.Name)
		options := sdkHasOptions(profile)
		if *tab == sdkTabOptions && !options {
			*tab = sdkTabVersions
		}
		r.sdkHeader(k, page.Name)
		r.sdkAddButton(k, page.Name, profile)
		r.sdkTabs(k, page.Name, tab, options)
		ui.Column(k.Context).Grow(1).Shrink(1).Children(func() {
			if *tab == sdkTabOptions {
				r.sdkOptionsTab(k, page.Name, profile)
				return
			}
			r.sdkVersionsTab(k, page.Name, profile)
		})
	})
}

// sdkHasOptions reports whether the page has an options tab, which a plugin with a
// profile has. While the profile loads the tab is not there yet. When the computer
// could not answer, the tab is there, so that it can say so and ask again.
func sdkHasOptions(profile app.Resource[*remote.Profile]) bool {
	value, loaded := profile.Value()
	if loaded {
		return value != nil
	}
	return profile.Err() != nil
}

// sdkHeader is the top of the page: the version in use, the description of the
// plugin, the button that updates the plugin, its homepage when it has one, and the
// menu, which holds the homepage and the removal of the plugin. The menu's removal
// asks first.
func (r *Root) sdkHeader(k kit.Ctx, name string) {
	cs := k.Colors()
	info, _ := r.service.Info(name).Value()
	inv, loaded := r.service.Inventory().Value()
	sdk, installed := sdkFindInstalled(inv.Installed.Value, name)
	services := k.Services()
	homepage := info.Homepage
	openHomepage := func() { r.sdkOpenLink(services, homepage) }
	var menu []kit.MenuItem
	if homepage != "" {
		menu = append(menu, kit.MenuItem{Label: i18n.Text("homepageOpen"), Icon: "openInNew", OnClick: openHomepage})
	}
	menu = append(menu, kit.MenuItem{
		Label:   i18n.Text("remove"),
		Icon:    "removePlugin",
		Danger:  true,
		OnClick: func() { r.sdkConfirmRemove(name) },
	})
	ui.Column(k.Context).Padding(12, 16, 0, 16).Gap(8).Children(func() {
		headerRow(k, func() {
			sdkAvatar(k, name, 44)
			headerText(k, "", func() {
				ui.Row(k.Context).Gap(8).GapY(4).Wrap().AlignItems(ui.Center).Children(func() {
					switch {
					case !loaded:
					case installed && sdk.HasCurrent:
						kit.Label(k, i18n.Text("active"), kit.Type(kit.BodyMedium), cs.OnSurfaceVariant)
						kit.Tag(k, kit.TagSpec{Label: sdk.Current, Emphasized: true})
					default:
						kit.Label(k, i18n.Text("activeEmpty"), kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Breakable())
					}
				})
			})
			headerActions(k, func() {
				kit.IconButton(k, kit.IconButtonSpec{
					ID:      "sdkUpdate",
					Icon:    "update",
					Tooltip: i18n.Text("update"),
					OnClick: func() { r.runTask(remote.TaskRequest{Operation: remote.RequestUpdate, Sdk: name}) },
				})
				if homepage != "" {
					kit.IconButton(k, kit.IconButtonSpec{
						ID:      "sdkHomepage",
						Icon:    "openInNew",
						Tooltip: i18n.Text("homepage"),
						OnClick: openHomepage,
					})
				}
				kit.IconButton(k, kit.IconButtonSpec{
					ID:      "sdkMenu",
					Icon:    "more",
					Tooltip: i18n.Text("actions"),
					Menu:    menu,
				})
			})
		})
		if info.Description != "" {
			kit.Label(k, info.Description, kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Lines(3), kit.Breakable())
		}
	})
}

// sdkAddButton is the main action of the page, adding a version: it opens the versions
// that can be downloaded, and its menu offers that, linking an SDK that is on the
// computer already, and installing a version by its name.
func (r *Root) sdkAddButton(k kit.Ctx, name string, profile app.Resource[*remote.Profile]) {
	env := k.Env
	value, loaded := profile.Value()
	if loaded && !r.canDetect(value) {
		// Linking an SDK that is on the computer lists the installs that the computer
		// finds besides those of vfox, which are read for the menu to open with.
		r.service.System()
	}
	download := func() { r.openDownload(name) }
	ui.Row(k.Context).Padding(8, 16, 4, 16).Children(func() {
		kit.SplitButton(k, kit.SplitButtonSpec{
			ID:          "addVersion",
			Label:       i18n.Text("addVersion"),
			Icon:        "add",
			Filled:      true,
			OnClick:     download,
			MenuTooltip: i18n.Text("moreWays"),
			Items: []kit.MenuItem{
				{Label: i18n.Text("downloadVersion"), Icon: "install", OnClick: download},
				{Label: i18n.Text("linkOne"), Icon: "link", OnClick: func() { r.openLinkDialog(name) }},
				{Label: i18n.Text("installByName"), Icon: "terminal", OnClick: func() { r.availOpenInstallName(env, name, value, "") }},
			},
		})
	})
}

// openDownload shows the versions of the plugin name that can be downloaded, above the
// page shown.
func (r *Root) openDownload(name string) {
	r.app.Push(app.Page{Kind: app.PageDownload, Name: name})
}

// sdkTabs is the choice of the tab. The tab of the versions counts those that are
// installed, once the computer has answered; the options tab is there when the plugin
// has options. A plugin without options has no choice, and its versions have a title.
func (r *Root) sdkTabs(k kit.Ctx, name string, tab *string, options bool) {
	label := i18n.Text("versionsN")
	if inv, loaded := r.service.Inventory().Value(); loaded {
		sdk, _ := sdkFindInstalled(inv.Installed.Value, name)
		label = strings.ReplaceAll(i18n.Text("versionsTab"), "{n}", strconv.Itoa(len(sdk.Versions)))
	}
	if !options {
		ui.Column(k.Context).Padding(0, 16, 0, 16).Children(func() {
			kit.GroupHeader(k, label, nil)
		})
		return
	}
	width, _ := k.Size()
	ui.Row(k.Context).Padding(4, 16, 8, 16).Children(func() {
		kit.ButtonGroup(k, kit.ButtonGroupSpec{
			ID: "sdkTabs",
			Segments: []kit.Segment{
				{Value: sdkTabVersions, Label: label, Icon: "storage"},
				{Value: sdkTabOptions, Label: i18n.Text("optionsTab"), Icon: "options"},
			},
			Selected: *tab,
			OnSelect: func(value string) { *tab = value },
			MaxWidth: width - 32,
			Collapse: true,
		})
	})
}
