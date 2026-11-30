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

//go:build e2e

package main

import (
	"slices"
	"strings"

	"github.com/version-fox/vfox-plus/mygo/core/vfox"
)

// findCommands plays the commands that the variable VFOX_PLUS_E2E_COMMANDS lists
// as those of the PATH of every environment, for the scenarios and the pictures:
// `<name>=<path>` pairs, separated by commas. Without it, which is how the
// scenarios run, there is none, whatever the machine that runs them has.
func findCommands(environment map[string]string) func(string, []string) ([]vfox.CommandPath, error) {
	var listed []vfox.CommandPath
	for _, entry := range strings.Split(environment["VFOX_PLUS_E2E_COMMANDS"], ",") {
		if name, path, ok := strings.Cut(strings.TrimSpace(entry), "="); ok {
			listed = append(listed, vfox.CommandPath{Name: name, Path: path})
		}
	}
	return func(_ string, names []string) ([]vfox.CommandPath, error) {
		var found []vfox.CommandPath
		for _, command := range listed {
			if slices.Contains(names, command.Name) {
				found = append(found, command)
			}
		}
		return found, nil
	}
}
