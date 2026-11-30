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
	"errors"
	"fmt"
	"strings"

	mui "github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/installs"
	"github.com/version-fox/vfox-plus/mygo/core/profile"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/state"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// What a plugin offers beyond the list of its versions (docs/en/dev/ui-spec.md):
// the choice of what a search lists, the filter chips that suit its notes, the
// installation by name, and the options tab with its downloads, version files,
// names and notes. The knowledge is in the profiles of core/profile.

// text is a text of a profile in the language of the application.
func (a *App) text(t profile.Text) string { return t.For(a.l10n.Load().LanguageTag()) }

// partsLine is what a version name says besides the version: the distribution
// and the flavours, which the profile of the plugin takes out of the name.
func (a *App) partsLine(parts profile.Parts) string {
	var words []string
	if parts.Source.EN != "" {
		words = append(words, a.text(parts.Source))
	}
	return strings.Join(append(words, parts.Flavors...), " · ")
}

// availableActions is the row above the versions to download: the choice of what
// a search lists, where the plugin has one, and the way to name a version that
// the list does not show.
func (a *App) availableActions(k kit.Ctx, d *detailState) {
	controller := d.controller
	known, hasKnown := controller.Profile()
	mui.Row(k.Context).Wrap().Gap(gapS).GapY(gapS).AlignItems(mui.Center).Margin(0, gapXL, gapS, gapXL).Children(func() {
		if hasKnown && known.Search != nil {
			search := known.Search
			current, _ := search.Choice(controller.Search())
			kit.Button(k, kit.ButtonSpec{
				ID: "choose-search", Kind: kit.TonalButton, Icon: "registry",
				Label:   a.T("availableChoiceButton", "what", a.text(search.Label), "choice", a.text(current.Name)),
				OnClick: func() { a.chooseSearch(d) },
			}).Shrink(1)
		}
		kit.Button(k, kit.ButtonSpec{
			ID: "install-by-name", Kind: kit.TextButton, Icon: "terminal", Label: a.T("availableInstallByName"),
			OnClick: func() { a.askInstallName(d.name, known, hasKnown, "") },
		})
	})
}

// detectedSection lists the SDKs on the machine that vfox can link: those that
// the plugin finds, where it can look, and those that the profiles find where
// other tools install them.
func (a *App) detectedSection(k kit.Ctx, d *detailState) {
	controller := d.controller
	// What the plugin can do is known once its files are.
	if _, known := controller.Files.Value(); !known || d.model.Vfox.Availability() != state.VfoxReady {
		return
	}
	d.model.System.EnsureInstalls()
	others := a.otherInstalls(d)
	canDetect := controller.CanDetect()
	if !canDetect && len(others) == 0 {
		return
	}
	detected := controller.Detected
	if canDetect && !detected.HasValue() && detected.Error() == nil && !detected.IsLoading() {
		detected.EnsureLoaded()
	}
	mui.Column(k.Context).Padding(0, gapXL, 0, gapXL).Children(func() {
		kit.GroupHeader(k, a.T("detectTitle"), func() {
			kit.IconButton(k, kit.IconButtonSpec{
				ID: "detect-again", Icon: "refresh", Tooltip: a.T("actionRefresh"), Disabled: canDetect && detected.IsLoading(),
				OnClick: func() {
					if canDetect {
						detected.Load()
					}
					d.model.System.RescanInstalls()
				},
			})
		})
		if canDetect {
			a.detectedList(k, d, nil, len(others) > 0)
		}
		a.otherList(k, d, others, nil)
		a.skippedList(k, d)
	})
}

// otherInstalls are the installs besides those of vfox of the plugin that it does
// not find itself.
func (a *App) otherInstalls(d *detailState) []foundSDK {
	var others []foundSDK
	for _, sdk := range d.model.System.Snapshot().Outside {
		if sdk.Plugin != d.name || !sdk.Added {
			continue
		}
		for _, install := range sdk.Installs {
			if !install.Detected {
				others = append(others, foundSDK{plugin: sdk.Plugin, added: true, install: install})
			}
		}
	}
	return others
}

// otherList lists installs that the plugin does not find itself, each with what
// links it; chosen runs after one was.
func (a *App) otherList(k kit.Ctx, d *detailState, others []foundSDK, chosen func()) {
	if len(others) == 0 {
		return
	}
	kit.GroupHeader(k, a.T("systemByOtherTools"), nil)
	items := make([]kit.ListItemSpec, len(others))
	for i, f := range others {
		items[i] = a.installItem(k, d.model, f, false, false, chosen)
	}
	kit.ListGroup(k, items...)
}

