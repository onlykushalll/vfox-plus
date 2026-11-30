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

// The hosts that the configuration of ssh names, which are suggested for the
// destination of an SSH host.

package env

import (
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/version-fox/vfox-plus/mygo/core/settings"
)

// The most that SSHConfigAliases reads: the size of a file, the files that are
// included in one another, the files in all, and the names that it returns.
const (
	maxSSHConfig        = 1 << 20
	maxSSHConfigDepth   = 16
	maxSSHConfigFiles   = 64
	maxSSHConfigAliases = 500
)

// SSHConfigAliases are the names of the hosts that the configuration of ssh of
// the user of the machine of environment names, in ~/.ssh/config (on Windows,
// that of USERPROFILE) and the files that it includes, in their order. A pattern,
// with `*` or `?`, a negation and a name that cannot be a destination are left
// out. The configuration of the system is not read.
func SSHConfigAliases(goos string, environment map[string]string) []string {
	home := environment["HOME"]
	if goos == "windows" && environment["USERPROFILE"] != "" {
		home = environment["USERPROFILE"]
	}
	if home == "" {
		return nil
	}
	reader := sshConfigReader{home: home, directory: filepath.Join(home, ".ssh")}
	reader.read(filepath.Join(reader.directory, "config"), 0)
	return reader.aliases
}

// sshConfigReader reads the files of a configuration of ssh.
type sshConfigReader struct {
	home, directory string
	files           int
	aliases         []string
}

// read adds the names of the hosts of the file, and of what it includes.
func (r *sshConfigReader) read(path string, depth int) {
	if depth > maxSSHConfigDepth || r.files >= maxSSHConfigFiles {
		return
	}
	file, err := os.Open(path) //nolint:gosec // The configuration of ssh of the user.
	if err != nil {
		return
	}
	defer file.Close() //nolint:errcheck // Only read.
	if info, err := file.Stat(); err != nil || !info.Mode().IsRegular() {
		return
	}
	r.files++
	content, err := io.ReadAll(io.LimitReader(file, maxSSHConfig))
	if err != nil {
		return
	}
	for line := range strings.SplitSeq(strings.TrimPrefix(string(content), "\uFEFF"), "\n") {
		keyword, arguments := sshConfigLine(line)
		switch keyword {
		case "host":
			for _, name := range arguments {
				r.add(name)
			}
		case "include":
			for _, pattern := range arguments {
				for _, included := range r.expand(pattern) {
					r.read(included, depth+1)
				}
			}
		}
	}
}

// add adds the name of a Host line, unless it is a pattern or no destination.
func (r *sshConfigReader) add(name string) {
	if len(r.aliases) < maxSSHConfigAliases && !strings.ContainsAny(name, "*?@") && !strings.HasPrefix(name, "!") &&
		settings.ValidDestination(name) && !slices.Contains(r.aliases, name) {
		r.aliases = append(r.aliases, name)
	}
}

// expand are the files that a pattern of an Include line names: relative ones are
// in ~/.ssh, and `~` is the home. A pattern with what ssh replaces in it, such as
// `%h` or `${VARIABLE}`, is left out.
func (r *sshConfigReader) expand(pattern string) []string {
	if strings.ContainsAny(pattern, "%$") {
		return nil
	}
	switch {
	case pattern == "~" || strings.HasPrefix(pattern, "~/"):
		pattern = filepath.Join(r.home, strings.TrimPrefix(pattern, "~"))
	case strings.HasPrefix(pattern, "~"):
		return nil
	case !filepath.IsAbs(pattern) && !strings.HasPrefix(pattern, "/"):
		pattern = filepath.Join(r.directory, pattern)
	}
	// The names are in the order that ssh reads them, which is sorted.
	found, err := filepath.Glob(filepath.FromSlash(pattern))
	if err != nil {
		return nil
	}
	return found
}

// sshConfigLine is the keyword of a line of a configuration of ssh, in lower
// case, and its arguments: a keyword is followed by blanks or `=`, arguments may
// be in double quotes, and `#` starts a comment.
func sshConfigLine(line string) (string, []string) {
	line = strings.TrimSpace(strings.TrimRight(line, "\r"))
	if line == "" || strings.HasPrefix(line, "#") {
		return "", nil
	}
	end := strings.IndexAny(line, " \t=")
	if end < 0 {
		return strings.ToLower(line), nil
	}
	keyword := strings.ToLower(line[:end])
	rest := strings.TrimLeft(line[end:], " \t")
	rest = strings.TrimLeft(strings.TrimPrefix(rest, "="), " \t")
	var arguments []string
	for rest != "" {
		if rest[0] == '#' {
			break
		}
		var argument string
		if rest[0] == '"' {
			closing := strings.IndexByte(rest[1:], '"')
			if closing < 0 {
				break
			}
			argument, rest = rest[1:closing+1], rest[closing+2:]
		} else {
			end := strings.IndexAny(rest, " \t")
			if end < 0 {
				end = len(rest)
			}
			argument, rest = rest[:end], rest[end:]
		}
		if argument != "" {
			arguments = append(arguments, argument)
		}
		rest = strings.TrimLeft(rest, " \t")
	}
	return keyword, arguments
}
