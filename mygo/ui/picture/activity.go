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

// The picture of the installations on their way, in the mode that the person
// chooses: a conveyor (conveyor.go), an orbit (orbit.go), a loom (loom.go),
// locks (locks.go) or a rhythm (rhythm.go). Every mode shows the same: the
// installation that runs, or else the one that ended last, at the stage that
// vfox said it reached, with how far its download has come and how many wait.
// What moves moves only while something runs, or for a moment after it ended; at
// rest nothing is drawn again, and with less motion nothing moves.

import (
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/scene"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/shapes"
)

// Mode is a way to picture the installations on their way.
type Mode string

// The modes of the picture of the installations.
const (
	ModeConveyor Mode = "conveyor"
	ModeOrbit    Mode = "orbit"
	ModeLoom     Mode = "loom"
	ModeLocks    Mode = "locks"
	ModeRhythm   Mode = "rhythm"
)

// Modes are the modes, in the order that a choice offers them.
var Modes = [...]Mode{ModeConveyor, ModeOrbit, ModeLoom, ModeLocks, ModeRhythm}

// ParseMode is the mode of that name, or the conveyor where there is none.
func ParseMode(name string) Mode {
	for _, mode := range Modes {
		if string(mode) == name {
			return mode
		}
	}
	return ModeConveyor
}

// stageCount is how many stages an installation has: those of the stations of the
// conveyor and its end.
const stageCount = scene.StationDone + 1

// stageIcons are the icons of the stages.
var stageIcons = [stageCount]string{"search", "install", "verified", "unpack", "succeeded"}

const (
	// failedTime is how long a failure moves, and doneTime how long the
	// celebration of an installation that succeeded does.
	failedTime = binDelay + binTime
	doneTime   = confettiTime
	// labelRoom is the room in dp of a line of a picture, before its text scales
	// it.
	labelRoom = 18
)

// ActivitySpec describes the picture of the installations on their way.
type ActivitySpec struct {
	// ID identifies the picture among its siblings between builds.
	ID string
	// Mode is how the picture shows them; the conveyor by default.
	Mode Mode
	// Pipeline is what the picture shows.
	Pipeline scene.Pipeline
	// Words name the stages, and write how far a download has come.
	Words StageWords
	// Queued says how many installations wait.
	Queued func(int) string
	// Shelf names where the versions that are installed are.
	Shelf string
	// Description names the picture for assistive technology.
	Description string
	// OnClick runs when the picture is clicked.
	OnClick func()
	// Height is the height of the picture in dp; 300 by default, and 260 where it
	// is narrow.
	Height float32
	// Sideways turns the conveyor sideways only, as a finger drags it, so that a
	// swipe up or down on it scrolls what holds it.
	Sideways bool
}

// activityState is what the picture remembers between frames.
type activityState struct {
	task    int
	station int
	status  string
	// since is when the parcel reached its station, and ended when its task
	// ended; zero for what happened before the picture was first drawn, whose
	// motion is over.
	since, ended time.Time
	seen         bool
	turn         turn
	// line and progress are what vfox said last, whose changes the rhythm shows
	// as notes.
	line     string
	progress float64
	notes    []note
}

// frame is what one painting of the picture draws: the installation, the places
// on their springs and the time.
type frame struct {
	spec                             ActivitySpec
	parcel                           scene.Parcel
	has                              bool
	station                          int
	failed, done, cancelled, running bool
	// The springs: how far the download has come, how far the parcel failed, the
	// station it is at, and for each stage whether it runs, is over or failed.
	fill, errored, at float32
	on, over, bad     [stageCount]float32
	// Those of the conveyor.
	x, lid, gone, tile, yaw float32
	// text scales the text of the picture.
	text float32
	// since and ended are the moments of the state; still stops what moves with
	// the time.
	since, ended time.Time
	still        bool
	notes        []note
	// painting is told each frame that the picture asks to be painted again
	// (kit.Env.PaintsAgain).
	painting func()
}

