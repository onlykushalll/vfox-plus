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

// The loom: each installation weaves a row across the warp, the one that runs
// with its shuttle as far as it has come. The rows of those that ended keep what
// became of them: whole where it succeeded, broken where it failed, short where
// it was cancelled.

import (
	"math"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/scene"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/shapes"
)

const (
	// warpWidth is how far in dp the threads of the warp stand apart, and
	// breakWidth how many of them a broken row misses.
	warpWidth  = 13
	breakWidth = 4
	// rowHeight is the height of a woven row.
	rowHeight = 22
	// nameColumn is the room of the names of the rows beside the warp, where the
	// picture is wide.
	nameColumn = 124
)

// loom draws the loom.
func (s *painting) loom() {
	f, cs, p, r := s.f, s.cs, s.p, s.r
	top, bottom := 16*f.text, (labelRoom+20)*f.text
	left := float32(16)
	named := r.W >= narrowPicture
	if named {
		left += nameColumn * f.text
	}
	columns := max(int((r.W-left-16)/warpWidth), 8)
	x := r.X + left + (r.W-left-16-float32(columns)*warpWidth)/2
	// The rows, the oldest first, the one that is shown last.
	var rows []scene.Parcel
	if f.has {
		rows = slices.Clone(f.spec.Pipeline.Ended)
		rows = slices.DeleteFunc(rows, func(parcel scene.Parcel) bool { return parcel.Task == f.parcel.Task })
		slices.Reverse(rows)
		rows = append(rows, f.parcel)
	}
	room := r.H - top - bottom
	fit := max(int(room/rowHeight), 1)
	if len(rows) > fit {
		rows = rows[len(rows)-fit:]
	}
	thread := cs.Outline.Alpha(0.3)
	for c := range columns + 1 {
		p.Fill(ui.Rect{X: x + float32(c)*warpWidth - 0.5, Y: r.Y + top - 6, W: 1, H: room + 12}, thread, 0.5)
	}
	// The rows in the middle of the warp.
	start := r.Y + top + (room-float32(len(rows))*rowHeight)/2
	for i, parcel := range rows {
		y := start + float32(i)*rowHeight
		shown := i == len(rows)-1 && f.has
		s.row(parcel, shown, x, y, rowHeight, columns)
		if named {
			col, weight := cs.OnSurfaceVariant, 500
			if shown {
				col, weight = cs.OnSurface, 700
			}
			s.text(shorten(parcel.Sdk+" "+parcel.Version, 20), x-10, y+rowHeight/2, 10.5, weight, col, 1)
		}
	}
	s.queued(r.X+r.W-12, r.Y+r.H-bottom/2-2)
	if f.has {
		s.textWithin(s.parcelName()+" · "+s.stageName(), r.X+r.W/2, r.Y+r.H-bottom/2-2, 12, 600, cs.OnSurface, 0.5, r.X+8, s.beside(r.X+r.W-12))
	}
}

// row weaves the row of a parcel at (x, y), height high: the shown one as far as
// it has come with its shuttle, the others as they ended.
func (s *painting) row(parcel scene.Parcel, shown bool, x, y, height float32, columns int) {
	f, cs, p := s.f, s.cs, s.p
	front := float32(parcel.Front())
	if shown {
		switch {
		case f.done:
			// The last threads go in as the installation ends.
			front = max(f.fillFront(), front*min(max(f.over[scene.StationDone], 0), 1))
		case f.running:
			front = f.fillFront()
		}
	}
	woven := int(math.Round(float64(front) * float64(columns)))
	accent := rowColour(cs, parcel)
	ground := cs.SurfaceContainerLow
	failed := parcel.Status == scene.StatusFailed
	gap := -1
	if failed {
		gap = min(max(woven, 2), columns-breakWidth-1)
		woven = gap
	}
	inner := min(height-6, warpWidth-3)
	for c := range columns {
		lift := float32(0)
		strength := float32(0.62)
		if (c+parcel.Task)%2 == 0 {
			lift, strength = 1.5, 0.95
		}
		col := mix(ground, accent, strength)
		switch {
		case c < woven:
		case failed && c >= gap+breakWidth:
			// The threads past the break hang loose.
			col = mix(ground, cs.Error, 0.14)
		default:
			continue
		}
		p.Fill(ui.Rect{X: x + float32(c)*warpWidth + 0.5, Y: y + (height-inner)/2 - 0.75 + lift, W: warpWidth - 1, H: inner}, col, inner/2)
	}
	if failed {
		c := point{x + (float32(gap)+breakWidth/2)*warpWidth, y + height/2}
		shapeAt(p, shapes.ShapeSoftBurst.Cubics, c.x, c.y, height*1.05, 0, cs.Error)
		icon(p, "error", c.x, c.y, height*0.62, cs.OnError)
	}
	if shown && f.running {
		s.shuttle(point{x + min(front*float32(columns), float32(columns))*warpWidth + 12, y + height/2}, height)
	}
	if shown && f.done {
		s.burst(point{x + float32(columns)*warpWidth, y + height/2}, 70)
	}
}

// fillFront is how far the water of the installation that runs has come, as
// Parcel.Front says it, with the download on its spring.
func (f *frame) fillFront() float32 {
	parcel := f.parcel
	if parcel.Station() == scene.StationDownload {
		progress := float64(f.fill)
		parcel.Progress = &progress
	}
	return float32(parcel.Front())
}

// shuttle draws the shuttle of the loom at c, which bobs as it weaves.
func (s *painting) shuttle(c point, height float32) {
	f, cs, p := s.f, s.cs, s.p
	c.y += float32(math.Sin(s.spin*9)) * 2
	w, h := max(height*1.9, 30), max(height, 15)
	box := ui.Rect{X: c.x - w/2, Y: c.y - h/2, W: w, H: h}
	p.Shadow(box, h/2, 0, 2, 6, 0, black.Alpha(0.2))
	p.Fill(box, cs.OnPrimaryContainer, h/2)
	shapeAt(p, kit.DecorativeShape(f.parcel.Sdk).Cubics, c.x, c.y, h*0.74, s.spin*3, cs.PrimaryContainer)
}

// rowColour is the colour of the threads of a parcel: that of its plugin, or of
// what became of it.
func rowColour(cs *kit.Palette, parcel scene.Parcel) ui.Color {
	switch parcel.Status {
	case scene.StatusFailed:
		return cs.Error
	case scene.StatusCancelled:
		return cs.Outline
	}
	return accentOf(cs, parcel.Sdk)
}

// accentOf is the colour of a plugin over a ground, from the colours of its
// avatar.
func accentOf(cs *kit.Palette, sdk string) ui.Color {
	switch background, _ := kit.AvatarColors(cs, sdk); background {
	case cs.Secondary:
		return cs.Secondary
	case cs.TertiaryContainer:
		return cs.Tertiary
	}
	return cs.Primary
}