// detectedList is what the plugin found: each can be linked; chosen runs after
// one was. Where others were found besides, it says nothing of finding nothing.
func (a *App) detectedList(k kit.Ctx, d *detailState, chosen func(), others bool) {
	cs := k.Colors()
	detected := d.controller.Detected
	found, known := detected.Value()
	switch {
	case !known && detected.Error() == nil:
		mui.Row(k.Context).Gap(gapM).AlignItems(mui.Center).Padding(gapS, gapL).Children(func() {
			kit.LoadingIndicator(k, kit.LoadingSpec{ID: "detecting", Size: 32, Label: a.T("detectLoading")})
			kit.Label(k, a.T("detectLoading"), kit.Type(kit.BodyMedium), cs.OnSurfaceVariant).Grow(1).Shrink(1)
		})
	case !known:
		kit.Label(k, a.vfoxDetectError(detected.Error()), kit.Type(kit.BodyMedium), cs.Error, kit.Breakable()).Padding(gapS, gapL)
	case len(found) == 0 && others:
	case len(found) == 0:
		mui.Row(k.Context).Wrap().Gap(gapM).GapY(gapS).AlignItems(mui.Center).Padding(gapS, gapL).Children(func() {
			kit.Label(k, a.T("detectNone"), kit.Type(kit.BodyMedium), cs.OnSurfaceVariant)
			// The dialog that links one offers the folder with its actions.
			if chosen == nil {
				kit.Button(k, kit.ButtonSpec{
					ID: "detect-folder", Kind: kit.TextButton, Icon: "folder", Label: a.T("detectChooseFolder"),
					OnClick: func() { a.askLinkPath(d.name) },
				})
			}
		})
	default:
		mui.Column(k.Context).Gap(hairline).Children(func() {
			for i, install := range found {
				subtitle := install.Path
				if install.Note != "" {
					subtitle += " · " + install.Note
				}
				kit.ListItem(k, kit.ListItemSpec{
					ID: "found:" + install.Version, Title: install.Version, Subtitle: subtitle, SubtitleLines: 4,
					Position: kit.PositionOf(i, len(found)), Leading: icon(k, "detect"), Wrap: a.itemWraps(),
					Trailing: func() {
						kit.Button(k, kit.ButtonSpec{
							ID: "link:" + install.Version, Kind: kit.TonalButton, Icon: "link", Label: a.T("detectLink"),
							OnClick: func() {
								if chosen != nil {
									chosen()
								}
								a.linkOne(d.model, detectedSDK(d.name, install))
							},
						})
					},
				})
			}
		})
	}
}

// detectedSDK is what the plugin that is added as name found.
func detectedSDK(name string, install vfox.DetectedInstall) foundSDK {
	return foundSDK{plugin: name, added: true, install: state.OutsideInstall{
		Version: install.Version, Name: install.Version, Path: install.Path, Sources: []string{installs.SourcePlugin},
		Detected: true, Note: install.Note,
	}}
}

// skippedList lists what the plugin finds and vfox leaves out, with why.
func (a *App) skippedList(k kit.Ctx, d *detailState) {
	skipped := d.controller.Skipped()
	if len(skipped) == 0 {
		return
	}
	kit.GroupHeader(k, a.T("systemSkipped"), nil)
	items := make([]kit.ListItemSpec, len(skipped))
	for i, s := range skipped {
		items[i] = a.skippedItem(k, d.name, s)
	}
	kit.ListGroup(k, items...)
}

// askLinkExisting links an SDK that is on the machine already: one that the
// plugin finds, or the folder that the person chooses, which is all that there is
// for a plugin that cannot look.
func (a *App) askLinkExisting(d *detailState) {
	if d.model.Vfox.Availability() != state.VfoxReady || !d.controller.CanDetect() && len(a.otherInstalls(d)) == 0 {
		a.askLinkPath(d.name)
		return
	}
	if d.controller.CanDetect() {
		d.controller.Detected.Load()
	}
	a.env.ShowDialog("link-existing", func(k kit.Ctx, closeDialog func()) kit.DialogSpec {
		return kit.DialogSpec{
			Icon: "link", Title: a.T("linkExistingTitle", "name", d.name), MaxWidth: 560,
			Content: func() {
				others := a.otherInstalls(d)
				if d.controller.CanDetect() {
					a.detectedList(k, d, closeDialog, len(others) > 0)
				}
				a.otherList(k, d, others, closeDialog)
				a.skippedList(k, d)
				// The folder of an install that the plugin did not find is the last of
				// the choices, where a window that is short scrolls to it.
				mui.Row(k.Context).Margin(gapM, 0, 0, 0).Children(func() {
					kit.Button(k, kit.ButtonSpec{ID: "choose-folder", Kind: kit.TextButton, Icon: "folder", Label: a.T("detectChooseFolder"), OnClick: func() {
						closeDialog()
						a.askLinkPath(d.name)
					}})
				})
			},
			Actions: []func(){
				func() {
					kit.Button(k, kit.ButtonSpec{ID: "cancel", Kind: kit.TextButton, Label: a.T("actionCancel"), OnClick: closeDialog})
				},
			},
		}
	})
}

