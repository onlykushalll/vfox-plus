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

// The conveyor of the installations: a parcel with the version that installs
// rides a belt from station to station as vfox says which stage it reached, fills
// with its download, is checked, opens and goes to the shelf, or into the bin of
// what failed. At rest nothing is drawn again.

import (
	"math"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/scene"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/shapes"
)

// The places of the world of the conveyor, along x.
var stationX = [4]float64{-3.3, -1.1, 1.15, 3.35}

const (
	shelfX = 5.35
	queueX = -5.85
	beltY  = 0.25
	headY  = 2.04

	parcelW = 1.58
	parcelH = 0.94
	parcelD = 0.96
	// waveStep is the width of a strip of the liquid of a parcel, in the units of
	// its face.
	waveStep = 4

	binZ = -1.32

	conveyorPitch = 0.46
	conveyorYaw   = -0.24
	// signRoom and signText are the room in dp over the heads of the stations for
	// their signs and, as large as their text, for their names; nameRoom and
	// nameText that under the belt for the name of the parcel.
	signRoom = 50
	signText = 12
	nameRoom = 14
	nameText = 12
	// yawRange is how far the view turns each way from where it starts, radians.
	yawRange = 0.6

	shakeTime    = 600 * time.Millisecond
	binDelay     = 900 * time.Millisecond
	binTime      = 700 * time.Millisecond
	cubeDelay    = 350 * time.Millisecond
	cubeEvery    = 200 * time.Millisecond
	cubeFlight   = 520 * time.Millisecond
	confettiTime = 1500 * time.Millisecond
	verifyShown  = 900 * time.Millisecond
)

// stationMorphs turn the sign of a station from a circle into the shape of its
// state: running, over and failed.
var stationMorphs = sync.OnceValue(func() [3]*shapes.Morph {
	return [3]*shapes.Morph{
		shapes.NewMorph(shapes.ShapeCircle, shapes.ShapeCookie9),
		shapes.NewMorph(shapes.ShapeCircle, shapes.ShapeSunny),
		shapes.NewMorph(shapes.ShapeCircle, shapes.ShapeSoftBurst),
	}
})

// ConveyorSpec describes a conveyor.
type ConveyorSpec struct {
	// ID identifies the picture among its siblings between builds.
	ID string
	// Pipeline is what the conveyor shows.
	Pipeline scene.Pipeline
	// Stations name the stages: resolve, download, verify and unpack.
	Stations [4]string
	// Failed names a stage that failed.
	Failed string
	// Percent writes how far a download has come, from 0 to 100.
	Percent func(int) string
	// Queued says how many installations wait.
	Queued func(int) string
	// Shelf names the shelf of the versions.
	Shelf string
	// Description names the picture for assistive technology.
	Description string
	// OnClick runs when the picture is clicked.
	OnClick func()
	// Height is the height of the picture in dp; 300 by default, and 260 where it
	// is narrow.
	Height float32
	// Sideways turns the picture sideways only, as a finger drags it, so that a
	// swipe up or down on it scrolls what holds it.
	Sideways bool
}

// conveyorState is what a conveyor remembers between frames.
type conveyorState struct {
	task    int
	station int
	status  string
	// since is when the parcel reached its station, and ended when its task
	// ended; zero for what happened before the picture was first drawn, whose
	// motion is over.
	since, ended time.Time
	seen         bool
	turn         turn
}

// frame is what one painting of the conveyor draws: the positions on their
// springs and the time.
type frame struct {
	spec                  ConveyorSpec
	parcel                scene.Parcel
	has                   bool
	station               int
	failed, done, running bool
	// The springs.
	x, fill, lid, gone, errored, tile, yaw float32
	on, over, bad                          [4]float32
	// text scales the text of the picture.
	text float32
	// since and ended are the moments of the state; still stops what moves with
	// the time.
	since, ended time.Time
	still        bool
}

