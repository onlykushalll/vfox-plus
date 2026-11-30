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

// The locks, which speak the language of the river map: the installation is a boat
// that goes through four locks, one for each stage, whose water rises as the
// stage goes on, in the download as far as it has come. Each gate lowers as the
// stage is over, and the boat ends in the reservoir of the versions. Where it
// failed, it sinks.

import (
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/scene"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

const (
	// locks are the stages that have one: all but the last.
	locks = int(scene.StationDone)
	// gateWidth is how wide a gate is, in dp.
	gateWidth = 8
	// sinkTime is how long the boat of a failure sinks.
	sinkTime = 900 * time.Millisecond
)

// lockRise is how high the water of the lock of stage j stands, from 0 to 1: full
// once the stage is over, and while it goes on as far as it has come, which the
// download says; the others rise as time goes on.
func (s *painting) lockRise(j int) float32 {
	f := s.f
	current := max(f.on[j], f.bad[j])
	rise := float32(0)
	if current > 0 {
		switch {
		case j == scene.StationDownload:
			rise = f.fill
		case f.still || f.since.IsZero():
			rise = 0.5
		default:
			since := s.sinceStage()
			if f.failed {
				since = f.ended.Sub(f.since).Seconds()
			}
			rise = float32(1 - math.Exp(-max(since, 0)/2.5))
		}
	}
	return max(min(f.over[j], 1), rise*min(current, 1))
}

// locks draws the locks.
func (s *painting) locks() {
	f, cs, p, r := s.f, s.cs, s.p, s.r
	reservoir := min(max(r.W*0.15, 64), 112)
	left := r.X + 16
	width := (r.W - 16 - reservoir - 26) / float32(locks)
	// Where there is room, the stages have their names under their icons.
	named := width >= 88*f.text
	top, bottom := (labelRoom+16)*f.text, float32(32)
	if named {
		bottom += labelRoom * f.text
	}
	floor := r.Y + r.H - bottom
	highest := floor - r.Y - top - 42
	level := func(j int) float32 { return 10 + s.lockRise(j)*highest*0.78 }
	// The water, behind the gates.
	for j := range locks {
		x := left + float32(j)*width
		ground := cs.SurfaceContainerLow
		colour := mix(ground, cs.Primary, 0.16)
		switch {
		case f.bad[j] > 0.5:
			colour = mix(ground, cs.Error, 0.3)
		case f.on[j] > 0.5:
			colour = mix(ground, cs.Primary, 0.45)
		case f.over[j] > 0.5:
			colour = mix(ground, cs.Tertiary, 0.32)
		}
		amplitude := float32(1)
		if f.on[j] > 0.5 {
			amplitude = 2.6
		}
		if f.still {
			amplitude = 0
		}
		area := ui.Rect{X: x + gateWidth/2, Y: floor - highest - 14, W: width - gateWidth, H: highest + 14}
		s.liquid(area, area.H-level(j), amplitude, colour)
	}
	// The gates: the walls at the start of the first lock, and after each lock one
	// that lowers as its stage is over.
	wall := mix(cs.OutlineVariant, cs.Outline, 0.45)
	roundedBar(p, point{left, floor - highest*0.45}, point{left, floor}, gateWidth-2, wall)
	for j := range locks {
		x := left + float32(j+1)*width
		open := min(max(f.over[j], 0), 1)
		height := (highest+14)*(1-open) + 12*open
		colour := mix(wall, cs.Tertiary, open)
		if j == min(f.station, locks-1) && f.failed {
			colour = mix(wall, cs.Error, f.bad[j])
		}
		p.Fill(ui.Rect{X: x - gateWidth/2, Y: floor - height, W: gateWidth, H: height + 2}, colour, gateWidth/2)
		p.Fill(ui.Rect{X: x - gateWidth, Y: floor - height - 3, W: gateWidth * 2, H: 7}, colour, 3.5)
	}
	p.Fill(ui.Rect{X: left - 8, Y: floor, W: float32(locks)*width + 16, H: 6}, cs.OutlineVariant, 3)
	// The reservoir of the versions.
	box := ui.Rect{X: left + float32(locks)*width + 14, Y: floor - highest*0.9, W: r.X + r.W - 12 - (left + float32(locks)*width + 14), H: highest*0.9 + 6}
	p.Fill(box, mix(cs.SurfaceContainerLow, cs.Tertiary, 0.2), kit.CornerLarge)
	s.reservoir(box)
	// The stages under their locks.
	for j := range locks {
		x := left + (float32(j)+0.5)*width
		col := cs.OnSurfaceVariant
		switch {
		case f.bad[j] > 0.5:
			col = cs.Error
		case f.on[j] > 0.5:
			col = cs.Primary
		case f.over[j] > 0.5:
			col = cs.Tertiary
		}
		icon(p, s.stageIcon(j), x, floor+19, 16, col)
		if named {
			s.text(f.spec.Words.Names[j], x, floor+30+labelRoom*f.text/2, 11, 500, col, 0.5)
		}
	}
	if f.has {
		s.boat(left, width, floor, level, box)
		s.textWithin(s.parcelName()+" · "+s.stageName(), r.X+r.W/2, r.Y+top/2+2, 12, 700, cs.OnSurface, 0.5, r.X+8, s.beside(r.X+r.W-12))
	}
	s.queued(r.X+r.W-12, r.Y+top/2+2)
	s.burst(point{box.X + box.W/2, box.Y + 8}, 80)
}

// reservoir draws the versions that are installed, the newest on top.
func (s *painting) reservoir(box ui.Rect) {
	f, cs, p := s.f, s.cs, s.p
	versions := slices.DeleteFunc(slices.Clone(f.spec.Pipeline.Ended), func(parcel scene.Parcel) bool {
		return parcel.Status != scene.StatusSucceeded || f.done && parcel.Task == f.parcel.Task
	})
	if f.done && f.over[scene.StationDone] > 0.3 {
		versions = append([]scene.Parcel{f.parcel}, versions...)
	}
	height := 22 * f.text
	n := min(len(versions), max(int((box.H-10)/(height+4)), 0))
	for i, parcel := range versions[:n] {
		y := box.Y + box.H - 8 - float32(n-i)*(height+4) + 4
		pill := ui.Rect{X: box.X + 6, Y: y, W: box.W - 12, H: height}
		background, foreground := cs.TertiaryContainer, cs.OnTertiaryContainer
		if f.done && parcel.Task == f.parcel.Task {
			background, foreground = cs.Tertiary, cs.OnTertiary
		}
		p.Fill(pill, background, height/2)
		p.Clip(pill, height/2, func() {
			label(p, shorten(parcel.Version, max(int((box.W-16)/(6.4*f.text)), 4)), pill.X+pill.W/2, pill.Y+pill.H/2, 10.5*f.text, 700, foreground)
		})
	}
	if f.spec.Shelf != "" {
		s.text(f.spec.Shelf, box.X+box.W/2, box.Y-10*f.text, 11, 600, cs.OnSurfaceVariant, 0.5)
	}
}

// boat draws the boat of the installation on the water where it has got to, and
// in the reservoir once it succeeded; where it failed, it sinks.
func (s *painting) boat(left, width, floor float32, level func(int) float32, box ui.Rect) {
	f, cs, p := s.f, s.cs, s.p
	at := min(max(f.at, 0), float32(locks))
	// Within its lock, it goes on as the stage does.
	j := min(int(at), locks-1)
	along := 0.28 + 0.44*s.lockRise(j)
	if f.done {
		along = 0.5
	}
	x := left + (min(at, float32(locks-1))+along)*width
	water := func(j int) float32 { return floor - level(j) }
	y := water(j)
	if next := int(math.Ceil(float64(at))); next != j && next < locks {
		// Between two locks, as it passes the gate.
		t := at - float32(j)
		y = water(j)*(1-t) + water(next)*t
	}
	y -= 8
	alpha := float32(1)
	if f.done {
		// Into the reservoir.
		t := min(max(f.over[scene.StationDone], 0), 1)
		x = x*(1-t) + (box.X+box.W/2)*t
		y = y*(1-t) + (box.Y+14)*t
		alpha = min(max(1-(t-0.6)*2.5, 0), 1)
		if alpha < 0.02 {
			return
		}
	}
	if f.failed {
		sunk := float32(1)
		if !f.still {
			sunk = float32(smooth(float64(elapsed(s.now, f.ended)) / float64(sinkTime)))
		}
		y += (floor - 14 - y) * sunk
	}
	sway := math.Sin(s.spin*2.2) * 0.2
	if f.failed {
		sway = 0.45
	}
	hull := mix(cs.OnPrimaryContainer, cs.Error, f.errored)
	body := ui.Rect{X: x - 22, Y: y, W: 44, H: 15}
	p.Fill(body, hull.Alpha(alpha), 7.5)
	s.avatar(f.parcel.Sdk, point{x, y - 9}, 24, sway, alpha)
}