// facetRow shows the filter chips of the listed versions: the channels of Flutter,
// LTS and JavaFX, the architectures. A chip narrows the list; the chips of one
// group are alternatives, and the groups narrow each other.
func (a *App) facetRow(k kit.Ctx, controller *state.SdkDetailController) {
	groups := controller.Groups()
	if len(groups) == 0 {
		return
	}
	cs := k.Colors()
	selection := controller.Selection()
	mui.Row(k.Context).Wrap().Gap(gapS).GapY(gapS).AlignItems(mui.Center).Margin(0, gapXL, gapM, gapXL).Children(func() {
		for _, group := range groups {
			kit.Label(k, a.text(group.Label), kit.Type(kit.LabelLarge), cs.OnSurfaceVariant).Margin(0, gapXS, 0, 0)
			for _, chip := range group.Chips {
				id, value := group.ID, chip.Value
				kit.FilterChip(k, kit.ChipSpec{
					ID: "facet:" + id + ":" + value, Label: value, Selected: selection.Has(id, value),
					OnClick: func() { controller.ToggleFacet(id, value) },
				})
			}
		}
		if !selection.Empty() {
			kit.Button(k, kit.ButtonSpec{
				ID: "clear-facets", Kind: kit.TextButton, Label: a.T("availableClearFilters"), OnClick: controller.ClearFacets,
			})
		}
	})
}

// chooseSearch lets the user choose what a search lists, such as the
// distribution of Java, from a list that a field filters; the popular choices
// come first.
func (a *App) chooseSearch(d *detailState) {
	controller := d.controller
	known, hasKnown := controller.Profile()
	search := known.Search
	if !hasKnown || search == nil {
		return
	}
	var query string
	var list mui.ListState
	a.env.ShowDialog("choose-search", func(k kit.Ctx, closeDialog func()) kit.DialogSpec {
		var visible []profile.Choice
		for _, choice := range search.Choices {
			if choice.Matches(query) {
				visible = append(visible, choice)
			}
		}
		list.Key = func(i int) any { return "choice:" + visible[i].Value }
		current := controller.Search()
		return kit.DialogSpec{
			Icon: "registry", Title: a.text(search.Label), MaxWidth: 560, Tall: true,
			Content: func() {
				kit.TextField(k, kit.TextFieldSpec{
					ID: "query", Hint: a.T("searchChooseHint"), LeadingIcon: "search", Dense: true, AutoFocus: true, Text: &query,
				}).Margin(0, 0, gapM, 0)
				if len(visible) == 0 {
					kit.StatusMessage(k, kit.StatusSpec{Icon: "notFound", Title: a.T("searchChooseEmpty")}).Grow(1)
					return
				}
				mui.List(k.Context, &list, len(visible), func(i int) {
					choice := visible[i]
					selected := choice.Value == current
					details := []string{a.text(choice.Maker), choice.Value}
					if a.text(choice.Maker) == "" {
						details = details[1:]
					}
					kit.ListItem(k, kit.ListItemSpec{
						ID: "choice:" + choice.Value, Title: a.text(choice.Name), Subtitle: strings.Join(details, " · "),
						Position: kit.PositionOf(i, len(visible)), Selected: selected,
						Leading: func(foreground mui.Color) {
							if selected {
								kit.Icon(k, "check", 24, foreground, 0)
							} else {
								kit.Gap(k, 24, 0)
							}
						},
						Trailing: func() {
							if choice.Value == search.Default {
								kit.Tag(k, kit.TagSpec{Label: a.T("searchChoiceDefault")})
							}
						},
						OnClick: func() {
							closeDialog()
							a.applySearch(d, choice.Value)
						},
					}).Margin(0, 0, hairline, 0)
				}).Grow(1)
			},
			Actions: []func(){func() {
				kit.Button(k, kit.ButtonSpec{ID: "close", Kind: kit.TextButton, Label: a.T("actionClose"), OnClick: closeDialog})
			}},
		}
	})
}

// applySearch makes the choice the search of the plugin, and lists it. The choice
// is kept in the settings, so it is the search of the plugin from now on.
func (a *App) applySearch(d *detailState, value string) {
	if err := d.controller.ChooseSearch(value); err != nil {
		a.notify(describeError(err))
		return
	}
	d.available = mui.ListState{}
	d.controller.Versions.EnsureLoaded()
	a.invalidate()
}

