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

package picture

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// Maskless has the pictures drawn without large masks, as on a phone or a GPU,
// until the test ends.
func Maskless(t testing.TB) {
	saved := maskless
	maskless = func(*ui.Painter) bool { return true }
	t.Cleanup(func() { maskless = saved })
}

// Segment draws a straight line of width w from (x0, y0) to (x1, y1).
func Segment(p *ui.Painter, x0, y0, x1, y1, w float32, col ui.Color) {
	segment(p, point{x0, y0}, point{x1, y1}, w, col)
}

// Marching draws the curve of the four points, each x and y, in moving dashes.
func Marching(p *ui.Painter, curve [4][2]float32, start, on, off, w float32, col ui.Color) {
	var at [4]point
	for i, c := range curve {
		at[i] = point{c[0], c[1]}
	}
	marching(p, at, start, on, off, w, col)
}

// NodeAt is the node of the map that (x, y) of an element of w by h dp is on, as
// the map is first shown.
func NodeAt(s AtlasSpec, x, y, w, h float32) string {
	a := &atlas{spec: s, pitch: atlasPitch, text: 1}
	return a.nodeAt(x, y, ui.Rect{W: w, H: h})
}
