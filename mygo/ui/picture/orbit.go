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

// The orbit: the stages of an installation as the arcs of a ring that turns so
// that the one that runs is on top, the shape in its middle morphing as it works
// with the wavy ring of the download around it, and the installations that wait
// going round on an ellipse.

import (
	"math"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/scene"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/shapes"
)

const (
	// stageArc is the angle that each stage has of the ring, and morphTime how
	// long the shape in the middle takes from one shape to the next.
	stageArc  = 2 * math.Pi / float64(stageCount)
	morphTime = 650 * time.Millisecond
	// orbiting are how many installations that wait go round the ring.
	orbiting = 4
)

// morphSpring carries the shape in the middle of the orbit from one shape to the
// next, as that of the loading indicator.
var morphSpring = kit.Spring{Damping: 0.6, Stiffness: 200}

// orbitMorphs turn the shape in the middle of the orbit into the next while it
// works.
var orbitMorphs = sync.OnceValue(func() []*shapes.Morph {
	sequence := []*shapes.Polygon{shapes.ShapeCookie9, shapes.ShapeSunny, shapes.ShapeClover4, shapes.ShapePentagon}
	morphs := make([]*shapes.Morph, len(sequence))
	for i, shape := range sequence {
		morphs[i] = shapes.NewMorph(shape.FitToCircle(), sequence[(i+1)%len(sequence)].FitToCircle())
	}
	return morphs
})

// orbit draws the orbit.
func (s *painting) orbit() {
	f, cs, r := s.f, s.cs, s.r
	bottom := (labelRoom + 14) * f.text
	// The radius of the ring: as large as fits under the chip of the installations
	// that wait and over the name.
	radius := max(min((r.H-bottom-28)/2-6, r.W*0.3, 108), 40)
	c := point{r.X + r.W/2, r.Y + (r.H-bottom)/2 + 6}
	queue := f.spec.Pipeline.Queue
	if f.running || f.has || len(queue) > 0 {
		s.satellites(c, radius, false)
	}
	width := radius * 0.16
	for i := range stageCount {
		// The stage that the ring turned to is on top.
		middle := -math.Pi/2 + (float64(i)-float64(f.at))*stageArc
		on, bad := min(max(f.on[i], 0), 1), min(max(f.bad[i], 0), 1)
		wide := width * (1 + 0.55*max(on, bad))
		half := stageArc/2 - float64((wide/2+3)/radius)
		background, _ := s.stageColours(i)
		s.arc(c, radius, middle-half, middle+half, wide, background)
	}
	for i := range stageCount {
		middle := -math.Pi/2 + (float64(i)-float64(f.at))*stageArc
		_, foreground := s.stageColours(i)
		at := point{c.x + radius*float32(math.Cos(middle)), c.y + radius*float32(math.Sin(middle))}
		icon(s.p, s.stageIcon(i), at.x, at.y, width*(0.8+0.25*max(f.on[i], f.bad[i])), foreground)
	}
	if f.has {
		s.core(c, radius)
		if f.on[scene.StationDownload] > 0.05 && !f.failed {
			s.ring(c, radius*0.57, float64(f.fill), f.on[scene.StationDownload])
		}
	}
	s.satellites(c, radius, true)
	s.burst(c, radius*1.25)
	s.queued(r.X+r.W-12, r.Y+22)
	if f.has {
		s.text(s.stageName()+" · "+s.parcelName(), c.x, r.Y+r.H-bottom/2-4, 12, 600, cs.OnSurface, 0.5)
	}
}

// core draws the shape in the middle of the orbit, which morphs and turns while
// the installation runs and takes the shape of what became of it afterwards,
// with the plugin's initial.
func (s *painting) core(c point, radius float32) {
	f, p := s.f, s.p
	size := radius * 0.82
	if f.failed && !f.still {
		if shaken := elapsed(s.now, f.ended); shaken < shakeTime {
			t := float64(shaken) / float64(time.Second)
			c.x += float32(math.Sin(t*48)*(1-float64(shaken)/float64(shakeTime))) * 5
		}
	}
	background, foreground := s.stateColours()
	var cubics []shapes.Cubic
	turned := 0.0
	switch {
	case f.failed:
		cubics = shapes.ShapeSoftBurst.Cubics
	case f.done:
		cubics = shapes.ShapeSunny.Cubics
	case f.running && !f.still:
		step := time.Duration(s.spin * float64(time.Second))
		morphs := orbitMorphs()
		i := int(step/morphTime) % len(morphs)
		// A spring for each morph, which goes past its end and back.
		progress := morphSpring.Position(float64(step%morphTime) / float64(time.Second))
		cubics = morphs[i].AsCubics(min(max(progress, 0), 1))
		turned = s.spin * 1.35
	default:
		cubics = shapes.ShapeCookie9.Cubics
	}
	// A shape that morphs is a new mask in every frame: without masks it is drawn
	// smaller and scaled up, which takes less of the glyph atlas.
	base := size
	if maskless(p) && f.running {
		base = size * 0.6
	}
	scaled(p, c, size/base, func() { shapeAt(p, cubics, c.x, c.y, base, turned, background) })
	label(p, kit.Initial(f.parcel.Sdk), c.x, c.y, size*0.32, 800, foreground)
}

// satellites draws the installations that wait on their way round the ring:
// those behind it before the ring is drawn, and those before it after.
func (s *painting) satellites(c point, radius float32, before bool) {
	f := s.f
	waiting := f.spec.Pipeline.Queue
	n := min(len(waiting), orbiting)
	for i := range n {
		angle := 0.6 + float64(i)*2*math.Pi/float64(n) + s.spin*0.7
		sin, cos := math.Sincos(angle)
		if (sin >= 0) != before {
			continue
		}
		rx := max(min(radius*1.85, s.r.W/2-28), radius+20)
		at := point{c.x + float32(cos)*rx, c.y + float32(sin)*radius*0.42}
		// Nearer ones are larger.
		scaled(s.p, at, float32(20+4*sin)/24, func() { s.avatar(waiting[i].Sdk, at, 24*f.text, 0, 1) })
	}
}

// arc draws the arc of the circle of radius around c from from to to, radians, w
// wide with round ends: a path on the processor of a computer, and without masks
// the bars of its chords, which are as smooth as a circle of this size is.
func (s *painting) arc(c point, radius float32, from, to float64, w float32, col ui.Color) {
	at := func(a float64) point {
		sin, cos := math.Sincos(a)
		return point{c.x + radius*float32(cos), c.y + radius*float32(sin)}
	}
	chords := 24
	if maskless(s.p) {
		chords = 16
	}
	var path ui.Path
	last := at(from)
	path.MoveTo(last.x, last.y)
	for i := 1; i <= chords; i++ {
		next := at(from + (to-from)*float64(i)/float64(chords))
		if maskless(s.p) {
			bar(s.p, last, next, w, col)
		} else {
			path.LineTo(next.x, next.y)
		}
		last = next
	}
	if !maskless(s.p) {
		s.p.StrokePath(&path, w, col)
	}
}
