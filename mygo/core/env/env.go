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

// Package env is the places other than the machine of the application that vfox
// runs in: the distributions of the Windows Subsystem for Linux, the development
// containers of Docker and the SSH hosts that the user added (see
// docs/en/dev/environments.md).
//
// Discovering them, and looking into one that runs, changes nothing: only
// Environment.Start, which the user asks for, starts one, or connects to a host.
package env

import (
	"context"
	"errors"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/profile"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
)

// Kind is what an environment is.
type Kind string

// The kinds of environments.
const (
	// KindLocal is the machine of the application.
	KindLocal Kind = "local"
	// KindWSL is a distribution of the Windows Subsystem for Linux.
	KindWSL Kind = "wsl"
	// KindContainer is a development container.
	KindContainer Kind = "container"
	// KindSSH is a machine that the user added, reached over SSH.
	KindSSH Kind = "ssh"
)

// LocalID is the ID of the machine of the application.
const LocalID = settings.LocalEnvironment

// Info is what discovery says about an environment, without looking inside it.
type Info struct {
	// ID names the environment across restarts: LocalID, `wsl:<distribution>`,
	// `container:<hash>`, which a rebuilt container of the same project keeps, or
	// `ssh:<hash>`, which a host keeps while it is edited.
	ID   string
	Kind Kind
	// Name is what people call it: the distribution, the folder of the project
	// of a container, or the name of an SSH host.
	Name string
	// Detail says more about it: the image of a container, or the distribution
	// whose Docker runs it; the destination of an SSH host, with its port.
	Detail string
	// Via is the distribution whose Docker runs a container, empty for the Docker
	// of the machine of the application.
	Via string
	// Running reports whether commands can run in it: of an SSH host, whether the
	// user connected to it.
	Running bool
	// Project is the folder of the project of a development container, on the
	// machine that created it.
	Project string
	// Instance changes when the environment is made again under the same ID: the
	// ID of the container, or the machine that an SSH host names.
	Instance string
}

// Environment is a place that vfox runs in, other than the machine of the
// application.
type Environment interface {
	Info() Info
	// Connect looks inside the environment, without changing it, for what it
	// takes to run vfox there. It fails with ErrNotRunning, without starting
	// anything, when the environment does not run.
	Connect(ctx context.Context) (*Connection, error)
	// Start starts the environment: only on the request of the user.
	Start(ctx context.Context) error
}

// Connection is what it takes to run vfox in an environment.
type Connection struct {
	// Platform is the machine that vfox runs on.
	Platform profile.Platform
	// Runner runs processes in the environment.
	Runner core.ProcessRunner
	// Files are the files of the environment.
	Files core.Files
	// Environment is the environment variables of its processes.
	Environment map[string]string
	// Executable is where vfox is, empty when none was found.
	Executable string
	// Directory is where work starts in the environment: the folder of the project
	// of a container that has it mounted, or the home directory.
	Directory string
	// Workspace is the folder of the project of a container that has it mounted,
	// empty otherwise.
	Workspace string
	// TargetPath is the path in the environment of a path of the machine of the
	// application, when it is visible there; nil translates nothing.
	TargetPath func(ctx context.Context, path string) (string, bool)
	// Foreign reports whether a path of the environment is of another machine,
	// such as one of a drive of Windows that a distribution of WSL mounts; nil
	// stands for none.
	Foreign func(path string) bool
}

// Keep marks an environment that the user started in the application, so that
// the commands that follow start it again after it stopped on its own, as a
// distribution of WSL does when nothing runs in it, and that an SSH host stays
// connected. It calls the Keep method of an environment that has one, and does
// nothing for one that stays running.
func Keep(e Environment) {
	if kept, ok := e.(interface{ Keep() }); ok {
		kept.Keep()
	}
}

// Take has next, an environment of the same machine as previous, such as an SSH
// host that was renamed, take over what previous holds, such as its connection.
// It calls the Take method of an environment that has one.
func Take(next, previous Environment) {
	if taker, ok := next.(interface{ Take(Environment) }); ok {
		taker.Take(previous)
	}
}

