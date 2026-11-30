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

// Looking into an environment, which changes nothing in it.

package env

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/profile"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
)

// probeScript prints, each ended by a zero byte, the system, the machine, the
// line of the user in the password database, and the environment: that of a
// process where /proc has it, and else, as on macOS, the variables that awk sees,
// which the shell prints with their values.
const probeScript = `printf '%s\0%s\0' "$(uname -s)" "$(uname -m)"; u=$(id -u); ` +
	`p=$(getent passwd "$u" 2>/dev/null || awk -F: -v u="$u" '$3 == u' /etc/passwd 2>/dev/null); ` +
	`printf '%s\0' "$p"; if [ -r ` + procEnvironment + ` ]; then exec cat ` + procEnvironment + `; fi; ` +
	`set -f; for vfox_plus_name in $(awk 'BEGIN { for (name in ENVIRON) print name }'); do ` +
	`case $vfox_plus_name in *[!A-Za-z0-9_]*|[0-9]*) continue ;; esac; ` +
	`eval "vfox_plus_value=\${$vfox_plus_name}"; printf '%s=%s\0' "$vfox_plus_name" "$vfox_plus_value"; done`

// procEnvironment is the environment of a process on Linux.
const procEnvironment = "/proc/self/environ"

// locateScript prints the first of its arguments that is an executable file.
const locateScript = `for c in "$@"; do if [ -f "$c" ] && [ -x "$c" ]; then printf '%s\n' "$c"; exit 0; fi; done; exit 3`

// shellVariables are set by the shells of the probe itself, not by the
// environment.
var shellVariables = []string{"PWD", "OLDPWD", "SHLVL", "_"}

// look is what a probe found in an environment.
type look struct {
	platform profile.Platform
	// native is the environment that a process gets there.
	native map[string]string
	// home and shell are those of the user, from the password database.
	home, shell string
}

// probe looks at what runner reaches.
func probe(ctx context.Context, runner *remoteRunner) (look, error) {
	output, err := runner.runContext(ctx, "sh", []string{"-c", probeScript}, core.ProcessOptions{})
	if err != nil {
		return look{}, err
	}
	if output.ExitCode != 0 {
		return look{}, scriptError("looking into the environment", output)
	}
	return parseProbe(output.Stdout)
}

// parseProbe reads what probeScript printed.
func parseProbe(output string) (look, error) {
	records := strings.Split(output, "\x00")
	if len(records) < 3 {
		return look{}, errors.New("looking into the environment: unexpected output")
	}
	platform, err := platformOf(records[0], records[1])
	if err != nil {
		return look{}, err
	}
	found := look{platform: platform, native: map[string]string{}}
	// name:password:uid:gid:gecos:home:shell, of the first line.
	entry, _, _ := strings.Cut(records[2], "\n")
	if fields := strings.Split(entry, ":"); len(fields) >= 7 {
		found.home, found.shell = fields[5], fields[6]
	}
	for _, record := range records[3:] {
		if name, value, ok := strings.Cut(record, "="); ok && name != "" {
			found.native[name] = value
		}
	}
	for _, name := range shellVariables {
		delete(found.native, name)
	}
	return found, nil
}

// unknownSystemError reports a system that vfox-plus does not know.
type unknownSystemError struct{ system string }

func (e *unknownSystemError) Error() string {
	return fmt.Sprintf("vfox-plus does not know the system %q", e.system)
}

// platformOf is the platform that `uname -s` and `uname -m` name.
func platformOf(system, machine string) (profile.Platform, error) {
	os := strings.ToLower(strings.TrimSpace(system))
	switch os {
	case "linux", "darwin", "freebsd":
	default:
		return profile.Platform{}, &unknownSystemError{system}
	}
	arch := strings.TrimSpace(machine)
	switch arch {
	case "x86_64", "amd64":
		arch = "amd64"
	case "aarch64", "arm64":
		arch = "arm64"
	case "armv6l", "armv7l", "armv8l", "arm":
		arch = "arm"
	case "i386", "i486", "i586", "i686":
		arch = "386"
	case "loongarch64":
		arch = "loong64"
	}
	return profile.Platform{OS: os, Arch: arch}, nil
}

// connection is the Connection of a probed environment: with the variables of
// add on top of those it has, and vfox found among the places that its PATH and
// the usual places name, besides those that skip reports.
func connection(ctx context.Context, runner *remoteRunner, found look, add map[string]*string, skip func(string) bool) (*Connection, error) {
	runner.native = found.native
	environment := maps.Clone(found.native)
	if environment["HOME"] == "" && found.home != "" {
		environment["HOME"] = found.home
	}
	if environment["SHELL"] == "" && found.shell != "" {
		environment["SHELL"] = found.shell
	}
	for name, value := range add {
		if value == nil {
			delete(environment, name)
		} else {
			environment[name] = *value
		}
	}
	executable, err := locate(ctx, runner, found.platform.OS, environment, skip)
	if err != nil {
		return nil, err
	}
	return &Connection{
		Platform: found.platform, Runner: runner, Files: remoteFiles{runner}, Environment: environment,
		Executable: executable, Directory: environment["HOME"],
	}, nil
}

// locate finds vfox in the environment, and returns empty when it is not there.
func locate(ctx context.Context, runner *remoteRunner, goos string, environment map[string]string, skip func(string) bool) (string, error) {
	var candidates []string
	for _, candidate := range vfox.NewVfoxLocatorFor(goos, environment, func(string) bool { return false }).Candidates() {
		if (skip == nil || !skip(candidate)) && strings.HasPrefix(candidate, "/") {
			candidates = append(candidates, candidate)
		}
	}
	// The paths are absolute: the variables of the environment, such as a PATH
	// without the system's, must not change what finds them.
	output, err := runner.runContext(ctx, "sh", append([]string{"-c", locateScript, wrapperName}, candidates...), core.ProcessOptions{})
	if err != nil {
		return "", err
	}
	switch output.ExitCode {
	case 0:
		first, _, _ := strings.Cut(output.Stdout, "\n")
		return first, nil
	case 3:
		return "", nil
	default:
		return "", scriptError("looking for vfox", output)
	}
}
