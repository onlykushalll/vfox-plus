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

// The projects of the environment that the pages show: the folders whose
// .vfox.toml names the versions that they use, what vfox says of each, and what
// puts the missing ones right (docs/en/dev/ui-spec.md#projects).

import (
	"errors"
	"slices"
	"strings"

	mui "github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/state"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/shapes"
)

// projectView is a project of an environment, with what vfox says of it.
type projectView struct {
	ref     state.ProjectRef
	project state.Project
	// known reports that vfox answered about it, loading that it is asked.
	known, loading bool
	err            error
}

// projectViews are the projects of model, which vfox is asked about the first
// time that they are shown.
func (a *App) projectViews(model *state.EnvModel) []projectView {
	refs := model.Projects.List()
	views := make([]projectView, len(refs))
	for i, ref := range refs {
		resource, _ := model.Projects.Ensure(ref.Path)
		project, known := resource.Value()
		views[i] = projectView{ref: ref, project: project, known: known, loading: resource.IsLoading(), err: resource.Error()}
	}
	return views
}

// describeProjectError is the message of an error about a project.
func (a *App) describeProjectError(err error) string {
	switch {
	case errors.Is(err, state.ErrNotAbsolute):
		return a.T("projectsPathAbsolute")
	case errors.Is(err, state.ErrNoDirectory):
		return a.T("useProjectInvalid")
	}
	return describeError(err)
}

// installMissing queues the versions that the project in folder misses, which
// asks vfox about the project first, off the main thread.
func (a *App) installMissing(model *state.EnvModel, folder string) {
	if model.Vfox.Availability() == state.VfoxOutdated {
		a.notify(a.T("environmentReadOnly"))
		return
	}
	go func() {
		if _, err := model.Projects.InstallMissing(folder); err != nil {
			a.post(func() { a.notify(a.describeProjectError(err)) })
		}
	}()
}

// projectsPage lists the projects and shows the one that is selected: beside the
// list on a wide page, and in its place on a narrow one.
func (a *App) projectsPage(k kit.Ctx) {
	model := a.model()
	views := a.projectViews(model)
	suggestions := model.Projects.Suggestions()
	if len(views) == 0 {
		kit.Pane(k, func() { a.noProjects(k, model, suggestions) }).Grow(1)
		return
	}
	selected := slices.IndexFunc(views, func(v projectView) bool { return v.ref.Path == a.shell.selectedProject })
	width := a.pageWidth(k)
	if width >= twoPaneWidth {
		selected = max(selected, 0)
		a.pages.detailWidth = width - listPaneWidth - gapXL
		mui.Row(k.Context).Grow(1).AlignItems(mui.Stretch).Gap(gapXL).Children(func() {
			kit.Pane(k, func() { a.projectList(k, model, views, suggestions, views[selected].ref.Path, false) }).Width(listPaneWidth).Shrink(0)
			kit.Pane(k, func() {
				kit.SwitchView(k, kit.FadeThrough, 0, views[selected].ref.Path, func() { a.projectDetail(k, model, views[selected], nil) }).Grow(1)
			}).Grow(1).Shrink(1)
		})
		return
	}
	a.pages.detailWidth = width
	side, key := float32(-1), ""
	if selected >= 0 {
		side, key = 1, views[selected].ref.Path
	}
	kit.SwitchView(k, kit.SharedAxisX, side, key, func() {
		kit.Pane(k, func() {
			if selected < 0 {
				a.projectList(k, model, views, suggestions, "", true)
				return
			}
			a.projectDetail(k, model, views[selected], func() { a.showProject("") })
		}).Grow(1)
	}).Grow(1)
}

// noProjects says what a project is, and adds one.
func (a *App) noProjects(k kit.Ctx, model *state.EnvModel, suggestions []string) {
	mui.Scroll(k.Context).Grow(1).Children(func() {
		kit.PageHeader(k, a.T("navProjects"), "", nil)
		kit.StatusMessage(k, kit.StatusSpec{
			Icon: "projects", Shape: shapes.ShapeFlower, Title: a.T("projectsEmptyTitle"), Body: a.T("projectsEmptyBody"),
			Actions: []func(){func() {
				kit.Button(k, kit.ButtonSpec{
					ID: "add-project", Kind: kit.FilledButton, Icon: "addProject", Label: a.T("projectsAdd"),
					OnClick: func() { a.askProject(model) },
				})
			}},
		}).MinHeight(360)
		kit.ContentWidth(k, 720, func() {
			mui.Column(k.Context).Padding(0, gapXL, gapXL, gapXL).Children(func() { a.suggestionGroup(k, model, suggestions) })
		})
	})
}

