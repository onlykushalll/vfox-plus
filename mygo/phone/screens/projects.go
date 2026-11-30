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

// The projects tab: the folders of the chosen environment whose .vfox.toml names the
// versions they use, with how each stands, and the folders of development containers
// that can be added. The page of a project is in page_project.go, and the dialogs
// that add and remove one are in projects_dialogs.go.

import (
	"context"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// projectsTab is the projects tab: its title, with the button that adds a project
// once the projects are read, and the projects under it.
func (r *Root) projectsTab(k kit.Ctx) {
	ui.Column(k.Context).Fill().Children(func() {
		var actions []func()
		if _, loaded := r.service.Projects().Value(); loaded {
			actions = append(actions, func() { r.addProjectButton(k, kit.TonalButton) })
		}
		kit.PageHeader(k, tabTitle(app.TabProjects), "", nil, actions...)
		ui.Column(k.Context).Grow(1).Shrink(1).Children(func() {
			r.projectsBody(k)
		})
	})
}

// projectsBody lists the projects once the computer has answered, or says why it
// cannot: a computer with an older vfox+ has no projects to show.
func (r *Root) projectsBody(k kit.Ctx) {
	list, ok := r.projectList(k)
	if !ok {
		return
	}
	if len(list.Projects) == 0 && len(list.Suggestions) == 0 {
		statusView(k, r.noProjects(k))
		return
	}
	ui.Scroll(k.Context).Grow(1).Shrink(1).Children(func() {
		ui.Column(k.Context).Padding(0, 16, 24, 16).Gap(8).Children(func() {
			if len(list.Projects) == 0 {
				kit.StatusMessage(k, r.noProjects(k))
			} else {
				rows := make([]kit.ListItemSpec, 0, len(list.Projects))
				for _, project := range list.Projects {
					rows = append(rows, r.projectRow(k, project))
				}
				kit.ListGroup(k, rows...)
			}
			if len(list.Suggestions) > 0 {
				kit.GroupHeader(k, i18n.Text("foundInContainers"), nil)
				r.suggestions(k, list.Suggestions, func() {})
			}
		})
	})
}

// projectList returns the projects of the chosen environment once they are read.
// Until then it draws what the page shows instead: that they load, or why they
// cannot be read, and reports false.
func (r *Root) projectList(k kit.Ctx) (remote.Projects, bool) {
	res := r.service.Projects()
	list, loaded := res.Value()
	switch {
	case !loaded && app.KindOf(res.Err()) == app.KindNotFound:
		statusView(k, kit.StatusSpec{Icon: "projects", Title: i18n.Text("projectsOld")})
	case !loaded && res.Err() != nil:
		r.sdkFailed(k, sdkErrorText(res.Err()))
	case !loaded:
		sdkLoading(k)
	}
	return list, loaded
}

// noProjects is the message that there are no projects, which offers to add one.
func (r *Root) noProjects(k kit.Ctx) kit.StatusSpec {
	return kit.StatusSpec{
		Icon:    "projects",
		Title:   i18n.Text("noProjects"),
		Body:    i18n.Text("noProjectsBody"),
		Actions: []func(){func() { r.addProjectButton(k, kit.FilledButton) }},
	}
}

// addProjectButton opens the dialog that adds a project.
func (r *Root) addProjectButton(k kit.Ctx, kind kit.ButtonKind) {
	kit.Button(k, kit.ButtonSpec{
		ID: "addProject", Kind: kind, Label: i18n.Text("addProject"), Icon: "addProject", OnClick: r.openAddProject,
	})
}

// projectRow is the item of a project: its name, its folder and how it stands, with
// the mark of the project of a development container. It opens the project.
func (r *Root) projectRow(k kit.Ctx, project remote.Project) kit.ListItemSpec {
	cs := k.Colors()
	state, bad := projectState(project)
	return kit.ListItemSpec{
		ID:      project.Path,
		Name:    sdkJoin(", ", project.Name, state),
		Leading: func(ui.Color) { projectBadge(k, project.Name, 40) },
		TitleWidget: func(foreground ui.Color) {
			ui.Row(k.Context).Gap(8).GapY(4).Wrap().AlignItems(ui.Center).Children(func() {
				kit.Label(k, project.Name, kit.Type(kit.BodyLarge), foreground, kit.Breakable())
				if project.Source == remote.ProjectContainer {
					kit.Tag(k, kit.TagSpec{Label: i18n.Text("devContainer")})
				}
			})
		},
		SubtitleWidget: func(foreground ui.Color) {
			ui.Column(k.Context).MinWidth(0).MaxWidthPercent(100).Children(func() {
				kit.Label(k, project.Path, kit.Type(kit.BodyMedium), foreground, kit.Lines(1))
				color := foreground
				if bad {
					color = cs.Error
				}
				kit.Label(k, state, kit.Type(kit.BodyMedium), color, kit.Lines(2), kit.Breakable())
			})
		},
		Trailing: func() { kit.Icon(k, "chevronRight", 24, cs.OnSurfaceVariant, 0) },
		OnClick:  r.openProject(project.Path),
	}
}

// projectState says in a few words how a project stands, and whether that is a
// problem.
func projectState(project remote.Project) (text string, bad bool) {
	switch {
	case project.Error != "":
		return project.Error, true
	case project.Loading:
		return i18n.Text("loading"), false
	case !project.File:
		return i18n.Text("projectNoFile"), false
	case project.Missing > 0:
		return strings.ReplaceAll(i18n.Text("projectMissing"), "{n}", strconv.Itoa(project.Missing)), true
	case len(project.Tools) == 1:
		return i18n.Text("projectToolOne"), false
	}
	return strings.ReplaceAll(i18n.Text("projectTools"), "{n}", strconv.Itoa(len(project.Tools))), false
}

// projectBadge is the tile of a project, as on the desktop: the first letters of
// its name (core.ProjectMonogram) on a rounded square of size, in one of the colour
// pairs of the avatars, which tells projects apart from one another and from
// plugins.
func projectBadge(k kit.Ctx, name string, size float32) {
	background, foreground := sdkTonePair(k.Colors(), sdkTone(sdkNameHash(name)))
	ui.Box(k.Context).Size(size, size).Shrink(0).Radius(size * 0.3).Background(background).Center().Children(func() {
		style := kit.Emph(kit.TitleMedium).WithSize(kit.ScaleSize(size * 0.36)).WithWeight(700)
		kit.Line(k, core.ProjectMonogram(name), style, foreground, kit.InitialText())
	})
}

// folderName is the name of a folder of any system: the last element of its path.
func folderName(path string) string {
	trimmed := strings.TrimRight(path, `/\`)
	name := trimmed[strings.LastIndexAny(trimmed, `/\`)+1:]
	if name == "" {
		return path
	}
	return name
}

// openProject returns the click that shows the page of the project in a folder.
func (r *Root) openProject(path string) func() {
	return func() { r.app.Push(app.Page{Kind: app.PageProject, Name: path}) }
}

// installingTask returns the task that installs the version of the plugin sdk in the
// environment, and false when none waits or runs.
func installingTask(tasks []remote.Task, environment, sdk, version string) (remote.Task, bool) {
	for _, task := range tasks {
		where := task.Environment
		if where == "" {
			where = remote.LocalEnvironment
		}
		if taskActive(task.Status) && where == environment && task.Sdk == sdk && task.Version == version &&
			(task.Operation == remote.OperationInstall || task.Operation == remote.OperationInstallUse) {
			return task, true
		}
	}
	return remote.Task{}, false
}

// usingTask returns the task that has the project in path use a version of the
// plugin sdk, or stop using it, in the environment, and false when none waits or
// runs.
func usingTask(tasks []remote.Task, environment, path, sdk string) (remote.Task, bool) {
	for _, task := range tasks {
		where := task.Environment
		if where == "" {
			where = remote.LocalEnvironment
		}
		if taskActive(task.Status) && where == environment && task.Path == path && task.Sdk == sdk &&
			(task.Operation == remote.OperationUse || task.Operation == remote.OperationUnuse) {
			return task, true
		}
	}
	return remote.Task{}, false
}

// installable counts the versions of a project that only installing puts right, and
// those of them that a task installs now.
func (r *Root) installable(project remote.Project) (count, installing int) {
	tasks, _ := r.service.Tasks().Value()
	environment := r.service.Selected()
	for _, tool := range project.Tools {
		if !tool.Installable() {
			continue
		}
		count++
		if _, ok := installingTask(tasks, environment, tool.Sdk, tool.Required); ok {
			installing++
		}
	}
	return count, installing
}

// installProject queues the installation of the versions that the project in path
// misses and that only installing puts right, in the background, and says done when
// it is queued, unless done is "".
func (r *Root) installProject(path, done string) {
	r.Do(func(ctx context.Context) error {
		_, err := r.service.InstallProject(ctx, path)
		return err
	}, done)
}
