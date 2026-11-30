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

package screens

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/scene"
	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
)

// picturedMap is the map of the fake computer: a project that misses a version of
// maven, which is not added, beside the global version of go.
func picturedMap() scene.Map {
	return scene.Map{
		Nodes: []scene.Node{
			{ID: "global", Layer: scene.LayerProjects, Kind: scene.KindGlobal, State: scene.StateReady, X: -0.35},
			{ID: "project:/work/shop", Layer: scene.LayerProjects, Kind: scene.KindProject, Label: "shop", Path: "/work/shop", State: scene.StateMissing, X: 0.35},
			{ID: "version:go@1.22.0", Layer: scene.LayerVersions, Kind: scene.KindVersion, Label: "1.22.0", Sdk: "go", State: scene.StateReady, X: -0.35},
			{ID: "version:maven@3.9.16", Layer: scene.LayerVersions, Kind: scene.KindVersion, Label: "3.9.16", Sdk: "maven", State: scene.StateMissing, X: 0.35},
			{ID: "plugin:go", Layer: scene.LayerPlugins, Kind: scene.KindPlugin, Label: "go", Sdk: "go", Versions: 1, State: scene.StateReady, X: -0.35},
			{ID: "plugin:maven", Layer: scene.LayerPlugins, Kind: scene.KindPlugin, Label: "maven", Sdk: "maven", State: scene.StateMissing, X: 0.35},
		},
		Links: []scene.Link{
			{From: "global", To: "version:go@1.22.0", State: scene.StateReady},
			{From: "version:go@1.22.0", To: "plugin:go", State: scene.StateReady},
			{From: "project:/work/shop", To: "version:maven@3.9.16", State: scene.StateMissing},
			{From: "version:maven@3.9.16", To: "plugin:maven", State: scene.StateMissing},
		},
	}
}

// pictureDesktop is a computer whose pictures are those of pictured.
func pictureDesktop(t *testing.T, pictured scene.Scene) *pairDesktop {
	t.Helper()
	body, err := json.Marshal(pictured)
	if err != nil {
		t.Fatal(err)
	}
	fd := newPairDesktop(t)
	fd.scene = string(body)
	return fd
}

// hasLabel reports whether the frame has an element whose name starts with
// prefix.
func hasLabel(tt *ui.Tester, prefix string) bool {
	return slices.ContainsFunc(tt.Texts(), func(s string) bool { return strings.HasPrefix(s, prefix) })
}

// TestTheOverviewDrawsTheMapOrListsWhatIsInUse checks that the overview shows the
// map of what is in use, that the choice of the lists is kept, and that a phone
// that comes back shows them.
func TestTheOverviewDrawsTheMapOrListsWhatIsInUse(t *testing.T) {
	fd := pictureDesktop(t, scene.Scene{Map: picturedMap()})
	root := pairSavedRoot(t, fd.server.URL, fd.certificate, true)
	pairStartService(t, root)
	tt := ui.NewTester(root.View, 480, 900)
	description := message("mapDescription", "projects", 1, "versions", 2, "plugins", 2)
	pairWaitUntil(t, tt, "the map", func() bool { _, ok := tt.Find(description); return ok })
	if hasText(tt, "1.22.0") {
		t.Errorf("the lists show beside the map: %q", tt.Texts())
	}
	pairSavePicture(t, tt, "overview-map")
	if err := tt.Click("List"); err != nil {
		t.Fatalf("Click(List): %v", err)
	}
	pairWaitFor(t, tt, "1.22.0")
	if _, ok := tt.Find(description); ok {
		t.Error("the map shows beside the lists")
	}
	if !loadOverviewView().List {
		t.Error("the choice of the lists is not kept")
	}
	// Another window of the same phone reads the choice.
	again, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if !again.prefersList() {
		t.Error("a phone that comes back does not show the lists")
	}
	if err := tt.Click("Map"); err != nil {
		t.Fatalf("Click(Map): %v", err)
	}
	pairWaitUntil(t, tt, "the map again", func() bool { _, ok := tt.Find(description); return ok })
	if loadOverviewView().List {
		t.Error("the choice of the map is not kept")
	}
}

