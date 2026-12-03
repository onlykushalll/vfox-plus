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

package measureapk

// The pictures of the user guide of the phone app (docs/en/user/android.md), taken in the paired
// session of the emulator job by the steps of a person, so that the guide shows what the app is and
// not what a drawing of it was: the pairing page in the light theme and in the dark one, the dialog
// that asks to trust the computer, the four tabs (the overview scrolled to the map of what is in use),
// the page of an SDK, the dialog that adds a plugin, the overview in the dark theme and the list of tasks.
//
// The computer is the end-to-end build of the desktop application against the fake vfox, for the guide as a
// machine that has every official plugin installed in several versions and projects that use them, so the pictures
// show what a person who uses the app has (a run of phone.yml started by hand; pull requests take them against a
// small machine, which tries the same steps). The app is in English, which both guides use, and the pictures are
// of the screen as it comes, 1080 by 2400, with the status bar of the emulator: the real time, and what the system
// draws there, which is not the same from one run to the next (the demo mode of Android, which would fix it,
// throws a NullPointerException in System UI at every `enter` and `exit` of the image of CI, and leaves some of
// what listens to it out of the demo mode, at random). `vfxtool frame-phone --top` cuts the status bar off when it
// gives the pictures the shape of a phone display, so that what the guide shows is the app.

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// The names of the pictures that are not of a tab (those are "android-" and the name of the tab; the one of
// the overview is taken apart, after the others). The guides link them: docs/en/dev/contributing.md lists
// them all.
const (
	pairingPicture      = "android-pairing"
	darkPairingPicture  = "android-dark-pairing"
	trustPicture        = "android-trust"
	overviewPicture     = "android-overview"
	sdkPicture          = "android-sdk"
	addPluginPicture    = "android-add-plugin"
	darkOverviewPicture = "android-dark-overview"
	tasksPicture        = "android-tasks"
)

var (
	// sdkRowLabel is the row of the SDK whose page is pictured: Node.js is installed in the fake inventory,
	// with versions, in every inventory that the pictures are taken with.
	sdkRowLabel = regexp.MustCompile(`^nodejs$`)
	// updateLabel is the button of the page of an SDK that updates its plugin, whose task the list of tasks shows.
	updateLabel = regexp.MustCompile(`^(Update|更新)$`)
	// registryLabel is the button of the toolchain that opens the plugin registry, addPluginLabel the button of the
	// registry that opens the dialog that adds a plugin, and cancelLabel the one that closes it.
	registryLabel  = regexp.MustCompile(`^(Add plugin|添加插件)$`)
	addPluginLabel = regexp.MustCompile(`^(Add from source|从来源添加)$`)
	cancelLabel    = regexp.MustCompile(`^(Cancel|取消)$`)
	// inUseLabel is the title of the part of the overview that shows what is in use, over its map.
	inUseLabel = regexp.MustCompile(`^(In use|在用版本)$`)
	// installLabel is the button of the overview that installs what a project misses, and installTaskLabel and
	// updateTaskLabel the tasks that it and the page of the SDK make, as the lists of tasks name them.
	installLabel     = regexp.MustCompile(`^(Install|补齐)$`)
	installTaskLabel = regexp.MustCompile(`^(Install|安装) \S+@`)
	updateTaskLabel  = regexp.MustCompile(`^(Update|更新) nodejs\b`)
	// allTasksLabel is the button of the overview that opens the list of tasks.
	allTasksLabel = regexp.MustCompile(`^(All tasks|全部任务)$`)
	// backLabel is the button that goes back, which every page above the tabs has.
	backLabel = regexp.MustCompile(`^(Back|返回)$`)
)

// control is what the pictures tap, scroll to, or wait for as what a tap does: what its label matches, what it is, which
// an error says, and the name that a screen without it is kept under, as name-not-found.
type control struct {
	label      *regexp.Regexp
	what, name string
}

var (
	sdkRow          = control{sdkRowLabel, "row of the SDK", "sdk-row"}
	updateButton    = control{updateLabel, "button that updates the plugin", "sdk-update"}
	registryButton  = control{registryLabel, "button that opens the registry", "registry"}
	addPluginButton = control{addPluginLabel, "button that adds a plugin", "add-plugin"}
	addPluginDialog = control{cancelLabel, "dialog that adds a plugin", "add-plugin-dialog"}
	inUse           = control{inUseLabel, "title of what is in use", "in-use"}
	installButton   = control{installLabel, "button that installs what a project misses", "install"}
	installTask     = control{installTaskLabel, "task that installs a version", "install-task"}
	updateTask      = control{updateTaskLabel, "task that updates the plugin", "update-task"}
)

// rows are rows of a screen of the pictures, 1080 by 2400, that an element is scrolled into: its middle is from top
// to bottom.
type rows struct{ top, bottom int }

