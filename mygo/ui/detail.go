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
	"math"
	"os"
	"slices"
	"strings"

	mui "github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/state"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/shapes"
)

// The tabs of the details of a plugin.
const (
	tabInstalled = "installed"
	tabOptions   = "options"
)

// narrowHeader is the width in dp below which the header of the details puts its
// buttons on a row of their own.
const narrowHeader = 520

// narrowHeaderWidth and wrapItemWidth are the two widths at the size of the text that the system asks for: text that is
// larger needs the room to be larger, too.
func (a *App) narrowHeaderWidth() float32 { return narrowHeader * a.env.Theme.TextScale }
func (a *App) wrapItemWidth() float32     { return wrapWidth * a.env.Theme.TextScale }

// wrapWidth is the width in dp of a list item below which the buttons at its end
// move under its text.
const wrapWidth = 560

// detailState is the state of the details of one plugin.
type detailState struct {
	name string
	// model is the environment of the plugin.
	model      *state.EnvModel
	controller *state.SdkDetailController
	tab        string
	// browsing shows the versions to download in place of the tabs.
	browsing bool
	stops    []func()
	// installed, available and options keep the place of the three lists.
	installed, available, options mui.ListState
}

func (d *detailState) dispose() {
	for _, stop := range d.stops {
		stop()
	}
	d.controller.Dispose()
}

// detailFor returns the state of the details of the plugin name. It is created
// when the user selects the plugin, and replaced when they select another.
func (a *App) detailFor(name string) *detailState {
	model := a.model()
	if current := a.pages.detail; current != nil && current.name == name && current.model == model {
		return current
	}
	if a.pages.detail != nil {
		a.pages.detail.dispose()
	}
	controller := model.SdkDetail(name)
	d := &detailState{name: name, model: model, controller: controller, tab: tabInstalled}
	// The search starts at the choice that the user made before, which is kept in the
	// settings; it does not search until the available versions are asked for. The aliases are asked for
	// now, because the installed versions, which are what opens first, say them.
	controller.Info.Load()
	controller.Files.Load()
	controller.Aliases.Load()
	d.stops = append(d.stops,
		controller.AddListener(a.invalidate),
		controller.Info.AddListener(a.invalidate),
		controller.Aliases.AddListener(a.invalidate),
		model.Tasks.OnFinished(func(task *state.VfoxTask) {
			if task.Command.Sdk == name && task.Command.Operation == vfox.OperationUpdatePlugin {
				controller.Info.Load()
				controller.Files.Load()
			}
			if task.Command.Sdk == name && (task.Command.Operation == vfox.OperationAliasSet || task.Command.Operation == vfox.OperationAliasUnset) {
				controller.Aliases.Load()
			}
		}),
	)
	a.pages.detail = d
	return d
}

func (a *App) showTab(d *detailState, tab string) {
	d.tab, d.browsing = tab, false
	switch tab {
	case tabInstalled:
		d.controller.Aliases.EnsureLoaded()
	case tabOptions:
		a.model().VfoxConfig.EnsureLoaded()
		d.controller.Aliases.EnsureLoaded()
	}
	a.invalidate()
}

// browse shows the versions of the plugin to download.
func (a *App) browse(d *detailState) {
	d.browsing = true
	d.controller.Versions.EnsureLoaded()
	a.invalidate()
}

// detailBody is what the details show under the tabs: a number of items, built
// lazily.
type detailBody struct {
	count int
	key   func(i int) any
	item  func(i int)
}

func single(key string, build func()) detailBody {
	return detailBody{
		count: 1,
		key:   func(int) any { return key },
		item:  func(int) { build() },
	}
}

