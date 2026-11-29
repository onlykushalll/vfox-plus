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
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
)

// A primary split button is filled with the primary colour, and the other one
// with the secondary container.
func TestAFilledSplitButtonIsFilledWithThePrimaryColour(t *testing.T) {
	h := newTested(t, 400, 200, func(c Ctx) {
		Column(c).Padding(16).Gap(16).Children(func() {
			SplitButton(c, SplitButtonSpec{ID: "main", Label: "Add version", Filled: true, MenuTooltip: "More"}).AlignSelf(ui.Start)
			SplitButton(c, SplitButtonSpec{ID: "other", Label: "Install", MenuTooltip: "Other"}).AlignSelf(ui.Start)
		})
	})
	h.tester.Advance(0)
	img := h.tester.Image()
	for label, want := range map[string]ui.Color{
		"Add version": h.env.Theme.Colors.Primary,
		"Install":     h.env.Theme.Colors.SecondaryContainer,
	} {
		box, ok := h.tester.Find(label)
		if !ok {
			t.Fatalf("no button %q; there is %q", label, h.tester.Texts())
		}
		// The box is the button's: left of its icon, in its padding.
		got := img.RGBAAt(int(box.X)+8, int(box.Y+box.H/2))
		if got != (color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}) {
			t.Errorf("the button %q is %v, want %v", label, got, want)
		}
	}
}