var (
	// inUseRows put the title of what is in use at the head of the overview, under the title of the page, so that the
	// map under it is whole above the bar of the tabs.
	inUseRows = rows{450, 650}
	// installRows are those that the overview scrolls, between the title of the page and the bar of the tabs.
	installRows = rows{450, 1900}
	// sdkRows are those that the toolchain scrolls, under its search field and above the bar of the tabs.
	sdkRows = rows{850, 1900}
)

// keyBack is the key of Android that goes back.
const keyBack = "4"

const (
	// statusBarRows is how many rows of a screenshot, from the top, hold the status bar of the device: 118 px on the
	// 1080 by 2400 of the pictures. What the system draws there is not the tool's to wait for, and the framing of
	// the pictures cuts it off (`frame-phone --top`, in phone.yml).
	statusBarRows = 118
	// calmPoll is the time between two looks at the screen while it settles, calmPolls the number of looks in a row
	// that must find it unchanged, and calmTimeout when the tool stops waiting for it.
	calmPoll    = time.Second
	calmPolls   = 4
	calmTimeout = 60 * time.Second
	// pictureAttempts is how many times a picture is taken while the app says that the computer did not answer, and
	// dialogAttempts how many times the tool tries to close a dialog.
	pictureAttempts = 3
	dialogAttempts  = 3
	// openAgain is how long after a tap or a key what it does may take to show before it is made again, and openAttempts
	// how many times a tap that opens a page or a dialog, or that installs, is made; the task that installs is waited for
	// longer (see installMissing). staleLooks is how many dumps in a row, begun openAgain or later after a tap that opens
	// or a key back, must still show the screen that it was made on before it is made again.
	openAgain    = 10 * time.Second
	openAttempts = 3
	staleLooks   = 2
	// messageStays is how long the tool waits for the message of a task that ended to leave the screen: the app
	// shows it for 4 seconds.
	messageStays = 10 * time.Second
	// coveredTimeout is how long a scroll waits for a screen that the dialog of a process that does not answer no
	// longer covers: on a slow emulator of CI such dialogs came one after another for about five minutes.
	coveredTimeout = 6 * time.Minute
	// upToTheButton is how far the page of the app is swiped up to bring what is under it above the bar of the tabs.
	upToTheButton = 1000
	// A swipe that brings an element into its rows starts in swipeFromBelow when it moves up and in swipeFromAbove
	// when it moves down, both in what scrolls, and goes over longestSwipe rows at most (unseenSwipe when the screen
	// does not hold the element). scrollSwipes is how many swipes the element is given to come into its rows.
	swipeFromBelow = 1800
	swipeFromAbove = 900
	longestSwipe   = 1200
	unseenSwipe    = 800
	scrollSwipes   = 12
	// swipeSlack is how far the first move of a swipe takes the finger, past the slop at which the app takes a finger
	// to scroll (8 dp, 21 rows of the pictures): the page goes from there. swipeRests is how many more moves the finger
	// makes where the swipe ends, before it lifts: the app reads the speed of a finger from its last six positions in the
	// last 100 ms, as it takes the events, and a busy app takes those of a whole swipe at once, which would fling the page
	// far past the end. With the finger at the end in all of them, it has no speed, however fast they come.
	swipeSlack = 60
	swipeRests = 5
	// endSwipes is how many swipes in a row that leave the screen as it was say that the page is at its end that way:
	// one alone can be a dump of a slow emulator that shows the screen of before the swipe.
	endSwipes = 2
	// unseenWay is how many swipes in a row one way that do not show the element turn the search the other way too,
	// and twice as many after each such turn: the dumps of an app too busy to answer in time leave elements out, so
	// that two of the end of a page need not be alike.
	unseenWay = 4
)

// theme sets the theme of the system, which the app follows: dark or light. It returns when the screen has followed.
func (s *session) theme(dark bool) error {
	before := s.page()
	mode := "no"
	if dark {
		mode = "yes"
	}
	if _, err := s.adb("shell", "cmd", "uimode", "night", mode); err != nil {
		return err
	}
	s.settle(before)
	return nil
}

// pageOf returns what the rows of a screenshot under the status bar are made of, which tells one screen from
// another: two screenshots of the same screen give the same bytes, whatever the status bar says, and the status bar
// is the system's, and not what the pictures are of. A screenshot that cannot be read as a picture stands for itself.
func pageOf(screenshot []byte) []byte {
	img, err := png.Decode(bytes.NewReader(screenshot))
	if err != nil {
		return screenshot
	}
	bounds := img.Bounds()
	top := min(statusBarRows, bounds.Dy())
	pixels := make([]byte, 0, (bounds.Dy()-top)*bounds.Dx()*4)
	for y := bounds.Min.Y + top; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			pixels = append(pixels, byte(r>>8), byte(g>>8), byte(b>>8), byte(a>>8))
		}
	}
	return pixels
}

