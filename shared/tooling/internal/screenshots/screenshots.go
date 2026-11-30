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

// Package screenshots ports shared/tools/screenshots.sh: it starts the application
// against the fake vfox once for each run (plain, with a slow fake vfox, with projects,
// with other environments, with Java and Flutter installed next to Node.js, and so
// on), drives it to every page through the automation plugin (see package
// appsession), and captures the screen with ImageMagick at each page: the window
// with its title bar, as a person sees it.
package screenshots

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/version-fox/vfox-plus/shared/tooling/internal/appsession"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/automation"
)

// shooter captures the screen when a page has settled.
type shooter struct {
	dir string
}

// shot waits for the page to settle, and captures the screen.
func (c shooter) shot(s *appsession.Session, name string) {
	s.Settle()
	s.Pause(1500 * time.Millisecond)
	target := filepath.Join(c.dir, name+".png")
	command := exec.Command("import", "-window", "root", target)
	if out, err := command.CombinedOutput(); err != nil {
		s.Fail("capture screenshot %s: %v: %s", name, err, strings.TrimSpace(string(out)))
	}
	fmt.Println(name + ".png")
}

// A run of the application: what the fake vfox plays (its environment), the
// settings that it starts with besides the language and the vfox executable, and the
// scenario that shows the pages.
type run struct {
	name     string
	env      []string
	settings map[string]any
	scenario func(*appsession.Session, shooter)
}

// documentationAddress is the address of the computer in the pictures of the settings of other devices: the
// one that the end-to-end build is told (VFOX_PLUS_E2E_ADDRESSES), an address of the kind that a home
// network has, the same at every run, and the address of no machine.
const documentationAddress = "192.168.1.20"

// demoDirectory holds the fake vfox and the folders of the projects of the pictures: the pictures show their paths, so
// they are the same at every run.
func demoDirectory() string { return filepath.Join(os.TempDir(), "vfox-plus-demo") }

// demoProjects are the folders of the projects of the pictures, with the .vfox.toml of each: one that misses a version,
// and one whose versions vfox can all use on a machine that has Java and Flutter next to Node.js.
var demoProjects = []struct{ name, file string }{
	{"payments-api", "[tools]\njava = \"21.0.12.1+1-tem\"\nmaven = \"3.9.16\"\nnodejs = \"24.11.1\"\n"},
	{"mobile-app", "[tools]\nflutter = \"3.47.7-x64\"\nnodejs = \"24.11.1\"\n"},
}

// environment is an environment that the end-to-end build plays (VFOX_PLUS_E2E_ENVIRONMENTS).
type environment struct {
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Detail    string `json:"detail,omitempty"`
	Project   string `json:"project,omitempty"`
	Running   bool   `json:"running"`
	Inventory string `json:"inventory,omitempty"`
}

// demoEnvironments are the environments of their pictures: two distributions of WSL, one of which does not run, and
// the development container of a project.
func demoEnvironments() string {
	list, err := json.Marshal([]environment{
		{Kind: "wsl", Name: "Ubuntu-26.04", Running: true, Inventory: "profiles"},
		{Kind: "wsl", Name: "Debian"},
		{Kind: "container", Name: "payments-api", Detail: "mcr.microsoft.com/devcontainers/java:21", Running: true,
			Project: filepath.Join(demoDirectory(), "payments-api"), Inventory: "profiles"},
	})
	if err != nil {
		panic(err)
	}
	return string(list)
}

