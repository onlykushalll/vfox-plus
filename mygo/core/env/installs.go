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

// The SDKs that an environment has besides those of vfox (see package installs,
// which looks on the machine of the application).

package env

import (
	"context"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/installs"
	"github.com/version-fox/vfox-plus/mygo/core/profile"
)

// dpkgDatabase is the database of the packages that dpkg installed, which apt
// uses; tests read one of their own.
var dpkgDatabase = "/var/lib/dpkg/status"

// installsScript looks at the places of queries, five arguments each: the path
// pattern, the homes and the programs separated by `|`, how the version shows
// (`file`, `names` or `-`) and its file. After `--`, the database of dpkg and
// the names of the packages whose versions it holds. For each folder that matches and holds a program, it writes
// `H<tab><query><tab><match><tab><home><tab><home with links followed>`, with
// `F<tab><start of the version file in base64>` or `N<tab><name of a version
// file>` lines after it, and `P<tab><package><tab><version>` for each installed
// package. It reads the file system only; `set -f` keeps the parts that are not
// to match names as they are. One line, for the command lines of Windows.
const installsScript = `vfox_plus_query=0; while [ "$#" -ge 5 ] && [ "$1" != -- ]; do ` +
	`vfox_plus_pattern=$1 vfox_plus_homes=$2 vfox_plus_programs=$3 vfox_plus_kind=$4 vfox_plus_file=$5; shift 5; vfox_plus_hits=0; set +f; IFS=; ` +
	`for vfox_plus_match in $vfox_plus_pattern; do [ -d "$vfox_plus_match" ] || continue; [ "$vfox_plus_hits" -lt 200 ] || break; ` +
	`set -f; IFS='|'; for vfox_plus_home in $vfox_plus_homes; do ` +
	`case $vfox_plus_home in .) vfox_plus_folder=$vfox_plus_match ;; *) vfox_plus_folder=$vfox_plus_match/$vfox_plus_home ;; esac; ` +
	`for vfox_plus_program in $vfox_plus_programs; do [ -f "$vfox_plus_folder/$vfox_plus_program" ] && [ -x "$vfox_plus_folder/$vfox_plus_program" ] || continue; ` +
	`vfox_plus_real=$(cd -P -- "$vfox_plus_folder" 2>/dev/null && pwd -P) || vfox_plus_real=$vfox_plus_folder; ` +
	`printf 'H\t%s\t%s\t%s\t%s\n' "$vfox_plus_query" "$vfox_plus_match" "$vfox_plus_folder" "$vfox_plus_real"; ` +
	`set +f; IFS=; case $vfox_plus_kind in ` +
	`file) for vfox_plus_version in "$vfox_plus_folder"/$vfox_plus_file; do [ -f "$vfox_plus_version" ] && printf 'F\t%s\n' "$(head -c 65536 "$vfox_plus_version" | base64 | tr -d '\n')"; done ;; ` +
	`names) for vfox_plus_version in "$vfox_plus_folder"/$vfox_plus_file; do [ -e "$vfox_plus_version" ] && printf 'N\t%s\n' "${vfox_plus_version##*/}"; done ;; esac; ` +
	`vfox_plus_hits=$((vfox_plus_hits+1)); break 2; done; done; set +f; IFS=; done; vfox_plus_query=$((vfox_plus_query+1)); done; unset IFS; ` +
	`if [ "$#" -gt 2 ] && [ -r "$2" ]; then vfox_plus_database=$2; shift 2; awk -v list="$*" ` +
	`'BEGIN { n = split(list, names, " "); for (i = 1; i <= n; i++) wanted[names[i]] = 1 } ` +
	`function record() { if (installed && (name in wanted) && version != "") printf "P\t%s\t%s\n", name, version; name = ""; version = ""; installed = 0 } ` +
	`/^$/ { record(); next } /^Package: / { name = $2 } /^Version: / { version = $2 } /^Status: / { installed = ($NF == "installed") } ` +
	`END { record() }' "$vfox_plus_database"; fi`

// installsBatch is how many queries one run of the script takes, which keeps its
// command line within the 32767 characters that Windows allows wsl.exe.
const installsBatch = 40

// FindInstalls looks at the places of queries, which installs.Queries makes for
// the platform and the variables of connection, in the environment that
// connection reaches. Those of the drives of Windows that a distribution of WSL
// mounts are not of the distribution. It starts nothing: it fails with
// ErrNotRunning for an environment that does not run.
func FindInstalls(ctx context.Context, connection *Connection, environment map[string]string, queries []installs.Query) (installs.Found, error) {
	found := installs.Found{Packages: map[string]string{}}
	ctx, cancel := context.WithTimeout(ctx, limitOf(connection.Runner))
	defer cancel()
	packages := installs.Packages(queries)
	for start := 0; start < len(queries) || start == 0 && len(packages) > 0; start += installsBatch {
		batch := queries[min(start, len(queries)):min(start+installsBatch, len(queries))]
		args := []string{"-c", installsScript, wrapperName}
		for _, query := range batch {
			kind, file := "-", "-"
			switch query.Rule.Version.From {
			case profile.VersionInFile:
				kind, file = "file", query.Rule.Version.File
			case profile.VersionInFileNames:
				kind, file = "names", query.Rule.Version.File
			}
			args = append(args, query.Pattern, strings.Join(query.Homes, "|"), strings.Join(query.Programs, "|"), kind, file)
		}
		if start == 0 && len(packages) > 0 {
			args = append(append(args, "--", dpkgDatabase), packages...)
		}
		output, err := collect(ctx, connection.Runner, "sh", args, core.ProcessOptions{WorkingDirectory: "/", Environment: environment})
		if err != nil {
			return installs.Found{}, err
		}
		if output.code != 0 {
			message := strings.TrimSpace(string(output.stderr))
			if message == "" {
				message = fmt.Sprintf("exit code %d", output.code)
			}
			return installs.Found{}, fmt.Errorf("looking for the SDKs of the environment: %s", message)
		}
		parseInstalls(&found, string(output.stdout), start, len(batch), connection.Foreign)
	}
	return found, nil
}

// parseInstalls adds what the script wrote for a batch of count queries, the
// first of which is number first, to found.
func parseInstalls(found *installs.Found, output string, first, count int, foreign func(string) bool) {
	// The hit that the version lines are of, -1 while there is none.
	last := -1
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Split(line, "\t")
		switch {
		case fields[0] == "H" && len(fields) == 5:
			last = -1
			query, err := strconv.Atoi(fields[1])
			if err != nil || query < 0 || query >= count {
				continue
			}
			if foreign != nil && (foreign(fields[3]) || foreign(fields[4])) {
				continue
			}
			found.Hits = append(found.Hits, installs.Hit{Query: first + query, Match: fields[2], Home: fields[3], Resolved: fields[4]})
			last = len(found.Hits) - 1
		case fields[0] == "F" && len(fields) == 2 && last >= 0:
			if content, err := base64.StdEncoding.DecodeString(fields[1]); err == nil {
				found.Hits[last].Content = content
			}
		case fields[0] == "N" && len(fields) == 2 && last >= 0:
			if len(found.Hits[last].Names) < installs.MaxNames {
				found.Hits[last].Names = append(found.Hits[last].Names, fields[1])
			}
		case fields[0] == "P" && len(fields) == 3:
			found.Packages[fields[1]] = fields[2]
		}
	}
}
