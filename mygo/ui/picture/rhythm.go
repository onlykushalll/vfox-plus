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

// The rhythm: a lane for each stage of an installation, down which notes fall to
// a line, where they burst into shapes. Notes fall in the lane of the stage that
// runs, faster while it downloads, and one more for each line that vfox says,
// which is written under the lanes.

import (
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/scene"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/shapes"
)

const (
	// noteFall is how long a note falls to the line, and noteBurst how long its
	// burst lasts.
	noteFall  = 900 * time.Millisecond
	noteBurst = 300 * time.Millisecond
	// A note falls every noteEvery while a stage runs, and every noteQuickly
	// while it downloads.
	noteEvery   = 650 * time.Millisecond
	noteQuickly = 320 * time.Millisecond
	// heldNotes is how many notes of what vfox said are kept.
	heldNotes = 8
)

// note is a line that vfox said, which falls in the lane of its stage.
type note struct {
	lane int
	born time.Time
}

// addNote is notes with n, without those that are over, and at most heldNotes.
func addNote(notes []note, n note) []note {
	notes = slices.DeleteFunc(slices.Clone(notes), func(old note) bool { return n.born.Sub(old.born) >= noteFall+noteBurst })
	// A line and its progress in one go are one note.
	if len(notes) > 0 && n.born.Sub(notes[len(notes)-1].born) < noteQuickly/2 {
		return notes
	}
	notes = append(notes, n)
	return notes[max(len(notes)-heldNotes, 0):]
}

// rhythm draws the rhythm.
func (s *painting) rhythm() {
	f, cs, p, r := s.f, s.cs, s.p, s.r
	top, bottom := (labelRoom+22)*f.text, 30+labelRoom*f.text
	space := min((r.W-32)/float32(stageCount), 112)
	lane := min(space*0.76, 76)
	first := r.X + r.W/2 - space*float32(stageCount-1)/2
	head, foot := r.Y+top, r.Y+r.H-bottom
	line := foot - 18
	for i := range stageCount {
		x := first + float32(i)*space
		on, over, bad := min(max(f.on[i], 0), 1), min(max(f.over[i], 0), 1), min(max(f.bad[i], 0), 1)
		ground := cs.SurfaceContainerLow
		colour := mix(ground, cs.Primary, 0.06+0.12*on)
		colour = mix(mix(colour, mix(ground, cs.Tertiary, 0.12), over), mix(ground, cs.Error, 0.18), bad)
		p.Fill(ui.Rect{X: x - lane/2, Y: head, W: lane, H: foot - head}, colour, kit.CornerLarge)
		col := cs.OnSurfaceVariant
		switch {
		case bad > 0.5:
			col = cs.Error
		case on > 0.5:
			col = cs.Primary
		case over > 0.5:
			col = cs.Tertiary
		}
		icon(p, s.stageIcon(i), x, foot+16, 17, col)
	}
	hit := cs.Primary
	switch {
	case f.failed:
		hit = cs.Error
	case f.done:
		hit = cs.Tertiary
	case f.cancelled || !f.running:
		hit = cs.Outline
	}
	from, to := first-lane/2-12, first+space*float32(stageCount-1)+lane/2+12
	p.Fill(ui.Rect{X: from, Y: line - 2, W: to - from, H: 4}, hit, 2)
	x := func(i int) float32 { return first + float32(min(max(i, 0), stageCount-1))*space }
	for _, n := range s.ambient() {
		s.fall(n, x(n.lane), head, line, lane-18, false)
	}
	for _, n := range f.notes {
		s.fall(n, x(n.lane), head, line, lane-10, true)
	}
	if f.failed {
		c := point{x(min(f.station, scene.StationUnpack)), line}
		scaled(p, c, min(max(f.errored, 0), 1), func() {
			shapeAt(p, shapes.ShapeSoftBurst.Cubics, c.x, c.y, 34, 0, cs.Error)
			icon(p, "error", c.x, c.y, 19, cs.OnError)
		})
	}
	s.burst(point{r.X + r.W/2, line}, min(r.W*0.3, 120))
	if !f.has {
		s.queued(r.X+r.W-12, r.Y+top/2+2)
		return
	}
	big := s.stageName()
	if f.running && f.station == scene.StationDownload && f.parcel.Progress != nil && f.spec.Words.Percent != nil {
		big = f.spec.Words.Percent(int(math.Round(float64(f.fill) * 100)))
	}
	col := cs.Primary
	switch {
	case f.failed:
		col = cs.Error
	case f.done:
		col = cs.Tertiary
	case f.cancelled:
		col = cs.OnSurfaceVariant
	}
	s.text(big, r.X+r.W-14, r.Y+top/2+2, 17, 800, col, 1)
	// The chip of those that wait is right of the middle, or, where the name of
	// the parcel needs the room, beside the stage at the end.
	bigWidth, _ := p.MeasureText(0, ui.Span{Text: big, Font: kit.UIFamilies, Size: 17 * f.text, Weight: 800})
	nameWidth, _ := p.MeasureText(0, ui.Span{Text: s.parcelName(), Font: kit.UIFamilies, Size: 12 * f.text, Weight: 700})
	at := r.X + r.W/2 + min(r.W*0.18, 90)
	if r.X+14+nameWidth > s.beside(at) {
		at = r.X + r.W - 14 - bigWidth - 10
	}
	s.textWithin(s.parcelName(), r.X+14, r.Y+top/2+2, 12, 700, cs.OnSurface, 0, r.X+14, s.beside(at))
	said := f.parcel.Line
	if f.failed && f.parcel.Error != "" {
		said = f.parcel.Error
	}
	if said != "" {
		s.mono(said, r.X+r.W/2, r.Y+r.H-labelRoom*f.text/2-4, cs.OnSurfaceVariant)
	}
	s.queued(at, r.Y+top/2+2)
}

