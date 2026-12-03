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

// Where vfox is, on the machine of the application and on the others that it
// runs on, such as a container, which may run another operating system.

package vfox

import (
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"

	core "github.com/version-fox/vfox-plus/mygo/core"
)

// ExecutableName is the name of the vfox executable of an operating system, as
// runtime.GOOS names it, looked up in `PATH` when no path is known.
func ExecutableName(goos string) string {
	if goos == "windows" {
		return "vfox.exe"
	}
	return "vfox"
}

// VfoxExecutableName is the name of the vfox executable of the machine of the
// application.
var VfoxExecutableName = ExecutableName(runtime.GOOS)

// IsExecutableFile reports whether path is an existing regular file of the
// machine of the application that anybody may execute. On Windows any regular
// file counts: executability is decided by the extension (.exe, .bat, …) and the
// file system.
func IsExecutableFile(path string) bool {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	return runtime.GOOS == "windows" || info.Mode()&0o111 != 0
}

// VfoxLocator finds the vfox executable when the user did not configure one.
//
// Desktop launchers often start applications with a shorter `PATH` than a
// terminal has, so well-known install locations are searched as well.
type VfoxLocator struct {
	goos          string
	environment   map[string]string
	isExecutable  func(path string) bool
	fallbackCache []string
}

// NewVfoxLocator creates a locator for the machine of the application, which
// searches environment and, for executability, isExecutable (IsExecutableFile by
// default, a stub in tests).
func NewVfoxLocator(environment map[string]string, isExecutable func(path string) bool) *VfoxLocator {
	return NewVfoxLocatorFor(runtime.GOOS, environment, isExecutable)
}

// NewVfoxLocatorFor creates a locator for a machine that runs goos, with the
// environment of its processes. isExecutable says whether a path of that machine
// is an executable file; IsExecutableFile by default, which looks at the machine
// of the application.
func NewVfoxLocatorFor(goos string, environment map[string]string, isExecutable func(path string) bool) *VfoxLocator {
	if isExecutable == nil {
		isExecutable = IsExecutableFile
	}
	return &VfoxLocator{goos: goos, environment: environment, isExecutable: isExecutable}
}

// FallbackDirectories are the directories searched in addition to `PATH`, in
// order.
func (l *VfoxLocator) FallbackDirectories() []string {
	if l.fallbackCache == nil {
		if l.goos == "windows" {
			l.fallbackCache = windowsDirectories(l)
		} else {
			l.fallbackCache = unixDirectories(l)
		}
	}
	return l.fallbackCache
}

// SearchDirectories returns all directories that are searched, without
// duplicates: `PATH` first, then FallbackDirectories.
func (l *VfoxLocator) SearchDirectories() []string {
	separator := ":"
	if l.goos == "windows" {
		separator = ";"
	}
	var path []string
	for _, entry := range strings.Split(core.Variable(l.goos, l.environment, "PATH"), separator) {
		if l.goos == "windows" {
			// Windows takes an entry that is quoted, as some installers write it.
			entry = strings.Trim(entry, `"`)
		}
		if entry != "" {
			path = append(path, entry)
		}
	}
	seen := make(map[string]bool)
	var result []string
	for _, directory := range append(path, l.FallbackDirectories()...) {
		if !seen[directory] {
			seen[directory] = true
			result = append(result, directory)
		}
	}
	return result
}

// Candidates returns the paths where vfox may be, in the order to try them.
func (l *VfoxLocator) Candidates() []string {
	directories := l.SearchDirectories()
	candidates := make([]string, len(directories))
	for i, directory := range directories {
		candidates[i] = l.join(directory, ExecutableName(l.goos))
	}
	return candidates
}

// Locate returns the path of the first vfox found, or empty.
func (l *VfoxLocator) Locate() string {
	for _, candidate := range l.Candidates() {
		if l.isExecutable(candidate) {
			return candidate
		}
	}
	return ""
}

// join joins paths of the machine of the locator.
func (l *VfoxLocator) join(elements ...string) string {
	if l.goos == runtime.GOOS {
		return filepath.Join(elements...)
	}
	joined := path.Join(elements...)
	if l.goos == "windows" {
		return strings.ReplaceAll(joined, "/", `\`)
	}
	return joined
}

// home is the home directory that the environment of the locator names, or the one
// of the user of the application on its own machine.
func (l *VfoxLocator) home(keys ...string) string {
	for _, key := range keys {
		if home := core.Variable(l.goos, l.environment, key); home != "" {
			return home
		}
	}
	if l.goos == runtime.GOOS {
		if home, err := os.UserHomeDir(); err == nil {
			return home
		}
	}
	return ""
}

// unixDirectories are the directories searched in addition to PATH: the usual
// places vfox is installed to, which desktop launchers, and the commands of an
// SSH session, often leave out of PATH.
func unixDirectories(l *VfoxLocator) []string {
	directories := []string{"/usr/local/bin", "/usr/bin"}
	if l.goos == "darwin" {
		// Where Homebrew installs on a Mac with Apple silicon.
		directories = append(directories, "/opt/homebrew/bin")
	}
	if home := l.home("HOME"); home != "" {
		directories = append(directories,
			l.join(home, ".local", "bin"),
			l.join(home, "bin"),
			l.join(home, ".linuxbrew", "bin"))
	}
	return append(directories, "/home/linuxbrew/.linuxbrew/bin", "/snap/bin")
}

// windowsDirectories are the directories searched in addition to PATH: the
// usual places vfox is installed to, which desktop launchers often leave out of
// PATH.
func windowsDirectories(l *VfoxLocator) []string {
	var directories []string
	localAppData := core.Variable(l.goos, l.environment, "LOCALAPPDATA")
	programFiles := core.Variable(l.goos, l.environment, "ProgramFiles")
	if programFiles == "" {
		programFiles = `C:\Program Files`
	}
	directories = append(directories, l.join(programFiles, "vfox"))
	if localAppData != "" {
		directories = append(directories,
			l.join(localAppData, "Programs", "vfox"),
			l.join(localAppData, "Microsoft", "WindowsApps"))
	}
	if home := l.home("USERPROFILE", "HOME"); home != "" {
		directories = append(directories,
			l.join(home, "scoop", "shims"),
			l.join(home, ".vfox", "bin"))
	}
	return directories
}
