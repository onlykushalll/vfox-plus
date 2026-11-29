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
	"os"
	"path/filepath"
	"runtime"
)

// userHomeDir returns the home directory that vfox uses on goos with
// environment: %USERPROFILE% on Windows, HOME elsewhere.
func userHomeDir(goos string, environment map[string]string) string {
	if goos == "windows" {
		if home := environment["USERPROFILE"]; home != "" {
			return home
		}
	}
	return environment["HOME"]
}

// neutralDirectory is the working directory for commands that are not tied to a
// project, on the machine of the application: the system drive root on Windows,
// the filesystem root elsewhere.
func neutralDirectory() string {
	if runtime.GOOS != "windows" {
		return "/"
	}
	if systemDrive := os.Getenv("SystemDrive"); systemDrive != "" {
		return systemDrive + string(filepath.Separator)
	}
	if temp := os.TempDir(); temp != "" {
		return temp
	}
	return `C:\`
}
