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

	"github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/state"
	layout "github.com/version-fox/vfox-plus/mygo/state/scene"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// The links that the user interface opens.
const (
	linkVfoxInstall = "https://vfox.dev/guides/quick-start.html"
	linkVfoxDocs    = "https://vfox.dev/"
	linkRepository  = "https://github.com/version-fox/vfox-plus"
)

// overviewTasks is how many finished tasks the overview shows when none runs.
const overviewTasks = 3

// doctorShown is how many findings of vfox the overview shows.
const doctorShown = 5

// overviewPage is what the environment does and uses, drawn and in words, what
// needs attention, and the line that a terminal needs.
func (a *App) overviewPage(k kit.Ctx) {
	kit.Pane(k, func() {
		model := a.model()
		sdks, ok := model.Installed.Value()
		if !ok {
			a.loadingOrError(k, a.T("sdksLoadError"), model.Installed.Error(), func() { model.Installed.Load() })
			return
		}
		projects := a.projectViews(model)
		subtitle := a.T("homeSubtitle", "version", orQuestionMark(model.Vfox.Version))
		if executable, ok := model.Vfox.Executable(); ok {
			subtitle += " · " + executable
		}
		mui.Scroll(k.Context).Grow(1).Children(func() {
			kit.PageHeader(k, a.T("navOverview"), subtitle, nil, func() {
				a.refreshButton(k, "refresh", model.Installed.IsLoading(), func() {
					model.Installed.Load()
					for _, view := range projects {
						model.Projects.Status(view.ref.Path).Load()
					}
				})
			})
			kit.ContentWidth(k, 1080, func() {
				mui.Column(k.Context).Padding(0, gapXL, gapXL, gapXL).Children(func() {
					var active, finished []*state.VfoxTask
					for _, task := range a.workspace.Tasks.Tasks() {
						if task.Status().IsActive() {
							active = append(active, task)
						} else if len(finished) < overviewTasks {
							finished = append(finished, task)
						}
					}
					a.activitySection(k, active)
					a.attentionSection(k, model, projects)
					a.inUseSection(k, model, sdks, projects)
					a.shellCard(k).Margin(gapXL, 0, 0, 0)
					if len(active) == 0 {
						a.taskSection(k, "recent", a.T("overviewRecent"), finished)
					}
				})
			})
		})
	}).Grow(1)
}

// activitySection is what installs, in its picture, and the tasks that run and
// wait; none without either.
func (a *App) activitySection(k kit.Ctx, active []*state.VfoxTask) {
	pipeline := layout.NewPipeline(a.workspace.Tasks.Tasks())
	if pipeline.IsEmpty() {
		a.taskSection(k, "activity", a.T("overviewActivity"), active)
		return
	}
	mui.Column(k.Key("activity")).Children(func() {
		a.activityHeader(k)
		a.activityCard(k, pipeline)
		if len(active) > 0 {
			a.taskList(k, active).Margin(gapM, 0, 0, 0)
		}
	})
}

// taskSection is a group of tasks of the overview, under the way to all of them;
// none without a task.
func (a *App) taskSection(k kit.Ctx, id, title string, tasks []*state.VfoxTask) {
	if len(tasks) == 0 {
		return
	}
	mui.Column(k.Key(id)).Children(func() {
		a.tasksHeader(k, title)
		a.taskList(k, tasks)
	})
}

// tasksHeader is the title of a group of tasks, with the way to all of them.
func (a *App) tasksHeader(k kit.Ctx, title string) {
	kit.GroupHeader(k, title, func() { a.allTasksButton(k) })
}

// allTasksButton is the way to all tasks.
func (a *App) allTasksButton(k kit.Ctx) {
	kit.Button(k, kit.ButtonSpec{ID: "all-tasks", Kind: kit.TextButton, Label: a.T("tasksAll"), OnClick: a.showTasks})
}