// Conveyor is the picture of the installations on their way, which turns when
// it is dragged.
func Conveyor(k kit.Ctx, s ConveyorSpec) ui.Element {
	k.Key(s.ID)
	el := ui.Box(k.Context).FillWidth().Cursor(ui.CursorGrab).Focusable().FocusRing(false).Label(s.Description)
	memory := ui.Local(el, "conveyor", func() conveyorState { return conveyorState{} })
	parcel, has := s.Pipeline.Shown()
	station := scene.StationResolve
	if has {
		station = parcel.Station()
	}
	now := k.Now()
	// next is whether another parcel took the place of the one that was shown.
	next := false
	if has && (parcel.Task != memory.task || !memory.seen) {
		next = memory.seen
		*memory = conveyorState{task: parcel.Task, station: station, status: parcel.Status, seen: true, turn: memory.turn}
		if next {
			memory.since = now
		}
	}
	if station != memory.station {
		memory.station, memory.since = station, now
	}
	if parcel.Status != memory.status {
		memory.status = parcel.Status
		if !parcel.Active() {
			memory.ended = now
		}
	}

	theme := k.Theme()
	still := theme.Still(k.Preferences().ReduceMotion)
	spatial, effects := theme.Motion.SlowSpatial.Anim(), theme.Motion.DefaultEffects.Anim()
	f := frame{
		spec: s, parcel: parcel, has: has, station: station, since: memory.since, ended: memory.ended, still: still, text: textScale(k),
		failed:  has && parcel.Status == scene.StatusFailed,
		done:    has && parcel.Status == scene.StatusSucceeded,
		running: has && parcel.Status == scene.StatusRunning,
	}
	target := queueX
	switch {
	case has && f.done:
		target = stationX[3]
	case has:
		target = stationX[min(station, 3)]
	}
	progress := float32(0)
	switch {
	case !has:
	case station > 1 && !f.failed:
		progress = 1
	case parcel.Progress != nil:
		progress = float32(*parcel.Progress)
	}
	if next {
		// Another parcel starts at the queue, closed and empty, rather than where
		// the one before it ended.
		el.Jump("x", float32(queueX))
		for _, key := range []string{"fill", "lid", "gone", "errored", "tile"} {
			el.Jump(key, 0)
		}
	}
	f.x = el.AnimateTo("x", float32(target), spatial)
	f.fill = el.AnimateTo("fill", progress, effects)
	f.lid = el.AnimateTo("lid", kit.Flag(station >= 3 && !f.failed), theme.Motion.DefaultSpatial.Anim())
	f.gone = el.AnimateTo("gone", kit.Flag(f.done), theme.Motion.DefaultSpatial.Anim())
	f.errored = el.AnimateTo("errored", kit.Flag(f.failed), effects)
	f.tile = el.AnimateTo("tile", kit.Flag(f.done), theme.Motion.FastSpatial.Anim())
	f.yaw, _ = memory.turn.follow(k, el, turnLimits{yaw: yawRange}, s.Sideways)
	if memory.turn.clicked(el) && s.OnClick != nil {
		s.OnClick()
	}
	for i := range 4 {
		key := string(rune('0' + i))
		running := f.running && i == station
		f.on[i] = el.AnimateTo("on"+key, kit.Flag(running), theme.Motion.FastSpatial.Anim())
		f.over[i] = el.AnimateTo("over"+key, kit.Flag(has && (f.done || i < station)), theme.Motion.FastSpatial.Anim())
		f.bad[i] = el.AnimateTo("bad"+key, kit.Flag(f.failed && i == min(station, 3)), theme.Motion.FastSpatial.Anim())
	}
	colours := *k.Colors()
	present(k, el, s.Description, s.OnClick, func(p *ui.Painter, r ui.Rect) { f.draw(p, r, &colours) })
	height := s.Height
	if height == 0 {
		height = 300
		if width, _ := k.Size(); width < narrowPicture {
			height = 260
		}
	}
	return el.Height(height)
}

// since is how long ago t was, and a long time for the zero time, whose motion
// is over.
func elapsed(now, t time.Time) time.Duration {
	if t.IsZero() {
		return time.Hour
	}
	return now.Sub(t)
}

func clamp01(v float64) float64 { return min(max(v, 0), 1) }

// smooth eases from 0 to 1.
func smooth(u float64) float64 {
	u = clamp01(u)
	return u * u * (3 - 2*u)
}

// scenePainter draws the world of a conveyor.
type scenePainter struct {
	f    *frame
	p    *ui.Painter
	r    ui.Rect
	cam  camera
	cs   *kit.Palette
	now  time.Time
	spin float64
}

