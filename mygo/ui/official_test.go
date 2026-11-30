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

package ui

// The machine of testsupport.OfficialRunner, which has every official plugin with
// several versions, as a person who uses them all: the screens are held to it by
// the census (official*), which a plugin, a long name or a long list too many
// breaks first.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/state"
)

// officialProjects are the projects of the machine of every official plugin: one
// that uses them all, and others of a few, some of which miss versions.
var officialProjects = []struct {
	name  string
	tools []string
}{
	{"polyglot-monorepo", []string{
		"clang 23.1.6", "cmake 3.31.10", "dart 3.11.0", "deno 2.9.7", "dotnet 10.0.100-rc.2.25502.107",
		"elixir 1.19.4-otp-28", "erlang 28.5.0.2", "etcd 3.6.7", "flutter 3.47.9-x64", "golang 1.28.0",
		"gradle 8.14.3", "groovy 4.0.29", "java 21", "kotlin 2.2.21", "maven 3.9.16", "nodejs 22.21.0", "php 8.2",
		"python 3.14.4", "scala 2.13.17", "zig 0.16.0",
	}},
	{"payments-api", []string{"java 21.0.12.1+1-tem", "maven 3.9.16", "nodejs 24.11.1"}},
	{"mobile-app", []string{"flutter 3.47.9-x64", "dart 3.10.4", "kotlin 2.2.21", "gradle 8.14.3", "nodejs 20.19.5"}},
	{"ml-research", []string{"python 3.16.0a2", "clang 22.1.3", "erlang 29.1.2", "elixir 1.20.5"}},
	{"legacy-services", []string{"java 17-system", "groovy 4.0.29", "scala 2.13.17", "php 8.3.28", "dotnet 8.0.416"}},
}

// officialFolders are folders of officialProjects with their .vfox.toml, in a
// short path.
func officialFolders(t *testing.T) []string {
	t.Helper()
	root, err := os.MkdirTemp("", "work")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	var folders []string
	for _, project := range officialProjects {
		folder := filepath.Join(root, project.name)
		if err := os.Mkdir(folder, 0o700); err != nil {
			t.Fatal(err)
		}
		var content strings.Builder
		content.WriteString("[tools]\n")
		for _, tool := range project.tools {
			name, version, _ := strings.Cut(tool, " ")
			content.WriteString(name + " = \"" + version + "\"\n")
		}
		if err := os.WriteFile(filepath.Join(folder, ".vfox.toml"), []byte(content.String()), 0o600); err != nil {
			t.Fatal(err)
		}
		folders = append(folders, folder)
	}
	return folders
}

// installMany queues an installation that runs, and a dozen that wait behind it.
func (ta *testApp) installMany() {
	ta.t.Helper()
	process := testsupport.NewFakeRunningProcess()
	ta.t.Cleanup(func() { process.Exit(0) })
	ta.runner.OnStart("install --yes golang@1.28.0", func() *testsupport.FakeRunningProcess { return process })
	var first *state.VfoxTask
	for _, tool := range []string{
		"golang 1.28.0", "dotnet 10.0.100-rc.2.25502.107", "java 27.0.1+1", "flutter 3.47.9-x64", "nodejs 26.13.0",
		"python 3.15.2t", "php 8.2.29", "kotlin 2.3.0", "scala 3.10.1", "elixir 1.19.4-otp-28", "clang 23.1.6",
		"erlang 29.1.3", "zig 0.17.1",
	} {
		name, version, _ := strings.Cut(tool, " ")
		command, err := ta.app.model().Cli.Install(name, version)
		if err != nil {
			ta.t.Fatal(err)
		}
		task := ta.app.model().Run(command)
		if first == nil {
			first = task
		}
	}
	process.WriteStderr("\rDownloading...  42% [===>  ]\r")
	ta.until("the progress", func() bool { _, ok := first.Progress(); return ok })
	ta.settle()
}

// With a long line of installations, the overview names what runs and the next two
// that wait, with their places in line, and counts the rest; the list of the tasks
// shows what runs first, then those that wait in the order that they start in.
func TestALongLineOfInstallationsIsShownInItsOrder(t *testing.T) {
	ta := newTestApp(t, testsupport.OfficialRunner(), 1280, 2400, settings.NewMemorySettingsStore(settings.DefaultSettings()))
	ta.start()
	ta.officialReady()
	ta.installMany()
	for _, text := range []string{"Install golang@1.28.0", "Install dotnet@10.0.100-rc.2.25502.107", "Install java@27.0.1+1", "10 more queued"} {
		ta.mustText(text)
	}
	if ta.text("Install zig@0.17.1") {
		t.Error("the overview lists the last in line")
	}
	ta.item("10 more queued")
	ta.mustText("Install zig@0.17.1")
	var titles []string
	for _, text := range ta.texts() {
		if strings.HasPrefix(text, "Install ") && strings.Contains(text, "@") {
			titles = append(titles, text)
		}
	}
	if len(titles) < 3 || titles[0] != "Install golang@1.28.0" || titles[1] != "Install dotnet@10.0.100-rc.2.25502.107" || titles[len(titles)-1] != "Install zig@0.17.1" {
		t.Errorf("the list of the tasks is in the order %q", titles)
	}
	ta.mustText("12")
}
