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

	"github.com/version-fox/vfox-plus/mygo/core/scene"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/picture"
)

// history is a pipeline with an installation that runs and what ended before it.
func history() scene.Pipeline {
	current := parcel("running", vfox.StageDownloading, 0.42)
	current.Task = 9
	current.Line = "Downloading... 42%"
	ended := func(task int, sdk, version, status string, stage vfox.InstallStage) scene.Parcel {
		return scene.Parcel{Task: task, Sdk: sdk, Version: version, Status: status, Stage: string(stage)}
	}
	return scene.Pipeline{
		Current: &current,
		Queue:   []scene.Parcel{{Task: 10, Sdk: "nodejs", Version: "24.11.1", Status: "queued"}, {Task: 11, Sdk: "python", Version: "3.13.9", Status: "queued"}},
		Ended: []scene.Parcel{
			ended(8, "maven", "3.9.16", "succeeded", vfox.StageInstalled),
			ended(7, "golang", "1.25.4", "failed", vfox.StageVerifying),
			ended(6, "nodejs", "22.21.1", "succeeded", vfox.StageInstalled),
			ended(5, "ruby", "3.4.7", "cancelled", vfox.StageDownloading),
			ended(4, "java", "17.0.16", "succeeded", vfox.StageInstalled),
		},
	}
}

func TestEveryModeShowsEachStage(t *testing.T) {
	cases := append([]struct {
		name     string
		pipeline scene.Pipeline
		station  int
	}{{"history", history(), 1}, {"waiting", scene.Pipeline{Queue: history().Queue}, 0}}, stages...)
	for _, mode := range picture.Modes[1:] {
		for _, stage := range cases {
			for _, window := range []struct {
				name  string
				width int
				dark  bool
			}{{"wide", 900, false}, {"narrow", 380, true}} {
				spec := conveyorSpec(stage.pipeline)
				spec.Mode = mode
				d := draw(t, window.width, 300, window.dark, false, func(k kit.Ctx) { picture.Activity(k, spec) })
				d.advance(2 * time.Second)
				d.picture(string(mode) + "-" + stage.name + "-" + window.name)
			}
		}
	}
}

// What runs moves, what has ended comes to rest, and with less motion nothing
// moves at all.
func TestEveryModeMovesWhileSomethingRunsAndRests(t *testing.T) {
	for _, mode := range picture.Modes {
		t.Run(string(mode), func(t *testing.T) {
			pipeline := history()
			spec := conveyorSpec(pipeline)
			spec.Mode = mode
			clicked := 0
			spec.OnClick = func() { clicked++ }
			d := draw(t, 900, 300, false, false, func(k kit.Ctx) {
				spec.Pipeline = pipeline
				picture.Activity(k, spec)
			})
			d.advance(2 * time.Second)
			first := d.picture(string(mode) + "-running")
			d.advance(300 * time.Millisecond)
			if differs(first, d.picture(string(mode)+"-running-later")) == 0 {
				t.Error("nothing moves while the installation runs")
			}
			d.tester.Press(200, 150)
			d.tester.Release(200, 150)
			if clicked != 1 {
				t.Errorf("clicked %d times", clicked)
			}
			done := parcel("succeeded", vfox.StageInstalled, 1)
			done.Task = 9
			pipeline = scene.Pipeline{Ended: append([]scene.Parcel{done}, pipeline.Ended...)}
			d.tester.Frame()
			d.advance(500 * time.Millisecond)
			d.picture(string(mode) + "-landing")
			d.advance(4 * time.Second)
			rest := d.picture(string(mode) + "-rest")
			d.advance(time.Second)
			if n := differs(rest, d.picture(string(mode)+"-still")); n != 0 {
				t.Errorf("%d pixels change after the installation ended", n)
			}
			reduced := conveyorSpec(history())
			reduced.Mode = mode
			d = draw(t, 900, 300, false, true, func(k kit.Ctx) { picture.Activity(k, reduced) })
			d.advance(100 * time.Millisecond)
			first = d.picture(string(mode) + "-reduced")
			d.advance(700 * time.Millisecond)
			if n := differs(first, d.tester.Image()); n != 0 {
				t.Errorf("%d pixels move with less motion", n)
			}
		})
	}
}

// The notes of the rhythm that fall as an installation is cancelled fall on to the
// line, and then the picture rests.
func TestTheNotesOfTheRhythmFallOnAfterACancel(t *testing.T) {
	pipeline := history()
	spec := conveyorSpec(pipeline)
	spec.Mode = picture.ModeRhythm
	d := draw(t, 900, 300, false, false, func(k kit.Ctx) {
		spec.Pipeline = pipeline
		picture.Activity(k, spec)
	})
	// A line of vfox, whose note falls when the installation is cancelled.
	d.advance(2 * time.Second)
	said := *pipeline.Current
	said.Line = "Downloading... 60%"
	pipeline.Current = &said
	d.tester.Frame()
	d.advance(200 * time.Millisecond)
	cancelled := said
	cancelled.Status = scene.StatusCancelled
	pipeline = scene.Pipeline{Ended: append([]scene.Parcel{cancelled}, pipeline.Ended...)}
	d.tester.Frame()
	// Past the springs of the cancel, while the note is on its way.
	d.advance(600 * time.Millisecond)
	falling := d.picture("rhythm-cancelled-falling")
	d.advance(150 * time.Millisecond)
	if differs(falling, d.picture("rhythm-cancelled-falling-later")) == 0 {
		t.Error("the notes stop in the air")
	}
	d.advance(3 * time.Second)
	rest := d.picture("rhythm-cancelled-rest")
	d.advance(time.Second)
	if n := differs(rest, d.picture("rhythm-cancelled-still")); n != 0 {
		t.Errorf("%d pixels change once the notes have landed", n)
	}
}

func TestAModeOfNoNameIsTheConveyor(t *testing.T) {
	for name, want := range map[string]picture.Mode{
		"": picture.ModeConveyor, "orbit": picture.ModeOrbit, "loom": picture.ModeLoom, "locks": picture.ModeLocks,
		"rhythm": picture.ModeRhythm, "Orbit": picture.ModeConveyor, "x": picture.ModeConveyor,
	} {
		if got := picture.ParseMode(name); got != want {
			t.Errorf("%q: %q, want %q", name, got, want)
		}
	}
}
