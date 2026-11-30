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

// The page of the SDKs of the system that vfox does not manage yet, which the
// desktop has too (docs/en/dev/ui-spec.md#sdks-of-the-system): the SDKs that other
// tools installed and those that the plugins find, which can be linked one at a time
// or several at once, the plugins that could be added, and what cannot be looked for
// or linked. The computer lists them by SDK (remote.System.Outside; see
// page_system_outside.go). One with an older vfox+ lists what its plugins find and
// the plugins that could be added, which this file shows. What links them is in
// page_system_link.go.

import (
	"context"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/shapes"
)

// foundOf are the links that link what the plugins find.
func foundOf(system remote.System) []remote.TaskRequest {
	var links []remote.TaskRequest
	for _, plugin := range system.Plugins {
		for _, install := range plugin.Found {
			links = append(links, remote.TaskRequest{
				Operation: remote.RequestLink, Sdk: plugin.Plugin, Version: install.Version, Path: install.Path,
			})
		}
	}
	return links
}

// unmanaged counts the SDKs of the system that vfox does not manage yet and can
// link: the installs that the computer lists by SDK, but for those whose folder
// holds other programs, or, from a computer with an older vfox+, what its plugins
// find.
func unmanaged(system remote.System) int {
	if system.Outside == nil {
		return len(foundOf(system))
	}
	count := 0
	for _, sdk := range system.Outside {
		count += len(linkablePicks(sdk, sdk.Installs))
	}
	return count
}

// openSystem opens the page of the SDKs of the system.
func (r *Root) openSystem() { r.app.Push(app.Page{Kind: app.PageSystem}) }

// systemActions are the buttons of the bar of the page: looking again.
func (r *Root) systemActions(k kit.Ctx) []func() {
	resource := r.service.System()
	value, loaded := resource.Value()
	return []func(){func() {
		if resource.Loading() || loaded && value.Scanning {
			kit.LoadingIndicator(k, kit.LoadingSpec{ID: "systemScanning", Size: 40, Label: i18n.Text("systemScanning")})
			return
		}
		kit.IconButton(k, kit.IconButtonSpec{ID: "systemRefresh", Icon: "refresh", Tooltip: i18n.Text("refresh"), OnClick: r.service.RescanSystem})
	}}
}

// systemPage lists the SDKs of the system: by SDK where the computer lists them so,
// and what the plugins of an older one find.
func (r *Root) systemPage(k kit.Ctx) {
	resource := r.service.System()
	value, loaded := resource.Value()
	switch {
	case !loaded && resource.Err() != nil:
		statusView(k, kit.StatusSpec{
			Icon: "error", IsError: true, Title: noticeText(app.KindOf(resource.Err())),
			Actions: []func(){func() {
				kit.Button(k, kit.ButtonSpec{ID: "systemRetry", Kind: kit.TonalButton, Label: i18n.Text("retry"), OnClick: r.service.RescanSystem})
			}},
		})
	case !loaded:
		sdkLoading(k)
	case value.Error != "":
		statusView(k, kit.StatusSpec{Icon: "error", IsError: true, Title: value.Error})
	case value.Outside != nil:
		r.systemOutside(k, value)
	case len(value.Plugins) == 0 && len(value.Suggestions) == 0 && !value.Scanning:
		statusView(k, kit.StatusSpec{Icon: "detect", Shape: shapes.ShapeClover4, Title: i18n.Text("systemNoPlugins")})
	default:
		r.systemOlder(k, value)
	}
}

// systemOlder lists what the plugins of a computer with an older vfox+ find, the
// plugins that could be added, and what cannot be looked for or linked.
func (r *Root) systemOlder(k kit.Ctx, value remote.System) {
	cs := k.Colors()
	links := foundOf(value)
	ui.Scroll(k.Context).Grow(1).Shrink(1).Children(func() {
		ui.Column(k.Context).Padding(0, 16, 24, 16).Gap(8).Children(func() {
			kit.Label(k, i18n.Text("systemSubtitle"), kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Breakable()).Margin(0, 16)
			problems := r.systemProblemsOf(k, value.Plugins)
			systemLookingLine(k, problems.looking)
			switch {
			case len(links) > 0:
				r.systemFound(k, value, links)
			case !value.Scanning && len(value.Plugins) > 0:
				kit.Label(k, i18n.Text("systemNone"), kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Breakable()).Margin(8, 16)
			}
			r.systemSuggestions(k, value.Suggestions)
			problems.groups(k)
		})
	})
}

