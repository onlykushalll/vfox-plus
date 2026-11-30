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
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Files are the files of the machine that processes run on, which may not be the
// machine of the application: a distribution of WSL, or a container (see package
// env). Paths are those of that machine.
type Files interface {
	// Join joins the elements into a path of the machine.
	Join(elements ...string) string
	// IsDir reports whether path is an existing directory.
	IsDir(path string) bool
	// ReadFile returns the content of the file at path, which fails with
	// fs.ErrNotExist when there is none, and for a file larger than limit bytes.
	ReadFile(path string, limit int64) ([]byte, error)
	// Tree returns the files of directory, with at least those of entries, files
	// and directories of it, that exist.
	Tree(directory string, entries ...string) (fs.FS, error)
	// TemporaryCopy writes content into a file called name in a new directory of
	// root, which it makes if it is missing, and returns the path of the file.
	// dispose removes the new directory.
	TemporaryCopy(root, name string, content []byte) (path string, dispose func(), err error)
	// Append adds content to the end of the file at path and leaves what the file
	// holds as it is. A missing file is made, with the directories that are
	// missing, for the user only.
	Append(path string, content []byte) error
}

// TemporaryPrefix starts the name of every directory that TemporaryCopy makes.
const TemporaryPrefix = "vfox-plus-plugin-"

// LocalFiles are the Files of the machine of the application.
type LocalFiles struct{}

// Join implements Files.
func (LocalFiles) Join(elements ...string) string { return filepath.Join(elements...) }

// IsDir implements Files.
func (LocalFiles) IsDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// ReadFile implements Files.
func (LocalFiles) ReadFile(name string, limit int64) ([]byte, error) {
	file, err := os.Open(name) //nolint:gosec // A file of a project or a plugin that the application reads.
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	if info, err := file.Stat(); err != nil {
		return nil, err
	} else if info.IsDir() {
		return nil, &fs.PathError{Op: "read", Path: name, Err: fs.ErrNotExist}
	}
	content, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err == nil && int64(len(content)) > limit {
		err = &fs.PathError{Op: "read", Path: name, Err: ErrTooLarge}
	}
	if err != nil {
		return nil, err
	}
	return content, nil
}

// ErrTooLarge reports that a file is larger than what a read allows.
var ErrTooLarge = errors.New("the file is too large")

// Tree implements Files. The tree is the directory itself, read as it is walked.
func (LocalFiles) Tree(directory string, _ ...string) (fs.FS, error) {
	if info, err := os.Stat(directory); err != nil {
		return nil, err
	} else if !info.IsDir() {
		return nil, &fs.PathError{Op: "open", Path: directory, Err: fs.ErrNotExist}
	}
	return os.DirFS(directory), nil
}

// TemporaryCopy implements Files.
func (LocalFiles) TemporaryCopy(root, name string, content []byte) (string, func(), error) {
	if err := os.MkdirAll(root, 0o750); err != nil {
		return "", nil, err
	}
	directory, err := os.MkdirTemp(root, TemporaryPrefix)
	if err != nil {
		return "", nil, err
	}
	dispose := func() { _ = os.RemoveAll(directory) }
	path := filepath.Join(directory, CopyName(name))
	if err := os.WriteFile(path, content, 0o600); err != nil { //nolint:gosec // A new directory below a directory of vfox.
		dispose()
		return "", nil, err
	}
	return path, dispose, nil
}

// Append implements Files. The file is opened to append, so that a link, such as
// a startup file that a dotfile manager keeps elsewhere, is written through.
func (LocalFiles) Append(name string, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o700); err != nil {
		return err
	}
	file, err := os.OpenFile(name, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600) //nolint:gosec // A startup file that the user asked to change.
	if err != nil {
		return err
	}
	_, err = file.Write(content)
	return errors.Join(err, file.Close())
}

// CopyName is the name of the copy of the file called name: the last element of
// it, whatever separators it uses, or plugin.lua for a name without one.
func CopyName(name string) string {
	// Base takes what is left of a separator of this system, so that no name leads
	// out of the directory that gets the copy.
	name = filepath.Base(name[strings.LastIndexAny(name, `/\`)+1:])
	if name == "." || name == ".." || name == string(filepath.Separator) {
		return "plugin.lua"
	}
	return name
}
