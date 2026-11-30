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

// Reading the startup files of shells, whatever they are encoded in.

package shells

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io/fs"
	"sync"
	"unicode/utf16"

	core "github.com/version-fox/vfox-plus/mygo/core"
)

// maxStartupFile is the largest startup file that is read.
const maxStartupFile = 1 << 20

// encoding is how a startup file writes its text. Windows PowerShell writes
// UTF-16 with a byte order mark where it appends to a profile with `>>`, which
// what the application appends has to follow.
type encoding int

const (
	// utf8Text is UTF-8, or a code page of Windows, which writes ASCII alike.
	utf8Text encoding = iota
	utf16LE
	utf16BE
)

// errNotText says that a startup file is in an encoding that the application
// neither reads nor writes.
var errNotText = errors.New("the file is neither UTF-8 nor UTF-16 text")

// decodeText is the text of a startup file, and how it writes it.
func decodeText(content []byte) (string, encoding, error) {
	var order binary.ByteOrder = binary.LittleEndian
	as := utf16LE
	switch {
	// UTF-32, whose byte order mark starts as that of UTF-16.
	case bytes.HasPrefix(content, []byte{0xFF, 0xFE, 0, 0}), bytes.HasPrefix(content, []byte{0, 0, 0xFE, 0xFF}):
		return "", utf8Text, errNotText
	case bytes.HasPrefix(content, []byte{0xFF, 0xFE}):
	case bytes.HasPrefix(content, []byte{0xFE, 0xFF}):
		order, as = binary.BigEndian, utf16BE
	default:
		content = bytes.TrimPrefix(content, []byte{0xEF, 0xBB, 0xBF})
		if bytes.IndexByte(content, 0) >= 0 {
			return "", utf8Text, errNotText
		}
		return string(content), utf8Text, nil
	}
	content = content[2:]
	if len(content)%2 != 0 {
		return "", as, errNotText
	}
	units := make([]uint16, len(content)/2)
	for i := range units {
		units[i] = order.Uint16(content[2*i:])
	}
	return string(utf16.Decode(units)), as, nil
}

// encodeText writes text as a file writes its own, without a byte order mark,
// to be appended to it.
func encodeText(text string, as encoding) []byte {
	if as == utf8Text {
		return []byte(text)
	}
	var order binary.ByteOrder = binary.LittleEndian
	if as == utf16BE {
		order = binary.BigEndian
	}
	units := utf16.Encode([]rune(text))
	content := make([]byte, 2*len(units))
	for i, unit := range units {
		order.PutUint16(content[2*i:], unit)
	}
	return content
}

// startupFile is what a startup file says.
type startupFile struct {
	path   string
	exists bool
	// text is its content, and as how the file writes it.
	text string
	as   encoding
	// err is why the file cannot be read, nil for a missing one.
	err error
}

// fileOf is what reading the file at path answered.
func fileOf(path string, content []byte, err error) startupFile {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return startupFile{path: path}
	case err != nil:
		return startupFile{path: path, exists: true, err: err}
	}
	text, as, err := decodeText(content)
	return startupFile{path: path, exists: true, text: text, as: as, err: err}
}

// startupFiles are the startup files of a machine, each read once.
type startupFiles struct {
	files core.Files
	// listed names the files of a folder: the disk of the machine of the
	// application, or what the script of another machine found.
	listed func(directory string) []string

	mu    sync.Mutex
	known map[string]startupFile
}

// newStartupFiles are the startup files that files reads and listed lists.
func newStartupFiles(files core.Files, listed func(string) []string) *startupFiles {
	return &startupFiles{files: files, listed: listed, known: map[string]startupFile{}}
}

// read is the file at path, read from the machine unless it is known.
func (s *startupFiles) read(path string) startupFile {
	s.mu.Lock()
	defer s.mu.Unlock()
	file, ok := s.known[path]
	if !ok {
		content, err := s.files.ReadFile(path, maxStartupFile)
		file = fileOf(path, content, err)
		s.known[path] = file
	}
	return file
}

// keep makes file known, so that it is not read from the machine again.
func (s *startupFiles) keep(file startupFile) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.known[file.path] = file
}