// projectList is the list of the projects, under the button that adds one, and
// above the folders that the computer suggests.
func (a *App) projectList(k kit.Ctx, model *state.EnvModel, views []projectView, suggestions []string, selected string, chevrons bool) {
	mui.Scroll(k.Context).Grow(1).Children(func() {
		kit.PageHeader(k, a.T("navProjects"), "", nil, func() {
			kit.Button(k, kit.ButtonSpec{
				ID: "add-project", Kind: kit.TonalButton, Icon: "addProject", Label: a.T("projectsAdd"),
				OnClick: func() { a.askProject(model) },
			})
		})
		mui.Column(k.Context).Padding(0, gapL, gapL, gapL).Children(func() {
			mui.Column(k.Context).Gap(hairline).Children(func() {
				for i, view := range views {
					a.projectItem(k, view, kit.PositionOf(i, len(views)), view.ref.Path == selected, chevrons)
				}
			})
			a.suggestionGroup(k, model, suggestions)
		})
	})
}

// projectState says how a project is, in the colour of errors when something is
// wrong with it.
func (a *App) projectState(view projectView) (string, bool) {
	switch {
	case view.err != nil:
		return a.describeProjectError(view.err), true
	case !view.known:
		return a.T("projectsChecking"), false
	case !view.project.File:
		return a.T("projectsNoFile"), false
	case view.project.Missing() > 0:
		return a.T("projectsMissing", "count", view.project.Missing()), true
	}
	return a.T("projectsTools", "count", len(view.project.Tools)), false
}

// projectItem is a project of the list.
func (a *App) projectItem(k kit.Ctx, view projectView, position kit.Position, selected, chevron bool) {
	cs := k.Colors()
	text, wrong := a.projectState(view)
	item := kit.ListItemSpec{
		ID: "project:" + view.ref.Path, Title: view.ref.Name(), Name: view.ref.Name() + ", " + text, Position: position, Selected: selected,
		Leading: icon(k, "projects"),
		SubtitleWidget: func(secondary mui.Color) {
			mui.Column(k.Context).Children(func() {
				kit.Label(k, view.ref.Path, kit.Type(kit.BodySmall), secondary, kit.Lines(1))
				color := secondary
				if wrong && !selected {
					color = cs.Error
				}
				kit.Label(k, text, kit.Type(kit.BodyMedium), color, kit.Lines(2), kit.Breakable())
				if view.ref.Source == state.ProjectContainer {
					mui.Row(k.Context).Margin(gapXS, 0, 0, 0).Children(func() {
						kit.Tag(k, kit.TagSpec{Label: a.T("projectsContainerTag"), Icon: "envContainer"})
					})
				}
			})
		},
		OnClick: func() { a.showProject(view.ref.Path) },
	}
	if chevron {
		item.Trailing = func() { kit.Icon(k, "chevronRight", 24, cs.OnSurfaceVariant, 0) }
	}
	kit.ListItem(k, item)
}

// suggestionGroup offers the folders of the projects of development containers
// that are not listed.
func (a *App) suggestionGroup(k kit.Ctx, model *state.EnvModel, suggestions []string) {
	if len(suggestions) == 0 {
		return
	}
	kit.GroupHeader(k, a.T("projectsSuggestions"), nil)
	items := make([]kit.ListItemSpec, len(suggestions))
	for i, folder := range suggestions {
		name := state.ProjectRef{Path: folder}.Name()
		items[i] = kit.ListItemSpec{
			ID: "suggestion:" + folder, Title: name, Subtitle: folder, SubtitleLines: 2, Wrap: a.itemWraps(),
			Leading: icon(k, "envContainer"),
			Trailing: func() {
				kit.Button(k, kit.ButtonSpec{
					ID: "add:" + folder, Kind: kit.TonalButton, Label: a.T("projectsAddSuggestion"),
					OnClick: func() { a.addProject(model, folder, nil) },
				})
			},
		}
	}
	kit.ListGroup(k, items...)
}

