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

// Package picture draws the pictures of the overview with the painter of the
// toolkit: the conveyor of the installations and the map of an environment, soft
// solids and shapes of Material 3 Expressive in a view that can be turned
// (docs/en/dev/design-system.md#pictures).
package picture

import (
	"cmp"
	"math"
	"runtime"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/shapes"
)

// point is a point of the window, in dp.
type point struct{ x, y float32 }

// camera looks at a world whose y points up and whose z points away, turned by
// yaw around the vertical and seen from above by pitch, without perspective: a
// unit of the world is scale dp, and its origin is at (cx, cy) of the window.
type camera struct {
	scale      float32
	cx, cy     float32
	sinY, cosY float64
	sinP, cosP float64
}

func newCamera(yaw, pitch float64, scale float32) camera {
	c := camera{scale: scale}
	c.sinY, c.cosY = math.Sincos(yaw)
	c.sinP, c.cosP = math.Sincos(pitch)
	return c
}

// raw is the point of the view of (x, y, z), in units, with its depth: the
// farther, the greater.
func (c camera) raw(x, y, z float64) (float64, float64, float64) {
	x1 := x*c.cosY + z*c.sinY
	z1 := -x*c.sinY + z*c.cosY
	return x1, -(y*c.cosP + z1*c.sinP), z1*c.cosP - y*c.sinP
}

// at is the point of the window of (x, y, z) of the world.
func (c camera) at(x, y, z float64) point {
	u, v, _ := c.raw(x, y, z)
	return point{c.cx + float32(u)*c.scale, c.cy + float32(v)*c.scale}
}

func (c camera) depth(x, y, z float64) float64 {
	_, _, d := c.raw(x, y, z)
	return d
}

// sees reports whether a face with the normal (nx, ny, nz) is turned to the
// viewer.
func (c camera) sees(nx, ny, nz float64) bool {
	z1 := -nx*c.sinY + nz*c.cosY
	return z1*c.cosP-ny*c.sinP < -1e-4
}

// mix is the colour between a and b, with t from 0 (a) to 1 (b).
func mix(a, b ui.Color, t float32) ui.Color {
	t = min(max(t, 0), 1)
	lerp := func(x, y uint8) uint8 { return uint8(float32(x) + (float32(y)-float32(x))*t + 0.5) }
	return ui.Color{R: lerp(a.R, b.R), G: lerp(a.G, b.G), B: lerp(a.B, b.B), A: lerp(a.A, b.A)}
}

var (
	black = ui.Color{A: 255}
	white = ui.Color{R: 255, G: 255, B: 255, A: 255}
)

// shade darkens a colour by k, and lightens it by -k.
func shade(c ui.Color, k float32) ui.Color {
	if k > 0 {
		return mix(c, ui.Color{A: c.A}, k)
	}
	return mix(c, ui.Color{R: 255, G: 255, B: 255, A: c.A}, -k)
}

// roundedPolygon is the path of the polygon of pts with its corners rounded by
// r dp.
func roundedPolygon(pts []point, r float32) *ui.Path {
	var path ui.Path
	n := len(pts)
	for i := range n {
		a, b, c := pts[(i+n-1)%n], pts[i], pts[(i+1)%n]
		l1 := float32(math.Hypot(float64(a.x-b.x), float64(a.y-b.y)))
		l2 := float32(math.Hypot(float64(c.x-b.x), float64(c.y-b.y)))
		t1, t2 := min(r/max(l1, 0.01), 0.45), min(r/max(l2, 0.01), 0.45)
		p1 := point{b.x + (a.x-b.x)*t1, b.y + (a.y-b.y)*t1}
		p2 := point{b.x + (c.x-b.x)*t2, b.y + (c.y-b.y)*t2}
		if i == 0 {
			path.MoveTo(p1.x, p1.y)
		} else {
			path.LineTo(p1.x, p1.y)
		}
		path.QuadTo(b.x, b.y, p2.x, p2.y)
	}
	path.Close()
	return &path
}

// A path takes a mask of the whole box around it in the glyph atlas of the
// toolkit, which grows with the masks and keeps what it grew to: the faces of the
// conveyor grew it to 4096 × 4096 on a phone, 16 MB of the application and as much
// of the textures of the GPU. On phones and on a GPU the large things of the
// pictures are therefore rectangles that are turned and sheared into place, and
// bars, which take no mask. On the processor of a computer, which draws the mask
// of a path that stays once and a turned rectangle in every frame, they are paths
// (docs/en/dev/memory.md#motion-and-memory).

