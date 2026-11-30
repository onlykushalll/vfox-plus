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

// Looking at the places of the queries on the machine of the application.

package installs

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/version-fox/vfox-plus/mygo/core/profile"
)

// dpkgStatus is the database of the packages that dpkg installed, which apt
// uses.
const dpkgStatus = "/var/lib/dpkg/status"

// Local looks at the places of the queries on the machine of the application,
// whose operating system m names.
type Local struct {
	Machine Machine
	// Root, when set, is a folder that holds the files of the machine: every place
	// is looked for below it, from `/` or a drive of Windows on, and reported
	// without it. Tests and the end-to-end build set it, so that they find nothing
	// of the machine that runs them.
	Root string
}

// Find looks at the places of queries.
func (l Local) Find(queries []Query) Found {
	found := Found{Packages: map[string]string{}}
	for i, query := range queries {
		count := 0
		for _, match := range l.glob(query.Pattern) {
			if count == MaxHits {
				break
			}
			if hit, ok := l.look(i, query, match); ok {
				found.Hits = append(found.Hits, hit)
				count++
			}
		}
	}
	if wanted := Packages(queries); len(wanted) > 0 && l.Machine.OS == "linux" {
		if file, err := os.Open(l.file(dpkgStatus)); err == nil { //nolint:gosec // The database of dpkg.
			found.Packages = ReadPackages(file, wanted)
			_ = file.Close()
		}
	}
	return found
}

// file is the file of the application for path, a path of the machine with `/`
// between its parts.
func (l Local) file(path string) string {
	if l.Root == "" {
		return l.Machine.native(path)
	}
	// The folder of Root is one of the application, whatever the machine.
	if _, rest, ok := strings.Cut(path, ":"); ok && l.Machine.OS == "windows" {
		path = rest
	}
	return filepath.FromSlash(trimSlash(filepath.ToSlash(l.Root)) + path)
}

// resolve is the path of the machine that path, with its links followed, leads
// to, and false where it cannot be told, such as one that leads out of Root.
func (l Local) resolve(path string) (string, bool) {
	file, err := filepath.EvalSymlinks(l.file(path))
	if err != nil {
		return "", false
	}
	if l.Root == "" {
		return l.Machine.slashed(file), true
	}
	root, err := filepath.EvalSymlinks(l.Root)
	if err != nil {
		return "", false
	}
	rest, ok := strings.CutPrefix(filepath.ToSlash(file), trimSlash(filepath.ToSlash(root))+"/")
	if !ok {
		return "", false
	}
	if drive, _, ok := strings.Cut(path, ":"); ok && l.Machine.OS == "windows" {
		return drive + ":/" + rest, true
	}
	return "/" + rest, true
}

// look reads the install of the query in match, if it holds one.
func (l Local) look(index int, query Query, match string) (Hit, bool) {
	for _, relative := range query.Homes {
		home := match
		if relative != "." {
			home = match + "/" + relative
		}
		if !l.isDir(home) || !slices.ContainsFunc(query.Programs, func(program string) bool { return l.isProgram(home + "/" + program) }) {
			continue
		}
		hit := Hit{Query: index, Match: match, Home: home, Resolved: home}
		if resolved, ok := l.resolve(home); ok {
			hit.Resolved = resolved
		}
		switch query.Rule.Version.From {
		case profile.VersionInFile:
			for _, file := range l.glob(home + "/" + query.Rule.Version.File) {
				if content, err := readStart(l.file(file), MaxContent); err == nil {
					hit.Content = content
				}
			}
		case profile.VersionInFileNames:
			for _, file := range l.glob(home + "/" + query.Rule.Version.File) {
				if len(hit.Names) < MaxNames {
					hit.Names = append(hit.Names, file[strings.LastIndex(file, "/")+1:])
				}
			}
		}
		return hit, true
	}
	return Hit{}, false
}

