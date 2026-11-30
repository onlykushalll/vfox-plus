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

// The commands on the PATH of a machine, which tell what SDKs it has besides
// those of vfox, and so which plugins could be added.

package vfox

import (
	"os"
	"strings"
)

// CommandPath is where a command is.
type CommandPath struct {
	// Name is the command, such as `node`, and Path its file.
	Name, Path string
}

// FindCommands looks for the commands of names in the directories of the PATH of
// environment, of a machine whose operating system is goos. It finds, for each
// name, the first file there that may be executed and is of an SDK of the
// machine (see IsCommandOfTheMachine), and nothing for a name without one.
// isExecutable says whether a path is an executable file; IsExecutableFile by
// default, which looks at the machine of the application.
func FindCommands(goos string, environment map[string]string, names []string, isExecutable func(path string) bool) []CommandPath {
	locator := NewVfoxLocatorFor(goos, environment, isExecutable)
	separator, extensions := ":", []string{""}
	if goos == "windows" {
		separator = ";"
		extensions = windowsExtensions(environment)
	}
	var directories []string
	for _, entry := range strings.Split(variable(goos, environment, "PATH"), separator) {
		if goos == "windows" {
			// Windows takes an entry that is quoted, as some installers write it.
			entry = strings.Trim(entry, `"`)
		}
		// A relative entry stands for a folder that depends on where one is.
		if absolute(goos, entry) {
			directories = append(directories, entry)
		}
	}
	var found []CommandPath
	for _, name := range names {
		if path, ok := firstCommand(locator, goos, environment, directories, extensions, name); ok {
			found = append(found, CommandPath{Name: name, Path: path})
		}
	}
	return found
}

// firstCommand is the first file of name in the directories that is of an SDK of
// the machine.
func firstCommand(locator *VfoxLocator, goos string, environment map[string]string, directories, extensions []string, name string) (string, bool) {
	for _, directory := range directories {
		for _, extension := range extensions {
			path := locator.join(directory, name+extension)
			if locator.isExecutable(path) && IsCommandOfTheMachine(goos, environment, path) {
				return path, true
			}
		}
	}
	return "", false
}

// IsCommandOfTheMachine reports whether the file at path, on the PATH of a
// machine whose operating system is goos with environment, belongs to an SDK of
// the machine. It does not for the files of vfox, which it puts on the PATH of
// an activated shell, for the aliases of Windows that open the Microsoft Store
// for a program that is not installed, and for the `java` of macOS without any
// JDK, which asks to install one.
func IsCommandOfTheMachine(goos string, environment map[string]string, path string) bool {
	slashed := strings.ReplaceAll(path, `\`, "/")
	for _, directory := range []string{".vfox", ".version-fox"} {
		if strings.Contains(slashed, "/"+directory+"/") {
			return false
		}
	}
	if home := strings.TrimRight(strings.ReplaceAll(variable(goos, environment, "VFOX_HOME"), `\`, "/"), "/"); home != "" {
		if strings.HasPrefix(slashed, home+"/") {
			return false
		}
	}
	switch goos {
	case "windows":
		return !strings.Contains(strings.ToLower(slashed), "/microsoft/windowsapps/")
	case "darwin":
		return path != "/usr/bin/java" && path != "/usr/bin/javac" || hasJDK(environment["HOME"])
	}
	return true
}

// jdkDirectories are where macOS keeps the JDKs, of every user and of one.
var jdkDirectories = []string{"/Library/Java/JavaVirtualMachines"}

// hasJDK reports whether macOS has a JDK for its `java` stand-in to run.
func hasJDK(home string) bool {
	directories := jdkDirectories
	if home != "" {
		directories = append(directories[:len(directories):len(directories)], home+"/Library/Java/JavaVirtualMachines")
	}
	for _, directory := range directories {
		if entries, err := os.ReadDir(directory); err == nil && len(entries) > 0 {
			return true
		}
	}
	return false
}

// variable is the value of name in environment; Windows takes names whatever
// their case.
func variable(goos string, environment map[string]string, name string) string {
	if value, ok := environment[name]; ok || goos != "windows" {
		return value
	}
	for key, value := range environment {
		if strings.EqualFold(key, name) {
			return value
		}
	}
	return ""
}

// windowsExtensions are the extensions of the programs of Windows, those of
// PATHEXT, in lower case, in its order.
func windowsExtensions(environment map[string]string) []string {
	list := variable("windows", environment, "PATHEXT")
	if list == "" {
		list = ".COM;.EXE;.BAT;.CMD"
	}
	var extensions []string
	for _, extension := range strings.Split(list, ";") {
		if extension != "" {
			extensions = append(extensions, strings.ToLower(extension))
		}
	}
	return extensions
}

// absolute reports whether path is an absolute path of a machine of goos.
func absolute(goos, path string) bool {
	if goos != "windows" {
		return strings.HasPrefix(path, "/")
	}
	return len(path) > 2 && path[1] == ':' && (path[2] == '\\' || path[2] == '/') || strings.HasPrefix(path, `\\`)
}
