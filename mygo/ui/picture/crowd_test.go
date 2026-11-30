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
	"fmt"
	"strings"
	"testing"
	"time"

	mui "github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/scene"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/state"
	layout "github.com/version-fox/vfox-plus/mygo/state/scene"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/picture"
)

// officialMap is the map of the machine of testsupport.OfficialRunner: every
// official plugin, with projects that use them, some of which miss versions, and
// an installation.
func officialMap(more ...string) scene.Map {
	installed := vfox.MergeInstalledSdks(
		vfox.ParseInstalledTree(testsupport.FixtureOutput("list-official", 0).Stdout),
		vfox.ParseCurrent(testsupport.FixtureOutput("current-official", 0).Stdout))
	project := func(name string, tools ...string) layout.Project {
		p := layout.Project{Name: name, Path: "/home/me/" + name}
		for _, tool := range tools {
			sdk, version, _ := strings.Cut(tool, " ")
			one := state.ProjectTool{Sdk: sdk, Required: version, Plugin: true}
			for _, found := range installed {
				for _, there := range found.Versions {
					if found.Name == sdk && there == version {
						one.Current = version
					}
				}
			}
			p.Tools = append(p.Tools, one)
		}
		return p
	}
	projects := []layout.Project{
		project("polyglot-monorepo", "clang 23.1.6", "cmake 3.31.10", "dart 3.11.0", "deno 2.9.7",
			"dotnet 10.0.0-rc.2", "elixir 1.19.4-otp-28", "erlang 28.5.0.2", "etcd 3.6.7",
			"flutter 3.47.9-x64", "golang 1.28.0", "gradle 8.14.3", "groovy 4.0.29", "java 21", "kotlin 2.2.21",
			"maven 3.9.16", "nodejs 22.21.0", "php 8.2", "python 3.14.4", "scala 2.13.17", "zig 0.16.0"),
		project("payments-api", "java 21.0.12.1+1-tem", "maven 3.9.16", "nodejs 24.11.1"),
		project("mobile-app", "flutter 3.47.9-x64", "dart 3.10.4", "kotlin 2.2.21", "gradle 8.14.3", "nodejs 20.19.5"),
		project("ml-research", "python 3.16.0a2", "clang 22.1.3", "erlang 29.1.2", "elixir 1.20.5"),
		project("legacy-services", "java 17-system", "groovy 4.0.29", "scala 2.13.17", "php 8.3.28", "dotnet 8.0.22"),
	}
	for _, name := range more {
		projects = append(projects, project(name, "java 21.0.12.1+1-tem", "nodejs 24.11.1"))
	}
	progress := 0.42
	installs := []scene.Parcel{{Task: 1, Sdk: "golang", Version: "1.28.0", Status: scene.StatusRunning,
		Stage: scene.StageDownloading, Progress: &progress}}
	return layout.NewMap(installed, projects, installs)
}

// drawCrowd shows the map of officialMap in a picture as tall as it asks to be.
func drawCrowd(t *testing.T, width int, dark, reduced bool) *atlasHarness {
	t.Helper()
	h := drawAtlas(t, width, 900, dark, reduced, officialMap())
	h.advance(8 * time.Second)
	return h
}

func TestACrowdedAtlasShowsEveryPluginAndProject(t *testing.T) {
	for _, window := range []struct {
		name  string
		width int
		dark  bool
	}{{"wide", 1100, false}, {"dark", 1100, true}, {"medium", 700, false}, {"narrow", 400, false}} {
		h := drawCrowd(t, window.width, window.dark, true)
		h.picture("atlas-crowd-" + window.name)
		merged := h.spec.Map.Merged()
		for _, n := range merged.Nodes {
			if x, y := h.find(n.ID); x == 0 && y == 0 {
				t.Errorf("%s: %s cannot be pointed at", window.name, n.ID)
			}
		}
	}
}

// Only the rivers of what is lit have a current on a crowded map, so it asks for
// no frame with nothing pointed at, and none under the pointer where the
// processor of a computer draws it, which can take longer for a frame of the flow
// than the time between two frames. The front of an installation moves there too.
func TestTheWaterOfACrowdedAtlasRestsOnTheProcessor(t *testing.T) {
	for _, drawn := range []struct {
		name    string
		flowing bool
	}{{"on the processor", false}, {"without masks", true}} {
		t.Run(drawn.name, func(t *testing.T) {
			if drawn.flowing {
				picture.Maskless(t)
			}
			h := drawAtlas(t, 400, 900, false, false, rested(officialMap()))
			frames := 0
			h.env.Painting = func() { frames++ }
			// moves reports whether the map changes, or asks for frames, in a
			// second.
			moves := func() bool {
				frames = 0
				changed := !h.still()
				return changed || frames > 0
			}
			if moves() {
				t.Error("the water moves with nothing pointed at")
			}
			x, y := h.find("plugin:java")
			h.tester.Move(x, y)
			h.advance(time.Second)
			if moves() != drawn.flowing {
				t.Errorf("the water moves under the pointer: %v", !drawn.flowing)
			}
			h.tester.Move(-10, -10)
			h.advance(time.Second)
			if moves() {
				t.Error("the water moves after the pointer left")
			}
			if !drawn.flowing && drawAtlas(t, 400, 900, false, false, officialMap()).still() {
				t.Error("the front of an installation does not move")
			}
		})
	}
}

