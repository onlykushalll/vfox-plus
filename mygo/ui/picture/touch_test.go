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
	"testing"
	"time"

	mui "github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/scene"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/picture"
)

// scrolledAtlas is a map that turns sideways only, at the top of a page that
// scrolls, as the phone app shows it, with a line of text under it. It holds
// still, so that only a finger changes what it shows.
func scrolledAtlas(t *testing.T) *atlasHarness {
	t.Helper()
	return scrolledAtlasOf(t, 0)
}

// scrolledAtlasOf is scrolledAtlas with a map height dp high, the usual height
// when 0.
func scrolledAtlasOf(t *testing.T, height float32) *atlasHarness {
	t.Helper()
	h := &atlasHarness{}
	h.spec = picture.AtlasSpec{
		ID: "atlas", Map: exampleMap(), Bands: [3]string{"Projects", "Versions", "Plugins"}, Global: "Global",
		Description: "Map of this computer", Sideways: true, Height: height,
		OnOpen: func(n scene.Node) { h.opened = append(h.opened, n.ID) },
	}
	h.drawing = draw(t, 400, 600, false, true, func(k kit.Ctx) {
		mui.Scroll(k.Context).Grow(1).Shrink(1).Children(func() {
			mui.Column(k.Context).Children(func() {
				picture.Atlas(k, h.spec)
				mui.Box(k.Context).Height(900).Children(func() { mui.Text(k.Context, "under the map") })
			})
		})
	})
	h.advance(time.Second)
	return h
}

// swipe moves a finger from one point to another in steps, a frame for each.
func (h *atlasHarness) swipe(fromX, fromY, toX, toY float32) {
	h.tester.FingerDown(fromX, fromY)
	for step := float32(1); step <= 8; step++ {
		h.tester.Advance(16 * time.Millisecond)
		h.tester.FingerMove(fromX+(toX-fromX)*step/8, fromY+(toY-fromY)*step/8)
	}
	h.tester.Advance(16 * time.Millisecond)
	h.tester.FingerUp(toX, toY)
	h.advance(3 * time.Second)
}

func below(t *testing.T, h *atlasHarness) float32 {
	t.Helper()
	r, ok := h.tester.Find("under the map")
	if !ok {
		t.Fatalf("the text under the map is not there: %q", h.tester.Texts())
	}
	return r.Y
}

// A swipe up on a map that turns sideways scrolls the page, and does not turn the
// map.
func TestASwipeUpOnTheMapScrollsThePage(t *testing.T) {
	h := scrolledAtlas(t)
	before, shown := below(t, h), h.picture("touch-before")
	x, y := h.find("plugin:java")
	h.swipe(x, y, x+6, y-150)
	if after := below(t, h); after > before-100 {
		t.Errorf("the page did not scroll: the text under the map is at %v, from %v", after, before)
	}
	// Scrolled back, the map is as it was.
	h.tester.Wheel(200, 300, 0, -10000)
	h.advance(3 * time.Second)
	if n := differs(shown, h.picture("touch-scrolled-back")); n != 0 {
		t.Errorf("the swipe up turned the map: %d pixels differ", n)
	}
	if len(h.opened) != 0 {
		t.Errorf("a swipe opened %v", h.opened)
	}
}

// A swipe up that drifts sideways, as that of a thumb does, scrolls the page and
// does not turn the map either, however fast it starts.
func TestASwipeUpThatDriftsDoesNotTurnTheMap(t *testing.T) {
	for _, drift := range []struct{ x, y float32 }{{40, -150}, {40, -60}, {9, -12}} {
		h := scrolledAtlas(t)
		before, shown := below(t, h), h.picture("touch-before")
		x, y := h.find("plugin:java")
		h.swipe(x, y, x+drift.x, y+drift.y)
		if drift.y < -50 {
			if after := below(t, h); after >= before {
				t.Errorf("a swipe by %v did not scroll the page: the text under the map is at %v, from %v", drift, after, before)
			}
		}
		h.tester.Wheel(200, 300, 0, -10000)
		h.advance(3 * time.Second)
		if n := differs(shown, h.picture("touch-scrolled-back")); n != 0 {
			t.Errorf("a swipe by %v turned the map: %d pixels differ", drift, n)
		}
		if len(h.opened) != 0 {
			t.Errorf("a swipe by %v opened %v", drift, h.opened)
		}
	}
}

// A map taller than it is wide, as a crowded map of a phone is, scrolls the page
// as a swipe up on it does, and a swipe down at the top of the page, where it
// cannot scroll, opens nothing.
func TestASwipeOnATallMapScrollsThePageAndOpensNothing(t *testing.T) {
	h := scrolledAtlasOf(t, 500)
	before := below(t, h)
	x, y := h.find("plugin:java")
	h.swipe(x, y, x, y+100)
	if after := below(t, h); after != before {
		t.Errorf("a swipe down at the top scrolled the page from %v to %v", before, after)
	}
	h.swipe(x, y, x, y-100)
	if after := below(t, h); after > before-50 {
		t.Errorf("a swipe up did not scroll the page: the text under the map is at %v, from %v", after, before)
	}
	if len(h.opened) != 0 {
		t.Errorf("a swipe opened %v", h.opened)
	}
}

// A swipe sideways turns the map, and neither scrolls the page nor opens a node.
func TestASwipeSidewaysTurnsTheMap(t *testing.T) {
	h := scrolledAtlas(t)
	before, shown := below(t, h), h.picture("touch-before")
	x, y := h.find("plugin:java")
	h.swipe(x, y, x+150, y+8)
	if after := below(t, h); after != before {
		t.Errorf("the swipe sideways scrolled the page from %v to %v", before, after)
	}
	if differs(shown, h.picture("touch-turned")) == 0 {
		t.Error("the map did not turn")
	}
	if len(h.opened) != 0 {
		t.Errorf("a swipe opened %v", h.opened)
	}
}

// A tap opens the node that it is on.
func TestATapOnTheMapOpensANode(t *testing.T) {
	h := scrolledAtlas(t)
	x, y := h.find("plugin:java")
	h.tester.FingerDown(x, y)
	h.tester.Advance(50 * time.Millisecond)
	h.tester.FingerUp(x, y)
	h.advance(time.Second)
	if len(h.opened) != 1 || h.opened[0] != "plugin:java" {
		t.Errorf("the tap opened %v, want plugin:java", h.opened)
	}
}
