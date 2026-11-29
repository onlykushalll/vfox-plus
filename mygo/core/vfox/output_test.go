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
	"reflect"
	"testing"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
)

func TestParseVfoxVersion(t *testing.T) {
	if got := vfox.ParseVfoxVersion("vfox version 1.1.0\n"); got != "1.1.0" {
		t.Errorf("got %q", got)
	}
	if got := vfox.ParseVfoxVersion("vfox version 2.0.0-beta.1"); got != "2.0.0-beta.1" {
		t.Errorf("got %q", got)
	}
	if got := vfox.ParseVfoxVersion("command not found"); got != "" {
		t.Errorf("got %q", got)
	}
}

func TestParseCurrent(t *testing.T) {
	got := vfox.ParseCurrent("go -> vv1.2\n")
	want := []vfox.CurrentVersion{{Name: "go", Version: "v1.2", HasVersion: true}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v", got)
	}
	got = vfox.ParseCurrent("Warning: something\njava -> \x1b[92mv21\x1b[0m\nmaven -> N/A \nbad name -> v1\n")
	if len(got) != 2 || got[0] != (vfox.CurrentVersion{Name: "java", Version: "21", HasVersion: true}) || got[1].Name != "maven" || got[1].HasVersion {
		t.Errorf("got %#v", got)
	}
	// A vfox after 1.1.0 says why where the version that a file asks for is not installed.
	got = vfox.ParseCurrent("ninja -> N/A (1.11.1 in project scope, not installed)\n")
	if len(got) != 1 || got[0] != (vfox.CurrentVersion{Name: "ninja"}) {
		t.Errorf("got %#v", got)
	}
}

func TestParseInstalledTree(t *testing.T) {
	got := vfox.ParseInstalledTree("All installed sdk versions\n└──maven\n")
	if len(got) != 1 || got[0].Name != "maven" || len(got[0].Versions) != 0 {
		t.Fatalf("got %#v", got)
	}
	got = vfox.ParseInstalledTree("All installed sdk versions\n\n└─┬nodejs\n  └──24.11.1\n\n")
	if len(got) != 1 || !reflect.DeepEqual(got[0].Versions, []string{"24.11.1"}) {
		t.Fatalf("got %#v", got)
	}
	if got := vfox.ParseInstalledTree("  └──24.11.1\n"); len(got) != 0 {
		t.Errorf("versions before any plugin must be ignored, got %#v", got)
	}
	// vfox 1.1.0 appends link and alias annotations to the version.
	got = vfox.ParseInstalledTree("All installed sdk versions\n├─┬java\n│ └──17-system (linked → /usr/lib/jvm/java-17) [alias: j17]\n└─┬nodejs\n  └──24.11.1\n")
	if len(got) != 2 || !reflect.DeepEqual(got[0].Versions, []string{"17-system"}) || !reflect.DeepEqual(got[1].Versions, []string{"24.11.1"}) {
		t.Errorf("link and alias annotations must be left out, got %#v", got)
	}
}

func TestParseInstalledTreeStripsCurrentMarker(t *testing.T) {
	got := vfox.ParseInstalledTree("-> 17-system (linked → /tmp/jdk) [alias: j17] <— current\n")
	if len(got) != 0 {
		t.Errorf("a single-sdk list has no plugin line, got %#v", got)
	}
}

func TestCompareVersions(t *testing.T) {
	for _, tc := range []struct {
		left, right string
		want        int
	}{
		{"1.1.0", "1.1.0", 0},
		{"1.10.0", "1.2.0", 1},
		{"1.0.13", "1.1.0", -1},
		{"1.1.0-beta.1", "1.1.0", 0},
		{"", "1.1.0", -1},
		{"garbage", "1.1.0", -1},
	} {
		if got := vfox.CompareVersions(tc.left, tc.right); got != tc.want {
			t.Errorf("CompareVersions(%q, %q) = %d, want %d", tc.left, tc.right, got, tc.want)
		}
	}
	if !vfox.IsSupportedVersion("1.1.0") || !vfox.IsSupportedVersion("1.2.0") || vfox.IsSupportedVersion("1.0.13") {
		t.Error("IsSupportedVersion must require 1.1.0")
	}
}

