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

// What vfox knows of the projects of a person (see
// docs/en/dev/vfox-cli-contract.md#projects).

package vfox

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

// ProjectFile is the file of a project that names the versions that it uses.
const ProjectFile = ".vfox.toml"

// MaxProjectFile is the largest project file that is read.
const MaxProjectFile = 256 << 10

// Requirement is a version of an SDK that a project asks for.
type Requirement struct {
	// Sdk is the name of the plugin.
	Sdk string
	// Version is the version as the file writes it.
	Version string
}

// ParseProjectFile reads the tools of a .vfox.toml, by name, as vfox does: each
// is a version, or a table whose version it is.
//
//	[tools]
//	nodejs = "24.11.1"
//	java = { version = "21.0.8-tem" }
func ParseProjectFile(content []byte) ([]Requirement, error) {
	var file struct {
		Tools map[string]any `toml:"tools"`
	}
	if err := toml.Unmarshal(content, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", ProjectFile, err)
	}
	var requirements []Requirement
	for _, name := range slices.Sorted(maps.Keys(file.Tools)) {
		version := ""
		switch value := file.Tools[name].(type) {
		case string:
			version = value
		case map[string]any:
			version, _ = value["version"].(string)
		default:
			return nil, fmt.Errorf("%s: invalid tool config format of %s", ProjectFile, name)
		}
		if strings.TrimSpace(version) != "" {
			requirements = append(requirements, Requirement{Sdk: name, Version: version})
		}
	}
	return requirements, nil
}

// CurrentIn returns the version of each plugin that is in effect in directory,
// which a project there decides (`vfox current` in it). It changes nothing.
func (c *Client) CurrentIn(directory string) ([]CurrentVersion, error) {
	output, err := c.queryIn(directory, []string{"current"}, false)
	if err != nil {
		return nil, err
	}
	return ParseCurrent(output.Stdout), nil
}
