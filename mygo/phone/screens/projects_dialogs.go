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

// The dialogs of the projects: adding one of the folders that the computer suggests,
// removing a project from the list, and adding a tool to a project.

import (
	"context"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// suggestions lists the folders that the computer suggests to add, each with the
// button that adds it, after which added runs.
func (r *Root) suggestions(k kit.Ctx, folders []string, added func()) {
	rows := make([]kit.ListItemSpec, 0, len(folders))
	for _, folder := range folders {
		rows = append(rows, kit.ListItemSpec{
			ID:       folder,
			Name:     folder,
			Leading:  func(ui.Color) { projectBadge(k, folderName(folder), 40) },
			Title:    folderName(folder),
			Subtitle: folder,
			Trailing: func() {
				kit.Button(k, kit.ButtonSpec{
					ID: "add", Kind: kit.TonalButton, Label: i18n.Text("addShort"),
					OnClick: func() {
						r.Do(func(ctx context.Context) error {
							return r.service.AddProject(ctx, folder)
						}, "")
						added()
					},
				})
			},
		})
	}
	kit.ListGroup(k, rows...)
}

// openAddProject opens the dialog that adds a project. A phone adds only the folders
// that the computer suggests, which are those of its development containers; the
// others are added on the computer.
func (r *Root) openAddProject() {
	r.env.ShowDialog("addProject", func(c kit.Ctx, close func()) kit.DialogSpec {
		list, _ := r.service.Projects().Value()
		return kit.DialogSpec{
			Icon:  "addProject",
			Title: i18n.Text("addProject"),
			Content: func() {
				if len(list.Suggestions) == 0 {
					kit.Label(c, i18n.Text("addProjectNone"), kit.Type(kit.BodyMedium), c.Colors().OnSurfaceVariant,
						kit.Breakable(), kit.Centered())
					return
				}
				// The list takes the width of the dialog, which otherwise fits its
				// widest row.
				ui.Scroll(c.Context).Width(kit.DialogContentWidth(c, 0)).MaxHeight(360).Children(func() {
					ui.Column(c.Context).Children(func() {
						r.suggestions(c, list.Suggestions, close)
					})
				})
			},
			Actions: []func(){func() {
				kit.Button(c, kit.ButtonSpec{ID: "close", Kind: kit.TextButton, Label: i18n.Text("close"), OnClick: close})
			}},
		}
	})
}

// confirmRemoveProject asks before a project is removed from the list, whose files
// stay, and closes its page.
func (r *Root) confirmRemoveProject(path string) {
	confirmDialog(r.env, "removeProject/"+path, "close", i18n.Text("removeFromList"), i18n.Text("filesStay"),
		i18n.Text("remove"), false, func() {
			r.Do(func(ctx context.Context) error {
				return r.service.RemoveProject(ctx, path)
			}, "")
			if top, ok := r.app.Top(); ok && top.Kind == app.PageProject && top.Name == path {
				r.app.Pop()
			}
		})
}

// addToolForm is what the dialog that adds a tool keeps while it is open: the plugin
// and the version that it has chosen.
type addToolForm struct {
	sdk     string
	version string
}

// settle chooses the plugin and the version of the form among the installed ones,
// where it has none, or one that is not installed any more: the first plugin that the
// project does not name yet, and its version in use, or else its first version.
func (f *addToolForm) settle(installed []remote.InstalledSdk, project remote.Project) {
	sdk, ok := sdkFindInstalled(installed, f.sdk)
	if !ok {
		sdk = installed[0]
		for _, candidate := range installed {
			named := slices.ContainsFunc(project.Tools, func(t remote.ProjectTool) bool { return t.Sdk == candidate.Name })
			if !named {
				sdk = candidate
				break
			}
		}
		f.sdk = sdk.Name
	}
	if !slices.Contains(sdk.Versions, f.version) {
		f.version = sdk.Versions[0]
		if sdk.HasCurrent && slices.Contains(sdk.Versions, sdk.Current) {
			f.version = sdk.Current
		}
	}
}

// openAddTool opens the dialog that adds a tool to the project in path: the use of
// one of the installed versions of a plugin in the project.
func (r *Root) openAddTool(path string) {
	form := &addToolForm{}
	r.env.ShowDialog("addTool/"+path, func(c kit.Ctx, close func()) kit.DialogSpec {
		inventory, loaded := r.service.Inventory().Value()
		list, _ := r.service.Projects().Value()
		project, _ := list.Find(path)
		var installed []remote.InstalledSdk
		for _, sdk := range inventory.Installed.Value {
			if len(sdk.Versions) > 0 {
				installed = append(installed, sdk)
			}
		}
		if len(installed) > 0 {
			form.settle(installed, project)
		}
		return kit.DialogSpec{
			Icon:  "add",
			Title: i18n.Text("addTool"),
			Content: func() {
				switch {
				case !loaded:
					kit.Label(c, i18n.Text("loading"), kit.Type(kit.BodyMedium), c.Colors().OnSurfaceVariant, kit.Centered())
				case len(installed) == 0:
					kit.Label(c, i18n.Text("addToolNone"), kit.Type(kit.BodyMedium), c.Colors().OnSurfaceVariant,
						kit.Breakable(), kit.Centered())
				default:
					addToolFields(c, form, installed)
				}
			},
			Actions: []func(){
				sdkCancelAction(c, close),
				func() {
					kit.Button(c, kit.ButtonSpec{
						ID: "addToolConfirm", Kind: kit.FilledButton, Label: i18n.Text("addTool"),
						Disabled: len(installed) == 0,
						OnClick: func() {
							close()
							r.useInProject(path, form.sdk, form.version)
						},
					})
				},
			},
		}
	})
}

// addToolFields are the choices of the dialog that adds a tool: the plugin, and the
// version of it.
func addToolFields(c kit.Ctx, form *addToolForm, installed []remote.InstalledSdk) {
	width := kit.DialogContentWidth(c, 0)
	plugins := make([]kit.Choice, len(installed))
	var versions []kit.Choice
	for i, sdk := range installed {
		plugins[i] = kit.Choice{Value: sdk.Name, Label: sdk.Name}
		if sdk.Name == form.sdk {
			for _, version := range sdk.Versions {
				versions = append(versions, kit.Choice{Value: version, Label: version})
			}
		}
	}
	field := func(id, label string, value string, choices []kit.Choice, choose func(string)) {
		ui.Column(c.Key(id)).Gap(4).Children(func() {
			kit.Label(c, label, kit.Type(kit.LabelLarge), c.Colors().OnSurfaceVariant)
			kit.Dropdown(c, kit.DropdownSpec{ID: id, Value: value, Choices: choices, OnSelect: choose, Width: width})
		})
	}
	ui.Column(c.Context).Width(width).Gap(16).Children(func() {
		field("toolPlugin", i18n.Text("addToolPlugin"), form.sdk, plugins, func(sdk string) { form.sdk, form.version = sdk, "" })
		field("toolVersion", i18n.Text("addToolVersion"), form.version, versions, func(version string) { form.version = version })
	})
}
