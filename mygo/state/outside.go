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

// The SDKs of an environment besides those of vfox, by SDK: what the profiles of
// the plugins find where version managers and package managers put them, what the
// added plugins detect, and the commands on the PATH of those that are not added
// (see docs/en/dev/vfox-cli-contract.md#sdks-on-the-machine).

package state

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/installs"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
)

// OutsideSDK is an SDK of which an environment has installs besides those of
// vfox, or commands on its PATH.
type OutsideSDK struct {
	// Plugin is the name that the plugin is added under, or the one that `vfox
	// add` takes where it is not added.
	Plugin string
	// Added reports that the plugin is added.
	Added bool
	// Installs are the installs that vfox does not know yet, the newest first.
	Installs []OutsideInstall
	// Commands are the commands of the SDK on the PATH, and where each is, of a
	// plugin that is not added.
	Commands []vfox.CommandPath
}

// OutsideInstall is an install of an SDK besides those of vfox.
type OutsideInstall struct {
	// Version is its version, empty where nothing says it.
	Version string
	// Name is the name of the version that linking it proposes, empty for a
	// shared one.
	Name string
	// Path is its home.
	Path string
	// Sources are what installed it, such as `nvm` or `apt` (see
	// installs.SourceName), and installs.SourcePlugin where only the plugin
	// found it.
	Sources []string
	// Detected reports that the plugin finds it, and Note what it says of it.
	Detected bool
	Note     string
	// Shared reports a folder that holds other programs besides the SDK, such as
	// `/usr`, which is not to be linked.
	Shared bool
}

// Linkable reports whether vfox may link the install.
func (i OutsideInstall) Linkable() bool { return !i.Shared }