// view is the camera that fits the conveyor into r, as it is seen before it is
// turned, so that turning it keeps its size: the whole of it, or in a narrow
// picture the part where the parcel is.
func (f *frame) view(r ui.Rect) camera {
	rest := newCamera(conveyorYaw, conveyorPitch, 1)
	minU, maxU, minV, maxV := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	include := func(x, y, z float64) {
		u, v, _ := rest.raw(x, y, z)
		minU, maxU = math.Min(minU, u), math.Max(maxU, u)
		minV, maxV = math.Min(minV, v), math.Max(maxV, v)
	}
	// The belt, from the queue to the shelf.
	for _, x := range []float64{queueX - 0.7, shelfX + 0.75} {
		for _, y := range []float64{-0.66, beltY} {
			for _, z := range []float64{-0.75, 0.95} {
				include(x, y, z)
			}
		}
	}
	// The heads of the stations, the queue and the shelf with its name.
	for _, x := range []float64{stationX[0] - 0.4, stationX[3] + 0.8} {
		include(x, headY, 0)
		include(x, headY+0.17, 0.86)
	}
	include(queueX-0.7, 1.4, 0)
	include(shelfX+0.7, 2, 0.4)
	// The bin of what failed, in front of the belt, comes into view as it is
	// shown.
	if f.errored > 0 {
		before := [4]float64{minU, maxU, minV, maxV}
		x := stationX[min(f.station, 3)]
		include(x-1.05, -0.66, binZ-0.65)
		include(x+1.05, -0.66, binZ-0.65)
		by := float64(min(f.errored, 1))
		minU = before[0] + (minU-before[0])*by
		maxU = before[1] + (maxU-before[1])*by
		minV = before[2] + (minV-before[2])*by
		maxV = before[3] + (maxV-before[3])*by
	}
	signs := signRoom + signText*f.text
	height := float64(r.H - signs - nameRoom - nameText*f.text)
	scale := height / (maxV - minV)
	narrow := r.W < narrowPicture
	if narrow {
		scale = math.Min(scale, float64(r.W)/6.1)
	} else {
		scale = math.Min(scale, float64(r.W-16)/(maxU-minU))
	}
	middle := (minU + maxU) / 2
	if narrow {
		focus := min(max(float64(f.x), -3.5), 3.8)
		if f.done {
			focus = shelfX - 1.4
		}
		middle, _, _ = rest.raw(focus, 0.75, -0.25)
	}
	cam := newCamera(float64(conveyorYaw+f.yaw), conveyorPitch, float32(scale))
	cam.cx = r.X + r.W/2 - float32(middle*scale)
	cam.cy = r.Y + signs + float32((height-(maxV-minV)*scale)/2-minV*scale)
	return cam
}

func (f *frame) draw(p *ui.Painter, r ui.Rect, cs *kit.Palette) {
	cam := f.view(r)
	now := p.Now()
	spin := 0.0
	if !f.still && f.running {
		spin = float64(now.UnixMilli()%100000) / 1000
	}
	s := &scenePainter{f: f, p: p, r: r, cam: cam, cs: cs, now: now, spin: spin}
	p.Clip(r, kit.CornerExtraLarge, func() {
		p.Fill(r, cs.SurfaceContainerLow, 0)
		s.floor()
		s.queue()
		s.belt()
		s.stations()
		s.bin(false)
		s.parcel()
		s.bin(true)
		s.scan()
		s.cubes()
		s.name()
		s.badges()
		s.confetti()
	})
	if !f.still && s.moving() {
		p.AnimationFrameRate(30)
	}
}

// moving reports whether something moves with the time: what runs, and the
// motions that end by themselves.
func (s *scenePainter) moving() bool {
	f := s.f
	if f.running {
		return true
	}
	if f.failed && elapsed(s.now, f.ended) < binDelay+binTime {
		return true
	}
	return f.done && elapsed(s.now, f.ended) < confettiTime
}

func (s *scenePainter) floor() {
	colour := s.cs.Outline.Alpha(0.16)
	for x := -6.5; x <= 6.5; x += 0.65 {
		for z := -2.2; z <= 1.6; z += 0.65 {
			at := s.cam.at(x, -0.62, z)
			s.p.Fill(ui.Rect{X: at.x - 1.3, Y: at.y - 0.8, W: 2.6, H: 1.6}, colour, 0.8)
		}
	}
}

func (s *scenePainter) belt() {
	cs, cam, p := s.cs, s.cam, s.p
	for _, x := range []float64{-4.4, -2.2, 0, 2.2, 4.15} {
		for _, z := range []float64{0.45, -0.45} {
			cam.draw(p, solid{x: x, y: -0.62, z: z, w: 0.16, h: 0.72, d: 0.14, colour: cs.OutlineVariant, radius: 5})
		}
	}
	cam.draw(p, solid{x: -0.08, y: 0.02, z: 0, w: 9.4, h: 0.17, d: 1.3, colour: cs.SurfaceContainerHighest, radius: 10})
	// The segments of the belt move as far as the parcel.
	offset := math.Mod(float64(s.f.x), 0.33)
	if offset < 0 {
		offset += 0.33
	}
	slat := mix(cs.SurfaceContainerHigh, cs.Surface, 0.35)
	for x := -4.75 + offset; x < 4.5; x += 0.33 {
		a, b := x, math.Min(x+0.25, 4.55)
		fillFace(p, slat, 5, cam.at(a, 0.2, 0.54), cam.at(b, 0.2, 0.54), cam.at(a, 0.2, -0.54))
		fillFace(p, cs.Outline.Alpha(0.18), 2, cam.at(a, 0.2, -0.46), cam.at(b, 0.2, -0.46), cam.at(a, 0.2, -0.52))
	}
	rail := mix(cs.OutlineVariant, cs.Outline, 0.35)
	for _, z := range []float64{-0.65, 0.65} {
		cam.draw(p, solid{x: -0.08, y: 0.12, z: z, w: 9.55, h: 0.1, d: 0.08, colour: rail, radius: 5})
	}
}