// addProject adds the project in folder, off the main thread for another
// environment, and shows it; done, when set, hears the error instead of a message.
// addProject adds folder to the projects of the environment of model, once it is
// found there, and shows it. done, when it is not nil, takes the outcome, and
// reports whether the person still waits for it: a dialog that closed meanwhile
// adds nothing. Without done, a failure is said in a snack bar.
func (a *App) addProject(model *state.EnvModel, folder string, done func(error) bool) {
	go func() {
		found, err := model.Projects.Find(folder)
		a.post(func() {
			if done != nil && !done(err) {
				return
			}
			switch {
			case err != nil && done == nil:
				a.notify(a.describeProjectError(err))
			case err == nil:
				model.Projects.Keep(found)
				a.showProject(found)
			}
		})
	}()
}

// projectDetail shows what the project asks for, with what puts it right.
// onBack, when it is not nil, adds a button that leaves it.
func (a *App) projectDetail(k kit.Ctx, model *state.EnvModel, view projectView, onBack func()) {
	mui.Scroll(k.Key("detail:" + view.ref.Path)).Grow(1).Children(func() {
		a.projectHeader(k, model, view, onBack)
		mui.Column(k.Context).Padding(0, gapXL, gapXL, gapXL).Children(func() { a.projectTools(k, model, view) })
	})
}

// projectHeader is the name and the folder of a project, with the buttons that
// read it again and forget it, on a row of their own in a narrow pane, as the
// header of an SDK has them.
func (a *App) projectHeader(k kit.Ctx, model *state.EnvModel, view projectView, onBack func()) {
	cs := k.Colors()
	back := func() {
		if onBack != nil {
			kit.IconButton(k, kit.IconButtonSpec{ID: "back", Icon: "back", Tooltip: a.T("actionBack"), OnClick: onBack})
		}
	}
	name := func() {
		mui.Box(k.Context).Size(56, 56).Shrink(0).Radius(20).Background(cs.PrimaryContainer).Center().Children(func() {
			kit.Icon(k, "projects", 28, cs.OnPrimaryContainer, 0)
		})
		mui.Column(k.Context).Grow(1).Shrink(1).MinWidth(0).AlignItems(mui.Start).Gap(gapXS).Children(func() {
			kit.Label(k, view.ref.Name(), kit.Emph(kit.HeadlineMedium), cs.OnSurface, kit.Breakable())
			kit.Label(k, view.ref.Path, kit.Type(kit.BodySmall), cs.OnSurfaceVariant, kit.Monospace(), kit.Selectable(), kit.Breakable())
			if view.ref.Source == state.ProjectContainer {
				kit.Tag(k, kit.TagSpec{Label: a.T("projectsContainerTag"), Icon: "envContainer"})
			}
		})
	}
	actions := func() {
		a.refreshButton(k, "refresh-project", view.loading, func() { model.Projects.Status(view.ref.Path).Load() })
		if view.ref.Source == state.ProjectAdded {
			kit.IconButton(k, kit.IconButtonSpec{
				ID: "more", Icon: "more", Tooltip: a.T("sdkMoreActions"), MenuAlignEnd: true,
				Menu: []kit.MenuItem{{Label: a.T("projectsRemove"), Icon: "cancel", OnClick: func() {
					model.Projects.Remove(view.ref.Path)
					a.showProject("")
				}}},
			})
		}
	}
	if a.pages.detailWidth < a.narrowHeaderWidth() {
		mui.Column(k.Context).Padding(gapXL, gapL, gapL, gapL).Gap(gapS).Children(func() {
			mui.Row(k.Context).Children(func() {
				back()
				mui.Spacer(k.Context)
				actions()
			})
			mui.Row(k.Context).Gap(gapM).AlignItems(mui.Start).Children(name)
		})
		return
	}
	mui.Row(k.Context).Padding(gapXL, gapL, gapL, gapL).Gap(gapM).AlignItems(mui.Start).Children(func() {
		back()
		name()
		actions()
	})
}

