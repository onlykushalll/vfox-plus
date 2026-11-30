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

// The SDKs of the system as the computer lists them, by SDK (remote.System.Outside):
// the installs that other tools made, which a chip for each source narrows, each with
// the button that links or replaces it, and the plugins to add for the commands that
// are there.

import (
	"cmp"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/shapes"
)

// systemChoice is what the person chose on the page of the SDKs of the system, which
// the page keeps while it is open: the source whose installs it shows, "" for those
// of every source, whether it shows the chips of every source, how many installs it
// shows at the least, and those that are selected.
type systemChoice struct {
	source     string
	allSources bool
	limit      int
	selected   map[systemKey]bool
	// said is how many installs the toolbar at the bottom said last, which it says
	// while it closes.
	said int
}

// systemKey tells the installs apart: the plugin and the folder.
type systemKey struct{ plugin, path string }

// systemGroup are the installs of an SDK that the page shows.
type systemGroup struct {
	sdk      remote.OutsideSDK
	installs []remote.OutsideInstall
}

// systemSource is what installed SDKs of the system, with its name and how many it
// installed.
type systemSource struct {
	id, label string
	count     int
}

// systemBusy is what the tasks of the chosen environment do already with the SDKs of
// the system: the plugins that they add, and the versions that they link, whose
// buttons wait meanwhile.
type systemBusy struct{ adds, links map[string]bool }

// A page with more sources than systemSourcesMost shows the chips of the first
// systemSourcesFirst of them, and of the chosen one, until the others are asked for.
const (
	systemSourcesMost  = 6
	systemSourcesFirst = 5
)

// systemOutside lists the SDKs of the system by SDK: under the subtitle, the chips of
// their sources where there are several, the installs of each SDK, the plugins to add
// for the commands of the SDKs without an install, and what cannot be looked for or
// linked; the toolbar that links the selected installs is docked at the bottom.
func (r *Root) systemOutside(k kit.Ctx, value remote.System) {
	problems := r.systemProblemsOf(k, value.Plugins)
	nothing := len(value.Outside) == 0 && !value.Scanning && len(problems.failed) == 0
	if nothing && len(problems.unsupported)+len(problems.skipped) == 0 {
		statusView(k, r.systemNothing(k, value))
		return
	}
	column := ui.Column(k.Context).Grow(1).Shrink(1)
	choice := ui.Local(column, "systemChoice", func() systemChoice {
		return systemChoice{limit: sdkPageSize, selected: map[systemKey]bool{}}
	})
	column.Children(func() {
		cs := k.Colors()
		sources := systemSources(value.Outside)
		if len(sources) < 2 || !slices.ContainsFunc(sources, func(s systemSource) bool { return s.id == choice.source }) {
			choice.source = ""
		}
		shown, rest := systemShown(systemGroups(value.Outside, choice.source), choice.limit)
		busy := r.systemBusy()
		ui.Scroll(k.Context).Grow(1).Shrink(1).Children(func() {
			ui.Column(k.Context).Padding(0, 16, 24, 16).Gap(8).Children(func() {
				kit.Label(k, i18n.Text("systemSubtitle"), kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Breakable()).Margin(0, 16)
				if len(sources) > 1 {
					systemChips(k, sources, choice)
				}
				systemLookingLine(k, problems.looking)
				if value.Scanning && len(value.Outside) == 0 && len(problems.looking) == 0 {
					systemStillLooking(k)
				}
				if nothing {
					kit.StatusMessage(k, r.systemNothing(k, value)).Margin(16, 0)
				}
				if slices.ContainsFunc(shown, func(group systemGroup) bool { return hasShared(group.installs) }) {
					systemSharedNote(k)
				}
				systemReady(k, shown, choice)
				for _, group := range shown {
					r.systemGroupView(k, group, choice, busy)
				}
				if rest > 0 {
					sdkShowMore(k, "systemInstalls", rest, &choice.limit)
				}
				r.systemToAdd(k, value.Outside, busy)
				problems.groups(k)
			})
		})
		r.systemToolbar(k, choice, systemSelected(value.Outside, choice.selected))
	})
}

