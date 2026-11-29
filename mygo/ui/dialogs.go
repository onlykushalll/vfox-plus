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
	"regexp"
	"strings"

	mui "github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/state"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// confirmation describes a dialog that asks the user to confirm an action.
type confirmation struct {
	Title, Body, ConfirmLabel, Icon string
	// Destructive draws the confirmation in the colour of errors.
	Destructive bool
	OnConfirm   func()
}

// confirm asks the user to confirm an action.
func (a *App) confirm(id string, question confirmation) {
	a.env.ShowDialog(id, func(k kit.Ctx, closeDialog func()) kit.DialogSpec {
		return kit.DialogSpec{
			Icon: question.Icon, IconError: question.Destructive, Title: question.Title,
			Content: func() {
				kit.Label(k, question.Body, kit.Type(kit.BodyMedium), k.Colors().OnSurfaceVariant, kit.Breakable())
			},
			Actions: []func(){
				func() {
					kit.Button(k, kit.ButtonSpec{ID: "cancel", Kind: kit.TextButton, Label: a.T("actionCancel"), OnClick: closeDialog})
				},
				func() {
					kit.Button(k, kit.ButtonSpec{
						ID: "confirm", Kind: kit.FilledButton, Label: question.ConfirmLabel, Danger: question.Destructive,
						OnClick: func() {
							closeDialog()
							question.OnConfirm()
						},
					})
				},
			},
		}
	})
}

// chooseOptions say what the user chooses with the file chooser of the desktop.
type chooseOptions struct {
	Title string
	// Initial is the directory or the file the chooser starts at.
	Initial string
	// Directory chooses directories instead of files.
	Directory bool
	// FilterLabel and Extensions limit the files that are offered.
	FilterLabel string
	Extensions  []string
}

// choose lets the user choose a file or a directory, and runs onChosen with it
// on the main thread.
func (a *App) choose(options chooseOptions, onChosen func(path string)) {
	go func() {
		path := a.desktop.choose(options)
		if path == "" {
			return
		}
		a.post(func() { onChosen(path) })
	}()
}

func (a *App) home() string { return a.environment["HOME"] }

// browseButton is the button that opens a chooser to fill a field.
func (a *App) browseButton(k kit.Ctx, onClick func()) mui.Element {
	return kit.IconButton(k, kit.IconButtonSpec{
		ID: "browse", Kind: kit.TonalIconButton, Icon: "folder", Tooltip: a.T("actionBrowse"), OnClick: onClick,
	})
}

// askProjectDirectory asks for the project that a version is used in, and uses it
// there: a directory of the environment that the pages show, which starts at the
// folder of the project of a container.
func (a *App) askProjectDirectory(name, version string) {
	model := a.model()
	var problem, path, helper string
	if !model.Local() {
		helper = a.T("environmentPathInside", "name", a.environmentName(a.environmentInfo(model)))
		if connection := model.Vfox.Connection(); connection != nil {
			path = connection.Directory
		}
	}
	// checking says that the directory of another environment is looked for, and
	// closed that the dialog is gone, so that what is found comes too late.
	checking, closed := false, false
	a.env.ShowDialog("project-directory", func(k kit.Ctx, closeDialog func()) kit.DialogSpec {
		use := func(directory string) {
			closeDialog()
			command, err := model.Cli.Use(name, version, core.UseScopeProject, directory)
			a.runIn(model, command, err)
		}
		submit := func() {
			directory := strings.TrimSpace(path)
			switch {
			case checking:
				return
			case directory == "" || model.Local() && !isDirectory(directory):
				problem = a.T("useProjectInvalid")
				return
			case model.Local():
				use(directory)
				return
			}
			checking = true
			go func() {
				files, _, err := model.Vfox.Machine()
				found := err == nil && files.IsDir(directory)
				a.post(func() {
					checking = false
					switch {
					case closed:
					case err != nil:
						problem = describeError(err)
					case !found:
						problem = a.T("useProjectInvalid")
					default:
						use(directory)
					}
				})
			}()
		}
		browse := func() {
			a.choosePath(model, chooseOptions{Title: a.T("useProjectDirectory"), Initial: a.home(), Directory: true},
				func(chosen string) { path, problem = chosen, "" },
				func() { problem = a.T("environmentPathHidden", "name", a.environmentName(a.environmentInfo(model))) })
		}
		return kit.DialogSpec{
			Icon: "projectScope", Title: a.T("useProjectTitle", "name", name, "version", version), MaxWidth: 560,
			OnClose: func() { closed = true },
			Content: func() {
				kit.Label(k, a.T("useProjectBody"), kit.Type(kit.BodyMedium), k.Colors().OnSurfaceVariant)
				mui.Row(k.Context).Wrap().Gap(gapS).AlignItems(mui.Start).Margin(gapL, 0, 0, 0).Children(func() {
					kit.TextField(k, kit.TextFieldSpec{
						ID: "path", Label: a.T("useProjectDirectory"), Helper: helper, Error: problem, AutoFocus: true, Text: &path,
						OnSubmit: func(string) { submit() }, OnChange: func(string) { problem = "" },
					}).Grow(1).Shrink(1).Basis(scaled(k, 200))
					if canBrowse(model) {
						a.browseButton(k, browse).Margin(gapS, 0, 0, 0)
					}
				})
			},
			Actions: []func(){
				func() {
					kit.Button(k, kit.ButtonSpec{ID: "cancel", Kind: kit.TextButton, Label: a.T("actionCancel"), OnClick: closeDialog})
				},
				func() {
					kit.Button(k, kit.ButtonSpec{
						ID: "confirm", Kind: kit.FilledButton, Label: a.T("useProjectConfirm"), Disabled: checking, OnClick: submit,
					})
				},
			},
		}
	})
}

var pluginNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+-]*$`)

// askCustomPlugin asks for the source of a plugin that is not in the registry, and
// adds it.
func (a *App) askCustomPlugin() {
	var sourceProblem, aliasProblem, source, alias string
	a.env.ShowDialog("custom-plugin", func(k kit.Ctx, closeDialog func()) kit.DialogSpec {
		submit := func() {
			from, as := strings.TrimSpace(source), strings.TrimSpace(alias)
			sourceProblem, aliasProblem = "", ""
			if from == "" {
				sourceProblem = a.T("pluginsCustomRequired")
			}
			if as != "" && !pluginNamePattern.MatchString(as) {
				aliasProblem = a.T("pluginsCustomInvalidName")
			}
			if sourceProblem != "" || aliasProblem != "" {
				return
			}
			closeDialog()
			model := a.model()
			if model.Vfox.Availability() == state.VfoxOutdated {
				a.notify(a.T("environmentReadOnly"))
				return
			}
			// A file of this machine is copied into another environment, which takes
			// a while.
			go func() {
				if _, err := model.AddPluginFromSource(from, as); err != nil {
					a.post(func() { a.notify(describeError(err)) })
				}
			}()
		}
		browse := func() {
			a.choose(chooseOptions{
				Title: a.T("pluginsCustomSource"), Initial: a.home(), FilterLabel: a.T("pluginsCustomFileType"),
				Extensions: []string{"zip", "lua"},
			}, func(chosen string) {
				source = chosen
				sourceProblem = ""
			})
		}
		return kit.DialogSpec{
			Icon: "plugins", Title: a.T("pluginsCustomTitle"), MaxWidth: 560,
			Content: func() {
				mui.Row(k.Context).Gap(gapS).AlignItems(mui.Start).Children(func() {
					kit.TextField(k, kit.TextFieldSpec{
						ID: "source", Label: a.T("pluginsCustomSource"), Helper: a.T("pluginsCustomSourceHelp"), Error: sourceProblem,
						AutoFocus: true, Text: &source, OnSubmit: func(string) { submit() },
					}).Grow(1).Shrink(1)
					a.browseButton(k, browse).Margin(gapS, 0, 0, 0)
				})
				kit.TextField(k, kit.TextFieldSpec{
					ID: "alias", Label: a.T("pluginsCustomAlias"), Helper: a.T("pluginsCustomAliasHelp"), Error: aliasProblem,
					Text: &alias, OnSubmit: func(string) { submit() },
				}).Margin(gapL, 0, 0, 0)
			},
			Actions: []func(){
				func() {
					kit.Button(k, kit.ButtonSpec{ID: "cancel", Kind: kit.TextButton, Label: a.T("actionCancel"), OnClick: closeDialog})
				},
				func() {
					kit.Button(k, kit.ButtonSpec{ID: "confirm", Kind: kit.FilledButton, Label: a.T("pluginsCustomConfirm"), OnClick: submit})
				},
			},
		}
	})
}