// TestWhatTheMapOpens checks where a press on each kind of node leads.
func TestWhatTheMapOpens(t *testing.T) {
	fd := pictureDesktop(t, scene.Scene{Map: picturedMap()})
	m := picturedMap()
	for _, tc := range []struct {
		node string
		page app.Page
		tab  app.Tab
	}{
		{node: "project:/work/shop", page: app.Page{Kind: app.PageProject, Name: "/work/shop"}},
		{node: "global", tab: app.TabToolchain},
		{node: "version:go@1.22.0", page: app.Page{Kind: app.PageSDK, Name: "go"}},
		{node: "plugin:go", page: app.Page{Kind: app.PageSDK, Name: "go"}},
		// What is missing leads to the project that misses it.
		{node: "version:maven@3.9.16", page: app.Page{Kind: app.PageProject, Name: "/work/shop"}},
		{node: "plugin:maven", page: app.Page{Kind: app.PageProject, Name: "/work/shop"}},
	} {
		root := pairSavedRoot(t, fd.server.URL, fd.certificate, true)
		i := slices.IndexFunc(m.Nodes, func(n scene.Node) bool { return n.ID == tc.node })
		root.openNode(m, m.Nodes[i])
		if tc.page != (app.Page{}) {
			if top, _ := root.App().Top(); top != tc.page {
				t.Errorf("%s opens %v, want %v", tc.node, top, tc.page)
			}
		} else if root.App().Tab() != tc.tab || len(root.App().Pages()) != 0 {
			t.Errorf("%s opens the tab %v with %v, want %v", tc.node, root.App().Tab(), root.App().Pages(), tc.tab)
		}
	}
	if got, want := nodeSays(m.Nodes[1]), "Project shop, which misses versions"; got != want {
		t.Errorf("the project says %q, want %q", got, want)
	}
}

// TestTheOverviewShowsTheInstallationOnTheConveyor checks that the conveyor shows
// the installation that runs, with its stages in words and the way to the tasks, in
// the language of the phone.
func TestTheOverviewShowsTheInstallationOnTheConveyor(t *testing.T) {
	progress := 0.42
	fd := pictureDesktop(t, scene.Scene{
		Pipeline: scene.Pipeline{
			Current: &scene.Parcel{Task: 2, Sdk: "java", Version: "25", Status: scene.StatusRunning, Stage: scene.StageDownloading, Progress: &progress},
			Queue:   []scene.Parcel{{Task: 3, Sdk: "maven", Version: "3.9.16", Status: scene.StatusQueued}},
		},
	})
	root := pairSavedRoot(t, fd.server.URL, fd.certificate, true)
	pairStartService(t, root)
	i18n.SetLanguage(i18n.Chinese)
	tt := ui.NewTester(root.View, 480, 900)
	for _, want := range []string{"进行中", "解析, 已完成", "下载 42%, 进行中", "校验, 未开始", "全部任务"} {
		pairWaitUntil(t, tt, want, func() bool { _, ok := tt.Find(want); return ok || hasText(tt, want) })
	}
	if !hasLabel(tt, "正在安装 java 25") {
		t.Errorf("the conveyor says nothing of the installation: %q", tt.Texts())
	}
	pairSavePicture(t, tt, "overview-conveyor-zh")
	// The other modes of the picture, from the choice in the header, which the
	// phone keeps.
	current := "传送带"
	for _, mode := range []struct{ name, want string }{{"轨道仪表", "orbit"}, {"织机", "loom"}, {"船闸", "locks"}, {"节拍", "rhythm"}} {
		if err := tt.Click("动画：" + current); err != nil {
			t.Fatalf("open the choice at %s: %v", current, err)
		}
		current = mode.name
		tt.Frame()
		if err := tt.Click(mode.name); err != nil {
			t.Fatalf("Click(%s): %v", mode.name, err)
		}
		tt.Frame()
		if got := loadOverviewView().Activity; got != mode.want {
			t.Errorf("after %s the phone keeps %q, want %q", mode.name, got, mode.want)
		}
		pairSavePicture(t, tt, "overview-"+mode.want+"-zh")
	}
}

// TestAComputerWithoutPicturesHasTheLists checks an older computer, which answers
// nothing about the pictures: the overview lists what is in use, without the choice.
func TestAComputerWithoutPicturesHasTheLists(t *testing.T) {
	fd := newPairDesktop(t)
	tt := overviewPaired(t, fd)
	pairWaitFor(t, tt, "1.22.0")
	for _, absent := range []string{"Map", "List"} {
		if hasText(tt, absent) {
			t.Errorf("a computer without pictures offers %q: %q", absent, tt.Texts())
		}
	}
}
