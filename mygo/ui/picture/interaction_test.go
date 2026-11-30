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

package picture_test

import (
	"fmt"
	"image"
	"testing"
	"time"

	mui "github.com/egoist/mygo/ui"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/scene"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	layout "github.com/version-fox/vfox-plus/mygo/state/scene"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/picture"
)

// The arrows reach every node of a map, whose planes with many nodes have rows,
// also those of a crowded map.
func TestTheArrowsReachEveryNode(t *testing.T) {
	for _, plugins := range []int{8, 12, 13, 30} {
		var installed []core.InstalledSdk
		for i := range plugins {
			name := fmt.Sprintf("sdk%02d", i)
			installed = append(installed, core.InstalledSdk{Name: name, Versions: []string{"1.0.0"}, Current: "1.0.0", HasCurrent: true})
		}
		m := layout.NewMap(installed, nil, nil)
		h := drawAtlas(t, 900, 400, false, true, m)
		h.tester.Key(0, mui.KeyTab)
		h.advance(100 * time.Millisecond)
		press := func(key mui.Key, times int) {
			for range times {
				h.tester.Key(0, key)
				h.tester.Frame()
				h.tester.Key(0, mui.KeyEnter)
				h.tester.Frame()
			}
		}
		// Each row, counted from the front, from its first node on the left to its
		// last on the right; a map that is not crowded has a row in each plane.
		for row := range 8 {
			press(mui.KeyDown, 8)
			press(mui.KeyUp, row)
			press(mui.KeyLeft, len(m.Nodes))
			press(mui.KeyRight, len(m.Nodes))
		}
		opened := map[string]bool{}
		for _, id := range h.opened {
			opened[id] = true
		}
		shown := m
		if m.Crowded(false) {
			shown = m.Merged()
		}
		for _, n := range shown.Nodes {
			if !opened[n.ID] {
				t.Errorf("%d plugins: the arrows never reach %s", plugins, n.ID)
			}
		}
	}
}

// An arrow shows the node that it moves to, also where a press gave the map the
// keyboard.
func TestAnArrowShowsItsNodeAfterAPress(t *testing.T) {
	h := drawAtlas(t, 900, 400, false, true, exampleMap())
	box := h.box()
	h.tester.ClickAt(box.X+box.W-6, box.Y+6)
	h.tester.Move(box.X+box.W-6, box.Y+6)
	h.advance(time.Second)
	before := h.picture("atlas-pressed")
	h.tester.Key(0, mui.KeyDown)
	h.advance(time.Second)
	if differs(before, h.picture("atlas-arrow")) == 0 {
		t.Error("the arrow shows nothing")
	}
}

// A drag that leaves the picture goes on: it turns on once let go outside, and
// coming back it is no click.
func TestADragThatLeavesThePictureGoesOn(t *testing.T) {
	clicks := 0
	show := func() *drawing {
		return draw(t, 900, 500, false, false, func(k kit.Ctx) {
			spec := conveyorSpec(scene.Pipeline{})
			spec.OnClick = func() { clicks++ }
			picture.Activity(k, spec)
		})
	}
	flick := func(pause bool) *drawing {
		d := show()
		d.advance(time.Second)
		d.tester.Press(450, 270)
		for step := 1; step <= 4; step++ {
			d.tester.Move(450+float32(step)*15, 270+float32(step)*15)
			d.tester.Advance(16 * time.Millisecond)
		}
		if pause {
			d.advance(500 * time.Millisecond)
		}
		d.tester.Release(510, 330)
		d.advance(3 * time.Second)
		return d
	}
	if differs(flick(true).picture("drag-stopped"), flick(false).picture("drag-flung")) == 0 {
		t.Error("a flick that is let go outside does not go on")
	}
	d := show()
	d.advance(time.Second)
	clicks = 0
	d.tester.Press(450, 270)
	for _, y := range []float32{285, 320, 340, 320, 299} {
		d.tester.Move(520, y)
		d.tester.Advance(16 * time.Millisecond)
	}
	d.tester.Release(520, 299)
	d.advance(time.Second)
	if clicks != 0 {
		t.Errorf("a drag that came back clicked %d times", clicks)
	}
}

// The beam scans a parcel that was being verified when the picture appeared.
func TestTheBeamScansAParcelThatWasThere(t *testing.T) {
	spec := conveyorSpec(scene.Pipeline{Current: ptr(parcel("running", vfox.StageVerifying, 1))})
	d := draw(t, 900, 300, false, false, func(k kit.Ctx) { picture.Activity(k, spec) })
	d.advance(3 * time.Second)
	// Under the signs, which spin while their stage runs, only the beam moves.
	below := func(name string) image.Image {
		img := d.picture(name).(*image.RGBA)
		bounds := img.Bounds()
		bounds.Min.Y += bounds.Dy() * 9 / 20
		return img.SubImage(bounds)
	}
	first := below("scan-first")
	d.advance(300 * time.Millisecond)
	if differs(first, below("scan-later")) == 0 {
		t.Error("the beam stands still")
	}
}

// An installation that was cancelled while it unpacked leaves no cubes behind.
func TestACancelledInstallationUnpacksNothing(t *testing.T) {
	shown := func(reduced bool) *drawing {
		current := parcel("running", vfox.StageUnpacking, 1)
		pipeline := scene.Pipeline{Current: &current}
		d := draw(t, 900, 300, false, reduced, func(k kit.Ctx) { picture.Activity(k, conveyorSpec(pipeline)) })
		d.advance(800 * time.Millisecond)
		pipeline = scene.Pipeline{Ended: []scene.Parcel{parcel("cancelled", vfox.StageUnpacking, 1)}}
		d.tester.Frame()
		d.advance(5 * time.Second)
		return d
	}
	if n := differs(shown(false).picture("cancelled"), shown(true).picture("cancelled-reduced")); n != 0 {
		t.Errorf("%d pixels differ from the picture without what moves", n)
	}
}
