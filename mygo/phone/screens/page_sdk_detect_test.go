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
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// detectFake is a computer with java, which has no version, and a plugin of Java that
// can find installed ones.
func detectFake(t *testing.T) *sdkFake {
	t.Helper()
	fake := newSDKFake(t)
	fake.Inventory = remote.Inventory{
		Vfox:      remote.VfoxStatus{Availability: remote.AvailabilityReady, Version: "1.1.0"},
		Installed: remote.Section[[]remote.InstalledSdk]{Value: []remote.InstalledSdk{{Name: "java"}}},
		Complete:  true,
	}
	fake.Found["java"] = []remote.Detected{
		{Version: "21.0.8", Path: "/usr/lib/jvm/21", Note: "Eclipse Temurin"},
		{Version: "17.0.16", Path: "/usr/lib/jvm/17"},
	}
	return fake
}

// javaPage opens the page of java.
func javaPage(t *testing.T, fake *sdkFake) (*Root, *ui.Tester) {
	t.Helper()
	root := sdkRoot(t, fake)
	root.App().SelectTab(app.TabToolchain)
	tt := sdkWindow(root)
	if !root.App().Push(app.Page{Kind: app.PageSDK, Name: "java"}) {
		t.Fatal("the page of java was refused")
	}
	sdkSettle(tt)
	return root, tt
}

func TestAPluginWithoutAVersionShowsWhatItFinds(t *testing.T) {
	fake := detectFake(t)
	_, tt := javaPage(t, fake)
	sdkWaitText(t, tt, "/usr/lib/jvm/21 · Eclipse Temurin")
	for _, want := range []string{"Versions (0)", "Found on this computer", "21.0.8", "17.0.16", "/usr/lib/jvm/17", "Link", "Add version"} {
		if !sdkHasText(tt, want) {
			t.Errorf("the page has no %q; the frame shows %q", want, tt.Texts())
		}
	}
	sdkShot(t, tt, "page-detected")
	if err := tt.Click("Link"); err != nil {
		t.Fatalf("Click(Link): %v", err)
	}
	sdkWait(t, tt, "the link is not queued", func() bool { return len(sdkTaskRequests(t, fake)) == 1 })
	want := remote.TaskRequest{Operation: remote.RequestLink, Sdk: "java", Version: "21.0.8", Path: "/usr/lib/jvm/21"}
	if got := sdkTaskRequests(t, fake)[0]; got != want {
		t.Errorf("the task is %+v, want %+v", got, want)
	}
}

// The refresh button of what the plugin finds has it look again.
func TestWhatThePluginFindsCanBeLookedForAgain(t *testing.T) {
	fake := detectFake(t)
	fake.Found["java"] = []remote.Detected{}
	_, tt := javaPage(t, fake)
	sdkWaitText(t, tt, "Nothing found")
	asked := len(fake.Requests("GET", "/api/sdks/java/detect"))
	if err := tt.Click("Refresh"); err != nil {
		t.Fatalf("Click(Refresh): %v; the frame shows %q", err, tt.Texts())
	}
	sdkWait(t, tt, "the plugin does not look again", func() bool { return len(fake.Requests("GET", "/api/sdks/java/detect")) > asked })
}

func TestAPluginThatFindsNothingOffersToChooseAFolder(t *testing.T) {
	fake := detectFake(t)
	fake.Found["java"] = []remote.Detected{}
	_, tt := javaPage(t, fake)
	sdkWaitText(t, tt, "Nothing found")
	sdkShot(t, tt, "page-nothing-found")
	if err := tt.Click("Choose a folder…"); err != nil {
		t.Fatalf("Click(Choose a folder…): %v", err)
	}
	sdkSettle(tt)
	sdkWaitText(t, tt, "Link existing SDK")
}

func TestTheDetectionSaysThatItLooksAndWhyItCannot(t *testing.T) {
	fake := detectFake(t)
	fake.Fail["GET /api/sdks/java/detect"] = sdkFailure{Status: 502, Message: "the plugin timed out"}
	_, tt := javaPage(t, fake)
	sdkWaitText(t, tt, "the plugin timed out")
	fake.mu.Lock()
	delete(fake.Fail, "GET /api/sdks/java/detect")
	fake.mu.Unlock()
	if err := tt.Click("Retry"); err != nil {
		t.Fatalf("Click(Retry): %v", err)
	}
	sdkWaitText(t, tt, "21.0.8")
}

