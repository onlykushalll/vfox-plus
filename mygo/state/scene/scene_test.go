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
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/state"
	"github.com/version-fox/vfox-plus/mygo/state/scene"
)

func waitFor(t *testing.T, description string, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", description)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func TestTheConveyorCarriesTheInstallationThatRuns(t *testing.T) {
	runner := testsupport.FixtureRunner()
	process := testsupport.NewFakeRunningProcess()
	runner.OnStart("install --yes java@21", func() *testsupport.FakeRunningProcess { return process })
	runner.On("install --yes golang@1.27.0", core.ProcessOutput{ExitCode: 1, Stderr: "no such version\n"})
	workspace := state.NewWorkspace(state.WorkspaceOptions{
		Runner: runner, SettingsStore: settings.NewMemorySettingsStore(settings.DefaultSettings()),
		Environment: map[string]string{"HOME": t.TempDir()},
		Locator:     vfox.NewVfoxLocator(map[string]string{}, func(path string) bool { return path == "/usr/bin/vfox" }),
		Discover:    testsupport.Discover(),
	})
	t.Cleanup(workspace.Dispose)
	t.Cleanup(func() { process.Exit(0) })
	workspace.Start()
	model := workspace.Local
	model.Vfox.Check()
	run := func(command vfox.VfoxCommand, err error) *state.VfoxTask {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return model.Run(command)
	}
	failed := run(model.Cli.Install("golang", "1.27.0"))
	waitFor(t, "the failure", func() bool { return failed.Status() == state.TaskFailed })
	running := run(model.Cli.Install("java", "21"))
	// Another task is no installation, and one waits for its turn.
	run(model.Cli.UpdatePlugin("nodejs"))
	waiting := run(model.Cli.Install("maven", "3.9.16"))
	process.WriteStdout("Preinstalling java@21...\n")
	process.WriteStderr("\rDownloading...  42% [===>  ]\r")
	waitFor(t, "the download", func() bool { return running.Stage() == vfox.StageDownloading })

	pipeline := scene.NewPipeline(workspace.Tasks.Tasks())
	current := pipeline.Current
	if current == nil || current.Task != running.ID || current.Stage != vfox.StageDownloading || current.Progress == nil ||
		*current.Progress != 0.42 || current.Line != "Preinstalling java@21..." {
		t.Fatalf("current %+v", current)
	}
	if len(pipeline.Queue) != 1 || pipeline.Queue[0].Task != waiting.ID {
		t.Errorf("queue %+v", pipeline.Queue)
	}
	if len(pipeline.Ended) != 1 || pipeline.Ended[0].Task != failed.ID || pipeline.Ended[0].Error != "no such version" ||
		pipeline.Ended[0].Stage != "" {
		t.Errorf("ended %+v", pipeline.Ended)
	}
	process.WriteStdout("Verifying checksum 00aa...\nUnpacking /tmp/a.tar.gz...\n")
	waitFor(t, "the unpacking", func() bool { return running.Stage() == vfox.StageUnpacking })
	process.Exit(0)
	waitFor(t, "the end", func() bool { return running.Status() == state.TaskSucceeded })
	if running.Stage() != vfox.StageInstalled {
		t.Errorf("stage %q", running.Stage())
	}
	encoded, err := json.Marshal(scene.NewPipeline(nil))
	if err != nil || string(encoded) != `{"queue":[],"ended":[]}` {
		t.Errorf("%s %v", encoded, err)
	}
}