// systemNothing says that nothing besides the SDKs of vfox was found, with the way
// to add a plugin while none is added.
func (r *Root) systemNothing(k kit.Ctx, value remote.System) kit.StatusSpec {
	spec := kit.StatusSpec{Icon: "detect", Shape: shapes.ShapeClover4, Title: i18n.Text("systemNothing"), Body: i18n.Text("systemWhere")}
	if len(value.Plugins) == 0 {
		spec.Actions = []func(){func() { r.addPluginButton(k, "systemAddPlugin") }}
	}
	return spec
}

// systemStillLooking says that the computer looks, while it has found nothing and
// names no plugin that looks.
func systemStillLooking(k kit.Ctx) {
	ui.Row(k.Context).Gap(12).Padding(8, 16).AlignItems(ui.Center).Children(func() {
		kit.LoadingIndicator(k, kit.LoadingSpec{ID: "systemLooking", Size: 32, Label: i18n.Text("detecting")})
		kit.Label(k, i18n.Text("detecting"), kit.Type(kit.BodyMedium), k.Colors().OnSurfaceVariant, kit.Breakable()).Shrink(1)
	})
}

// systemChips narrow the installs to those of one source: a chip for all of them, and
// one for each source with how many it installed, the most first. A press on the chip
// that is on shows all of them again. Where the sources are many, those that follow
// the first ones fold away behind a button that shows them.
func systemChips(k kit.Ctx, sources []systemSource, choice *systemChoice) {
	choose := func(source string) {
		choice.source, choice.limit = source, sdkPageSize
	}
	shown := sources
	folds := len(sources) > systemSourcesMost
	if folds && !choice.allSources {
		shown = slices.Clone(sources[:systemSourcesFirst])
		for _, source := range sources[systemSourcesFirst:] {
			if source.id == choice.source {
				shown = append(shown, source)
			}
		}
	}
	ui.Row(k.Key("sources")).Wrap().Gap(8).GapY(8).Padding(8, 0, 0, 0).AlignItems(ui.Center).Children(func() {
		kit.FilterChip(k, kit.ChipSpec{
			ID: "all", Label: i18n.Text("all"), Selected: choice.source == "", OnClick: func() { choose("") },
		})
		for _, source := range shown {
			id := source.id
			kit.FilterChip(k, kit.ChipSpec{
				ID: "source/" + id, Label: message("systemSourceChip", "name", source.label, "count", source.count),
				Selected: choice.source == id,
				OnClick: func() {
					if choice.source == id {
						choose("")
						return
					}
					choose(id)
				},
			})
		}
		if !folds {
			return
		}
		label, icon := message("systemMoreSources", "count", len(sources)-len(shown)), "expandMore"
		if choice.allSources {
			label, icon = i18n.Text("systemFewerSources"), "expandLess"
		}
		kit.Button(k, kit.ButtonSpec{
			ID: "sourcesFold", Kind: kit.TextButton, Icon: icon, Label: label,
			OnClick: func() { choice.allSources = !choice.allSources },
		})
	})
}

// systemSharedNote says once, above the installs in folders that hold other programs
// besides their SDK, why vfox does not link them.
func systemSharedNote(k kit.Ctx) {
	cs := k.Colors()
	note := ui.Row(k.Key("sharedNote")).Gap(12).Padding(12, 16).Radius(kit.CornerMedium).Background(cs.SurfaceContainerHigh)
	note.AlignItems(ui.Start).Children(func() {
		kit.Icon(k, "info", 20, cs.Tertiary, 0)
		kit.Label(k, i18n.Text("systemSharedNote"), kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Breakable()).Shrink(1)
	})
}

// hasShared reports whether any of installs is in a folder that holds other programs
// besides the SDK.
func hasShared(installs []remote.OutsideInstall) bool {
	return slices.ContainsFunc(installs, func(install remote.OutsideInstall) bool { return install.Shared })
}

// systemReady is the title above the installs that can be linked, with the button
// that selects all of those shown, or clears them once all are selected.
func systemReady(k kit.Ctx, shown []systemGroup, choice *systemChoice) {
	var linkable []systemPick
	for _, group := range shown {
		linkable = append(linkable, linkablePicks(group.sdk, group.installs)...)
	}
	if len(linkable) == 0 {
		return
	}
	all := !slices.ContainsFunc(linkable, func(pick systemPick) bool { return !choice.selected[pick.key()] })
	label := i18n.Text("systemSelectAll")
	if all {
		label = i18n.Text("systemSelectNone")
	}
	kit.GroupHeader(k, i18n.Text("systemFound"), func() {
		kit.Button(k, kit.ButtonSpec{ID: "systemSelectAll", Kind: kit.TextButton, Label: label, OnClick: func() {
			for _, pick := range linkable {
				if all {
					delete(choice.selected, pick.key())
					continue
				}
				choice.selected[pick.key()] = true
			}
		}})
	})
}

