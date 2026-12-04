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

// With --check-back-after-recreation the paired session opens the registry of the plugins from the toolchain, has
// Android make the activity again, and fails unless the new activity shows the registry and the key back then leads to
// the toolchain with the app still in front. Android makes an activity again where the configuration of the system
// changes in a way that the activity does not take on itself, as the colours of a new wallpaper do, or the bold text of
// the accessibility, which the check turns on. mygo (0.11.1) then opened the link of the activity's intent once more,
// the pairing link that the session paired with, whose dialog came back over the page; and it tells Android that the app
// takes the system's back only when that changes, while the windows of an activity that is made again are in none yet,
// so that its callback took nothing: the key left the app, from a page above the tabs and from a dialog alike. The app
// keeps both as they were (mygo/phone/internal/androidrecreate). Only a device makes an activity again.

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// boldTextOn and boldTextOff turn the bold text of the accessibility on and off, which Android makes the activities of
// the apps again for: those that do not take the change of the weight of the font on themselves, as mygo's does not.
const (
	boldTextOn  = "settings put secure font_weight_adjustment 300"
	boldTextOff = "settings put secure font_weight_adjustment 0"
)

// backAfterRecreation is --check-back-after-recreation.
func (s *session) backAfterRecreation(c config, pkg string) error {
	if err := s.openTab(c, "toolchain"); err != nil {
		return err
	}
	if err := s.open(c, registryButton, addPluginButton); err != nil {
		return err
	}
	before, err := s.windowsOf(pkg)
	if err != nil {
		return err
	}
	if _, err := s.adb("shell", boldTextOn); err != nil {
		return err
	}
	// The pictures that may follow on this device are taken with the text as it was.
	defer func() { _, _ = s.adb("shell", boldTextOff) }()
	if err := s.awaitNewWindow(pkg, before); err != nil {
		return err
	}
	// The new activity shows the page again, without the dialog of the link that opened the one before it, and the
	// key goes back once it has.
	onRegistry := func(shot screen) bool { return aboveTabs(shot) && hasLabel(shot.elements, addPluginButton.label) }
	shot, shown := s.awaitScreen(tabTimeout, func(shot screen) bool { return onRegistry(shot) || hasLabel(shot.elements, confirmLabel) })
	switch {
	case shown && hasLabel(shot.elements, confirmLabel):
		s.keepDump(c.shots, "recreation", shot)
		return fmt.Errorf("the activity that Android made again opened the pairing link once more: the screen has %s", labelsOf(shot.elements))
	case !shown:
		s.keepDump(c.shots, "recreation", shot)
		return fmt.Errorf("no registry of the plugins within %s after Android made the activity again: the screen has %s",
			tabTimeout, labelsOf(shot.elements))
	}
	s.sleep(tabSettle)
	if err := s.goBack(c); err != nil {
		if front, frontErr := s.front(); frontErr == nil && !strings.HasPrefix(front, pkg+"/") {
			return fmt.Errorf("the key back, after Android made the activity again, took the app out of the front: %s is in front", front)
		}
		return err
	}
	fmt.Fprintln(s.log, "after Android made the activity again, the key back led from the registry of the plugins to the toolchain")
	return nil
}

// windowsOf is the windows of the activities of pkg, as the report of the windows of the device names them.
func (s *session) windowsOf(pkg string) ([]string, error) {
	report, err := s.adb("shell", "dumpsys", "window")
	if err != nil {
		return nil, err
	}
	window := regexp.MustCompile(`Window\{([0-9a-f]+) u\d+ ` + regexp.QuoteMeta(pkg) + `/[^\s}]+\}`)
	var windows []string
	for _, match := range window.FindAllSubmatch(report, -1) {
		windows = append(windows, string(match[1]))
	}
	return windows, nil
}

// awaitNewWindow waits until pkg has a window that is not one of before, which an activity that Android made again
// has, for tabTimeout at most.
func (s *session) awaitNewWindow(pkg string, before []string) error {
	deadline := s.now().Add(tabTimeout)
	for {
		windows, err := s.windowsOf(pkg)
		if err == nil && slices.ContainsFunc(windows, func(w string) bool { return !slices.Contains(before, w) }) {
			return nil
		}
		if !s.now().Before(deadline) {
			missing := fmt.Errorf("no new window of the app within %s of the bold text, which has Android make the activity again: it has the windows %v, as before",
				tabTimeout, before)
			if err != nil {
				return fmt.Errorf("%w; the windows cannot be read: %w", missing, err)
			}
			return missing
		}
		s.sleep(pollInterval)
	}
}