func TestTheMapOfAnEnvironment(t *testing.T) {
	installed := []core.InstalledSdk{
		{Name: "nodejs", Versions: []string{"24.11.1", "22.21.0"}, Current: "24.11.1", HasCurrent: true},
		{Name: "maven", Versions: []string{"3.9.16"}},
	}
	projects := []scene.Project{
		{Name: "web", Path: "/work/web", Tools: []state.ProjectTool{{Sdk: "nodejs", Required: "22.21.0", Current: "22.21.0", Plugin: true}}},
		{Name: "api", Path: "/work/api", Tools: []state.ProjectTool{
			{Sdk: "golang", Required: "1.27.0"},
			{Sdk: "maven", Required: "3.9.16", Current: "3.9.16", Plugin: true},
		}},
		{Name: "empty", Path: "/work/empty"},
	}
	installs := []scene.Parcel{{Sdk: "golang", Version: "1.27.0"}, {Sdk: "maven", Version: "3.10.0"}}
	m := scene.NewMap(installed, projects, installs)
	ids := func(layer scene.Layer) []string {
		var out []string
		for _, n := range m.Nodes {
			if n.Layer == layer {
				out = append(out, n.ID+" "+string(n.State))
			}
		}
		return out
	}
	// The plugins by name, with those that a project asks for and that are not added.
	if got, want := ids(scene.LayerPlugins), []string{"plugin:golang missing", "plugin:maven ready", "plugin:nodejs ready"}; !reflect.DeepEqual(got, want) {
		t.Errorf("plugins %q", got)
	}
	// The versions under their plugins, the newest first.
	if got, want := ids(scene.LayerVersions), []string{
		"version:golang@1.27.0 installing", "version:maven@3.10.0 installing", "version:maven@3.9.16 ready",
		"version:nodejs@24.11.1 ready", "version:nodejs@22.21.0 ready",
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("versions %q", got)
	}
	// The top plane over what it uses.
	if got, want := ids(scene.LayerProjects), []string{
		"project:/work/api missing", "global ready", "project:/work/web ready", "project:/work/empty ready",
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("projects %q", got)
	}
	want := []scene.Link{
		{From: "version:nodejs@24.11.1", To: "plugin:nodejs", State: scene.StateReady},
		{From: "global", To: "version:nodejs@24.11.1", State: scene.StateReady},
		{From: "version:nodejs@22.21.0", To: "plugin:nodejs", State: scene.StateReady},
		{From: "project:/work/web", To: "version:nodejs@22.21.0", State: scene.StateReady},
		{From: "version:golang@1.27.0", To: "plugin:golang", State: scene.StateInstalling},
		{From: "project:/work/api", To: "version:golang@1.27.0", State: scene.StateInstalling},
		{From: "version:maven@3.9.16", To: "plugin:maven", State: scene.StateReady},
		{From: "project:/work/api", To: "version:maven@3.9.16", State: scene.StateReady},
		{From: "version:maven@3.10.0", To: "plugin:maven", State: scene.StateInstalling},
	}
	if !reflect.DeepEqual(m.Links, want) {
		t.Errorf("links %+v", m.Links)
	}
}

// The few nodes of a single row stand apart, as far as the plane allows them.
func TestTheNodesOfASingleRowStandApart(t *testing.T) {
	for names, want := range map[string][]float64{
		"a":           {0},
		"a b":         {-0.35, 0.35},
		"a b c":       {-0.7, 0, 0.7},
		"a b c d":     {-1, -1.0 / 3, 1.0 / 3, 1},
		"a b c d e f": {-1, -0.6, -0.2, 0.2, 0.6, 1},
	} {
		var installed []core.InstalledSdk
		for _, name := range strings.Fields(names) {
			installed = append(installed, core.InstalledSdk{Name: name})
		}
		var got []float64
		for _, n := range scene.NewMap(installed, nil, nil).Nodes {
			if n.Kind == scene.KindPlugin {
				got = append(got, n.X)
			}
		}
		if !slices.EqualFunc(got, want, func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }) {
			t.Errorf("%q: %v, want %v", names, got, want)
		}
	}
}

func TestTheNodesOfAPlaneGoOnRows(t *testing.T) {
	var installed []core.InstalledSdk
	for _, name := range strings.Fields("a b c d e f g h") {
		installed = append(installed, core.InstalledSdk{Name: name})
	}
	m := scene.NewMap(installed, nil, nil)
	var xs, zs []float64
	for _, n := range m.Nodes {
		xs, zs = append(xs, n.X), append(zs, n.Z)
		if n.X < -1 || n.X > 1 || n.Z < -1 || n.Z > 1 {
			t.Errorf("%s is off the plane: %v %v", n.ID, n.X, n.Z)
		}
	}
	// A zigzag from side to side: each node to the right of the one before, on the
	// other row, and as far from it as the map shows it, which moves the row at
	// the back to the left by 0.085 of a half depth.
	for i := range 8 {
		z := -0.6
		if i%2 == 1 {
			z = 0.6
		}
		x := -0.949 + float64(i)*1.898/7 + 0.085*z
		if len(xs) != 8 || math.Abs(xs[i]-x) > 1e-9 || math.Abs(zs[i]-z) > 1e-9 {
			t.Fatalf("xs %v zs %v", xs, zs)
		}
	}
}

