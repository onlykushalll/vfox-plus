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

package vfox_test

import (
	"errors"
	"reflect"
	"testing"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
)

func TestParseDetectionReadsWhatIsLeftOutAndWhy(t *testing.T) {
	// The lines of vfox 1.1.0, and that of the alias of vfox after it.
	got := vfox.ParseDetection("Java", "Skipping 17: a version of that name is already installed\r\n"+
		"Skipping 21-x64: /opt/a is already linked as b/jdk is already linked as 21-system\n"+
		"Skipping lts: an alias of that name already points to 21.0.4+7-tem\n"+
		"Skipping old: the plugin found it twice\n"+
		"Skipping nothing\n"+
		"Skipping not a name: a version of that name is already installed\n"+
		"Found:\n"+
		"  java@21  /usr/lib/jvm/java-21  (Temurin (LTS))\n"+
		"  maven@3  /not/of/java\n"+
		"  java@22  C:\\Program Files (x86)\\Java\\jdk-22\n")
	want := vfox.Detection{
		Found: []vfox.DetectedInstall{
			{Version: "21", Path: "/usr/lib/jvm/java-21", Note: "Temurin (LTS)"},
			{Version: "22", Path: `C:\Program Files (x86)\Java\jdk-22`},
		},
		Skipped: []vfox.SkippedInstall{
			{Version: "17", Reason: vfox.SkipInstalled, Existing: "17", Message: "17: a version of that name is already installed"},
			{
				Version: "21-x64", Reason: vfox.SkipLinked, Path: "/opt/a is already linked as b/jdk", Existing: "21-system",
				Message: "21-x64: /opt/a is already linked as b/jdk is already linked as 21-system",
			},
			{Version: "lts", Reason: vfox.SkipAlias, Existing: "21.0.4+7-tem", Message: "lts: an alias of that name already points to 21.0.4+7-tem"},
			{Version: "old", Reason: vfox.SkipOther, Message: "old: the plugin found it twice"},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v\nwant %#v", got, want)
	}
	// Nothing new, with what is left out, and nothing at all.
	none := vfox.ParseDetection("nodejs", "Skipping 22: a version of that name is already installed\nNo new nodejs installations found.\n")
	if none.Found != nil || len(none.Skipped) != 1 {
		t.Errorf("%#v", none)
	}
	if empty := vfox.ParseDetection("nodejs", ""); empty.Found != nil || empty.Skipped != nil {
		t.Errorf("%#v", empty)
	}
}

// brokenOutput is what vfox 1.1.0 says on Windows of a plugin that reads the
// output of a program line by line, as vfox-golang does (captured on Linux with a
// handle without lines).
const brokenOutput = "plugin [Detect] method error: C:\\Users\\u\\.vfox\\plugin\\golang\\hooks\\detect.lua:44: attempt to call a non-function object\n" +
	"stack traceback:\n\tC:\\Users\\u\\.vfox\\plugin\\golang\\hooks\\detect.lua:44: in main chunk\n\t[G]: ?\n"

func TestDetectionSaysThatVfoxCannotRunAPluginOnWindows(t *testing.T) {
	runner := testsupport.FixtureRunner().
		On("link --detect golang", core.ProcessOutput{ExitCode: 1, Stderr: brokenOutput}).
		On("link --detect java", core.ProcessOutput{ExitCode: 1, Stderr: "plugin [Detect] method error: attempt to index a nil value\n"}).
		On("link --detect testsdk", core.ProcessOutput{ExitCode: 1, Stderr: "testsdk: the plugin cannot detect SDKs installed elsewhere\n"})
	for _, c := range []struct {
		os, version string
		broken      bool
	}{
		{"windows", "1.1.0", true},
		{"windows", "", true},
		{"windows", "1.2.0", false},
		{"linux", "1.1.0", false},
		{"darwin", "1.1.0", false},
	} {
		config := vfox.DefaultLaunchConfig()
		config.OS = c.os
		cli := vfox.NewClient(runner, config)
		cli.SetVersion(c.version)
		_, err := cli.Detection("golang")
		var failure *vfox.VfoxError
		if errors.Is(err, vfox.ErrDetectBrokenOnWindows) != c.broken || !errors.As(err, &failure) {
			t.Errorf("%s with vfox %q: %v", c.os, c.version, err)
		}
		if failure != nil && failure.Message != "attempt to call a non-function object" {
			t.Errorf("the sentence of vfox is %q", failure.Message)
		}
		// Another failure of a plugin is only that.
		if _, err := cli.Detection("java"); errors.Is(err, vfox.ErrDetectBrokenOnWindows) || err == nil {
			t.Errorf("%s: java %v", c.os, err)
		}
	}
	cli := vfox.NewClient(runner, vfox.DefaultLaunchConfig())
	if _, err := cli.Detection("testsdk"); !errors.Is(err, vfox.ErrDetectUnsupported) {
		t.Errorf("%v", err)
	}
	if _, err := cli.Detection("--yes"); err == nil {
		t.Error("an option as a name")
	}
}

func TestLinkNames(t *testing.T) {
	for name, valid := range map[string]bool{
		"system": true, "21.0.8+9-tem": true, "3.12_x": true, "v1": true,
		"": false, "latest": false, "-x": false, "a b": false, "a@b": false, "a/b": false, "@": false,
	} {
		if vfox.IsValidLinkName(name) != valid {
			t.Errorf("%q: valid = %v", name, !valid)
		}
	}
}
