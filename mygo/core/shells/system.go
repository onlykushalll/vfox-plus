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

package shells

import (
	"os"
	"path/filepath"
	"runtime"
)

// Disk lists the files of the machine of the application, which core.Files does
// not.
type Disk interface {
	// File reports whether path is a file, which on Windows may be an alias that
	// runs an app of the Store.
	File(path string) bool
	// Executable reports whether path is a program: on Unix a file that may be
	// run, on Windows any file.
	Executable(path string) bool
	// Resolve is the file that path leads to through symbolic links, or path
	// itself where that cannot be told.
	Resolve(path string) string
	// List returns the names of the files and folders in directory, none for one
	// that is missing.
	List(directory string) []string
}

// Windows is what finding shells asks Windows itself.
type Windows interface {
	// RegistryString is the string value called name of the key at path in hive,
	// with its environment variables expanded, and whether there is one. The
	// empty name is that of the default value.
	RegistryString(hive Hive, path, name string) (string, bool)
	// DocumentsFolder is the folder of the documents of the user, which OneDrive
	// may have moved.
	DocumentsFolder() (string, bool)
}

// Hive is a hive of the registry of Windows.
type Hive int

// The hives of the registry that finding shells reads.
const (
	CurrentUser Hive = iota
	LocalMachine
)

// localDisk is the Disk of the machine of the application.
type localDisk struct{}

// File implements Disk.
func (localDisk) File(path string) bool {
	info, err := os.Stat(path)
	if err != nil && runtime.GOOS == "windows" {
		// An app execution alias, which os.Stat cannot follow.
		info, err = os.Lstat(path)
	}
	return err == nil && !info.IsDir()
}

// Executable implements Disk.
func (d localDisk) Executable(path string) bool {
	if runtime.GOOS == "windows" {
		return d.File(path)
	}
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Mode()&0o111 != 0
}

// Resolve implements Disk.
func (localDisk) Resolve(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return path
}

// List implements Disk.
func (localDisk) List(directory string) []string {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil
	}
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names
}