// taskList is the segmented list of tasks.
func (a *App) taskList(k kit.Ctx, tasks []*state.VfoxTask) mui.Element {
	return mui.Column(k.Context).Gap(hairline).Children(func() {
		for i, task := range tasks {
			a.taskRow(k, task, kit.PositionOf(i, len(tasks)))
		}
	})
}

// activeList is the segmented list of the plugins that have a version in use.
func (a *App) activeList(k kit.Ctx, active []core.InstalledSdk) {
	cs := k.Colors()
	if len(active) == 0 {
		kit.ListGroup(k, kit.ListItemSpec{
			ID: "empty", Title: a.T("homeActiveEmpty"), OnClick: func() { a.showSdk("") },
			Leading: func(foreground mui.Color) { kit.Icon(k, "info", 24, foreground, 0) },
		})
		return
	}
	items := make([]kit.ListItemSpec, len(active))
	for i, sdk := range active {
		items[i] = kit.ListItemSpec{
			ID: "sdk:" + sdk.Name, Title: sdk.Name, Subtitle: sdk.Current,
			Leading:  func(mui.Color) { avatar(k, sdk.Name, 40) },
			Trailing: func() { kit.Icon(k, "chevronRight", 24, cs.OnSurfaceVariant, 0) },
			OnClick:  func() { a.showSdk(sdk.Name) },
		}
	}
	kit.ListGroup(k, items...)
}

// inUseList lists what is in use: the global version of each plugin, and the
// versions that each project uses.
func (a *App) inUseList(k kit.Ctx, sdks []core.InstalledSdk, projects []projectView) {
	cs := k.Colors()
	var active []core.InstalledSdk
	for _, sdk := range sdks {
		if sdk.HasCurrent {
			active = append(active, sdk)
		}
	}
	a.activeList(k, active)
	var items []kit.ListItemSpec
	for _, view := range projects {
		if !view.project.File || len(view.project.Tools) == 0 {
			continue
		}
		tools := make([]string, len(view.project.Tools))
		for i, tool := range view.project.Tools {
			tools[i] = tool.Sdk + " " + tool.Current
			if tool.Missing() {
				tools[i] = tool.Sdk + " " + tool.Required + " ✕"
			}
		}
		subtitle := strings.Join(tools, " · ")
		items = append(items, kit.ListItemSpec{
			ID: "project:" + view.ref.Path, Title: view.ref.Name(), Subtitle: subtitle, Name: view.ref.Name() + ", " + subtitle,
			Leading:  icon(k, "projects"),
			Trailing: func() { kit.Icon(k, "chevronRight", 24, cs.OnSurfaceVariant, 0) },
			OnClick:  func() { a.showProject(view.ref.Path) },
		})
	}
	if len(items) > 0 {
		kit.ListGroup(k, items...).Margin(gapS, 0, 0, 0)
	}
}