// stations draws the gantries of the stations and the shelf, from the back.
func (s *scenePainter) stations() {
	type item struct {
		depth float64
		draw  func()
	}
	items := []item{{s.cam.depth(shelfX, 0.5, 0.1), s.shelf}}
	for i := range 4 {
		items = append(items, item{s.cam.depth(stationX[i], 1, 0.5), func() { s.gantry(i) }})
	}
	// The farthest first.
	for len(items) > 0 {
		far := 0
		for i := range items {
			if items[i].depth > items[far].depth {
				far = i
			}
		}
		items[far].draw()
		items = append(items[:far], items[far+1:]...)
	}
}

func (s *scenePainter) gantry(k int) {
	cs, cam, p := s.cs, s.cam, s.p
	x := stationX[k]
	on, over, bad := s.f.on[k], s.f.over[k], s.f.bad[k]
	tone := mix(mix(mix(cs.OutlineVariant, cs.Primary, on), cs.Tertiary, over*0.55), cs.Error, bad)
	frame := mix(cs.SurfaceContainerHighest, tone, 0.3)
	cam.draw(p, solid{x: x + 0.72, y: 0.05, z: 0.86, w: 0.17, h: headY + 0.12, d: 0.17, colour: frame, radius: 7})
	cam.draw(p, solid{x: x + 0.36, y: headY + 0.04, z: 0.86, w: 0.88, h: 0.13, d: 0.13, colour: frame, radius: 6})
	cam.draw(p, solid{x: x, y: headY + 0.04, z: 0.43, w: 0.13, h: 0.13, d: 0.99, colour: frame, radius: 6})
	cam.draw(p, solid{x: x + 0.72, y: 0.05, z: 0.86, w: 0.3, h: 0.1, d: 0.3, colour: mix(cs.SurfaceContainerHighest, tone, 0.5), radius: 8})
	if on > 0.05 {
		// The light over the station that works.
		top := cam.at(x, headY-0.3, 0)
		l, r := cam.at(x-0.9, beltY, -0.55), cam.at(x+0.9, beltY, -0.55)
		br, bl := cam.at(x+0.9, beltY, 0.55), cam.at(x-0.9, beltY, 0.55)
		light := cs.PrimaryFixedDim
		path := roundedPolygon([]point{top, br, r, l, bl}, 3)
		p.FillPathGradient(path, ui.LinearGradient{From: light.Alpha(0.34 * min(on, 1)), To: light.Alpha(0), Angle: 180})
	}
}

func (s *scenePainter) shelf() {
	cs, cam, p, f := s.cs, s.cam, s.p, s.f
	for _, z := range []float64{-0.62, 0.62} {
		cam.draw(p, solid{x: shelfX + z, y: -0.62, z: 0.42, w: 0.13, h: 2.0, d: 0.13, colour: cs.OutlineVariant, radius: 5})
	}
	for _, y := range []float64{0.12, 0.57, 1.0} {
		cam.draw(p, solid{x: shelfX, y: y - 0.07, z: 0, w: 1.38, h: 0.07, d: 0.95, colour: cs.SurfaceContainerHighest, radius: 5})
	}
	// The versions installed before, the newest on top, below the one that
	// lands.
	var before []scene.Parcel
	for _, parcel := range f.spec.Pipeline.Ended {
		if parcel.Status == scene.StatusSucceeded && (!f.done || parcel.Task != f.parcel.Task) {
			before = append(before, parcel)
		}
	}
	for i, y := range []float64{0.57, 0.12} {
		if i >= len(before) {
			break
		}
		cam.draw(p, solid{x: shelfX, y: y, z: -0.05, w: 1.0, h: 0.28, d: 0.66, colour: mix(cs.SurfaceContainerHighest, cs.OutlineVariant, 0.35), radius: 7})
		at := cam.at(shelfX, y+0.14, -0.38)
		label(p, before[i].Version, at.x, at.y, min(max(cam.scale*0.17, 8), 11)*f.text, 700, cs.OnSurfaceVariant)
	}
	if t := float64(f.tile); t > 0.001 && f.done {
		w, h := 0.9+0.14*t, 0.44*min(max(t*1.4, 0.4), 1.15)
		cam.draw(p, solid{x: shelfX, y: 1.0, z: -0.05, w: w, h: h, d: 0.68, colour: cs.PrimaryFixedDim, radius: 10})
		at := cam.at(shelfX, 1.0+h/2, -0.39)
		label(p, f.parcel.Version, at.x, at.y, min(max(cam.scale*0.19, 9), 12)*f.text, 800, cs.OnPrimaryFixed)
		badge := cam.at(shelfX+0.55, 1.0+h+0.06, -0.4)
		size := min(max(cam.scale*0.4, 16), 26) * float32(t)
		shapeAt(p, shapes.ShapeSunny.Cubics, badge.x, badge.y, size, 0, cs.Tertiary)
		icon(p, "check", badge.x, badge.y, size*0.7, cs.OnTertiary)
	}
	at := cam.at(shelfX, 2.0, 0)
	chip(p, f.spec.Shelf, at.x, at.y-8, 11*f.text, cs.SurfaceContainer, cs.OnSurfaceVariant, s.r.X, s.r.X+s.r.W)
}