// systemGroupView is the installs of an SDK under its title.
func (r *Root) systemGroupView(k kit.Ctx, group systemGroup, choice *systemChoice, busy systemBusy) {
	ui.Column(k.Key("sdk/" + group.sdk.Plugin)).Children(func() {
		r.systemGroupHeader(k, group, choice, busy)
		items := make([]kit.ListItemSpec, len(group.installs))
		for i, install := range group.installs {
			items[i] = r.systemInstall(k, group.sdk, install, choice, busy)
		}
		kit.ListGroup(k, items...)
	})
}

// systemGroupHeader is the title of the installs of an SDK: the name of its plugin,
// that the plugin is not added where it is not, and the button of what can be done
// with all of them at its end, which goes under the title where there is no room
// beside it.
func (r *Root) systemGroupHeader(k kit.Ctx, group systemGroup, choice *systemChoice, busy systemBusy) {
	cs := k.Colors()
	sdk := group.sdk
	width := func(text string, style kit.TextStyle) float32 {
		natural, _ := k.MeasureText(0, ui.Span{Text: text, Size: style.Size * k.Theme().TextScale, Weight: style.Weight})
		return natural
	}
	// The title asks for the width of its line, so that the button goes under it
	// before it is squeezed; the tag has 20 dp of padding.
	natural := width(sdk.Plugin, kit.Type(kit.TitleMedium))
	if !sdk.Added {
		natural += 8 + width(i18n.Text("systemNotAdded"), kit.Type(kit.LabelMedium)) + 20
	}
	ui.Row(k.Context).Wrap().Gap(8).GapY(4).AlignItems(ui.Center).Padding(16, 4, 4, 16).Children(func() {
		ui.Row(k.Context).Grow(1).Shrink(1).Basis(natural).MinWidth(0).Wrap().Gap(8).GapY(4).AlignItems(ui.Center).Children(func() {
			kit.Label(k, sdk.Plugin, kit.Type(kit.TitleMedium), cs.OnSurface, kit.Breakable(), kit.Heading()).Role(ui.RoleHeading).Level(2)
			if !sdk.Added {
				kit.Tag(k, kit.TagSpec{Label: i18n.Text("systemNotAdded")})
			}
		})
		if spec, ok := r.systemHeaderAction(k.Env, sdk, linkablePicks(sdk, group.installs), choice, busy); ok {
			kit.Button(k, spec).Shrink(0).MarginStart(ui.Auto)
		}
	})
}

// systemHeaderAction is the button of the title of an SDK, for the installs shown of
// it that can be linked: adding a plugin that is not added and linking all of them,
// or adding it where there is none to link, and linking all of those of an added one
// once the person agreed. It reports false where each install has the button that
// does the same.
func (r *Root) systemHeaderAction(env *kit.Env, sdk remote.OutsideSDK, linkable []systemPick, choice *systemChoice, busy systemBusy) (kit.ButtonSpec, bool) {
	leave := func() {
		for _, pick := range linkable {
			delete(choice.selected, pick.key())
		}
	}
	spec := kit.ButtonSpec{ID: "systemHeader", Kind: kit.TextButton}
	switch {
	case !sdk.Added && len(linkable) > 1:
		spec.Icon, spec.Label = "add", i18n.Text("systemAddAndLinkAll")
		spec.OnClick = func() {
			leave()
			r.linkPicks(linkable, "statusQueued")
		}
		spec.Disabled = busy.adds[sdk.Plugin]
	case !sdk.Added && len(linkable) == 0:
		spec.Icon, spec.Label, spec.OnClick = "add", i18n.Text("systemAddPlugin"), func() { r.addPlugin(sdk.Plugin) }
		spec.Disabled = busy.adds[sdk.Plugin]
	case sdk.Added && len(linkable) > 1:
		spec.Icon, spec.Label = "link", i18n.Text("systemLinkAll")
		spec.OnClick = func() { r.confirmLinkSelected(env, linkable, leave) }
		spec.Disabled = !slices.ContainsFunc(linkable, func(pick systemPick) bool { return !busy.linking(pick) })
	default:
		return kit.ButtonSpec{}, false
	}
	return spec, true
}

