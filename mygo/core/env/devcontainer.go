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

// The configuration that the tools of development containers keep in a label of
// each container (https://containers.dev/implementors/spec/#image-metadata).

package env

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
)

// metadataEntry is what the configuration of a development container, or of one
// of its features, sets for the processes that tools run in it.
type metadataEntry struct {
	RemoteUser    string             `json:"remoteUser"`
	ContainerUser string             `json:"containerUser"`
	RemoteEnv     map[string]*string `json:"remoteEnv"`
}

// metadata are the entries of the label, in the order that they apply.
type metadata []metadataEntry

// parseMetadata reads the label, an object or an array of them. What cannot be
// read sets nothing.
func parseMetadata(label string) metadata {
	content := bytes.TrimSpace([]byte(label))
	if len(content) == 0 {
		return nil
	}
	var entries metadata
	if content[0] == '[' {
		var raw []json.RawMessage
		if json.Unmarshal(content, &raw) != nil {
			return nil
		}
		for _, one := range raw {
			var entry metadataEntry
			if json.Unmarshal(one, &entry) == nil {
				entries = append(entries, entry)
			}
		}
		return entries
	}
	var entry metadataEntry
	if json.Unmarshal(content, &entry) != nil {
		return nil
	}
	return metadata{entry}
}

// user is who tools run processes as: the last remote user that an entry sets,
// else the last user of the container, else empty.
func (m metadata) user() string {
	remote, own := "", ""
	for _, entry := range m {
		if entry.RemoteUser != "" {
			remote = entry.RemoteUser
		}
		if entry.ContainerUser != "" {
			own = entry.ContainerUser
		}
	}
	if remote != "" {
		return remote
	}
	return own
}

// substitution is what the variables of the values of a configuration stand for.
type substitution struct {
	// container and local are the environments inside and outside.
	container, local map[string]string
	// localFolder is the folder of the project outside, and containerFolder
	// where it is mounted inside, empty when it is not.
	localFolder, containerFolder string
}

// environment is what the entries set, in their order, with their variables
// substituted: a nil value removes a variable.
func (m metadata) environment(s substitution) map[string]*string {
	result := map[string]*string{}
	for _, entry := range m {
		for name, value := range entry.RemoteEnv {
			if value != nil {
				substituted := s.replace(*value)
				value = &substituted
			}
			result[name] = value
		}
	}
	return result
}

var variablePattern = regexp.MustCompile(`\$\{([A-Za-z]+)(?::([^:}]*))?(?::([^}]*))?\}`)

// replace substitutes the variables of value
// (https://containers.dev/implementors/json_reference/#variables-in-devcontainerjson).
// Those that it does not know stay as they are.
func (s substitution) replace(value string) string {
	return variablePattern.ReplaceAllStringFunc(value, func(match string) string {
		parts := variablePattern.FindStringSubmatch(match)
		kind, name, fallback := parts[1], parts[2], parts[3]
		lookup := func(environment map[string]string) string {
			if found, ok := environment[name]; ok {
				return found
			}
			return fallback
		}
		switch kind {
		case "containerEnv":
			return lookup(s.container)
		case "localEnv", "env":
			return lookup(s.local)
		case "localWorkspaceFolder":
			return s.localFolder
		case "localWorkspaceFolderBasename":
			return baseName(s.localFolder)
		case "containerWorkspaceFolder":
			if s.containerFolder != "" {
				return s.containerFolder
			}
		case "containerWorkspaceFolderBasename":
			if s.containerFolder != "" {
				return baseName(s.containerFolder)
			}
		}
		return match
	})
}

// baseName is the last element of a path of any system.
func baseName(path string) string {
	path = strings.TrimRight(path, `/\`)
	return path[strings.LastIndexAny(path, `/\`)+1:]
}