// queue draws the tray of the installations that wait, with a parcel for each of
// the first two.
func (s *scenePainter) queue() {
	cs, cam, p, f := s.cs, s.cam, s.p, s.f
	waiting := f.spec.Pipeline.Queue
	cam.draw(p, solid{x: queueX, y: -0.62, z: 0, w: 1.35, h: 0.8, d: 1.1, colour: cs.SurfaceContainer, radius: 12})
	for i, parcel := range waiting {
		if i == 2 {
			break
		}
		y := 0.19 + float64(i)*0.62
		background, foreground := kit.AvatarColors(cs, parcel.Sdk)
		box := solid{x: queueX, y: y, z: 0, w: parcelW * 0.58, h: parcelH * 0.58, d: parcelD * 0.58, colour: mix(background, cs.SurfaceContainerHighest, 0.45), radius: 9}
		cam.draw(p, box)
		at := cam.at(queueX, y+box.h/2, -box.d/2)
		size := cam.scale * 0.36
		shapeAt(p, kit.DecorativeShape(parcel.Sdk).Cubics, at.x, at.y, size, 0, background)
		label(p, kit.Initial(parcel.Sdk), at.x, at.y, size*0.45, 800, foreground)
	}
	if len(waiting) > 0 && f.spec.Queued != nil {
		at := cam.at(queueX, 0.6+0.62*float64(min(len(waiting), 2)), 0)
		chip(p, f.spec.Queued(len(waiting)), at.x, at.y, 11*f.text, cs.SurfaceContainer, cs.OnSurfaceVariant, s.r.X, s.r.X+s.r.W)
	}
}

// binSlide is how far the parcel of a failure has gone into the bin, from 0 to
// 1.
func (s *scenePainter) binSlide() float64 {
	if !s.f.failed {
		return 0
	}
	if s.f.still {
		return 1
	}
	return smooth(float64(elapsed(s.now, s.f.ended)-binDelay) / float64(binTime))
}

func (s *scenePainter) bin(front bool) {
	if s.binSlide() <= 0 {
		return
	}
	cs, cam, p := s.cs, s.cam, s.p
	x := stationX[min(s.f.station, 3)]
	z := binZ
	wall := mix(cs.ErrorContainer, cs.Error, 0.18)
	if !front {
		cam.draw(p, solid{x: x, y: -0.66, z: z, w: 1.95, h: 0.08, d: 1.25, colour: mix(cs.ErrorContainer, cs.SurfaceContainer, 0.35), radius: 10})
		cam.draw(p, solid{x: x, y: -0.62, z: z + 0.62, w: 1.95, h: 0.5, d: 0.1, colour: wall, radius: 7})
		cam.draw(p, solid{x: x - 0.97, y: -0.62, z: z, w: 0.1, h: 0.5, d: 1.25, colour: wall, radius: 7})
		return
	}
	cam.draw(p, solid{x: x + 0.97, y: -0.62, z: z, w: 0.1, h: 0.4, d: 1.25, colour: wall, radius: 7})
	cam.draw(p, solid{x: x, y: -0.62, z: z - 0.62, w: 1.95, h: 0.4, d: 0.1, colour: wall, radius: 7})
}