func TestParseAliasList(t *testing.T) {
	got := vfox.ParseAliasList("java@j17 -> java@17.0.9-tem\nnodejs@lts -> nodejs@24.11.1\n")
	if len(got) != 2 || got[0].Sdk != "java" || got[0].Alias != "j17" || got[0].Target != "java@17.0.9-tem" {
		t.Errorf("got %#v", got)
	}
	if got := vfox.ParseAliasList("No aliases defined. Create one with: vfox alias set <sdk> <alias> <version>\n"); len(got) != 0 {
		t.Errorf("empty aliases must parse as none, got %#v", got)
	}
}

func TestParseDoctorReport(t *testing.T) {
	report, ok := vfox.ParseDoctorReport("{\n  \"ok\": true,\n  \"findings\": []\n}\n")
	if !ok || !report.OK || len(report.Findings) != 0 {
		t.Errorf("got %#v %v", report, ok)
	}
	report, ok = vfox.ParseDoctorReport("{\"ok\":false,\"findings\":[{\"id\":\"sdk.drift\",\"severity\":\"warn\",\"sdk\":\"flutter\",\"version\":\"3.47.0\",\"message\":\"drift\",\"fix\":[\"vfox install --reinstall flutter@3.47.0\"]}]}")
	if !ok || report.OK || len(report.Findings) != 1 || report.Findings[0].ID != "sdk.drift" {
		t.Errorf("got %#v %v", report, ok)
	}
	if _, ok := vfox.ParseDoctorReport("not json"); ok {
		t.Error("garbage must not parse")
	}
}

func TestAboutTheMachineLeavesOutTheCallerAndWorksOutOKAgain(t *testing.T) {
	caller := vfox.DoctorFinding{ID: "path.not-activated", Severity: "error"}
	ignored := vfox.DoctorFinding{ID: "sdk.link-dangling", Severity: "error", Ignored: true}
	warning := vfox.DoctorFinding{ID: "path.shadowed", Severity: "warn"}
	got := vfox.DoctorReport{Findings: []vfox.DoctorFinding{caller, ignored, warning}}.AboutTheMachine()
	if want := []vfox.DoctorFinding{ignored, warning}; !got.OK || !reflect.DeepEqual(got.Findings, want) {
		t.Errorf("got %#v", got)
	}
	dangling := vfox.DoctorFinding{ID: "sdk.link-dangling", Severity: "error"}
	got = vfox.DoctorReport{Findings: []vfox.DoctorFinding{caller, dangling}}.AboutTheMachine()
	if got.OK || !reflect.DeepEqual(got.Findings, []vfox.DoctorFinding{dangling}) {
		t.Errorf("an error that is left and not ignored is not OK: %#v", got)
	}
	// Without a finding about the caller, the answer is the one of vfox. An interface lists
	// the findings, so there is a list even without any.
	if got := (vfox.DoctorReport{Findings: []vfox.DoctorFinding{warning}}).AboutTheMachine(); got.OK {
		t.Errorf("got %#v", got)
	}
	if got := (vfox.DoctorReport{OK: true}).AboutTheMachine(); !got.OK || got.Findings == nil {
		t.Errorf("got %#v", got)
	}
}

func TestParseVersionDetailJSON(t *testing.T) {
	detail, ok := vfox.ParseVersionDetailJSON("{\"name\":\"java\",\"version\":\"17-system\",\"installed\":true,\"origin\":\"linked\",\"target\":\"/opt/jdk\",\"home\":\"/tmp/home/.vfox/cache/java/v-17-system/java-17-system\"}")
	if !ok || detail.Name != "java" || detail.Origin != "linked" || detail.Target != "/opt/jdk" {
		t.Errorf("got %#v %v", detail, ok)
	}
	if _, ok := vfox.ParseVersionDetailJSON("not json"); ok {
		t.Error("garbage must not parse")
	}
}