// detailView shows the versions of an installed plugin, and installs more.
// onBack, when it is not nil, adds a button that leaves the details.
func (a *App) detailView(k kit.Ctx, name string, onBack func()) {
	d := a.detailFor(name)
	sdk, found := a.model().InstalledSdk(name)
	if !found {
		sdk = core.InstalledSdk{Name: name}
	}
	info, hasInfo := d.controller.Info.Value()
	installed := make(map[string]bool, len(sdk.Versions))
	for _, version := range sdk.Versions {
		installed[version] = true
	}
	tabs := func() {
		if _, known := d.controller.EffectiveProfile(); !known {
			return
		}
		segments := []kit.Segment{
			{Value: tabInstalled, Label: a.T("sdkTabVersions", "count", len(sdk.Versions)), Icon: "versions"},
			{Value: tabOptions, Label: a.T("sdkTabOptions"), Icon: "options"},
		}
		kit.ButtonGroup(k, kit.ButtonGroupSpec{
			ID: "tabs", Selected: d.tab, OnSelect: func(tab string) { a.showTab(d, tab) }, Segments: segments,
			MaxWidth: a.pages.detailWidth - 2*gapXL, Collapse: true,
		}).AlignSelf(mui.Start).Margin(0, gapXL, gapL, gapXL)
	}
	head := []func(){func() { a.detailHeader(k, sdk, info, hasInfo, onBack) }}
	var body detailBody
	list := &d.installed
	switch {
	case d.browsing:
		head = append(head, func() { a.downloadHeader(k, d) })
		body = a.availableBody(k, d, sdk, installed)
		list = &d.available
	case d.tab == tabOptions:
		head = append(head, func() { a.addVersionRow(k, d, sdk.Name) }, tabs)
		body = a.optionsBody(k, d)
		list = &d.options
	default:
		head = append(head, func() { a.addVersionRow(k, d, sdk.Name) }, tabs)
		body = a.installedBody(k, d, sdk)
	}
	list.Key = func(i int) any {
		switch {
		case i < len(head):
			return i
		case i-len(head) < body.count:
			return body.key(i - len(head))
		default:
			return "end"
		}
	}
	mui.List(k.Context, list, len(head)+body.count+1, func(i int) {
		switch {
		case i < len(head):
			head[i]()
		case i-len(head) < body.count:
			body.item(i - len(head))
		default:
			kit.Gap(k, 0, gapXL)
		}
	}).Grow(1)
}

// addVersionRow is the button that adds a version, the main action of a plugin:
// a version to download, one that is on the machine already, or one by its name.
func (a *App) addVersionRow(k kit.Ctx, d *detailState, name string) {
	browse := func() { a.browse(d) }
	known, hasKnown := d.controller.Profile()
	mui.Row(k.Context).Margin(0, gapXL, gapL, gapXL).Children(func() {
		kit.SplitButton(k, kit.SplitButtonSpec{
			ID: "add-version", Label: a.T("toolchainAddVersion"), Icon: "add", Filled: true, Wrap: true, OnClick: browse,
			MenuTooltip: a.T("availableMoreWays"),
			Items: []kit.MenuItem{
				{Label: a.T("toolchainDownload"), Icon: "install", OnClick: browse},
				{Label: a.T("toolchainLinkExisting"), Icon: "link", OnClick: func() { a.askLinkExisting(d) }},
				{Label: a.T("availableInstallByName"), Icon: "terminal", OnClick: func() { a.askInstallName(name, known, hasKnown, "") }},
			},
		})
	})
}

// downloadHeader leads back from the versions to download to the versions of
// the plugin.
func (a *App) downloadHeader(k kit.Ctx, d *detailState) {
	cs := k.Colors()
	mui.Row(k.Context).Wrap().Gap(gapM).GapY(gapS).AlignItems(mui.Center).Margin(0, gapXL, gapM, gapL).Children(func() {
		kit.Button(k, kit.ButtonSpec{
			ID: "versions", Kind: kit.TextButton, Icon: "back", Label: a.T("sdkVersions"),
			OnClick: func() { a.showTab(d, tabInstalled) },
		})
		kit.Label(k, a.T("toolchainDownloadTitle"), kit.Emph(kit.TitleLarge), cs.OnSurface, kit.Heading())
	})
}