// Release ends what the application holds of an environment, such as the
// connection that the commands of an SSH host share, as it quits. It calls the
// Release method of an environment that has one.
func Release(e Environment) {
	if released, ok := e.(interface{ Release() }); ok {
		released.Release()
	}
}

// Forget marks an environment that the application forgot, such as an SSH host
// that the user removed or changed, so that nothing reaches it any more: it and
// its connections fail with ErrForgotten. It calls the Forget method of an
// environment that has one, and does nothing for one that discovery finds.
func Forget(e Environment) {
	if forgotten, ok := e.(interface{ Forget() }); ok {
		forgotten.Forget()
	}
}

// ErrNotRunning reports that an environment does not run, which only Start
// changes.
var ErrNotRunning = errors.New("the environment is not running")

// ErrForgotten reports that an environment was removed or changed (see Forget).
var ErrForgotten = errors.New("the environment was removed or changed in the settings")

// UnreachableError reports that the program that reaches into an environment,
// such as wsl.exe or docker, failed before it ran anything there. An SSHError is
// one too.
type UnreachableError struct {
	// Message is what the program said.
	Message string
}

func (e *UnreachableError) Error() string { return e.Message }

// Host is the machine of the application, from which the others are reached.
type Host struct {
	// Runner spawns the programs of the machine of the application.
	Runner core.ProcessRunner
	// SSHAuth answers password, passphrase and keyboard-interactive prompts
	// from OpenSSH. The answers are used only for that authentication attempt.
	SSHAuth *SSHAuthPrompts
	// Environment is the environment of the application.
	Environment map[string]string
	// OS is the operating system of the machine, as runtime.GOOS names it.
	OS string
	// Registered reports whether Windows has a distribution of WSL registered;
	// nil asks the registry of Windows (see wslRegistered).
	Registered func() bool
	// Exists reports whether a file of the machine is there, such as the ssh of
	// Windows; nil looks at the file system.
	Exists func(path string) bool
}

// The longest that discovery and a look into a non-SSH environment may take: an
// engine that does not answer must not keep the application waiting for ever.
const (
	discoveryTimeout = 30 * time.Second
	connectTimeout   = 30 * time.Second
)

// Discover lists the environments that the machine of the application reaches,
// without starting or changing any: the distributions of WSL on Windows, and the
// development containers of Docker, those of the machine first and then those of
// the running distributions, each container once. The errors are why some could
// not be listed; the others are all the same.
func Discover(ctx context.Context, host Host) ([]Environment, []error) {
	ctx, cancel := context.WithTimeout(ctx, discoveryTimeout)
	defer cancel()
	var found []Environment
	var failures []error
	var distributions []*distribution
	if host.OS == "windows" {
		listed, err := discoverWSL(ctx, host)
		if err != nil {
			failures = append(failures, err)
		}
		distributions = listed
		for _, d := range distributions {
			found = append(found, d)
		}
	}
	seen := map[string]bool{}
	add := func(engine dockerEngine) {
		containers, err := discoverContainers(ctx, engine)
		if err != nil {
			failures = append(failures, err)
		}
		for _, c := range containers {
			if !seen[c.id] {
				seen[c.id] = true
				found = append(found, c)
			}
		}
	}
	add(dockerEngine{runner: host.Runner, environment: host.Environment, directory: hostDirectory(host.OS, host.Environment), os: host.OS})
	for _, d := range distributions {
		if !d.info.Running {
			continue
		}
		connection, err := d.Connect(ctx)
		if err != nil {
			if !errors.Is(err, ErrNotRunning) {
				failures = append(failures, err)
			}
			continue
		}
		add(dockerEngine{
			runner: connection.Runner, environment: connection.Environment, directory: "/",
			os: connection.Platform.OS, via: d.info.Name, translate: connection.TargetPath,
		})
	}
	return found, failures
}

// hostDirectory is where the programs of the machine of the application run: a
// directory that no project is in.
func hostDirectory(goos string, environment map[string]string) string {
	if goos != "windows" {
		return "/"
	}
	if drive := core.Variable(goos, environment, "SystemDrive"); drive != "" {
		return drive + `\`
	}
	return `C:\`
}
