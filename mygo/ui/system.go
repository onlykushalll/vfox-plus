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

// The page of the SDKs of the system: what the plugins find that vfox does not
// manage yet, which can be linked one at a time or several at once, and the
// plugins that could be added for the commands that are there
// (docs/en/dev/ui-spec.md#sdks-of-the-system).

import (
	"errors"
	"strings"

	mui "github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/state"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/shapes"
)

// foundSDK is an SDK that a plugin found and vfox can link.
type foundSDK struct {
	plugin, version, path, note string
}

// key tells the SDKs found apart.
func (f foundSDK) key() string { return f.plugin + "\x00" + f.version + "\x00" + f.path }

// found are the SDKs that the plugins find, in the order of the plugins.
func found(snapshot state.SystemSDKs) []foundSDK {
	var list []foundSDK
	for _, plugin := range snapshot.Plugins {
		for _, install := range plugin.Found {
			list = append(list, foundSDK{plugin: plugin.Plugin, version: install.Version, path: install.Path, note: install.Note})
		}
	}
	return list
}

// systemPage is the page of the SDKs of the system.
func (a *App) systemPage(k kit.Ctx) {
	model := a.model()
	system := model.System
	system.Ensure()
	snapshot := system.Snapshot()
	list := found(snapshot)
	selected := a.selectedFound(list)
	kit.Pane(k, func() {
		mui.Scroll(k.Context).Grow(1).Children(func() {
			back := func() {
				kit.IconButton(k, kit.IconButtonSpec{ID: "back", Icon: "back", Tooltip: a.T("actionBack"), OnClick: func() { a.showSdk("") }})
			}
			var actions []func()
			actions = append(actions, func() {
				if snapshot.Scanning {
					kit.LoadingIndicator(k, kit.LoadingSpec{ID: "system-scanning", Size: 40, Label: a.T("systemScanning")})
					return
				}
				a.refreshButton(k, "system-refresh", false, func() { system.Rescan() })
			})
			if len(selected) > 0 {
				actions = append(actions, func() {
					kit.Button(k, kit.ButtonSpec{
						ID: "system-link", Kind: kit.FilledButton, Icon: "link", Label: a.T("systemLinkSelected", "count", len(selected)),
						OnClick: func() { a.askLinkSelected(model, selected) },
					})
				})
			}
			kit.PageHeader(k, a.T("systemTitle"), a.T("systemSubtitle"), back, actions...)
			kit.ContentWidth(k, 840, func() {
				mui.Column(k.Context).Padding(0, gapXL, gapXXL, gapXL).Children(func() { a.systemBody(k, model, snapshot, list) })
			})
		})
	}).Grow(1)
}

// selectedFound are the SDKs of list that the person selected.
func (a *App) selectedFound(list []foundSDK) []foundSDK {
	var selected []foundSDK
	for _, f := range list {
		if a.pages.systemSelected[f.key()] {
			selected = append(selected, f)
		}
	}
	return selected
}

