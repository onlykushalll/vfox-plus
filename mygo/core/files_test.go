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
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	core "github.com/version-fox/vfox-plus/mygo/core"
)

func TestAppendingToAFileOfTheMachine(t *testing.T) {
	root := t.TempDir()
	var files core.LocalFiles
	file := filepath.Join(root, "new", "folders", "file")
	for _, content := range []string{"one\r\n", "two\r\n"} {
		if err := files.Append(file, []byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if content, err := os.ReadFile(file); err != nil || string(content) != "one\r\ntwo\r\n" { //nolint:gosec // The file of the test.
		t.Errorf("%q %v", content, err)
	}
	// The mode of a file that was there stays, and a link is written through.
	if err := os.Chmod(file, 0o640); err != nil { //nolint:gosec // A mode that appending has to keep.
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(file, link); err != nil {
		t.Skipf("no links: %v", err)
	}
	if err := files.Append(link, []byte("three\n")); err != nil {
		t.Fatal(err)
	}
	if content, err := os.ReadFile(file); err != nil || string(content) != "one\r\ntwo\r\nthree\n" { //nolint:gosec // The file of the test.
		t.Errorf("%q %v", content, err)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&fs.ModeSymlink == 0 {
		t.Errorf("the link was replaced: %v %v", info, err)
	}
	if info, err := os.Stat(file); err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0o640) {
		t.Errorf("mode %v %v", info, err)
	}
	if err := files.Append(filepath.Join(file, "below"), nil); err == nil {
		t.Error("a file is no folder")
	}
}

func TestReadingAFileOfTheMachine(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "file")
	if err := os.WriteFile(file, []byte("12345"), 0o600); err != nil {
		t.Fatal(err)
	}
	var files core.LocalFiles
	if content, err := files.ReadFile(file, 5); err != nil || string(content) != "12345" {
		t.Errorf("%q %v", content, err)
	}
	if _, err := files.ReadFile(file, 4); !errors.Is(err, core.ErrTooLarge) {
		t.Errorf("a large file: %v", err)
	}
	for _, missing := range []string{filepath.Join(root, "missing"), root} {
		if _, err := files.ReadFile(missing, 4); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s: %v", missing, err)
		}
	}
}
