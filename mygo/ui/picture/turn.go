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
)

// turn is how a picture is turned by dragging it.
type turn struct {
	yaw, pitch float32
	// moved is how far the pointer moved in the press that goes on, and dragging
	// whether it goes on, wherever the pointer went.
	moved    float32
	dragging bool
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

// follow turns the picture as the pointer drags el, and returns the angles to
// draw: those under the pointer while it drags, and once it lets go, on a spring
// that goes on the way it went.
func (t *turn) follow(k kit.Ctx, el ui.Element, limits turnLimits) (yaw, pitch float32) {
	dx, dy, dragging := el.Dragged()
	t.dragging = dragging
	if dragging {
		t.moved += float32(math.Abs(float64(dx)) + math.Abs(float64(dy)))
		t.yaw += dx * turnPerDip
		t.pitch += dy * tiltPerDip
		limits.clamp(t)
	}
	vx, vy, ended := el.DragEnded()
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
