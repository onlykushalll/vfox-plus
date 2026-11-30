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

// Package screens draws the phone app with the widgets of mygo's kit: the
// pairing page, the tabs and the pages above them. It shows the state of package
// app and of its Service, and it is the only package of the phone that depends on
// the user interface of mygo.
//
// Each kind of screen is in its own file: the tabs in the files named after them,
// the pages above the tabs in page_<kind>.go or in the files of their group (the
// plugin registry in plugins.go, the versions to download in sdk_available.go and
// the list of tasks in tasks.go), the dock of the tasks in dock.go, and the
// connection in pairing.go. Every screen is a method of Root, which holds the
// Service the screen reads.
package screens

import (
	"context"
	"io/fs"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/assets"
	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// compactWidth is the width in dp below which the bar of the tabs is at the
// bottom of the window, as it is on a phone.
const compactWidth = 600

// Root is the window of the phone app. It builds the screens for the state of the
// app and of its service, and keeps the state of the widgets that the model does
// not hold, such as the text of the pairing link.
type Root struct {
	app      *app.App
	service  *app.Service
	router   *ui.Router
	env      *kit.Env
	uiTheme  *ui.Theme
	look     look
	linkText string

	// seen is the session of the service that the App last copied; see sync.
	seen app.Session
	// quietUntil is until when the strip says nothing of a connection that broke
	// while the phone was paired; see sessionStrip.
	quietUntil time.Time
	// overview are the choices of how the overview shows, nil until they are read
	// (see overviewChoices).
	overview *overviewView
	// allFindings is whether the overview lists every finding of the health check,
	// not only the first ones.
	allFindings bool
	// terminalsAsked says that the person asked to see the shells on the overview,
	// which scrolls to them once (see overviewTerminals).
	terminalsAsked bool

	// mu guards redraw, done, said, refused and starting, which the goroutines of the
	// calls reach (see Attach and Do).
	mu     sync.Mutex
	redraw func()
	// done holds the messages of the calls that succeeded, which sync shows once.
	done []string
	// said holds the texts that calls say, such as why the computer refused one, which
	// sync shows once (see say).
	said []string
	// refused holds the links that the computer refused, which sync asks about one at
	// a time (see askRefused).
	refused []linkRefusal
	// unconnected holds the SSH hosts that the computer could not connect to when
	// the phone asked it to, which sync tells where no page does.
	unconnected []remote.Environment
	// starting holds the environments that the phone asked the computer to start, and
	// that it has not answered about yet.
	starting map[string]bool

	// ssh is what the page of an SSH host keeps between frames; only the frames use
	// it.
	ssh sshPage

	// tasks is the watch of the tasks that end, which sync announces on every screen.
	// Only the frames use it, on the main thread.
	tasks taskWatch
	// dockRoom is the height of the dock of the page that the frame builds, with what
	// is below it, which the snack bars stay above; 0 without a dock (see taskDock).
	dockRoom float32

	// pickFile has the user choose a plugin file, and returns the path of a copy of it, or ""
	// when the user chose nothing. It blocks until the user answers, so it runs in the
	// background. It is a field so that the tests answer for the user; see pickPluginFile.
	pickFile func(ctx context.Context) (string, error)
}

// New loads the icons of the interface, and assembles the app: a router, which
// shows the pages, the model, whose pages the history of the router follows, and
// the service of the computer, which reads the saved computer from the app's
// configuration directory. It does not connect: Service.Run does that. It returns
// an error when the icons cannot be loaded, or the configuration directory cannot
// be found.
func New() (*Root, error) {
	table, err := assets.Files.ReadFile("icons.json")
	if err != nil {
		return nil, err
	}
	icons, err := fs.Sub(assets.Files, "icons")
	if err != nil {
		return nil, err
	}
	if err := kit.LoadIcons(table, icons); err != nil {
		return nil, err
	}
	service, err := newService()
	if err != nil {
		return nil, err
	}
	router := ui.NewRouter(app.RootPath)
	// On a phone the system shows the pages that open above the tabs as its own
	// stack of screens, with its bar, its back button and its back gesture;
	// elsewhere SystemStack changes nothing. The tabs themselves draw their heading.
	router.SystemStack = true
	theme := kit.NewTheme(seedColor, false, false, 1)
	root := &Root{router: router, env: kit.NewEnv(theme), uiTheme: theme.UI(), service: service, pickFile: pickPluginFile}
	root.app = app.New(routerHistory{router: router})
	root.seen = service.Status().Session
	root.app.SetSession(root.seen)
	service.SetNotify(root.invalidate)
	return root, nil
}

// App returns the state of the app, which the window shows.
func (r *Root) App() *app.App {
	return r.app
}

// Service returns the connection to the computer, and the data read from it. The
// window reads it on the main thread, every frame; the calls that change the
// computer must not be made there: they run with Service.Do.
func (r *Root) Service() *app.Service {
	return r.service
}

// Attach connects the window. Redraw asks the window for a frame; it must be safe
// from any goroutine, as the window's Invalidate is. The service calls it when its
// state changes, from the goroutines that make the change.
func (r *Root) Attach(redraw func()) {
	r.mu.Lock()
	r.redraw = redraw
	r.mu.Unlock()
}

// invalidate asks the attached window for a frame, when there is one.
func (r *Root) invalidate() {
	r.mu.Lock()
	redraw := r.redraw
	r.mu.Unlock()
	if redraw != nil {
		redraw()
	}
}

// Do runs fn in the background, where it may call the service's methods that
// wait for the computer: fn must not touch the window. When fn succeeds, the message
// of done, a key of the i18n catalogs, is shown as a snack bar, unless done is "";
// when it fails, the error is shown as a notice of the service. Call Do from the
// main thread, in a click or a key handler, or in the build; it returns at once.
func (r *Root) Do(fn func(ctx context.Context) error, done string) {
	r.service.Do(func(ctx context.Context) error {
		if err := fn(ctx); err != nil {
			return err
		}
		if done != "" {
			r.mu.Lock()
			r.done = append(r.done, done)
			r.mu.Unlock()
			r.invalidate()
		}
		return nil
	})
}

// takeDone returns the messages of the calls that succeeded, oldest first, and
// forgets them.
func (r *Root) takeDone() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	done := r.done
	r.done = nil
	return done
}