// parcel draws the parcel with the version that installs: its download fills it,
// it opens while it unpacks, and it goes into the bin where it failed.
func (s *scenePainter) parcel() {
	f, cs, cam, p := s.f, s.cs, s.cam, s.p
	if !f.has || f.gone > 0.98 {
		return
	}
	slide := s.binSlide()
	x := float64(f.x)
	if f.failed && !f.still {
		if shaken := elapsed(s.now, f.ended); shaken < shakeTime {
			t := float64(shaken) / float64(time.Second)
			x += math.Sin(t*48) * 0.07 * (1 - float64(shaken)/float64(shakeTime))
		}
	}
	y := beltY - 0.06 - 0.81*slide
	z := binZ * slide
	lean := float64(min(max((float32(stationX[min(f.station, 3)])-f.x)*-0.06, -0.12), 0.12))
	if f.failed || f.done {
		lean = 0
	}
	sy := 1 - 0.84*float64(f.gone)
	w, h, d := parcelW, parcelH*sy, parcelD
	background, foreground := kit.AvatarColors(cs, f.parcel.Sdk)
	base := mix(cs.PrimaryFixedDim, cs.ErrorContainer, f.errored)
	fill := float64(f.fill)
	full := 0.0
	if fill > 0.995 {
		full = 0.82
	}
	empty := mix(cs.SurfaceContainerHighest, cs.SurfaceContainer, 0.4)
	body := mix(empty, base, float32(smooth(fill)*0.18+full)+f.errored)
	if f.gone > 0 {
		body = body.Alpha(1 - f.gone)
	}
	open := f.lid > 0.01
	cam.draw(p, solid{x: x, y: y, z: z, w: w, h: h, d: d, colour: body, radius: 9, lean: lean, open: open})
	front, left := z-d/2, x-w/2
	fw, fh := w*100, h*100
	cam.onFace(p, [3]float64{left + lean, y + h, front}, [3]float64{1, 0, 0}, [3]float64{-lean / h, -1, 0}, func() {
		face := ui.Rect{W: float32(fw), H: float32(fh)}
		p.Clip(face, 8, func() {
			if fill > 0.002 && fill < 0.996 && !f.failed {
				level := float32(fh * (1 - fill))
				amplitude := float32(3.4 * clamp01(fill*6) * clamp01((1-fill)*6))
				if f.still {
					amplitude = 0
				}
				s.liquid(float32(fw), float32(fh), level, amplitude, base)
			}
			// The ribs of a container.
			for u := float32(14); u < float32(fw)-8; u += 13 {
				p.Fill(ui.Rect{X: u, Y: 6, W: 3, H: float32(fh) - 12}, black.Alpha(0.07), 0)
				p.Fill(ui.Rect{X: u + 3, Y: 6, W: 2, H: float32(fh) - 12}, white.Alpha(0.18), 0)
			}
		})
		if fh < 60 {
			return
		}
		// The label of the parcel, with the avatar of the plugin.
		card := ui.Rect{X: float32(fw)/2 - 34, Y: float32(fh)/2 - 32, W: 68, H: 64}
		p.Fill(card, cs.Surface.Alpha(0.96), 12)
		ax, ay := card.X+card.W/2, card.Y+card.H/2
		shapeAt(p, kit.DecorativeShape(f.parcel.Sdk).Cubics, ax, ay, 48, 0, background)
		label(p, kit.Initial(f.parcel.Sdk), ax, ay, 24, 800, foreground)
	})
	if open {
		// The lid turns up on its hinge at the back.
		angle := float64(f.lid) * 1.95
		back := z + d/2
		fillFace(p, shade(base, 0.45), 6, cam.at(left+0.06, y+h-0.02, back-0.06), cam.at(x+w/2-0.06, y+h-0.02, back-0.06),
			cam.at(left+0.06, y+h-0.02, front+0.06))
		ly, lz := y+h+math.Sin(angle)*d, back-math.Cos(angle)*d
		lidShade := float32(-0.2)
		if angle > 1.57 {
			lidShade = 0.24
		}
		colour := shade(base, lidShade)
		if f.gone > 0 {
			colour = colour.Alpha(1 - f.gone)
		}
		fillFace(p, colour, 7, cam.at(left, y+h, back), cam.at(x+w/2, y+h, back), cam.at(left, ly, lz))
	}
}

// name writes what the parcel holds under it.
func (s *scenePainter) name() {
	f, cs, cam, p := s.f, s.cs, s.cam, s.p
	if !f.has || f.gone > 0.5 {
		return
	}
	slide := s.binSlide()
	at := cam.at(float64(f.x), -0.2-0.5*slide, binZ*slide-0.72)
	background := mix(cs.PrimaryContainer, cs.ErrorContainer, f.errored)
	foreground := mix(cs.OnPrimaryContainer, cs.OnErrorContainer, f.errored)
	chip(p, f.parcel.Sdk+" "+f.parcel.Version, at.x, at.y+8*f.text, 12*f.text, background.Alpha(1-2*f.gone), foreground.Alpha(1-2*f.gone), s.r.X, s.r.X+s.r.W)
}