func (a *App) installedBody(k kit.Ctx, d *detailState, sdk core.InstalledSdk) detailBody {
	if len(sdk.Versions) == 0 {
		return single("empty", func() {
			mui.Column(k.Context).Children(func() {
				a.detectedSection(k, d)
				kit.StatusMessage(k, kit.StatusSpec{
					Icon: "install", Shape: shapes.ShapePill, Title: a.T("sdkInstalledEmpty", "name", sdk.Name),
					Actions: []func(){func() {
						kit.Button(k, kit.ButtonSpec{
							ID: "browse", Kind: kit.FilledButton, Icon: "install", Label: a.T("sdkBrowseVersions"),
							OnClick: func() { a.browse(d) },
						})
					}},
				}).MinHeight(300)
			})
		})
	}
	known, hasKnown := d.controller.Profile()
	return detailBody{
		count: len(sdk.Versions),
		key:   func(i int) any { return "iv:" + sdk.Versions[i] },
		item: func(i int) {
			var line string
			if hasKnown {
				if parts, ok := known.Describe(sdk.Versions[i]); ok {
					line = a.partsLine(parts)
				}
			}
			a.installedVersionRow(k, d, sdk, sdk.Versions[i], line, kit.PositionOf(i, len(sdk.Versions))).
				Margin(0, gapXL, hairline, gapXL)
		},
	}
}

// availableKey identifies a row of the available list. A plugin may list one
// version more than once: vfox-dart lists it once for every channel it is
// published on, with the channel as the note. Rows with the same key share one
// state, so that the pointer, the focus and the scrolling meant for one go to
// the other; the note is part of the key to keep such rows apart. They still
// install the same name, as vfox cannot be told which of them is meant.
func availableKey(version core.AvailableVersion) string {
	if version.HasNote {
		return "av:" + version.Version + "\x1f" + version.Note
	}
	return "av:" + version.Version
}

func (a *App) availableBody(k kit.Ctx, d *detailState, sdk core.InstalledSdk, installed map[string]bool) detailBody {
	controller := d.controller
	actions := func() { a.availableActions(k, d) }
	// A search of every distribution asks for each of them, which takes a while.
	known, hasKnown := controller.Profile()
	everything := false
	if hasKnown {
		if choice, ok := known.Search.Choice(controller.Search()); ok {
			everything = choice.Everything
		}
	}
	if !controller.Versions.HasValue() {
		// The buttons stay: the user may choose another search while this one loads, or
		// when it fails.
		return detailBody{
			count: 2,
			key:   func(i int) any { return [2]string{"actions", "status"}[i] },
			item: func(i int) {
				if i == 0 {
					actions()
					return
				}
				mui.Column(k.Context).Height(320).Children(func() {
					if err := controller.Versions.Error(); err != nil {
						a.errorView(k, a.T("availableError", "name", sdk.Name), err, func() { controller.Versions.Load() })
					} else if everything {
						a.loadingView(k, a.T("availableLoadingEverything"))
					} else {
						a.loadingView(k, a.T("availableLoading"))
					}
				})
			},
		}
	}
	visible := controller.VisibleVersions(installed)
	cs := k.Colors()
	toolbar := func() {
		mui.Column(k.Context).Children(func() {
			actions()
			mui.Row(k.Context).Wrap().Gap(gapM).GapY(gapS).Margin(0, gapXL, gapM, gapXL).Children(func() {
				kit.TextField(k, kit.TextFieldSpec{
					ID: "filter", Hint: a.T("availableSearchHint"), LeadingIcon: "search", Dense: true,
					Value: controller.Query(), OnChange: controller.SetQuery,
				}).Width(min(scaled(k, 280), a.pages.detailWidth-2*gapXL))
				kit.ButtonGroup(k, kit.ButtonGroupSpec{
					ID: "filters", Selected: string(controller.Filter()),
					OnSelect: func(value string) { controller.SetFilter(state.VersionFilter(value)) },
					Segments: []kit.Segment{
						{Value: string(state.VersionFilterAll), Label: a.T("availableFilterAll")},
						{Value: string(state.VersionFilterWithNote), Label: a.T("availableFilterTagged")},
						{Value: string(state.VersionFilterInstalled), Label: a.T("availableFilterInstalled")},
					},
					MaxWidth: a.pages.detailWidth - 2*gapXL, Collapse: true,
				})
				kit.Label(k, a.T("availableCount", "count", len(visible)), kit.Type(kit.LabelLarge), cs.OnSurfaceVariant)
			})
			a.facetRow(k, controller)
		})
	}
	if len(visible) == 0 {
		return detailBody{
			count: 2,
			key:   func(i int) any { return [2]string{"toolbar", "empty"}[i] },
			item: func(i int) {
				if i == 0 {
					toolbar()
					return
				}
				kit.StatusMessage(k, kit.StatusSpec{Icon: "notFound", Title: a.T("availableEmpty")}).Height(320)
			},
		}
	}
	// A search that lists several distributions says which one a version is of.
	showSource := everything
	return detailBody{
		count: len(visible) + 1,
		key: func(i int) any {
			if i == 0 {
				return "toolbar"
			}
			return availableKey(visible[i-1])
		},
		item: func(i int) {
			if i == 0 {
				toolbar()
				return
			}
			version := visible[i-1]
			source := ""
			if showSource {
				if parts, ok := known.Describe(version.Version); ok {
					source = a.text(parts.Source)
				}
			}
			a.availableVersionRow(k, sdk.Name, version, source, installed[version.Version], kit.PositionOf(i-1, len(visible))).
				Margin(0, gapXL, hairline, gapXL)
		},
	}
}