// takeSaid returns the texts that calls say, oldest first, and forgets them.
func (r *Root) takeSaid() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	said := r.said
	r.said = nil
	return said
}

// View builds the window for a frame.
func (r *Root) View(c *ui.Context) {
	r.applyTheme(c)
	k := r.env.Begin(c)
	width, _ := c.Size()
	r.env.Compact = width < compactWidth
	r.sync(k)
	r.dockRoom = 0
	if r.app.Screen() == app.ScreenPairing {
		r.pairingScreen(k)
	} else {
		r.router.View(c, func(route *ui.Route) {
			r.route(k, route)
		})
	}
	if r.dockRoom != r.env.SnackbarRoom {
		// The dock is measured as the frame before laid it out, so a change of its room
		// asks for another frame.
		r.env.SnackbarRoom = r.dockRoom
		c.Invalidate()
	}
	r.env.LayoutDialogs(k)
	r.env.LayoutSnackbars(k)
}

// sync brings the window up to the service, before a frame is drawn. The session
// of the App is copied from the service when the service's session changes, so a
// session that the App was given otherwise is kept until then, and the pages follow
// the history, which the system's back gesture may have gone back in since the last
// frame. The failures of tasks are seen while the list of tasks or one of its pages
// is shown. The notices of the calls that ran in the background are shown as snack
// bars, once each, and so are the messages of the tasks that end. The system's back
// key is taken where the App takes the back gesture: on a tab other than the
// overview tab, with no page above the tabs (see app.App.TakesBack). Pages take it
// through the router, and on the overview tab it is left to the system. A dialog
// takes it itself (kit.Env.LayoutDialogs).
func (r *Root) sync(k kit.Ctx) {
	if session := r.service.Status().Session; session != r.seen {
		r.quietUntil = time.Time{}
		if r.seen == app.Paired && session == app.Unreachable {
			r.quietUntil = k.Now().Add(unreachableGrace)
		}
		r.seen = session
		r.app.SetSession(session)
	}
	r.app.Reconcile()
	r.leaveAGoneEnvironment(k)
	// The shells that the person asked to see are those of the overview of the
	// computer.
	if r.app.Tab() != app.TabOverview || r.service.Selected() != remote.LocalEnvironment {
		r.terminalsAsked = false
	}
	if page, ok := r.app.Top(); ok && showsTasks(page.Kind) {
		r.service.SeeFailures()
	}
	for _, notice := range r.service.TakeNotices() {
		if text := noticeText(notice.Kind); text != "" {
			k.Env.ShowSnackbar(kit.Snack{Text: text})
		}
	}
	for _, key := range r.takeDone() {
		k.Env.ShowSnackbar(kit.Snack{Text: i18n.Text(key)})
	}
	for _, text := range r.takeSaid() {
		k.Env.ShowSnackbar(kit.Snack{Text: text})
	}
	r.askRefused(k.Env)
	r.tellUnconnected(k)
	// The tasks that ended are announced on every screen, as the web announces them on
	// every page, so the watch is read here and not on the list of tasks only.
	r.announceTasks(k, &r.tasks)
	if r.app.TakesBack() && k.Shortcut(0, ui.KeyBack) {
		r.app.Back()
	}
}