// scan is the beam that checks the parcel at the third station.
func (s *scenePainter) scan() {
	f, cs, cam, p := s.f, s.cs, s.cam, s.p
	if !f.running || f.station != 2 || f.still {
		return
	}
	since := f.since
	if since.IsZero() {
		// The parcel was there before the picture: the beam scans with the clock.
		since = time.Unix(0, 0)
	}
	u := math.Mod(float64(s.now.Sub(since))/float64(1100*time.Millisecond), 1)
	x := stationX[2] - 0.85 + smooth(u)*1.7
	pts := []point{cam.at(x, 1.5, -0.62), cam.at(x, 1.5, 0.62), cam.at(x, beltY, 0.62), cam.at(x, beltY, -0.62)}
	fillFace(p, cs.PrimaryFixedDim.Alpha(0.3), 5, pts[0], pts[1], pts[3])
	segment(p, pts[0], pts[3], 2.5, cs.Primary)
	segment(p, pts[3], pts[2], 2.5, cs.Primary.Alpha(0.5))
}

// cubes are what the parcel unpacks, which fly to the shelf.
func (s *scenePainter) cubes() {
	f, cs, cam, p := s.f, s.cs, s.cam, s.p
	if f.still || !f.has || !f.running && !f.done || f.station < 3 || f.tile > 0.99 {
		return
	}
	colours := [4]ui.Color{cs.TertiaryContainer, cs.SecondaryContainer, cs.PrimaryContainer, cs.PrimaryFixedDim}
	for k := range 4 {
		flight := elapsed(s.now, f.since) - cubeDelay - time.Duration(k)*cubeEvery
		if f.done {
			flight = elapsed(s.now, f.ended)
		}
		if flight < 0 {
			continue
		}
		u := clamp01(float64(flight) / float64(cubeFlight))
		tx, ty := shelfX-0.24+float64(k%2)*0.48, 1.05+float64(k/2)*0.22
		x := stationX[3] + (tx-stationX[3])*smooth(u)
		y := 1.1 + (ty-1.1)*u + math.Sin(math.Pi*u)*1.1
		cam.draw(p, solid{x: x, y: y, z: -0.05, w: 0.42, h: 0.2, d: 0.46, colour: colours[k].Alpha(1 - f.tile), radius: 7})
	}
}

// badges are the stations' signs: a circle that turns into a cookie while its
// stage runs, a sun once it is over and a soft burst where it failed, with the
// name of the stage over it.
func (s *scenePainter) badges() {
	f, cs, cam, p := s.f, s.cs, s.cam, s.p
	morphs := stationMorphs()
	active, finished, broken := morphs[0], morphs[1], morphs[2]
	icons := [4]string{"search", "install", "verified", "unpack"}
	for i := range 4 {
		on, over, bad := f.on[i], f.over[i], f.bad[i]
		at := cam.at(stationX[i], headY, -0.04)
		size := min(max(cam.scale*0.76, 28), 50) * (1 + 0.12*on + 0.08*bad)
		if at.x < s.r.X+size*0.2 || at.x > s.r.X+s.r.W-size*0.2 {
			continue
		}
		cubics := active.AsCubics(float64(min(max(on, 0), 1)))
		rotation := 0.0
		switch {
		case bad > 0.01:
			cubics = broken.AsCubics(float64(min(max(bad, 0), 1)))
		case over > 0.01:
			cubics = finished.AsCubics(float64(min(max(over, 0), 1)))
		default:
			rotation = float64(on) * s.spin * 0.9
		}
		background := mix(mix(mix(cs.SurfaceContainerHighest, cs.Primary, on), cs.TertiaryContainer, over), cs.ErrorContainer, bad)
		foreground := mix(mix(mix(cs.OnSurfaceVariant, cs.OnPrimary, on), cs.OnTertiaryContainer, over), cs.OnErrorContainer, bad)
		p.Shadow(ui.Rect{X: at.x - size*0.45, Y: at.y - size*0.45, W: size * 0.9, H: size * 0.9}, size*0.45, 0, 3, 8, 0, black.Alpha(0.18))
		shapeAt(p, cubics, at.x, at.y, size, rotation, background)
		name := icons[i]
		switch {
		case bad > 0.5:
			name = "error"
		case over > 0.5:
			name = "check"
		}
		icon(p, name, at.x, at.y, size*0.56, foreground)
		if i == 1 && on > 0.05 && !f.failed {
			s.ring(at, size*0.72, float64(f.fill), on)
		}
		text := f.spec.Stations[i]
		switch {
		case bad > 0.5:
			text = f.spec.Failed
		case i == 1 && on > 0.5 && f.parcel.Progress != nil && f.spec.Percent != nil:
			text += " " + f.spec.Percent(int(math.Round(float64(f.fill)*100)))
		}
		chip(p, text, at.x, at.y-size*0.72-12*f.text-6*on, 11*f.text,
			mix(mix(mix(cs.SurfaceContainer, cs.PrimaryContainer, on), cs.TertiaryContainer, over), cs.ErrorContainer, bad),
			mix(mix(mix(cs.OnSurfaceVariant, cs.OnPrimaryContainer, on), cs.OnTertiaryContainer, over), cs.OnErrorContainer, bad),
			s.r.X, s.r.X+s.r.W)
	}
}