func TestNoDetectionForAnOutdatedVfoxOrAPluginThatCannotLook(t *testing.T) {
	for name, change := range map[string]func(*sdkFake){
		"an outdated vfox": func(f *sdkFake) {
			f.Inventory.Vfox = remote.VfoxStatus{Availability: remote.AvailabilityOutdated, Version: "1.0.13"}
		},
		"a plugin that cannot look": func(f *sdkFake) {
			f.Profiles["java"] = remote.Profile{Plugin: "java", Capabilities: &remote.Capabilities{Detect: false}}
		},
		"a plugin that the computer says cannot look": func(f *sdkFake) { delete(f.Found, "java") },
	} {
		t.Run(name, func(t *testing.T) {
			fake := detectFake(t)
			change(fake)
			_, tt := javaPage(t, fake)
			sdkWaitText(t, tt, "No versions installed yet.")
			sdkSettle(tt)
			if sdkHasText(tt, "Found on this computer") {
				t.Errorf("the page looks for installs; the frame shows %q", tt.Texts())
			}
			asked := len(fake.Requests("GET", "/api/sdks/java/detect"))
			if name != "a plugin that the computer says cannot look" && asked != 0 {
				t.Errorf("%d requests for what the plugin finds", asked)
			}
			// The way to link one goes to the folder at once, where the plugin is known
			// not to look.
			if err := tt.Click("More ways to add"); err != nil {
				t.Fatalf("Click(More ways to add): %v", err)
			}
			sdkSettle(tt)
			if err := tt.Click("Link one on this computer…"); err != nil {
				t.Fatalf("Click(Link one on this computer…): %v", err)
			}
			sdkSettle(tt)
			if name == "a plugin that the computer says cannot look" {
				sdkWaitText(t, tt, "Link one on this computer")
				sdkWaitText(t, tt, "This plugin cannot look for installs.")
				return
			}
			sdkWaitText(t, tt, "Link existing SDK")
		})
	}
}

func TestTheLinkDialogListsWhatThePluginFindsAndChoosesAFolder(t *testing.T) {
	fake := detectFake(t)
	fake.Inventory.Installed.Value[0].Versions = []string{"11.0.1"}
	_, tt := javaPage(t, fake)
	sdkWaitText(t, tt, "11.0.1")
	open := func() {
		t.Helper()
		if err := tt.Click("More ways to add"); err != nil {
			t.Fatalf("Click(More ways to add): %v", err)
		}
		sdkSettle(tt)
		if err := tt.Click("Link one on this computer…"); err != nil {
			t.Fatalf("Click(Link one on this computer…): %v", err)
		}
		sdkSettle(tt)
		sdkWaitText(t, tt, "21.0.8")
	}
	open()
	for _, want := range []string{"Link one on this computer", "Choose a folder…", "Close"} {
		if !sdkHasText(tt, want) {
			t.Errorf("the dialog has no %q; the frame shows %q", want, tt.Texts())
		}
	}
	sdkShot(t, tt, "link-detected-dialog")
	if err := tt.Click("Link"); err != nil {
		t.Fatalf("Click(Link): %v", err)
	}
	sdkWait(t, tt, "the link is not queued", func() bool { return len(sdkTaskRequests(t, fake)) == 1 })
	sdkSettle(tt)
	if sdkHasText(tt, "Choose a folder…") {
		t.Errorf("the dialog stays after a link; the frame shows %q", tt.Texts())
	}
	open()
	if err := tt.Click("Choose a folder…"); err != nil {
		t.Fatalf("Click(Choose a folder…): %v", err)
	}
	sdkSettle(tt)
	sdkWaitText(t, tt, "Link existing SDK")
	if sdkHasText(tt, "Link one on this computer") {
		t.Errorf("the first dialog stays behind the folder; the frame shows %q", tt.Texts())
	}
}

