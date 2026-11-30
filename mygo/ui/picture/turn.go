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

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

const (
	// turnPerDip and tiltPerDip are the radians of a turn and of a tilt for each
	// dp that the pointer drags.
	turnPerDip = 0.006
	tiltPerDip = 0.004
	// flingSeconds is how long a view goes on as it was moving once it is let
	// go.
	flingSeconds = 0.18
	// clickSlop is how far in dp the pointer may move in a press that is still a
	// click.
	clickSlop = 4
	// swipeSlop is how far sideways in dp a finger moves before it turns a picture
	// that turns sideways only: as far as mygo lets a finger move before it takes
	// the swipe as one that scrolls, up or down, or one for the picture.
	swipeSlop = 8
	// restBeforeLift is how long a finger rests before it lifts to throw nothing.
	restBeforeLift = 100 * time.Millisecond
)

// turn is how a picture is turned by dragging it.
type turn struct {
	yaw, pitch float32
	// moved is how far the pointer moved in the press that goes on, and dragging
	// whether it goes on, wherever the pointer went.
	moved    float32
	dragging bool
	// A finger on a picture that turns sideways only: whether it is down, where it
	// went down and where it was last, whether it turns the picture, how fast it
	// went and when it last moved.
	down, swiping bool
	from, x       float32
	speed         float32
	movedAt       time.Time
}

// turnLimits are how far a picture turns: yaw each way from where it starts,
// and the lowest and the highest pitch.
type turnLimits struct {
	yaw, low, high float32
}

func (l turnLimits) clamp(t *turn) {
	t.yaw = min(max(t.yaw, -l.yaw), l.yaw)
	t.pitch = min(max(t.pitch, l.low), l.high)
}

// follow turns the picture as the pointer drags el, sideways only where sideways
// is set, and returns the angles to draw: those under the pointer while it drags,
// and once it lets go, on a spring that goes on the way it went.
func (t *turn) follow(k kit.Ctx, el ui.Element, limits turnLimits, sideways bool) (yaw, pitch float32) {
	var dx, dy, vx, vy float32
	var dragging, ended bool
	if sideways {
		// Draggable sideways, and nowhere: a finger that swipes up or down then
		// scrolls the page, whatever the height of the picture. Without it, one
		// taller than it is wide keeps such a swipe, and takes it for a tap.
		el.Draggable(nil, ui.DraggableOptions{Axis: ui.Horizontal, Bounds: &ui.Rect{}, Rigid: true})
		dx, vx, dragging, ended = t.swipe(k.Now(), el)
	} else {
		dx, dy, dragging = el.Dragged()
		vx, vy, ended = el.DragEnded()
	}
	t.dragging = dragging
	if dragging {
		t.moved += float32(math.Abs(float64(dx)) + math.Abs(float64(dy)))
		t.yaw += dx * turnPerDip
		t.pitch += dy * tiltPerDip
		limits.clamp(t)
	}
	if ended && t.moved > clickSlop {
		t.yaw += vx * turnPerDip * flingSeconds
		t.pitch += vy * tiltPerDip * flingSeconds
		limits.clamp(t)
	}
	if dragging && t.moved > clickSlop {
		el.Cursor(ui.CursorGrabbing)
		return el.Jump("yaw", t.yaw), el.Jump("pitch", t.pitch)
	}
	spring := k.Theme().Motion.DefaultSpatial.Anim()
	return el.AnimateTo("yaw", t.yaw, spring), el.AnimateTo("pitch", t.pitch, spring)
}

// swipe is what Dragged and DragEnded say, for a picture that turns sideways
// only: how far sideways the finger that presses it has moved since the last
// build, once it has gone swipeSlop, and, as it lifts, how fast it went. It asks
// where the finger is rather than what it drags: an element that asks what drags
// it keeps a swipe up or down for itself, where it should scroll the page.
func (t *turn) swipe(now time.Time, el ui.Element) (dx, speed float32, dragging, ended bool) {
	x, _, _ := el.PointerPosition()
	switch {
	case !el.Pressed():
		swiped, down := t.swiping, t.down
		t.down, t.swiping = false, false
		if gone := float32(math.Abs(float64(x - t.from))); down && !swiped && gone >= swipeSlop {
			// A swipe quicker than the frames is no tap.
			t.moved += gone
		}
		if !swiped {
			return 0, 0, false, false
		}
		if now.Sub(t.movedAt) > restBeforeLift {
			return 0, 0, false, true
		}
		return 0, t.speed, false, true
	case !t.down:
		t.down, t.from, t.speed = true, x, 0
	case !t.swiping:
		if gone := float32(math.Abs(float64(x - t.from))); gone >= swipeSlop {
			// It turns from where the finger is, without a jump to where it went.
			t.swiping, t.x, t.movedAt = true, x, now
			t.moved += gone
		}
	case x != t.x:
		dx = x - t.x
		if elapsed := now.Sub(t.movedAt).Seconds(); elapsed > 0 {
			t.speed = dx / float32(elapsed)
		}
		t.x, t.movedAt = x, now
	}
	return dx, 0, t.swiping, false
}

// clicked reports whether el was clicked, by the keyboard or by a press that did
// not turn the picture. It is called in each build after follow, and forgets the
// press once it ended.
func (t *turn) clicked(el ui.Element) bool {
	clicked := el.Clicked() && t.moved <= clickSlop
	if !t.dragging {
		t.moved = 0
	}
	return clicked
}
