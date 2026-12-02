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

// Package builtin holds the profiles that the application ships: those of
// shared/profile/plugins, which `vfxtool prepare` collects into the assets.
// Nothing of them is kept in memory but what a caller keeps.
package builtin

import (
	"io/fs"
	"path"
	"strings"
	"sync"

	"github.com/version-fox/vfox-plus/mygo/assets"
	"github.com/version-fox/vfox-plus/mygo/core/profile"
)

// directory holds the profile files among the assets.
const directory = "profiles"

// Names are the plugins whose profiles the application ships, in order.
var Names = sync.OnceValue(func() []string {
	// Reading embedded files does not fail: a name that the directory lists
	// is there.
	entries, _ := fs.ReadDir(assets.Files, directory)
	var names []string
	for _, entry := range entries {
		if name, ok := strings.CutSuffix(entry.Name(), ".json"); ok {
			names = append(names, name)
		}
	}
	return names
})

// File is the profile file that the application ships for a plugin, read anew.
func File(plugin string) ([]byte, bool) {
	content, err := fs.ReadFile(assets.Files, path.Join(directory, plugin+".json"))
	return content, err == nil
}

// Document is the profile that the application ships for a plugin, read anew:
// a registry reads each when it is first asked for (see profile.NewLazyRegistry).
// The tests of this package check that every file reads without a problem.
func Document(plugin string) (profile.Document, bool) {
	content, ok := File(plugin)
	if !ok {
		return profile.Document{}, false
	}
	d, _, err := profile.ParseDocument(content)
	return d, err == nil
}

// Sums are the SHA-256 of the profile files (see profile.SHA256), by plugin
// name, which the online directory compares its own with.
var Sums = sync.OnceValue(func() map[string]string {
	sums := make(map[string]string)
	for _, name := range Names() {
		if content, ok := File(name); ok {
			sums[name] = profile.SHA256(content)
		}
	}
	return sums
})