// askInstallName installs a version by the name that the user types, which vfox
// resolves while it installs: `24` for the newest Node.js 24, `stable` for the
// release of a Flutter channel, `21-tem` for the newest Temurin 21. The names
// that the profile suggests are chips that fill the field.
func (a *App) askInstallName(name string, p profile.Profile, hasProfile bool, initial string) {
	text, problem := initial, ""
	useAfter := false
	guide := ""
	if hasProfile {
		guide = a.text(p.Guide)
	}
	a.env.ShowDialog("install-by-name", func(k kit.Ctx, closeDialog func()) kit.DialogSpec {
		cs := k.Colors()
		submit := func(use bool) func() {
			return func() {
				spec := strings.TrimSpace(text)
				switch {
				case spec == "":
					problem = a.T("installNameRequired")
				case strings.HasPrefix(spec, "-") || strings.ContainsAny(spec, " \t\r\n@"):
					problem = a.T("installNameInvalid")
				default:
					var command vfox.VfoxCommand
					var err error
					if use {
						command, err = a.model().Cli.InstallWithOptions(name, spec, vfox.InstallOptions{Use: true})
					} else {
						command, err = a.model().Cli.Install(name, spec)
					}
					if err != nil {
						problem = a.T("installNameInvalid")
						return
					}
					closeDialog()
					a.run(command, nil)
					a.navigate(destTasks)
				}
			}
		}
		return kit.DialogSpec{
			Icon: "terminal", Title: a.T("installNameTitle", "name", name), MaxWidth: 560,
			Content: func() {
				kit.TextField(k, kit.TextFieldSpec{
					ID: "name", Label: a.T("installNameField"), Helper: guide, Error: problem,
					AutoFocus: true, Text: &text, Monospace: true, OnSubmit: func(string) { submit(useAfter)() },
					OnChange: func(string) { problem = "" },
				})
				if hasProfile && len(p.Shorthands) > 0 {
					kit.Label(k, a.T("installNameExamples"), kit.Type(kit.LabelLarge), cs.OnSurfaceVariant).Margin(gapL, 0, gapS, 0)
					meaning := ""
					mui.Row(k.Context).Wrap().Gap(gapS).GapY(gapS).Children(func() {
						for _, shorthand := range p.Shorthands {
							chosen := strings.TrimSpace(text) == shorthand.Name
							if chosen {
								meaning = a.text(shorthand.Meaning)
							}
							kit.FilterChip(k, kit.ChipSpec{
								ID: "shorthand:" + shorthand.Name, Label: shorthand.Name, Selected: chosen,
								OnClick: func() { text, problem = shorthand.Name, "" },
							})
						}
					})
					if meaning != "" {
						kit.Label(k, meaning, kit.Type(kit.BodyMedium), cs.OnSurface).Margin(gapM, 0, 0, 0)
					}
				}
				a.switchRow(k, "use-after", a.T("installUseAfter"), useAfter, func(on bool) { useAfter = on })
			},
			Actions: []func(){
				func() {
					kit.Button(k, kit.ButtonSpec{ID: "cancel", Kind: kit.TextButton, Label: a.T("actionCancel"), OnClick: closeDialog})
				},
				func() {
					kit.Button(k, kit.ButtonSpec{ID: "confirm", Kind: kit.FilledButton, Icon: "install", Label: a.T("versionInstall"), OnClick: submit(useAfter)})
				},
			},
		}
	})
}

// switchRow is a switch of a dialog with its label in front of it: the label is the text of the row, and
// names the switch for assistive technology.
func (a *App) switchRow(k kit.Ctx, id, label string, on bool, change func(bool)) {
	cs := k.Colors()
	mui.Row(k.Context).AlignItems(mui.Center).Gap(gapM).Margin(gapL, 0, 0, 0).Children(func() {
		kit.Label(k, label, kit.Type(kit.BodyLarge), cs.OnSurface).Grow(1)
		kit.Switch(k, kit.SwitchSpec{ID: id, On: on, Label: label, OnChange: change})
	})
}

// askLinkPath links the SDK already on the machine at a directory the user
// names, as the version they name.
func (a *App) askLinkPath(name string) { a.askLink(a.model(), name, "", "", "") }