// projectTools are the versions that the project asks for.
func (a *App) projectTools(k kit.Ctx, model *state.EnvModel, view projectView) {
	addTool := func(kind kit.ButtonKind) {
		kit.Button(k, kit.ButtonSpec{
			ID: "add-tool", Kind: kind, Icon: "add", Label: a.T("projectsAddTool"), OnClick: func() { a.askProjectTool(model, view.ref) },
		})
	}
	switch {
	case view.err != nil:
		a.errorView(k, a.T("projectsError"), errors.New(a.describeProjectError(view.err)), func() { model.Projects.Status(view.ref.Path).Load() })
		return
	case !view.known:
		mui.Column(k.Context).Height(240).Children(func() { a.loadingView(k, a.T("projectsChecking")) })
		return
	case !view.project.File || len(view.project.Tools) == 0:
		kit.StatusMessage(k, kit.StatusSpec{
			Icon: "toolchain", Shape: shapes.ShapePill, Title: a.T("projectsNoFileTitle"), Body: a.T("projectsNoFileBody"),
			Actions: []func(){func() { addTool(kit.FilledButton) }},
		}).MinHeight(320)
		return
	}
	installable := 0
	for _, tool := range view.project.Tools {
		if tool.Installable() {
			installable++
		}
	}
	if installable > 0 {
		mui.Row(k.Context).Margin(0, 0, gapL, 0).Children(func() {
			kit.Button(k, kit.ButtonSpec{
				ID: "install-missing", Kind: kit.FilledButton, Icon: "install", Label: a.T("projectsInstallMissing", "count", installable),
				OnClick: func() { a.installMissing(model, view.ref.Path) },
			})
		})
	}
	mui.Column(k.Context).Gap(hairline).Children(func() {
		for i, tool := range view.project.Tools {
			a.projectToolItem(k, model, view.ref, tool, kit.PositionOf(i, len(view.project.Tools)))
		}
	})
	mui.Row(k.Context).Margin(gapM, 0, 0, 0).Children(func() { addTool(kit.TonalButton) })
}

// projectToolItem is a version that a project asks for.
func (a *App) projectToolItem(k kit.Ctx, model *state.EnvModel, ref state.ProjectRef, tool state.ProjectTool, position kit.Position) {
	cs := k.Colors()
	task := model.Tasks.ActiveTask("", tool.Sdk, "")
	var subtitle string
	switch {
	case !tool.Missing():
		subtitle = a.T("projectsUses", "version", tool.Current)
	case len(tool.Candidates) > 0:
		subtitle = a.T("projectsCandidates", "versions", strings.Join(tool.Candidates, ", "))
	case !tool.Plugin:
		subtitle = a.T("projectsPluginMissing")
	default:
		subtitle = a.T("projectsNotInstalled")
	}
	use := func(version string) {
		command, err := model.Cli.Use(tool.Sdk, version, core.UseScopeProject, ref.Path)
		a.runIn(model, command, err)
	}
	item := kit.ListItemSpec{
		// A row that only says that all is well keeps its mark at its end.
		ID: "tool:" + tool.Sdk, Title: tool.Sdk + " " + tool.Required, Subtitle: subtitle, Position: position,
		Name:    tool.Sdk + " " + tool.Required + ", " + subtitle,
		Wrap:    a.itemWraps() && (task != nil || tool.Missing()),
		Leading: func(mui.Color) { avatar(k, tool.Sdk, 40) },
		Trailing: func() {
			// The menu goes under the button that puts the tool right where they do not fit side by side, as with large text
			// in a narrow window.
			mui.Row(k.Context).Wrap().Gap(gapXS).GapY(gapXS).AlignItems(mui.Center).Children(func() {
				switch {
				case task != nil:
					a.installProgress(k, task)
					return
				case !tool.Missing():
					kit.Icon(k, "succeeded", 24, cs.Primary, 1)
				case len(tool.Candidates) > 1:
					items := make([]kit.MenuItem, len(tool.Candidates))
					for i, candidate := range tool.Candidates {
						items[i] = kit.MenuItem{Label: a.T("projectsUse", "version", candidate), Icon: "check", OnClick: func() { use(candidate) }}
					}
					kit.SplitButton(k, kit.SplitButtonSpec{
						ID: "use", Label: a.T("projectsUse", "version", tool.Candidates[0]), Icon: "check", MenuTooltip: a.T("projectsMoreVersions"),
						OnClick: func() { use(tool.Candidates[0]) }, Items: items, Wrap: true,
					})
				case len(tool.Candidates) == 1:
					kit.Button(k, kit.ButtonSpec{
						ID: "use", Kind: kit.TonalButton, Icon: "check", Label: a.T("projectsUse", "version", tool.Candidates[0]),
						OnClick: func() { use(tool.Candidates[0]) },
					})
				default:
					kit.Button(k, kit.ButtonSpec{
						ID: "install", Kind: kit.TonalButton, Icon: "install", Label: a.T("projectsInstall"),
						OnClick: func() {
							command, err := model.Cli.Install(tool.Sdk, tool.Required)
							a.runIn(model, command, err)
						},
					})
				}
				// vfox takes a tool of an added plugin out of the .vfox.toml.
				if tool.Plugin {
					kit.IconButton(k, kit.IconButtonSpec{
						ID: "tool-more", Icon: "more", Tooltip: a.T("sdkMoreActions"), MenuAlignEnd: true,
						Menu: []kit.MenuItem{{Label: a.T("projectsRemoveTool"), Icon: "cancel", OnClick: func() {
							command, err := model.Cli.Unuse(tool.Sdk, core.UseScopeProject, ref.Path)
							a.runIn(model, command, err)
						}}},
					})
				}
			})
		},
	}
	if tool.Plugin {
		item.OnClick = func() { a.showSdk(tool.Sdk) }
	}
	kit.ListItem(k, item)
}