var runs = []run{
	{name: "pages", scenario: pages},
	// A slow fake vfox, so that an installation is in progress, and stays so while another is queued behind it.
	{name: "installing", env: []string{"VFOX_PLUS_FAKE_DELAY=8"}, scenario: installing},
	// The overview and the projects of a machine with projects.
	{name: "projects", env: []string{"VFOX_PLUS_FAKE_INVENTORY=profiles"}, scenario: projects},
	// The distributions of WSL and a development container beside the machine.
	{name: "environments", env: []string{"VFOX_PLUS_FAKE_INVENTORY=profiles", "VFOX_PLUS_E2E_ENVIRONMENTS=" + demoEnvironments()},
		scenario: environments},
	// The pages of the plugins that have a profile need a machine that has them.
	{name: "profiles", env: []string{"VFOX_PLUS_FAKE_INVENTORY=profiles"}, scenario: profiles},
	// Python has a profile too: its options, and the filter of the GraalPy builds, on a machine that has it.
	{name: "python", env: []string{"VFOX_PLUS_FAKE_INVENTORY=python"}, scenario: pythonPages},
	// A machine with SDKs of its own besides those of vfox, with the shells of Windows and commands of plugins that are
	// not added.
	{name: "system", env: []string{"VFOX_PLUS_FAKE_INVENTORY=system", "VFOX_PLUS_E2E_SHELLS=windows",
		"VFOX_PLUS_E2E_COMMANDS=clang=/usr/bin/clang,cmake=/usr/bin/cmake"}, scenario: systemPages},
	// The compact layout is that of a window less than 600 dp wide.
	{name: "compact pages", env: []string{"VFOX_PLUS_E2E_WINDOW=412x800"}, scenario: compactPages},
	{name: "compact profiles", env: []string{"VFOX_PLUS_E2E_WINDOW=412x800", "VFOX_PLUS_FAKE_INVENTORY=profiles"}, scenario: compactProfiles},
	// The settings of other devices: they are off at first, as a person finds them, and the computer has an address to pair
	// a phone with. The pictures for the guide in Simplified Chinese are the same in that language, which the run chooses first,
	// as a person does.
	{name: "web interface", env: []string{"VFOX_PLUS_E2E_ADDRESSES=" + documentationAddress},
		scenario: webInterface(english)},
	{name: "web interface in Simplified Chinese", env: []string{"VFOX_PLUS_E2E_ADDRESSES=" + documentationAddress},
		scenario: webInterface(chinese)},
}