// attentionSection is what needs attention: the projects that miss versions, and
// what vfox finds wrong with itself and the installed SDKs.
func (a *App) attentionSection(k kit.Ctx, model *state.EnvModel, projects []projectView) {
	var items []kit.ListItemSpec
	for _, view := range projects {
		if view.project.Missing() == 0 {
			continue
		}
		var missing []string
		installable := false
		for _, tool := range view.project.Tools {
			if tool.Missing() {
				missing = append(missing, tool.Sdk+" "+tool.Required)
				installable = installable || tool.Installable()
			}
		}
		title := a.T("overviewMissing", "name", view.ref.Name(), "count", len(missing))
		subtitle := strings.Join(missing, ", ")
		item := kit.ListItemSpec{
			ID: "missing:" + view.ref.Path, Wrap: a.pageWidth(k) < a.wrapItemWidth(),
			Title: title, Subtitle: subtitle, Name: title + ", " + subtitle,
			Leading: func(mui.Color) { kit.Icon(k, "warning", 24, k.Colors().Error, 0) },
			OnClick: func() { a.showProject(view.ref.Path) },
		}
		if installable {
			item.Trailing = func() {
				kit.Button(k, kit.ButtonSpec{
					ID: "install:" + view.ref.Path, Kind: kit.TonalButton, Icon: "install", Label: a.T("overviewInstall"),
					OnClick: func() { a.installMissing(model, view.ref.Path) },
				})
			}
		}
		items = append(items, item)
	}
	// A vfox that is too old has no `doctor --json`.
	if model.Vfox.Availability() != state.VfoxReady {
		if len(items) > 0 {
			kit.GroupHeader(k, a.T("overviewAttention"), nil)
			kit.ListGroup(k, items...)
		}
		return
	}
	doctor := model.Doctor
	if !doctor.HasValue() && doctor.Error() == nil && !doctor.IsLoading() {
		doctor.EnsureLoaded()
	}
	kit.GroupHeader(k, a.T("overviewAttention"), func() {
		if !doctor.IsLoading() {
			kit.IconButton(k, kit.IconButtonSpec{ID: "doctor-refresh", Icon: "health", Tooltip: a.T("doctorCheck"), OnClick: func() { doctor.Load() }})
		}
	})
	findings := 0
	switch {
	case doctor.IsLoading() && !doctor.HasValue():
		items = append(items, kit.ListItemSpec{
			ID: "doctor-loading", Title: a.T("doctorCheck"), Leading: icon(k, "health"),
			Trailing: func() { kit.LoadingIndicator(k, kit.LoadingSpec{ID: "doctor-loading", Size: 24}) },
		})
	case doctor.Error() != nil:
		items = append(items, kit.ListItemSpec{
			ID: "doctor-error", Title: a.T("doctorCheck"), Subtitle: describeError(doctor.Error()),
			Leading: icon(k, "health"),
			Trailing: func() {
				kit.Button(k, kit.ButtonSpec{ID: "doctor-retry", Kind: kit.TonalButton, Label: a.T("doctorCheck"), OnClick: func() { doctor.Load() }})
			},
		})
	default:
		report, _ := doctor.Value()
		findings = len(report.Findings)
		for i, finding := range report.Findings {
			if i == doctorShown {
				break
			}
			items = append(items, a.findingItem(k, model, finding))
		}
		if len(items) == 0 {
			items = append(items, kit.ListItemSpec{
				ID: "doctor-ok", Title: a.T("doctorNoProblems"), Leading: icon(k, "health"),
				Trailing: func() {
					kit.Button(k, kit.ButtonSpec{ID: "doctor-check", Kind: kit.TextButton, Label: a.T("doctorCheck"), OnClick: func() { doctor.Load() }})
				},
			})
		}
	}
	kit.ListGroup(k, items...)
	if findings > 0 {
		kit.Label(k, a.T("doctorProblems", "count", findings), kit.Type(kit.BodySmall), k.Colors().OnSurfaceVariant).Margin(gapS, 0, 0, gapL)
	}
}

// findingItem is something that vfox finds wrong, with what puts it right.
func (a *App) findingItem(k kit.Ctx, model *state.EnvModel, finding vfox.DoctorFinding) kit.ListItemSpec {
	title := finding.Message
	if title == "" {
		title = finding.ID
	}
	subtitle := finding.ID
	if finding.Sdk != "" {
		subtitle = finding.Sdk
		if finding.Version != "" {
			subtitle += "@" + finding.Version
		}
		subtitle += " · " + finding.Severity
	}
	item := kit.ListItemSpec{
		ID:    "doctor:" + finding.ID + ":" + finding.Sdk + "@" + finding.Version,
		Title: title, Subtitle: subtitle, Wrap: a.pageWidth(k) < a.wrapItemWidth(),
		Leading: icon(k, "health"),
	}
	switch finding.ID {
	case "sdk.no-receipt":
		item.Trailing = func() {
			kit.Button(k, kit.ButtonSpec{
				ID: "adopt:" + finding.Sdk + "@" + finding.Version, Kind: kit.TonalButton, Label: a.T("doctorAdopt"),
				OnClick: func() {
					command, err := model.Cli.DoctorAdopt(finding.Sdk, finding.Version)
					a.runIn(model, command, err)
				},
			})
		}
	case "sdk.drift":
		item.Trailing = func() {
			kit.Button(k, kit.ButtonSpec{
				ID: "reinstall:" + finding.Sdk + "@" + finding.Version, Kind: kit.TonalButton, Label: a.T("versionReinstall"),
				OnClick: func() {
					command, err := model.Cli.InstallWithOptions(finding.Sdk, finding.Version, vfox.InstallOptions{Reinstall: true})
					a.runIn(model, command, err)
				},
			})
		}
	}
	return item
}

