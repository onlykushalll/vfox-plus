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
// that asks to trust the computer, the four tabs, the page of an SDK, the dialog that adds a plugin,
// the overview in the dark theme and the list of tasks.
//
// The computer is the end-to-end build of the desktop application against the fake vfox, which has
// SDKs installed and plugins to offer, so the pictures show what a person who uses the app has. The app
// is in English, which both guides use, and the pictures are of the screen as it comes, 1080 by 2400, with
// the status bar of the emulator: the real time, and what the system draws there, which is not the same
// from one run to the next (the demo mode of Android, which would fix it, throws a NullPointerException in
// System UI at every `enter` and `exit` of the image of CI, and leaves some of what listens to it out of
// the demo mode, at random). `vfxtool frame-phone --top` cuts the status bar off when it gives the pictures
// the shape of a phone display, so that what the guide shows is the app.

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

// The names of the pictures that are not of a tab (those are "android-" and the name of the tab). The
// guides link them: docs/en/dev/contributing.md lists them all.
const (
	pairingPicture      = "android-pairing"
	darkPairingPicture  = "android-dark-pairing"
	trustPicture        = "android-trust"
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
	// allTasksLabel is the button of the overview that opens the list of tasks.
	allTasksLabel = regexp.MustCompile(`^(All tasks|全部任务)$`)
)

// control is what the pictures tap, or wait for as what a tap opens: what its label matches, what it is, which an error
// says, and the name that a screen without it is kept under, as name-not-found.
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
	// openAgain is how long after a tap the screen may still show what was tapped before it is tapped again, and
	// openAttempts how many times a tap that opens a page or a dialog is made.
	openAgain    = 10 * time.Second
	openAttempts = 3
	// messageStays is how long the tool waits for the message of a task that ended to leave the screen: the app
	// shows it for 4 seconds.
	messageStays = 10 * time.Second
	// swipeUp swipes the page of the app up, which shows what is under it, on the 1080 by 2400 of the pictures.
	swipeUp = "input swipe 540 1800 540 800 300"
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
// When the computer does not answer, the app says so in a strip above the page (see hasStrip), and the picture must not
// show it.
// On a slow emulator the app says it for a moment, after a change of theme for one. The screen is looked at
// before the screenshot and after it, and the picture is taken again while either has the strip.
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
		if !hasStrip(before) && !hasStrip(after) {
			break
		}
		if attempt == pictureAttempts {
			s.keepDump(c.shots, "picture-"+name, kept)
			return fmt.Errorf("the picture %s shows that the computer did not answer, in each of %d attempts", name, pictureAttempts)
		}
		fmt.Fprintf(s.log, "the picture %s shows that the computer did not answer (attempt %d of %d): taking it again\n", name, attempt, pictureAttempts)
		s.sleep(tabSettle)
	}
	s.keepDump(c.shots, "picture-"+name, kept)
	fmt.Fprintf(s.log, "picture %s\n", name)
	return nil
}

// hasStrip reports whether the screen of a page of the paired app has the strip that says that the computer did not
// answer.
func hasStrip(shot screen) bool {
	return hasLabel(shot.elements, unreachableLabel)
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

// openTab taps the tab of the bar with the name, and waits for its page.
func (s *session) openTab(c config, name string) error {
	for _, t := range tabs {
		if t.name != name {
			continue
		}
		shot, err := s.tapWhen(t.label, tabTimeout, t.name+" tab")
		if err != nil {
			s.keepDump(c.shots, "tab-"+t.name+"-not-found", shot)
			return err
		}
		s.sleep(tabSettle)
		return nil
	}
	return fmt.Errorf("no tab is named %q", name)
}

// morePictures takes the pictures that the tabs do not give, after the four tabs: the page of an SDK, the
// dialog that adds a plugin, the overview in the dark theme and the list of tasks.
func (s *session) morePictures(c config) error {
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
	if err := s.goBack(); err != nil {
		return err
	}

	// The overview in the dark theme.
	if err := s.darkPicture(c, darkOverviewPicture, func() error { return s.openTab(c, "overview") }); err != nil {
		return err
	}

	// The list of tasks, which the button of the overview opens: it is at the head of the last tasks, under what the
	// overview shows first.
	shot, err := s.openTasks(c)
	if err != nil {
		// The overview lists no task where the tap that updates the plugin was lost, as one on a slow emulator of CI
		// was: the plugin is updated once more.
		fmt.Fprintf(s.log, "%v: updating the plugin once more\n", err)
		if err := s.updatePlugin(c, nil); err != nil {
			return err
		}
		shot, err = s.openTasks(c)
	}
	if err != nil {
		s.keepDump(c.shots, "all-tasks-not-found", shot)
		return err
	}
	s.sleep(tabSettle)
	return s.picture(c, tasksPicture)
}

// updatePlugin opens the page of the SDK, whose row in the toolchain opens it above the tabs, updates the plugin with
// its button, which gives the list of tasks a task to show, and goes back with the key of Android. show, when it is
// not nil, runs on the page before the update.
func (s *session) updatePlugin(c config, show func() error) error {
	if err := s.openTab(c, "toolchain"); err != nil {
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
	return s.goBack()
}

// openTasks opens the list of tasks with the button of the overview, and returns the last screen that it saw where it
// fails.
func (s *session) openTasks(c config) (screen, error) {
	if err := s.openTab(c, "overview"); err != nil {
		return screen{}, err
	}
	return s.tapBelow(allTasksLabel, tabs[0].label, tabTimeout, "button that lists all tasks")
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
// is under it. A screen that still shows from, without the strip, openAgain after the last tap is tapped again, up to
// openAttempts times in all. A screen that does not show to is kept as name-not-found beside the screenshots.
func (s *session) open(c config, from, to control) error {
	if err := s.tapAndSettle(c, from); err != nil {
		return err
	}
	tapped, taps := s.now(), 1
	var last screen
	for {
		if shot, err := s.dump(); err == nil {
			last = shot
			if hasLabel(shot.elements, to.label) {
				return nil
			}
			again := taps < openAttempts && s.now().Sub(tapped) >= openAgain && !hasStrip(shot)
			if target, ok := lowestClickable(shot.elements, from.label); ok && again {
				fmt.Fprintf(s.log, "no %s after the tap on the %s (attempt %d of %d): tapping it again\n", to.what, from.what, taps, openAttempts)
				x, y := target.center()
				if _, err := s.adb("shell", fmt.Sprintf("input tap %d %d", x, y)); err != nil {
					return err
				}
				tapped, taps = s.now(), taps+1
				s.sleep(tabSettle)
				continue
			}
		}
		if s.now().Sub(tapped) >= tabTimeout {
			s.keepDump(c.shots, to.name+"-not-found", last)
			return fmt.Errorf("no %s within %s: the screen has %s", to.what, tabTimeout, labelsOf(last.elements))
		}
		s.sleep(pollInterval)
	}
}

// goBack goes back with the key of Android, as a person does, and waits for the page that it goes back to.
func (s *session) goBack() error {
	if _, err := s.adb("shell", "input", "keyevent", keyBack); err != nil {
		return err
	}
	s.sleep(tabSettle)
	return nil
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
			if _, err := s.adb("shell", swipeUp); err != nil {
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
