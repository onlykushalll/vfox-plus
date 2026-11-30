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

package core_test

import (
	"testing"

	"github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
)

func TestTheOfficialPluginsHaveTheirOwnLetters(t *testing.T) {
	seen := map[string]string{}
	for _, plugin := range testsupport.OfficialPlugins {
		letters := core.Monogram(plugin)
		if other, taken := seen[letters]; taken {
			t.Errorf("%s and %s are both %s", plugin, other, letters)
		}
		seen[letters] = plugin
		if len([]rune(letters)) != 2 {
			t.Errorf("%s is %q", plugin, letters)
		}
	}
	for name, want := range map[string]string{"Golang": "Go", "ruby": "R", "mvn2": "M", "élan": "É", "": "?"} {
		if got := core.Monogram(name); got != want {
			t.Errorf("%q is %q, want %q", name, got, want)
		}
	}
}

func TestTheTileOfAProjectShowsTheFirstLettersOfItsName(t *testing.T) {
	for name, want := range map[string]string{
		"polyglot-monorepo": "PM", "payments_api": "PA", "mobile app.v2": "MA", "storefront": "S", "élan-2": "É2", "--": "?", "": "?",
	} {
		if got := core.ProjectMonogram(name); got != want {
			t.Errorf("%q is %q, want %q", name, got, want)
		}
	}
}

func TestARowNamesTheFirstOfManyThingsAndCountsTheRest(t *testing.T) {
	items := []string{"a", "b", "c", "d", "e"}
	for count, want := range []int{0, 0, 0, 0, 0, 2} {
		named, more := core.Summarize(items[:count], 3)
		if more != want || len(named)+more != count {
			t.Errorf("%d items: %q and %d more", count, named, more)
		}
	}
}