// page takes a screenshot and returns what the screen under the status bar is made of, or nothing when the device
// gives none.
func (s *session) page() []byte {
	screenshot, err := s.adb("exec-out", "screencap", "-p")
	if err != nil {
		return nil
	}
	return pageOf(screenshot)
}

// settle waits until the screen is no longer the one that the tool saw before it asked for a change (a theme), and
// then stays as it is for calmPolls looks in a row. The app and the system draw it when they can, which on a slow
// emulator is seconds after the request has returned, and in steps: neither is enough alone, as the screen does not
// change for a while after the request, and a screen that has changed once is not done while it is drawn. It gives
// up after calmTimeout, says so, and goes on.
func (s *session) settle(before []byte) {
	deadline := s.now().Add(calmTimeout)
	var last []byte
	changed, still := false, 0
	for {
		now := s.page()
		changed = changed || !bytes.Equal(now, before)
		if last != nil && bytes.Equal(now, last) {
			still++
		} else {
			still = 0
		}
		last = now
		if changed && still >= calmPolls {
			return
		}
		if !s.now().Before(deadline) {
			fmt.Fprintf(s.log, "warning: the screen did not settle in %s (changed: %t): the picture that follows may show it half drawn\n", calmTimeout, changed)
			return
		}
		s.sleep(calmPoll)
	}
}

// picture saves the screen as the picture name of the user guide, when the run takes the pictures, and
// keeps the dump of the screen beside the screenshots, which says what the picture is of when the labels
// of a screen change.
//
// When the computer does not answer, the app says so in a strip above the page (see hasStrip), or in the place of a
// check that failed, and the picture must not show it, nor the dialog of the system over a process that does not
// answer (see covered). On a slow emulator the app says it for a moment, after a change of theme for one. The screen is
// looked at before the screenshot and after it, and the picture is taken again while either has one of them, once a
// check of the health that failed has been made again (see checkHealthAgain).
func (s *session) picture(c config, name string) error {
	if c.pictures == "" {
		return nil
	}
	s.hideKeyboard()
	path := filepath.Join(c.pictures, name+".png")
	var kept screen
	for attempt := 1; ; attempt++ {
		before, _ := s.dump()
		if err := s.screenshotTo(path); err != nil {
			return err
		}
		after, err := s.dump()
		if err == nil {
			kept = after
		}
		var shows string
		switch {
		case saysUnreachable(before) || saysUnreachable(after):
			shows = "that the computer did not answer"
		case covered(before) || covered(after):
			shows = "the dialog of a process that does not answer"
		}
		if shows == "" {
			break
		}
		if attempt == pictureAttempts {
			s.keepDump(c.shots, "picture-"+name, kept)
			return fmt.Errorf("the picture %s shows %s, in each of %d attempts", name, shows, pictureAttempts)
		}
		fmt.Fprintf(s.log, "the picture %s shows %s (attempt %d of %d): taking it again\n", name, shows, attempt, pictureAttempts)
		if err := s.checkHealthAgain(after); err != nil {
			return err
		}
		s.sleep(tabSettle)
	}
	s.keepDump(c.shots, "picture-"+name, kept)
	fmt.Fprintf(s.log, "picture %s\n", name)
	return nil
}

// saysUnreachable reports whether the screen says that the computer did not answer, anywhere.
func saysUnreachable(shot screen) bool {
	return hasLabel(shot.elements, unreachableLabel)
}

// hasStrip reports whether the screen of a page of the paired app has the strip that says that the computer did not
// answer, with its button that tries again: the strip stands above the page and moves it. A check of the health that
// failed says the same in its place on the overview, which it moves nothing of.
func hasStrip(shot screen) bool {
	_, retry := lowestClickable(shot.elements, retryLabel)
	return retry && saysUnreachable(shot)
}

// checkHealthAgain taps the button that checks the health again, where the screen says that the computer did not answer
// and has no strip, which is where a check of the health failed so: it stays until it is made again, as a person makes
// it.
func (s *session) checkHealthAgain(shot screen) error {
	if !saysUnreachable(shot) || hasStrip(shot) {
		return nil
	}
	target, ok := lowestClickable(shot.elements, checkHealthLabel)
	if !ok {
		return nil
	}
	x, y := target.center()
	fmt.Fprintln(s.log, "the check of the health failed: checking it again")
	_, err := s.adb("shell", fmt.Sprintf("input tap %d %d", x, y))
	return err
}

// covered reports whether the dialog of the system of a process that does not answer is over the screen, which dump
// taps away a few times and then leaves there.
func covered(shot screen) bool {
	return hasLabel(shot.elements, notRespondingLabel)
}

// unpairedPictures takes the pictures of the pairing page, in the light theme and in the dark one, of the
// app that has not paired yet. The theme is light again when it returns.
func (s *session) unpairedPictures(c config) error {
	if err := os.MkdirAll(c.pictures, 0o755); err != nil {
		return err
	}
	if err := s.picture(c, pairingPicture); err != nil {
		return err
	}
	return s.darkPicture(c, darkPairingPicture, nil)
}

