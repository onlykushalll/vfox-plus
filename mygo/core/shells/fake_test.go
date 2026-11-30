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

// A machine of a test: its files and its disk in memory, its programs, and, for
// Windows, its registry.

package shells_test

import (
	"context"
	"encoding/base64"
	"errors"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/shells"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
)

// fakeDisk are the files of a machine of a test, and its disk.
type fakeDisk struct {
	windows bool
	mu      sync.Mutex
	// files are by their key (see key).
	files map[string]*fakeFile
}

type fakeFile struct {
	path, content string
	// link is where a symbolic link leads.
	link       string
	plain      bool
	unreadable bool
}

func newDisk(windows bool, files map[string]string) *fakeDisk {
	disk := &fakeDisk{windows: windows, files: map[string]*fakeFile{}}
	for name, content := range files {
		disk.set(name, content)
	}
	return disk
}

// Join implements core.Files.
func (d *fakeDisk) Join(elements ...string) string {
	if !d.windows {
		return path.Join(elements...)
	}
	return cleanWindows(strings.Join(slices.DeleteFunc(slices.Clone(elements), func(e string) bool { return e == "" }), `\`))
}

func cleanWindows(name string) string {
	name = strings.ReplaceAll(name, "/", `\`)
	for strings.Contains(name, `\\`) {
		name = strings.ReplaceAll(name, `\\`, `\`)
	}
	if len(name) > 3 {
		name = strings.TrimSuffix(name, `\`)
	}
	return name
}

// key is what a path is known by: Windows tells no case apart.
func (d *fakeDisk) key(name string) string {
	if d.windows {
		return strings.ToLower(cleanWindows(name))
	}
	return path.Clean(name)
}

func (d *fakeDisk) set(name, content string) *fakeFile {
	d.mu.Lock()
	defer d.mu.Unlock()
	file := &fakeFile{path: name, content: content}
	d.files[d.key(name)] = file
	return file
}

func (d *fakeDisk) remove(name string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.files, d.key(name))
}

// find is the file at name, following links.
func (d *fakeDisk) find(name string) (*fakeFile, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	file, ok := d.files[d.key(name)]
	for i := 0; ok && file.link != "" && i < 10; i++ {
		file, ok = d.files[d.key(file.link)]
	}
	return file, ok
}

func (d *fakeDisk) content(name string) string {
	file, ok := d.find(name)
	if !ok {
		return "(missing)"
	}
	return file.content
}

func (d *fakeDisk) separator() string {
	if d.windows {
		return `\`
	}
	return "/"
}

// IsDir implements core.Files.
func (d *fakeDisk) IsDir(name string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	prefix := strings.TrimSuffix(d.key(name), d.separator()) + d.separator()
	for key := range d.files {
		if strings.HasPrefix(key, prefix) {
			return true
		}
	}
	return false
}

// ReadFile implements core.Files.
func (d *fakeDisk) ReadFile(name string, limit int64) ([]byte, error) {
	file, ok := d.find(name)
	switch {
	case !ok:
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	case file.unreadable:
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrPermission}
	case int64(len(file.content)) > limit:
		return nil, &fs.PathError{Op: "read", Path: name, Err: core.ErrTooLarge}
	}
	return []byte(file.content), nil
}

// Tree implements core.Files.
func (d *fakeDisk) Tree(string, ...string) (fs.FS, error) { return nil, errors.New("no trees") }

// TemporaryCopy implements core.Files.
func (d *fakeDisk) TemporaryCopy(string, string, []byte) (string, func(), error) {
	return "", nil, errors.New("no copies")
}

// Append implements core.Files.
func (d *fakeDisk) Append(name string, content []byte) error {
	file, ok := d.find(name)
	if !ok {
		file = d.set(name, "")
	}
	if file.unreadable {
		return &fs.PathError{Op: "open", Path: name, Err: fs.ErrPermission}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	file.content += string(content)
	return nil
}

// File implements shells.Disk.
func (d *fakeDisk) File(name string) bool {
	_, ok := d.find(name)
	return ok
}

// Executable implements shells.Disk.
func (d *fakeDisk) Executable(name string) bool {
	file, ok := d.find(name)
	return ok && !file.plain
}

// Resolve implements shells.Disk.
func (d *fakeDisk) Resolve(name string) string {
	if file, ok := d.find(name); ok {
		return file.path
	}
	return name
}

// List implements shells.Disk.
func (d *fakeDisk) List(directory string) []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	prefix := strings.TrimSuffix(d.key(directory), d.separator()) + d.separator()
	var names []string
	for key, file := range d.files {
		if rest, found := strings.CutPrefix(key, prefix); found {
			// The name as the file was made, of the first folder below.
			name := file.path[len(file.path)-len(rest):]
			name, _, _ = strings.Cut(name, d.separator())
			if !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}
	slices.Sort(names)
	return names
}

// reply is what a program of a test does.
type reply struct {
	stdout, stderr string
	code           int
	// hang keeps it running until it is ended.
	hang bool
	err  error
}

// fakeRunner runs the programs of a machine of a test.
type fakeRunner struct {
	windows bool
	mu      sync.Mutex
	calls   []testsupport.ProcessCall
	// programs answer by the path of the program.
	programs map[string]func(args []string, options core.ProcessOptions) reply
	hung     []*testsupport.FakeRunningProcess
}

func newRunner(windows bool) *fakeRunner {
	return &fakeRunner{windows: windows, programs: map[string]func([]string, core.ProcessOptions) reply{}}
}

func (r *fakeRunner) key(program string) string {
	if r.windows {
		return strings.ToLower(program)
	}
	return program
}

// on makes the program at path answer with handler.
func (r *fakeRunner) on(program string, handler func(args []string, options core.ProcessOptions) reply) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.programs[r.key(program)] = handler
}

// says makes the program at path print stdout.
func (r *fakeRunner) says(program, stdout string) {
	r.on(program, func([]string, core.ProcessOptions) reply { return reply{stdout: stdout} })
}

// Run implements core.ProcessRunner.
func (r *fakeRunner) Run(string, []string, core.ProcessOptions) (core.ProcessOutput, error) {
	return core.ProcessOutput{}, errors.New("finding shells starts programs, which it can end")
}

// Start implements core.ProcessRunner.
func (r *fakeRunner) Start(executable string, args []string, options core.ProcessOptions, listener core.ProcessListener) (core.RunningProcess, error) {
	r.mu.Lock()
	r.calls = append(r.calls, testsupport.ProcessCall{
		Executable: executable, Arguments: slices.Clone(args), WorkingDirectory: options.WorkingDirectory, Environment: options.Environment,
	})
	handler := r.programs[r.key(executable)]
	r.mu.Unlock()
	if handler == nil {
		return nil, &core.ProcessStartError{Executable: executable, Err: errors.New("not found")}
	}
	answer := handler(args, options)
	if answer.err != nil {
		return nil, answer.err
	}
	process := testsupport.NewFakeRunningProcess()
	process.WriteStdout(answer.stdout)
	process.WriteStderr(answer.stderr)
	if !answer.hang {
		process.Exit(answer.code)
	} else {
		r.mu.Lock()
		r.hung = append(r.hung, process)
		r.mu.Unlock()
	}
	process.Attach(listener)
	return process, nil
}

// ran are the calls of the program at path.
func (r *fakeRunner) ran(program string) []testsupport.ProcessCall {
	r.mu.Lock()
	defer r.mu.Unlock()
	var calls []testsupport.ProcessCall
	for _, call := range r.calls {
		if r.key(call.Executable) == r.key(program) {
			calls = append(calls, call)
		}
	}
	return calls
}

// fakeWindows is the registry and the folder of documents of a Windows of a test.
type fakeWindows struct {
	values    map[string]string
	documents string
}

func registryKey(hive shells.Hive, path, name string) string {
	return strconv.Itoa(int(hive)) + "|" + strings.ToLower(path) + "|" + strings.ToLower(name)
}

// RegistryString implements shells.Windows.
func (w fakeWindows) RegistryString(hive shells.Hive, path, name string) (string, bool) {
	value, ok := w.values[registryKey(hive, path, name)]
	return value, ok
}

// DocumentsFolder implements shells.Windows.
func (w fakeWindows) DocumentsFolder() (string, bool) { return w.documents, w.documents != "" }

// powerShellSays is the answer of a PowerShell to the question of finding shells.
func powerShellSays(values ...string) string {
	var said strings.Builder
	said.WriteString("a banner that is no answer\r\n")
	for i := 0; i+1 < len(values); i += 2 {
		said.WriteString("vfox-plus " + values[i] + " " + base64.StdEncoding.EncodeToString([]byte(values[i+1])) + "\r\n")
	}
	return said.String()
}

// detect finds the shells of a machine.
func detect(t *testing.T, machine shells.Machine) []shells.Shell {
	t.Helper()
	return detection(t, machine).Shells
}

// detection finds the shells of a machine and those that it lacks.
func detection(t *testing.T, machine shells.Machine) shells.Detection {
	t.Helper()
	found, err := machine.Detect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// offered are the IDs of the offers, in their order.
func offered(offers []shells.Offer) []shells.OfferID {
	var result []shells.OfferID
	for _, offer := range offers {
		result = append(result, offer.ID)
	}
	return result
}

// ids are the IDs of shells, in their order.
func ids(found []shells.Shell) []string {
	var result []string
	for _, shell := range found {
		result = append(result, shell.ID)
	}
	return result
}

// shellOf is the shell with an ID.
func shellOf(t *testing.T, found []shells.Shell, id string) shells.Shell {
	t.Helper()
	i := slices.IndexFunc(found, func(s shells.Shell) bool { return s.ID == id })
	if i < 0 {
		t.Fatalf("no shell %q among %q", id, ids(found))
	}
	return found[i]
}

// notes are the kinds of the notes of a shell.
func notes(shell shells.Shell) []shells.NoteKind {
	var kinds []shells.NoteKind
	for _, note := range shell.Notes {
		kinds = append(kinds, note.Kind)
	}
	return kinds
}