// phone reports whether the application runs on a phone, whose renderer keeps the
// glyph atlas as a texture even where it draws on the processor, as an emulator
// does.
const phone = runtime.GOOS == "android" || runtime.GOOS == "ios"

// maskless reports whether a frame draws the large things of the pictures without
// masks.
var maskless = func(p *ui.Painter) bool { return phone || p.Accelerated() }

// fillPolygon fills the polygon of pts with a path, its corners rounded by r dp.
func fillPolygon(p *ui.Painter, col ui.Color, r float32, pts ...point) {
	if col.A == 0 || len(pts) < 3 {
		return
	}
	p.FillPath(roundedPolygon(pts, r), col)
}

// affine is the transform that takes (1, 0) to u, (0, 1) to v and the origin to
// o: a scale, then a shear, then a turn. There is none where u and v are on one
// line.
func affine(o point, ux, uy, vx, vy float64) (ui.Transform, bool) {
	sx := math.Hypot(ux, uy)
	if sx < 1e-6 {
		return ui.Transform{}, false
	}
	theta := math.Atan2(uy, ux)
	sin, cos := math.Sincos(theta)
	k := cos*vx + sin*vy
	sy := -sin*vx + cos*vy
	if math.Abs(sy) < 1e-6 {
		return ui.Transform{}, false
	}
	return ui.Scaling(float32(sx), float32(sy)).
		Then(ui.Skewing(float32(math.Atan(k/sy)*180/math.Pi), 0)).
		Then(ui.Rotation(float32(theta * 180 / math.Pi))).
		Then(ui.Translation(o.x, o.y)), true
}

// parallelogram fills the parallelogram that has a corner at o and the sides u and
// v from there, its corners rounded by r dp.
func parallelogram(p *ui.Painter, o, u, v point, r float32, col ui.Color) {
	w, h := float32(math.Hypot(float64(u.x), float64(u.y))), float32(math.Hypot(float64(v.x), float64(v.y)))
	if col.A == 0 || w < 0.01 || h < 0.01 {
		return
	}
	turn, ok := affine(o, float64(u.x/w), float64(u.y/w), float64(v.x/h), float64(v.y/h))
	if !ok {
		return
	}
	p.Transform(turn, 0, 0, func() {
		p.Fill(ui.Rect{W: w, H: h}, col, min(r, w/2, h/2))
	})
}

// fillFace fills the face of a solid whose corners are a, b, c and d in turn, its
// corners rounded by r dp: a parallelogram, as every face of a box is in this view,
// whose corner c follows from the others.
func fillFace(p *ui.Painter, col ui.Color, r float32, a, b, d point) {
	if maskless(p) {
		parallelogram(p, a, point{b.x - a.x, b.y - a.y}, point{d.x - a.x, d.y - a.y}, r, col)
		return
	}
	fillPolygon(p, col, r, a, b, point{b.x + d.x - a.x, b.y + d.y - a.y}, d)
}

