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

// A crowded map (scene.Map.Crowded), such as with every plugin of vfox, has no
// band of versions: each plugin stands with the version that it shows
// (scene.Map.Merged) in rows at the back, in as many columns as the window has
// room for, and the projects and the global versions in rows at the front. The map
// grows taller with its rows, up to a height, and its rivers rest narrow and
// pale until what they join is pointed at.

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/scene"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// The measures of a crowded map in dp, before the text of the interface scales
// them: how far apart its rows of plugins and of projects stand, the room between
// the two bands, and the land before the front row and behind the back one.
const (
	crowdRow        = 72
	crowdProjectRow = 54
	crowdBand       = 82
	crowdFront      = 42
	crowdBack       = 30
	// crowdSize is the side of the shape of a plugin of a crowded map, and
	// crowdRise how far over the ground it stands.
	crowdSize = 26
	crowdRise = 0.28
	// crowdEdge is the room in dp at each side of the picture for half of a name
	// or a pill.
	crowdEdge = 48
	// crowdStep is how far apart in dp the middles of two plugins beside one
	// another stand at the least, for the pill of one not to meet the other's,
	// and crowdWhole how many characters of the versions that their pills say
	// the columns leave room for, such as those of 10.0.100 +2.
	crowdStep  = 64
	crowdWhole = 11
	// crowdTallest is the height in dp that a crowded map grows to at the most,
	// beyond which its rows come closer.
	crowdTallest = 1200
)

// arrangement is where the nodes of a crowded map stand.
type arrangement struct {
	// feet are where the nodes stand on the ground, and rows the row of each,
	// from 0 at the back.
	feet map[string]ground
	rows map[string]int
	// halfD is half the depth of the land, back where its row farthest back
	// stands, and bands the middle of the projects and of the plugins.
	halfD, back float64
	bands       map[scene.Layer]float64
	// height is the height of the picture in dp.
	height float32
}

