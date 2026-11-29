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

// The page of a project: its folder, and the versions that its .vfox.toml asks for,
// with what to do about each.

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// projectPage is the page of the project in the folder that the page names.
func (r *Root) projectPage(k kit.Ctx, page app.Page) {
	list, ok := r.projectList(k)
	if !ok {
		return
	}
	project, found := list.Find(page.Name)
	if !found {
		statusView(k, kit.StatusSpec{Icon: "notFound", Title: i18n.Text("errNotFound")})
		return
	}
	ui.Scroll(k.Context).Grow(1).Shrink(1).Children(func() {
		ui.Column(k.Context).Padding(8, 16, 24, 16).Gap(12).Children(func() {
			r.projectHeader(k, project)
			switch {
			case project.Loading:
				kit.Label(k, i18n.Text("loading"), kit.Type(kit.BodyMedium), k.Colors().OnSurfaceVariant)
			case project.Error != "":
				r.projectError(k, project)
			case !project.File:
				kit.StatusMessage(k, kit.StatusSpec{
					Icon: "docs", Title: i18n.Text("noToml"),
					Actions: []func(){func() { r.addToolButton(k, project.Path) }},
				})
			default:
				r.projectTools(k, project)
			}
		})
	})
}

// projectHeader is the top of the page: the name of the project, with the mark of the
// project of a development container, its folder, the button that reads it again, and
// the menu that removes a project that was added.
func (r *Root) projectHeader(k kit.Ctx, project remote.Project) {
	cs := k.Colors()
	headerRow(k, func() {
		projectBadge(k, 44)
		headerText(k, project.Name, func() {
			ui.Row(k.Context).Gap(8).GapY(4).Wrap().AlignItems(ui.Center).Children(func() {
				kit.Label(k, project.Name, kit.Type(kit.TitleLarge), cs.OnSurface, kit.Breakable())
				if project.Source == remote.ProjectContainer {
					kit.Tag(k, kit.TagSpec{Label: i18n.Text("devContainer")})
				}
			})
			kit.Label(k, project.Path, kit.Type(kit.BodySmall), cs.OnSurfaceVariant, kit.Monospace(), kit.Breakable(), kit.Selectable())
		})
		headerActions(k, func() {
			kit.IconButton(k, kit.IconButtonSpec{
				ID: "projectRefresh", Icon: "refresh", Tooltip: i18n.Text("refresh"), OnClick: r.service.RefreshProjects,
			})
			if project.Source == remote.ProjectAdded {
				kit.IconButton(k, kit.IconButtonSpec{
					ID: "projectMenu", Icon: "more", Tooltip: i18n.Text("actions"),
					Menu: []kit.MenuItem{{
						Label: i18n.Text("removeFromList"), Icon: "close",
						OnClick: func() { r.confirmRemoveProject(project.Path) },
					}},
				})
			}
		})
	})
}

// projectError says why the folder of a project cannot be read, and offers to remove
// a project that was added.
func (r *Root) projectError(k kit.Ctx, project remote.Project) {
	var actions []func()
	if project.Source == remote.ProjectAdded {
		actions = append(actions, func() {
			kit.Button(k, kit.ButtonSpec{
				ID: "projectRemove", Kind: kit.TonalButton, Label: i18n.Text("removeFromList"), Icon: "close",
				OnClick: func() { r.confirmRemoveProject(project.Path) },
			})
		})
	}
	kit.StatusMessage(k, kit.StatusSpec{
		Icon: "error", IsError: true, Title: i18n.Text("projectUnreadable"), Body: project.Error, Actions: actions,
	})
}