// systemInstall is the item of an install of an SDK on the page: what it is, the
// button that links or replaces it, and, for one that can be linked, a press that
// selects it, which turns its avatar into a check mark. An install in a shared folder
// of a plugin that is not added has no button: the title of its SDK adds the plugin.
func (r *Root) systemInstall(k kit.Ctx, sdk remote.OutsideSDK, install remote.OutsideInstall, choice *systemChoice, busy systemBusy) kit.ListItemSpec {
	pick := systemPick{plugin: sdk.Plugin, added: sdk.Added, install: install}
	key := pick.key()
	chosen := !install.Shared && choice.selected[key]
	item := outsideItem(k, install)
	item.ID = "install/" + key.plugin + "/" + key.path
	item.Name = sdk.Plugin + " " + item.Name
	item.Leading = func(ui.Color) { systemMark(k, sdk.Plugin, chosen) }
	item.Wrap = true
	if sdk.Added || !install.Shared {
		item.Trailing = func() {
			r.outsideAction(k, pick, busy, func() {
				delete(choice.selected, key)
				r.linkPicks([]systemPick{pick}, "statusQueued")
			}, nil)
		}
	}
	if !install.Shared {
		item.Selected = chosen
		item.OnClick = func() {
			if choice.selected[key] {
				delete(choice.selected, key)
				return
			}
			choice.selected[key] = true
		}
	}
	return item
}

// outsideItem is the item of an install besides those of vfox: its version, then
// where it is, what installed it, what its plugin says of it, and whether its folder
// holds other programs besides the SDK. Its name, for assistive technology, is the
// version and the folder.
func outsideItem(k kit.Ctx, install remote.OutsideInstall) kit.ListItemSpec {
	title := cmp.Or(install.Version, i18n.Text("systemUnknownVersion"))
	item := kit.ListItemSpec{Name: title + ", " + install.Path, Subtitle: outsideDetails(install)}
	if install.Version == "" {
		item.Title = title
	} else {
		item.TitleWidget = func(foreground ui.Color) {
			kit.Label(k, title, kit.Type(kit.BodyLarge), foreground, kit.Monospace(), kit.Breakable())
		}
	}
	return item
}

// outsideDetails says where an install is, what installed it, what its plugin says
// of it, and that its folder is shared where it is.
func outsideDetails(install remote.OutsideInstall) string {
	texts := []string{install.Path}
	for _, source := range install.Sources {
		texts = append(texts, sourceLabel(source))
	}
	texts = append(texts, install.Note)
	if install.Shared {
		texts = append(texts, i18n.Text("systemSharedFolder"))
	}
	return sdkJoin(" · ", texts...)
}

// sourceLabel is the name of what installed an SDK: its name, which is the same in
// every language, or the words of the application for those without one.
func sourceLabel(source remote.InstallSource) string {
	if source.Name != "" {
		return source.Name
	}
	switch source.ID {
	case "system":
		return i18n.Text("sourceSystem")
	case "manual":
		return i18n.Text("sourceManual")
	case "installer":
		return i18n.Text("sourceInstaller")
	case sourcePlugin:
		return i18n.Text("sourcePlugin")
	}
	return source.ID
}

// systemMark is what an install starts with: the avatar of its plugin, which turns
// into a check mark on a spring while the install is selected.
func systemMark(k kit.Ctx, plugin string, chosen bool) {
	box := ui.Box(k.Context).Size(40, 40).Shrink(0)
	selection := box.AnimateTo("selection", kit.Flag(chosen), k.Theme().Motion.FastSpatial.Anim())
	box.Children(func() {
		if selection < 1 {
			ui.Box(k.Context).Opacity(max(0, 1-selection)).Children(func() { sdkAvatar(k, plugin, 40) })
		}
		if selection > 0 {
			// The spring overshoots, so that the mark grows a little beyond its size.
			ui.Box(k.Context).Absolute().Top(0).Left(0).Scale(selection, selection).Opacity(min(selection, 1)).Children(func() {
				kit.Icon(k, "current", 40, k.Colors().Primary, 1)
			})
		}
	})
}