// outline fills the outline of a box in an opaque colour, its corners rounded by r
// dp: the box is seen as the sum of its middle and half of each of its sides,
// either way, which is a hexagon of three parallelograms, or one where a side is
// seen end on. The parallelograms of the hexagon drawn inwards by the radius, and
// bars of its width along that edge, fill the rounded outline.
func outline(p *ui.Painter, middle point, sides [3]point, r float32, col ui.Color) {
	type side struct {
		v     point
		angle float64
		len   float64
	}
	var kept []side
	for _, v := range sides {
		// Each side is taken the way that goes down, or to the right where it is
		// level.
		if v.y < 0 || v.y == 0 && v.x < 0 {
			v = point{-v.x, -v.y}
		}
		if length := math.Hypot(float64(v.x), float64(v.y)); length > 0.01 {
			kept = append(kept, side{v, math.Atan2(float64(v.y), float64(v.x)), length})
		}
	}
	n := len(kept)
	if n < 2 {
		return
	}
	slices.SortFunc(kept, func(a, b side) int { return cmp.Compare(a.angle, b.angle) })
	// turn[i] is how far the edge of the outline turns after side i.
	turn := make([]float64, n)
	for i := range n - 1 {
		turn[i] = kept[i+1].angle - kept[i].angle
	}
	turn[n-1] = math.Pi - (kept[n-1].angle - kept[0].angle)
	// Drawn inwards by the radius, a side loses what the corners at its ends take
	// of it, and the radius is at most what leaves each side some length.
	radius := float64(r)
	cut := make([]float64, n)
	for i := range n {
		cut[i] = math.Tan(turn[(i+n-1)%n]/2) + math.Tan(turn[i]/2)
		if cut[i] > 0 {
			radius = min(radius, 0.9*kept[i].len/cut[i])
		}
	}
	corner := middle
	inner := make([]point, n)
	for i, s := range kept {
		k := float32(1 - radius*cut[i]/s.len)
		inner[i] = point{s.v.x * k, s.v.y * k}
		corner = point{corner.x - inner[i].x/2, corner.y - inner[i].y/2}
	}
	add := func(a, b point) point { return point{a.x + b.x, a.y + b.y} }
	if n == 2 {
		parallelogram(p, corner, inner[0], inner[1], 0, col)
	} else {
		second := add(corner, inner[1])
		parallelogram(p, corner, inner[0], inner[1], 0, col)
		parallelogram(p, second, inner[0], inner[2], 0, col)
		parallelogram(p, corner, inner[1], inner[2], 0, col)
		// The seams between them, which the soft edges of each would show.
		for _, end := range []point{corner, add(second, inner[0]), add(second, inner[2])} {
			bar(p, second, end, 1.5, col)
		}
	}
	if width := float32(2 * radius); width >= 0.5 {
		at := corner
		for _, sign := range []float32{1, -1} {
			for _, v := range inner {
				next := point{at.x + sign*v.x, at.y + sign*v.y}
				bar(p, at, next, width, col)
				at = next
			}
		}
	}
}

// segment draws a straight line of width w from a to b, with round ends. The
// Line of the painter draws only upright and level lines, and a path would take
// a mask of the glyph atlas at each place a moving line passes, so the line is a
// bar that is turned into place.
func segment(p *ui.Painter, a, b point, w float32, col ui.Color) {
	if col.A == 0 || a == b {
		return
	}
	bar(p, a, b, w, col)
}

// bar draws the bar of segment, whatever its colour and its length are.
func bar(p *ui.Painter, a, b point, w float32, col ui.Color) {
	dx, dy := float64(b.x-a.x), float64(b.y-a.y)
	length := float32(math.Hypot(dx, dy))
	turn := ui.Rotation(float32(math.Atan2(dy, dx) * 180 / math.Pi)).Then(ui.Translation(a.x, a.y))
	p.Transform(turn, 0, 0, func() {
		p.Fill(ui.Rect{X: -w / 2, Y: -w / 2, W: length + w, H: w}, col, w/2)
	})
}

// curveSteps is how many straight pieces stand for a curve when dashes are laid along it.
const curveSteps = 48

// curvePoint is the point at t, from 0 to 1, of the cubic Bezier curve from curve[0] to curve[3], whose handles are
// curve[1] and curve[2].
func curvePoint(curve [4]point, t float32) point {
	u := 1 - t
	a, b, c, d := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
	return point{
		a*curve[0].x + b*curve[1].x + c*curve[2].x + d*curve[3].x,
		a*curve[0].y + b*curve[1].y + c*curve[2].y + d*curve[3].y,
	}
}

// strand draws the cubic Bezier curve of curve in a line of width w of an opaque colour, whose bars show no seams
// where their round ends meet: a bar for each 6 dp of the way from end to end, between 8 and curveSteps.
func strand(p *ui.Painter, curve [4]point, w float32, col ui.Color) {
	chord := math.Hypot(float64(curve[3].x-curve[0].x), float64(curve[3].y-curve[0].y))
	steps := min(max(int(chord/6), 8), curveSteps)
	last := curve[0]
	for i := 1; i <= steps; i++ {
		next := curvePoint(curve, float32(i)/float32(steps))
		bar(p, last, next, w, col)
		last = next
	}
}