// darkPicture puts the system in the dark theme, takes the picture of what show leaves on the screen (nothing,
// when it is nil), and puts the light theme back.
func (s *session) darkPicture(c config, name string, show func() error) error {
	if err := s.theme(true); err != nil {
		return err
	}
	defer func() { _ = s.theme(false) }()
	s.sleep(tabSettle)
	if show != nil {
		if err := show(); err != nil {
			return err
		}
		s.sleep(tabSettle)
	}
	return s.picture(c, name)
}

// openTab taps the tab of the bar with the name, and waits for its page: a busy app can take the tap late, and what the
// tool read or swiped before would be the page of before. The tab is tapped again, up to openAttempts times in all,
// where the page does not show for openAgain.
func (s *session) openTab(c config, name string) error {
	for _, t := range tabs {
		if t.name != name {
			continue
		}
		for attempt := 1; ; attempt++ {
			shot, err := s.tapWhen(t.label, tabTimeout, t.name+" tab")
			if err != nil {
				s.keepDump(c.shots, "tab-"+t.name+"-not-found", shot)
				return err
			}
			s.sleep(tabSettle)
			shot, shown := s.awaitScreen(openAgain, func(shot screen) bool { return titled(shot, t.label) })
			if shown {
				return nil
			}
			if attempt == openAttempts {
				s.keepDump(c.shots, "tab-"+t.name+"-not-shown", shot)
				return fmt.Errorf("no page of the %s tab after %d taps on it: the screen has %s", t.name, attempt, labelsOf(shot.elements))
			}
			fmt.Fprintf(s.log, "no page of the %s tab after the tap on it (attempt %d of %d): tapping it again\n", t.name, attempt, openAttempts)
		}
	}
	return fmt.Errorf("no tab is named %q", name)
}

// titled reports whether the screen has the title of the page of a tab, which is the label of the tab, as an element
// that is not clickable: the tab itself, in the bar, is.
func titled(shot screen, label *regexp.Regexp) bool {
	return slices.ContainsFunc(shot.elements, func(e element) bool { return !e.clickable && label.MatchString(strings.TrimSpace(e.label)) })
}

// morePictures takes the pictures that the tabs do not give, after the memory of the paired session is read: the
// overview in the dark theme and scrolled to what is in use, the page of an SDK, the dialog that adds a plugin and the
// list of tasks.
func (s *session) morePictures(c config) error {
	// The overview in the dark theme, from its top, which says what needs the person.
	if err := s.darkPicture(c, darkOverviewPicture, func() error { return s.openTab(c, "overview") }); err != nil {
		return err
	}
	// The overview scrolled to what is in use: the map of the projects, their versions and the plugins. Its picture
	// comes before any task, which would head the overview.
	if _, err := s.scrollTo(c, inUse, inUseRows); err != nil {
		return err
	}
	if err := s.picture(c, overviewPicture); err != nil {
		return err
	}

	// The page of an SDK, whose picture is taken before its plugin is updated.
	if err := s.updatePlugin(c, func() error { return s.picture(c, sdkPicture) }); err != nil {
		return err
	}

	// The dialog that adds a plugin, which has the source and, under it, the upload of a file: it is on the page of
	// the registry, which the toolchain opens.
	if err := s.open(c, registryButton, addPluginButton); err != nil {
		return err
	}
	// A slow emulator can open the dialog late, and its screen after what it covers: the picture and the closing of the
	// dialog wait until it is there.
	if err := s.open(c, addPluginButton, addPluginDialog); err != nil {
		return err
	}
	if err := s.picture(c, addPluginPicture); err != nil {
		return err
	}
	if err := s.closeDialog(); err != nil {
		return err
	}
	if err := s.goBack(c); err != nil {
		return err
	}

	// The versions that a project misses are installed, which gives the list of tasks more than the update.
	if err := s.installMissing(c); err != nil {
		return err
	}

	// The list of tasks, which the button of the overview opens: it is at the head of the tasks that run, or of the
	// last ones, which the overview shows last.
	if err := s.showTasks(c); err != nil {
		return err
	}
	// Where the tap that updates the plugin was lost, as one on a slow emulator of CI was, the list has no task that
	// updates it: the plugin is updated once more.
	if listed, err := s.dump(); err == nil && !hasLabel(listed.elements, updateTask.label) {
		fmt.Fprintf(s.log, "no %s in the list of tasks: updating the plugin once more\n", updateTask.what)
		if err := s.goBack(c); err != nil {
			return err
		}
		if err := s.updatePlugin(c, nil); err != nil {
			return err
		}
		if err := s.showTasks(c); err != nil {
			return err
		}
		if listed, err := s.dump(); err == nil && !hasLabel(listed.elements, updateTask.label) {
			s.keepDump(c.shots, updateTask.name+"-not-found", listed)
			return fmt.Errorf("no %s in the list of tasks: the screen has %s", updateTask.what, labelsOf(listed.elements))
		}
	}
	return s.picture(c, tasksPicture)
}

