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

package scene_test

import (
	"math"
	"testing"

	"github.com/version-fox/vfox-plus/mygo/core/scene"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
)

func TestAParcelIsAtTheStationOfItsStage(t *testing.T) {
	for _, tt := range []struct {
		status string
		stage  vfox.InstallStage
		want   int
	}{
		{"running", "", scene.StationResolve},
		{"running", vfox.StageResolving, scene.StationResolve},
		{"running", vfox.StageDownloading, scene.StationDownload},
		{"failed", vfox.StageVerifying, scene.StationVerify},
		{"cancelled", vfox.StageUnpacking, scene.StationUnpack},
		{"running", vfox.StageInstalled, scene.StationDone},
		{"succeeded", "", scene.StationDone},
	} {
		if got := (scene.Parcel{Status: tt.status, Stage: string(tt.stage)}).Station(); got != tt.want {
			t.Errorf("%s at %q is at %d, want %d", tt.status, tt.stage, got, tt.want)
		}
	}
}

// The water of an installation comes as far along its river as the stage that
// vfox reached, and while it downloads as far as the download has come.
func TestTheWaterOfAnInstallationComesAsFarAsItsStage(t *testing.T) {
	progress := func(p float64) *float64 { return &p }
	for _, tt := range []struct {
		parcel scene.Parcel
		want   float64
	}{
		{scene.Parcel{Status: scene.StatusQueued}, 0},
		{scene.Parcel{Status: scene.StatusRunning}, 0.08},
		{scene.Parcel{Status: scene.StatusRunning, Stage: scene.StageDownloading}, 0.15},
		{scene.Parcel{Status: scene.StatusRunning, Stage: scene.StageDownloading, Progress: progress(0.4)}, 0.41},
		{scene.Parcel{Status: scene.StatusRunning, Stage: scene.StageDownloading, Progress: progress(1.5)}, 0.8},
		{scene.Parcel{Status: scene.StatusFailed, Stage: scene.StageVerifying}, 0.85},
		{scene.Parcel{Status: scene.StatusRunning, Stage: scene.StageUnpacking}, 0.93},
		{scene.Parcel{Status: scene.StatusRunning, Stage: scene.StageInstalled}, 1},
		{scene.Parcel{Status: scene.StatusSucceeded}, 1},
	} {
		if got := tt.parcel.Front(); math.Abs(got-tt.want) > 1e-9 {
			t.Errorf("%s at %q: %v, want %v", tt.parcel.Status, tt.parcel.Stage, got, tt.want)
		}
	}
}

func TestTheConveyorShowsWhatRunsOrElseWhatEndedLast(t *testing.T) {
	var pipeline scene.Pipeline
	if _, ok := pipeline.Shown(); ok || !pipeline.IsEmpty() {
		t.Error("an empty conveyor shows a parcel")
	}
	pipeline.Queue = []scene.Parcel{{Task: 3}}
	if _, ok := pipeline.Shown(); ok || pipeline.IsEmpty() {
		t.Error("what waits is on the conveyor, but not shown")
	}
	pipeline.Ended = []scene.Parcel{{Task: 2}, {Task: 1}}
	if p, _ := pipeline.Shown(); p.Task != 2 {
		t.Errorf("shown %d, want the last that ended", p.Task)
	}
	pipeline.Current = &scene.Parcel{Task: 4}
	if p, _ := pipeline.Shown(); p.Task != 4 {
		t.Errorf("shown %d, want the one that runs", p.Task)
	}
}

// What is missing leads to the first project that uses it: a version to a project that misses that version, a plugin to
// one that misses a version of it.
func TestWhatIsMissingIsMissedByTheFirstProjectThatUsesIt(t *testing.T) {
	m := scene.Map{
		Nodes: []scene.Node{
			{ID: "global", Kind: scene.KindGlobal},
			{ID: "project:/a", Kind: scene.KindProject, Path: "/a"},
			{ID: "project:/b", Kind: scene.KindProject, Path: "/b"},
			{ID: "version:go@1", Kind: scene.KindVersion, Sdk: "go", State: scene.StateMissing},
			{ID: "version:go@2", Kind: scene.KindVersion, Sdk: "go", State: scene.StateMissing},
			{ID: "plugin:go", Kind: scene.KindPlugin, Sdk: "go", State: scene.StateMissing},
		},
		Links: []scene.Link{
			{From: "global", To: "version:go@2", State: scene.StateMissing},
			{From: "project:/a", To: "version:go@1", State: scene.StateReady},
			{From: "project:/b", To: "version:go@2", State: scene.StateMissing},
			{From: "project:/a", To: "version:go@2", State: scene.StateMissing},
		},
	}
	for id, want := range map[string]string{"version:go@2": "/b", "plugin:go": "/b", "version:go@1": ""} {
		var node scene.Node
		for _, n := range m.Nodes {
			if n.ID == id {
				node = n
			}
		}
		project, ok := m.MissedBy(node)
		if ok != (want != "") || project.Path != want {
			t.Errorf("%s is missed by %q (%v), want %q", id, project.Path, ok, want)
		}
	}
}
