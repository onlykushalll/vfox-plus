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
	"image"
	"testing"

	mui "github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/ui/picture"
)

// A slanted line goes from one end to the other, and leaves the rest of the box
// that it spans, which the Line of the painter would fill, as it is.
func TestASlantedSegmentGoesFromEndToEnd(t *testing.T) {
	red := mui.RGB(0xff, 0, 0)
	tester := mui.NewTester(func(c *mui.Context) {
		mui.Box(c).Fill().Background(mui.RGB(0xff, 0xff, 0xff)).Draw(func(p *mui.Painter, _ mui.Rect) {
			picture.Segment(p, 20, 20, 80, 100, 4, red)
			picture.Segment(p, 100, 100, 100, 100, 4, red)
		})
	}, 120, 120)
	tester.Frame()
	img := tester.Image()
	scale := float32(img.Bounds().Dx()) / 120
	painted := func(x, y float32) bool {
		r, g, _, _ := img.At(int(x*scale), int(y*scale)).RGBA()
		return r > 0x8000 && g < 0x8000
	}
	for _, at := range []image.Point{{X: 20, Y: 20}, {X: 50, Y: 60}, {X: 80, Y: 100}} {
		if !painted(float32(at.X), float32(at.Y)) {
			t.Errorf("the line does not pass %v", at)
		}
	}
	for _, at := range []image.Point{{X: 22, Y: 90}, {X: 75, Y: 25}, {X: 100, Y: 100}} {
		if painted(float32(at.X), float32(at.Y)) {
			t.Errorf("%v, off the line, is painted", at)
		}
	}
}
