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

package builtin_test

import (
	"testing"

	"github.com/version-fox/vfox-plus/mygo/core/profile"
	"github.com/version-fox/vfox-plus/mygo/core/profile/builtin"
)

func TestEveryProfileReadsAsTheRegistryReadsIt(t *testing.T) {
	names := builtin.Names()
	if len(names) == 0 {
		t.Fatal("no profiles are among the assets: run vfxtool prepare")
	}
	for _, name := range names {
		content, ok := builtin.File(name)
		if !ok {
			t.Fatalf("%s has no file", name)
		}
		if _, problems, err := profile.ParseDocument(content); err != nil || len(problems) != 0 {
			t.Errorf("%s does not read: %v %v", name, err, problems)
		}
		if d, ok := builtin.Document(name); !ok || d.Plugin != name {
			t.Errorf("%s is %q, %v", name, d.Plugin, ok)
		}
		if got := builtin.Sums()[name]; got != profile.SHA256(content) {
			t.Errorf("the sum of %s is %q", name, got)
		}
	}
	if _, ok := builtin.Document("no-such-plugin"); ok {
		t.Error("a plugin without a profile has one")
	}
}

// TestTheRegistryReadsEachProfileOnceAndAgainAfterForgetting is what keeps the memory of the application low: the
// profiles are read when first asked for, a look at every plugin keeps none, and Forget lets go of those kept.
func TestTheRegistryReadsEachProfileOnceAndAgainAfterForgetting(t *testing.T) {
	reads := map[string]int{}
	registry := profile.NewLazyRegistry(profile.Platform{OS: "linux", Arch: "amd64"}, builtin.Names(), func(name string) (profile.Document, bool) {
		reads[name]++
		return builtin.Document(name)
	})
	if len(reads) != 0 {
		t.Fatalf("a new registry read %v", reads)
	}
	installs := registry.Installs()
	if len(installs) == 0 || len(reads) != len(builtin.Names()) {
		t.Fatalf("a look at every plugin read %d of %d", len(reads), len(builtin.Names()))
	}
	for range 2 {
		if _, ok := registry.Lookup("nodejs"); !ok {
			t.Fatal("no profile of nodejs")
		}
	}
	if reads["nodejs"] != 2 {
		t.Errorf("nodejs was read %d times, want once for the look at every plugin and once for the two lookups", reads["nodejs"])
	}
	// The look at every plugin does not read what is kept again.
	registry.Installs()
	if reads["nodejs"] != 2 {
		t.Errorf("a kept profile was read again: %d", reads["nodejs"])
	}
	registry.Forget()
	if _, ok := registry.Lookup("nodejs"); !ok || reads["nodejs"] != 3 {
		t.Errorf("after Forget, nodejs was read %d times, want a third", reads["nodejs"])
	}
}
