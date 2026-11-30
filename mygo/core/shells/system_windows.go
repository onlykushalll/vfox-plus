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

//go:build windows

package shells

import (
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// systemWindows is the Windows of the machine of the application.
func systemWindows() Windows { return windowsSystem{} }

type windowsSystem struct{}

// RegistryString implements Windows.
func (windowsSystem) RegistryString(hive Hive, path, name string) (string, bool) {
	root := registry.CURRENT_USER
	if hive == LocalMachine {
		root = registry.LOCAL_MACHINE
	}
	key, err := registry.OpenKey(root, path, registry.QUERY_VALUE)
	if err != nil {
		return "", false
	}
	defer func() { _ = key.Close() }()
	value, kind, err := key.GetStringValue(name)
	if err != nil {
		return "", false
	}
	if kind == registry.EXPAND_SZ {
		if expanded, err := registry.ExpandString(value); err == nil {
			value = expanded
		}
	}
	return value, true
}

// DocumentsFolder implements Windows. The folder is not checked, which a folder
// that is moved to a network could take long for.
func (windowsSystem) DocumentsFolder() (string, bool) {
	path, err := windows.KnownFolderPath(windows.FOLDERID_Documents, windows.KF_FLAG_DONT_VERIFY)
	return path, err == nil && path != ""
}