// systemBody is what the page of the SDKs of the system holds.
func (a *App) systemBody(k kit.Ctx, model *state.EnvModel, snapshot state.SystemSDKs, list []foundSDK) {
	cs := k.Colors()
	if snapshot.Err != nil {
		kit.ListGroup(k, kit.ListItemSpec{
			ID: "system-error", Title: a.T("sdksLoadError"), Subtitle: describeError(snapshot.Err), SubtitleLines: 3, Leading: icon(k, "error"),
			Trailing: func() {
				kit.Button(k, kit.ButtonSpec{ID: "system-retry", Kind: kit.TonalButton, Label: a.T("actionRetry"), OnClick: func() { model.System.Rescan() }})
			},
		})
		return
	}
	if len(snapshot.Plugins) == 0 && len(snapshot.Suggestions) == 0 && !snapshot.Scanning {
		a.systemEmpty(k, a.T("systemNoPlugins"), func() {
			kit.Button(k, kit.ButtonSpec{ID: "system-add", Kind: kit.FilledButton, Icon: "add", Label: a.T("navAddPlugin"), OnClick: a.showRegistry})
		})
		return
	}
	var looking []string
	for _, plugin := range snapshot.Plugins {
		if plugin.State == state.DetectionRunning || plugin.State == state.DetectionPending {
			looking = append(looking, plugin.Plugin)
		}
	}
	if len(looking) > 0 {
		text := a.T("systemScanning")
		if len(looking) <= 4 {
			text = a.T("systemScanningPlugins", "names", strings.Join(looking, ", "))
		}
		kit.Label(k, text, kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Breakable()).Margin(0, gapL, gapS, gapL)
	}
	if len(list) > 0 {
		a.systemFound(k, model, list)
	} else if !snapshot.Scanning && len(snapshot.Plugins) > 0 {
		a.systemEmpty(k, a.T("systemNone"), nil)
	}
	a.systemSuggestions(k, model, snapshot.Suggestions)
	a.systemWithoutLook(k, snapshot)
	a.systemSkipped(k, snapshot)
}

// systemEmpty is the message of a page with nothing to show, with what to do.
func (a *App) systemEmpty(k kit.Ctx, title string, action func()) {
	spec := kit.StatusSpec{Icon: "detect", Shape: shapes.ShapeClover4, Title: title}
	if action != nil {
		spec.Actions = []func(){action}
	}
	kit.StatusMessage(k, spec).Margin(gapXL, 0)
}

// systemFound lists the SDKs that can be linked, which a press selects.
func (a *App) systemFound(k kit.Ctx, model *state.EnvModel, list []foundSDK) {
	cs := k.Colors()
	all := len(a.selectedFound(list)) == len(list)
	kit.GroupHeader(k, a.T("systemFound"), func() {
		label := a.T("systemSelectAll")
		if all {
			label = a.T("systemSelectNone")
		}
		kit.Button(k, kit.ButtonSpec{ID: "system-select-all", Kind: kit.TextButton, Label: label, OnClick: func() {
			if a.pages.systemSelected == nil {
				a.pages.systemSelected = map[string]bool{}
			}
			for _, f := range list {
				a.pages.systemSelected[f.key()] = !all
			}
		}})
	})
	var items []kit.ListItemSpec
	for _, f := range list {
		subtitle := f.path
		if f.note != "" {
			subtitle += " · " + f.note
		}
		title := f.plugin + " " + f.version
		chosen := a.pages.systemSelected[f.key()]
		items = append(items, kit.ListItemSpec{
			ID: "system:" + f.key(), Title: title, Subtitle: subtitle, SubtitleLines: 3, Selected: chosen, Wrap: a.pageWidth(k) < a.wrapItemWidth(),
			Name: a.T("systemSelect", "name", title) + ", " + subtitle,
			Leading: func(foreground mui.Color) {
				if chosen {
					kit.Icon(k, "current", 40, cs.Primary, 1)
					return
				}
				avatar(k, f.plugin, 40)
			},
			Trailing: func() {
				kit.Button(k, kit.ButtonSpec{
					ID: "link:" + f.key(), Kind: kit.TonalButton, Icon: "link", Label: a.T("detectLink"),
					OnClick: func() { a.linkOne(model, f) },
				})
			},
			OnClick: func() {
				if a.pages.systemSelected == nil {
					a.pages.systemSelected = map[string]bool{}
				}
				a.pages.systemSelected[f.key()] = !chosen
			},
		})
	}
	kit.ListGroup(k, items...)
}