// updatePlugin opens the page of the SDK, whose row in the toolchain opens it above the tabs, updates the plugin with
// its button, which gives the list of tasks a task to show, and goes back with the key of Android. show, when it is
// not nil, runs on the page before the update.
func (s *session) updatePlugin(c config, show func() error) error {
	if err := s.openTab(c, "toolchain"); err != nil {
		return err
	}
	// The row of the SDK is far down the list of the plugins.
	if _, err := s.scrollTo(c, sdkRow, sdkRows); err != nil {
		return err
	}
	if err := s.open(c, sdkRow, updateButton); err != nil {
		return err
	}
	if show != nil {
		if err := show(); err != nil {
			return err
		}
	}
	if err := s.tapAndSettle(c, updateButton); err != nil {
		return err
	}
	// The message that the task ended is not in the pictures that follow.
	s.sleep(messageStays)
	return s.goBack(c)
}

// installMissing installs the versions that a project misses, with its button on the overview, and waits until the
// overview lists a task that installs one, for tabTimeout: a busy computer and app have taken longer than openAgain to
// show it. The button is that of the first project, above those of the findings that install what was interrupted. A tap
// that is lost, as one on a slow emulator can be, is made again, on the overview shown anew: a tap that missed the
// button can have opened another page, as one on the map under it does.
func (s *session) installMissing(c config) error {
	if err := s.openTab(c, "overview"); err != nil {
		return err
	}
	for attempt := 1; ; attempt++ {
		button, err := s.scrollTo(c, installButton, installRows)
		if err != nil {
			return err
		}
		x, y := button.center()
		if _, err := s.adb("shell", fmt.Sprintf("input tap %d %d", x, y)); err != nil {
			return err
		}
		s.sleep(tabSettle)
		shot, found := s.awaitLabel(installTask.label, tabTimeout)
		if found {
			break
		}
		if attempt == openAttempts {
			s.keepDump(c.shots, installTask.name+"-not-found", shot)
			return fmt.Errorf("no %s after %d taps on the %s: the screen has %s", installTask.what, attempt, installButton.what,
				labelsOf(shot.elements))
		}
		s.keepDump(c.shots, fmt.Sprintf("%s-missing-%d", installTask.name, attempt), shot)
		fmt.Fprintf(s.log, "no %s after the tap on the %s (attempt %d of %d): tapping it again\n", installTask.what,
			installButton.what, attempt, openAttempts)
		if err := s.showOverview(c); err != nil {
			return err
		}
	}
	// The messages that the tasks ended are not in the pictures that follow.
	s.sleep(messageStays)
	return nil
}

// showOverview goes back from the pages above the tabs, where there are any, and shows the overview. It goes back only
// from a screen that is one of those pages (see aboveTabs): the dump of an app that draws anew can lack elements, the
// bar of the tabs among them, and the key of Android that goes back leaves the app from the page of a tab.
func (s *session) showOverview(c config) error {
	shot, found := s.awaitScreen(tabTimeout, func(shot screen) bool { return hasTabBar(shot) || aboveTabs(shot) })
	if found && !hasTabBar(shot) {
		if err := s.goBack(c); err != nil {
			return err
		}
	}
	return s.openTab(c, "overview")
}

// hasTabBar reports whether the screen has the bar of the tabs, which the pages of the tabs have.
func hasTabBar(shot screen) bool {
	_, ok := lowestClickable(shot.elements, tabs[0].label)
	return ok
}

// aboveTabs reports whether the screen is that of a page above the tabs, which has the button that goes back, as every
// such page of the app does, and no bar of the tabs.
func aboveTabs(shot screen) bool {
	_, back := lowestClickable(shot.elements, backLabel)
	return back && !hasTabBar(shot)
}

// awaitLabel waits until the screen has an element whose label matches pattern, for timeout at most, and returns the
// last screen that it saw and whether it has the element.
func (s *session) awaitLabel(pattern *regexp.Regexp, timeout time.Duration) (screen, bool) {
	return s.awaitScreen(timeout, func(shot screen) bool { return hasLabel(shot.elements, pattern) })
}

// awaitScreen waits until the screen is one that wanted accepts, for timeout at most, and returns the last screen that
// it saw and whether it is one.
func (s *session) awaitScreen(timeout time.Duration, wanted func(screen) bool) (screen, bool) {
	deadline := s.now().Add(timeout)
	var last screen
	for {
		if shot, err := s.dump(); err == nil {
			last = shot
			if wanted(shot) {
				return shot, true
			}
		}
		if !s.now().Before(deadline) {
			return last, false
		}
		s.sleep(pollInterval)
	}
}