// askLink is askLinkPath in the environment of model, starting with a version and
// a directory, and with what keeps them from being linked.
func (a *App) askLink(model *state.EnvModel, name, version, path, problem string) {
	force := false
	versionProblem, pathProblem := problem, ""
	// checking says that vfox is asked about the name, and closed that the dialog
	// is gone, so that what it answers comes too late.
	checking, closed := false, false
	a.env.ShowDialog("link-manual", func(k kit.Ctx, closeDialog func()) kit.DialogSpec {
		submit := func() {
			if checking {
				return
			}
			versionProblem, pathProblem = "", ""
			trimmedVersion, trimmedPath := strings.TrimSpace(version), strings.TrimSpace(path)
			if trimmedVersion == "" || strings.HasPrefix(trimmedVersion, "-") || strings.ContainsAny(trimmedVersion, " \t\r\n@") {
				versionProblem = a.T("installNameInvalid")
			}
			if trimmedPath == "" {
				pathProblem = a.T("installNameRequired")
			}
			if versionProblem != "" || pathProblem != "" {
				return
			}
			if model.Vfox.Availability() == state.VfoxOutdated {
				a.notify(a.T("environmentReadOnly"))
				return
			}
			// vfox is asked whether the name can be linked, in the background.
			checking = true
			replace := force
			go func() {
				_, err := model.Link(name, trimmedVersion, trimmedPath, replace)
				a.post(func() {
					checking = false
					if closed {
						return
					}
					var linkProblem *state.LinkNameError
					switch {
					case errors.As(err, &linkProblem):
						versionProblem = a.linkProblem(linkProblem)
					case err != nil:
						versionProblem = describeError(err)
					default:
						closeDialog()
						a.navigate(destTasks)
					}
				})
			}()
		}
		return kit.DialogSpec{
			OnClose: func() { closed = true },
			Icon:    "link", Title: a.T("linkPathTitle", "name", name), MaxWidth: 560,
			Content: func() {
				kit.TextField(k, kit.TextFieldSpec{
					ID: "version", Label: a.T("linkVersionField"), Hint: a.T("linkVersionHint"), Error: versionProblem,
					AutoFocus: true, Text: &version, Monospace: true, OnSubmit: func(string) { submit() },
					OnChange: func(string) { versionProblem = "" },
				})
				// The button that browses is beside the field, as in the other dialogs that ask for a directory, and under it where the
				// room is short: a label that rests in a field has the room of the field, and not what a button at its end leaves.
				mui.Row(k.Context).Wrap().Gap(gapS).AlignItems(mui.Start).Margin(gapM, 0, 0, 0).Children(func() {
					kit.TextField(k, kit.TextFieldSpec{
						ID: "path", Label: a.T("linkPathField"), Helper: a.T("linkPathHelp"), Error: pathProblem,
						Text: &path, Monospace: true, OnSubmit: func(string) { submit() },
						OnChange: func(string) { pathProblem = "" },
					}).Grow(1).Shrink(1).Basis(scaled(k, 200))
					if !canBrowse(model) {
						return
					}
					a.browseButton(k, func() {
						a.choosePath(model, chooseOptions{Title: a.T("linkPathField"), Initial: strings.TrimSpace(path), Directory: true},
							func(picked string) { path, pathProblem = picked, "" },
							func() {
								pathProblem = a.T("environmentPathHidden", "name", a.environmentName(a.environmentInfo(model)))
							})
					}).Margin(gapS, 0, 0, 0)
				})
				a.switchRow(k, "force", a.T("linkForce"), force, func(on bool) { force = on })
			},
			Actions: []func(){
				func() {
					kit.Button(k, kit.ButtonSpec{ID: "cancel", Kind: kit.TextButton, Label: a.T("actionCancel"), OnClick: closeDialog})
				},
				func() {
					if checking {
						kit.LoadingIndicator(k, kit.LoadingSpec{ID: "linking", Size: 40})
						return
					}
					kit.Button(k, kit.ButtonSpec{ID: "confirm", Kind: kit.FilledButton, Icon: "link", Label: a.T("linkConfirm"), OnClick: submit})
				},
			},
		}
	})
}

// optionsBody is the tab of what is particular to a plugin: how its version names
// work, the environment variables that it reads, the version files that vfox reads
// through it, the names that it takes besides the listed versions, notes and
// documentation.
func (a *App) optionsBody(k kit.Ctx, d *detailState) detailBody {
	p, _ := d.controller.EffectiveProfile()
	return single("options", func() {
		mui.Column(k.Context).Padding(0, gapXL, gapXXL, gapXL).Children(func() {
			a.variablesSection(k, p)
			a.legacySection(k, p)
			a.aliasSection(k, d)
			a.tipsSection(k, p)
			a.docsSection(k, p)
		})
	})
}

// longText is the content of a list item that is a few sentences long.
func (a *App) longText(k kit.Ctx, text string, style kit.TextStyle) func(mui.Color) {
	return func(foreground mui.Color) { kit.Label(k, text, style, foreground) }
}

func (a *App) variablesSection(k kit.Ctx, p profile.Profile) {
	if len(p.Variables) == 0 {
		return
	}
	kit.GroupHeader(k, a.T("optionsVariables"), nil)
	var items []kit.ListItemSpec
	for _, variable := range p.Variables {
		items = append(items, a.variableItem(k, p, variable))
	}
	kit.ListGroup(k, items...)
}