func TestMergeInstalledSdks(t *testing.T) {
	got := vfox.MergeInstalledSdks(
		[]vfox.SdkVersions{{Name: "java", Versions: []string{"21"}}},
		[]vfox.CurrentVersion{{Name: "java", Version: "21", HasVersion: true}, {Name: "go"}},
	)
	want := []core.InstalledSdk{
		{Name: "java", Versions: []string{"21"}, Current: "21", HasCurrent: true},
		{Name: "go"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v", got)
	}
}

func TestParseSearch(t *testing.T) {
	got := vfox.ParseSearch("Available versions:\n" +
		" - 24.22.0 (LTS) [npm 11.19.1,corepack 0.34.0] (installed)\n" +
		" - 1.0 (release candidate)\n" +
		" - 0.1.14 [npm ]\n" +
		" - 2.0\n" +
		" - 3.0 ()\n")
	want := []core.AvailableVersion{
		{Version: "24.22.0", Note: "LTS", HasNote: true, Additions: []core.VersionAddition{{Name: "npm", Version: "11.19.1"}, {Name: "corepack", Version: "0.34.0"}}, Installed: true},
		{Version: "1.0", Note: "release candidate", HasNote: true},
		{Version: "0.1.14", Additions: []core.VersionAddition{{Name: "npm"}}},
		{Version: "2.0"},
		{Version: "3.0"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v", got)
	}
	if additions := []string{got[0].Additions[0].String(), got[0].Additions[1].String(), got[2].Additions[0].String()}; !reflect.DeepEqual(additions, []string{"npm 11.19.1", "corepack 0.34.0", "npm"}) {
		t.Errorf("got %q", additions)
	}
	if got := vfox.ParseSearch(" - 1.0 preview\n"); len(got) != 1 || got[0].Note != "preview" {
		t.Errorf("got %#v", got)
	}
	// The builds of PHP on Windows are notes, TS or NTS, and an installed one
	// keeps its note; an installed Maven has no note at all, so the filter of
	// the notes never takes `installed` for one.
	if got := vfox.ParseSearch(" - 8.5.12 (TS) (installed)\n - 8.5.12-nts (NTS)\n - 3.9.16 (installed)\n"); len(got) != 3 || got[0].Note != "TS" || !got[0].Installed || got[1].Note != "NTS" || got[1].Installed || got[2].HasNote || !got[2].Installed {
		t.Errorf("got %#v", got)
	}
	if got := vfox.ParseSearch("Please select a version\n -\n - \n"); len(got) != 0 {
		t.Errorf("got %#v", got)
	}
}

func TestParsePluginInfo(t *testing.T) {
	info, ok := vfox.ParsePluginInfo("a\x1f1.0\x1fhttps://x\x1f/p\x1fone\x1ftwo")
	if !ok || info.Description != "one\x1ftwo" || info.Homepage != "https://x" {
		t.Errorf("got %#v %v", info, ok)
	}
	if _, ok := vfox.ParsePluginInfo("nodejs not supported"); ok {
		t.Error("incomplete output must be rejected")
	}
}

func TestParseInstallPath(t *testing.T) {
	if path, ok := vfox.ParseInstallPath("notfound\n"); ok || path != "" {
		t.Errorf("got %q %v", path, ok)
	}
	if path, ok := vfox.ParseInstallPath("/opt/sdk/v-1\n"); !ok || path != "/opt/sdk/v-1" {
		t.Errorf("got %q %v", path, ok)
	}
}

func TestParseConfigList(t *testing.T) {
	got := vfox.ParseConfigList("proxy.url = \nfoo.bar = a = b\nnot a setting\n = x\n")
	want := []core.ConfigEntry{{Key: "proxy.url"}, {Key: "foo.bar", Value: "a = b"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v", got)
	}
	got = vfox.ParseConfigList("registry.address =\n")
	if !reflect.DeepEqual(got, []core.ConfigEntry{{Key: "registry.address"}}) {
		t.Errorf("got %#v", got)
	}
}

func TestParseDownloadProgress(t *testing.T) {
	if got := vfox.ParseDownloadProgress("Downloading...  42% [===>  ] (1 MB/s) [1s:2s]"); got != 0.42 {
		t.Errorf("got %v", got)
	}
	if got := vfox.ParseDownloadProgress("Downloading... 100% [======]"); got != 1 {
		t.Errorf("got %v", got)
	}
	if got := vfox.ParseDownloadProgress("Downloading... 250% [======]"); got != 1 {
		t.Errorf("got %v", got)
	}
	if got := vfox.ParseDownloadProgress("Preinstalling maven@3.9.16..."); got >= 0 {
		t.Errorf("got %v", got)
	}
}

func TestParseInstallStage(t *testing.T) {
	for line, want := range map[string]vfox.InstallStage{
		"Preinstalling maven@3.9.16...":                    vfox.StageResolving,
		"Downloading...  42% [===>  ] (1 MB/s) [1s:2s]":    vfox.StageDownloading,
		"Verifying checksum 831a8591fe20c8243b1dbe7d71...": vfox.StageVerifying,
		"Unpacking /home/u/.vfox/cache/maven/a.tar.gz...":  vfox.StageUnpacking,
		"Install maven@3.9.16 success! ":                   vfox.StageInstalled,
		"\x1b[32mInstall maven@3.9.16 success!\x1b[0m":     vfox.StageInstalled,
		"Downloading plugin from: https://example.com/p":   "",
		"Please use `vfox use maven@3.9.16` to use it.":    "",
		"Install failed": "",
	} {
		if got := vfox.ParseInstallStage(line); got != want {
			t.Errorf("%q: got %q, want %q", line, got, want)
		}
	}
}

func TestSummarizeError(t *testing.T) {
	if got := vfox.SummarizeError("Removing...\n", "Use the -y flag\n"); got != "Use the -y flag" {
		t.Errorf("got %q", got)
	}
	got := vfox.SummarizeError(
		"Preinstalling x@1...\nfailed to download x@1 file, err:EOF\nfailed to install x\n",
		"\rDownloading...  3% [>   ]\r      \r")
	if got != "failed to download x@1 file, err:EOF" {
		t.Errorf("got %q", got)
	}
	// vfox prints the error a command returns to standard error.
	got = vfox.SummarizeError(
		"Preinstalling x@1...\nfailed to download x@1 file, err:EOF\n",
		"\rDownloading...  3% [>   ]\r      \rfailed to install x\n")
	if got != "failed to download x@1 file, err:EOF" {
		t.Errorf("got %q", got)
	}
	if got := vfox.SummarizeError("", "  \n"); got != "" {
		t.Errorf("got %q", got)
	}
	if got := vfox.SummarizeError("", "failed to install x\n"); got != "failed to install x" {
		t.Errorf("got %q", got)
	}
}

func TestSummarizeErrorOfAPluginLeavesOutTheTraceback(t *testing.T) {
	// What vfox prints for `vfox install java@99-tem`: the error of the hook of
	// the plugin and a Lua traceback on standard output, the trailer on standard error.
	stdout := "plugin [PreInstall] method error: /home/u/.vfox/plugin/java/hooks/pre_install.lua:42: " +
		"No JDK found for 99-tem on linux/amd64. Please check available versions with 'vfox search java'\n" +
		"stack traceback:\n\t[G]: in function 'error'\n\t/home/u/.vfox/plugin/java/hooks/pre_install.lua:42: in main chunk\n\t[G]: ?\n"
	want := "No JDK found for 99-tem on linux/amd64. Please check available versions with 'vfox search java'"
	if got := vfox.SummarizeError(stdout, "failed to install java\n"); got != want {
		t.Errorf("got %q", got)
	}
	// Without the trailer (older vfox printed everything on standard output).
	if got := vfox.SummarizeError(stdout+"failed to install java\n", ""); got != want {
		t.Errorf("got %q", got)
	}
	// A Windows path has a colon of its own; a hook without a file; a message that has a
	// number and a colon in it.
	for line, sentence := range map[string]string{
		`plugin [Available] method error: C:\Users\u\.vfox\plugin\java\hooks\available.lua:15: Unsupported distribution: foo`: "Unsupported distribution: foo",
		"plugin [PreUse] method error: java@99-tem is not installed":                                                          "java@99-tem is not installed",
		"plugin [PreInstall] method error: /p/pre_install.lua:7: get version failed: Get \"https://x/y\": EOF (status nil)":   "get version failed: Get \"https://x/y\": EOF (status nil)",
		"plugin [PostInstall] method error: /p/post.lua:3: expected 3:4: not what we wanted":                                  "expected 3:4: not what we wanted",
		"plugin [Broken] method error: ":          "plugin [Broken] method error:",
		"plugin loading failed: the file is gone": "plugin loading failed: the file is gone",
	} {
		if got := vfox.SummarizeError(line+"\nstack traceback:\n\t[G]: ?\n", ""); got != sentence {
			t.Errorf("%q: got %q, want %q", line, got, sentence)
		}
	}
	// A task keeps its lines without the indentation.
	flat := "plugin [PreInstall] method error: /home/u/.vfox/plugin/java/hooks/pre_install.lua:42: " + want + "\n" +
		"stack traceback:\n[G]: in function 'error'\n/home/u/.vfox/plugin/java/hooks/pre_install.lua:42: in main chunk\n" +
		"/p/x.lua:9: in function <x.lua:8>\n...(skipping 3 levels)\n[G]: ?\n"
	if got := vfox.SummarizeError(flat, "failed to install java"); got != want {
		t.Errorf("got %q", got)
	}
	// What follows a traceback and looks like no entry of it stays.
	if got := vfox.SummarizeError("stack traceback:\n[G]: ?\nfailed to download x@1: EOF\n", ""); got != "failed to download x@1: EOF" {
		t.Errorf("got %q", got)
	}
	// Indented lines that are no part of a traceback stay.
	if got := vfox.SummarizeError("failed:\n  reason one\n  reason two\n", ""); got != "reason two" {
		t.Errorf("got %q", got)
	}
}

func TestStripAnsi(t *testing.T) {
	if got := core.StripANSI("\x1b[1;32mok\x1b[0m \x1b]8;;https://x\x07link\x1b]8;;\x07 \x1bMx"); got != "ok link x" {
		t.Errorf("got %q", got)
	}
}

func TestSplitTerminalLines(t *testing.T) {
	if got := core.SplitTerminalLines("a\r\nb\rc\nd"); !reflect.DeepEqual(got, []string{"a", "b", "c", "d"}) {
		t.Errorf("got %q", got)
	}
}

func TestLineSplitter(t *testing.T) {
	splitter := core.TerminalLineSplitter{}
	if got := splitter.Push([]byte("one\r\x1b[32mtw")); !reflect.DeepEqual(got, []string{"one"}) {
		t.Fatalf("got %q", got)
	}
	// A multi-byte character split between two chunks stays intact.
	euro := []byte("€")
	if got := splitter.Push(append([]byte("o "), euro[:1]...)); len(got) != 0 {
		t.Fatalf("got %q", got)
	}
	{
		chunk := append(euro[1:], '\n', ' ', '\n')
		if got := splitter.Push(chunk); !reflect.DeepEqual(got, []string{"two €"}) {
			t.Fatalf("got %q", got)
		}
	}
	if got := splitter.Push([]byte("last")); len(got) != 0 {
		t.Fatalf("got %q", got)
	}
	if got := splitter.Close(); !reflect.DeepEqual(got, []string{"last"}) {
		t.Fatalf("got %q", got)
	}
	if got := splitter.Close(); len(got) != 0 {
		t.Fatalf("got %q", got)
	}
}

func TestLineSplitterReplacesMalformedBytes(t *testing.T) {
	splitter := core.TerminalLineSplitter{}
	if got := splitter.Push([]byte{'a', 0xff, 'b', '\n'}); !reflect.DeepEqual(got, []string{"a�b"}) {
		t.Errorf("got %q", got)
	}
}

func TestVersionAdditionString(t *testing.T) {
	if got := (core.VersionAddition{Name: "npm", Version: "11.19.1"}).String(); got != "npm 11.19.1" {
		t.Errorf("got %q", got)
	}
	if got := (core.VersionAddition{Name: "npm"}).String(); got != "npm" {
		t.Errorf("got %q", got)
	}
}