// systemSuggestions lists the plugins that could be added for the commands that
// are there.
func (a *App) systemSuggestions(k kit.Ctx, model *state.EnvModel, suggestions []state.PluginSuggestion) {
	if len(suggestions) == 0 {
		return
	}
	kit.GroupHeader(k, a.T("systemSuggestions"), nil)
	var items []kit.ListItemSpec
	for _, s := range suggestions {
		commands := make([]string, len(s.Commands))
		for i, c := range s.Commands {
			commands[i] = c.Name + " (" + c.Path + ")"
		}
		adding := model.Tasks.ActiveTask(vfox.OperationAddPlugin, s.Plugin, "") != nil
		items = append(items, kit.ListItemSpec{
			ID: "suggestion:" + s.Plugin, Title: s.Plugin, Wrap: a.pageWidth(k) < a.wrapItemWidth(),
			Subtitle: a.T("systemSuggestion", "commands", strings.Join(commands, ", ")), SubtitleLines: 3,
			Leading: func(mui.Color) { avatar(k, s.Plugin, 40) },
			Trailing: func() {
				if adding {
					kit.LoadingIndicator(k, kit.LoadingSpec{ID: "adding:" + s.Plugin, Size: 40})
					return
				}
				kit.Button(k, kit.ButtonSpec{
					ID: "add:" + s.Plugin, Kind: kit.TonalButton, Icon: "add", Label: a.T("systemAddPlugin"),
					OnClick: func() {
						command, err := model.Cli.AddPlugin(s.Plugin, "", "")
						a.runIn(model, command, err)
					},
				})
			},
		})
	}
	kit.ListGroup(k, items...)
}

// systemWithoutLook lists the plugins that cannot look, whose SDKs are linked by
// hand, and those whose look failed.
func (a *App) systemWithoutLook(k kit.Ctx, snapshot state.SystemSDKs) {
	var unsupported, failed []kit.ListItemSpec
	for _, plugin := range snapshot.Plugins {
		name := plugin.Plugin
		manual := func() {
			kit.Button(k, kit.ButtonSpec{
				ID: "manual:" + name, Kind: kit.TextButton, Icon: "folder", Label: a.T("systemLinkFolder"),
				OnClick: func() { a.askLinkPath(name) },
			})
		}
		switch plugin.State {
		case state.DetectionUnsupported:
			unsupported = append(unsupported, kit.ListItemSpec{
				ID: "unsupported:" + name, Title: name, Subtitle: a.T("detectUnsupported"), Wrap: a.pageWidth(k) < a.wrapItemWidth(),
				Leading: func(mui.Color) { avatar(k, name, 40) }, Trailing: manual,
			})
		case state.DetectionFailed:
			item := kit.ListItemSpec{
				ID: "failed:" + name, Title: name, Subtitle: a.vfoxDetectError(plugin.Err), SubtitleLines: 3, Wrap: true,
				Leading: func(mui.Color) { avatar(k, name, 40) },
			}
			model := a.model()
			item.Trailing = func() {
				mui.Row(k.Context).Wrap().Gap(gapS).Children(func() {
					if !errors.Is(plugin.Err, vfox.ErrDetectBrokenOnWindows) {
						kit.Button(k, kit.ButtonSpec{
							ID: "retry:" + name, Kind: kit.TonalButton, Label: a.T("actionRetry"),
							OnClick: func() {
								go func() { _, _ = model.System.Detect(name) }()
							},
						})
					}
					manual()
				})
			}
			failed = append(failed, item)
		}
	}
	if len(failed) > 0 {
		kit.GroupHeader(k, a.T("systemFailed"), nil)
		kit.ListGroup(k, failed...)
	}
	if len(unsupported) > 0 {
		kit.GroupHeader(k, a.T("systemUnsupported"), nil)
		kit.ListGroup(k, unsupported...)
	}
}

// systemSkipped lists what the plugins find and vfox leaves out, with why.
func (a *App) systemSkipped(k kit.Ctx, snapshot state.SystemSDKs) {
	var items []kit.ListItemSpec
	for _, plugin := range snapshot.Plugins {
		for _, skipped := range plugin.Skipped {
			items = append(items, a.skippedItem(k, plugin.Plugin, skipped))
		}
	}
	if len(items) == 0 {
		return
	}
	kit.GroupHeader(k, a.T("systemSkipped"), nil)
	kit.ListGroup(k, items...)
}

