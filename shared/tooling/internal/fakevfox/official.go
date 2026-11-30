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

package fakevfox

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// officialInventory is the machine of every official plugin of vfox with several
// versions, that of the files named `*-official` and of testsupport.OfficialRunner
// of the application (docs/en/dev/fixtures.md#a-machine-with-every-official-plugin):
// versions linked and aliased, findings of `vfox doctor`, SDKs that some plugins
// find, and `vfox current` in a project that says the versions that the project asks
// for and that are installed. The searches and the information of its plugins are the
// captures that every machine replays.
const officialInventory = "official"

// officialDetections are the plugins of the machine that find something with `link
// --detect`, each with the capture of what they find and the exit code of vfox.
var officialDetections = map[string]struct {
	capture string
	exit    int
}{
	"flutter": {"detect-system-flutter", 1},
	"golang":  {"detect-official-golang", 1},
	"java":    {"detect-official-java", 1},
	"maven":   {"detect-system-maven", 0},
	"nodejs":  {"detect-official-nodejs", 1},
}

// official answers a command for the machine of officialInventory; answered is false
// for a command that it answers as every machine does.
func official(args []string, wd, fixtures string, reply func(string) int, out io.Writer) (code int, answered bool) {
	joined := strings.Join(args, " ")
	switch {
	case joined == "list":
		return reply("list-official"), true
	case joined == "current" && hasProjectFile(wd):
		return projectCurrent(wd, fixtures, out), true
	case joined == "current":
		return reply("current-official"), true
	case joined == "doctor --json" || strings.HasPrefix(joined, "doctor --json "):
		if os.Getenv("__VFOX_SHELL") == "" {
			reply("doctor-json-official-not-activated")
		} else {
			reply("doctor-json-official")
		}
		return 1, true
	case joined == "alias list":
		return reply("alias-list-official"), true
	case len(args) == 3 && args[0] == "alias" && args[1] == "list":
		return officialAliases(args[2], fixtures, reply, out), true
	case len(args) == 3 && args[0] == "link" && args[1] == "--detect":
		if detection, found := officialDetections[args[2]]; found {
			reply(detection.capture)
			return detection.exit, true
		}
		return 0, false
	case len(args) == 2 && args[0] == "info" && strings.Contains(args[1], "@"):
		return officialPath(args[1], fixtures, out), true
	}
	return 0, false
}

// officialAliases prints what `vfox alias list <plugin>` prints of the aliases of the
// machine: those of the plugin, or that there are none.
func officialAliases(plugin, fixtures string, reply func(string) int, out io.Writer) int {
	all, err := os.ReadFile(filepath.Join(fixtures, "alias-list-official.stdout")) //nolint:gosec // A file of the fixtures.
	if err != nil {
		fmt.Fprintln(out, err)
		return 1
	}
	found := false
	for _, line := range strings.Split(string(all), "\n") {
		if strings.HasPrefix(line, plugin+"@") {
			fmt.Fprintln(out, line)
			found = true
		}
	}
	if !found {
		return reply("alias-list")
	}
	return 0
}

// officialPath prints what `vfox info <plugin>@<version>` prints: the folder of a
// version that is installed, below the home of the captures, and else notfound.
func officialPath(target, fixtures string, out io.Writer) int {
	list, err := os.ReadFile(filepath.Join(fixtures, "list-official.stdout")) //nolint:gosec // A file of the fixtures.
	if err != nil {
		fmt.Fprintln(out, err)
		return 1
	}
	plugin, version, _ := strings.Cut(target, "@")
	path := "notfound"
	if slices.Contains(installedTree(string(list))[plugin], version) {
		path = "/tmp/vfox-sb/home/.vfox/cache/" + plugin + "/v-" + version
	}
	fmt.Fprintln(out, path)
	return 0
}

// projectCurrent prints what `vfox current` prints in the project in wd: the global
// versions, but for those that the project asks for, which are in effect where they
// are installed and else none.
func projectCurrent(wd, fixtures string, out io.Writer) int {
	current, err := os.ReadFile(filepath.Join(fixtures, "current-official.stdout")) //nolint:gosec // A file of the fixtures.
	if err != nil {
		fmt.Fprintln(out, err)
		return 1
	}
	list, err := os.ReadFile(filepath.Join(fixtures, "list-official.stdout")) //nolint:gosec // Likewise.
	if err != nil {
		fmt.Fprintln(out, err)
		return 1
	}
	project, err := os.ReadFile(filepath.Join(wd, ".vfox.toml")) //nolint:gosec // The project of a test.
	if err != nil {
		fmt.Fprintln(out, err)
		return 1
	}
	installed := installedTree(string(list))
	asked := projectTools(string(project))
	for _, line := range strings.Split(strings.TrimRight(string(current), "\n"), "\n") {
		name, _, _ := strings.Cut(line, " -> ")
		if version, ok := asked[name]; ok {
			line = name + " -> N/A "
			if slices.Contains(installed[name], version) {
				line = name + " -> " + version
			}
		}
		fmt.Fprintln(out, line)
	}
	return 0
}

// installedTree are the installed versions of each plugin of the tree that `vfox
// list` prints, without the marks of linked and aliased ones.
func installedTree(tree string) map[string][]string {
	installed := map[string][]string{}
	plugin := ""
	for _, line := range strings.Split(tree, "\n") {
		item := strings.TrimLeft(line, "│ ")
		switch {
		case strings.HasPrefix(item, "├─┬"), strings.HasPrefix(item, "└─┬"):
			plugin = strings.TrimSpace(string([]rune(item)[3:]))
		case strings.HasPrefix(item, "├──"), strings.HasPrefix(item, "└──"):
			version, _, _ := strings.Cut(strings.TrimSpace(string([]rune(item)[3:])), " ")
			installed[plugin] = append(installed[plugin], version)
		}
	}
	return installed
}

// projectTools are the versions of the plugins that the tools of a .vfox.toml ask
// for.
func projectTools(content string) map[string]string {
	tools := map[string]string{}
	within := false
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			within = line == "[tools]"
			continue
		}
		name, version, ok := strings.Cut(line, "=")
		if within && ok {
			tools[strings.TrimSpace(name)] = strings.Trim(strings.TrimSpace(version), `"'`)
		}
	}
	return tools
}
