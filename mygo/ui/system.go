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

// The page of the SDKs of the system: the SDKs besides those of vfox, by SDK,
// which the plugins find or other tools installed, to be linked one at a time or
// several at once, adding their plugins first where they are not added; and the
// plugins that could be added for the commands that are there
// (docs/en/dev/ui-spec.md#sdks-of-the-system).

import (
	"errors"
	"slices"
	"strconv"
	"strings"

	mui "github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/installs"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/state"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/shapes"
)

// foundSDK is an SDK besides those of vfox, of the plugin that is added under
// plugin or that `vfox add` would add as it.
type foundSDK struct {
	plugin  string
	added   bool
	install state.OutsideInstall
}

// key tells the SDKs found apart.
func (f foundSDK) key() string { return f.plugin + "\x00" + f.install.Path }

// request links the SDK under the name proposed, or the next that vfox takes.
func (f foundSDK) request() state.LinkRequest {
	names := state.LinkNames(f.install.Version, f.install.Sources)
	if f.install.Name != "" {
		names = append([]string{f.install.Name}, slices.DeleteFunc(names, func(name string) bool { return name == f.install.Name })...)
	}
	return state.LinkRequest{Names: names, Path: f.install.Path}
}

// found are the SDKs that vfox can link, by SDK.
func found(snapshot state.SystemSDKs) []foundSDK {
	var list []foundSDK
	for _, sdk := range snapshot.Outside {
		for _, install := range sdk.Installs {
			if install.Linkable() {
				list = append(list, foundSDK{plugin: sdk.Plugin, added: sdk.Added, install: install})
			}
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
	selected := a.selectedFound(found(snapshot))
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
			kit.PageHeader(k, a.T("systemTitle"), a.T("systemSubtitle"), back, actions...)
			kit.ContentWidth(k, 840, func() {
				mui.Column(k.Context).Padding(0, gapXL, gapXXL, gapXL).Children(func() { a.systemBody(k, model, snapshot) })
			})
		})
		if len(selected) > 0 {
			a.selectionBar(k, model, selected)
		}
	}).Grow(1)
}