// The pill of a plugin of a crowded map starts below the line of its name, whose
// descenders show, and ends above the shape of the row before, also with large
// text.
func TestThePillsOfACrowdedAtlasLeaveTheNamesWhole(t *testing.T) {
	for _, scale := range []float32{1, 1.3, 2} {
		painted := false
		draw(t, 300, 300, false, true, func(k kit.Ctx) {
			mui.Box(k.Context).Fill().Draw(func(p *mui.Painter, _ mui.Rect) {
				painted = true
				name, top, bottom, next := picture.ToolText(p, k.Colors(), scale)
				if top < name || bottom > next {
					t.Errorf("text %v: the pill is at %v to %v, the name ends at %v and the next row starts at %v",
						scale, top, bottom, name, next)
				}
			})
		})
		if !painted {
			t.Fatalf("text %v: nothing is painted", scale)
		}
	}
}

// No shape, name or pill of a node of a crowded map meets those of another, and all
// are within the picture, also on the narrowest phone, with large text and with
// many projects.
func TestTheNodesOfACrowdedAtlasDoNotMeet(t *testing.T) {
	var many []string
	for i := range 25 {
		many = append(many, fmt.Sprintf("service-%02d", i+1))
	}
	for _, m := range []struct {
		name string
		m    scene.Map
	}{{"five projects", officialMap()}, {"thirty projects", officialMap(many...)}} {
		for _, window := range []struct {
			window, picture float32
		}{{360, 328}, {411, 379}, {600, 568}, {700, 668}, {1100, 1068}} {
			for _, scale := range []float32{1, 1.15, 1.3} {
				draw(t, 300, 300, false, true, func(k kit.Ctx) {
					mui.Box(k.Context).Fill().Draw(func(p *mui.Painter, _ mui.Rect) {
						spec := picture.AtlasSpec{Map: m.m, Global: "Global"}
						found := picture.Collisions(p, spec, window.window < 560, window.picture, scale)
						for _, collision := range found[:min(len(found), 5)] {
							t.Errorf("%s, %v dp, text %v: %s (%d in all)", m.name, window.window, scale, collision, len(found))
						}
					})
				})
			}
		}
	}
}

// The pills of a crowded map say the versions whole, as 10.0.100 with the count of
// the others, also on a narrow phone, where it has fewer columns.
func TestTheVersionsOfACrowdedAtlasShowWhole(t *testing.T) {
	for _, window := range []struct {
		window, picture float32
	}{{360, 328}, {411, 379}, {480, 448}, {700, 668}, {1100, 1068}} {
		spec := picture.AtlasSpec{Map: officialMap(), Global: "Global"}
		if cut := picture.CutVersions(spec, window.window < 560, window.picture); len(cut) > 0 {
			t.Errorf("%v dp: %s", window.window, strings.Join(cut, "; "))
		}
	}
}

func TestACrowdedAtlasOpensItsPluginsAndProjects(t *testing.T) {
	h := drawCrowd(t, 1100, false, false)
	x, y := h.find("plugin:java")
	h.tester.Move(x, y)
	h.advance(time.Second)
	h.picture("atlas-crowd-hover")
	h.tester.ClickAt(x, y)
	h.advance(time.Second)
	x, y = h.find("project:/home/me/mobile-app")
	h.tester.Move(x, y)
	h.advance(time.Second)
	h.picture("atlas-crowd-hover-project")
	h.tester.ClickAt(x, y)
	h.advance(time.Second)
	if want := []string{"plugin:java", "project:/home/me/mobile-app"}; strings.Join(h.opened, " ") != strings.Join(want, " ") {
		t.Errorf("opened %v, want %v", h.opened, want)
	}
}

func TestACrowdedAtlasIsWalkedByTheKeyboard(t *testing.T) {
	h := drawCrowd(t, 1100, false, false)
	h.tester.Key(0, mui.KeyTab)
	h.advance(300 * time.Millisecond)
	// From the global versions in the front rows, up to the rows of the plugins
	// behind them, then along one.
	for _, key := range []mui.Key{mui.KeyUp, mui.KeyUp, mui.KeyRight} {
		h.tester.Key(0, key)
		h.advance(300 * time.Millisecond)
	}
	h.picture("atlas-crowd-keyboard")
	h.tester.Key(0, mui.KeyEnter)
	h.advance(300 * time.Millisecond)
	if len(h.opened) != 1 || !strings.HasPrefix(h.opened[0], "plugin:") {
		t.Errorf("two rows up opened %v", h.opened)
	}
}
