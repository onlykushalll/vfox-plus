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

// Putting a program into an environment, such as the vfox that the application
// installs there.

package env

import (
	"context"
	"errors"
	"fmt"
	"path"
	"strconv"
	"strings"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
)

// programScript writes its input into the folder `$1` as the program `$2`,
// whose size is `$3`: into a new file first, which replaces the program once it
// is whole and runs `--version` there. It says what failed on standard error.
// One line, for the command lines of Windows.
const programScript = `mkdir -p -- "$1" || exit 1; vfox_plus_new=$(mktemp "$1/.vfox-plus.XXXXXX") || exit 1; ` +
	`trap 'rm -f -- "$vfox_plus_new"' EXIT; trap 'exit 1' HUP INT TERM; cat >"$vfox_plus_new" || exit 1; ` +
	`[ "$(($(wc -c <"$vfox_plus_new")))" -eq "$3" ] || { echo "the program arrived incomplete" >&2; exit 1; }; ` +
	`chmod 755 "$vfox_plus_new" || exit 1; ` +
	`"$vfox_plus_new" --version >/dev/null 2>&1 </dev/null || { echo "the program does not run in this environment" >&2; exit 1; }; ` +
	`[ ! -d "$1/$2" ] || { echo "$1/$2 is a folder" >&2; exit 1; }; mv -f -- "$vfox_plus_new" "$1/$2" || exit 1`

// installTimeout bounds writing a program into an environment.
const installTimeout = 5 * time.Minute

// InstallProgram writes content into the folder directory of the environment
// that connection reaches, as the program name, and returns its path there. The
// program that was there stays until the new one is whole and runs. It starts
// nothing: it fails with ErrNotRunning for an environment that does not run.
func InstallProgram(ctx context.Context, connection *Connection, directory, name string, content []byte) (string, error) {
	if !path.IsAbs(directory) || name == "" || strings.ContainsAny(name, "/\n") {
		return "", fmt.Errorf("not a program of a folder: %s/%s", directory, name)
	}
	ctx, cancel := context.WithTimeout(ctx, installTimeout)
	defer cancel()
	args := []string{"-c", programScript, wrapperName, directory, name, strconv.Itoa(len(content))}
	output, err := collect(ctx, connection.Runner, "sh", args, core.ProcessOptions{
		WorkingDirectory: "/", Environment: connection.Environment, Input: content,
	})
	if err != nil {
		return "", err
	}
	if output.code != 0 {
		message := strings.TrimSpace(string(output.stderr))
		if message == "" {
			message = fmt.Sprintf("exit code %d", output.code)
		}
		return "", errors.New(message)
	}
	return path.Join(directory, name), nil
}
