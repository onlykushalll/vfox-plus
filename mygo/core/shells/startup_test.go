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

package shells

import (
	"bytes"
	"errors"
	"testing"
)

func TestTheEncodingsOfStartupFiles(t *testing.T) {
	text := "# vfox 配置 😀\r\n"
	utf16le := []byte{0xFF, 0xFE, '#', 0, ' ', 0}
	for _, c := range []struct {
		name    string
		content []byte
		want    string
		as      encoding
		fails   bool
	}{
		{"UTF-8", []byte(text), text, utf8Text, false},
		{"UTF-8 with a mark", append([]byte{0xEF, 0xBB, 0xBF}, text...), text, utf8Text, false},
		{"a code page", []byte{'#', ' ', 0xC5, 0xE4}, "# \xc5\xe4", utf8Text, false},
		{"UTF-16", append([]byte{0xFF, 0xFE}, encodeText(text, utf16LE)...), text, utf16LE, false},
		{"UTF-16 big endian", append([]byte{0xFE, 0xFF}, encodeText(text, utf16BE)...), text, utf16BE, false},
		{"only a mark", []byte{0xFF, 0xFE}, "", utf16LE, false},
		{"half a unit", append(utf16le, 'x'), "", utf16LE, true},
		{"UTF-32", []byte{0xFF, 0xFE, 0, 0, '#', 0, 0, 0}, "", utf8Text, true},
		{"UTF-32 big endian", []byte{0, 0, 0xFE, 0xFF, 0, 0, 0, '#'}, "", utf8Text, true},
		{"binary", []byte{'a', 0, 'b'}, "", utf8Text, true},
	} {
		got, as, err := decodeText(c.content)
		if c.fails != (err != nil) || (c.fails && !errors.Is(err, errNotText)) || got != c.want || (!c.fails && as != c.as) {
			t.Errorf("%s: got %q %v %v", c.name, got, as, err)
		}
	}
	if got := encodeText("a", utf16BE); !bytes.Equal(got, []byte{0, 'a'}) {
		t.Errorf("got %v", got)
	}
}

func TestWhatIsAppended(t *testing.T) {
	for _, c := range []struct{ text, newline, want string }{
		{"", "\n", "# m\nline\n"},
		{"a", "\n", "\n\n# m\nline\n"},
		{"a\n", "\n", "\n# m\nline\n"},
		{"a\n\n", "\n", "# m\nline\n"},
		{"\n", "\n", "# m\nline\n"},
		{"a\r\n", "\r\n", "\r\n# m\r\nline\r\n"},
		{"a\r\n\r\n", "\r\n", "# m\r\nline\r\n"},
	} {
		if got := addition(c.text, c.newline, "# m", "line"); got != c.want {
			t.Errorf("addition(%q) = %q, want %q", c.text, got, c.want)
		}
	}
	windows, unix := Machine{OS: "windows"}, Machine{OS: "linux"}
	for _, c := range []struct {
		machine     Machine
		shell, text string
		want        string
	}{
		{windows, "pwsh", "", "\r\n"},
		{windows, "pwsh", "no newline", "\r\n"},
		{windows, "pwsh", "a\n", "\n"},
		{windows, "bash", "", "\n"},
		{windows, "bash", "a\r\n", "\r\n"},
		{unix, "pwsh", "", "\n"},
		{unix, "zsh", "a\n", "\n"},
	} {
		if got := c.machine.newline(c.shell, c.text); got != c.want {
			t.Errorf("newline(%s %s %q) = %q, want %q", c.machine.OS, c.shell, c.text, got, c.want)
		}
	}
}