// variableItem is an environment variable of a plugin: a switch for one that is
// on or off, and otherwise a button that changes it.
func (a *App) variableItem(k kit.Ctx, p profile.Profile, variable profile.Variable) kit.ListItemSpec {
	value := a.model().PluginVariable(variable.Key)
	subtitle := a.T("optionsVariableUnset")
	if value != "" {
		subtitle = value
		if preset, ok := variable.PresetFor(value); ok {
			subtitle = a.text(preset.Name) + " · " + value
		}
	}
	item := kit.ListItemSpec{
		ID: "variable:" + variable.Key, Wrap: a.itemWraps(),
		TitleWidget: func(foreground mui.Color) {
			mui.Row(k.Context).Wrap().Gap(gapS).Children(func() {
				kit.Label(k, a.text(variable.Label), kit.Type(kit.BodyLarge), foreground)
				if variable.Advanced {
					kit.Tag(k, kit.TagSpec{Label: a.T("optionsVariableAdvanced")})
				}
			})
		},
		Name: a.text(variable.Label),
		SubtitleWidget: func(secondary mui.Color) {
			mui.Column(k.Context).AlignItems(mui.Start).Children(func() {
				// The name of the variable is one word that has no space to break at, and the value is a few words or an address:
				// both break where the room ends, at the size of the text of the system.
				kit.Label(k, variable.Key, kit.Type(kit.BodyMedium), secondary, kit.Breakable())
				kit.Label(k, subtitle, kit.Type(kit.BodyMedium), secondary, kit.Lines(2), kit.Breakable())
			})
		},
		Trailing: func() {
			kit.Button(k, kit.ButtonSpec{
				ID: "change:" + variable.Key, Kind: kit.TonalButton, Label: a.T("optionsVariableChange"),
				OnClick: func() { a.askVariable(p, variable) },
			})
		},
	}
	if variable.Kind == profile.VariableToggle {
		on := value == variable.On
		toggle := func() {
			next := variable.On
			if on {
				next = variable.Off
			}
			a.setVariable(p, variable, next)
		}
		// A switch is narrow: it stays at the end of the item.
		item.Wrap = false
		item.Trailing = func() {
			kit.Switch(k, kit.SwitchSpec{ID: "toggle:" + variable.Key, On: on, Label: a.text(variable.Label), OnChange: func(bool) { toggle() }})
		}
		item.OnClick = toggle
	}
	return item
}

// setVariable sets a variable of a plugin to a value that it takes, after a
// question for a value from a profile that the application does not ship.
func (a *App) setVariable(p profile.Profile, variable profile.Variable, value string) {
	apply := func() {
		if err := a.model().SetPluginVariable(p, variable.Key, value); err != nil {
			a.notify(describeError(err))
			return
		}
		a.notify(a.T("settingsSaved"))
	}
	if !variable.NeedsConfirmation(value) {
		apply()
		return
	}
	a.confirm("variable-confirm", confirmation{
		Title: a.T("variableConfirmTitle"), Icon: "warning",
		Body:         a.T("variableConfirmBody", "key", variable.Key, "value", strings.TrimSpace(value)),
		ConfirmLabel: a.T("variableConfirmAction"), OnConfirm: apply,
	})
}