// systemProblems is what the plugins say besides what they find: those that still
// look, and the items of those that failed, of those that cannot look, and of what
// vfox leaves out.
type systemProblems struct {
	looking                      []string
	failed, unsupported, skipped []kit.ListItemSpec
}

// systemProblemsOf reads what the plugins say besides what they find. A plugin
// that cannot look, or whose look failed, has its folder linked by hand.
func (r *Root) systemProblemsOf(k kit.Ctx, plugins []remote.PluginDetection) systemProblems {
	var problems systemProblems
	for _, plugin := range plugins {
		name := plugin.Plugin
		manual := func() {
			env := k.Env
			kit.Button(k, kit.ButtonSpec{
				ID: "manual/" + name, Kind: kit.TextButton, Icon: "folder", Label: i18n.Text("systemLinkFolder"),
				OnClick: func() { r.availOpenLink(env, name) },
			})
		}
		switch plugin.State {
		case remote.DetectionRunning, remote.DetectionPending:
			problems.looking = append(problems.looking, name)
		case remote.DetectionUnsupported:
			problems.unsupported = append(problems.unsupported, kit.ListItemSpec{
				ID: "unsupported/" + name, Title: name, Subtitle: i18n.Text("systemCannotLook"), Wrap: true,
				Leading: func(ui.Color) { sdkAvatar(k, name, 40) }, Trailing: manual,
			})
		case remote.DetectionFailed:
			why, trailing := plugin.Error, manual
			if plugin.Reason == remote.ReasonBrokenOnWindows {
				// Looking again would fail again.
				why = i18n.Text("detectBrokenOnWindows")
			} else {
				trailing = func() {
					// The buttons go one under the other where both do not fit a line.
					ui.Row(k.Context).Wrap().Gap(4).GapY(4).AlignItems(ui.Center).MaxWidthPercent(100).MinWidth(0).Children(func() {
						kit.IconButton(k, kit.IconButtonSpec{
							ID: "retry/" + name, Icon: "refresh", Tooltip: i18n.Text("retry"), OnClick: func() { r.detectAgain(name) },
						})
						manual()
					})
				}
			}
			problems.failed = append(problems.failed, kit.ListItemSpec{
				ID: "failed/" + name, Title: name, Subtitle: why, SubtitleLines: 3, Wrap: true,
				Leading: func(ui.Color) { sdkAvatar(k, name, 40) }, Trailing: trailing,
			})
		}
		for _, s := range plugin.Skipped {
			problems.skipped = append(problems.skipped, skippedItem(k, name, s))
		}
	}
	return problems
}

// detectAgain has the computer look again with the plugin name, whose look failed.
func (r *Root) detectAgain(name string) {
	r.Do(func(ctx context.Context) error { return r.service.Detect(ctx, name) }, "")
}

// groups lists the plugins that failed, those that cannot look and what vfox leaves
// out, each under its title.
func (p systemProblems) groups(k kit.Ctx) {
	group := func(title string, items []kit.ListItemSpec) {
		if len(items) > 0 {
			kit.GroupHeader(k, i18n.Text(title), nil)
			kit.ListGroup(k, items...)
		}
	}
	group("systemFailed", p.failed)
	group("systemUnsupported", p.unsupported)
	group("systemSkipped", p.skipped)
}

// systemLookingLine says which plugins still look, by name where they are few.
func systemLookingLine(k kit.Ctx, looking []string) {
	if len(looking) == 0 {
		return
	}
	text := i18n.Text("systemScanning")
	if len(looking) <= 4 {
		text = message("systemScanningPlugins", "names", strings.Join(looking, ", "))
	}
	kit.Label(k, text, kit.Type(kit.BodyMedium), k.Colors().OnSurfaceVariant, kit.Breakable()).Margin(0, 16)
}