// askProject asks for the folder of a project of the environment of model, which
// the computer suggests among the folders of its development containers.
func (a *App) askProject(model *state.EnvModel) {
	var folder, problem, helper string
	if !model.Local() {
		helper = a.T("environmentPathInside", "name", a.environmentName(a.environmentInfo(model)))
	}
	// checking says that the folder is looked for, and closed that the dialog
	// is gone, so that what is found comes too late.
	checking, closed := false, false
	a.env.ShowDialog("add-project", func(k kit.Ctx, closeDialog func()) kit.DialogSpec {
		submit := func() {
			value := strings.TrimSpace(folder)
			switch {
			case checking:
				return
			case value == "":
				problem = a.T("projectsPathAbsolute")
				return
			}
			checking = true
			a.addProject(model, value, func(err error) bool {
				checking = false
				switch {
				case closed:
					return false
				case err != nil:
					problem = a.describeProjectError(err)
					return false
				}
				closeDialog()
				return true
			})
		}
		browse := func() {
			a.choosePath(model, chooseOptions{Title: a.T("projectsPath"), Initial: a.home(), Directory: true},
				func(chosen string) { folder, problem = chosen, "" },
				func() { problem = a.T("environmentPathHidden", "name", a.environmentName(a.environmentInfo(model))) })
		}
		suggestions := model.Projects.Suggestions()
		return kit.DialogSpec{
			Icon: "addProject", Title: a.T("projectsAddTitle"), MaxWidth: 560, OnClose: func() { closed = true },
			Content: func() {
				mui.Row(k.Context).Wrap().Gap(gapS).AlignItems(mui.Start).Children(func() {
					kit.TextField(k, kit.TextFieldSpec{
						ID: "path", Label: a.T("projectsPath"), Helper: helper, Error: problem, AutoFocus: true, Text: &folder, Monospace: true,
						OnSubmit: func(string) { submit() }, OnChange: func(string) { problem = "" },
					}).Grow(1).Shrink(1).Basis(scaled(k, 200))
					if canBrowse(model) {
						a.browseButton(k, browse).Margin(gapS, 0, 0, 0)
					}
				})
				if len(suggestions) == 0 {
					return
				}
				kit.Label(k, a.T("projectsSuggestions"), kit.Type(kit.LabelLarge), k.Colors().OnSurfaceVariant).Margin(gapL, 0, gapS, 0)
				mui.Row(k.Context).Wrap().Gap(gapS).GapY(gapS).Children(func() {
					for _, suggestion := range suggestions {
						kit.FilterChip(k, kit.ChipSpec{
							ID: "suggestion:" + suggestion, Label: suggestion, Selected: folder == suggestion,
							OnClick: func() { folder, problem = suggestion, "" },
						})
					}
				})
			},
			Actions: []func(){
				func() {
					kit.Button(k, kit.ButtonSpec{ID: "cancel", Kind: kit.TextButton, Label: a.T("actionCancel"), OnClick: closeDialog})
				},
				func() {
					kit.Button(k, kit.ButtonSpec{
						ID: "confirm", Kind: kit.FilledButton, Icon: "addProject", Label: a.T("projectsAddSuggestion"), Disabled: checking,
						OnClick: submit,
					})
				},
			},
		}
	})
}