// Run implements `screenshots <output-dir> <app command...>`,
// mirroring shared/tools/screenshots.sh.
func Run(args []string) error {
	if len(args) < 2 {
		return errors.New("Usage: screenshots <output directory> <application command...>")
	}
	outputDir, command := args[0], args[1:]
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return err
	}
	root, err := appsession.FindRepoRoot()
	if err != nil {
		return err
	}
	demo := demoDirectory()
	if err := makeDemoProjects(demo); err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(demo) }()
	for _, r := range runs {
		config := appsession.Config{Name: "screenshots", Command: command, Fixtures: appsession.FixturesDir(root), Env: r.env, Settings: r.settings,
			FakeVfoxDirectory: filepath.Join(demo, "bin")}
		err := appsession.RunScenario(config, r.name, func(s *appsession.Session) {
			// The startup overlay fades out after vfox is found; the first shot must
			// wait for it, or the overview is still dimmed.
			s.WaitForText("In use")
			s.WaitUntil("the startup overlay to go away", 30*time.Second, func(t automation.Tree) bool { return !t.Shows("Looking for vfox…") })
			r.scenario(s, shooter{outputDir})
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// makeDemoProjects makes the folders of the projects of the pictures, and refuses to touch a folder that is there
// already.
func makeDemoProjects(directory string) error {
	if err := os.Mkdir(directory, 0o755); err != nil {
		return fmt.Errorf("make the folders of the projects of the pictures (remove %s if an earlier run left it): %w",
			directory, err)
	}
	for _, project := range demoProjects {
		folder := filepath.Join(directory, project.name)
		if err := os.Mkdir(folder, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(folder, ".vfox.toml"), []byte(project.file), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// DemoProjects implements `demo-projects <directory> <settings file>`: it makes the folders of the projects of the
// pictures in the directory, which must not be there, and writes the settings of the application that list them to a new
// file, for the pictures that `screenshots` does not take, as those of the phone app.
func DemoProjects(args []string) error {
	if len(args) != 2 {
		return errors.New("Usage: demo-projects <directory> <settings file>")
	}
	directory, settings := args[0], args[1]
	if err := makeDemoProjects(directory); err != nil {
		return err
	}
	folders := make([]string, 0, len(demoProjects))
	for _, project := range demoProjects {
		folders = append(folders, filepath.Join(directory, project.name))
	}
	content, err := json.Marshal(map[string][]string{"projects": folders})
	if err != nil {
		return err
	}
	file, err := os.OpenFile(settings, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // The argument names the file.
	if err != nil {
		return err
	}
	_, err = file.Write(content)
	return errors.Join(err, file.Close())
}

// pages shows the pages against the fake vfox, in the light theme and in the
// dark, and in Chinese.
func pages(s *appsession.Session, c shooter) {
	s.Navigate(appsession.Toolchain)
	s.ClickItem("nodejs")
	s.WaitForText("Node.js runtime environment.")
	c.shot(s, "toolchain")
	s.ClickButton("Add version")
	s.WaitForText("877 versions")
	c.shot(s, "download")
	s.Fill("Filter versions", "24.11.0", false)
	s.WaitForText("1 version")
	s.ClickButtonNear("24.11.0", "Install")
	s.WaitForTask("Install nodejs@24.11.0")
	s.OpenTasks()
	// A click on the row of a task shows what vfox printed.
	s.ClickItem("Install nodejs@24.11.0")
	c.shot(s, "tasks")
	s.OpenRegistry()
	s.WaitForText("dotnet")
	c.shot(s, "plugins")
	s.ClickButton("Add from source…")
	s.WaitForText("Add a plugin from source")
	c.shot(s, "dialog")
	s.TapDialog(false)
	s.Navigate(appsession.Settings)
	s.WaitForText("Plugin registry")
	c.shot(s, "settings")

	s.PressKey("dark")
	s.ClickButton("Show labels")
	s.Navigate(appsession.Overview)
	c.shot(s, "dark-expanded")
	s.Navigate(appsession.Toolchain)
	s.ClickItem("maven")
	s.WaitForText("3.8.9")
	c.shot(s, "dark-toolchain")
	s.ClickItem("nodejs")
	s.WaitForText("Node.js runtime environment.")
	s.ClickButton("Add version")
	s.WaitForText("877 versions")
	c.shot(s, "dark-download")

	s.Navigate(appsession.Settings)
	s.PressKey("light")
	s.ClickButton("Hide labels")
	s.PressKey("simplifiedChinese")
	s.Navigate(appsession.Settings)
	s.WaitForText("插件仓库")
	c.shot(s, "zh-settings")
}

// scrollTo moves the page so that the element with the key is in view: a page that is longer than
// the window shows its top, and the picture of what is further down needs the page moved first.
func scrollTo(s *appsession.Session, key string) {
	var found automation.Node
	s.WaitUntil("the element with the key "+key, 30*time.Second, func(t automation.Tree) bool {
		node, ok := t.Find(func(n automation.Node) bool { return n.KeyText() == key })
		found = node
		return ok
	})
	if err := s.Client().Act(found.ID, automation.ScrollIntoView, ""); err != nil {
		s.Fail("scroll to %s: %v", key, err)
	}
	s.Settle()
}

// words are what the scenario of the web interface waits for and clicks, in the language of the run, and the
// prefix of the names of its pictures.
type words struct {
	prefix                                  string
	language                                string // the key of the button that chooses the language, or "" to keep English.
	section, allow, pair, showCode, newCode string
}

var (
	english = words{"", "", "Other devices", "Allow other devices?", "Pair a phone", "Show code", "New code"}
	chinese = words{"zh-", "simplifiedChinese", "其他设备", "允许其他设备？", "配对手机", "显示二维码", "换一个二维码"}
)

// webInterface shows what the settings say of other devices, as a person goes through them: the
// switch that is on and the address that serves, the dialog that asks before other devices may connect,
// the settings that come with them, and the code that pairs a phone.
func webInterface(w words) func(*appsession.Session, shooter) {
	return func(s *appsession.Session, c shooter) {
		s.Navigate(appsession.Settings)
		if w.language != "" {
			s.PressKey(w.language)
		}
		s.WaitForText(w.section)
		// The first two pictures are of the page as a person finds it, at its top. The group of other devices is short
		// while they are not allowed, and a page that is scrolled down to it shows, under the group of vfox, the section of
		// the updates, whose check says what a sandbox with no network can say of it: the error of the lookup, with the
		// address of the resolver of the machine that took the picture.
		c.shot(s, w.prefix+"web-interface")

		s.PressKey("web-remote")
		s.WaitForText(w.allow)
		c.shot(s, w.prefix+"web-allow")
		s.TapDialog(true)
		s.WaitForText(w.pair)
		s.PressKey("lightweight")
		scrollTo(s, "web-quit-button")
		c.shot(s, w.prefix+"web-remote")

		s.ClickButton(w.showCode)
		s.WaitForText(w.newCode)
		c.shot(s, w.prefix+"web-pair")
	}
}

// installing shows an installation in progress.
func installing(s *appsession.Session, c shooter) {
	s.Navigate(appsession.Toolchain)
	s.ClickItem("nodejs")
	s.ClickButton("Add version")
	s.WaitForText("877 versions")
	s.ClickButtonNear("26.12.0", "Install")
	s.WaitUntil("the download to start", 30*time.Second, func(t automation.Tree) bool {
		percent, _ := t.Downloading()
		return percent > 0
	})
	c.shot(s, "installing")
	// Another one waits behind it, at the start of the conveyor of the overview.
	s.Fill("Filter versions", "24.11.0", false)
	s.WaitForText("1 version")
	s.ClickButtonNear("24.11.0", "Install")
	s.Navigate(appsession.Overview)
	// Taken as the download has just gone on, so that the conveyor has caught up with it before it goes on again, while
	// the other installation waits.
	last := -1
	s.WaitUntil("the download on the conveyor to go on", 30*time.Second, func(t automation.Tree) bool {
		percent, _ := t.Downloading()
		went := last > 0 && percent > last && percent < 100 && t.ShowsContaining("Waiting")
		last = percent
		return went
	})
	c.shot(s, "conveyor")
}

// projects adds the projects of the pictures, and shows them and the overview: what needs attention, and the map of
// what is in use, in both themes and languages.
func projects(s *appsession.Session, c shooter) {
	s.Navigate(appsession.Projects)
	for _, project := range demoProjects {
		s.ClickButton("Add project")
		s.Fill("Project folder", filepath.Join(demoDirectory(), project.name), false)
		s.TapDialog(true)
		s.WaitForText(project.name)
	}
	// The first one, which misses a version.
	s.PressKey("project:" + filepath.Join(demoDirectory(), demoProjects[0].name))
	s.WaitForText("maven 3.9.16")
	c.shot(s, "projects")
	s.Navigate(appsession.Overview)
	s.WaitForText("In use")
	c.shot(s, "overview")
	s.Navigate(appsession.Settings)
	s.PressKey("dark")
	s.Navigate(appsession.Overview)
	c.shot(s, "dark-overview")
	s.Navigate(appsession.Settings)
	s.PressKey("light")
	s.PressKey("simplifiedChinese")
	s.Navigate(appsession.Overview)
	s.WaitForText("在用版本")
	c.shot(s, "zh-overview")
	s.Navigate(appsession.Projects)
	s.WaitForText("maven 3.9.16")
	c.shot(s, "zh-projects")
}

// environments shows the distributions of WSL and the development container beside the machine: the overview of a
// distribution, and the list of them all, which starts the one that does not run.
func environments(s *appsession.Session, c shooter) {
	s.PressKey("switcher")
	s.WaitForText("Environments")
	s.PressKey("environment:wsl:Ubuntu-26.04")
	s.WaitForTextGone("Environments")
	s.WaitForText("In use")
	c.shot(s, "environment")
	s.PressKey("switcher")
	s.WaitForText("Environments")
	c.shot(s, "environments")
}

// systemPages shows the overview of a machine with SDKs of its own, which says how many vfox does not manage and
// what the doctor finds, what a finding says changed since vfox linked the version, and the page that links the SDKs.
func systemPages(s *appsession.Session, c shooter) {
	s.WaitForText("5 SDKs not managed by vfox")
	s.WaitForText("flutter@system changed")
	c.shot(s, "system-overview")
	s.ClickItem("flutter@system changed")
	s.WaitForText("What changed")
	c.shot(s, "finding-drift")
	s.ClickButton("Close")
	s.WaitForTextGone("What changed")
	s.ClickButton("View")
	s.WaitForText("Ready to link")
	s.WaitForTextGone("Looking with the plugins…")
	c.shot(s, "system")
}

// profiles shows what vfox-plus offers for the plugins that it knows: the
// distributions of Java, the filter chips of its versions and of Flutter's, the
// installation by name, the options of Node.js, and its aliases and the link of an SDK. The
// fake vfox plays a machine that has Java and Flutter installed next to Node.js.
func profiles(s *appsession.Session, c shooter) {
	s.Navigate(appsession.Toolchain)
	s.ClickItem("java")
	s.WaitForText("Support for multiple JDK distributions, such as: Oracle, Graalvm, Eclipse & more.")
	s.WaitForText("Liberica · JavaFX")
	c.shot(s, "java-installed")
	s.ClickButton("Add version")
	s.WaitForText("75 versions")
	c.shot(s, "java-available")
	s.ClickButton("Distribution: OpenJDK")
	s.WaitForText("Distribution")
	c.shot(s, "java-choose")
	s.ClickItem("Temurin")
	s.WaitForText("123 versions")
	s.ClickButton("LTS")
	s.WaitForTextGone("123 versions")
	c.shot(s, "java-temurin")
	s.ClickButton("Install by name…")
	s.WaitForText("Install java by name")
	s.ClickButton("21-tem")
	s.WaitForText("The newest Temurin 21")
	c.shot(s, "java-install-name")
	s.TapDialog(false)
	s.ClickButton("Distribution: Temurin")
	s.WaitForText("Distribution")
	s.ClickItem("All distributions")
	s.WaitForText("2,683 versions")
	c.shot(s, "java-all")
	// The choice is kept, so Java would list every distribution again at the next visit:
	// take it back to the default, as a user does.
	s.ClickButton("Distribution: All distributions")
	s.WaitForText("Distribution")
	s.ClickItem("OpenJDK")
	s.WaitForText("75 versions")

	s.Navigate(appsession.Toolchain)
	s.ClickItem("flutter")
	s.ClickButton("Add version")
	s.WaitForText("460 versions")
	s.ClickButton("stable")
	s.WaitForTextGone("460 versions")
	c.shot(s, "flutter-available")

	s.Navigate(appsession.Toolchain)
	s.ClickItem("nodejs")
	s.ClickButton("Options")
	s.WaitForText("Download mirror")
	c.shot(s, "options")
	s.ClickButton("Change")
	s.WaitForText("Address")
	s.ClickButton("npmmirror")
	c.shot(s, "options-mirror")
	s.TapDialog(false)

	s.Navigate(appsession.Settings)
	s.PressKey("simplifiedChinese")
	s.Navigate(appsession.Toolchain)
	s.WaitForText("下载镜像")
	c.shot(s, "zh-options")
	s.ClickItem("java")
	s.ClickButton("添加版本")
	s.WaitForText("75 个版本")
	c.shot(s, "zh-java-available")

	// What vfox 1.1.0 adds to a plugin: its aliases, the dialog that names one, and the dialog that links an
	// SDK that is already on the machine. In English again: the pictures above are in Simplified Chinese, and the
	// page of the options was not scrolled when they were taken.
	s.Navigate(appsession.Settings)
	s.PressKey("english")
	s.Navigate(appsession.Toolchain)
	s.ClickItem("nodejs")
	s.ClickButton("Options")
	scrollTo(s, "alias-set")
	c.shot(s, "options-aliases")
	s.ClickButton("Name alias…")
	s.WaitForText("Name an alias for nodejs")
	c.shot(s, "alias-set")
	s.TapDialog(false)
	s.ClickItem("nodejs")
	s.ClickButton("Versions (2)")
	s.ChooseMenuItem("More ways to add", "Link one on this computer…")
	s.ClickButton("Choose a folder…")
	s.WaitForText("Link nodejs at a directory")
	c.shot(s, "link-manual")
	s.TapDialog(false)
}

// compactPages shows the overview and the versions of Node.js in a window of the
// compact layout, where the navigation is at the bottom.
func compactPages(s *appsession.Session, c shooter) {
	c.shot(s, "compact-overview")
	// The versions in use on the overview lead to their plugin, in the list that shows what the map does.
	s.ClickButton("List")
	s.ClickItem("nodejs")
	s.WaitForText("Node.js runtime environment.")
	c.shot(s, "compact-detail")
}

// pythonPages are the options of Python and its versions on the machine that has Python installed: the dialog of the
// install method, the filter of the GraalPy builds, and the options in the dark theme, which the settings switch.
func pythonPages(s *appsession.Session, c shooter) {
	s.Navigate(appsession.Toolchain)
	s.ClickItem("python")
	s.WaitForText("Python language support for CPython and GraalPy, https://www.python.org")
	s.ClickButton("Options")
	s.WaitForText("Version used from legacy files")
	c.shot(s, "python-options")
	s.PressKey("change:VFOX_PYTHON_USE_UV_BUILD")
	s.ClickButton("uv-build only")
	c.shot(s, "python-install-method")
	s.ClickButton("Save")
	s.WaitForText("uv-build only · 1")
	s.ClickButton("Add version")
	s.ClickButton("GraalPy Community")
	s.WaitForText("18 versions")
	c.shot(s, "python-graalpy-community")

	s.Navigate(appsession.Settings)
	s.PressKey("dark")
	s.Navigate(appsession.Toolchain)
	s.ClickItem("python")
	s.ClickButton("Options")
	s.WaitForText("Version used from legacy files")
	c.shot(s, "dark-python-options")
	s.Navigate(appsession.Settings)
	s.PressKey("light")
}

// compactProfiles shows the distributions of Java in a window of the compact layout.
func compactProfiles(s *appsession.Session, c shooter) {
	s.ClickButton("List")
	s.ClickItem("java")
	s.ClickButton("Add version")
	s.WaitForText("75 versions")
	s.ClickButton("Distribution: OpenJDK")
	s.ClickItem("Temurin")
	s.WaitForText("123 versions")
	c.shot(s, "compact-java")
}