// showTasks opens the list of tasks with the button of the overview, and waits for its page. Where the button does not
// come, the last screen that it saw is kept.
func (s *session) showTasks(c config) error {
	if err := s.openTab(c, "overview"); err != nil {
		return err
	}
	shot, err := s.tapBelow(allTasksLabel, tabs[0].label, tabTimeout, "button that lists all tasks")
	if err != nil {
		s.keepDump(c.shots, "all-tasks-not-found", shot)
		return err
	}
	s.sleep(tabSettle)
	return nil
}

// scrollTo swipes the page until the middle of the highest element of the screen that has the label of target is within
// the rows into, and returns the element once two reads in a row find it in the same place: a page that a swipe took
// past its end springs back, and a page that moves still moves what a tap would be aimed at. A swipe that goes too far
// is made back, one that takes the element out of the screen too: the app gives what is off the screen no size, so the
// way back is the other way of that swipe. A swipe back can go too far as well, to the end of the page, where the
// element is not on the screen either: after endSwipes swipes that left the screen as it was, the element is looked for
// the other way. A screen with the strip that says that the computer did not answer is waited on (see tapOnPage), and
// so is one that the dialog of a process that does not answer covers, for coveredTimeout at most, as a swipe would go
// to the dialog. The screen that does not bring the element there in scrollSwipes swipes is kept as name-not-found,
// and the error says of each swipe where the element was before it, which tells a page that did not move from one that
// swung past the rows.
func (s *session) scrollTo(c config, target control, into rows) (element, error) {
	var last screen
	var unread error
	var trail []string
	var coveredSince time.Time
	deadline := s.now().Add(tabTimeout)
	// toward is the way of the swipes for an element that the screen does not hold: 1, up, which shows what is under the
	// screen, until a swipe takes the element out of it. held says that the screen held it before the last swipe, which
	// went the way swiped.
	toward, held, swiped := 1, false, 1
	// seen is the screen that the last swipe was made on, and still the swipes in a row that left it as it was. missed is
	// the swipes in a row, the way toward, that were made for an element that the screen did not hold, and way the many
	// that turn the search.
	var seen []element
	still, missed, way := 0, 0, unseenWay
	// there is the element as the read before found it in the rows, where it did, and moving whether the reads ran out
	// of time on an element that did not stay in one place.
	var there *element
	moving := false
	// drawn is until when a screen that is as it was before the last swipe is taken for one that the app has not drawn
	// anew yet.
	var drawn time.Time
	for swipes := 0; ; {
		shot, err := s.dump()
		unread = err
		if err == nil {
			last = shot
		}
		if err == nil && covered(shot) {
			if coveredSince.IsZero() {
				coveredSince = s.now()
			}
			if s.now().Sub(coveredSince) >= coveredTimeout {
				break
			}
			s.sleep(pollInterval)
			deadline = s.now().Add(tabTimeout)
			continue
		}
		if err != nil || hasStrip(shot) {
			if !s.now().Before(deadline) {
				break
			}
			s.sleep(pollInterval)
			continue
		}
		coveredSince = time.Time{}
		found, ok := highest(shot.elements, target.label)
		_, y := found.center()
		if ok && y >= into.top && y <= into.bottom {
			if there != nil && *there == found {
				return found, nil
			}
			if there != nil && !s.now().Before(deadline) {
				moving = true
				break
			}
			there = &found
			s.sleep(pollInterval)
			continue
		}
		there = nil
		// The screen of before the swipe is that of an app that has not drawn what the swipe did yet, as a busy one for
		// a while: another swipe on its word would take the page past what is looked for. It is read again until drawn,
		// after which a screen that stayed as it was says that the page did not move.
		if swipes > 0 && slices.Equal(shot.elements, seen) && s.now().Before(drawn) {
			s.sleep(pollInterval)
			continue
		}
		if swipes == scrollSwipes {
			break
		}
		if swipes > 0 && slices.Equal(shot.elements, seen) {
			still++
		} else {
			still = 0
		}
		seen = shot.elements
		switch {
		case held && !ok:
			toward, missed = -swiped, 0
		case !ok && still >= endSwipes:
			toward, still, missed = -toward, 0, 0
		case !ok && missed >= way:
			toward, still, missed, way = -toward, 0, 0, 2*way
		}
		distance := toward * unseenSwipe
		if ok {
			distance = max(min(y-(into.top+into.bottom)/2, longestSwipe), -longestSwipe)
			missed = 0
		} else {
			missed++
		}
		if ok {
			trail = append(trail, fmt.Sprintf("%+d at %d", distance, y))
		} else {
			trail = append(trail, fmt.Sprintf("%+d unseen", distance))
		}
		if err := s.swipeBy(distance); err != nil {
			return element{}, err
		}
		held, swiped = ok, 1
		if distance < 0 {
			swiped = -1
		}
		swipes++
		s.sleep(tabSettle)
		deadline, drawn = s.now().Add(tabTimeout), s.now().Add(openAgain)
	}
	s.keepDump(c.shots, target.name+"-not-found", last)
	if moving {
		return element{}, fmt.Errorf("the %s does not stay in one place in the rows %d to %d of the screen within %s: the screen has %s",
			target.what, into.top, into.bottom, tabTimeout, labelsOf(last.elements))
	}
	err := fmt.Errorf("no %s in the rows %d to %d of the screen after %d swipes at most (%s): the screen has %s",
		target.what, into.top, into.bottom, scrollSwipes, strings.Join(trail, ", "), labelsOf(last.elements))
	if unread != nil {
		// The screen that it has is the last one that could be read, which may be that of before a swipe.
		err = fmt.Errorf("%w; it cannot be read since: %w", err, unread)
	}
	return element{}, err
}

