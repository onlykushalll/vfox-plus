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
// desktop has too (docs/en/dev/ui-spec.md#sdks-of-the-system): what the plugins of
// the computer find, which can be linked one at a time or all at once, and the
// plugins that could be added.

import (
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

// systemPage lists what the plugins find, the plugins that could be added, and
// what cannot be looked for or linked.
func (r *Root) systemPage(k kit.Ctx) {
	cs := k.Colors()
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
		return
	case !loaded:
		sdkLoading(k)
		return
	case value.Error != "":
		statusView(k, kit.StatusSpec{Icon: "error", IsError: true, Title: value.Error})
		return
	case len(value.Plugins) == 0 && len(value.Suggestions) == 0 && !value.Scanning:
		statusView(k, kit.StatusSpec{Icon: "detect", Shape: shapes.ShapeClover4, Title: i18n.Text("systemNoPlugins")})
		return
	}
	links := foundOf(value)
	ui.Scroll(k.Context).Grow(1).Shrink(1).Children(func() {
		ui.Column(k.Context).Padding(0, 16, 24, 16).Gap(8).Children(func() {
			kit.Label(k, i18n.Text("systemSubtitle"), kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Breakable()).Margin(0, 16)
			var looking []string
			var unsupported, failed, skipped []kit.ListItemSpec
			for _, plugin := range value.Plugins {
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
					looking = append(looking, name)
				case remote.DetectionUnsupported:
					unsupported = append(unsupported, kit.ListItemSpec{
						ID: "unsupported/" + name, Title: name, Subtitle: i18n.Text("systemCannotLook"), Wrap: true,
						Leading: func(ui.Color) { sdkAvatar(k, name, 40) }, Trailing: manual,
					})
				case remote.DetectionFailed:
					why := plugin.Error
					if plugin.Reason == remote.ReasonBrokenOnWindows {
						why = i18n.Text("detectBrokenOnWindows")
					}
					failed = append(failed, kit.ListItemSpec{
						ID: "failed/" + name, Title: name, Subtitle: why, SubtitleLines: 3, Wrap: true,
						Leading: func(ui.Color) { sdkAvatar(k, name, 40) }, Trailing: manual,
					})
				}
				for _, s := range plugin.Skipped {
					skipped = append(skipped, skippedItem(k, name, s))
				}
			}
			if len(looking) > 0 {
				text := i18n.Text("systemScanning")
				if len(looking) <= 4 {
					text = message("systemScanningPlugins", "names", strings.Join(looking, ", "))
				}
				kit.Label(k, text, kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Breakable()).Margin(0, 16)
			}
			switch {
			case len(links) > 0:
				r.systemFound(k, value, links)
			case !value.Scanning && len(value.Plugins) > 0:
				kit.Label(k, i18n.Text("systemNone"), kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Breakable()).Margin(8, 16)
			}
			r.systemSuggestions(k, value.Suggestions)
			group := func(title string, items []kit.ListItemSpec) {
				if len(items) > 0 {
					kit.GroupHeader(k, i18n.Text(title), nil)
					kit.ListGroup(k, items...)
				}
			}
			group("systemFailed", failed)
			group("systemUnsupported", unsupported)
			group("systemSkipped", skipped)
		})
	})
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
			ID: "linkAll", Kind: kit.TextButton, Label: message("systemLinkAll", "count", len(links)),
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
		commands := make([]string, len(s.Commands))
		for j, c := range s.Commands {
			commands[j] = c.Name + " (" + c.Path + ")"
		}
		items[i] = kit.ListItemSpec{
			ID: "suggestion/" + s.Plugin, Title: s.Plugin, Wrap: true,
			Subtitle: message("systemSuggestion", "commands", strings.Join(commands, ", ")), SubtitleLines: 3,
			Leading: func(ui.Color) { sdkAvatar(k, s.Plugin, 40) },
			Trailing: func() {
				kit.Button(k, kit.ButtonSpec{
					ID: "add/" + s.Plugin, Kind: kit.TonalButton, Icon: "add", Label: i18n.Text("systemAddPlugin"),
					OnClick: func() { r.queueTask(remote.TaskRequest{Operation: remote.RequestAdd, Source: s.Plugin}) },
				})
			},
		}
	}
	kit.ListGroup(k, items...)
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
	return kit.ListItemSpec{
		ID: "skipped/" + plugin + "/" + skipped.Version + skipped.Path, Title: plugin + " " + skipped.Version,
		Subtitle: sdkJoin(" · ", why, skipped.Path), SubtitleLines: 2,
		Leading: func(ui.Color) { sdkAvatar(k, plugin, 40) },
	}
}
