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
	"strconv"
	"testing"
	"time"

	"github.com/version-fox/vfox-plus/mygo/core/scene"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/picture"
)

func conveyorSpec(pipeline scene.Pipeline) picture.ActivitySpec {
	return picture.ActivitySpec{
		ID: "conveyor", Pipeline: pipeline, Description: "Installing java@21-tem", Shelf: "Versions",
		Words: picture.StageWords{
			Names: [5]string{"Resolve", "Download", "Verify", "Unpack", "Installed"}, Failed: "Failed", Cancelled: "Cancelled",
			Percent: func(p int) string { return strconv.Itoa(p) + "%" },
		},
		Queued: func(n int) string { return strconv.Itoa(n) + " queued" },
	}
}

func parcel(status string, stage vfox.InstallStage, progress float64) scene.Parcel {
	p := scene.Parcel{Task: 2, Sdk: "java", Version: "21-tem", Status: status, Stage: string(stage)}
	if progress >= 0 {
		p.Progress = &progress
	}
	return p
}

// The stages of an installation, which a person watches in this order.
var stages = []struct {
	name     string
	pipeline scene.Pipeline
	station  int
}{
	{"resolve", scene.Pipeline{Current: ptr(parcel("running", vfox.StageResolving, -1)), Queue: []scene.Parcel{{Task: 3, Sdk: "nodejs", Version: "24.11.1", Status: "queued"}}}, 0},
	{"download", scene.Pipeline{Current: ptr(parcel("running", vfox.StageDownloading, 0.42))}, 1},
	{"verify", scene.Pipeline{Current: ptr(parcel("running", vfox.StageVerifying, 1))}, 2},
	{"unpack", scene.Pipeline{Current: ptr(parcel("running", vfox.StageUnpacking, 1))}, 3},
	{"done", scene.Pipeline{Ended: []scene.Parcel{parcel("succeeded", vfox.StageInstalled, 1), {Task: 1, Sdk: "java", Version: "17.0.16", Status: "succeeded"}}}, 4},
	{"failed", scene.Pipeline{Ended: []scene.Parcel{parcel("failed", vfox.StageDownloading, 0.2)}}, 1},
}

func ptr[T any](v T) *T { return &v }

func TestTheConveyorShowsEachStage(t *testing.T) {
	for _, stage := range stages {
		shown := stage.pipeline.Current
		if shown == nil {
			shown = &stage.pipeline.Ended[0]
		}
		if got := shown.Station(); got != stage.station {
			t.Errorf("%s: station %d, want %d", stage.name, got, stage.station)
		}
		for _, window := range []struct {
			name  string
			width int
			dark  bool
		}{{"wide", 1000, false}, {"narrow", 380, true}} {
			spec := conveyorSpec(stage.pipeline)
			d := draw(t, window.width, 300, window.dark, false, func(k kit.Ctx) { picture.Activity(k, spec) })
			d.advance(2 * time.Second)
			d.picture("conveyor-" + stage.name + "-" + window.name)
		}
	}
}

// What moves is followed from one stage to the next, and what has ended stays
// as it is.
func TestTheConveyorMovesToTheNextStageAndRests(t *testing.T) {
	current := parcel("running", vfox.StageDownloading, 0.42)
	pipeline := scene.Pipeline{Current: &current}
	d := draw(t, 900, 300, false, false, func(k kit.Ctx) { picture.Activity(k, conveyorSpec(pipeline)) })
	d.advance(time.Second)
	current = parcel("running", vfox.StageUnpacking, 1)
	d.tester.Frame()
	d.advance(300 * time.Millisecond)
	moving := d.picture("conveyor-moving")
	d.advance(time.Second)
	if differs(moving, d.picture("conveyor-moved")) == 0 {
		t.Error("the parcel does not travel")
	}
	pipeline = scene.Pipeline{Ended: []scene.Parcel{parcel("succeeded", vfox.StageInstalled, 1)}}
	d.tester.Frame()
	d.advance(400 * time.Millisecond)
	d.picture("conveyor-landing")
	d.advance(4 * time.Second)
	rest := d.picture("conveyor-rest")
	d.advance(time.Second)
	if n := differs(rest, d.picture("conveyor-still")); n != 0 {
		t.Errorf("%d pixels change after the installation ended", n)
	}
}

// With less motion the picture is that of the stage, which does not move.
func TestTheConveyorStandsStillWithLessMotion(t *testing.T) {
	spec := conveyorSpec(stages[1].pipeline)
	d := draw(t, 900, 300, false, true, func(k kit.Ctx) { picture.Activity(k, spec) })
	d.advance(100 * time.Millisecond)
	first := d.picture("conveyor-reduced")
	d.advance(700 * time.Millisecond)
	if n := differs(first, d.tester.Image()); n != 0 {
		t.Errorf("%d pixels move with less motion", n)
	}
}
