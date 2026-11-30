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

// The rivers of the map: the water that comes from a plugin, runs through a
// version of it and reaches the projects that use it. They lie on the ground of
// the world, so that they turn and narrow with the view. The water follows the
// course, the rim of a river a little wider under it, and its current is short
// strokes that drift downstream. Nothing as large as a river is drawn as a path,
// whose mask would grow the glyph atlas of the toolkit
// (docs/en/dev/memory.md#motion-and-memory). On the processor of a computer, a
// large turned shape costs many times as much as an upright one, so there the
// water is a string of discs; on a GPU and on phones, which keep what each frame
// draws, turned bars, which are fewer.

import (
	"math"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

const (
	// riverSteps is how many places along its way a river is measured at, and
	// discSpacing how far apart the discs of its water are, of their width.
	riverSteps  = 22
	discSpacing = 0.3
	// riverStrokes is how many strokes of the current a river has, and
	// strokeBars how many bars each is drawn with.
	riverStrokes = 4
	strokeBars   = 3
	// strokeLength is how long a stroke is, as a part of the river.
	strokeLength = 0.09
	// riverRise is how far over the ground a river lies.
	riverRise = 0.01
)

// ground is a point of the ground of the world.
type ground struct{ x, z float64 }

// channel is the course of a river on the ground, from its source to its mouth, a
// cubic Bezier curve, with its width at both ends in units of the world.
type channel struct {
	course   [4]ground
	from, to float64
	// seed makes the banks and the current of a river its own.
	seed float64
}

// water is a river as a camera sees it: its middle at each step, the normal of
// its course on the screen and half of its width there, in dp.
type water struct {
	at     [riverSteps + 1]point
	normal [riverSteps + 1]point
	half   [riverSteps + 1]float32
	// length is how long the middle of the river is on the screen.
	length float32
}

// see projects a river: its width at a place is how far its banks stand apart
// across it there on the screen.
func (c channel) see(cam camera) water {
	var w water
	for i := range riverSteps + 1 {
		t := float64(i) / riverSteps
		at := c.point(t)
		// The direction of the course, from a little before to a little after.
		a, b := c.point(math.Max(0, t-0.01)), c.point(math.Min(1, t+0.01))
		dx, dz := b.x-a.x, b.z-a.z
		length := math.Max(math.Hypot(dx, dz), 1e-6)
		half := (c.from + (c.to-c.from)*t) / 2 * (1 + 0.1*math.Sin(t*17+c.seed) + 0.06*math.Sin(t*41+c.seed*2.7))
		middle := cam.at(at.x, riverRise, at.z)
		bank := cam.at(at.x-dz/length*half, riverRise, at.z+dx/length*half)
		ahead := cam.at(at.x+dx/length*0.1, riverRise, at.z+dz/length*0.1)
		tx, ty := float64(ahead.x-middle.x), float64(ahead.y-middle.y)
		across := math.Max(math.Hypot(tx, ty), 1e-6)
		nx, ny := -ty/across, tx/across
		wide := float64(bank.x-middle.x)*nx + float64(bank.y-middle.y)*ny
		if wide < 0 {
			nx, ny, wide = -nx, -ny, -wide
		}
		w.at[i] = middle
		w.normal[i] = point{float32(nx), float32(ny)}
		w.half[i] = float32(wide)
		if i > 0 {
			w.length += float32(math.Hypot(float64(middle.x-w.at[i-1].x), float64(middle.y-w.at[i-1].y)))
		}
	}
	return w
}

// point is the point of the course at t, from 0 at the source to 1 at the mouth.
func (c channel) point(t float64) ground {
	u := 1 - t
	a, b, d, e := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
	p := c.course
	return ground{a*p[0].x + b*p[1].x + d*p[2].x + e*p[3].x, a*p[0].z + b*p[1].z + d*p[2].z + e*p[3].z}
}

// span is the river at t, between the steps that it is sampled at.
func (w *water) span(t float32) (at, normal point, half float32) {
	s := min(max(t, 0), 1) * riverSteps
	i := min(int(s), riverSteps-1)
	f := s - float32(i)
	lerp := func(a, b point) point { return point{a.x + (b.x-a.x)*f, a.y + (b.y-a.y)*f} }
	return lerp(w.at[i], w.at[i+1]), lerp(w.normal[i], w.normal[i+1]), w.half[i] + (w.half[i+1]-w.half[i])*f
}

// ribbon draws the water from its source as far as front, grow dp wider than the
// river on each side, in the colour that paint answers along the way. Whatever
// front is, it draws as many operations, those beyond it unseen, so that the
// renderer compares frames one by one.
func (w *water) ribbon(p *ui.Painter, front, grow float32, paint func(t float32) ui.Color) {
	if maskless(p) {
		for i := range riverSteps {
			from, to := float32(i)/riverSteps, min(float32(i+1)/riverSteps, front)
			if to <= from {
				bar(p, w.at[0], w.at[0], 1, ui.Color{})
				continue
			}
			a, _, h0 := w.span(from)
			b, _, h1 := w.span(to)
			bar(p, a, b, h0+h1+2*grow, paint((from+to)/2))
		}
		return
	}
	width := w.half[0] + w.half[riverSteps] + 2*grow
	n := min(max(int(w.length/max(width*discSpacing, 1.5)), 8), 128)
	for i := range n + 1 {
		t := float32(i) / float32(n)
		at, _, half := w.span(t)
		col := paint(t)
		if t > front || front <= 0 {
			col = ui.Color{}
		}
		disc(p, at, 2*(half+grow), col)
	}
}

// strand draws the water of a river that rests in a crowded map, as far as front:
// half as many bars as a ribbon without masks takes, on every device. As ribbon,
// it draws as many operations whatever front is.
func (w *water) strand(p *ui.Painter, front float32, paint func(t float32) ui.Color) {
	const steps = riverSteps / 2
	for i := range steps {
		from, to := float32(i)/steps, min(float32(i+1)/steps, front)
		if to <= from {
			bar(p, w.at[0], w.at[0], 1, ui.Color{})
			continue
		}
		a, _, h0 := w.span(from)
		b, _, h1 := w.span(to)
		bar(p, a, b, h0+h1, paint((from+to)/2))
	}
}

// disc fills the disc of diameter d around c.
func disc(p *ui.Painter, c point, d float32, col ui.Color) {
	p.Fill(ui.Rect{X: c.x - d/2, Y: c.y - d/2, W: d, H: d}, col, d/2)
}

// current draws the strokes of the current as far as front, flow seconds into it:
// each in a lane of its own, with a wave across it as that of the wavy progress
// indicator of Material 3 Expressive.
func (w *water) current(p *ui.Painter, flow float64, front float32, seed float64, light, deep ui.Color) {
	for k := range riverStrokes {
		speed := 0.17 + 0.035*float64((k*7)%riverStrokes)
		start := float32(frac(seed*0.37+float64(k)/riverStrokes+flow*speed)) * front
		lane := float32(frac(float64(k)*0.618+seed*0.13)-0.5) * 1.1
		col, width := light, float32(1.6)+float32(k%3)*0.5
		if k%3 == 0 {
			col = deep
		}
		// at is a place of the stroke, along from 0 to 1.
		at := func(along float32) (point, float32) {
			t := start + strokeLength*along
			place, normal, half := w.span(t)
			wave := float32(math.Sin(float64(t)*30-flow*6+float64(k))) * 0.14
			off := (lane + wave) * half
			return point{place.x + normal.x*off, place.y + normal.y*off}, t
		}
		// Small turned bars, which cost little on a computer too.
		last, _ := at(0)
		for s := 1; s <= strokeBars; s++ {
			next, t := at(float32(s) / strokeBars)
			shown := col
			if t > front || next == last {
				shown = ui.Color{}
			}
			bar(p, last, next, width, shown)
			last = next
		}
	}
}

// banks draws both banks of the river from from to to in dashes of on dp with gaps
// of off dp, the first start dp along them, each dash a bar of width w. As many
// bars as the whole river takes are drawn wherever from, to and start put them,
// those out of range unseen.
func (w *water) banks(p *ui.Painter, from, to, start, on, off, width float32, col ui.Color) {
	period := on + off
	length := max(w.length, 1)
	first := float32(math.Mod(float64(start), float64(period))) - period
	for _, side := range []float32{1, -1} {
		// at is the place of the bank s dp along the river.
		at := func(s float32) point {
			place, normal, half := w.span(s / length)
			return point{place.x + normal.x*half*side, place.y + normal.y*half*side}
		}
		for k := range int(length/period) + 2 {
			s := first + float32(k)*period
			low, high := max(s, from*length), min(s+on, to*length)
			if high <= low {
				bar(p, w.at[0], w.at[0], width, ui.Color{})
				continue
			}
			bar(p, at(low), at(high), width, col)
		}
	}
}

// cracks are the cracks of a dry bed.
func (w *water) cracks(p *ui.Painter, col ui.Color) {
	for k := 1; k < 6; k++ {
		at, normal, half := w.span(float32(k) / 6)
		along := point{normal.y, -normal.x}
		a := point{at.x - normal.x*half*0.55, at.y - normal.y*half*0.55}
		m := point{at.x + along.x*3, at.y + along.y*3}
		b := point{at.x + normal.x*half*0.6, at.y + normal.y*half*0.6}
		segment(p, a, m, 1, col)
		segment(p, m, b, 1, col)
	}
}

// wavefront is the front of the water that fills a bed as an installation goes
// on: a wave across the river at front.
func (w *water) wavefront(p *ui.Painter, front float32, flow float64, col ui.Color) {
	at, normal, half := w.span(front)
	along := point{normal.y, -normal.x}
	var last point
	for i := range 9 {
		s := float32(i)/4 - 1
		off, push := s*half, float32(math.Sin(float64(s)*5+flow*8))*2.4
		next := point{at.x + normal.x*off + along.x*push, at.y + normal.y*off + along.y*push}
		if i > 0 {
			segment(p, last, next, 3, col)
		}
		last = next
	}
}

// frac is the part of x after its point, from 0 to 1.
func frac(x float64) float64 { return x - math.Floor(x) }

// pool draws an ellipse on the ground around (x, z), rx to each side and rz
// forwards and backwards: a disc that lies on the ground, which the view shows as
// an ellipse however it is turned.
func (c camera) pool(p *ui.Painter, x, z, rx, rz float64, col ui.Color) {
	if col.A == 0 || rx <= 0 || rz <= 0 {
		return
	}
	// The disc is as wide as the face, 200 units from -rx to rx.
	c.onFace(p, [3]float64{x - rx, riverRise, z + rz}, [3]float64{rx, 0, 0}, [3]float64{0, 0, -rz}, func() {
		p.Fill(ui.Rect{W: 200, H: 200}, col, 100)
	})
}

// shore is the outline of the land of the map or of a contour on it, a rectangle
// on the ground of half width w and half depth d around (0, z), whose corners are
// ellipses of the radii rx and rz.
func (c camera) shore(z, w, d, rx, rz float64) []point {
	const arc = 12
	pts := make([]point, 0, 4*(arc+1))
	for i, corner := range [4][2]float64{{w - rx, d - rz}, {rx - w, d - rz}, {rx - w, rz - d}, {w - rx, rz - d}} {
		for k := range arc + 1 {
			sin, cos := math.Sincos((float64(i) + float64(k)/arc) * math.Pi / 2)
			pts = append(pts, c.at(corner[0]+rx*cos, 0, z+corner[1]+rz*sin))
		}
	}
	return pts
}

// fillConvex fills the convex polygon of pts in rows of one dp, upright
// rectangles, which cost the processor little and take no mask, in an opaque
// colour, the ends of each row half covered where the edge crosses it.
func fillConvex(p *ui.Painter, pts []point, col ui.Color) {
	if col.A == 0 || len(pts) < 3 {
		return
	}
	top, bottom := pts[0].y, pts[0].y
	for _, q := range pts {
		top, bottom = min(top, q.y), max(bottom, q.y)
	}
	// span is where the line at y crosses the polygon.
	span := func(y float32) (float32, float32) {
		y = min(max(y, top+0.01), bottom-0.01)
		left, right := float32(math.Inf(1)), float32(math.Inf(-1))
		for i, a := range pts {
			b := pts[(i+1)%len(pts)]
			if (a.y <= y) == (b.y <= y) {
				continue
			}
			x := a.x + (b.x-a.x)*(y-a.y)/(b.y-a.y)
			left, right = min(left, x), max(right, x)
		}
		return left, right
	}
	soft := col.Alpha(0.5)
	for y := float32(math.Floor(float64(top))); y < bottom; y++ {
		l1, r1 := span(y + 0.2)
		l2, r2 := span(y + 0.8)
		outerL, innerL := min(l1, l2), max(l1, l2)
		innerR, outerR := min(r1, r2), max(r1, r2)
		if innerR <= innerL {
			p.Fill(ui.Rect{X: outerL, Y: y, W: max(outerR-outerL, 0), H: 1}, soft, 0)
			continue
		}
		p.Fill(ui.Rect{X: outerL, Y: y, W: innerL - outerL, H: 1}, soft, 0)
		p.Fill(ui.Rect{X: innerL, Y: y, W: innerR - innerL, H: 1}, col, 0)
		p.Fill(ui.Rect{X: innerR, Y: y, W: outerR - innerR, H: 1}, soft, 0)
	}
}

// hues are the colours of the river of a plugin over the ground: its rim, its
// water and the strokes of its current, light and deep.
type hues struct{ rim, water, light, deep ui.Color }

// riverHues are the colours of the river of the plugin sdk, from the colours of its
// avatar.
func riverHues(cs *kit.Palette, land ui.Color, sdk string) hues {
	accent := accentOf(cs, sdk)
	h := hues{rim: mix(land, accent, 0.62), water: mix(land, accent, 0.36)}
	h.light = mix(h.water, cs.Surface, 0.7)
	h.deep = mix(h.water, accent, 0.55)
	return h
}

// toward fades the colours of a river toward the ground by t.
func (h hues) toward(land ui.Color, t float32) hues {
	return hues{rim: mix(h.rim, land, t), water: mix(h.water, land, t), light: mix(h.light, land, t), deep: mix(h.deep, land, t)}
}