// askVariable sets an environment variable that the plugin reads: a mirror
// address or a text that is typed or picked from the ones that were checked, or
// one of the values of a choice.
func (a *App) askVariable(p profile.Profile, variable profile.Variable) {
	text, problem := a.model().PluginVariable(variable.Key), ""
	a.env.ShowDialog("variable", func(k kit.Ctx, closeDialog func()) kit.DialogSpec {
		cs := k.Colors()
		submit := func() {
			var invalid *profile.ValueError
			switch err := variable.Validate(text); {
			case errors.As(err, &invalid) && invalid.Reason == profile.ReasonChoice:
				problem = a.T("variableInvalidChoice")
			case errors.As(err, &invalid) && invalid.Reason == profile.ReasonText:
				problem = a.T("variableInvalidText")
			case err != nil:
				problem = a.T("variableInvalidAddress")
			default:
				closeDialog()
				a.setVariable(p, variable, text)
			}
		}
		return kit.DialogSpec{
			Icon: "install", Title: a.text(variable.Label), MaxWidth: 560,
			Content: func() {
				kit.Label(k, a.text(variable.Help), kit.Type(kit.BodyMedium), cs.OnSurfaceVariant)
				kit.Label(k, variable.Key, kit.Type(kit.LabelMedium), cs.OnSurfaceVariant, kit.Monospace()).Margin(gapS, 0, 0, 0)
				if variable.Kind == profile.VariableURL || variable.Kind == profile.VariableText {
					label := a.T("variableAddress")
					if variable.Kind == profile.VariableText {
						label = a.T("variableValue")
					}
					kit.TextField(k, kit.TextFieldSpec{
						ID: "value", Label: label, Hint: variable.Example, Error: problem, AutoFocus: true, Text: &text,
						Monospace: true, OnSubmit: func(string) { submit() }, OnChange: func(string) { problem = "" },
					}).Margin(gapL, 0, 0, 0)
				} else if problem != "" {
					kit.Label(k, problem, kit.Type(kit.BodySmall), cs.Error).Margin(gapS, 0, 0, 0)
				}
				kit.Label(k, a.T("variablePresets"), kit.Type(kit.LabelLarge), cs.OnSurfaceVariant).Margin(gapL, 0, gapS, 0)
				mui.Row(k.Context).Wrap().Gap(gapS).GapY(gapS).Children(func() {
					kit.FilterChip(k, kit.ChipSpec{
						ID: "preset:default", Label: a.T("variableDefaultOption"), Selected: strings.TrimSpace(text) == "",
						OnClick: func() { text, problem = "", "" },
					})
					for _, preset := range variable.Presets {
						kit.FilterChip(k, kit.ChipSpec{
							ID: "preset:" + preset.Value, Label: a.text(preset.Name), Selected: strings.TrimSpace(text) == preset.Value,
							OnClick: func() { text, problem = preset.Value, "" },
						})
					}
				})
			},
			Actions: []func(){
				func() {
					kit.Button(k, kit.ButtonSpec{ID: "cancel", Kind: kit.TextButton, Label: a.T("actionCancel"), OnClick: closeDialog})
				},
				func() {
					kit.Button(k, kit.ButtonSpec{ID: "confirm", Kind: kit.FilledButton, Label: a.T("actionSave"), OnClick: submit})
				},
			},
		}
	})
}

func (a *App) legacySection(k kit.Ctx, p profile.Profile) {
	if len(p.LegacyFiles) == 0 {
		return
	}
	a.model().VfoxConfig.EnsureLoaded()
	if !a.model().VfoxConfig.HasValue() {
		return
	}
	kit.GroupHeader(k, a.T("optionsLegacy"), nil)
	enable := a.configSwitch(k, keyLegacyEnable, "", a.T("configLegacyEnable"), "")
	enable.Leading, enable.Wrap = nil, a.itemWraps()
	enable.SubtitleWidget = func(mui.Color) {
		mui.Row(k.Context).Wrap().Gap(gapS).GapY(gapS).Margin(gapS, 0, 0, 0).Children(func() {
			for _, file := range p.LegacyFiles {
				kit.Tag(k, kit.TagSpec{Label: file})
			}
		})
	}
	items := []kit.ListItemSpec{enable}
	if p.LegacyStrategy {
		strategy := a.configChoice(k, keyLegacyStrategy, a.T("configLegacyStrategy"), []kit.Choice{
			{Value: "specified", Label: a.T("strategySpecified")},
			{Value: "latest_installed", Label: a.T("strategyLatestInstalled")},
			{Value: "latest_available", Label: a.T("strategyLatestAvailable")},
		})
		strategy.Leading = nil
		items = append(items, strategy)
	}
	kit.ListGroup(k, items...)
}

func (a *App) aliasSection(k kit.Ctx, d *detailState) {
	kit.GroupHeader(k, a.T("aliasTitle"), nil)
	aliases := d.controller.Aliases
	switch {
	case !aliases.HasValue() && aliases.Error() == nil:
		aliases.EnsureLoaded()
		mui.Column(k.Context).Height(120).Children(func() {
			a.loadingOrError(k, a.T("settingsVfoxConfigError"), nil, func() { aliases.Load() })
		})
		return
	case aliases.Error() != nil:
		mui.Column(k.Context).Height(120).Children(func() {
			a.loadingOrError(k, a.T("settingsVfoxConfigError"), aliases.Error(), func() { aliases.Load() })
		})
		return
	}
	values, _ := aliases.Value()
	var items []kit.ListItemSpec
	for _, alias := range values {
		if alias.Sdk != d.name {
			continue
		}
		items = append(items, kit.ListItemSpec{
			ID: "alias:" + alias.Alias, Title: alias.Alias, Subtitle: alias.Target,
			Trailing: func() {
				kit.Button(k, kit.ButtonSpec{
					ID: "unset:" + alias.Alias, Kind: kit.TextButton, Label: a.T("aliasUnset"), Danger: true,
					OnClick: func() {
						command, err := a.model().Cli.AliasUnset(d.name, alias.Alias)
						if err != nil {
							a.notify(describeError(err))
							return
						}
						a.run(command, nil)
					},
				})
			},
		})
	}
	if len(items) > 0 {
		kit.ListGroup(k, items...)
	}
	mui.Row(k.Context).Margin(gapM, 0, 0, gapL).Children(func() {
		// The button gives way to the one beside it: its label goes on another line where the room is short, and the button that
		// refreshes is not pushed out of the window.
		kit.Button(k, kit.ButtonSpec{
			ID: "alias-set", Kind: kit.TonalButton, Icon: "add", Label: a.T("aliasSet"),
			OnClick: func() { a.askAliasSet(d) },
		}).Shrink(1)
		kit.IconButton(k, kit.IconButtonSpec{
			ID: "alias-refresh", Icon: "refresh", Tooltip: a.T("actionRefresh"),
			OnClick: func() { aliases.Load() },
		})
	})
}

