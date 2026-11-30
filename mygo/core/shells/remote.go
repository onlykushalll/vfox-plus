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

// The shells of another machine with Unix, such as a distribution of WSL or a
// container, which one script looks into.

package shells

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"path"
	"strconv"
	"strings"
)

// detectScript prints, one record to a line with tabs between its fields:
//
//	user <id>                                 the number of the user
//	login <path>                              the login shell of the user
//	program <name> <path> <resolved> <version>  a shell, each file once
//	file <path> <content in base64>           a startup file
//	unreadable <path>                         one that cannot be read, or is large
//	missing <path>                            one that is not there
//
// Its arguments are the largest startup file to print, the folders to search
// besides PATH, `--`, the startup files and the other files that finding shells
// reads, `--`, and the folders whose .fish files fish reads. They are never part
// of the script, which changes nothing, and only runs programs to ask their
// version, without reading any input.
const detectScript = `limit=$1; shift
newline='
'
seen=$newline
timer=
if command -v timeout >/dev/null 2>&1 && timeout 5 true >/dev/null 2>&1; then timer='timeout 5'; fi
report() {
  if [ ! -f "$1" ]; then printf 'missing\t%s\n' "$1"
  elif [ -r "$1" ] && command -v base64 >/dev/null 2>&1 && [ "$(($(wc -c <"$1")))" -le "$limit" ]; then
    printf 'file\t%s\t' "$1"; base64 <"$1" | tr -d '\n'; printf '\n'
  else printf 'unreadable\t%s\n' "$1"; fi
}
consider() {
  name=${1##*/}
  case $name in bash|zsh|fish|nu|pwsh) ;; *) return 0 ;; esac
  case $1 in /mnt/[a-z]/*) return 0 ;; /*) ;; *) return 0 ;; esac
  if [ ! -f "$1" ] || [ ! -x "$1" ]; then return 0; fi
  real=$(readlink -f "$1" 2>/dev/null); [ -n "$real" ] || real=$1
  case $seen in *"$newline$name $real$newline"*) return 0 ;; esac
  seen="$seen$name $real$newline"
  version=$($timer "$1" --version </dev/null 2>/dev/null | head -n 1 | tr '\t' ' ')
  printf 'program\t%s\t%s\t%s\t%s\n' "$name" "$1" "$real" "$version"
  if [ "$name" = pwsh ]; then
    report "${real%/*}/Microsoft.PowerShell_profile.ps1"
    report "${real%/*}/profile.ps1"
  fi
}
user=$(id -u)
entry=$(getent passwd "$user" 2>/dev/null || awk -F: -v u="$user" '$3 == u' /etc/passwd 2>/dev/null)
entry=$(printf '%s\n' "$entry" | head -n 1)
login=
case $entry in *:*:*:*:*:*:*) login=${entry##*:} ;; esac
printf 'user\t%s\n' "$user"
printf 'login\t%s\n' "$login"
consider "$login"
consider "${SHELL-}"
search=$PATH
while [ "$#" -gt 0 ] && [ "$1" != -- ]; do search=$search:$1; shift; done
[ "$#" -gt 0 ] && shift
set -f
separator=$IFS
IFS=:
for directory in $search; do
  IFS=$separator
  if [ -n "$directory" ]; then
    for candidate in bash zsh fish nu pwsh; do consider "$directory/$candidate"; done
  fi
  IFS=:
done
IFS=$separator
set +f
if [ -r /etc/shells ]; then
  while IFS= read -r line || [ -n "$line" ]; do
    case $line in /*) consider "$line" ;; esac
  done </etc/shells
fi
while [ "$#" -gt 0 ] && [ "$1" != -- ]; do report "$1"; shift; done
[ "$#" -gt 0 ] && shift
for directory in "$@"; do
  for script in "$directory"/*.fish; do
    if [ -e "$script" ]; then report "$script"; fi
  done
done
exit 0`

// inventory is what the script found on a machine.
type inventory struct {
	// user is the number of the user whose commands run, 0 for root.
	user     string
	login    string
	programs []program
	files    []startupFile
}

// release is what the Linux of the machine says it is, empty where the script
// could not read it.
func (i inventory) release() string {
	for _, name := range releaseFiles {
		for _, file := range i.files {
			if file.path == name && file.exists && file.err == nil {
				return file.text
			}
		}
	}
	return ""
}

// list names the files that the script found in directory.
func (i inventory) list(directory string) []string {
	var names []string
	for _, file := range i.files {
		if file.exists && path.Dir(file.path) == directory {
			names = append(names, path.Base(file.path))
		}
	}
	return names
}