// What ended last comes first, whatever was queued first.
func TestTheLatestToEndIsTheFirstThatEnded(t *testing.T) {
	runner := testsupport.FixtureRunner()
	long, short := testsupport.NewFakeRunningProcess(), testsupport.NewFakeRunningProcess()
	runner.OnStart("install --yes java@21", func() *testsupport.FakeRunningProcess { return long })
	runner.OnStart("install --yes maven@3.9.16", func() *testsupport.FakeRunningProcess { return short })
	workspace := state.NewWorkspace(state.WorkspaceOptions{
		Runner: runner, SettingsStore: settings.NewMemorySettingsStore(settings.DefaultSettings()),
		Environment: map[string]string{"HOME": t.TempDir()},
		Locator:     vfox.NewVfoxLocator(map[string]string{}, func(path string) bool { return path == "/usr/bin/vfox" }),
		Discover:    testsupport.Discover(),
	})
	t.Cleanup(workspace.Dispose)
	t.Cleanup(func() { long.Exit(0) })
	workspace.Start()
	model := workspace.Local
	model.Vfox.Check()
	install := func(sdk, version string) vfox.VfoxCommand {
		t.Helper()
		command, err := model.Cli.Install(sdk, version)
		if err != nil {
			t.Fatal(err)
		}
		return command
	}
	java := model.Run(install("java", "21"))
	// Another environment installs beside it, and ends first.
	other := workspace.Tasks.View("wsl:Ubuntu", model.Cli, "").Enqueue(install("maven", "3.9.16"))
	short.Exit(0)
	waitFor(t, "the other environment", func() bool { return other.Status() == state.TaskSucceeded })
	// Queued ones are cancelled while the first runs.
	var cancelled []*state.VfoxTask
	for _, version := range []string{"3.9.15", "3.9.14", "3.9.13"} {
		task := model.Run(install("maven", version))
		workspace.Tasks.Cancel(task)
		cancelled = append(cancelled, task)
	}
	long.Exit(1)
	waitFor(t, "the failure", func() bool { return java.Status() == state.TaskFailed })
	pipeline := scene.NewPipeline(workspace.Tasks.Tasks())
	var ended []int
	for _, parcel := range pipeline.Ended {
		ended = append(ended, parcel.Task)
	}
	if want := []int{java.ID, cancelled[2].ID, cancelled[1].ID}; !slices.Equal(ended, want) {
		t.Errorf("ended %v, want %v: the failure that ended last, then the latest cancelled", ended, want)
	}
}

func TestTheSceneOfAnEnvironmentShowsItsProjects(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "app")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, ".vfox.toml"), []byte("[tools]\nmaven = \"3.9.16\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	workspace := state.NewWorkspace(state.WorkspaceOptions{
		Runner: testsupport.FixtureRunner(), SettingsStore: settings.NewMemorySettingsStore(settings.DefaultSettings()),
		Environment: map[string]string{"HOME": t.TempDir()},
		Locator:     vfox.NewVfoxLocator(map[string]string{}, func(path string) bool { return path == "/usr/bin/vfox" }),
		Discover:    testsupport.Discover(),
	})
	t.Cleanup(workspace.Dispose)
	workspace.Start()
	model := workspace.Local
	model.Vfox.Check()
	<-model.Installed.EnsureLoaded()
	if _, err := model.Projects.Add(folder); err != nil {
		t.Fatal(err)
	}
	status, done := model.Projects.Ensure(folder)
	<-done
	if !status.HasValue() {
		t.Fatal(status.Error())
	}
	got := scene.Of(model, workspace.Tasks.Tasks())
	if !slices.ContainsFunc(got.Map.Links, func(link scene.Link) bool {
		return link.From == "project:"+folder && strings.HasPrefix(link.To, "version:maven@")
	}) {
		t.Errorf("links %+v", got.Map.Links)
	}
}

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
		if got := (scene.Parcel{Status: tt.status, Stage: tt.stage}).Station(); got != tt.want {
			t.Errorf("%s at %q is at %d, want %d", tt.status, tt.stage, got, tt.want)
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