// Activity is the picture of the installations on their way: the conveyor, which
// turns when it is dragged, or one of the other modes.
func Activity(k kit.Ctx, s ActivitySpec) ui.Element {
	s.Mode = ParseMode(string(s.Mode))
	// Each mode has its own element, so that what one remembers is no other's.
	k.Key(s.ID + " " + string(s.Mode))
	el := canvas(k).FillWidth().Focusable().FocusRing(false).Label(s.Description)
	switch {
	case s.Mode == ModeConveyor:
		el.Cursor(ui.CursorGrab)
	case s.OnClick != nil:
		el.Cursor(ui.CursorPointer)
	}
	memory := ui.Local(el, "activity", func() activityState { return activityState{} })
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
		*memory = activityState{task: parcel.Task, station: station, status: parcel.Status, seen: true, turn: memory.turn,
			line: parcel.Line, progress: progressOf(parcel)}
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
	if has && parcel.Active() && (parcel.Line != memory.line || progressOf(parcel) != memory.progress) {
		memory.line, memory.progress = parcel.Line, progressOf(parcel)
		memory.notes = addNote(memory.notes, note{lane: station, born: now})
	}

	theme := k.Theme()
	still := theme.Still(k.Preferences().ReduceMotion)
	spatial, effects := theme.Motion.SlowSpatial.Anim(), theme.Motion.DefaultEffects.Anim()
	f := &frame{
		spec: s, parcel: parcel, has: has, station: station, since: memory.since, ended: memory.ended, still: still, text: textScale(k),
		notes:     memory.notes,
		painting:  k.Env.PaintsAgain,
		failed:    has && parcel.Status == scene.StatusFailed,
		done:      has && parcel.Status == scene.StatusSucceeded,
		cancelled: has && parcel.Status == scene.StatusCancelled,
		running:   has && parcel.Status == scene.StatusRunning,
	}
	progress := float32(0)
	switch {
	case !has:
	case station > scene.StationDownload && !f.failed:
		progress = 1
	case parcel.Progress != nil:
		progress = float32(*parcel.Progress)
	}
	if next {
		// Another parcel starts at the queue, closed and empty, rather than where
		// the one before it ended.
		el.Jump("x", float32(queueX))
		for _, key := range []string{"fill", "lid", "gone", "errored", "tile", "at"} {
			el.Jump(key, 0)
		}
	}
	f.fill = el.AnimateTo("fill", progress, effects)
	f.errored = el.AnimateTo("errored", kit.Flag(f.failed), effects)
	f.at = el.AnimateTo("at", float32(station), spatial)
	for i := range stageCount {
		key := string(rune('0' + i))
		running := f.running && i == station
		f.on[i] = el.AnimateTo("on"+key, kit.Flag(running), theme.Motion.FastSpatial.Anim())
		f.over[i] = el.AnimateTo("over"+key, kit.Flag(has && (f.done || i < station)), theme.Motion.FastSpatial.Anim())
		f.bad[i] = el.AnimateTo("bad"+key, kit.Flag(f.failed && i == min(station, scene.StationUnpack)), theme.Motion.FastSpatial.Anim())
	}
	if s.Mode == ModeConveyor {
		target := queueX
		switch {
		case has && f.done:
			target = stationX[3]
		case has:
			target = stationX[min(station, 3)]
		}
		f.x = el.AnimateTo("x", float32(target), spatial)
		f.lid = el.AnimateTo("lid", kit.Flag(station >= scene.StationUnpack && !f.failed), theme.Motion.DefaultSpatial.Anim())
		f.gone = el.AnimateTo("gone", kit.Flag(f.done), theme.Motion.DefaultSpatial.Anim())
		f.tile = el.AnimateTo("tile", kit.Flag(f.done), theme.Motion.FastSpatial.Anim())
		f.yaw, _ = memory.turn.follow(k, el, turnLimits{yaw: yawRange}, s.Sideways)
		if memory.turn.clicked(el) && s.OnClick != nil {
			s.OnClick()
		}
	} else if el.Clicked() && s.OnClick != nil {
		s.OnClick()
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

// progressOf is how far the download of a parcel has come, or -1 before vfox
// said.
func progressOf(p scene.Parcel) float64 {
	if p.Progress == nil {
		return -1
	}
	return *p.Progress
}

// painting is what the modes draw with: the frame, the painter and the time.
type painting struct {
	f   *frame
	p   *ui.Painter
	r   ui.Rect
	cs  *kit.Palette
	now time.Time
	// spin is the clock of what moves while the parcel runs, in seconds.
	spin float64
}

func (f *frame) draw(p *ui.Painter, r ui.Rect, cs *kit.Palette) {
	now := p.Now()
	spin := 0.0
	if !f.still && f.running {
		spin = float64(now.UnixMilli()%100000) / 1000
	}
	s := &painting{f: f, p: p, r: r, cs: cs, now: now, spin: spin}
	p.Clip(r, kit.CornerExtraLarge, func() {
		p.Fill(r, cs.SurfaceContainerLow, 0)
		switch f.spec.Mode {
		case ModeOrbit:
			s.orbit()
		case ModeLoom:
			s.loom()
		case ModeLocks:
			s.locks()
		case ModeRhythm:
			s.rhythm()
		default:
			s.conveyor()
		}
	})
	if !f.still && s.moving() {
		p.AnimationFrameRate(30)
		f.painting()
	}
}

// moving reports whether something moves with the time: what runs, and the
// motions that end by themselves, such as the notes of the rhythm that still fall.
func (s *painting) moving() bool {
	f := s.f
	if f.running {
		return true
	}
	if f.spec.Mode == ModeRhythm && slices.ContainsFunc(f.notes, func(n note) bool { return s.now.Sub(n.born) < noteFall+noteBurst }) {
		return true
	}
	if f.failed && elapsed(s.now, f.ended) < failedTime {
		return true
	}
	return f.done && elapsed(s.now, f.ended) < doneTime
}

// stageName is the name of the stage that the parcel is at, with how far its
// download has come, or what became of it.
func (s *painting) stageName() string {
	f := s.f
	words := f.spec.Words
	switch {
	case f.failed:
		return words.Failed
	case f.cancelled:
		return words.Cancelled
	case f.done:
		return words.Names[scene.StationDone]
	case !f.running:
		return words.Names[scene.StationResolve]
	}
	name := words.Names[min(f.station, scene.StationDone)]
	if f.station == scene.StationDownload && f.parcel.Progress != nil && words.Percent != nil {
		name += " " + words.Percent(int(math.Round(float64(f.fill)*100)))
	}
	return name
}

// parcelName is what the parcel holds: the plugin and the version.
func (s *painting) parcelName() string { return s.f.parcel.Sdk + " " + s.f.parcel.Version }

// stateColours are the colours of the parcel by what became of it.
func (s *painting) stateColours() (background, foreground ui.Color) {
	cs, f := s.cs, s.f
	switch {
	case f.failed:
		return cs.ErrorContainer, cs.OnErrorContainer
	case f.done:
		return cs.TertiaryContainer, cs.OnTertiaryContainer
	case f.cancelled:
		return cs.SurfaceContainerHighest, cs.OnSurfaceVariant
	}
	return cs.PrimaryContainer, cs.OnPrimaryContainer
}

// stageColours are the colours of the sign of stage i, as the stations of the
// conveyor have them.
func (s *painting) stageColours(i int) (background, foreground ui.Color) {
	cs, f := s.cs, s.f
	on, over, bad := f.on[i], f.over[i], f.bad[i]
	background = mix(mix(mix(cs.SurfaceContainerHighest, cs.Primary, on), cs.TertiaryContainer, over), cs.ErrorContainer, bad)
	foreground = mix(mix(mix(cs.OnSurfaceVariant, cs.OnPrimary, on), cs.OnTertiaryContainer, over), cs.OnErrorContainer, bad)
	return background, foreground
}

// stageIcon is the icon of the sign of stage i: that of the stage, a check once it
// is over and an error where it failed.
func (s *painting) stageIcon(i int) string {
	switch {
	case s.f.bad[i] > 0.5:
		return "error"
	case s.f.over[i] > 0.5:
		return "check"
	}
	return stageIcons[i]
}

// text writes text at (x, y), aligned by align (0 starts there, 0.5 is centred, 1
// ends there), within the picture, cut to its width.
func (s *painting) text(text string, x, y, size float32, weight int, col ui.Color, align float32) {
	s.textWithin(text, x, y, size, weight, col, align, s.r.X+8, s.r.X+s.r.W-8)
}

// textWithin is text kept between left and right, such as beside the chip of the
// installations that wait.
func (s *painting) textWithin(text string, x, y, size float32, weight int, col ui.Color, align, left, right float32) {
	span := ui.Span{Text: text, Font: kit.UIFamilies, Size: size * s.f.text, Weight: weight, Color: col}
	w, h := s.p.MeasureText(0, span)
	for w > right-left && len([]rune(span.Text)) > 4 {
		span.Text = shorten(text, len([]rune(span.Text))-2)
		w, h = s.p.MeasureText(0, span)
	}
	x = max(min(x-w*align, right-w), left)
	s.p.RichText(x, y-h/2, 0, span)
}

// queuedChip is what the chip of the installations that wait says, and its size;
// none without any.
func (s *painting) queuedChip() (span ui.Span, size, text ui.Rect, ok bool) {
	n := len(s.f.spec.Pipeline.Queue)
	if n == 0 || s.f.spec.Queued == nil {
		return span, size, text, false
	}
	span = ui.Span{Text: s.f.spec.Queued(n), Font: kit.UIFamilies, Size: 11 * s.f.text, Weight: 600, Color: s.cs.OnSurfaceVariant}
	w, h := s.p.MeasureText(0, span)
	return span, ui.Rect{W: w + 18*s.f.text, H: max(h, 23*s.f.text)}, ui.Rect{W: w, H: h}, true
}

// beside is where text beside the chip of the installations that wait, which
// ends at x, has to end: before it, or at x without a chip.
func (s *painting) beside(x float32) float32 {
	if _, size, _, ok := s.queuedChip(); ok {
		return x - size.W - 8
	}
	return x
}

// queued writes how many installations wait, in a chip that ends at x.
func (s *painting) queued(x, y float32) {
	span, size, text, ok := s.queuedChip()
	if !ok {
		return
	}
	box := ui.Rect{X: x - size.W, Y: y - size.H/2, W: size.W, H: size.H}
	s.p.Fill(box, s.cs.SurfaceContainerHigh, size.H/2)
	s.p.RichText(box.X+(size.W-text.W)/2, y-text.H/2, 0, span)
}

// avatar draws the shape of a plugin with its initial, size dp wide at c.
func (s *painting) avatar(sdk string, c point, size float32, turned float64, alpha float32) {
	s.grownAvatar(sdk, c, size, 1, turned, alpha)
}

// grownAvatar is avatar with its shape grown by k and its initial as at size: an
// initial that grows and shrinks, as in every frame of a ring of those that wait,
// would be a font of its own at every size (see atlas.node).
func (s *painting) grownAvatar(sdk string, c point, size, k float32, turned float64, alpha float32) {
	// Text of no opacity at all would take the colour of the theme instead.
	if size < 1 || alpha < 0.02 {
		return
	}
	background, foreground := kit.AvatarColors(s.cs, sdk)
	scaled(s.p, c, k, func() { shapeAt(s.p, kit.DecorativeShape(sdk).Cubics, c.x, c.y, size, turned, background.Alpha(alpha)) })
	label(s.p, kit.Initial(sdk), c.x, c.y, size*(kit.InitialScale(sdk)+0.03), 800, foreground.Alpha(alpha))
}

// since is the time in seconds since the parcel reached its stage, and a long
// time where it did before the picture was drawn.
func (s *painting) sinceStage() float64 { return elapsed(s.now, s.f.since).Seconds() }

// burst throws shapes from c as an installation succeeds, as confetti does.
func (s *painting) burst(c point, reach float32) {
	f := s.f
	since := elapsed(s.now, f.ended)
	if f.still || !f.done || since >= confettiTime {
		return
	}
	cs, p := s.cs, s.p
	t := float64(since) / float64(time.Second)
	colours := []ui.Color{cs.Primary, cs.PrimaryFixedDim, cs.Tertiary, cs.Secondary, cs.TertiaryContainer}
	outlines := [][]shapes.Cubic{shapes.ShapeCookie9.Cubics, shapes.ShapeClover4.Cubics, shapes.ShapeSunny.Cubics}
	random := seeded(f.parcel.Task)
	for i := range 18 {
		angle, speed := random()*math.Pi*2, 0.5+random()*0.7
		d := float64(reach) * speed * (1 - math.Pow(1-min(t/0.9, 1), 3))
		x := c.x + float32(math.Cos(angle)*d)
		y := c.y + float32(math.Sin(angle)*d+float64(reach)*0.35*t*t)
		size := float32(6 + random()*7)
		alpha := float32(clamp01((1.5 - t) * 1.6))
		shapeAt(p, outlines[i%len(outlines)], x, y, size, t*5+angle, colours[i%len(colours)].Alpha(alpha))
	}
}

// seeded is a small generator of numbers from 0 to 1, the same for a task in
// every frame.
func seeded(task int) func() float64 {
	seed := int64(task)*7919 + 7
	return func() float64 {
		seed = (seed*1103515245 + 12345) & (1<<31 - 1)
		return float64(seed) / (1 << 31)
	}
}

// liquid fills r below level, from its top, with a wave of the amplitude along
// its surface: without masks in strips with the wave along their tops, as a path
// would take a new mask of the glyph atlas at every frame.
func (s *painting) liquid(r ui.Rect, level, amplitude float32, colour ui.Color) {
	p := s.p
	wave := func(u float32) point {
		return point{r.X + u, r.Y + level + float32(math.Sin(float64(u)*0.09+s.spin*6))*amplitude}
	}
	if maskless(p) {
		for u := float32(0); u < r.W; u += waveStep {
			top := wave(u + waveStep/2).y
			p.Fill(ui.Rect{X: r.X + u, Y: top, W: min(waveStep+0.5, r.W-u), H: r.Y + r.H - top}, colour, 0)
			segment(p, wave(u), wave(min(u+waveStep, r.W)), 2, colour)
		}
		return
	}
	var path ui.Path
	path.MoveTo(r.X, r.Y+r.H)
	for u := float32(0); u < r.W+3; u += 3 {
		at := wave(min(u, r.W))
		path.LineTo(at.x, at.y)
	}
	path.LineTo(r.X+r.W, r.Y+r.H)
	path.Close()
	p.FillPath(&path, colour)
}

// ring is the wavy ring of the download around at: without masks bars of one
// colour mixed over the ground, for the same reason as the liquid.
func (s *painting) ring(at point, radius float32, progress float64, alpha float32) {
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

// roundedBar fills the bar from a to b of width w with round ends, upright where
// it is level or upright, which costs less than a turned one.
func roundedBar(p *ui.Painter, a, b point, w float32, col ui.Color) {
	switch {
	case col.A == 0:
	case a.y == b.y || a.x == b.x:
		x0, x1 := min(a.x, b.x), max(a.x, b.x)
		y0, y1 := min(a.y, b.y), max(a.y, b.y)
		p.Fill(ui.Rect{X: x0 - w/2, Y: y0 - w/2, W: x1 - x0 + w, H: y1 - y0 + w}, col, w/2)
	default:
		bar(p, a, b, w, col)
	}
}