// detailHeader shows the name of the plugin, what it is and the buttons that act
// on the plugin as a whole.
func (a *App) detailHeader(k kit.Ctx, sdk core.InstalledSdk, info core.PluginInfo, hasInfo bool, onBack func()) {
	cs := k.Colors()
	updating := a.model().Tasks.ActiveTask(vfox.OperationUpdatePlugin, sdk.Name, "")

	textColumn := func() {
		// The column is a flex item of the row, and as wide as the longest word in it unless it is told MinWidth(0): the address in the
		// description would make the header wider than the window.
		mui.Column(k.Context).Grow(1).Shrink(1).MinWidth(0).AlignItems(mui.Start).Children(func() {
			// The name of the page is the name of the SDK, and goes on as many lines as it needs: at 225 % "nodejs" wants 258 dp of the 256
			// that the column of a pane of a phone has, and was cut by an ellipsis.
			kit.Label(k, sdk.Name, kit.Emph(kit.HeadlineMedium), cs.OnSurface, kit.Breakable())
			mui.Row(k.Context).Wrap().Gap(gapS).GapY(gapXS).Margin(gapXS, 0, 0, 0).Children(func() {
				if sdk.HasCurrent {
					kit.Tag(k, kit.TagSpec{Label: a.T("sdksCurrent", "version", sdk.Current), Icon: "current", Emphasized: true})
				} else {
					kit.Tag(k, kit.TagSpec{Label: a.T("sdksNoCurrent")})
				}
				if hasInfo && info.Version != "" {
					kit.Tag(k, kit.TagSpec{Label: a.T("sdkPluginVersion", "version", info.Version)})
				}
			})
			if hasInfo && info.Description != "" {
				// The description may hold an address, a word that has no space to break at: it goes on as many lines as it needs, as the name does,
				// or the widest word would make the column of the header wider than the window.
				kit.Label(k, info.Description, kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Lines(3), kit.Breakable()).Margin(gapS, 0, 0, 0)
			}
		})
	}
	actions := func() {
		if updating != nil {
			kit.LoadingIndicator(k, kit.LoadingSpec{ID: "updating", Size: 40}).Margin(gapXS)
		} else {
			kit.IconButton(k, kit.IconButtonSpec{
				ID: "update", Icon: "update", Tooltip: a.T("sdkUpdatePlugin"),
				OnClick: func() { a.run(a.model().Cli.UpdatePlugin(sdk.Name)) },
			})
		}
		var menu []kit.MenuItem
		if hasInfo && info.Homepage != "" {
			homepage := info.Homepage
			menu = append(menu, kit.MenuItem{Label: a.T("actionOpenHomepage"), Icon: "openInNew", OnClick: func() { a.openURL(homepage) }})
		}
		menu = append(menu, kit.MenuItem{
			Label: a.T("sdkRemovePlugin"), Icon: "removePlugin", Danger: true, OnClick: func() { a.confirmRemovePlugin(sdk) },
		})
		kit.IconButton(k, kit.IconButtonSpec{
			ID: "more", Icon: "more", Tooltip: a.T("sdkMoreActions"), Menu: menu, MenuAlignEnd: true,
		})
	}
	back := func() {
		kit.IconButton(k, kit.IconButtonSpec{ID: "back", Icon: "back", Tooltip: a.T("actionBack"), OnClick: onBack})
	}
	if a.pages.detailWidth < a.narrowHeaderWidth() {
		// Narrow panes put the buttons on their own row above the name.
		mui.Column(k.Context).Padding(gapXL, gapL, gapXL, gapL).Gap(gapS).Children(func() {
			mui.Row(k.Context).Children(func() {
				if onBack != nil {
					back()
				}
				mui.Spacer(k.Context)
				actions()
			})
			mui.Row(k.Context).Gap(gapL).AlignItems(mui.Start).Children(func() {
				avatar(k, sdk.Name, 56)
				textColumn()
			})
		})
		return
	}
	mui.Row(k.Context).Padding(gapXL, gapL, gapXL, gapL).AlignItems(mui.Start).Children(func() {
		if onBack != nil {
			back()
			kit.Gap(k, gapXS, 0)
		} else {
			kit.Gap(k, gapS, 0)
		}
		avatar(k, sdk.Name, 72)
		kit.Gap(k, gapL, 0)
		textColumn()
		kit.Gap(k, gapS, 0)
		actions()
	})
}

