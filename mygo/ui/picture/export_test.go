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
	"fmt"
	"testing"
	"unicode/utf8"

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
	_, h := p.MeasureText(0, ui.Span{Text: "gjpqy", Font: kit.UIFamilies, Size: atlasCaption * scale, Weight: captionWeight})
	same := func(c ui.Color) ui.Color { return c }
	box := a.pill(p, cs, scene.StateReady, "1.2.3", a.pillAt(at), atlasCaption*scale, growth{tint: same, words: same, pill: same, k: 1, wide: 1})
	return a.nameAt(at).y + h/2 - at.y, box.Y - at.y, box.Y + box.H - at.y, crowdRow*scale - crowdSize/2
}

// CutVersions lists the plugins of the crowded map of s whose pills, as it is
// first shown in an element w dp wide of a narrow window or not, cut the versions
// that they say short, although they are as short as those that its columns leave
// room for.
func CutVersions(s AtlasSpec, narrow bool, w float32) []string {
	crowd := s.crowd(narrow, w, 1)
	a := &atlas{spec: s, pitch: atlasPitch, narrow: narrow, text: 1, crowd: crowd}
	runes := a.labelRunes(a.view(ui.Rect{W: w, H: crowd.height}))
	var cut []string
	for _, n := range a.spec.Map.Nodes {
		whole := toolVersion(n, atlasLabelRunes)
		if said := toolVersion(n, runes[n.ID]); n.Kind == scene.KindPlugin && utf8.RuneCountInString(whole) <= crowdWhole && said != whole {
			cut = append(cut, n.ID+": "+said+", not "+whole)
		}
	}
	return cut
}

// Collisions lists the shapes, names and pills of the nodes of the crowded map of
// s that meet those of another node or leave the picture, as the map is first
// shown in an element w dp wide, of a narrow window or not, with its text scaled
// by scale.
func Collisions(p *ui.Painter, s AtlasSpec, narrow bool, w, scale float32) []string {
	crowd := s.crowd(narrow, w, scale)
	a := &atlas{spec: s, pitch: atlasPitch, narrow: narrow, text: scale, crowd: crowd}
	cam := a.view(ui.Rect{W: w, H: crowd.height})
	runes := a.labelRunes(cam)
	type part struct {
		id, what string
		box      ui.Rect
	}
	var parts []part
	measure := func(text string, weight int) (float32, float32) {
		return p.MeasureText(0, ui.Span{Text: text, Font: kit.UIFamilies, Size: atlasCaption * scale, Weight: weight})
	}
	for _, n := range a.spec.Map.Nodes {
		at := a.place(cam, n)
		if n.Kind != scene.KindPlugin {
			w, h := measure(shorten(a.name(n), runes[n.ID]), captionWeight)
			parts = append(parts, part{n.ID, "shape", square(at, nodeSize)},
				part{n.ID, "name", captionBox(w, h, at.x, at.y+nodeSize*0.62+8*scale)})
			continue
		}
		parts = append(parts, part{n.ID, "shape", square(at, crowdSize)})
		name := a.nameAt(at)
		nw, nh := measure(shorten(n.Label, runes[n.ID]), captionWeight)
		parts = append(parts, part{n.ID, "name", captionBox(nw, nh, name.x, name.y)})
		if text := toolVersion(n, runes[n.ID]); text != "" {
			pw, ph := measure(text, pillWeight)
			parts = append(parts, part{n.ID, "pill", a.pillBox(pw, ph, a.pillAt(at))})
		}
	}
	// A dp over the edge of another is not seen.
	meet := func(x, y ui.Rect) bool {
		return min(x.X+x.W, y.X+y.W)-max(x.X, y.X) > 1 && min(x.Y+x.H, y.Y+y.H)-max(x.Y, y.Y) > 1
	}
	var found []string
	for i, x := range parts {
		if x.box.X < -1 || x.box.X+x.box.W > w+1 || x.box.Y < -1 || x.box.Y+x.box.H > crowd.height+1 {
			found = append(found, fmt.Sprintf("the %s of %s leaves the picture: %v", x.what, x.id, x.box))
		}
		for _, y := range parts[i+1:] {
			if x.id != y.id && meet(x.box, y.box) {
				found = append(found, fmt.Sprintf("the %s of %s meets the %s of %s", x.what, x.id, y.what, y.id))
			}
		}
	}
	return found
}