// arrange places the nodes of a crowded map in a picture width dp wide, of a
// narrow window or a wide one, with text scaled by text.
func arrange(m scene.Map, width float32, narrow bool, text float32) *arrangement {
	columns, projectColumns, half, pitch := 7, 6, landHalfW, atlasPitch
	least, lowest := 2.0, float32(380)
	switch {
	case narrow:
		columns, projectColumns, half, pitch = 4, 3, landNarrowW, atlasPitch+narrowPitch
		least, lowest = 2.4, 320
	case width < 760:
		columns, projectColumns = 5, 4
	}
	// scale is the size of a unit of the world, with the land as wide as the
	// picture (see atlas.view), and unit the units of the ground that a height of
	// dp on the screen takes. across is how far to each side the middles of the
	// nodes stand, so that the pills and names of those at the ends are whole.
	scale := max(float64(width-16)/(2*half), 1)
	across := max(min(half*0.84, (float64(width)/2-float64(crowdEdge*text))/scale), 0.5)
	// Fewer plugins stand in a row where the pills of those beside one another
	// would meet, as on a narrow phone with large text, or would cut the versions
	// that they say short.
	step := float32(crowdStep)
	for _, n := range m.Nodes {
		if n.Layer == scene.LayerPlugins {
			runes := min(utf8.RuneCountInString(toolVersion(n, atlasLabelRunes)), crowdWhole)
			step = max(step, float32(runes)*atlasRuneWidth+pillPadding+nameGap)
		}
	}
	for columns > 3 && 2*across*scale/(float64(columns)-0.5) < float64(step*text) {
		columns--
	}
	sine, cosine := math.Sin(pitch), math.Cos(pitch)
	unit := func(dp float32) float64 { return float64(dp*text) / (sine * scale) }
	var plugins, tops []scene.Node
	for _, n := range m.Nodes {
		if n.Layer == scene.LayerPlugins {
			plugins = append(plugins, n)
		} else {
			tops = append(tops, n)
		}
	}
	// The rows of a band hold as many nodes each as there are columns, or one
	// fewer in the last.
	grid := func(count, columns int) (rows, per int) {
		if count == 0 {
			return 0, 0
		}
		rows = (count + columns - 1) / columns
		return rows, (count + rows - 1) / rows
	}
	pluginRows, perPlugin := grid(len(plugins), columns)
	topRows, perTop := grid(len(tops), projectColumns)
	a := &arrangement{feet: map[string]ground{}, rows: map[string]int{}, bands: map[scene.Layer]float64{}}
	frontRows := float64(max(topRows-1, 0)) * unit(crowdProjectRow)
	back := frontRows + unit(crowdBand) + float64(max(pluginRows-1, 0))*unit(crowdRow)
	top, bottom := back+unit(crowdBack), -unit(crowdFront)
	middle := (top + bottom) / 2
	a.halfD = max((top-bottom)/2/0.96, least)
	a.back = back - middle
	// place stands the nodes of a band in rows, from the one at the z farthest
	// back, every other row half a column to the side, as the stones of a path.
	place := func(nodes []scene.Node, rows, per, first int, z func(row int) float64) {
		if rows == 0 {
			return
		}
		step := 0.0
		if per > 1 {
			step = 2 * across / (float64(per) - 1)
			if rows > 1 {
				step = 2 * across / (float64(per) - 0.5)
			}
		}
		for i, n := range nodes {
			row := i / per
			count := min(len(nodes)-row*per, per)
			x := (float64(i%per) - float64(count-1)/2) * step
			if rows > 1 {
				x += step / 4 * float64(2*(row%2)-1)
			}
			wander := float64(int(kit.StableHash(n.ID)%9)-4) / 100
			a.feet[n.ID] = ground{x, z(row) - middle + wander}
			a.rows[n.ID] = first + row
		}
	}
	place(plugins, pluginRows, perPlugin, 0, func(row int) float64 { return back - float64(row)*unit(crowdRow) })
	place(tops, topRows, perTop, pluginRows, func(row int) float64 { return frontRows - float64(row)*unit(crowdProjectRow) })
	if pluginRows > 0 {
		a.bands[scene.LayerPlugins] = back - float64(pluginRows-1)*unit(crowdRow)/2 - middle
	}
	if topRows > 0 {
		a.bands[scene.LayerProjects] = frontRows/2 - middle
	}
	// The height at which the land, as wide as the picture, is whole (see
	// atlas.view): its corners, and the shapes of the row at the back.
	edge := 0.96 * a.halfD * sine
	rise := 0.55*cosine + (a.back+0.2)*sine
	a.height = min(max(float32((max(edge, rise)+edge)*scale)+2*atlasMargin, lowest), crowdTallest*text)
	return a
}

// halfDepth is half the depth of the land of the map.
func (a *atlas) halfDepth() float64 {
	if a.crowd != nil {
		return a.crowd.halfD
	}
	return landHalfD
}

// rise is how far over the ground a node stands.
func (a *atlas) rise(n scene.Node) float64 {
	if a.crowd != nil && n.Kind == scene.KindPlugin {
		return crowdRise
	}
	return nodeRise[n.Kind]
}

// walk moves the node of the keyboard through a crowded map: left and right
// through the nodes of its band row by row, from the back, and up and down to the
// nearest node of the row behind and before.
func (a *atlas) walk(left, right, up, down bool, current scene.Node, memory *atlasState) {
	rows := a.crowd.rows
	if left || right {
		band := slices.DeleteFunc(slices.Clone(a.spec.Map.Nodes), func(n scene.Node) bool { return n.Layer != current.Layer })
		slices.SortStableFunc(band, func(x, y scene.Node) int {
			return cmp.Or(cmp.Compare(rows[x.ID], rows[y.ID]), cmp.Compare(a.crowd.feet[x.ID].x, a.crowd.feet[y.ID].x))
		})
		i := slices.IndexFunc(band, func(n scene.Node) bool { return n.ID == current.ID })
		if left && i > 0 {
			memory.selected = band[i-1].ID
		} else if right && i < len(band)-1 {
			memory.selected = band[i+1].ID
		}
		return
	}
	row := rows[current.ID]
	switch {
	case up:
		row--
	case down:
		row++
	}
	best, distance := "", math.Inf(1)
	for _, n := range a.spec.Map.Nodes {
		if rows[n.ID] != row {
			continue
		}
		if away := math.Abs(a.crowd.feet[n.ID].x - a.crowd.feet[current.ID].x); away < distance {
			best, distance = n.ID, away
		}
	}
	if best != "" {
		memory.selected = best
	}
}