// marching draws the cubic Bezier curve from curve[0] to curve[3], whose handles are curve[1] and curve[2], in dashes of
// on dp with gaps of off dp, of width w with round ends, the first start dp along it, as a path with a dash offset
// would. The dashes of the link of an installation move, and as a path they would be a new mask of the glyph atlas at
// every frame: at 2x such masks fill the atlas, and every frame is drawn anew. Each dash is a bar from one end of its
// stretch of the curve to the other, as straight as the curve is over so short a way. A curve has as many bars wherever
// its dashes are, those that are off it unseen: the renderer draws only what differs from the frame before where both
// have as many operations.
func marching(p *ui.Painter, curve [4]point, start, on, off, w float32, col ui.Color) {
	var at [curveSteps + 1]point
	var along [curveSteps + 1]float32
	last, length := curve[0], float32(0)
	for i := range at {
		at[i] = curvePoint(curve, float32(i)/curveSteps)
		length += float32(math.Hypot(float64(at[i].x-last.x), float64(at[i].y-last.y)))
		last, along[i] = at[i], length
	}
	// pointAt is the point s along the curve.
	pointAt := func(s float32) point {
		i, _ := slices.BinarySearch(along[:], s)
		i = min(max(i, 1), curveSteps)
		f := min(max((s-along[i-1])/max(along[i]-along[i-1], 1e-6), 0), 1)
		return point{at[i-1].x + (at[i].x-at[i-1].x)*f, at[i-1].y + (at[i].y-at[i-1].y)*f}
	}
	period := on + off
	// The dash that is coming in at the start of the curve is drawn as far as it is on it.
	first := float32(math.Mod(float64(start), float64(period)))
	if first > 0 {
		first -= period
	}
	for k := range int(length/period) + 2 {
		s := first + float32(k)*period
		if from, to := max(s, 0), min(s+on, length); to > from {
			bar(p, pointAt(from), pointAt(to), w, col)
		} else {
			bar(p, curve[0], curve[0], w, ui.Color{})
		}
	}
}

// hull is the convex hull of pts, which is the outline of a solid.
func hull(pts []point) []point {
	sorted := slices.Clone(pts)
	slices.SortFunc(sorted, func(a, b point) int { return cmp.Or(cmp.Compare(a.x, b.x), cmp.Compare(a.y, b.y)) })
	cross := func(o, a, b point) float32 { return (a.x-o.x)*(b.y-o.y) - (a.y-o.y)*(b.x-o.x) }
	half := func(list []point) []point {
		var h []point
		for _, q := range list {
			for len(h) > 1 && cross(h[len(h)-2], h[len(h)-1], q) <= 0 {
				h = h[:len(h)-1]
			}
			h = append(h, q)
		}
		return h[:len(h)-1]
	}
	lower := half(sorted)
	slices.Reverse(sorted)
	return append(lower, half(sorted)...)
}

// solid is a box of the world: its centre on the ground (x, z), its bottom y,
// its width, height and depth.
type solid struct {
	x, y, z, w, h, d float64
	colour           ui.Color
	// radius rounds the corners, in dp at a scale of 60.
	radius float32
	// lean shears the top along x, as what starts and stops leans.
	lean float64
	// open leaves the top out.
	open bool
}

