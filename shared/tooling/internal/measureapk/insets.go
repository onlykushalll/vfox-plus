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

// With --check-dialog-insets the paired session opens the chooser of the distributions of Java, a dialog as high as the window
// allows, and fails where it goes under the status bar or the navigation bar of the device: the app draws under both, and only a
// device says how far they reach.

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var (
	javaRowLabel       = regexp.MustCompile(`^java$`)
	addVersionLabel    = regexp.MustCompile(`^(Add version|添加版本)$`)
	distributionButton = regexp.MustCompile(`^OpenJDK$`)
	distributionLabel  = regexp.MustCompile(`^(Distribution|发行版)$`)
	// barFrame is the frame of a bar of the system in the report of the windows, on a line that names the kind of the bar.
	barFrame = regexp.MustCompile(`(statusBars|navigationBars)[^\n]*?\[(\d+),(\d+)\]\[(\d+),(\d+)\]`)
)

// bars are the rows of the screen, in pixels, between the status bar and the navigation bar; bottom is 0 where the report names no
// navigation bar at the bottom.
type bars struct{ top, bottom int }

// barsOf reads where the bars of the system are in the report of the windows of the device (`dumpsys window`).
func barsOf(report string) (bars, bool) {
	var found bars
	for _, match := range barFrame.FindAllStringSubmatch(report, -1) {
		values := make([]int, 4)
		for i := range values {
			values[i], _ = strconv.Atoi(match[i+2])
		}
		left, top, right, bottom := values[0], values[1], values[2], values[3]
		if right <= left || bottom <= top {
			continue
		}
		switch {
		case match[1] == "statusBars" && top == 0:
			found.top = max(found.top, bottom)
		case match[1] == "navigationBars" && top > 0:
			if found.bottom == 0 || top < found.bottom {
				found.bottom = top
			}
		}
	}
	return found, found.top > 0
}

// dialogKeepsClearOfTheBars opens the chooser of the distributions of Java from the toolchain, checks that it stands between the
// bars of the system, closes it and goes back to the overview.
func (s *session) dialogKeepsClearOfTheBars(c config) error {
	for _, step := range []struct {
		label *regexp.Regexp
		what  string
	}{
		{tabs[2].label, "toolchain tab"}, {javaRowLabel, "row of Java"}, {addVersionLabel, "button that adds a version"},
		{distributionButton, "button that chooses the distribution"},
	} {
		shot, err := s.tapOnPage(step.label, tabTimeout, step.what)
		if err != nil {
			s.keepDump(c.shots, "insets-not-found", shot)
			return err
		}
		s.sleep(tabSettle)
	}
	var dialog screen
	deadline := s.now().Add(tabTimeout)
	for {
		shot, err := s.dump()
		if err == nil {
			dialog = shot
			if hasLabel(shot.elements, distributionLabel) && hasLabel(shot.elements, closeLabel) {
				break
			}
		}
		if !s.now().Before(deadline) {
			s.keepDump(c.shots, "insets-no-dialog", dialog)
			return fmt.Errorf("no chooser of the distributions within %s: the screen has %s", tabTimeout, labelsOf(dialog.elements))
		}
		s.sleep(pollInterval)
	}
	s.keepDump(c.shots, "insets-dialog", dialog)
	if err := s.screenshotTo(filepath.Join(c.shots, "insets-dialog.png")); err != nil {
		return err
	}
	report, err := s.adb("shell", "dumpsys", "window")
	if err != nil {
		return err
	}
	system, ok := barsOf(string(report))
	if !ok {
		return fmt.Errorf("the report of the windows names no status bar:\n%s", report)
	}
	panel, height, labelled := dialogPanel(dialog.elements)
	if panel.bottom-panel.top < height/2 {
		return fmt.Errorf("no element of the chooser spans its dialog; those labelled so: %s", labelled)
	}
	if panel.top < system.top || system.bottom > 0 && panel.bottom > system.bottom {
		return fmt.Errorf("the dialog spans the rows %d to %d, and the bars of the system leave %d to %d", panel.top, panel.bottom,
			system.top, system.bottom)
	}
	fmt.Fprintf(s.log, "the dialog stands in the rows %d to %d, between the bars of the system (%d, %d)\n", panel.top, panel.bottom,
		system.top, system.bottom)
	if _, err := s.tapWhen(closeLabel, tabTimeout, "button that closes the chooser"); err != nil {
		return err
	}
	s.sleep(tabSettle)
	// The page of the versions, then that of Java, stand above the tabs: the key back leaves the first, and goBack the
	// second, pressing again while the tabs do not show. A slow emulator once gave a press to the soft keyboard that was
	// still going away, which left the page of Java where the overview was looked for.
	if _, err := s.adb("shell", "input", "keyevent", keyBack); err != nil {
		return err
	}
	s.sleep(tabSettle)
	if err := s.goBack(c); err != nil {
		return err
	}
	_, err = s.tapWhen(tabs[0].label, tabTimeout, "overview tab")
	s.sleep(tabSettle)
	return err
}

// dialogPanel is the tallest element that is labelled with the title of the chooser, which is its panel, the height of the
// screen, and the elements labelled so, for an error.
func dialogPanel(elements []element) (panel element, height int, labelled string) {
	var all []string
	for _, e := range elements {
		height = max(height, e.bottom)
		if distributionLabel.MatchString(strings.TrimSpace(e.label)) {
			all = append(all, fmt.Sprintf("[%d,%d][%d,%d]", e.left, e.top, e.right, e.bottom))
			if e.bottom-e.top > panel.bottom-panel.top {
				panel = e
			}
		}
	}
	return panel, height, strings.Join(all, " ")
}