func (a *App) confirmRemovePlugin(sdk core.InstalledSdk) {
	a.confirm("remove-plugin", confirmation{
		Title: a.T("sdkRemoveTitle", "name", sdk.Name), Body: a.T("sdkRemoveBody", "count", len(sdk.Versions)),
		ConfirmLabel: a.T("sdkRemoveConfirm"), Icon: "removePlugin", Destructive: true,
		OnConfirm: func() {
			a.run(a.model().Cli.RemovePlugin(sdk.Name))
			a.showSdk("")
		},
	})
}

// itemWraps tells whether the buttons at the end of the items of the details
// move under their text.
func (a *App) itemWraps() bool { return a.pages.detailWidth-2*gapXL < a.wrapItemWidth() }

// installedVersionRow is an installed version, with the buttons that use it,
// copy its path, reinstall it, name an alias for it and uninstall it.
func (a *App) installedVersionRow(k kit.Ctx, d *detailState, sdk core.InstalledSdk, version, line string, position kit.Position) mui.Element {
	cs := k.Colors()
	current := sdk.HasCurrent && sdk.Current == version
	task := a.model().Tasks.ActiveTask("", sdk.Name, version)
	useGlobally := func() { a.run(a.model().Cli.Use(sdk.Name, version, core.UseScopeGlobal, "")) }
	marks := sdk.Marks[version]
	aliases := slices.Clone(marks.Aliases)
	if values, ok := d.controller.Aliases.Value(); ok {
		for _, alias := range values {
			if alias.Sdk == sdk.Name && (alias.Target == sdk.Name+"@"+version || alias.Target == version) &&
				!slices.Contains(aliases, alias.Alias) {
				aliases = append(aliases, alias.Alias)
			}
		}
	}
	subtitle := line
	if marks.LinkedTo != "" {
		if subtitle != "" {
			subtitle += " · "
		}
		subtitle += marks.LinkedTo
	}
	var tags []kit.TagSpec
	if current {
		tags = append(tags, kit.TagSpec{Label: a.T("versionGlobal"), Icon: "globalScope", Emphasized: true})
	}
	for _, project := range a.projectsUsing(d.model, sdk.Name, version) {
		tags = append(tags, kit.TagSpec{Label: a.T("versionInProject", "name", project), Icon: "projects"})
	}
	if marks.LinkedTo != "" {
		tags = append(tags, kit.TagSpec{Label: a.T("versionLinked"), Icon: "link"})
	}
	if marks.CopyOf != "" {
		tags = append(tags, kit.TagSpec{Label: a.T("versionCopyOf", "version", marks.CopyOf), Icon: "copy"})
	}
	for _, alias := range aliases {
		tags = append(tags, kit.TagSpec{Label: "@" + alias})
	}
	tags = append(tags, a.findingTags(d.model, sdk.Name, version)...)
	trailing := func() {
		if task != nil {
			kit.LoadingIndicator(k, kit.LoadingSpec{ID: "busy", Size: 40})
			return
		}
		var menu []kit.MenuItem
		if current {
			menu = append(menu,
				kit.MenuItem{Label: a.T("versionUseInProject"), Icon: "projectScope", OnClick: func() { a.askProjectDirectory(sdk.Name, version) }},
				kit.MenuItem{Label: a.T("versionUnuse"), Icon: "cancel", OnClick: func() { a.run(a.model().Cli.Unuse(sdk.Name, core.UseScopeGlobal, "")) }},
			)
		}
		menu = append(menu, a.findingMenu(d.model, sdk.Name, version)...)
		menu = append(menu, kit.MenuItem{Label: a.T("versionCopyPath"), Icon: "copy", OnClick: func() { a.copyInstallPath(sdk.Name, version) }})
		// vfox replaces no linked version: what it points to is not vfox's.
		if marks.LinkedTo == "" {
			menu = append(menu, kit.MenuItem{Label: a.T("versionReinstall"), Icon: "refresh", OnClick: func() {
				a.confirm("reinstall", confirmation{
					Icon: "refresh", Title: a.T("findingReinstallTitle", "name", sdk.Name+"@"+version), Body: a.T("findingReinstallBody"),
					ConfirmLabel: a.T("versionReinstall"), Destructive: true,
					OnConfirm: func() {
						command, err := a.model().Cli.InstallWithOptions(sdk.Name, version, vfox.InstallOptions{Reinstall: true})
						a.run(command, err)
					},
				})
			}})
		}
		menu = append(menu,
			kit.MenuItem{Label: a.T("aliasSet"), Icon: "alias", OnClick: func() { a.askAliasSetFor(d, version) }},
			kit.MenuItem{Label: a.T("versionUninstall"), Icon: "uninstall", Danger: true, OnClick: func() { a.confirmUninstall(sdk, version, current) }},
		)
		mui.Row(k.Context).Gap(gapXS).Children(func() {
			if !current {
				kit.SplitButton(k, kit.SplitButtonSpec{
					ID: "use", Label: a.T("versionUse"), Icon: "check", MenuTooltip: a.T("versionUseOptions"), OnClick: useGlobally,
					Items: []kit.MenuItem{
						{Label: a.T("versionUseGlobally"), Icon: "globalScope", OnClick: useGlobally},
						{Label: a.T("versionUseInProject"), Icon: "projectScope", OnClick: func() { a.askProjectDirectory(sdk.Name, version) }},
					},
				})
			}
			kit.IconButton(k, kit.IconButtonSpec{
				ID: "more", Icon: "more", Tooltip: a.T("versionMoreActions", "version", version), Menu: menu, MenuAlignEnd: true,
			})
		})
	}
	titleStyle := kit.Type(kit.BodyLarge)
	if current {
		titleStyle = kit.Emph(kit.BodyLarge)
	}
	name := version
	for _, tag := range tags {
		name += ", " + tag.Label
	}
	return kit.ListItem(k, kit.ListItemSpec{
		ID: "iv:" + version, Title: version, Name: name, Subtitle: subtitle, Position: position, Trailing: trailing,
		// The menu alone stays beside the version; the buttons that use it go under it where there is no room beside.
		Wrap: a.itemWraps() && !current && task == nil,
		// The version in use alone has a mark: the same on every other row would
		// say nothing of them.
		Leading: func(mui.Color) {
			if current {
				kit.Icon(k, "current", 24, cs.Primary, 1)
				return
			}
			mui.Box(k.Context).Size(24, 24).Shrink(0)
		},
		TitleWidget: func(foreground mui.Color) {
			mui.Row(k.Context).Wrap().Gap(gapS).GapY(gapXS).AlignItems(mui.Center).Children(func() {
				kit.Label(k, version, titleStyle, foreground, kit.Breakable())
				for _, tag := range tags {
					kit.Tag(k, tag)
				}
			})
		},
	})
}