// shellCard says how a terminal comes to use the versions that vfox+ chooses: in the
// shell of the person, or in another one that they choose.
func (a *App) shellCard(k kit.Ctx) mui.Element {
	cs := k.Colors()
	activations := a.model().Activations()
	if len(activations) == 0 {
		// Another environment says its shells once it was connected to.
		return mui.Column(k.Context)
	}
	chosen := activations[0]
	shells := make([]kit.Choice, len(activations))
	for i, activation := range activations {
		shells[i] = kit.Choice{Value: activation.Shell, Label: activation.Name}
		if activation.Shell == a.pages.terminalShell {
			chosen = activation
		}
	}
	var instruction string
	switch chosen.Kind {
	case vfox.ActivationOnce:
		instruction = a.T("homeShellOnce", "shell", chosen.Name)
	case vfox.ActivationScript:
		instruction = a.T("homeShellScript")
	default:
		instruction = a.T("homeShellBody", "file", chosen.File)
	}
	return kit.Card(k, kit.CardSpec{
		ID: "shell", Color: cs.SurfaceContainerHighest, Radius: kit.CornerLarge,
		Children: func() {
			mui.Column(k.Context).Padding(gapXL).Children(func() {
				mui.Row(k.Context).Gap(gapM).Children(func() {
					kit.Icon(k, "terminal", 24, cs.Primary, 0)
					kit.Label(k, a.T("homeShellTitle"), kit.Emph(kit.TitleMedium), cs.OnSurface, kit.Heading()).Grow(1).Shrink(1)
				})
				mui.Row(k.Context).Margin(gapM, 0, 0, 0).Children(func() {
					kit.Dropdown(k, kit.DropdownSpec{
						ID: "activation-shell", Value: chosen.Shell, Choices: shells, Color: cs.SurfaceContainerLowest,
						OnSelect: func(shell string) { a.pages.terminalShell = shell },
					}).Shrink(1)
				})
				kit.Label(k, instruction, kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Breakable()).Margin(gapM, 0, 0, 0)
				kit.Card(k, kit.CardSpec{
					ID: "command", Color: cs.SurfaceContainerLowest, Radius: kit.CornerMedium,
					Children: func() {
						mui.Row(k.Context).Padding(0, gapXS, 0, gapL).Children(func() {
							kit.Label(k, chosen.Command, kit.Type(kit.BodyMedium), cs.OnSurface, kit.Selectable(), kit.Monospace(), kit.Breakable()).
								Grow(1).Shrink(1)
							kit.IconButton(k, kit.IconButtonSpec{ID: "copy-activation", Icon: "copy", Tooltip: a.T("actionCopy"), OnClick: func() {
								a.copy(chosen.Command)
								a.notify(a.T("actionCopied"))
							}})
						})
					},
				}).Margin(gapM, 0, 0, 0)
				if chosen.Kind == vfox.ActivationScript {
					mui.Row(k.Context).Margin(gapS, 0, 0, 0).Children(func() {
						kit.Button(k, kit.ButtonSpec{
							ID: "activation-script", Kind: kit.TextButton, Label: a.T("homeShellGetScript"), Icon: "openInNew",
							OnClick: func() { a.openURL(chosen.URL) },
						})
					})
				}
			})
		},
	})
}
