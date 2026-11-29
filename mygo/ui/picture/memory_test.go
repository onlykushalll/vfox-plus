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
	"runtime"
	"testing"
	"time"

	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/picture"
)

// On a phone and a GPU the pictures take no large masks: the glyph atlas of the
// toolkit grows with them, in the application and as a texture, and keeps what it
// grew to (docs/en/dev/memory.md#motion-and-memory). Paths for the faces of the
// conveyor grew the atlas of a phone to 4096 × 4096, 16 MB in each.
func TestOnAPhoneThePicturesTakeNoLargeMasks(t *testing.T) {
	picture.Maskless(t)
	// held is what the heap holds with a window of a phone that shows what build
	// builds, after some seconds of it.
	held := func(build func(k kit.Ctx)) int64 {
		d := draw(t, 411, 700, false, false, build)
		d.tester.SetScale(3)
		d.advance(2 * time.Second)
		d.tester.Frame()
		runtime.GC()
		var stats runtime.MemStats
		runtime.ReadMemStats(&stats)
		runtime.KeepAlive(d)
		return int64(stats.HeapAlloc) //nolint:gosec // A heap fits.
	}
	empty := held(func(kit.Ctx) {})
	spec := picture.AtlasSpec{ID: "atlas", Map: exampleMap(), Planes: [3]string{"Projects", "Versions", "Plugins"},
		Global: "Global", Description: "Map of this computer"}
	pictures := held(func(k kit.Ctx) {
		picture.Conveyor(k, conveyorSpec(stages[1].pipeline))
		picture.Atlas(k, spec)
	})
	// An atlas of 1024 × 1024 takes 1 MB, one of 4096 × 4096 16 MB.
	if grown := pictures - empty; grown > 6<<20 {
		t.Errorf("the pictures hold %.1f MB more than an empty window", float64(grown)/(1<<20))
	} else {
		t.Logf("the pictures hold %.1f MB more than an empty window", float64(grown)/(1<<20))
	}
}

// What is drawn without masks looks as what is drawn with paths.
func TestThePicturesWithoutMasksLookAsThoseWithPaths(t *testing.T) {
	spec := picture.AtlasSpec{ID: "atlas", Map: exampleMap(), Planes: [3]string{"Projects", "Versions", "Plugins"},
		Global: "Global", Description: "Map of this computer"}
	for _, stage := range stages {
		for _, window := range []struct {
			name  string
			width int
			dark  bool
		}{{"wide", 1000, false}, {"narrow", 380, true}} {
			// shown is the picture as it is drawn with paths, or without masks.
			shown := func(how string) image.Image {
				var img image.Image
				t.Run(stage.name+" "+window.name+" "+how, func(t *testing.T) {
					if how == "maskless" {
						picture.Maskless(t)
					}
					d := draw(t, window.width, 640, window.dark, true, func(k kit.Ctx) {
						picture.Conveyor(k, conveyorSpec(stage.pipeline))
						picture.Atlas(k, spec)
					})
					d.advance(2 * time.Second)
					img = d.tester.Image()
				})
				return img
			}
			paths, bars := shown("paths"), shown("maskless")
			// The soft edges differ by a few levels; a face in a wrong place by many.
			far, bounds := 0, paths.Bounds()
			for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
				for x := bounds.Min.X; x < bounds.Max.X; x++ {
					r1, g1, b1, _ := paths.At(x, y).RGBA()
					r2, g2, b2, _ := bars.At(x, y).RGBA()
					if max(apart(r1, r2), apart(g1, g2), apart(b1, b2)) > 48 {
						far++
					}
				}
			}
			if pixels := bounds.Dx() * bounds.Dy(); far > pixels/1000 {
				t.Errorf("%s, %s: %d of %d pixels drawn without masks are far from those drawn with paths", stage.name, window.name, far, pixels)
			}
		}
	}
}

// apart is how many levels of 8 bits two channels of RGBA are apart.
func apart(a, b uint32) int {
	d := int(a>>8) - int(b>>8)
	return max(d, -d)
}
