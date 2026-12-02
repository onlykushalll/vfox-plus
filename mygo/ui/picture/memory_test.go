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
	"strings"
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
	if raceDetector {
		t.Skip("measured without the race detector, which draws many times slower")
	}
	picture.Maskless(t)
	// held is what the heap holds with a window of a phone that shows what build
	// builds, after some seconds of it.
	held := func(build func(k kit.Ctx)) int64 {
		// A Tester of mygo 0.11 hands its text system, glyph atlas and all, to a
		// later one once the collector finds it unreachable. That happens before the
		// window is made, so that the window takes it, and empties its atlas, rather
		// than leave it beside its own; an application's windows share one.
		for range 2 {
			runtime.GC()
			time.Sleep(50 * time.Millisecond)
		}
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
	spec := picture.AtlasSpec{ID: "atlas", Map: exampleMap(), Bands: [3]string{"Projects", "Versions", "Plugins"},
		Global: "Global", Description: "Map of this computer"}
	crowded := spec
	crowded.Map = officialMap()
	for _, mode := range picture.Modes {
		activity := conveyorSpec(history())
		activity.Mode = mode
		for _, shown := range []struct {
			name string
			spec picture.AtlasSpec
		}{{"the map", spec}, {"a crowded map", crowded}} {
			pictures := held(func(k kit.Ctx) {
				picture.Activity(k, activity)
				picture.Atlas(k, shown.spec)
			})
			// An atlas of 1024 × 1024 takes 1 MB, one of 4096 × 4096 16 MB.
			if grown := pictures - empty; grown > 6<<20 {
				t.Errorf("%s with %s: the pictures hold %.1f MB more than an empty window", mode, shown.name, float64(grown)/(1<<20))
			} else {
				t.Logf("%s with %s: the pictures hold %.1f MB more than an empty window", mode, shown.name, float64(grown)/(1<<20))
			}
		}
	}
}

// What is drawn without masks looks as what is drawn on the processor of a
// computer, with paths and, on the map, with discs.
func TestThePicturesWithoutMasksLookAsThoseWithPaths(t *testing.T) {
	spec := picture.AtlasSpec{ID: "atlas", Map: exampleMap(), Bands: [3]string{"Projects", "Versions", "Plugins"},
		Global: "Global", Description: "Map of this computer"}
	for _, window := range []struct {
		name  string
		width int
		dark  bool
	}{{"wide", 1000, false}, {"narrow", 380, true}} {
		for _, mode := range picture.Modes {
			// The soft edges differ by a few levels; a face in a wrong place by
			// many. The arcs of the orbit, bars or paths, are soft along their
			// whole length, as the banks of the rivers are.
			share := 1000
			if mode == picture.ModeOrbit {
				share = 300
			}
			for _, stage := range stages {
				spec := conveyorSpec(stage.pipeline)
				spec.Mode = mode
				alike(t, string(mode)+" "+stage.name+" "+window.name, window.width, window.dark, share, func(k kit.Ctx) {
					picture.Activity(k, spec)
				})
			}
		}
		// The banks of the rivers, which are discs or bars, are soft along their
		// whole length, which is more edge than the conveyor has.
		alike(t, "map "+window.name, window.width, window.dark, 300, func(k kit.Ctx) { picture.Atlas(k, spec) })
		crowded := spec
		crowded.Map = officialMap()
		alike(t, "crowded map "+window.name, window.width, window.dark, 300, func(k kit.Ctx) { picture.Atlas(k, crowded) })
	}
}

// alike fails when more than one of share pixels of what build draws without masks
// is far from what it draws on the processor of a computer.
func alike(t *testing.T, name string, width int, dark bool, share int, build func(k kit.Ctx)) {
	t.Helper()
	shown := func(how string) image.Image {
		var img image.Image
		t.Run(name+" "+how, func(t *testing.T) {
			if how == "maskless" {
				picture.Maskless(t)
			}
			d := draw(t, width, 480, dark, true, build)
			d.advance(2 * time.Second)
			img = d.picture(strings.ReplaceAll("alike-"+name+"-"+how, " ", "-"))
		})
		return img
	}
	computer, maskless := shown("paths"), shown("maskless")
	far, bounds := 0, computer.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r1, g1, b1, _ := computer.At(x, y).RGBA()
			r2, g2, b2, _ := maskless.At(x, y).RGBA()
			if max(apart(r1, r2), apart(g1, g2), apart(b1, b2)) > 48 {
				far++
			}
		}
	}
	if pixels := bounds.Dx() * bounds.Dy(); far > pixels/share {
		t.Errorf("%s: %d of %d pixels drawn without masks are far from those drawn on a computer", name, far, pixels)
	} else {
		t.Logf("%s: %d of %d pixels are far apart", name, far, pixels)
	}
}

// apart is how many levels of 8 bits two channels of RGBA are apart.
func apart(a, b uint32) int {
	d := int(a>>8) - int(b>>8)
	return max(d, -d)
}