func TestThePageUpdatesItsPluginAndOpensTheVersionsToDownload(t *testing.T) {
	fake := detectFake(t)
	fake.Infos["java"] = remote.PluginInfo{Name: "java", Description: "Java from every distribution."}
	root, tt := javaPage(t, fake)
	sdkWaitText(t, tt, "Java from every distribution.")
	if err := tt.Click("Update"); err != nil {
		t.Fatalf("Click(Update): %v", err)
	}
	sdkWait(t, tt, "the update is not queued", func() bool { return len(sdkTaskRequests(t, fake)) == 1 })
	if got := sdkTaskRequests(t, fake)[0]; got != (remote.TaskRequest{Operation: remote.RequestUpdate, Sdk: "java"}) {
		t.Errorf("the task is %+v", got)
	}
	if err := tt.Click("Add version"); err != nil {
		t.Fatalf("Click(Add version): %v", err)
	}
	sdkSettle(tt)
	want := app.Page{Kind: app.PageDownload, Name: "java"}
	if top, _ := root.App().Top(); top != want {
		t.Errorf("the page is %v, want %v", top, want)
	}
	sdkWaitText(t, tt, "0 versions")
	if !sdkHasText(tt, "Download a version") || !sdkHasText(tt, "java") {
		t.Errorf("the page does not say what is downloaded; the frame shows %q", tt.Texts())
	}
}

func TestVersionTags(t *testing.T) {
	tasksInEnglish(t)
	marks := remote.VersionMarks{LinkedTo: "/opt/node", CopyOf: "20.1.0", Aliases: []string{"lts", "iron"}}
	aliases := []remote.VersionAlias{
		{Sdk: "nodejs", Alias: "lts", Target: "nodejs@20"},
		{Sdk: "nodejs", Alias: "web", Target: "20"},
		{Sdk: "nodejs", Alias: "other", Target: "nodejs@22"},
		{Sdk: "golang", Alias: "go", Target: "golang@20"},
	}
	projects := []remote.Project{
		{Name: "app", Tools: []remote.ProjectTool{{Sdk: "nodejs", Current: "20"}}},
		{Name: "web", Tools: []remote.ProjectTool{{Sdk: "nodejs", Current: "22"}, {Sdk: "golang", Current: "20"}}},
		{Name: "docs", Tools: []remote.ProjectTool{{Sdk: "nodejs", Required: "20"}}},
	}
	var labels []string
	for _, tag := range sdkVersionTags("nodejs", "20", true, marks, aliases, projects) {
		labels = append(labels, tag.Label)
	}
	want := []string{"Global", "In app", "Linked", "Copy of 20.1.0", "@lts", "@iron", "@web"}
	if !slices.Equal(labels, want) {
		t.Errorf("the tags are %q, want %q", labels, want)
	}
	if tags := sdkVersionTags("nodejs", "18", false, remote.VersionMarks{}, aliases, projects); len(tags) != 0 {
		t.Errorf("a plain version has the tags %+v", tags)
	}
	i18n.SetLanguage(i18n.Chinese)
	chinese := sdkVersionTags("nodejs", "20", true, remote.VersionMarks{CopyOf: "18"}, nil, projects)
	if got := []kit.TagSpec{chinese[0], chinese[1], chinese[2]}; got[0].Label != "全局" || got[1].Label != "项目：app" || got[2].Label != "副本（18）" {
		t.Errorf("the tags in Chinese are %+v", chinese)
	}
}

func TestALinkedVersionShowsWhereItPoints(t *testing.T) {
	fake := detectFake(t)
	fake.Inventory.Installed.Value[0] = remote.InstalledSdk{
		Name: "java", Versions: []string{"system"},
		Marks: map[string]remote.VersionMarks{"system": {LinkedTo: "/usr/lib/jvm/default"}},
	}
	fake.Projects = &remote.Projects{Projects: []remote.Project{
		{Path: "/w/app", Name: "app", File: true, Tools: []remote.ProjectTool{{Sdk: "java", Required: "system", Current: "system"}}},
	}}
	_, tt := javaPage(t, fake)
	sdkWaitText(t, tt, "/usr/lib/jvm/default")
	sdkWaitText(t, tt, "In app")
	if !sdkHasText(tt, "Linked") {
		t.Errorf("the version is not tagged as linked; the frame shows %q", tt.Texts())
	}
}
