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

package vfox

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"

	core "github.com/version-fox/vfox-plus/mygo/core"
)

// IsRemotePluginSource reports whether source is a URL rather than a local
// path.
func IsRemotePluginSource(source string) bool {
	return strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://")
}

// VfoxMovesPluginSource reports whether vfox would move source instead of
// reading it.
//
// vfox (still in 1.1.0) renames a local `.lua` plugin into its temporary
// directory, which deletes the user's file and fails when the file is on
// another filesystem; local `.zip` archives and URLs are only read. See
// docs/en/dev/vfox-cli-contract.md.
func VfoxMovesPluginSource(source string) bool {
	return !IsRemotePluginSource(source) && strings.HasSuffix(strings.ToLower(source), ".lua")
}

// VfoxTemporaryDirectory is the temporary directory of vfox when it runs with
// environment on a machine of goos, whose files are files: `~/.version-fox/tmp`
// if the legacy `~/.version-fox` exists, `~/.vfox/tmp` otherwise (on Windows
// under %USERPROFILE%, see userHomeDir). Without a home, where vfox does not run
// at all, the temporary directory of the system.
func VfoxTemporaryDirectory(files core.Files, goos string, environment map[string]string) string {
	if home := userHomeDir(goos, environment); home != "" {
		legacy := files.Join(home, ".version-fox")
		if files.IsDir(legacy) {
			return files.Join(legacy, "tmp")
		}
		return files.Join(home, ".vfox", "tmp")
	}
	if goos == runtime.GOOS {
		return os.TempDir()
	}
	return "/tmp"
}

// PreparedPluginSource is a plugin source that is safe to hand to vfox.
type PreparedPluginSource struct {
	// Path is the path or URL to pass to `vfox add --source`.
	Path    string
	dispose func()
}

// IsCopy reports whether Path is a private copy of the original source.
func (p PreparedPluginSource) IsCopy() bool { return p.dispose != nil }

// Dispose deletes the private copy, if one was made.
func (p PreparedPluginSource) Dispose() {
	if p.dispose != nil {
		p.dispose()
	}
}

// PreparePluginSource prepares source, a URL or a file of the machine of the
// application, for `vfox add --source` of a vfox whose files are files, whose
// temporary directory is temporaryRoot, and which runs on another machine when
// elsewhere is true.
//
// A local `.lua` file is copied into a new directory under temporaryRoot, so
// that vfox moves the copy and the user's file stays where it is. Pass the
// VfoxTemporaryDirectory: vfox moves the file with a rename into a new directory
// there, which only works on the same filesystem. If the copy cannot be made on
// the machine of the application, the original path is returned and vfox reports
// the problem; it fails to create its own directory in temporaryRoot before
// moving anything. Other sources are returned as they are.
//
// A vfox on another machine reads no file of this one, so every file is copied
// there, and it fails when that cannot be done: the same path there may be
// another file, which vfox would move.
func PreparePluginSource(files core.Files, source, temporaryRoot string, elsewhere bool) (PreparedPluginSource, error) {
	original := PreparedPluginSource{Path: source}
	if IsRemotePluginSource(source) || !elsewhere && !VfoxMovesPluginSource(source) {
		return original, nil
	}
	content, err := readPluginSource(source)
	if err == nil {
		var path string
		var dispose func()
		path, dispose, err = files.TemporaryCopy(temporaryRoot, source, content)
		if err == nil {
			return PreparedPluginSource{Path: path, dispose: dispose}, nil
		}
	}
	if !elsewhere {
		return original, nil
	}
	return PreparedPluginSource{}, fmt.Errorf("Cannot copy the plugin file: %w", err) //nolint:staticcheck // Shown to the user as it is.
}

// maxPluginSource is the most that a plugin file may hold: a plugin is code.
const maxPluginSource = 32 << 20

// readPluginSource reads a plugin file that the user chose.
func readPluginSource(source string) ([]byte, error) {
	file, err := os.Open(source) //nolint:gosec // The user chose the plugin file.
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	content, err := io.ReadAll(io.LimitReader(file, maxPluginSource+1))
	if err == nil && len(content) > maxPluginSource {
		err = fmt.Errorf("%s is larger than %d MiB", source, maxPluginSource>>20)
	}
	return content, err
}