// systemFound lists what can be linked, each with its button, and one for them all.
func (r *Root) systemFound(k kit.Ctx, value remote.System, links []remote.TaskRequest) {
	notes := map[string]string{}
	for _, plugin := range value.Plugins {
		for _, install := range plugin.Found {
			notes[plugin.Plugin+"\x00"+install.Path] = install.Note
		}
	}
	kit.GroupHeader(k, i18n.Text("systemFound"), func() {
		if len(links) < 2 {
			return
		}
		env := k.Env
		kit.Button(k, kit.ButtonSpec{
			ID: "linkAll", Kind: kit.TextButton, Label: message("systemLinkAllCounted", "count", len(links)),
			OnClick: func() { r.confirmLinkAll(env, links) },
		})
	})
	items := make([]kit.ListItemSpec, len(links))
	for i, link := range links {
		items[i] = kit.ListItemSpec{
			ID:       "found/" + link.Sdk + "/" + strconv.Itoa(i),
			Title:    link.Sdk + " " + link.Version,
			Subtitle: sdkJoin(" · ", link.Path, notes[link.Sdk+"\x00"+link.Path]), SubtitleLines: 3, Wrap: true,
			Leading: func(ui.Color) { sdkAvatar(k, link.Sdk, 40) },
			Trailing: func() {
				kit.Button(k, kit.ButtonSpec{
					ID: "link/" + strconv.Itoa(i), Kind: kit.TonalButton, Icon: "link", Label: i18n.Text("link"),
					OnClick: func() { r.queueTask(link) },
				})
			},
		}
	}
	kit.ListGroup(k, items...)
}

// confirmLinkAll asks whether everything found is to be linked, and queues the
// links.
func (r *Root) confirmLinkAll(env *kit.Env, links []remote.TaskRequest) {
	lines := make([]string, len(links))
	for i, link := range links {
		lines[i] = link.Sdk + "@" + link.Version + " ← " + link.Path
	}
	confirmDialog(env, "linkAll", "link", message("systemLinkTitle", "count", len(links)),
		i18n.Text("systemLinkBody")+"\n\n"+strings.Join(lines, "\n"), i18n.Text("link"), false, func() {
			for _, link := range links {
				r.queueTask(link)
			}
		})
}

// systemSuggestions lists the plugins that could be added for the commands that
// are on the computer.
func (r *Root) systemSuggestions(k kit.Ctx, suggestions []remote.Suggestion) {
	if len(suggestions) == 0 {
		return
	}
	kit.GroupHeader(k, i18n.Text("systemSuggestions"), nil)
	items := make([]kit.ListItemSpec, len(suggestions))
	for i, s := range suggestions {
		items[i] = r.suggestionItem(k, s.Plugin, s.Commands, false)
	}
	kit.ListGroup(k, items...)
}

// suggestionItem is the item of a plugin that could be added for the commands that
// are on the computer, with the button that adds it, which waits while the plugin
// is being added.
func (r *Root) suggestionItem(k kit.Ctx, plugin string, commands []remote.Command, adding bool) kit.ListItemSpec {
	found := make([]string, len(commands))
	for i, c := range commands {
		found[i] = c.Name + " (" + c.Path + ")"
	}
	return kit.ListItemSpec{
		ID: "suggestion/" + plugin, Title: plugin, Wrap: true,
		Subtitle: message("systemSuggestion", "commands", strings.Join(found, ", ")), SubtitleLines: 3,
		Leading: func(ui.Color) { sdkAvatar(k, plugin, 40) },
		Trailing: func() {
			kit.Button(k, kit.ButtonSpec{
				ID: "add/" + plugin, Kind: kit.TonalButton, Icon: "add", Label: i18n.Text("systemAddPlugin"), Disabled: adding,
				OnClick: func() { r.addPlugin(plugin) },
			})
		},
	}
}

// addPlugin queues adding the plugin of the registry.
func (r *Root) addPlugin(plugin string) {
	r.queueTask(remote.TaskRequest{Operation: remote.RequestAdd, Source: plugin})
}

// skippedItem is an SDK that vfox leaves out, with why.
func skippedItem(k kit.Ctx, plugin string, skipped remote.Skipped) kit.ListItemSpec {
	why := skipped.Message
	switch skipped.Reason {
	case remote.SkippedInstalled:
		why = message("systemSkippedInstalled", "version", skipped.Existing)
	case remote.SkippedLinked:
		why = message("systemSkippedLinked", "version", skipped.Existing)
	case remote.SkippedAlias:
		why = message("systemSkippedAlias", "version", skipped.Version)
	}
	// Why is said whole, however long its version and its path are.
	return kit.ListItemSpec{
		ID: "skipped/" + plugin + "/" + skipped.Version + skipped.Path, Title: plugin + " " + skipped.Version,
		Subtitle: sdkJoin(" · ", why, skipped.Path),
		Leading:  func(ui.Color) { sdkAvatar(k, plugin, 40) },
	}
}