// swipeBy swipes the page by distance rows: up when it is positive, which shows what is under the screen, and down when
// it is negative.
func (s *session) swipeBy(distance int) error {
	from := swipeFromBelow
	if distance < 0 {
		from = swipeFromAbove
	}
	_, err := s.adb("shell", swipeCommand(from, distance))
	return err
}

// swipeCommand is the command of the device that swipes a finger from the row from, in the middle of the screen, so
// that the page goes by distance rows: the press, a move past the slop, the move to the end, the moves of a finger that
// rests there (swipeRests) and the release, each an event of its own. `input swipe` waits for the app to take each
// event, and on a busy emulator the press alone can take longer than the whole swipe lasts, which then has no move at
// all: the app got a press and a release far from it, and opened what it lay on, as a project of the map of the
// overview.
func swipeCommand(from, distance int) string {
	slack := swipeSlack
	if distance < 0 {
		slack = -swipeSlack
	}
	first := from - slack
	to := first - distance
	move := func(y int) string { return fmt.Sprintf("input motionevent MOVE 540 %d; ", y) }
	return fmt.Sprintf("input motionevent DOWN 540 %d; ", from) + move(first) +
		strings.Repeat(move(to), 1+swipeRests) + fmt.Sprintf("input motionevent UP 540 %d", to)
}

// tapAndSettle taps the control and waits for what the tap does. A screen that does not show it is kept as
// name-not-found beside the screenshots.
func (s *session) tapAndSettle(c config, from control) error {
	shot, err := s.tapOnPage(from.label, tabTimeout, from.what)
	if err != nil {
		s.keepDump(c.shots, from.name+"-not-found", shot)
		return err
	}
	s.sleep(tabSettle)
	return nil
}

// open taps from, and waits until the screen has to, which the tap opens. A tap can land elsewhere: when the emulator
// drops its network for a moment between the dump and the tap, the app shows the strip above the page, which moves what
// is under it. The control is tapped again, up to openAttempts times in all, when staleLooks dumps in a row that began
// openAgain or later after the last tap still show it, without the strip. A dump of a slow emulator can show the screen
// of before the tap, and a tap made on its word lands on what the first one opened: on the page of an SDK, where the
// row was, on the button that makes a version global. A screen that does not show to is kept as name-not-found beside
// the screenshots.
func (s *session) open(c config, from, to control) error {
	if err := s.tapAndSettle(c, from); err != nil {
		return err
	}
	tapped, taps, stayed := s.now(), 1, 0
	var last screen
	for {
		began := s.now()
		shot, err := s.dump()
		if err != nil {
			stayed = 0
		} else {
			last = shot
			if hasLabel(shot.elements, to.label) {
				return nil
			}
			target, ok := lowestClickable(shot.elements, from.label)
			if ok && !hasStrip(shot) && began.Sub(tapped) >= openAgain {
				stayed++
			} else {
				stayed = 0
			}
			if stayed == staleLooks && taps < openAttempts {
				fmt.Fprintf(s.log, "no %s after the tap on the %s (attempt %d of %d): tapping it again\n", to.what, from.what, taps, openAttempts)
				x, y := target.center()
				if _, err := s.adb("shell", fmt.Sprintf("input tap %d %d", x, y)); err != nil {
					return err
				}
				tapped, taps, stayed = s.now(), taps+1, 0
				s.sleep(tabSettle)
				continue
			}
		}
		// A control that is about to be tapped again gets the looks that it needs, however long the dumps take.
		if s.now().Sub(tapped) >= tabTimeout && (stayed == 0 || taps == openAttempts) {
			s.keepDump(c.shots, to.name+"-not-found", last)
			return fmt.Errorf("no %s within %s: the screen has %s", to.what, tabTimeout, labelsOf(last.elements))
		}
		s.sleep(pollInterval)
	}
}

