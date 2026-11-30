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
	"reflect"
	"strconv"
	"testing"

	"github.com/version-fox/vfox-plus/mygo/core/scene"
)

// tools is a map of count plugins with a version of each in use, and of
// projects projects.
func tools(count, projects int) scene.Map {
	var m scene.Map
	for i := range projects {
		m.Nodes = append(m.Nodes, scene.Node{ID: "project:" + strconv.Itoa(i), Layer: scene.LayerProjects, Kind: scene.KindProject})
	}
	for i := range count {
		name := "p" + strconv.Itoa(i)
		m.Nodes = append(m.Nodes,
			scene.Node{ID: "version:" + name, Layer: scene.LayerVersions, Kind: scene.KindVersion, Sdk: name, Label: "1"},
			scene.Node{ID: "plugin:" + name, Layer: scene.LayerPlugins, Kind: scene.KindPlugin, Sdk: name, Label: name})
	}
	return m
}

func TestAMapIsCrowdedByItsNodes(t *testing.T) {
	for _, tt := range []struct {
		plugins, projects int
		wide, narrow      bool
	}{
		{4, 2, false, false}, {8, 8, false, false}, {9, 2, false, true}, {2, 9, false, true},
		{12, 12, false, true}, {13, 0, true, true}, {2, 13, true, true},
	} {
		m := tools(tt.plugins, tt.projects)
		if wide, narrow := m.Crowded(false), m.Crowded(true); wide != tt.wide || narrow != tt.narrow {
			t.Errorf("%d plugins and %d projects: wide %t, narrow %t", tt.plugins, tt.projects, wide, narrow)
		}
	}
}

func TestMergedPutsTheVersionsInUseIntoTheirPlugins(t *testing.T) {
	front := 0.5
	version := func(sdk, label string, state scene.NodeState) scene.Node {
		return scene.Node{ID: "v:" + sdk + label, Layer: scene.LayerVersions, Kind: scene.KindVersion, Sdk: sdk, Label: label, State: state}
	}
	plugin := func(sdk string, state scene.NodeState) scene.Node {
		return scene.Node{ID: "plugin:" + sdk, Layer: scene.LayerPlugins, Kind: scene.KindPlugin, Sdk: sdk, Label: sdk, State: state}
	}
	installing := version("go", "1.28", scene.StateInstalling)
	installing.Progress = &front
	m := scene.Map{
		Nodes: []scene.Node{
			{ID: "global", Layer: scene.LayerProjects, Kind: scene.KindGlobal, State: scene.StateReady},
			{ID: "project:a", Layer: scene.LayerProjects, Kind: scene.KindProject, State: scene.StateMissing},
			version("go", "1.27", scene.StateReady), installing,
			version("java", "25", scene.StateReady), version("java", "21", scene.StateReady), version("java", "8", scene.StateMissing),
			version("node", "24", scene.StateReady), version("node", "22", scene.StateReady),
			version("ruby", "3", scene.StateMissing),
			plugin("go", scene.StateReady), plugin("java", scene.StateReady), plugin("node", scene.StateReady),
			plugin("ruby", scene.StateMissing), plugin("zig", scene.StateReady),
		},
		Links: []scene.Link{
			{From: "global", To: "v:go1.27", State: scene.StateReady},
			{From: "global", To: "v:java21", State: scene.StateReady},
			{From: "global", To: "v:node22", State: scene.StateReady},
			{From: "project:a", To: "v:java25", State: scene.StateReady},
			{From: "project:a", To: "v:java8", State: scene.StateMissing},
			{From: "project:a", To: "v:node24", State: scene.StateReady},
			{From: "project:a", To: "v:ruby3", State: scene.StateMissing},
			{From: "v:go1.28", To: "plugin:go", State: scene.StateInstalling},
			{From: "v:java8", To: "plugin:java", State: scene.StateMissing},
		},
	}
	merged := m.Merged()
	shown := map[string]scene.Node{}
	for _, n := range merged.Nodes {
		if n.Kind == scene.KindVersion {
			t.Errorf("a version is left: %s", n.ID)
		}
		shown[n.ID] = n
	}
	for id, want := range map[string]struct {
		state scene.NodeState
		uses  []scene.Use
	}{
		// What installs comes first, then what is missing, then the global one.
		"plugin:go":   {scene.StateInstalling, []scene.Use{{Version: "1.28", State: scene.StateInstalling}, {Version: "1.27", State: scene.StateReady}}},
		"plugin:java": {scene.StateMissing, []scene.Use{{Version: "8", State: scene.StateMissing}, {Version: "21", State: scene.StateReady}, {Version: "25", State: scene.StateReady}}},
		"plugin:node": {scene.StateReady, []scene.Use{{Version: "22", State: scene.StateReady}, {Version: "24", State: scene.StateReady}}},
		// A plugin that is not added stays missing, and one that nothing uses
		// keeps its state.
		"plugin:ruby": {scene.StateMissing, []scene.Use{{Version: "3", State: scene.StateMissing}}},
		"plugin:zig":  {scene.StateReady, nil},
	} {
		if got := shown[id]; got.State != want.state || !reflect.DeepEqual(got.InUse, want.uses) {
			t.Errorf("%s is %s with %v, want %s with %v", id, got.State, got.InUse, want.state, want.uses)
		}
	}
	if got := shown["plugin:go"].Progress; got == nil || *got != front {
		t.Errorf("go is %v far", got)
	}
	want := []scene.Link{
		{From: "global", To: "plugin:go", State: scene.StateReady},
		{From: "global", To: "plugin:java", State: scene.StateReady},
		{From: "global", To: "plugin:node", State: scene.StateReady},
		{From: "project:a", To: "plugin:java", State: scene.StateMissing},
		{From: "project:a", To: "plugin:node", State: scene.StateReady},
		{From: "project:a", To: "plugin:ruby", State: scene.StateMissing},
	}
	if !reflect.DeepEqual(merged.Links, want) {
		t.Errorf("links %v", merged.Links)
	}
	// What is missing opens the project that misses it.
	if project, ok := m.MissedBy(shown["plugin:java"]); !ok || project.ID != "project:a" {
		t.Errorf("java is missed by %v", project.ID)
	}
}