// liquid fills a face of w by h units below level with a wave of the amplitude:
// without masks in strips with the wave along their tops, as a path would take a
// new mask of the glyph atlas at every frame.
func (s *scenePainter) liquid(w, h, level, amplitude float32, colour ui.Color) {
	p := s.p
	wave := func(u float32) point {
		return point{u, level + float32(math.Sin(float64(u)*0.09+s.spin*6))*amplitude}
	}
	if maskless(p) {
		for u := float32(0); u < w; u += waveStep {
			top := wave(u + waveStep/2).y
			p.Fill(ui.Rect{X: u, Y: top, W: waveStep + 0.5, H: h - top}, colour, 0)
			segment(p, wave(u), wave(u+waveStep), 2, colour)
		}
		return
	}
	var path ui.Path
	path.MoveTo(0, h)
	for u := float32(0); u <= w+3; u += 3 {
		path.LineTo(u, wave(u).y)
	}
	path.LineTo(w, h)
	path.Close()
	p.FillPath(&path, colour)
}

// ring is the wavy ring of the download around its station: without masks bars of
// one colour mixed over the ground, for the same reason as the liquid.
func (s *scenePainter) ring(at point, radius float32, progress float64, alpha float32) {
	cs, p := s.cs, s.p
	bars := maskless(p)
	colour := mix(cs.SurfaceContainerLow, cs.Primary, min(alpha, 1))
	var path ui.Path
	var last point
	steps := max(2, int(120*progress))
	wave := 1.9 * clamp01(progress*8) * clamp01((1-progress)*8)
	if s.f.still {
		wave = 0
	}
	for i := range steps + 1 {
		a := -math.Pi/2 + float64(i)/float64(steps)*progress*math.Pi*2
		r := float64(radius) + math.Sin(a*13-s.spin*9)*wave
		next := point{at.x + float32(r*math.Cos(a)), at.y + float32(r*math.Sin(a))}
		switch {
		case i == 0:
			path.MoveTo(next.x, next.y)
		case bars:
			segment(p, last, next, 3.5, colour)
		default:
			path.LineTo(next.x, next.y)
		}
		last = next
	}
	if !bars {
		p.StrokePath(&path, 3.5, cs.Primary.Alpha(min(alpha, 1)))
	}
}

// confetti bursts over the shelf when a version lands.
func (s *scenePainter) confetti() {
	f, cs, cam, p := s.f, s.cs, s.cam, s.p
	since := elapsed(s.now, f.ended)
	if f.still || !f.done || since >= confettiTime {
		return
	}
	t := float64(since) / float64(time.Second)
	colours := []ui.Color{cs.Primary, cs.PrimaryFixedDim, cs.Tertiary, cs.Secondary, cs.TertiaryContainer}
	outlines := [][]shapes.Cubic{shapes.ShapeCookie9.Cubics, shapes.ShapeClover4.Cubics, shapes.ShapeSunny.Cubics}
	// The same pieces for a task in every frame: a small generator seeded by its
	// number.
	seed := int64(f.parcel.Task)*7919 + 7
	random := func() float64 {
		seed = (seed*1103515245 + 12345) & (1<<31 - 1)
		return float64(seed) / (1 << 31)
	}
	for i := range 22 {
		angle, speed := random()*math.Pi*2, 0.8+random()*1.8
		vy := 1.2 + random()*1.9
		x := shelfX + math.Cos(angle)*speed*0.7*t
		y := 1.35 + vy*t - 2.1*t*t
		z := -0.1 + math.Sin(angle)*speed*0.5*t
		size := float32(0.12+random()*0.1) * cam.scale
		at := cam.at(x, y, z)
		colour := colours[i%len(colours)].Alpha(float32(clamp01((1.5 - t) * 1.6)))
		shapeAt(p, outlines[i%len(outlines)], at.x, at.y, size, t*5+angle, colour)
	}
}