// outsideAction is the button of an install besides those of vfox: linking it, which
// adds its plugin first where it is not added, and, for a folder that holds other
// programs besides the SDK, installing its version with vfox instead, which the
// plugin has to be added for. link links it, and leave, if there is one, runs before
// the versions to download are shown.
func (r *Root) outsideAction(k kit.Ctx, pick systemPick, busy systemBusy, link, leave func()) {
	spec := kit.ButtonSpec{ID: "outsideAction", Kind: kit.TonalButton}
	switch {
	case pick.install.Shared:
		spec.Icon, spec.Label = "install", i18n.Text("systemInstallWithVfox")
		spec.OnClick = func() {
			if leave != nil {
				leave()
			}
			r.app.Push(app.Page{Kind: app.PageDownload, Name: pick.plugin, Search: pick.install.Version})
		}
	case pick.added:
		spec.Icon, spec.Label, spec.OnClick = "link", i18n.Text("link"), link
		spec.Disabled = busy.linking(pick)
	default:
		spec.Icon, spec.Label, spec.OnClick = "link", i18n.Text("systemAddAndLink"), link
		spec.Disabled = busy.adds[pick.plugin]
	}
	kit.Button(k, spec)
}

// systemToAdd lists the plugins to add for the commands that are on the computer, of
// the SDKs of which it has no install.
func (r *Root) systemToAdd(k kit.Ctx, outside []remote.OutsideSDK, busy systemBusy) {
	var items []kit.ListItemSpec
	for _, sdk := range outside {
		if !sdk.Added && len(sdk.Installs) == 0 {
			items = append(items, r.suggestionItem(k, sdk.Plugin, sdk.Commands, busy.adds[sdk.Plugin]))
		}
	}
	if len(items) == 0 {
		return
	}
	kit.GroupHeader(k, i18n.Text("systemSuggestions"), nil)
	kit.ListGroup(k, items...)
}

// The floating toolbar keeps toolbarMargin dp from the sides of the window, and has
// toolbarPadding dp around its buttons, which are toolbarGap dp apart.
const (
	toolbarMargin  = 16
	toolbarPadding = 12
	toolbarGap     = 8
)

// systemToolbar is the floating toolbar docked at the bottom of the page while
// installs are selected, so that it is at hand wherever the list is scrolled: the
// button that clears the selection, an icon where its words do not fit beside the
// other, and the one that links the installs once the person agreed. The snack bars
// stay above it.
func (r *Root) systemToolbar(k kit.Ctx, choice *systemChoice, picks []systemPick) {
	if len(picks) > 0 {
		choice.said = len(picks)
	}
	env := k.Env
	kit.Collapsible(k, "systemSelection", len(picks) > 0, func() {
		unselect := kit.ButtonSpec{
			ID: "systemClear", Kind: kit.TextButton, Label: i18n.Text("systemSelectNone"), Disabled: len(picks) == 0,
			OnClick: func() { clear(choice.selected) },
		}
		link := kit.ButtonSpec{
			ID: "systemLinkSelected", Kind: kit.FilledButton, Icon: "link",
			Label: message("systemLinkSelected", "count", choice.said), Disabled: len(picks) == 0,
			OnClick: func() {
				r.confirmLinkSelected(env, picks, func() { clear(choice.selected) })
			},
		}
		width, _ := k.Size()
		tight := kit.ButtonWidth(k, unselect)+toolbarGap+kit.ButtonWidth(k, link) > width-2*(toolbarMargin+toolbarPadding)
		dock := ui.Column(k.Context).Padding(8, toolbarMargin, 8, toolbarMargin).AlignItems(ui.Center)
		dock.Children(func() {
			// As high as a floating toolbar of Material 3 Expressive, 64 dp, and
			// fully round, where its buttons are a line high.
			bar := ui.Row(k.Context).AlignItems(ui.Center).Gap(toolbarGap).Padding(toolbarPadding).MaxWidthPercent(100).
				Radius(kit.CornerExtraLargeInc).Background(k.Colors().SurfaceContainerHigh)
			kit.Elevation(k, bar, 3)
			bar.Children(func() {
				if tight {
					kit.IconButton(k, kit.IconButtonSpec{
						ID: unselect.ID, Icon: "close", Tooltip: unselect.Label, Disabled: unselect.Disabled, OnClick: unselect.OnClick,
					})
				} else {
					kit.Button(k, unselect)
				}
				kit.Button(k, link).Shrink(1)
			})
		})
		if box := dock.Bounds(); box.H > 0 {
			_, height := k.Size()
			r.dockRoom = max(r.dockRoom, height-box.Y)
		}
	})
}