// availableVersionRow is a version that can be installed. source names the
// distribution it is of, for a search that lists several.
func (a *App) availableVersionRow(k kit.Ctx, sdk string, version core.AvailableVersion, source string, installed bool, position kit.Position) mui.Element {
	task := a.model().Tasks.ActiveTask(vfox.OperationInstall, sdk, version.Version)
	if task == nil {
		task = a.model().Tasks.ActiveTask(vfox.OperationInstallUse, sdk, version.Version)
	}
	additions := make([]string, len(version.Additions))
	for i, addition := range version.Additions {
		additions[i] = addition.String()
	}
	trailing := func() {
		switch {
		case task != nil:
			a.installProgress(k, task)
		case installed:
			kit.Button(k, kit.ButtonSpec{ID: "installed", Kind: kit.TextButton, Icon: "check", Label: a.T("versionInstalled"), Disabled: true})
		default:
			installAndUse := func() {
				command, err := a.model().Cli.InstallWithOptions(sdk, version.Version, vfox.InstallOptions{Use: true})
				if err != nil {
					a.notify(describeError(err))
					return
				}
				a.run(command, nil)
			}
			kit.SplitButton(k, kit.SplitButtonSpec{
				ID: "install", Label: a.T("versionInstall"), Icon: "install", MenuTooltip: a.T("versionInstallOptions"),
				OnClick: func() { a.run(a.model().Cli.Install(sdk, version.Version)) },
				Items:   []kit.MenuItem{{Label: a.T("versionInstallUse"), Icon: "check", OnClick: installAndUse}},
			})
		}
	}
	return kit.ListItem(k, kit.ListItemSpec{
		ID: availableKey(version), Position: position, Wrap: a.itemWraps(), Padding: []float32{gapS, gapL}, Trailing: trailing,
		Name: version.Version, Subtitle: strings.Join(additions, " · "),
		TitleWidget: func(foreground mui.Color) {
			mui.Row(k.Context).Wrap().Gap(gapS).Children(func() {
				kit.Label(k, version.Version, kit.Type(kit.BodyLarge), foreground, kit.Breakable())
				if source != "" {
					kit.Tag(k, kit.TagSpec{Label: source})
				}
				if version.HasNote {
					kit.Tag(k, kit.TagSpec{Label: version.Note, Emphasized: true})
				}
			})
		},
	})
}

