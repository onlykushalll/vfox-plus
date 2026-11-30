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

import (
	"strings"
	"unicode"
)

// monograms are the letters of the avatars of the official plugins of vfox, whose
// first letters are often the same: golang, gradle and groovy would all be G. The
// web interface has the same table (mygo/web/src/dom.ts).
var monograms = map[string]string{
	"clang": "Cl", "cmake": "Cm", "dart": "Da", "deno": "De", "dotnet": ".N", "elixir": "Ex", "erlang": "Er",
	"etcd": "Et", "flutter": "Fl", "golang": "Go", "gradle": "Gr", "groovy": "Gv", "java": "Jv", "kotlin": "Kt",
	"maven": "Mv", "nodejs": "Js", "php": "Ph", "python": "Py", "scala": "Sc", "zig": "Zg",
}

// ProjectMonogram is what the tile of a project shows: the first letters of the
// first two words of its name, or the first letter of a name of one word, which
// tells the projects of a list apart.
func ProjectMonogram(name string) string {
	words := strings.FieldsFunc(name, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	var letters []rune
	for _, word := range words[:min(len(words), 2)] {
		for _, r := range word {
			letters = append(letters, unicode.ToUpper(r))
			break
		}
	}
	if len(letters) == 0 {
		return "?"
	}
	return string(letters)
}

// Summarize returns the first of items that a row names and how many more it
// counts, such as the tools of a project: up to limit, or all of them where only
// one more would be counted.
func Summarize(items []string, limit int) (named []string, more int) {
	if len(items) <= limit+1 {
		return items, 0
	}
	return items[:limit], len(items) - limit
}

// Monogram is what the avatar of name shows: two letters for an official plugin of
// vfox, so that the twenty of them are told apart, and the first character of any
// other name in upper case, or "?" for an empty one.
func Monogram(name string) string {
	if letters, ok := monograms[strings.ToLower(name)]; ok {
		return letters
	}
	for _, r := range name {
		return string(unicode.ToUpper(r))
	}
	return "?"
}