// noticeText is the message of a notice of the service, or "" for a notice that
// shows nothing: a call that the app's suspension cancelled.
func noticeText(kind app.Kind) string {
	switch kind {
	case app.KindNotLink:
		return i18n.Text("errNotLink")
	case app.KindNotPluginFile:
		return i18n.Text("errNotPluginFile")
	case app.KindFileTooLarge:
		return i18n.Text("errFileTooLarge")
	case app.KindFileUnreadable:
		return i18n.Text("errFileUnreadable")
	case app.KindPairingRefused:
		return i18n.Text("errPairingRefused")
	case app.KindUnpaired:
		return i18n.Text("errUnpaired")
	case app.KindCertificateChanged:
		return i18n.Text("errCertificateChanged")
	case app.KindUnreachable:
		return i18n.Text("errUnreachable")
	case app.KindUnavailable:
		return i18n.Text("errUnavailable")
	case app.KindNotFound:
		return i18n.Text("errNotFound")
	case app.KindRejected:
		return i18n.Text("errRejected")
	case app.KindServer:
		return i18n.Text("errServer")
	case app.KindReadOnly:
		return i18n.Text("errReadOnly")
	case app.KindOther:
		return i18n.Text("errOther")
	}
	return ""
}

// route builds the page of one route of the router: the tabs at the root, and
// the page of its path above them.
func (r *Root) route(k kit.Ctx, route *ui.Route) {
	page, ok := app.ParsePage(route.Path())
	if !ok {
		// The tabs draw their own heading, in every window, and give the bar of the system no title. On
		// Android the bar is a toolbar, and with no way back beside it (the root has none) it is as high as
		// its title is, with the room that the font gives the line but not what its letters need: the tail of
		// the g of Settings was cut. It also kept the colour that its title had in the light theme when the
		// system went dark while the app ran. The bar is then no more than the place of the status bar.
		route.Title("")
		r.tabShell(k)
		return
	}
	// Where the system shows the bar of the window, with the title and the way
	// back of each page above the tabs, the window draws none of its own.
	bar := !r.router.InSystemStack(k.Context)
	route.Title(pageTitle(page))
	r.pageScreen(k, page, bar)
}

// tabView is what the tabs show: a tab, of an environment. Switching either shows it
// with a transition, and with the state of a new view.
type tabView struct {
	tab         app.Tab
	environment string
}

// tabShell is the root of the router: the page of the tab shown, above the dock of
// the tasks and the bar of the tabs. The page has its name, which is the tab's, for a
// screen reader: the title of the route is empty (see route).
func (r *Root) tabShell(k kit.Ctx) {
	tab := r.app.Tab()
	ui.Column(k.Context).Fill().Label(tabTitle(tab)).Children(func() {
		// The connection's state (checking, or not answering) is shown above the tabs.
		r.sessionStrip(k)
		// The tabs are of the chosen environment, which the strip above them names.
		view := r.readEnvironments()
		r.environmentStrip(k, view)
		shown := tabView{tab: tab, environment: view.chosen.ID}
		kit.SwitchView(k, kit.FadeThrough, 0, shown, func() {
			// The overview says so itself, beside the tasks of every environment, and the
			// settings stay, where another executable of vfox can be named.
			if tab != app.TabOverview && tab != app.TabSettings && r.environmentUnavailable(k, tabTitle(tab), view) {
				return
			}
			r.tabPage(k, tab)
		}).Grow(1).Shrink(1)
		r.taskDock(k, tabHasDock(tab), 8)
		kit.NavBar(k, kit.NavBarSpec{
			ID:           "tabs",
			Destinations: destinations(),
			Selected:     int(tab),
			OnSelect: func(index int) {
				r.app.SelectTab(app.Tabs()[index])
			},
		})
	})
}

// seedColor is the seed of the colour scheme: the brand colour of the desktop and
// of the web interface, from which the web's light primary colour, #88521C, is
// generated.
const seedColor uint32 = 0xFFF28C1B

// look is what the theme depends on; the theme is built again when it changes.
type look struct {
	dark      bool
	reduced   bool
	textScale float32
}

// applyTheme sets the theme of the frame. Its colours follow the system's light or
// dark appearance, and its text size and motion follow the system's preferences.
func (r *Root) applyTheme(c *ui.Context) {
	prefs := c.Preferences()
	current := look{dark: c.Theme().Dark, reduced: prefs.ReduceMotion, textScale: prefs.TextScale}
	if current != r.look {
		theme := kit.NewTheme(seedColor, current.dark, current.reduced, current.textScale)
		r.env.Theme = theme
		r.uiTheme = theme.UI()
		r.look = current
	}
	c.SetTheme(r.uiTheme)
	if prefs.ReduceMotion {
		c.DisableAnimations()
	}
}
