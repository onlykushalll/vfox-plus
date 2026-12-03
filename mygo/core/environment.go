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

package core

import "strings"

// Variable is the value of the variable called name in the environment of a
// machine whose operating system is goos, empty without one. Windows takes names
// whatever their case: it writes PATH as `Path`, and a program that a shell of
// MSYS starts, such as Git Bash, gets SystemRoot as `SYSTEMROOT`.
func Variable(goos string, environment map[string]string, name string) string {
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
