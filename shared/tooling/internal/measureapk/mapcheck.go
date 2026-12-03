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

// With --check-map-tap the paired session taps a project on the map of what is in use of the overview, and fails unless
// the page of the project opens. The pointer of a finger leaves the screen as it lifts, before the frame that sees its
// click, which only a device shows, since the tests of the screens draw a frame in between: the map once opened the
// node that the keyboard is on in place of the one tapped, the global versions of the machine profiles, on the
// toolchain.

import (
	"fmt"
	"regexp"
)

var (
	// mapLabel begins the label of the map of what is in use, which is one element of the accessibility tree: its
	// nodes are not.
	mapLabel = regexp.MustCompile(`^(Map of what is in use\.|正在使用内容的地图。)`)
	// mapProjectLabel is the title of the page of the project of the machine profiles that --check-map-tap taps, and
	// backLabel the button of a page that goes back.
	mapProjectLabel = regexp.MustCompile(`^payments-api$`)
	backLabel       = regexp.MustCompile(`^(Back|返回)$`)
)

// mapProjectX and mapProjectY are where the island of that project stands on the map of the machine profiles, in
// hundredths of the width and of the height of the map: on the right of its front row.
const mapProjectX, mapProjectY = 78, 75

// mapOpensWhatIsTapped scrolls the overview to what is in use, taps the island of the project on the map, waits for
// the page of the project and goes back to the overview. A tap that is lost, which leaves the map shown, is made again.
func (s *session) mapOpensWhatIsTapped(c config) error {
	if err := s.showOverview(c); err != nil {
		return err
	}
	if _, err := s.scrollTo(c, inUse, inUseRows); err != nil {
		return err
	}
	shown := func(shot screen) bool {
		_, ok := highest(shot.elements, mapLabel)
		return ok
	}
	for attempt := 1; ; attempt++ {
		shot, found := s.awaitScreen(tabTimeout, shown)
		if !found {
			s.keepDump(c.shots, "map-not-found", shot)
			return fmt.Errorf("no map of what is in use within %s: the screen has %s", tabTimeout, labelsOf(shot.elements))
		}
		m, _ := highest(shot.elements, mapLabel)
		x, y := m.left+(m.right-m.left)*mapProjectX/100, m.top+(m.bottom-m.top)*mapProjectY/100
		if _, err := s.adb("shell", fmt.Sprintf("input tap %d %d", x, y)); err != nil {
			return err
		}
		s.sleep(tabSettle)
		shot, left := s.awaitScreen(openAgain, func(shot screen) bool { return !shown(shot) })
		if left {
			break
		}
		if attempt == openAttempts {
			s.keepDump(c.shots, "map-tap", shot)
			return fmt.Errorf("the map of what is in use stays after %d taps on it: the screen has %s", attempt, labelsOf(shot.elements))
		}
		fmt.Fprintf(s.log, "the map stays after the tap on it (attempt %d of %d): tapping it again\n", attempt, openAttempts)
	}
	page, opened := s.awaitScreen(tabTimeout, func(shot screen) bool {
		return hasLabel(shot.elements, mapProjectLabel) && hasLabel(shot.elements, backLabel)
	})
	if !opened {
		s.keepDump(c.shots, "map-tap", page)
		return fmt.Errorf("a tap on the project payments-api on the map did not open its page within %s: the screen has %s",
			tabTimeout, labelsOf(page.elements))
	}
	fmt.Fprintln(s.log, "a tap on a project on the map opened its page")
	return s.goBack(c)
}