// glob is the files and folders that pattern, with `/` between its parts, names:
// a part may hold `*`, which stands for any characters of one name.
func (l Local) glob(pattern string) []string {
	parts := strings.Split(pattern, "/")
	// The first part is the root, empty on Unix, and a drive or the server of a
	// share on Windows.
	paths := []string{parts[0]}
	rest := parts[1:]
	if strings.HasPrefix(pattern, "//") && len(parts) > 3 {
		paths, rest = []string{strings.Join(parts[:4], "/")}, parts[4:]
	}
	for _, part := range rest {
		var next []string
		for _, path := range paths {
			if !strings.Contains(part, "*") {
				next = append(next, path+"/"+part)
				continue
			}
			entries, err := os.ReadDir(l.file(path + "/"))
			if err != nil {
				continue
			}
			for _, entry := range entries {
				if matches(l.Machine.OS, part, entry.Name()) {
					next = append(next, path+"/"+entry.Name())
				}
			}
		}
		if len(next) > MaxHits*4 {
			next = next[:MaxHits*4]
		}
		paths = next
	}
	return slices.DeleteFunc(paths, func(path string) bool {
		_, err := os.Stat(l.file(path))
		return err != nil
	})
}

// matches reports whether name matches a part of a pattern, in which `*` stands
// for any characters. Windows takes names whatever their case. A name that
// starts with a dot matches only a part that does, as shells have it.
func matches(goos, part, name string) bool {
	if goos == "windows" {
		part, name = strings.ToLower(part), strings.ToLower(name)
	}
	if strings.HasPrefix(name, ".") && !strings.HasPrefix(part, ".") {
		return false
	}
	pieces := strings.Split(part, "*")
	if !strings.HasPrefix(name, pieces[0]) {
		return false
	}
	name = name[len(pieces[0]):]
	for i := 1; i < len(pieces); i++ {
		if i == len(pieces)-1 {
			return strings.HasSuffix(name, pieces[i])
		}
		at := strings.Index(name, pieces[i])
		if at < 0 {
			return false
		}
		name = name[at+len(pieces[i]):]
	}
	return name == ""
}

func (l Local) isDir(path string) bool {
	info, err := os.Stat(l.file(path + "/"))
	return err == nil && info.IsDir()
}

// isProgram reports whether path is a file that may be a program: executable
// where the machine says so. A host of Windows keeps no bit that says it,
// whatever machine the files are those of, such as a fake one of a test.
func (l Local) isProgram(path string) bool {
	info, err := os.Stat(l.file(path))
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	return l.Machine.OS == "windows" || runtime.GOOS == "windows" || info.Mode().Perm()&0o111 != 0
}

// readStart reads at most limit bytes of the start of the file at path.
func readStart(path string, limit int64) ([]byte, error) {
	file, err := os.Open(path) //nolint:gosec // A file of an install that a profile names.
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	if info, err := file.Stat(); err != nil || !info.Mode().IsRegular() {
		return nil, os.ErrNotExist
	}
	return io.ReadAll(io.LimitReader(file, limit))
}

// ReadPackages reads the versions of the installed packages of wanted from the
// database of dpkg.
func ReadPackages(status io.Reader, wanted []string) map[string]string {
	versions := map[string]string{}
	var name, version string
	installed := false
	end := func() {
		if installed && version != "" && slices.Contains(wanted, name) {
			versions[name] = version
		}
		name, version, installed = "", "", false
	}
	scanner := bufio.NewScanner(status)
	scanner.Buffer(make([]byte, 64<<10), 4<<20)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			end()
			continue
		}
		if value, ok := strings.CutPrefix(line, "Package: "); ok {
			name = value
		} else if value, ok := strings.CutPrefix(line, "Version: "); ok {
			version = value
		} else if value, ok := strings.CutPrefix(line, "Status: "); ok {
			installed = strings.HasSuffix(value, " installed")
		}
	}
	end()
	return versions
}
