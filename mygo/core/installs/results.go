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

// What looking found, as installs: one for each home of an SDK, whatever
// number of rules lead to it.

package installs

import (
	"regexp"
	"slices"
	"strings"

	"github.com/version-fox/vfox-plus/mygo/core/profile"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
)

// Install is an SDK that a machine has besides those of vfox.
type Install struct {
	// Plugin is the name of the plugin of the SDK.
	Plugin string
	// Sources are what installed it, such as `sdkman` or `apt`, those of the
	// rules that lead to it, in their order.
	Sources []string
	// Version is its version, empty where nothing says it.
	Version string
	// Path is its home, as the machine writes paths.
	Path string
	// Resolved is Path with its links followed.
	Resolved string
	// Shared reports a home that holds other programs besides the SDK, such as
	// `/usr`: vfox would put all of them first on the PATH, were it linked.
	Shared bool
}

// versionName is a version that vfox could name a link after: what it takes for
// names, with a digit, of at most maxVersionName bytes.
var versionName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+-]*$`)

// maxVersionName is the longest name of a version.
const maxVersionName = 128

// Results are the installs of what Find found for queries on the machine m,
// without those of vfox, by plugin name and the newest first.
func Results(m Machine, queries []Query, found Found) []Install {
	var results []Install
	index := map[string]int{}
	managed := managedBy(m)
	for _, hit := range found.Hits {
		if hit.Query < 0 || hit.Query >= len(queries) {
			continue
		}
		query := queries[hit.Query]
		if managed(hit.Home) || managed(hit.Resolved) {
			continue
		}
		version, ok := versionOf(query.Rule.Version, hit, found.Packages)
		if !ok {
			continue
		}
		key := query.Plugin + "\x00" + m.fold(hit.Resolved)
		if at, there := index[key]; there {
			install := &results[at]
			if !slices.Contains(install.Sources, query.Rule.Source) {
				install.Sources = append(install.Sources, query.Rule.Source)
			}
			// The folder itself names an install better than a link to it, such as
			// the `22` that mise links to `22.11.0`.
			if install.Path != install.Resolved && m.fold(hit.Home) == m.fold(hit.Resolved) {
				install.Path = install.Resolved
				if version != "" {
					install.Version = version
				}
			} else if install.Version == "" {
				install.Version = version
			}
			continue
		}
		index[key] = len(results)
		results = append(results, Install{
			Plugin: query.Plugin, Sources: []string{query.Rule.Source}, Version: version,
			Path: m.native(hit.Home), Resolved: m.native(hit.Resolved),
			Shared: m.Shared(hit.Home) || m.Shared(hit.Resolved),
		})
	}
	slices.SortStableFunc(results, func(x, y Install) int {
		if c := strings.Compare(x.Plugin, y.Plugin); c != 0 {
			return c
		}
		return vfox.CompareVersions(y.Version, x.Version)
	})
	return results
}

// versionOf reads the version of a hit, and false for one that has none where
// its rule says one shows.
func versionOf(rule profile.InstallVersion, hit Hit, packages map[string]string) (string, bool) {
	switch rule.From {
	case profile.VersionNone:
		return "", true
	case profile.VersionOfPackage:
		version, ok := packages[rule.Package]
		if !ok {
			return "", false
		}
		version = upstreamVersion(version)
		if rule.Pattern != nil {
			return captured(rule.Pattern, version)
		}
		return valid(version)
	case profile.VersionInFile:
		return captured(rule.Pattern, string(hit.Content))
	case profile.VersionInFileNames:
		var best string
		for _, name := range hit.Names {
			if version, ok := captured(rule.Pattern, name); ok && (best == "" || vfox.CompareVersions(version, best) > 0) {
				best = version
			}
		}
		return best, best != ""
	}
	name := hit.Match[strings.LastIndex(hit.Match, "/")+1:]
	if rule.Pattern != nil {
		return captured(rule.Pattern, name)
	}
	// The folders of version managers often start with a `v`.
	if rest, ok := strings.CutPrefix(name, "v"); ok && rest != "" && rest[0] >= '0' && rest[0] <= '9' {
		name = rest
	}
	return valid(name)
}

// captured is the version that pattern takes out of text.
func captured(pattern *regexp.Regexp, text string) (string, bool) {
	match := pattern.FindStringSubmatch(text)
	if match == nil {
		return "", false
	}
	if i := pattern.SubexpIndex("version"); i >= 0 {
		return valid(strings.TrimSpace(match[i]))
	}
	var parts []string
	for _, group := range []string{"major", "minor", "patch"} {
		if i := pattern.SubexpIndex(group); i >= 0 && match[i] != "" {
			parts = append(parts, match[i])
		}
	}
	return valid(strings.Join(parts, "."))
}

func valid(version string) (string, bool) {
	return version, len(version) <= maxVersionName && versionName.MatchString(version) && strings.ContainsAny(version, "0123456789")
}

// upstreamVersion is the version of the program of a version of a package of
// Debian: without its epoch, the revision of the package and the marks of
// repacking, such as 18.19.1 of `18.19.1+dfsg-6ubuntu5` and 3.28.3 of
// `1:3.28.3-1build7`.
func upstreamVersion(version string) string {
	if _, rest, ok := strings.Cut(version, ":"); ok {
		version = rest
	}
	if i := strings.LastIndex(version, "-"); i > 0 {
		version = version[:i]
	}
	for _, mark := range []string{"+dfsg", "+ds", "+really", "~"} {
		if i := strings.Index(version, mark); i > 0 {
			version = version[:i]
		}
	}
	return version
}

// vfoxFolders are the folders of vfox in a home folder, whose versions it
// manages already.
var vfoxFolders = []string{".vfox", ".version-fox"}

// managedBy reports whether a path, with `/` between its parts, belongs to vfox.
func managedBy(m Machine) func(string) bool {
	var roots []string
	if home := m.home(); home != "" {
		for _, folder := range vfoxFolders {
			roots = append(roots, home+"/"+folder)
		}
	}
	if value, ok := m.variable("VFOX_HOME"); ok && value != "" {
		roots = append(roots, trimSlash(m.slashed(value)))
	}
	return func(path string) bool {
		folded := m.fold(path)
		return slices.ContainsFunc(roots, func(root string) bool {
			root = m.fold(root)
			return folded == root || strings.HasPrefix(folded, root+"/")
		})
	}
}

// SamePath reports whether the paths of the machine name the same folder, as far
// as their names tell.
func (m Machine) SamePath(a, b string) bool {
	return m.fold(trimSlash(m.slashed(a))) == m.fold(trimSlash(m.slashed(b)))
}

// fold is path as the machine compares paths: whatever their case on Windows.
func (m Machine) fold(path string) string {
	if m.OS == "windows" {
		return strings.ToLower(path)
	}
	return path
}

// sharedRoots are folders that hold the programs of many installs.
var sharedRoots = map[string][]string{
	"linux":   {"/", "/usr", "/usr/local", "/opt", "/home/linuxbrew/.linuxbrew", "/snap"},
	"darwin":  {"/", "/usr", "/usr/local", "/opt", "/opt/homebrew", "/opt/local"},
	"windows": {"c:", "c:/windows", "c:/windows/system32", "c:/programdata/chocolatey", "c:/program files", "c:/program files (x86)"},
}

// Shared reports whether the folder home of the machine holds the programs of
// others besides an SDK: linking it would put all of them first on the PATH.
func (m Machine) Shared(home string) bool {
	folded := trimSlash(m.fold(m.slashed(home)))
	if own := m.fold(m.home()); own != "" && folded == own {
		return true
	}
	roots := sharedRoots[m.OS]
	if roots == nil {
		roots = sharedRoots["linux"]
	}
	if m.OS == "windows" {
		// The prefixes of MSYS2 hold many programs.
		if strings.HasSuffix(folded, "/msys64/clang64") || strings.HasSuffix(folded, "/msys64/ucrt64") ||
			strings.HasSuffix(folded, "/msys64/mingw64") || strings.HasSuffix(folded, "/msys64/usr") ||
			strings.HasSuffix(folded, "/scoop/shims") {
			return true
		}
		if len(folded) == 2 && folded[1] == ':' {
			return true
		}
	}
	return slices.Contains(roots, folded) || m.OS != "windows" && folded == m.fold(m.home())+"/.local"
}
