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
