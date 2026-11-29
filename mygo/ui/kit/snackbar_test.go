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

package kit

import (
	"testing"
	"time"
)

// A snack bar stays above what the window shows at its bottom, as high as the window
// says, and above the navigation bar of a narrow window in any case.
func TestASnackbarStaysAboveWhatIsAtTheBottomOfTheWindow(t *testing.T) {
	h := newTested(t, 400, 600, func(c Ctx) {
		Column(c).Fill().Children(func() {})
		c.Env.LayoutSnackbars(c)
	})
	bottomOf := func() float32 {
		t.Helper()
		h.env.ShowSnackbar(Snack{Text: "Saved", Persist: true})
		h.tester.Frame()
		h.tester.Advance(time.Second)
		box, ok := h.tester.Find("Saved")
		if !ok {
			t.Fatalf("no snack bar; there is %q", h.tester.Texts())
		}
		return 600 - (box.Y + box.H)
	}
	h.env.Compact = true
	plain := bottomOf()
	h.env.SnackbarRoom = 200
	if above := bottomOf(); above < 208 {
		t.Errorf("the snack bar is %v dp above the bottom, want more than the room of 200", above)
	}
	h.env.SnackbarRoom = 20
	if above := bottomOf(); above != plain {
		t.Errorf("a room lower than the navigation bar moves the snack bar from %v to %v", plain, above)
	}
}
