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

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

// windowReport is the part of `dumpsys window` that names where the bars of the system are, on a Pixel 6 with three buttons.
const windowReport = `  InsetsState
    InsetsSource id=a7a0000 type=statusBars frame=[0,0][1080,118] visible=true flags=[]
    InsetsSource id=a7a0001 type=mandatorySystemGestures frame=[0,0][1080,150] visible=true flags=[]
    InsetsSource id=b2b0001 type=navigationBars frame=[0,2274][1080,2400] visible=true flags=[]
`

func TestTheBarsOfTheSystem(t *testing.T) {
	if got, ok := barsOf(windowReport); !ok || got != (bars{118, 2274}) {
		t.Errorf("%+v %v", got, ok)
	}
	if got, ok := barsOf("InsetsSource: {mType=statusBars mFrame=[0,0][1080,132] mVisible=true}"); !ok || got != (bars{top: 132}) {
		t.Errorf("%+v %v", got, ok)
	}
	if _, ok := barsOf("nothing of bars"); ok {
		t.Error("bars in a report without any")
	}
}

// insetsNode is one element of a dump.
func insetsNode(text, description string, clickable bool, left, top, right, bottom int) string {
	return fmt.Sprintf(`<node text=%q content-desc=%q clickable="%t" bounds="[%d,%d][%d,%d]" />`, text, description, clickable, left, top, right, bottom)
}

// chooserScreen is the chooser of the distributions, whose panel spans the rows top to bottom.
func chooserScreen(top, bottom int) string {
	return `<hierarchy rotation="0">` +
		insetsNode("", "Distribution", false, 63, top, 1017, bottom) +
		insetsNode("Distribution", "", false, 400, top+250, 680, top+330) +
		insetsNode("Close", "", true, 800, bottom-190, 950, bottom-64) +
		`</hierarchy>`
}

// closeTap is where a tap on Close goes in the chooser that ends at the row bottom.
func closeTap(bottom int) string {
	return "875 " + strconv.Itoa(bottom-127)
}

// insetsMachine is the app, whose chooser of the distributions spans the rows top to bottom.
func insetsMachine(top, bottom int) *screenMachine {
	m := guideMachine()
	m.screens["overview"] = pageScreen("Overview", "")
	m.screens["toolchain"] = pageScreen("Toolchain", insetsNode("java", "", true, 40, 900, 1040, 1100))
	m.screens["java"] = coverScreen("java", backNode+"\n"+insetsNode("Add version", "", true, 100, 400, 600, 520))
	m.screens["versions"] = coverScreen("java", backNode+"\n"+insetsNode("OpenJDK", "", true, 100, 600, 400, 700))
	m.screens["chooser"] = chooserScreen(top, bottom)
	m.next["overview"] = map[string]string{"675 2300": "toolchain"}
	m.next["toolchain"] = map[string]string{"540 1000": "java", "135 2300": "overview"}
	m.next["java"] = map[string]string{"350 460": "versions"}
	m.next["versions"] = map[string]string{"250 650": "chooser"}
	m.next["chooser"] = map[string]string{closeTap(bottom): "versions"}
	m.back = map[string]string{"chooser": "versions", "versions": "java", "java": "toolchain"}
	m.now = "overview"
	return m
}

// A tall dialog that goes under the status bar or the navigation bar fails the run.
func TestATallDialogStandsBetweenTheBarsOfTheSystem(t *testing.T) {
	for _, c := range []struct {
		top, bottom int
		want        string
	}{
		{181, 2211, ""},
		{63, 2337, "the bars of the system leave 118 to 2274"},
		{181, 2337, "the bars of the system leave 118 to 2274"},
	} {
		m := insetsMachine(c.top, c.bottom)
		d := &fakeDevice{machine: m, window: windowReport}
		s := d.session()
		var output strings.Builder
		s.log = &output
		err := s.dialogKeepsClearOfTheBars(config{shots: t.TempDir()})
		switch {
		case c.want == "" && (err != nil || m.now != "overview"):
			t.Errorf("%d to %d: %v, on %q\n%s", c.top, c.bottom, err, m.now, output.String())
		case c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)):
			t.Errorf("%d to %d: %v", c.top, c.bottom, err)
		}
	}
}

// On a slow emulator a key back after the chooser once went to the keyboard that was going away, and a tap may be lost
// too: the way back still ends on the overview.
func TestTheWayBackFromTheChooserEndsOnTheOverview(t *testing.T) {
	for _, c := range []struct {
		name                      string
		takenBacks, lostOnClosing int
		presses                   int
	}{
		{"nothing is lost", 0, 0, 2},
		{"a key back is taken", 1, 0, 3},
		{"two keys back are taken", 2, 0, 4},
		{"the tap on Close is lost", 0, 1, 3},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := insetsMachine(181, 2211)
			m.takenBacks, m.lost = c.takenBacks, map[string]int{closeTap(2211): c.lostOnClosing}
			d := &fakeDevice{machine: m, window: windowReport}
			s := d.session()
			var output strings.Builder
			s.log = &output
			if err := s.dialogKeepsClearOfTheBars(config{shots: t.TempDir()}); err != nil || m.now != "overview" {
				t.Fatalf("%v, on %q\n%s", err, m.now, output.String())
			}
			if len(m.backs) != c.presses {
				t.Errorf("the key back was pressed %d times, want %d: on %v", len(m.backs), c.presses, m.backs)
			}
		})
	}
}