// errUnreadableThere says that a startup file of another machine cannot be read,
// or is larger than what is read.
var errUnreadableThere = errors.New("the file cannot be read, or is too large")

// parseInventory reads what the script printed.
func parseInventory(output string) (inventory, error) {
	var found inventory
	looked := false
	for line := range strings.SplitSeq(output, "\n") {
		fields := strings.Split(line, "\t")
		switch {
		case fields[0] == "user" && len(fields) == 2:
			found.user = fields[1]
		case fields[0] == "login" && len(fields) == 2:
			found.login, looked = fields[1], true
		case fields[0] == "program" && len(fields) == 5:
			if family, ok := familyOf(fields[1]); ok {
				found.programs = append(found.programs, program{
					family: family, path: fields[2], resolved: fields[3], version: versionIn(fields[4]),
				})
			}
		case fields[0] == "file" && len(fields) == 3:
			content, err := base64.StdEncoding.DecodeString(fields[2])
			found.files = append(found.files, fileOf(fields[1], content, err))
		case fields[0] == "unreadable" && len(fields) == 2:
			found.files = append(found.files, startupFile{path: fields[1], exists: true, err: errUnreadableThere})
		case fields[0] == "missing" && len(fields) == 2:
			found.files = append(found.files, startupFile{path: fields[1]})
		}
	}
	if !looked {
		return inventory{}, errors.New("looking for shells: unexpected output")
	}
	return found, nil
}

// startupPaths are the startup files that the script reads, whatever shells it
// finds: those that finding the shells reads.
func (m Machine) startupPaths() []string {
	paths := []string{
		"/etc/bash.bashrc", "/etc/bashrc", "/etc/profile", "/etc/zshenv", "/etc/zsh/zshenv", "/etc/zshrc", "/etc/zsh/zshrc",
		"/etc/zprofile", "/etc/zsh/zprofile", "/etc/fish/config.fish",
	}
	home := m.variable("HOME")
	if home == "" {
		return paths
	}
	configuration := m.configurationHome(home)
	for _, name := range []string{".bashrc", ".bash_profile", ".bash_login", ".profile"} {
		paths = append(paths, m.Files.Join(home, name))
	}
	// The folders that ZDOTDIR commonly names, besides the home.
	directories := []string{home, m.Files.Join(configuration, "zsh")}
	if zdotdir := m.variable("ZDOTDIR"); zdotdir != "" {
		directories = append(directories, zdotdir)
	}
	for _, directory := range directories {
		for _, name := range []string{".zshenv", ".zshrc", ".zprofile", ".zlogin"} {
			paths = append(paths, m.Files.Join(directory, name))
		}
	}
	nushell := m.nushellDirectory()
	return append(paths,
		m.Files.Join(configuration, "fish", "config.fish"),
		m.Files.Join(nushell, "config.nu"), m.Files.Join(nushell, "env.nu"), m.Files.Join(nushell, "vfox.nu"),
		m.Files.Join(nushell, "autoload", "vfox.nu"),
		m.Files.Join(configuration, "powershell", powerShellProfile), m.Files.Join(configuration, "powershell", allHostsProfile),
	)
}

// remoteShells are the shells of another machine with Unix, which one script
// looks for, together with their startup files, and its system.
func (m Machine) remoteShells(ctx context.Context) ([]Shell, System, error) {
	args := append([]string{"-c", detectScript, "vfox-plus", strconv.Itoa(maxStartupFile)}, m.searchDirectories()...)
	args = append(append(args, "--"), append(m.startupPaths(), releaseFiles...)...)
	args = append(args, "--", "/etc/fish/conf.d")
	if home := m.variable("HOME"); home != "" {
		args = append(args, m.Files.Join(m.configurationHome(home), "fish", "conf.d"))
	}
	output, err := m.output(ctx, scriptTimeout, "sh", args, m.Environment)
	if err != nil {
		return nil, System{}, fmt.Errorf("looking for shells: %w", err)
	}
	if output.ExitCode != 0 {
		message := strings.TrimSpace(output.Stderr)
		if message == "" {
			message = "exit code " + strconv.Itoa(output.ExitCode)
		}
		return nil, System{}, fmt.Errorf("looking for shells: %s", message)
	}
	found, err := parseInventory(output.Stdout)
	if err != nil {
		return nil, System{}, err
	}
	files := newStartupFiles(m.Files, found.list)
	for _, file := range found.files {
		files.keep(file)
	}
	login := found.login
	if login == "" {
		login = m.variable("SHELL")
	}
	system := System{OS: m.OS, Release: found.release(), Root: found.user == "0"}
	return m.unixShells(m.finder(files), login, found.programs), system, nil
}