// systemBusy reads what the tasks of the chosen environment do with the SDKs of the
// system.
func (r *Root) systemBusy() systemBusy {
	busy := systemBusy{adds: map[string]bool{}, links: map[string]bool{}}
	tasks, _ := r.service.Tasks().Value()
	environment := r.service.Selected()
	for _, task := range tasks {
		if !taskActive(task.Status) || cmp.Or(task.Environment, remote.LocalEnvironment) != environment {
			continue
		}
		switch task.Operation {
		case remote.OperationAddPlugin:
			busy.adds[task.Sdk] = true
		case remote.OperationLink:
			busy.links[task.Sdk+"@"+task.Version] = true
		}
	}
	return busy
}

// linking reports whether a task links the install of pick already, under the name
// that linking it takes.
func (b systemBusy) linking(pick systemPick) bool {
	return b.links[pick.plugin+"@"+pick.install.Name]
}

// systemSources are what installed the installs of outside, each with how many it
// installed, the most first, and those that installed as many in the order in which
// they appear.
func systemSources(outside []remote.OutsideSDK) []systemSource {
	var sources []systemSource
	at := map[string]int{}
	for _, sdk := range outside {
		for _, install := range sdk.Installs {
			seen := map[string]bool{}
			for _, source := range install.Sources {
				if seen[source.ID] {
					continue
				}
				seen[source.ID] = true
				i, ok := at[source.ID]
				if !ok {
					i = len(sources)
					at[source.ID] = i
					sources = append(sources, systemSource{id: source.ID, label: sourceLabel(source)})
				}
				sources[i].count++
			}
		}
	}
	slices.SortStableFunc(sources, func(a, b systemSource) int { return cmp.Compare(b.count, a.count) })
	return sources
}

// systemGroups are the installs of each SDK of outside that source installed, or all
// of them for "", of the SDKs that have any, in their order.
func systemGroups(outside []remote.OutsideSDK, source string) []systemGroup {
	var groups []systemGroup
	for _, sdk := range outside {
		installs := sdk.Installs
		if source != "" {
			installs = nil
			for _, install := range sdk.Installs {
				if slices.ContainsFunc(install.Sources, func(s remote.InstallSource) bool { return s.ID == source }) {
					installs = append(installs, install)
				}
			}
		}
		if len(installs) > 0 {
			groups = append(groups, systemGroup{sdk: sdk, installs: installs})
		}
	}
	return groups
}

// systemShown are the first of groups that hold limit installs at the least, each
// whole, and how many installs the others hold.
func systemShown(groups []systemGroup, limit int) (shown []systemGroup, rest int) {
	count := 0
	for i, group := range groups {
		if count >= limit {
			for _, other := range groups[i:] {
				rest += len(other.installs)
			}
			return groups[:i], rest
		}
		count += len(group.installs)
	}
	return groups, 0
}

// linkablePicks are those of installs, which are of the plugin of sdk, that vfox may
// link.
func linkablePicks(sdk remote.OutsideSDK, installs []remote.OutsideInstall) []systemPick {
	var picks []systemPick
	for _, install := range installs {
		if !install.Shared {
			picks = append(picks, systemPick{plugin: sdk.Plugin, added: sdk.Added, install: install})
		}
	}
	return picks
}

// systemSelected are the installs of outside that can be linked and are selected, in
// their order.
func systemSelected(outside []remote.OutsideSDK, selected map[systemKey]bool) []systemPick {
	var picks []systemPick
	for _, sdk := range outside {
		for _, pick := range linkablePicks(sdk, sdk.Installs) {
			if selected[pick.key()] {
				picks = append(picks, pick)
			}
		}
	}
	return picks
}