// selectionBar is the toolbar at the foot of the page while SDKs are selected,
// which links them however far the list is scrolled.
func (a *App) selectionBar(k kit.Ctx, model *state.EnvModel, selected []foundSDK) {
	cs := k.Colors()
	mui.Row(k.Context).Justify(mui.Center).Padding(gapS, gapXL, gapM, gapXL).Shrink(0).Children(func() {
		bar := mui.Row(k.Context).Wrap().Gap(gapS).GapY(gapS).AlignItems(mui.Center).Justify(mui.Center).Shrink(1).
			Padding(gapS, gapM).Radius(kit.CornerExtraLarge).Background(cs.SurfaceContainerHigh)
		kit.Elevation(k, bar, 2).Children(func() {
			kit.Button(k, kit.ButtonSpec{ID: "system-clear", Kind: kit.TextButton, Label: a.T("systemSelectNone"), OnClick: func() {
				a.pages.systemSelected = nil
			}})
			kit.Button(k, kit.ButtonSpec{
				ID: "system-link", Kind: kit.FilledButton, Icon: "link", Label: a.T("systemLinkSelected", "count", len(selected)),
				OnClick: func() { a.askLinkSelected(model, selected) },
			})
		})
	})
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

// selectFound selects or leaves the SDK of key.
func (a *App) selectFound(key string, chosen bool) {
	if a.pages.systemSelected == nil {
		a.pages.systemSelected = map[string]bool{}
	}
	a.pages.systemSelected[key] = chosen
}

// systemBody is what the page of the SDKs of the system holds.
func (a *App) systemBody(k kit.Ctx, model *state.EnvModel, snapshot state.SystemSDKs) {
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
	var looking []string
	troubled := false
	for _, plugin := range snapshot.Plugins {
		switch plugin.State {
		case state.DetectionRunning, state.DetectionPending:
			looking = append(looking, plugin.Plugin)
		case state.DetectionUnsupported, state.DetectionFailed:
			troubled = true
		}
		troubled = troubled || len(plugin.Skipped) > 0
	}
	if len(looking) > 0 || snapshot.Scanning && len(snapshot.Outside) == 0 {
		text := a.T("systemScanning")
		if len(looking) > 0 && len(looking) <= 4 {
			text = a.T("systemScanningPlugins", "names", strings.Join(looking, ", "))
		}
		kit.Label(k, text, kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Breakable()).Margin(0, gapL, gapS, gapL)
	}
	if len(snapshot.Outside) == 0 && !snapshot.Scanning {
		spec := kit.StatusSpec{Icon: "detect", Shape: shapes.ShapeClover4, Title: a.T("systemNothing"), Body: a.T("systemWhere")}
		if len(snapshot.Plugins) == 0 {
			spec.Actions = []func(){func() {
				kit.Button(k, kit.ButtonSpec{ID: "system-add", Kind: kit.FilledButton, Icon: "add", Label: a.T("navAddPlugin"), OnClick: a.showRegistry})
			}}
		}
		margin := gapXL
		if troubled {
			margin = gapS
		}
		kit.StatusMessage(k, spec).Margin(margin, 0)
	}
	a.systemFound(k, model, snapshot.Outside)
	a.systemSuggestions(k, model, snapshot.Outside)
	a.systemWithoutLook(k, snapshot)
	a.systemSkipped(k, snapshot)
}

// systemSources are the sources of the installs and how many each has, in the
// order in which they first appear.
func systemSources(outside []state.OutsideSDK) (ids []string, counts map[string]int) {
	counts = map[string]int{}
	for _, sdk := range outside {
		for _, install := range sdk.Installs {
			for _, id := range install.Sources {
				if counts[id] == 0 {
					ids = append(ids, id)
				}
				counts[id]++
			}
		}
	}
	return ids, counts
}

// sourceName is the name of a source of installs in the language of the
// application.
func (a *App) sourceName(id string) string {
	if name, ok := installs.SourceName(id); ok {
		return name
	}
	switch id {
	case installs.SourceSystem:
		return a.T("sourceSystem")
	case installs.SourceManual:
		return a.T("sourceManual")
	case installs.SourceInstaller:
		return a.T("sourceInstaller")
	}
	return a.T("sourcePlugin")
}

// shownSources is how many chips of sources the filter shows before it folds the
// rest away.
const shownSources = 5

// sourceFilter is the row of chips that narrows the installs to those of one
// source, where they have several: those of the most installs first, and the rest
// once the person asks for them.
func (a *App) sourceFilter(k kit.Ctx, outside []state.OutsideSDK) string {
	ids, counts := systemSources(outside)
	if len(ids) < 2 {
		return ""
	}
	slices.SortStableFunc(ids, func(x, y string) int { return counts[y] - counts[x] })
	chosen := a.pages.systemSource
	if counts[chosen] == 0 {
		chosen = ""
	}
	shown := ids
	// One more chip than those folded away would save no room.
	if folds := len(ids) > shownSources+1; folds && !a.pages.systemAllSources {
		shown = ids[:shownSources]
		if chosen != "" && !slices.Contains(shown, chosen) {
			shown = append(slices.Clone(shown), chosen)
		}
	}
	mui.Row(k.Context).Wrap().Gap(gapS).GapY(gapS).Margin(0, 0, gapS, 0).Role(mui.RoleGroup).Label(a.T("systemSourceFilter")).Children(func() {
		kit.FilterChip(k, kit.ChipSpec{
			ID: "source-all", Label: a.T("systemAllSources"), Selected: chosen == "", OnClick: func() { a.pages.systemSource = "" },
		})
		for _, id := range shown {
			kit.FilterChip(k, kit.ChipSpec{
				ID: "source:" + id, Label: a.sourceName(id) + " " + strconv.Itoa(counts[id]), Selected: chosen == id,
				OnClick: func() {
					if a.pages.systemSource == id {
						a.pages.systemSource = ""
						return
					}
					a.pages.systemSource = id
				},
			})
		}
		if len(ids) > shownSources+1 {
			label := a.T("systemFewerSources")
			if !a.pages.systemAllSources {
				label = a.T("systemMoreSources", "count", len(ids)-len(shown))
			}
			kit.Button(k, kit.ButtonSpec{ID: "source-more", Kind: kit.TextButton, Label: label, OnClick: func() {
				a.pages.systemAllSources = !a.pages.systemAllSources
			}})
		}
	})
	return chosen
}

// systemFound lists the installs besides those of vfox, by SDK; a press selects
// one that can be linked.
func (a *App) systemFound(k kit.Ctx, model *state.EnvModel, outside []state.OutsideSDK) {
	if !slices.ContainsFunc(outside, func(sdk state.OutsideSDK) bool { return len(sdk.Installs) > 0 }) {
		return
	}
	source := a.sourceFilter(k, outside)
	// The installs shown, by SDK.
	var shown []state.OutsideSDK
	var linkable []foundSDK
	for _, sdk := range outside {
		kept := sdk
		kept.Installs = slices.DeleteFunc(slices.Clone(sdk.Installs), func(install state.OutsideInstall) bool {
			return source != "" && !slices.Contains(install.Sources, source)
		})
		if len(kept.Installs) == 0 {
			continue
		}
		shown = append(shown, kept)
		for _, install := range kept.Installs {
			if install.Linkable() {
				linkable = append(linkable, foundSDK{plugin: kept.Plugin, added: kept.Added, install: install})
			}
		}
	}
	all := len(linkable) > 0 && len(a.selectedFound(linkable)) == len(linkable)
	kit.GroupHeader(k, a.T("systemFound"), func() {
		if len(linkable) == 0 {
			return
		}
		label := a.T("systemSelectAll")
		if all {
			label = a.T("systemSelectNone")
		}
		kit.Button(k, kit.ButtonSpec{ID: "system-select-all", Kind: kit.TextButton, Label: label, OnClick: func() {
			for _, f := range linkable {
				a.selectFound(f.key(), !all)
			}
		}})
	})
	if slices.ContainsFunc(shown, func(sdk state.OutsideSDK) bool {
		return slices.ContainsFunc(sdk.Installs, func(install state.OutsideInstall) bool { return install.Shared })
	}) {
		// Said once for every SDK in such a folder.
		kit.Label(k, a.T("systemSharedNote"), kit.Type(kit.BodyMedium), k.Colors().OnSurfaceVariant, kit.Breakable()).Margin(0, gapL, gapS, gapL)
	}
	for _, sdk := range shown {
		a.systemSDK(k, model, sdk)
	}
}

// systemSDK lists the installs of an SDK under its plugin, with what adds it and
// links them all.
func (a *App) systemSDK(k kit.Ctx, model *state.EnvModel, sdk state.OutsideSDK) {
	var linkable []foundSDK
	for _, install := range sdk.Installs {
		if install.Linkable() {
			linkable = append(linkable, foundSDK{plugin: sdk.Plugin, added: sdk.Added, install: install})
		}
	}
	title := sdk.Plugin
	if !sdk.Added {
		title += " · " + a.T("systemNotAdded")
	}
	adding := model.Tasks.ActiveTask(vfox.OperationAddPlugin, sdk.Plugin, "") != nil
	// What acts on the SDK as a whole; each install has its own button.
	var action func()
	switch {
	case adding:
		action = func() {
			kit.LoadingIndicator(k, kit.LoadingSpec{ID: "adding:" + sdk.Plugin, Size: 40, Label: a.T("systemAdding", "name", sdk.Plugin)})
		}
	case !sdk.Added && len(linkable) > 1:
		action = func() {
			kit.Button(k, kit.ButtonSpec{
				ID: "add-all:" + sdk.Plugin, Kind: kit.TextButton, Icon: "add", Label: a.T("systemAddAndLinkAll"),
				OnClick: func() { a.addAndLink(model, sdk.Plugin, linkable) },
			})
		}
	case !sdk.Added && len(linkable) == 0:
		action = func() { a.addPluginButton(k, model, "add-header:"+sdk.Plugin, sdk.Plugin, kit.TextButton) }
	case sdk.Added && len(linkable) > 1:
		action = func() {
			kit.Button(k, kit.ButtonSpec{
				ID: "link-all:" + sdk.Plugin, Kind: kit.TextButton, Icon: "link", Label: a.T("systemLinkAll"),
				OnClick: func() { a.askLinkSelected(model, linkable) },
			})
		}
	}
	a.sdkHeader(k, title, action)
	items := make([]kit.ListItemSpec, len(sdk.Installs))
	for i, install := range sdk.Installs {
		items[i] = a.installItem(k, model, foundSDK{plugin: sdk.Plugin, added: sdk.Added, install: install}, adding, true, nil)
	}
	kit.ListGroup(k, items...)
}

// sdkHeader is the header of the installs of an SDK, whose action moves below the
// title in a narrow page, where its items wrap, too.
func (a *App) sdkHeader(k kit.Ctx, title string, action func()) {
	cs := k.Colors()
	narrow := a.pageWidth(k) < a.wrapItemWidth()
	header := mui.Row(k.Context)
	if narrow {
		header = mui.Column(k.Context).AlignItems(mui.Start)
	} else {
		header.AlignItems(mui.Center)
	}
	header.Gap(gapS).Padding(gapXL, gapXS, gapS, gapL).Children(func() {
		label := kit.Label(k, title, kit.Type(kit.TitleSmall), cs.Primary, kit.Breakable(), kit.Heading()).Role(mui.RoleHeading).Level(2)
		if !narrow {
			label.Grow(1).Shrink(1)
		}
		if action != nil {
			action()
		}
	})
}

// installItem is an install besides those of vfox, with what links it, or, for
// one in a folder of other programs, what installs its version with vfox. One
// that is selectable is selected by a press; chosen, if set, runs before what its
// button does.
func (a *App) installItem(k kit.Ctx, model *state.EnvModel, f foundSDK, adding, selectable bool, chosen func()) kit.ListItemSpec {
	cs := k.Colors()
	version := f.install.Version
	if version == "" {
		version = a.T("systemUnknownVersion")
	}
	title := f.plugin + " " + version
	sources := make([]string, len(f.install.Sources))
	for i, id := range f.install.Sources {
		sources[i] = a.sourceName(id)
	}
	parts := []string{f.install.Path, strings.Join(sources, ", ")}
	if f.install.Note != "" {
		parts = append(parts, f.install.Note)
	}
	if f.install.Shared {
		parts = append(parts, a.T("systemSharedFolder"))
	}
	subtitle := strings.Join(parts, " · ")
	wrap := a.pageWidth(k) < a.wrapItemWidth() || !selectable && a.itemWraps()
	act := func(do func()) func() {
		return func() {
			if chosen != nil {
				chosen()
			}
			do()
		}
	}
	if f.install.Shared {
		item := kit.ListItemSpec{
			ID: "shared:" + f.key(), Title: title, Subtitle: subtitle, SubtitleLines: 4, Wrap: wrap,
			Leading: func(mui.Color) { kit.Icon(k, "info", 24, cs.OnSurfaceVariant, 0) },
		}
		// Where the plugin is not added, the header of its SDK adds it.
		if f.added {
			item.Trailing = func() {
				kit.Button(k, kit.ButtonSpec{
					ID: "install-with-vfox:" + f.key(), Kind: kit.TextButton, Icon: "install", Label: a.T("systemInstallWithVfox"),
					OnClick: act(func() { a.installWithVfox(f.plugin, f.install.Version) }),
				})
			}
		}
		return item
	}
	selected := selectable && a.pages.systemSelected[f.key()]
	item := kit.ListItemSpec{
		ID: "system:" + f.key(), Title: title, Subtitle: subtitle, SubtitleLines: 4, Selected: selected, Wrap: wrap,
		Leading: func(mui.Color) {
			if selected {
				kit.Icon(k, "current", 40, cs.Primary, 1)
				return
			}
			avatar(k, f.plugin, 40)
		},
		Trailing: func() {
			switch {
			case f.added:
				kit.Button(k, kit.ButtonSpec{
					ID: "link:" + f.key(), Kind: kit.TonalButton, Icon: "link", Label: a.T("detectLink"),
					OnClick: act(func() { a.linkOne(model, f) }),
				})
			case !adding:
				kit.Button(k, kit.ButtonSpec{
					ID: "add-link:" + f.key(), Kind: kit.TonalButton, Icon: "add", Label: a.T("systemAddAndLink"),
					OnClick: act(func() { a.addAndLink(model, f.plugin, []foundSDK{f}) }),
				})
			}
		},
	}
	if selectable {
		item.Name = a.T("systemSelect", "name", title) + ", " + subtitle
		item.OnClick = func() { a.selectFound(f.key(), !selected) }
	}
	return item
}

// addPluginButton adds the plugin of the registry called plugin, and shows that
// it is being added meanwhile.
func (a *App) addPluginButton(k kit.Ctx, model *state.EnvModel, id, plugin string, kind kit.ButtonKind) {
	if model.Tasks.ActiveTask(vfox.OperationAddPlugin, plugin, "") != nil {
		kit.LoadingIndicator(k, kit.LoadingSpec{ID: id, Size: 40, Label: a.T("systemAdding", "name", plugin)})
		return
	}
	kit.Button(k, kit.ButtonSpec{
		ID: id, Kind: kind, Icon: "add", Label: a.T("systemAddPlugin"),
		OnClick: func() {
			command, err := model.Cli.AddPlugin(plugin, "", "")
			a.runIn(model, command, err)
		},
	})
}

// installWithVfox shows the versions of plugin that vfox can install, those that
// version names.
func (a *App) installWithVfox(plugin, version string) {
	a.showSdk(plugin)
	d := a.detailFor(plugin)
	d.controller.SetQuery(version)
	a.browse(d)
}

// systemSuggestions lists the plugins that could be added for the commands that
// are there, of which no install was found.
func (a *App) systemSuggestions(k kit.Ctx, model *state.EnvModel, outside []state.OutsideSDK) {
	var items []kit.ListItemSpec
	for _, sdk := range outside {
		if sdk.Added || len(sdk.Installs) > 0 {
			continue
		}
		commands := make([]string, len(sdk.Commands))
		for i, c := range sdk.Commands {
			commands[i] = c.Name + " (" + c.Path + ")"
		}
		items = append(items, kit.ListItemSpec{
			ID: "suggestion:" + sdk.Plugin, Title: sdk.Plugin, Wrap: a.pageWidth(k) < a.wrapItemWidth(),
			Subtitle: a.T("systemSuggestion", "commands", strings.Join(commands, ", ")), SubtitleLines: 3,
			Leading:  func(mui.Color) { avatar(k, sdk.Plugin, 40) },
			Trailing: func() { a.addPluginButton(k, model, "add:"+sdk.Plugin, sdk.Plugin, kit.TonalButton) },
		})
	}
	if len(items) == 0 {
		return
	}
	kit.GroupHeader(k, a.T("systemSuggestions"), nil)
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
					manual()
					if !errors.Is(plugin.Err, vfox.ErrDetectBrokenOnWindows) {
						kit.IconButton(k, kit.IconButtonSpec{
							ID: "retry:" + name, Icon: "refresh", Tooltip: a.T("actionRetry"),
							OnClick: func() {
								go func() { _, _ = model.System.Detect(name) }()
							},
						})
					}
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
	// Why is said whole, however long its version and its path are.
	return kit.ListItemSpec{
		ID: "skipped:" + plugin + "@" + skipped.Version + skipped.Path, Title: plugin + " " + skipped.Version, Subtitle: why,
		Leading: func(mui.Color) { avatar(k, plugin, 40) },
	}
}

// linkOne links an SDK found under the name proposed, and asks for another name
// where that one cannot be linked; the plugin of one that is not added is added
// first.
func (a *App) linkOne(model *state.EnvModel, f foundSDK) {
	if model.Vfox.Availability() == state.VfoxOutdated {
		a.notify(a.T("environmentReadOnly"))
		return
	}
	if !f.added {
		a.addAndLink(model, f.plugin, []foundSDK{f})
		return
	}
	request := f.request()
	name := request.Names[0]
	// Where the name is refused, the next that is asked for is not the version,
	// which is installed where the computer proposed another.
	other := name + "-system"
	if i := slices.IndexFunc(request.Names[1:], func(n string) bool { return n != f.install.Version }); i >= 0 {
		other = request.Names[1+i]
	}
	go func() {
		_, err := model.Link(f.plugin, name, f.install.Path, false)
		a.post(func() {
			var problem *state.LinkNameError
			switch {
			case errors.As(err, &problem):
				a.askLink(model, f.plugin, other, f.install.Path, a.linkProblem(problem))
			case err != nil:
				a.notify(describeError(err))
			default:
				delete(a.pages.systemSelected, f.key())
				a.notify(a.T("systemLinked", "count", 1))
			}
		})
	}()
}

// addAndLink adds the plugin, then links the SDKs of list as its versions.
func (a *App) addAndLink(model *state.EnvModel, plugin string, list []foundSDK) {
	if model.Vfox.Availability() == state.VfoxOutdated {
		a.notify(a.T("environmentReadOnly"))
		return
	}
	requests := make([]state.LinkRequest, len(list))
	for i, f := range list {
		requests[i] = f.request()
	}
	_, err := model.AddAndLink(plugin, requests, func(linked int, problems []error) {
		a.post(func() { a.notify(a.linkedText(linked, problems)) })
	})
	if err != nil {
		a.notify(describeError(err))
		return
	}
	for _, f := range list {
		delete(a.pages.systemSelected, f.key())
	}
	a.notify(a.T("systemAdding", "name", plugin))
}

// linkedText says how many links were queued, and why others were not.
func (a *App) linkedText(linked int, problems []error) string {
	said := a.T("systemLinked", "count", linked)
	for _, err := range problems {
		var problem *state.LinkNameError
		if errors.As(err, &problem) {
			said += " · " + a.linkProblem(problem)
		} else {
			said += " · " + describeError(err)
		}
	}
	return said
}

// askLinkSelected asks whether the SDKs selected are to be linked, adding their
// plugins first where they are not added, and links them one at a time.
func (a *App) askLinkSelected(model *state.EnvModel, list []foundSDK) {
	if model.Vfox.Availability() == state.VfoxOutdated {
		a.notify(a.T("environmentReadOnly"))
		return
	}
	lines := make([]string, len(list))
	var adding []string
	for i, f := range list {
		lines[i] = f.plugin + "@" + f.request().Names[0] + " ← " + f.install.Path
		if !f.added && !slices.Contains(adding, f.plugin) {
			adding = append(adding, f.plugin)
		}
	}
	body := a.T("systemLinkBody")
	if len(adding) > 0 {
		body += " " + a.T("systemAddsPlugins", "names", strings.Join(adding, ", "))
	}
	a.confirm("link-selected", confirmation{
		Icon: "link", Title: a.T("systemLinkTitle", "count", len(list)),
		Body:         body + "\n\n" + strings.Join(lines, "\n"),
		ConfirmLabel: a.T("linkConfirm"),
		OnConfirm: func() {
			for _, plugin := range adding {
				a.addAndLink(model, plugin, slices.DeleteFunc(slices.Clone(list), func(f foundSDK) bool { return f.plugin != plugin }))
			}
			added := slices.DeleteFunc(slices.Clone(list), func(f foundSDK) bool { return !f.added })
			if len(added) == 0 {
				return
			}
			go func() {
				queued := 0
				var problems []error
				var keys []string
				for _, f := range added {
					if _, err := model.LinkFirst(f.plugin, f.request()); err != nil {
						var problem *state.LinkNameError
						if !errors.As(err, &problem) {
							err = errors.New(f.plugin + "@" + f.request().Names[0] + ": " + describeError(err))
						}
						problems = append(problems, err)
						continue
					}
					queued++
					keys = append(keys, f.key())
				}
				a.post(func() {
					for _, key := range keys {
						delete(a.pages.systemSelected, key)
					}
					a.notify(a.linkedText(queued, problems))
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
