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

package profile

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// Every plugin of the organisation says what commands its SDK brings, by which
// the application suggests it.
func TestEveryPluginNamesTheCommandsOfItsSDK(t *testing.T) {
	want := map[string][]string{
		"clang": {"clang"}, "cmake": {"cmake"}, "dart": {"dart"}, "deno": {"deno"}, "dotnet": {"dotnet"},
		"elixir": {"elixir"}, "erlang": {"erl"}, "etcd": {"etcd"}, "flutter": {"flutter"}, "golang": {"go"},
		"gradle": {"gradle"}, "groovy": {"groovy"}, "java": {"java", "javac"}, "kotlin": {"kotlinc", "kotlin"},
		"maven": {"mvn"}, "nodejs": {"node"}, "php": {"php"}, "python": {"python3", "python"},
		"scala": {"scala", "scalac"}, "zig": {"zig"},
	}
	registry := sourceRegistry(t, linux())
	if got := registry.Commands(); !reflect.DeepEqual(got, want) {
		t.Errorf("commands = %v, want %v", got, want)
	}
}

func TestTheCommandsOfAProfileAreNames(t *testing.T) {
	d, problems, err := ParseDocument([]byte(`{"plugin": "x", "commands": ["x", "x-y_1.2+", "../x", "a b", "-x", "", 3, "` + strings.Repeat("a", 65) + `"]}`))
	if err != nil || !d.Sections().Has(SectionCommands) {
		t.Fatalf("%v %v", problems, err)
	}
	if got := d.Resolve(linux()).Commands; !slices.Equal(got, []string{"x", "x-y_1.2+"}) {
		t.Errorf("commands = %q", got)
	}
	if len(problems) != 6 || !strings.HasPrefix(problems[0].Path, "commands[2]") {
		t.Errorf("problems = %v", problems)
	}
	// A section with nothing good in it comes from the next file about the plugin;
	// an empty one hides it.
	bad, _, _ := ParseDocument([]byte(`{"plugin": "x", "commands": ["/"]}`))
	empty, _, _ := ParseDocument([]byte(`{"plugin": "x", "commands": []}`))
	if got := Merge(bad, d).Resolve(linux()).Commands; !slices.Equal(got, []string{"x", "x-y_1.2+"}) {
		t.Errorf("after a bad section: %q", got)
	}
	if got := Merge(empty, d).Resolve(linux()).Commands; got != nil {
		t.Errorf("after an empty section: %q", got)
	}
}

func TestTheRegistryGivesTheCommandsOfEverySource(t *testing.T) {
	document := func(content string) Document {
		d, _, err := ParseDocument([]byte(content))
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	registry := NewRegistry(linux(), map[string]Document{
		"a": document(`{"plugin": "a", "commands": ["a"]}`),
		"b": document(`{"plugin": "b", "guide": "no commands"}`),
	})
	registry.SetCatalog(map[string]Document{"a": document(`{"plugin": "a", "commands": ["a2"]}`)})
	registry.SetUser(map[string]Document{"c": document(`{"plugin": "c", "commands": ["c"]}`)})
	if got := registry.Commands(); !reflect.DeepEqual(got, map[string][]string{"a": {"a2"}, "c": {"c"}}) {
		t.Errorf("commands = %v", got)
	}
	var none *Registry
	if none.Commands() != nil {
		t.Error("a nil registry names nothing")
	}
}

func TestLintFindsACommandListedTwice(t *testing.T) {
	got := lintStrings(`{"commands": ["x", "x"]}`, LintOptions{})
	if !slices.Equal(got, []string{`error: commands: "x" is listed twice`}) {
		t.Errorf("problems = %q", got)
	}
}

func TestReadTraits(t *testing.T) {
	for name, c := range map[string]struct {
		files map[string]string
		want  Traits
	}{
		"a plugin of the organisation": {map[string]string{
			"metadata.lua":     "--- !!! DO NOT EDIT OR RENAME !!!\nPLUGIN = {}\n\nPLUGIN.name = \"golang\"\nPLUGIN.version = \"0.4.3\"\n",
			"hooks/detect.lua": "function PLUGIN:Detect(ctx) end",
		}, Traits{Name: "golang", Detect: CapabilityPresent}},
		"a plugin without the hook": {map[string]string{
			"metadata.lua":        "PLUGIN = {\n  name = 'deno',\n  version = '1',\n}\n",
			"hooks/available.lua": "",
		}, Traits{Name: "deno", Detect: CapabilityAbsent}},
		"one file": {map[string]string{
			"main.lua": `PLUGIN = { name = "ruby" } function PLUGIN:Detect(ctx) end`,
		}, Traits{Name: "ruby", Detect: CapabilityPresent}},
		"nothing": {nil, Traits{}},
		"a name that is not a string": {map[string]string{
			"metadata.lua": "PLUGIN = {}\n-- PLUGIN.name = \"x\"\nPLUGIN.name = name\n",
		}, Traits{}},
	} {
		if got := ReadTraits(files(c.files)); got != c.want {
			t.Errorf("%s: %+v, want %+v", name, got, c.want)
		}
	}
}