// goBack goes back with the key of Android, as a person does, from a page above the tabs to the page of a tab, and
// returns when the screen has the bar of the tabs. A dialog of the system that comes over the app takes the key, as the
// one that says that System UI does not answer did on a slow emulator of CI, and the page stays: when staleLooks dumps
// in a row, begun openAgain or later after the key, still show a page above the tabs (see aboveTabs), the key is pressed
// again, up to openAttempts times in all. A screen that does not get the bar is kept as back-not-found beside the
// screenshots.
func (s *session) goBack(c config) error {
	press := func() error {
		_, err := s.adb("shell", "input", "keyevent", keyBack)
		s.sleep(tabSettle)
		return err
	}
	if err := press(); err != nil {
		return err
	}
	pressed, presses, stayed := s.now(), 1, 0
	var last screen
	for {
		began := s.now()
		shot, err := s.dump()
		if err != nil {
			stayed = 0
		} else {
			last = shot
			if hasTabBar(shot) {
				return nil
			}
			if began.Sub(pressed) >= openAgain && aboveTabs(shot) {
				stayed++
			} else {
				stayed = 0
			}
			if stayed == staleLooks && presses < openAttempts {
				fmt.Fprintf(s.log, "no bar of the tabs after the key back (attempt %d of %d): pressing it again\n", presses, openAttempts)
				if err := press(); err != nil {
					return err
				}
				pressed, presses, stayed = s.now(), presses+1, 0
				continue
			}
		}
		if s.now().Sub(pressed) >= tabTimeout && (stayed == 0 || presses == openAttempts) {
			s.keepDump(c.shots, "back-not-found", last)
			return fmt.Errorf("no bar of the tabs within %s of the key back: the screen has %s", tabTimeout, labelsOf(last.elements))
		}
		s.sleep(pollInterval)
	}
}

// tapBelow swipes the page up until the screen shows, above the bar of the tabs, a clickable element whose label matches
// pattern, taps it and returns the screen. bar is the label of a tab of the bar, which says where the bar begins: what
// is scrolled out of the screen is in the accessibility tree as well, and what is under the bar cannot be tapped. The
// screen it returns when it fails is the last one it dumped.
func (s *session) tapBelow(pattern, bar *regexp.Regexp, timeout time.Duration, what string) (screen, error) {
	deadline := s.now().Add(timeout)
	var last screen
	for {
		shot, err := s.dump()
		strip := err == nil && hasStrip(shot)
		if err == nil {
			last = shot
			if target, ok := aboveBar(shot.elements, pattern, bar); ok && !strip {
				x, y := target.center()
				if _, err := s.adb("shell", fmt.Sprintf("input tap %d %d", x, y)); err != nil {
					return shot, err
				}
				return shot, nil
			}
		}
		if !s.now().Before(deadline) {
			return last, fmt.Errorf("no %s above the bar of the tabs within %s: the screen has %s", what, timeout, labelsOf(last.elements))
		}
		// A page with the strip is waited on where it is (see tapOnPage).
		if !strip {
			if err := s.swipeBy(upToTheButton); err != nil {
				return last, err
			}
		}
		s.sleep(pollInterval)
	}
}

// closeDialog cancels the dialog that is open, and returns when it has gone: the page that it covers cannot show its
// tabs before. It taps the button, and when the dialog is still there it goes back with the key of Android, as a
// person does, up to dialogAttempts times in all.
func (s *session) closeDialog() error {
	for attempt := 1; attempt <= dialogAttempts; attempt++ {
		shot, err := s.dump()
		if err == nil && !hasLabel(shot.elements, cancelLabel) {
			return nil
		}
		if attempt == 1 {
			if target, ok := lowestClickable(shot.elements, cancelLabel); ok {
				x, y := target.center()
				_, _ = s.adb("shell", fmt.Sprintf("input tap %d %d", x, y))
				s.sleep(tabSettle)
				continue
			}
		}
		_, _ = s.adb("shell", "input", "keyevent", keyBack)
		s.sleep(tabSettle)
	}
	shot, err := s.dump()
	if err == nil && !hasLabel(shot.elements, cancelLabel) {
		return nil
	}
	return fmt.Errorf("the dialog is still open after %d attempts to close it: the screen has %s", dialogAttempts, labelsOf(shot.elements))
}

// hideKeyboard closes the soft keyboard when one is shown. An emulator that has no hardware keyboard shows it when a field of
// the app has the focus, and the field of the dialog that adds a plugin has it as the dialog opens: the keyboard covers the
// lower half of the dialog and its buttons, which the tool would then tap in place of the button. The key of Android that goes
// back closes the keyboard, and leaves the dialog and its field.
func (s *session) hideKeyboard() {
	out, err := s.adb("shell", "dumpsys", "input_method")
	if err != nil || !bytes.Contains(out, []byte("mInputShown=true")) {
		return
	}
	_, _ = s.adb("shell", "input", "keyevent", keyBack)
	s.sleep(tabSettle)
}
