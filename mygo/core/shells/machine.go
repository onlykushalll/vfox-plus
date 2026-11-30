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
	"context"
	"errors"
	"os"
	"runtime"
	"strings"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
)

// Machine is a machine whose shells are found and activated: the one of the
// application (Local), or an environment that the application is connected to
// (Remote). A caller may set Vfox and Distributions before Detect.
type Machine struct {
	// OS is its operating system, as runtime.GOOS names it.
	OS string
	// Environment is the environment variables of its processes.
	Environment map[string]string
	// Runner runs its processes.
	Runner core.ProcessRunner
	// Files are its files.
	Files core.Files
	// Vfox is where vfox is on it, whose folder Activate puts on the PATH of
	// Nushell; empty when it was not found.
	Vfox string
	// Disk lists the files of the machine of the application, which core.Files
	// does not. It is nil for another machine, which a script looks into.
	Disk Disk
	// Windows answers what only Windows knows; nil on other systems.
	Windows Windows
	// Distributions are environments that discovery found (env.Discover). On
	// Windows, Detect lists the distributions of WSL among them, without looking
	// into any.
	Distributions []env.Info
	// LoginShells reports that terminals start the shells of the machine as login
	// shells, which read other startup files: on macOS, in the distributions of
	// WSL, and over SSH.
	LoginShells bool
	// Root reports that the commands of the machine of the application run as
	// root, so that a package manager needs no sudo. Detect asks another machine
	// itself.
	Root bool
}

// Local is the machine of the application, whose processes runner runs, with the
// environment of the application.
func Local(environment map[string]string, runner core.ProcessRunner) Machine {
	return Machine{
		OS: runtime.GOOS, Environment: environment, Runner: runner, Files: core.LocalFiles{}, Disk: localDisk{},
		Windows: systemWindows(), LoginShells: runtime.GOOS == "darwin", Root: os.Geteuid() == 0,
	}
}

// Remote is an environment that the application is connected to, whose
// connection says how to reach it. Finding and activating its shells runs
// commands in it, which does not start it: its runner refuses them when it no
// longer runs (env.ErrNotRunning).
func Remote(info env.Info, connection *env.Connection) Machine {
	return Machine{
		OS: connection.Platform.OS, Environment: connection.Environment, Runner: connection.Runner,
		Files: connection.Files, Vfox: connection.Executable,
		LoginShells: info.Kind == env.KindWSL || info.Kind == env.KindSSH || connection.Platform.OS == "darwin",
	}
}

// Detect finds the shells of the machine, the default one first, says whether
// vfox is activated in each, and offers those that vfox works with and that the
// machine lacks.
//
// It changes nothing, runs no interactive shell and loads no profile, and ends
// within a bounded time: a program that does not answer is left out of what it
// would have said.
func (m Machine) Detect(ctx context.Context) (Detection, error) {
	bounded, cancel := context.WithTimeout(ctx, detectTimeout)
	defer cancel()
	var found []Shell
	var system System
	var err error
	switch {
	case m.OS == "windows":
		if m.Disk == nil {
			return Detection{}, errors.New("the shells of Windows are found on the machine of the application only")
		}
		found, system = m.windowsShells(bounded)
	case m.Disk == nil:
		found, system, err = m.remoteShells(bounded)
	default:
		found, system = m.localShells(bounded)
	}
	// What a caller that gave up gets is not what the machine has.
	if cancelled := ctx.Err(); cancelled != nil {
		return Detection{}, cancelled
	}
	if err != nil {
		return Detection{}, err
	}
	return Detection{Shells: defaultFirst(found), Available: Offers(system, found)}, nil
}

// variable is the environment variable called name, whatever its case on Windows,
// where programs name Path and PATH alike.
func (m Machine) variable(name string) string {
	if value, ok := m.Environment[name]; ok || m.OS != "windows" {
		return value
	}
	for key, value := range m.Environment {
		if strings.EqualFold(key, name) {
			return value
		}
	}
	return ""
}

// absolute reports whether name is a whole path of the machine.
func (m Machine) absolute(name string) bool {
	if m.OS == "windows" {
		return strings.HasPrefix(name, `\\`) || (len(name) > 2 && isLetter(name[0]) && name[1] == ':' && (name[2] == '\\' || name[2] == '/'))
	}
	return strings.HasPrefix(name, "/")
}

// directory is where the programs that Detect and Activate run start: a folder that
// no project is in.
func (m Machine) directory() string {
	if m.OS != "windows" {
		return "/"
	}
	if drive := m.variable("SystemDrive"); drive != "" {
		return drive + `\`
	}
	return `C:\`
}
