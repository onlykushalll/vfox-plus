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

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunSaysHowManyFilesItChecked(t *testing.T) {
	directory := t.TempDir()
	write := func(name, content string) string {
		t.Helper()
		path := filepath.Join(directory, name)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	const profile = `{"schema": 2, "plugin": "demo", "shorthands": [{"name": "latest", "meaning": {"en": "The newest release", "zh": "最新版本"}}]}`
	good := write("good.json", profile)
	other := write("other.json", profile)
	bad := write("bad.json", `not JSON`)
	for _, test := range []struct {
		files []string
		want  string
	}{
		{[]string{good}, "1 file checked\n"},
		{[]string{good, other}, "2 files checked\n"},
	} {
		var output strings.Builder
		if err := run(test.files, &output); err != nil || output.String() != test.want {
			t.Errorf("run(%d files) says %q, %v; want %q", len(test.files), output.String(), err, test.want)
		}
	}
	for _, test := range []struct {
		files []string
		want  string
	}{
		{[]string{bad}, "problems in 1 of 1 file"},
		{[]string{good, bad}, "problems in 1 of 2 files"},
	} {
		var output strings.Builder
		if err := run(test.files, &output); err == nil || err.Error() != test.want {
			t.Errorf("run(%d files) fails with %v, want %q", len(test.files), err, test.want)
		}
		if !strings.Contains(output.String(), "bad.json: ") {
			t.Errorf("the problem is not said: %q", output.String())
		}
	}
}