// draw draws the box softly: its outline, and then the faces that the viewer
// sees, each in a shade of its colour.
func (c camera) draw(p *ui.Painter, s solid) {
	xs := [2]float64{s.x - s.w/2, s.x + s.w/2}
	ys := [2]float64{s.y, s.y + s.h}
	zs := [2]float64{s.z - s.d/2, s.z + s.d/2}
	q := func(i, j, k int) point {
		lean := 0.0
		if j == 1 {
			lean = s.lean
		}
		return c.at(xs[i]+lean, ys[j], zs[k])
	}
	all := make([]point, 0, 8)
	for i := range 2 {
		for j := range 2 {
			for k := range 2 {
				all = append(all, q(i, j, k))
			}
		}
	}
	radius := s.radius * c.scale / 60
	// The outline of a solid that fades is a path without masks too, as bars
	// would show twice where they meet.
	if under := shade(s.colour, 0.2); under.A == 255 && maskless(p) {
		middle := c.at(s.x+s.lean/2, s.y+s.h/2, s.z)
		side := func(x, y, z float64) point {
			end := c.at(s.x+s.lean/2+x, s.y+s.h/2+y, s.z+z)
			return point{end.x - middle.x, end.y - middle.y}
		}
		outline(p, middle, [3]point{side(s.w, 0, 0), side(s.lean, s.h, 0), side(0, 0, s.d)}, radius, under)
	} else {
		fillPolygon(p, under, radius, hull(all)...)
	}
	faces := []struct {
		nx, ny, nz float64
		pts        [4]point
		shade      float32
	}{
		{0, 0, -1, [4]point{q(0, 1, 0), q(1, 1, 0), q(1, 0, 0), q(0, 0, 0)}, 0},
		{0, 0, 1, [4]point{q(1, 1, 1), q(0, 1, 1), q(0, 0, 1), q(1, 0, 1)}, 0},
		{-1, 0, 0, [4]point{q(0, 1, 1), q(0, 1, 0), q(0, 0, 0), q(0, 0, 1)}, 0.14},
		{1, 0, 0, [4]point{q(1, 1, 0), q(1, 1, 1), q(1, 0, 1), q(1, 0, 0)}, 0.14},
		{0, 1, 0, [4]point{q(0, 1, 1), q(1, 1, 1), q(1, 1, 0), q(0, 1, 0)}, -0.22},
	}
	for _, face := range faces {
		if face.ny == 1 && s.open || !c.sees(face.nx, face.ny, face.nz) {
			continue
		}
		fillFace(p, shade(s.colour, face.shade), radius*0.7, face.pts[0], face.pts[1], face.pts[3])
	}
}

// onFace draws in the coordinates of a face: its top left corner at origin,
// with u the vector of the world of its width and v of its height, a unit of the
// world being 100 units.
func (c camera) onFace(p *ui.Painter, origin, u, v [3]float64, draw func()) {
	o := c.at(origin[0], origin[1], origin[2])
	right := c.at(origin[0]+u[0], origin[1]+u[1], origin[2]+u[2])
	down := c.at(origin[0]+v[0], origin[1]+v[1], origin[2]+v[2])
	ux, uy := float64(right.x-o.x)/100, float64(right.y-o.y)/100
	vx, vy := float64(down.x-o.x)/100, float64(down.y-o.y)/100
	if transform, ok := affine(o, ux, uy, vx, vy); ok {
		p.Transform(transform, 0, 0, draw)
	}
}

// label draws a line of text centred at (x, y), in the family of the interface.
func label(p *ui.Painter, text string, x, y, size float32, weight int, col ui.Color) {
	span := ui.Span{Text: text, Font: kit.UIFamilies, Size: size, Weight: weight, Color: col}
	w, h := p.MeasureText(0, span)
	p.RichText(x-w/2, y-h/2, 0, span)
}

// chip draws a pill with a text centred at (x, y), held between left and right;
// none where x is not between them, as what it names does not show.
func chip(p *ui.Painter, text string, x, y, size float32, background, foreground ui.Color, left, right float32) {
	if x < left || x > right {
		return
	}
	span := ui.Span{Text: text, Font: kit.UIFamilies, Size: size, Weight: 600, Color: foreground}
	w, h := p.MeasureText(0, span)
	width, height := w+size*1.6, max(h, size*2.1)
	x = min(max(x-width/2, left+4), right-width-4)
	p.Fill(ui.Rect{X: x, Y: y - height/2, W: width, H: height}, background, height/2)
	p.RichText(x+(width-w)/2, y-h/2, 0, span)
}

// icon draws an icon of the interface centred at (x, y).
func icon(p *ui.Painter, name string, x, y, size float32, col ui.Color) {
	if svg := kit.IconSVG(name, true); svg != nil && size > 0 {
		p.Icon(svg, ui.Rect{X: x - size/2, Y: y - size/2, W: size, H: size}, col)
	}
}

// shapeAt fills a shape of the library of Material 3 centred at (x, y), turned
// by rotation radians.
func shapeAt(p *ui.Painter, cubics []shapes.Cubic, x, y, size float32, rotation float64, col ui.Color) {
	if col.A == 0 || size <= 0 {
		return
	}
	p.FillPath(kit.ShapePath(cubics, ui.Rect{X: x - size/2, Y: y - size/2, W: size, H: size}, rotation), col)
}
