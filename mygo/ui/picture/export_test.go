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

	"github.com/version-fox/vfox-plus/mygo/core/scene"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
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

// Banks draws the banks of a river of the map that runs straight from (x0, y) to
// (x1, y), half wide, from the part from of it to the part to, in dashes.
func Banks(p *ui.Painter, x0, x1, y, half, from, to, start, on, off, w float32, col ui.Color) {
	var r water
	for i := range riverSteps + 1 {
		r.at[i] = point{x0 + (x1-x0)*float32(i)/riverSteps, y}
		r.normal[i] = point{0, 1}
		r.half[i] = half
	}
	r.length = x1 - x0
	r.banks(p, from, to, start, on, off, w, col)
}

// NodeAt is the node of the map that (x, y) of an element of w by h dp is on, as
// the map is first shown.
func NodeAt(s AtlasSpec, x, y, w, h float32) string {
	narrow := w < narrowPicture
	crowd := s.crowd(narrow, w, 1)
	a := &atlas{spec: s, pitch: atlasPitch, narrow: narrow, text: 1, crowd: crowd}
	return a.nodeAt(x, y, ui.Rect{W: w, H: h})
}

// ToolText draws the pill of a plugin of a crowded map with its text scaled by
// scale, and returns where the line of its name ends, where the pill starts and
// ends, and where the shape of the plugin of the row before it starts, all under
// the plugin.
func ToolText(p *ui.Painter, cs *kit.Palette, scale float32) (name, top, bottom, next float32) {
	a := &atlas{text: scale, crowd: &arrangement{}}
	at := point{100, 100}
	_, h := p.MeasureText(0, ui.Span{Text: "gjpqy", Font: kit.UIFamilies, Size: atlasCaption * scale, Weight: 600})
	box := a.pill(p, cs, scene.StateReady, "1.2.3", a.pillAt(at), atlasCaption*scale, func(c ui.Color) ui.Color { return c })
	return a.nameAt(at).y + h/2 - at.y, box.Y - at.y, box.Y + box.H - at.y, crowdRow*scale - crowdSize/2
}