// projectTools lists the versions that the project asks for: the button that
// installs those that only installing puts right, the versions, and the button that
// adds a tool.
func (r *Root) projectTools(k kit.Ctx, project remote.Project) {
	if count, installing := r.installable(project); count > 0 {
		ui.Row(k.Context).Children(func() {
			kit.Button(k, kit.ButtonSpec{
				ID: "installMissing", Kind: kit.FilledButton, Icon: "install", Disabled: installing == count,
				Label:   strings.ReplaceAll(i18n.Text("installMissing"), "{n}", strconv.Itoa(count)),
				OnClick: func() { r.installProject(project.Path, "") },
			})
		})
	}
	if len(project.Tools) > 0 {
		tasks, _ := r.service.Tasks().Value()
		environment := r.service.Selected()
		rows := make([]kit.ListItemSpec, 0, len(project.Tools))
		for _, tool := range project.Tools {
			busy := ""
			if _, ok := installingTask(tasks, environment, tool.Sdk, tool.Required); ok {
				busy = "toolInstalling"
			} else if _, ok := usingTask(tasks, environment, project.Path, tool.Sdk); ok {
				busy = "toolSwitching"
			}
			rows = append(rows, r.toolRow(k, project.Path, tool, busy))
		}
		kit.ListGroup(k, rows...)
	}
	ui.Row(k.Context).Children(func() {
		r.addToolButton(k, project.Path)
	})
}

// toolRow is the item of a version that a project asks for: how vfox answers it, and
// what puts it right, or, while a task does, busy, the text that says what it does.
// It opens the plugin when it is added.
func (r *Root) toolRow(k kit.Ctx, path string, tool remote.ProjectTool, busy string) kit.ListItemSpec {
	name, required := tool.Sdk, tool.Required
	title := name + " " + required
	subtitle := toolState(tool)
	item := kit.ListItemSpec{
		ID:       name,
		Name:     title + ", " + subtitle,
		Leading:  func(ui.Color) { sdkAvatar(k, name, 40) },
		Title:    title,
		Subtitle: subtitle,
		Trailing: func() {
			switch {
			case !tool.Missing():
				kit.Icon(k, "check", 24, k.Colors().Primary, 0)
			case busy != "":
				kit.LoadingIndicator(k, kit.LoadingSpec{ID: "busy", Size: 32, Label: i18n.Text(busy)})
			case tool.Installable():
				kit.Button(k, kit.ButtonSpec{
					ID: "install", Kind: kit.TonalButton, Label: i18n.Text("install"),
					OnClick: func() {
						r.runTask(remote.TaskRequest{Operation: remote.RequestInstall, Sdk: name, Version: required})
					},
				})
			default:
				candidate := tool.Candidates[0]
				kit.Button(k, kit.ButtonSpec{
					ID: "useCandidate", Kind: kit.TonalButton,
					Label:   strings.ReplaceAll(i18n.Text("toolUseVersion"), "{version}", candidate),
					OnClick: func() { r.useInProject(path, name, candidate) },
				})
			}
		},
	}
	if tool.Plugin {
		item.OnClick = func() { r.app.Push(app.Page{Kind: app.PageSDK, Name: name}) }
	}
	return item
}

// toolState says how vfox answers a version that a project asks for.
func toolState(tool remote.ProjectTool) string {
	switch {
	case !tool.Missing():
		return strings.ReplaceAll(i18n.Text("toolUses"), "{current}", tool.Current)
	case !tool.Plugin:
		return i18n.Text("toolNoPlugin")
	case len(tool.Candidates) > 0:
		return strings.ReplaceAll(i18n.Text("toolInstalled"), "{list}", strings.Join(tool.Candidates, i18n.Text("listSep")))
	}
	return i18n.Text("toolNotInstalled")
}

// useInProject queues the use of an installed version in the project in path.
func (r *Root) useInProject(path, sdk, version string) {
	r.runTask(remote.TaskRequest{
		Operation: remote.RequestUse, Sdk: sdk, Version: version, Scope: remote.ScopeProject, Path: path,
	})
}

// addToolButton opens the dialog that adds a tool to the project in path.
func (r *Root) addToolButton(k kit.Ctx, path string) {
	kit.Button(k, kit.ButtonSpec{
		ID: "addTool", Kind: kit.TonalButton, Label: i18n.Text("addTool"), Icon: "add",
		OnClick: func() { r.openAddTool(path) },
	})
}
