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

// The versions of an SDK's page: one row for each version that is installed, with
// where it comes from, and the tags of its use, of what it is and of its aliases.

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// sdkVersionsTab lists the versions of the plugin that are installed, a page at a
// time, or what to do when there is none (see sdkNoVersions). The versions are the
// plugin's in the inventory; where each comes from, its aliases and the projects that
// use it are read as well, and are added to the rows when they arrive.
func (r *Root) sdkVersionsTab(k kit.Ctx, name string, profile app.Resource[*remote.Profile]) {
	column := ui.Column(k.Context).Grow(1).Shrink(1)
	limit := ui.Local(column, "sdkVersionsLimit", func() int { return sdkPageSize })
	column.Children(func() {
		r.sdkInventory(k, func(inv remote.Inventory) {
			sdk, _ := sdkFindInstalled(inv.Installed.Value, name)
			if len(sdk.Versions) == 0 {
				r.sdkNoVersions(k, name, profile)
				return
			}
			r.sdkVersions(k, name, sdk, limit)
		})
	})
}

// sdkVersions is the list of the installed versions of the plugin name, the first
// page of them, with the button that shows more.
func (r *Root) sdkVersions(k kit.Ctx, name string, sdk remote.InstalledSdk, limit *int) {
	// A vfox that does not run is not asked (see environmentView.ready).
	var aliases []remote.VersionAlias
	if r.readEnvironments().runs() {
		aliases, _ = r.service.Aliases(name).Value()
	}
	profile, _ := r.service.Profile(name).Value()
	projects, _ := r.service.Projects().Value()
	chinese := sdkChinese()
	shown := min(*limit, len(sdk.Versions))
	rows := make([]kit.ListItemSpec, 0, shown)
	for _, version := range sdk.Versions[:shown] {
		var parts string
		if profile != nil {
			parts = sdkPartsLine(profile.Installed[version], chinese)
		}
		marks := sdk.Marks[version]
		current := sdk.HasCurrent && sdk.Current == version
		tags := sdkVersionTags(name, version, current, marks, aliases, projects.Projects)
		rows = append(rows, r.sdkVersionRow(k, name, version, current, marks.LinkedTo != "", sdkJoin(" · ", parts, marks.LinkedTo), tags))
	}
	ui.Scroll(k.Context).Grow(1).Shrink(1).Children(func() {
		ui.Column(k.Context).Padding(0, 16, 16, 16).Children(func() {
			kit.ListGroup(k, rows...)
			if shown < len(sdk.Versions) {
				sdkShowMore(k, "sdkVersions", len(sdk.Versions)-shown, limit)
			}
		})
	})
}

// sdkVersionTags are the tags of an installed version of the plugin name: that it is
// the global one, each project that uses it, that it is a link or a copy of another
// version, and its aliases.
func sdkVersionTags(name, version string, current bool, marks remote.VersionMarks, aliases []remote.VersionAlias,
	projects []remote.Project,
) []kit.TagSpec {
	var tags []kit.TagSpec
	if current {
		tags = append(tags, kit.TagSpec{Label: i18n.Text("tagGlobal"), Emphasized: true})
	}
	for _, project := range projects {
		for _, tool := range project.Tools {
			if tool.Sdk == name && tool.Current == version {
				tags = append(tags, kit.TagSpec{Label: strings.ReplaceAll(i18n.Text("tagInProject"), "{project}", project.Name)})
				break
			}
		}
	}
	if marks.LinkedTo != "" {
		tags = append(tags, kit.TagSpec{Label: i18n.Text("tagLinked"), Icon: "link"})
	}
	if marks.CopyOf != "" {
		tags = append(tags, kit.TagSpec{Label: strings.ReplaceAll(i18n.Text("tagCopyOf"), "{version}", marks.CopyOf)})
	}
	for _, alias := range sdkAliasesOf(marks, aliases, name, version) {
		tags = append(tags, kit.TagSpec{Label: "@" + alias})
	}
	return tags
}

// sdkVersionRow is the row of one installed version: the version with its tags, and a
// second line with its source, its flavours and the directory that a linked version
// points to. Its actions are a button that sets the version as the global one (not
// offered for the global one already), and a menu with reinstalling, naming an alias
// and uninstalling.
func (r *Root) sdkVersionRow(k kit.Ctx, name, version string, current, linked bool, detail string, tags []kit.TagSpec) kit.ListItemSpec {
	menu := []kit.MenuItem{{
		Label: i18n.Text("versionReinstall"),
		Icon:  "refresh",
		OnClick: func() {
			r.runTask(remote.TaskRequest{Operation: remote.RequestInstall, Sdk: name, Version: version, Reinstall: true})
		},
	}}
	// vfox replaces no linked version: what it points to is not vfox's.
	if linked {
		menu = nil
	}
	menu = append(menu,
		kit.MenuItem{
			Label:   i18n.Text("aliasSet"),
			Icon:    "alias",
			OnClick: func() { r.sdkOpenAlias(name, version) },
		},
		kit.MenuItem{
			Label:   i18n.Text("uninstall"),
			Icon:    "uninstall",
			Danger:  true,
			OnClick: func() { r.sdkConfirmUninstall(name, version) },
		})
	return kit.ListItemSpec{
		ID:       version,
		Name:     version,
		Subtitle: detail,
		TitleWidget: func(foreground ui.Color) {
			ui.Row(k.Context).Gap(8).GapY(4).AlignItems(ui.Center).Wrap().Children(func() {
				kit.Label(k, version, kit.Type(kit.BodyLarge), foreground, kit.Monospace(), kit.Breakable())
				for _, tag := range tags {
					kit.Tag(k, tag)
				}
			})
		},
		Trailing: func() {
			ui.Row(k.Context).Gap(4).AlignItems(ui.Center).Children(func() {
				if !current {
					kit.Button(k, kit.ButtonSpec{
						ID:    "sdkUse",
						Kind:  kit.TonalButton,
						Icon:  "globalScope",
						Label: i18n.Text("use"),
						OnClick: func() {
							r.runTask(remote.TaskRequest{Operation: remote.RequestUse, Sdk: name, Version: version, Scope: remote.ScopeGlobal})
						},
					})
				}
				kit.IconButton(k, kit.IconButtonSpec{
					ID:      "sdkVersionMenu",
					Icon:    "more",
					Tooltip: i18n.Text("actions"),
					Menu:    menu,
				})
			})
		},
	}
}