// toolVersion is what the pill of a plugin of a crowded map says: the version that
// it shows, cut so that with the count of the others it has runes characters, or,
// for the one that is pointed at (math.MaxInt), up to three of its versions.
func toolVersion(n scene.Node, runes int) string {
	if len(n.InUse) == 0 {
		return ""
	}
	if runes == math.MaxInt {
		var shown []string
		for _, use := range n.InUse[:min(len(n.InUse), 3)] {
			text := use.Version
			if use.State == scene.StateMissing {
				text += " ✕"
			}
			shown = append(shown, text)
		}
		text := strings.Join(shown, " · ")
		if more := len(n.InUse) - len(shown); more > 0 {
			text += " +" + strconv.Itoa(more)
		}
		return text
	}
	suffix := ""
	if len(n.InUse) > 1 {
		suffix = " +" + strconv.Itoa(len(n.InUse)-1)
	}
	return shorten(n.InUse[0].Version, max(runes-utf8.RuneCountInString(suffix), 5)) + suffix
}

// tool draws a plugin of a crowded map: its shape, with its name under it, and
// under that the pill of the version that it shows.
func (a *atlas) tool(p *ui.Painter, cs *kit.Palette, n scene.Node, at point, runes int, g growth) {
	size := float32(crowdSize)
	background, foreground := kit.AvatarColors(cs, n.Sdk)
	if n.State == scene.StateMissing && len(n.InUse) == 0 {
		background, foreground = cs.ErrorContainer, cs.OnErrorContainer
	}
	// No shape or pill of a crowded map has a shadow, which would be a mask of its
	// own (see onGrid).
	scaled(p, at, g.k, func() { shapeAt(p, kit.DecorativeShape(n.Sdk).Cubics, at.x, at.y, size, 0, g.tint(background)) })
	if g.words != nil {
		initial(p, n.Sdk, at, size, g.words(foreground))
	}
	if a.ring == n.ID {
		scaled(p, at, g.k, func() { p.Stroke(square(at, size*1.5), cs.Secondary, size*0.5, 3) })
	}
	if g.words != nil {
		name := g.from(at, a.nameAt(at))
		caption(p, cs, shorten(n.Label, runes), name.x, name.y, atlasCaption*a.text, g.words)
	}
	if text := toolVersion(n, runes); text != "" {
		a.pill(p, cs, n.State, text, g.from(at, a.pillAt(at)), atlasCaption*a.text, g)
	}
}

// onGrid is at moved to the same place within a pixel as every other node of a
// crowded map, so that each of its shapes and icons is one mask of the glyph
// atlas, wherever and however often it stands: the toolkit keeps a mask for each
// quarter of a pixel that a shape stands at, and at three tenths the edges of the
// shapes are not near enough to the border of a pixel or of a quarter for a
// rounding to make two masks of one.
func onGrid(p *ui.Painter, at point) point {
	s := float64(p.Scale())
	snap := func(v float32) float32 { return float32((math.Floor(float64(v)*s) + 0.3) / s) }
	return point{snap(at.x), snap(at.y)}
}

// nameAt is where the name of a plugin of a crowded map at a place is, and pillAt
// where the pill of its version is, which starts where the line of the name ends,
// so that no letter of the name is hidden.
func (a *atlas) nameAt(at point) point { return point{at.x, at.y + crowdSize*0.5 + 9*a.text} }

func (a *atlas) pillAt(at point) point { return point{at.x, a.nameAt(at).y + 20*a.text} }
