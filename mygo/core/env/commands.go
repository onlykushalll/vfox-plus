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

// The commands on the PATH of an environment (see core/vfox.FindCommands, which
// looks on the machine of the application).

package env

import (
	"context"
	"fmt"
	"strings"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
)

// commandsScript prints every executable file of each of its arguments in the
// directories of PATH, as `<name><tab><path>`. It reads the file system only:
// `set -f` keeps a folder of PATH with a `*` as it is written, and relative
// entries, which stand for folders that depend on where one is, are left out.
const commandsScript = `set -f; for vfox_plus_name in "$@"; do IFS=:; for vfox_plus_folder in $PATH; do ` +
	`case $vfox_plus_folder in /*) vfox_plus_file=${vfox_plus_folder%/}/$vfox_plus_name; ` +
	`if [ -f "$vfox_plus_file" ] && [ -x "$vfox_plus_file" ]; then printf '%s\t%s\n' "$vfox_plus_name" "$vfox_plus_file"; fi ;; esac; done; unset IFS; done`

// FindCommands looks for the commands of names on the PATH of environment, in the
// environment that connection reaches, with one script, and returns what
// vfox.FindCommands does for the machine of the application: the first file of
// each name that is of an SDK of the environment. The programs of the drives of
// Windows that a distribution of WSL mounts are not. It starts nothing: it fails
// with ErrNotRunning for an environment that does not run.
func FindCommands(ctx context.Context, connection *Connection, environment map[string]string, names []string) ([]vfox.CommandPath, error) {
	if len(names) == 0 {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(ctx, limitOf(connection.Runner))
	defer cancel()
	output, err := collect(ctx, connection.Runner, "sh", append([]string{"-c", commandsScript, wrapperName}, names...),
		core.ProcessOptions{WorkingDirectory: "/", Environment: environment})
	if err != nil {
		return nil, err
	}
	if output.code != 0 {
		message := strings.TrimSpace(string(output.stderr))
		if message == "" {
			message = fmt.Sprintf("exit code %d", output.code)
		}
		return nil, fmt.Errorf("looking for the commands of the environment: %s", message)
	}
	paths := map[string]string{}
	for _, line := range strings.Split(string(output.stdout), "\n") {
		name, path, ok := strings.Cut(line, "\t")
		if _, taken := paths[name]; !ok || taken || connection.Foreign != nil && connection.Foreign(path) ||
			!vfox.IsCommandOfTheMachine(connection.Platform.OS, environment, path) {
			continue
		}
		paths[name] = path
	}
	var found []vfox.CommandPath
	for _, name := range names {
		if path, ok := paths[name]; ok {
			found = append(found, vfox.CommandPath{Name: name, Path: path})
		}
	}
	return found, nil
}
