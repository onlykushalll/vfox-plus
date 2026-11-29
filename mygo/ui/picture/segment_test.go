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

// The dashes of a link that moves start where they have got to along its curve, and what comes in at its start shows as
// far as it has come.
func TestDashesMarchAlongACurve(t *testing.T) {
	red := mui.RGB(0xff, 0, 0)
	for _, test := range []struct {
		start         float32
		painted, gaps []float32
	}{
		{0, []float32{13, 25, 37}, []float32{19, 31}},
		{9, []float32{11, 22, 34}, []float32{16, 28}},
		{21, []float32{11, 22, 34}, []float32{16, 28}},
	} {
		tester := mui.NewTester(func(c *mui.Context) {
			mui.Box(c).Fill().Background(mui.RGB(0xff, 0xff, 0xff)).Draw(func(p *mui.Painter, _ mui.Rect) {
				// A straight curve from x = 10 to x = 100, so that what is s along it is at 10 + s.
				picture.Marching(p, [4][2]float32{{10, 20}, {40, 20}, {70, 20}, {100, 20}}, test.start, 6, 6, 2, red)
				// A bent one ends at its last point.
				picture.Marching(p, [4][2]float32{{20, 40}, {20, 80}, {100, 60}, {100, 100}}, 0, 200, 1, 4, red)
			})
		}, 120, 120)
		tester.Frame()
		img := tester.Image()
		scale := float32(img.Bounds().Dx()) / 120
		painted := func(x, y float32) bool {
			r, g, _, _ := img.At(int(x*scale), int(y*scale)).RGBA()
			return r > 0x8000 && g < 0x8000
		}
		for _, x := range test.painted {
			if !painted(x, 20) {
				t.Errorf("start %v: no dash at x = %v", test.start, x)
			}
		}
		for _, x := range test.gaps {
			if painted(x, 20) {
				t.Errorf("start %v: no gap at x = %v", test.start, x)
			}
		}
		if !painted(20, 40) || !painted(100, 99) || painted(60, 45) {
			t.Errorf("start %v: the bent curve is not where it should be", test.start)
		}
	}
}