// ambient are the notes that fall in the lane of the stage that runs, one every
// so often since it was reached; with less motion, a few where they are.
func (s *painting) ambient() []note {
	f := s.f
	if !f.running {
		return nil
	}
	every := noteEvery
	if f.station == scene.StationDownload {
		every = noteQuickly
	}
	since := f.since
	if since.IsZero() {
		since = time.Unix(0, 0)
	}
	var notes []note
	if f.still {
		for i := range 3 {
			notes = append(notes, note{lane: f.station, born: s.now.Add(-noteFall * time.Duration(i+1) / 4)})
		}
		return notes
	}
	age := s.now.Sub(since)
	for k := max(int((age-noteFall-noteBurst)/every), 0); time.Duration(k)*every <= age; k++ {
		notes = append(notes, note{lane: f.station, born: since.Add(time.Duration(k) * every)})
	}
	return notes
}

// fall draws a note that falls from head to the line in the lane at x, wide as
// width, and its burst once it hit; said ones, those of vfox's lines, are
// stronger.
func (s *painting) fall(n note, x, head, line, width float32, said bool) {
	f, cs, p := s.f, s.cs, s.p
	age := s.now.Sub(n.born)
	if f.still {
		if said {
			return
		}
	} else if age < 0 || age >= noteFall+noteBurst {
		return
	}
	colour := cs.Tertiary
	if n.lane == scene.StationDownload || said {
		colour = cs.Primary
	}
	height := float32(10)
	if said {
		height = 13
	}
	if age < noteFall {
		u := float32(age) / float32(noteFall)
		y := head + 8 + u*u*(line-head-8)
		strength := 0.35 + 0.65*u
		p.Fill(ui.Rect{X: x - width/2, Y: y - height/2, W: width, H: height}, mix(cs.SurfaceContainerLow, colour, strength), height/2)
		return
	}
	u := float32(age-noteFall) / float32(noteBurst)
	scaled(p, point{x, line}, (14+u*34)/48, func() {
		shapeAt(p, shapes.ShapeClover4.Cubics, x, line, 48, float64(u)*2, cs.PrimaryFixedDim.Alpha(1-u))
	})
}

// mono writes a line in the monospaced font, centred at (x, y) and cut to fit.
func (s *painting) mono(text string, x, y float32, col ui.Color) {
	span := ui.Span{Text: text, Font: kit.MonoFamilies, Size: 11 * s.f.text, Color: col}
	room := s.r.W - 32
	w, h := s.p.MeasureText(0, span)
	if w > room {
		runes := len([]rune(text))
		span.Text = shorten(text, max(int(float32(runes)*room/w)-1, 4))
		w, h = s.p.MeasureText(0, span)
	}
	s.p.RichText(x-w/2, y-h/2, 0, span)
}