// outsideSDKs puts together, by SDK, what the scan found and the plugins detect
// of the SDKs besides those of vfox; commands are those on the PATH of the
// plugins that are not added.
func outsideSDKs(
	installed []core.InstalledSdk, plugins []PluginDetection, declared map[string]string, machine installs.Machine,
	scanned []installs.Install, commands []PluginSuggestion,
) []OutsideSDK {
	// The names that the added plugins stand for, whatever their case: their
	// own names, then those that they declare.
	added := map[string]string{}
	for _, sdk := range installed {
		added[strings.ToLower(sdk.Name)] = sdk.Name
	}
	for _, sdk := range installed {
		if name := strings.ToLower(declared[sdk.Name]); name != "" && added[name] == "" {
			added[name] = sdk.Name
		}
	}
	found := map[string]*OutsideSDK{}
	of := func(plugin string) *OutsideSDK {
		name, isAdded := added[strings.ToLower(plugin)]
		if !isAdded {
			name = plugin
		}
		sdk, ok := found[name]
		if !ok {
			sdk = &OutsideSDK{Plugin: name, Added: isAdded}
			found[name] = sdk
		}
		return sdk
	}
	// Where vfox links the installed versions already.
	linked := map[string][]string{}
	for _, sdk := range installed {
		for _, marks := range sdk.Marks {
			if marks.LinkedTo != "" {
				linked[sdk.Name] = append(linked[sdk.Name], marks.LinkedTo)
			}
		}
	}
	isLinked := func(plugin string, paths ...string) bool {
		return slices.ContainsFunc(linked[plugin], func(target string) bool {
			return slices.ContainsFunc(paths, func(path string) bool { return machine.SamePath(target, path) })
		})
	}
	// The scan found the installs by the home of each; an install that a plugin
	// detects at the same home is the same one.
	resolved := map[string]string{}
	for _, install := range scanned {
		sdk := of(install.Plugin)
		if sdk.Added && isLinked(sdk.Plugin, install.Path, install.Resolved) {
			continue
		}
		if slices.ContainsFunc(sdk.Installs, func(one OutsideInstall) bool { return machine.SamePath(one.Path, install.Path) }) {
			continue
		}
		sdk.Installs = append(sdk.Installs, OutsideInstall{
			Version: install.Version, Path: install.Path, Sources: slices.Clone(install.Sources),
			Shared: install.Shared || machine.Shared(install.Path),
		})
		resolved[sdk.Plugin+"\x00"+install.Path] = install.Resolved
	}
	// vfox leaves out the aliases of a plugin, whose names a link must not take.
	taken := map[string][]string{}
	for _, detection := range plugins {
		for _, skipped := range detection.Skipped {
			if skipped.Reason == vfox.SkipAlias {
				taken[detection.Plugin] = append(taken[detection.Plugin], skipped.Version)
			}
		}
		if len(detection.Found) == 0 {
			continue
		}
		sdk := of(detection.Plugin)
		for _, install := range detection.Found {
			if isLinked(sdk.Plugin, install.Path) {
				continue
			}
			at := slices.IndexFunc(sdk.Installs, func(one OutsideInstall) bool {
				return machine.SamePath(one.Path, install.Path) || machine.SamePath(resolved[sdk.Plugin+"\x00"+one.Path], install.Path)
			})
			if at < 0 {
				sdk.Installs = append(sdk.Installs, OutsideInstall{
					Version: install.Version, Name: install.Version, Path: install.Path, Sources: []string{installs.SourcePlugin},
					Detected: true, Note: install.Note, Shared: machine.Shared(install.Path),
				})
				continue
			}
			// The plugin knows the install: its name for it comes first.
			one := &sdk.Installs[at]
			one.Detected, one.Name, one.Note = true, install.Version, install.Note
			if one.Version == "" {
				one.Version = install.Version
			}
		}
	}
	for _, suggestion := range commands {
		if _, isAdded := added[strings.ToLower(suggestion.Plugin)]; !isAdded {
			of(suggestion.Plugin).Commands = suggestion.Commands
		}
	}
	result := make([]OutsideSDK, 0, len(found))
	for _, sdk := range found {
		if len(sdk.Installs) == 0 && len(sdk.Commands) == 0 {
			continue
		}
		slices.SortStableFunc(sdk.Installs, func(a, b OutsideInstall) int {
			return cmp.Or(vfox.CompareVersions(b.Version, a.Version), cmp.Compare(a.Path, b.Path))
		})
		var versions []string
		if i := slices.IndexFunc(installed, func(one core.InstalledSdk) bool { return one.Name == sdk.Plugin }); i >= 0 {
			versions = installed[i].Versions
		}
		proposeNames(sdk.Installs, append(slices.Clone(versions), taken[sdk.Plugin]...))
		result = append(result, *sdk)
	}
	slices.SortFunc(result, func(a, b OutsideSDK) int {
		return cmp.Or(cmp.Compare(strings.ToLower(a.Plugin), strings.ToLower(b.Plugin)), cmp.Compare(a.Plugin, b.Plugin))
	})
	return result
}

// proposeNames gives each install that may be linked a name of its own that none
// of taken is: the name that the plugin proposes, or its version, then its
// version with its source, and `system` without a version.
func proposeNames(found []OutsideInstall, taken []string) {
	used := map[string]bool{}
	for _, name := range taken {
		used[name] = true
	}
	// The names that the plugins propose are theirs.
	for i := range found {
		if found[i].Shared {
			found[i].Name = ""
		} else if name := found[i].Name; name != "" {
			if vfox.IsValidLinkName(name) && !used[name] {
				used[name] = true
			} else {
				found[i].Name = ""
			}
		}
	}
	for i := range found {
		install := &found[i]
		if install.Shared || install.Name != "" {
			continue
		}
		for _, name := range LinkNames(install.Version, install.Sources) {
			if !used[name] {
				install.Name, used[name] = name, true
				break
			}
		}
	}
}

// LinkNames are the names that linking an install of version from sources may
// take, the best first.
func LinkNames(version string, sources []string) []string {
	source := installs.SourceSystem
	if len(sources) > 0 && sources[0] != installs.SourcePlugin {
		source = sources[0]
	}
	stem := version + "-" + source
	names := []string{version, stem}
	if version == "" {
		stem = source
		names = []string{"system", source}
	}
	for n := 2; n <= 9; n++ {
		names = append(names, fmt.Sprintf("%s-%d", stem, n))
	}
	return slices.DeleteFunc(slices.Compact(names), func(name string) bool { return !vfox.IsValidLinkName(name) })
}