func (a *App) askAliasSet(d *detailState) {
	a.askAliasSetFor(d, "")
}

func (a *App) askAliasSetFor(d *detailState, initialVersion string) {
	alias, version := "", initialVersion
	aliasProblem, versionProblem := "", ""
	if version == "" {
		if sdk, ok := a.model().InstalledSdk(d.name); ok && len(sdk.Versions) > 0 {
			if sdk.HasCurrent {
				version = sdk.Current
			} else {
				version = sdk.Versions[0]
			}
		}
	}
	a.env.ShowDialog("alias-set", func(k kit.Ctx, closeDialog func()) kit.DialogSpec {
		submit := func() {
			aliasProblem, versionProblem = "", ""
			trimmedAlias, trimmedVersion := strings.TrimSpace(alias), strings.TrimSpace(version)
			if trimmedAlias == "" || strings.HasPrefix(trimmedAlias, "-") || strings.ContainsAny(trimmedAlias, " \t\r\n@") {
				aliasProblem = a.T("installNameInvalid")
			}
			if trimmedVersion == "" || strings.HasPrefix(trimmedVersion, "-") || strings.ContainsAny(trimmedVersion, " \t\r\n@") {
				versionProblem = a.T("installNameInvalid")
			}
			if aliasProblem != "" || versionProblem != "" {
				return
			}
			command, err := a.model().Cli.AliasSet(d.name, trimmedAlias, trimmedVersion)
			if err != nil {
				aliasProblem = a.T("installNameInvalid")
				return
			}
			closeDialog()
			a.run(command, nil)
		}
		return kit.DialogSpec{
			Icon: "alias", Title: a.T("aliasDialogTitle", "name", d.name), MaxWidth: 560,
			Content: func() {
				kit.TextField(k, kit.TextFieldSpec{
					ID: "alias", Label: a.T("aliasField"), Hint: a.T("aliasHint"), Error: aliasProblem,
					AutoFocus: true, Text: &alias, Monospace: true, OnSubmit: func(string) { submit() },
					OnChange: func(string) { aliasProblem = "" },
				})
				kit.TextField(k, kit.TextFieldSpec{
					ID: "version", Label: a.T("linkVersionField"), Hint: a.T("linkVersionHint"), Error: versionProblem,
					Text: &version, Monospace: true, OnSubmit: func(string) { submit() },
					OnChange: func(string) { versionProblem = "" },
				}).Margin(gapM, 0, 0, 0)
			},
			Actions: []func(){
				func() {
					kit.Button(k, kit.ButtonSpec{ID: "cancel", Kind: kit.TextButton, Label: a.T("actionCancel"), OnClick: closeDialog})
				},
				func() {
					kit.Button(k, kit.ButtonSpec{ID: "confirm", Kind: kit.FilledButton, Icon: "add", Label: a.T("aliasConfirm"), OnClick: submit})
				},
			},
		}
	})
}

func (a *App) tipsSection(k kit.Ctx, p profile.Profile) {
	if len(p.Tips) == 0 {
		return
	}
	kit.GroupHeader(k, a.T("optionsTips"), nil)
	var items []kit.ListItemSpec
	for i, tip := range p.Tips {
		items = append(items, kit.ListItemSpec{
			ID:          fmt.Sprintf("tip:%d", i),
			TitleWidget: a.longText(k, a.text(tip), kit.Type(kit.BodyMedium)),
		})
	}
	kit.ListGroup(k, items...)
}

func (a *App) docsSection(k kit.Ctx, p profile.Profile) {
	if len(p.Docs) == 0 {
		return
	}
	cs := k.Colors()
	kit.GroupHeader(k, a.T("optionsDocs"), nil)
	var items []kit.ListItemSpec
	for _, link := range p.Docs {
		address := a.text(link.URL)
		items = append(items, kit.ListItemSpec{
			ID: "doc:" + link.URL.EN, Title: a.text(link.Title),
			Trailing: func() { kit.Icon(k, "openInNew", 24, cs.OnSurfaceVariant, 0) },
			OnClick:  func() { a.openURL(address) },
		})
	}
	kit.ListGroup(k, items...)
}