// askProjectTool picks a plugin and one of its installed versions for the project
// to use.
func (a *App) askProjectTool(model *state.EnvModel, ref state.ProjectRef) {
	sdkName, version := "", ""
	a.env.ShowDialog("add-tool", func(k kit.Ctx, closeDialog func()) kit.DialogSpec {
		sdks, _ := model.Installed.Value()
		var installed []core.InstalledSdk
		for _, sdk := range sdks {
			if len(sdk.Versions) > 0 {
				installed = append(installed, sdk)
			}
		}
		spec := kit.DialogSpec{Icon: "projects", Title: a.T("projectsAddToolTitle", "name", ref.Name()), MaxWidth: 560}
		cancel := func() {
			kit.Button(k, kit.ButtonSpec{ID: "cancel", Kind: kit.TextButton, Label: a.T("actionCancel"), OnClick: closeDialog})
		}
		if len(installed) == 0 {
			spec.Content = func() {
				kit.Label(k, a.T("projectsAddToolEmpty"), kit.Type(kit.BodyMedium), k.Colors().OnSurfaceVariant, kit.Breakable())
			}
			spec.Actions = []func(){cancel}
			return spec
		}
		index := max(slices.IndexFunc(installed, func(s core.InstalledSdk) bool { return s.Name == sdkName }), 0)
		sdk := installed[index]
		sdkName = sdk.Name
		if !slices.Contains(sdk.Versions, version) {
			version = sdk.Versions[0]
			if sdk.HasCurrent {
				version = sdk.Current
			}
		}
		plugins := make([]kit.Choice, len(installed))
		for i, one := range installed {
			plugins[i] = kit.Choice{Value: one.Name, Label: one.Name}
		}
		versions := make([]kit.Choice, len(sdk.Versions))
		for i, one := range sdk.Versions {
			versions[i] = kit.Choice{Value: one, Label: one}
		}
		spec.Content = func() {
			mui.Column(k.Context).Gap(gapM).AlignItems(mui.Start).Children(func() {
				kit.Label(k, a.T("projectsAddToolPlugin"), kit.Type(kit.LabelLarge), k.Colors().OnSurfaceVariant)
				kit.Dropdown(k, kit.DropdownSpec{
					ID: "tool-plugin", Value: sdk.Name, Choices: plugins, OnSelect: func(value string) { sdkName, version = value, "" },
				})
				kit.Label(k, a.T("projectsAddToolVersion"), kit.Type(kit.LabelLarge), k.Colors().OnSurfaceVariant)
				kit.Dropdown(k, kit.DropdownSpec{
					ID: "tool-version", Value: version, Choices: versions, OnSelect: func(value string) { version = value },
				})
			})
		}
		spec.Actions = []func(){cancel, func() {
			kit.Button(k, kit.ButtonSpec{ID: "confirm", Kind: kit.FilledButton, Icon: "check", Label: a.T("useProjectConfirm"), OnClick: func() {
				closeDialog()
				command, err := model.Cli.Use(sdk.Name, version, core.UseScopeProject, ref.Path)
				a.runIn(model, command, err)
			}})
		}}
		return spec
	})
}

// projectsUsing are the names of the projects of model that use version of sdk.
func (a *App) projectsUsing(model *state.EnvModel, sdk, version string) []string {
	var names []string
	for _, view := range a.projectViews(model) {
		if slices.ContainsFunc(view.project.Tools, func(t state.ProjectTool) bool {
			return strings.EqualFold(t.Sdk, sdk) && t.Current == version
		}) {
			names = append(names, view.ref.Name())
		}
	}
	return names
}

// vfoxDetectError is the message of a detection that failed.
func (a *App) vfoxDetectError(err error) string {
	switch {
	case errors.Is(err, vfox.ErrDetectUnsupported):
		return a.T("detectUnsupported")
	case errors.Is(err, vfox.ErrDetectBrokenOnWindows):
		return a.T("detectBrokenOnWindows")
	}
	return describeError(err)
}