// skippedItem is an SDK that vfox leaves out, with why.
func (a *App) skippedItem(k kit.Ctx, plugin string, skipped vfox.SkippedInstall) kit.ListItemSpec {
	why := skipped.Message
	switch skipped.Reason {
	case vfox.SkipInstalled:
		why = a.T("systemSkippedInstalled", "version", skipped.Existing)
	case vfox.SkipLinked:
		why = a.T("systemSkippedLinked", "version", skipped.Existing)
	case vfox.SkipAlias:
		why = a.T("systemSkippedAlias", "version", skipped.Version)
	}
	if skipped.Path != "" {
		why += " · " + skipped.Path
	}
	return kit.ListItemSpec{
		ID: "skipped:" + plugin + "@" + skipped.Version + skipped.Path, Title: plugin + " " + skipped.Version, Subtitle: why, SubtitleLines: 2,
		Leading: func(mui.Color) { avatar(k, plugin, 40) },
	}
}

// linkOne links an SDK found as the version that its plugin names, and asks for
// another name where that one cannot be linked.
func (a *App) linkOne(model *state.EnvModel, f foundSDK) {
	if model.Vfox.Availability() == state.VfoxOutdated {
		a.notify(a.T("environmentReadOnly"))
		return
	}
	go func() {
		_, err := model.Link(f.plugin, f.version, f.path, false)
		a.post(func() {
			var problem *state.LinkNameError
			switch {
			case errors.As(err, &problem):
				a.askLink(model, f.plugin, f.version+"-system", f.path, a.linkProblem(problem))
			case err != nil:
				a.notify(describeError(err))
			default:
				delete(a.pages.systemSelected, f.key())
				a.notify(a.T("systemLinked", "count", 1))
			}
		})
	}()
}

// askLinkSelected asks whether the SDKs selected are to be linked, and links
// them one at a time.
func (a *App) askLinkSelected(model *state.EnvModel, list []foundSDK) {
	if model.Vfox.Availability() == state.VfoxOutdated {
		a.notify(a.T("environmentReadOnly"))
		return
	}
	lines := make([]string, len(list))
	for i, f := range list {
		lines[i] = f.plugin + "@" + f.version + " ← " + f.path
	}
	a.confirm("link-selected", confirmation{
		Icon: "link", Title: a.T("systemLinkTitle", "count", len(list)),
		Body:         a.T("systemLinkBody") + "\n\n" + strings.Join(lines, "\n"),
		ConfirmLabel: a.T("linkConfirm"),
		OnConfirm: func() {
			go func() {
				queued := 0
				var failures []string
				var keys []string
				for _, f := range list {
					if _, err := model.Link(f.plugin, f.version, f.path, false); err != nil {
						var problem *state.LinkNameError
						if errors.As(err, &problem) {
							failures = append(failures, a.linkProblem(problem))
						} else {
							failures = append(failures, f.plugin+"@"+f.version+": "+describeError(err))
						}
						continue
					}
					queued++
					keys = append(keys, f.key())
				}
				a.post(func() {
					for _, key := range keys {
						delete(a.pages.systemSelected, key)
					}
					said := a.T("systemLinked", "count", queued)
					if len(failures) > 0 {
						said += " · " + strings.Join(failures, " · ")
					}
					a.notify(said)
				})
			}()
		},
	})
}

// linkProblem says why a name cannot be linked.
func (a *App) linkProblem(problem *state.LinkNameError) string {
	name := problem.Sdk + "@" + problem.Name
	switch problem.Problem {
	case state.LinkNameInstalled:
		return a.T("linkProblemInstalled", "name", name)
	case state.LinkNameLinked:
		return a.T("linkProblemLinked", "name", name, "target", problem.Target)
	case state.LinkNameAlias:
		return a.T("linkProblemAlias", "name", problem.Name, "target", problem.Sdk+"@"+problem.Target)
	}
	return a.T("installNameInvalid")
}
