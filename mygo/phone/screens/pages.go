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

import (
	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// pageScreen builds a page above the tabs: the bar with its title, its way back and
// its actions, where the window draws the bar, the body of the page under it, and
// the dock of the tasks at the bottom of a page that has it. Where the system draws
// the bar, the actions are in a row at the top of the page.
func (r *Root) pageScreen(k kit.Ctx, page app.Page, bar bool) {
	ui.Column(k.Context).Fill().Children(func() {
		actions := r.pageActions(k, page)
		switch {
		case bar:
			kit.PageHeader(k, pageTitle(page), "", func() {
				r.backButton(k)
			}, actions...)
		case len(actions) > 0:
			ui.Row(k.Context).Padding(8, 16, 0, 16).Gap(8).GapY(8).Wrap().Justify(ui.End).Children(func() {
				for _, action := range actions {
					action()
				}
			})
		}
		ui.Column(k.Context).Grow(1).Shrink(1).Children(func() {
			r.pageBody(k, page)
		})
		r.taskDock(k, pageHasDock(page.Kind), 16)
	})
}

// pageActions returns the actions of the bar of a page.
func (r *Root) pageActions(k kit.Ctx, page app.Page) []func() {
	switch page.Kind {
	case app.PagePlugins:
		return r.pluginsActions(k)
	case app.PageTasks:
		return []func(){func() { r.taskClearButton(k) }}
	case app.PageSystem:
		return r.systemActions(k)
	}
	return nil
}

// pageBody builds what a page shows under its bar. Each kind of page is built in
// the file of its group.
func (r *Root) pageBody(k kit.Ctx, page app.Page) {
	switch page.Kind {
	case app.PageSDK:
		r.sdkPage(k, page)
	case app.PageDownload:
		r.downloadPage(k, page)
	case app.PagePlugins:
		r.pluginsPage(k)
	case app.PageProject:
		r.projectPage(k, page)
	case app.PageTasks:
		r.tasksPage(k)
	case app.PageTask:
		r.taskPage(k, page)
	case app.PageLog:
		r.logPage(k, page)
	case app.PagePair:
		r.pairPage(k)
	case app.PageSystem:
		r.systemPage(k)
	}
}

// largeText is the scale of the text from which a message of a whole view scrolls, as
// the room above the dock may not hold it.
const largeText = 1.3

// statusView is a message that takes the whole of a view, in its middle, which
// scrolls where the text is large.
func statusView(k kit.Ctx, spec kit.StatusSpec) {
	if k.Theme().TextScale <= largeText {
		kit.StatusMessage(k, spec)
		return
	}
	ui.Scroll(k.Context).Grow(1).Shrink(1).Children(func() {
		kit.StatusMessage(k, spec)
	})
}

// headerRoom is the room in ems that the text of the header of a page of one thing
// asks for before its buttons may sit beside it, and headerBeside what the page, the
// mark and the gap take of the width of the window beside the text.
const (
	headerRoom   = 6
	headerBeside = 32 + 44 + 12
)

// headerRow is the header of a page of one thing, an SDK or a project: its mark, its
// text (headerText) and its buttons (headerActions), which go under the text where
// there is no room beside it, as at a large size of text.
func headerRow(k kit.Ctx, content func()) {
	ui.Row(k.Context).Wrap().Gap(12).GapY(4).AlignItems(ui.Center).Children(content)
}

// headerText is the text of a headerRow, which takes the room that the buttons
// leave. It asks for headerRoom ems at the least, and for the width of its title, up
// to the width of a line beside the mark, so that the buttons go under it before a
// word of the title is broken; title is "" for a header without one.
func headerText(k kit.Ctx, title string, content func()) {
	scale := k.Theme().TextScale
	room := headerRoom * kit.Type(kit.BodyLarge).Size * scale
	if title != "" {
		style := kit.Type(kit.TitleLarge)
		natural, _ := k.MeasureText(0, ui.Span{Text: title, Size: style.Size * scale, Weight: style.Weight})
		width, _ := k.Size()
		room = max(room, min(natural, width-headerBeside))
	}
	ui.Column(k.Context).Grow(100).Shrink(1).Basis(room).MinWidth(0).Gap(2).Children(content)
}

// headerActions are the buttons of a headerRow, at its end.
func headerActions(k kit.Ctx, content func()) {
	ui.Row(k.Context).Grow(1).Justify(ui.End).Gap(4).Children(content)
}

// backButton is the way back from the page shown, to the one before it.
func (r *Root) backButton(k kit.Ctx) {
	kit.IconButton(k, kit.IconButtonSpec{
		ID:      "back",
		Icon:    "back",
		Tooltip: i18n.Text("back"),
		OnClick: func() {
			r.app.Pop()
		},
	})
}

// pageTitle is the title of a page above the tabs: the name of an SDK for its page,
// the name of a project for its page, and the title of the other kinds of page in the
// messages.
func pageTitle(page app.Page) string {
	switch page.Kind {
	case app.PageSDK:
		return page.Name
	case app.PageDownload:
		return i18n.Text("downloadTitle")
	case app.PagePlugins:
		return i18n.Text("plugins")
	case app.PageProject:
		return folderName(page.Name)
	case app.PageTasks, app.PageTask:
		return i18n.Text("tasksH")
	case app.PageLog:
		return i18n.Text("log")
	case app.PagePair:
		return i18n.Text("phonePair")
	case app.PageSystem:
		return i18n.Text("systemTitle")
	}
	return ""
}

// showsTasks reports whether a page shows the tasks, the list of them or one of
// them: it is where the person sees which of them failed, and it has no dock.
func showsTasks(kind app.PageKind) bool {
	return kind == app.PageTasks || kind == app.PageTask || kind == app.PageLog
}

// pageHasDock reports whether a page has the dock of the tasks at its bottom.
func pageHasDock(kind app.PageKind) bool {
	return !showsTasks(kind)
}

// tabHasDock reports whether a tab has the dock of the tasks above the bar of the
// tabs: every one but the overview, whose activity says what runs.
func tabHasDock(tab app.Tab) bool {
	return tab != app.TabOverview
}
