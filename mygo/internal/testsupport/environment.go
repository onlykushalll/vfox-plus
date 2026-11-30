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

package testsupport

import (
	"context"
	"maps"
	"slices"
	"sync"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/profile"
)

// FakeEnvironment is an environment of tests, such as a container, whose vfox a
// FakeProcessRunner plays. Its files are those of the machine of the test.
type FakeEnvironment struct {
	mu   sync.Mutex
	info env.Info
	// runner runs the processes of the environment.
	runner      *FakeProcessRunner
	environment map[string]string
	executable  string
	targetPath  func(string) (string, bool)
	files       core.Files
	// workspace is the folder of the project that a connection says it has.
	workspace   string
	failure     error
	connections int
	starts      int
	forgotten   bool
}

// NewFakeEnvironment creates an environment with info, whose processes runner
// runs, with vfox at /usr/local/bin/vfox and the home directory home.
func NewFakeEnvironment(info env.Info, runner *FakeProcessRunner, home string) *FakeEnvironment {
	return &FakeEnvironment{
		info: info, runner: runner, executable: "/usr/local/bin/vfox",
		environment: map[string]string{"HOME": home, "SHELL": "/usr/bin/zsh", "INSIDE": info.ID},
	}
}

// Info implements env.Environment.
func (f *FakeEnvironment) Info() env.Info {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.info
}

// Change changes what the environment says about itself.
func (f *FakeEnvironment) Change(change func(*env.Info)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	change(&f.info)
}

// SetExecutable changes where Connect finds vfox; empty finds none.
func (f *FakeEnvironment) SetExecutable(path string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.executable = path
}

// SetTargetPath makes the connections translate the paths of the machine of the
// test into those of the environment with translate.
func (f *FakeEnvironment) SetTargetPath(translate func(string) (string, bool)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.targetPath = translate
}

// SetFiles makes the connections reach the files of the environment with files,
// instead of those of the machine of the test.
func (f *FakeEnvironment) SetFiles(files core.Files) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.files = files
}

// SetWorkspace makes the connections say that the environment has the folder of
// a project mounted at path, as a development container does.
func (f *FakeEnvironment) SetWorkspace(path string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.workspace = path
}

// SetFailure makes Connect and Start fail with err.
func (f *FakeEnvironment) SetFailure(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.failure = err
}

// Keep makes an SSH host stay connected (see env.Keep).
func (f *FakeEnvironment) Keep() {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.info.Kind == env.KindSSH {
		f.info.Running = true
	}
}

// Forget marks the environment as one that was removed or changed (see
// env.Forget).
func (f *FakeEnvironment) Forget() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.forgotten, f.info.Running = true, false
}

// Forgotten reports whether Forget was called.
func (f *FakeEnvironment) Forgotten() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.forgotten
}

// Connect implements env.Environment.
func (f *FakeEnvironment) Connect(context.Context) (*env.Connection, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.connections++
	switch {
	case f.forgotten:
		return nil, env.ErrForgotten
	// An SSH host that the user has not connected to is not reached, so that it
	// fails only once it is.
	case f.info.Kind == env.KindSSH && !f.info.Running:
		return nil, env.ErrNotRunning
	case f.failure != nil:
		return nil, f.failure
	case !f.info.Running:
		return nil, env.ErrNotRunning
	}
	connection := &env.Connection{
		Platform: profile.Platform{OS: "linux", Arch: "arm64"}, Runner: f.runner, Files: core.LocalFiles{},
		Environment: maps.Clone(f.environment), Executable: f.executable, Directory: f.environment["HOME"],
	}
	if f.files != nil {
		connection.Files = f.files
	}
	if f.workspace != "" {
		connection.Directory, connection.Workspace = f.workspace, f.workspace
	}
	if translate := f.targetPath; translate != nil {
		connection.TargetPath = func(_ context.Context, path string) (string, bool) { return translate(path) }
	}
	return connection, nil
}

// Start implements env.Environment.
func (f *FakeEnvironment) Start(context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.starts++
	if f.forgotten {
		return env.ErrForgotten
	}
	if f.failure != nil {
		return f.failure
	}
	f.info.Running = true
	return nil
}

// Connections is how many times Connect was called.
func (f *FakeEnvironment) Connections() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.connections
}

// Starts is how many times Start was called.
func (f *FakeEnvironment) Starts() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.starts
}

// Discover returns a discovery that lists environments.
func Discover(environments ...env.Environment) func(context.Context) ([]env.Environment, []error) {
	return func(context.Context) ([]env.Environment, []error) {
		return slices.Clone(environments), nil
	}
}