// installProgress shows how far an installation has come, with a button that
// cancels it.
func (a *App) installProgress(k kit.Ctx, task *state.VfoxTask) {
	cs := k.Colors()
	progress, hasProgress := task.Progress()
	status := a.T("taskStatusRunning")
	if task.Status() == state.TaskQueued {
		status = a.T("taskStatusQueued")
	}
	if hasProgress {
		status = a.T("taskDownloading", "percent", int(math.Round(progress*100)))
	}
	mui.Row(k.Context).Width(220).Shrink(0).Children(func() {
		mui.Column(k.Context).Grow(1).Shrink(1).Gap(gapXS).Children(func() {
			kit.WavyProgress(k, kit.WavySpec{ID: "progress", Value: progress, Indeterminate: !hasProgress, Label: a.taskTitle(task.Command)})
			kit.Label(k, status, kit.Type(kit.LabelSmall), cs.OnSurfaceVariant)
		})
		kit.IconButton(k, kit.IconButtonSpec{
			ID: "cancel", Icon: "cancel", Tooltip: a.T("actionCancel"), OnClick: func() { a.workspace.Tasks.Cancel(task) },
		})
	})
}

func (a *App) confirmUninstall(sdk core.InstalledSdk, version string, current bool) {
	body := a.T("versionUninstallBody")
	if current {
		body = a.T("versionUninstallCurrentBody")
	}
	a.confirm("uninstall", confirmation{
		Title: a.T("versionUninstallTitle", "name", sdk.Name, "version", version), Body: body,
		ConfirmLabel: a.T("versionUninstall"), Icon: "uninstall", Destructive: true,
		OnConfirm: func() { a.run(a.model().Cli.Uninstall(sdk.Name, version)) },
	})
}

// copyInstallPath puts the directory a version is installed in on the clipboard.
func (a *App) copyInstallPath(name, version string) {
	cli := a.model().Cli
	go func() {
		path, found, err := cli.InstallPath(name, version)
		a.post(func() {
			switch {
			case err != nil:
				a.notify(describeError(err))
			case found:
				a.copy(path)
				a.notify(a.T("actionCopied"))
			}
		})
	}()
}

// isDirectory reports whether path is an existing directory.
func isDirectory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
