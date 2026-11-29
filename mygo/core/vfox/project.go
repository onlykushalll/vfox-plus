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

// What vfox knows of the projects of a person, and of the SDKs that their
// machine has already (see docs/en/dev/vfox-cli-contract.md#projects).

package vfox

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"

	core "github.com/version-fox/vfox-plus/mygo/core"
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

// DetectedInstall is an SDK on the machine of vfox that a plugin found and vfox
// can link.
type DetectedInstall struct {
	// Version is the name that vfox would list it under, Path the directory that
	// holds it and Note what the plugin says about it.
	Version, Path, Note string
}

// ErrDetectUnsupported reports that a plugin cannot find SDKs installed
// elsewhere.
var ErrDetectUnsupported = errors.New("the plugin cannot detect SDKs installed elsewhere")

// The words of `vfox link --detect`: where its findings start, how it asks to be
// told to link them, and how it says that a plugin cannot look.
const (
	detectFound   = "Found:"
	detectConfirm = "Use the -y flag"
	detectCannot  = "cannot detect SDKs installed elsewhere"
)

// Detect lists the SDKs on the machine of vfox that the plugin of sdk finds and
// that vfox does not know yet, without linking any: `vfox link --detect` without
// --yes lists them, and then ends with an error since nobody can confirm it. It
// returns ErrDetectUnsupported for a plugin that cannot look.
func (c *Client) Detect(sdk string) ([]DetectedInstall, error) {
	name, err := checkName(sdk)
	if err != nil {
		return nil, err
	}
	if err := c.supported(); err != nil {
		return nil, err
	}
	args := []string{"link", "--detect", name}
	output, err := c.query(args, true)
	if err != nil {
		return nil, err
	}
	text := core.StripANSI(output.Stdout + "\n" + output.Stderr)
	switch {
	case output.ExitCode == 0 || strings.Contains(text, detectConfirm):
		return ParseDetected(name, output.Stdout), nil
	case strings.Contains(text, detectCannot):
		return nil, ErrDetectUnsupported
	}
	return nil, c.failure(args, output)
}

// ParseDetected reads the findings of `vfox link --detect <sdk>`:
//
//	Found:
//	  java@21  /usr/lib/jvm/java-21  (Temurin)
func ParseDetected(sdk, output string) []DetectedInstall {
	var found []DetectedInstall
	listing := false
	for _, line := range lines(output) {
		if strings.TrimSpace(line) == detectFound {
			listing = true
			continue
		}
		entry, ok := strings.CutPrefix(strings.TrimSpace(line), sdk+"@")
		if !listing || !ok {
			continue
		}
		version, rest, ok := strings.Cut(entry, "  ")
		if !ok {
			continue
		}
		install := DetectedInstall{Version: version, Path: strings.TrimSpace(rest)}
		if strings.HasSuffix(install.Path, ")") {
			if i := strings.LastIndex(install.Path, "  ("); i >= 0 {
				install.Path, install.Note = strings.TrimSpace(install.Path[:i]), install.Path[i+3:len(install.Path)-1]
			}
		}
		found = append(found, install)
	}
	return found
}
