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

package vfox_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/version-fox/vfox-plus/mygo/core/vfox"
)

// A locator looks at the paths of the machine that it is for, on whatever
// machine the application runs.
func TestUnixLocator(t *testing.T) {
	none := func(string) bool { return false }
	locator := vfox.NewVfoxLocatorFor("linux", map[string]string{"PATH": "/opt/bin::/usr/bin", "HOME": "/home/me"}, none)
	want := []string{"/opt/bin", "/usr/bin", "/usr/local/bin", "/home/me/.local/bin", "/home/me/bin", "/home/me/.linuxbrew/bin", "/home/linuxbrew/.linuxbrew/bin", "/snap/bin"}
	if got := locator.SearchDirectories(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %q", got)
	}
	if got := locator.Candidates()[0]; got != "/opt/bin/vfox" {
		t.Errorf("got %q", got)
	}
	found := map[string]bool{"/home/me/.local/bin/vfox": true, "/snap/bin/vfox": true}
	locator = vfox.NewVfoxLocatorFor("linux", map[string]string{"HOME": "/home/me"}, func(path string) bool { return found[path] })
	if got := locator.Locate(); got != "/home/me/.local/bin/vfox" {
		t.Errorf("got %q", got)
	}
}

func TestWindowsLocator(t *testing.T) {
	env := map[string]string{
		"PATH":         `C:\tools;D:\bin`,
		"USERPROFILE":  `C:\Users\me`,
		"LOCALAPPDATA": `C:\Users\me\AppData\Local`,
		"ProgramFiles": `C:\Program Files`,
	}
	locator := vfox.NewVfoxLocatorFor("windows", env, func(string) bool { return false })
	got := locator.SearchDirectories()
	for _, want := range []string{
		`C:\tools`,
		`D:\bin`,
		`C:\Program Files\vfox`,
		`C:\Users\me\AppData\Local\Programs\vfox`,
		`C:\Users\me\scoop\shims`,
	} {
		if !slices.Contains(got, want) {
			t.Errorf("%q missing in %q", want, got)
		}
	}
	want := `C:\Users\me\AppData\Local\Programs\vfox\vfox.exe`
	locator = vfox.NewVfoxLocatorFor("windows", env, func(path string) bool { return path == want })
	if got := locator.Locate(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	// Windows writes PATH as `Path`, and a shell of MSYS writes ProgramFiles in
	// capitals; an entry may be quoted.
	env = map[string]string{"Path": `"C:\Program Files (x86)\vfox";D:\bin`, "PROGRAMFILES": `E:\Programs`}
	got = vfox.NewVfoxLocatorFor("windows", env, func(string) bool { return false }).SearchDirectories()
	if len(got) < 3 || !slices.Equal(got[:3], []string{`C:\Program Files (x86)\vfox`, `D:\bin`, `E:\Programs\vfox`}) {
		t.Errorf("got %q", got)
	}
	if got := vfox.ExecutableName("windows"); got != "vfox.exe" {
		t.Errorf("got %q", got)
	}
}
