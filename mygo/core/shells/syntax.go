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

// What the startup files of shells say, read as text. vfox cannot tell whether the
// terminals of a person activate it (vfox doctor describes the process that asks),
// so the application reads the files that those shells read.

package shells

import (
	"regexp"
	"slices"
	"strings"
)

// language is how the startup files of a shell write comments and quotes.
type language int

const (
	// posix is the language of Bash and Zsh. fish and Nushell write comments and
	// quotes alike, as far as reading their startup files goes.
	posix language = iota
	// powerShell escapes with a backtick, and has comments over several lines.
	powerShell
)

// blockComment is a comment of PowerShell, which may span lines and goes on to
// the end of the file when it is not closed.
var blockComment = regexp.MustCompile(`(?s)<#.*?(?:#>|$)`)

// lines are the lines of text without their comments.
func (l language) lines(text string) []string {
	escape := byte('\\')
	if l == powerShell {
		escape = '`'
		text = blockComment.ReplaceAllString(text, "\n")
	}
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = withoutComment(strings.TrimSuffix(line, "\r"), escape)
	}
	return lines
}

// withoutComment is line up to its comment: a `#` outside quotes that starts a
// word.
func withoutComment(line string, escape byte) string {
	var quote byte
	for i := 0; i < len(line); i++ {
		switch c := line[i]; {
		case c == escape && quote != '\'':
			i++
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"':
			quote = c
		case c == '#' && (i == 0 || strings.IndexByte(" \t;&|()", line[i-1]) >= 0):
			return line[:i]
		}
	}
	return line
}

// activationCommand matches a command that activates vfox in the shell that vfox
// calls shell: vfox, with a path or without, quoted or not, then `activate` and
// the name of the shell.
func activationCommand(shell string) *regexp.Regexp {
	return regexp.MustCompile("(?i)(?:^|[\\s\"'`(){};&|=<>/\\\\])vfox(?:\\.exe|\\.cmd|\\.ps1)?[\"'`)}]*" +
		`[ \t]+activate[ \t]+["']?` + regexp.QuoteMeta(shell) + `(?:$|[^\w.-])`)
}

var (
	activationCommands = map[string]*regexp.Regexp{
		"bash": activationCommand("bash"), "zsh": activationCommand("zsh"),
		"fish": activationCommand("fish"), "pwsh": activationCommand("pwsh"),
	}
	// nushellSource matches a command of Nushell that reads vfox.nu, the script
	// that `vfox activate nushell` writes and tells config.nu to read.
	nushellSource = regexp.MustCompile(`(?:^|[;{(|]|\s)(?:source|source-env|use|overlay\s+use)\s+(.*\bvfox\.nu\b.*)$`)
)

// activates reports whether text, a startup file of the shell that vfox calls
// shell, activates vfox in it.
func activates(shell, text string) bool {
	if shell == "nushell" {
		_, found := nushellActivation(text)
		return found
	}
	command, ok := activationCommands[shell]
	if !ok {
		return false
	}
	language := posix
	if shell == "pwsh" {
		language = powerShell
	}
	return slices.ContainsFunc(language.lines(text), command.MatchString)
}

// besideConfiguration reports whether source, what config.nu reads, is the
// vfox.nu of the folder of the configuration, which `vfox activate nushell`
// writes. One that is read from elsewhere is taken to be there.
func besideConfiguration(source string) bool {
	return strings.Contains(source, "default-config-dir") || strings.Trim(source, `"' `) == "vfox.nu"
}

// nushellActivation is what the configuration of Nushell says to read, when it
// reads vfox.nu.
func nushellActivation(text string) (string, bool) {
	for _, line := range posix.lines(text) {
		if match := nushellSource.FindStringSubmatch(line); match != nil {
			return match[1], true
		}
	}
	return "", false
}

// sourceCommand matches `. file` and `source file` where a command starts, with
// the file as the shell writes it, which may be quoted in parts.
var sourceCommand = regexp.MustCompile(`(?:^|[;&|(){}]|\b(?:then|do|else)\b)\s*(?:source|\.)\s+((?:"[^"]*"|'[^']*'|[^\s;&|()<>"'])+)`)

// sourced are the files that the commands of line read, as it writes them.
func sourced(line string) []string {
	var files []string
	for _, match := range sourceCommand.FindAllStringSubmatch(line, -1) {
		files = append(files, match[1])
	}
	return files
}

// expand writes out value as a shell does, with the variables that are known,
// and reports false where it cannot: for other variables and for commands.
func expand(value string, variables map[string]string) (string, bool) {
	if len(value) >= 2 && value[0] == '\'' && value[len(value)-1] == '\'' {
		return value[1 : len(value)-1], true
	}
	value = strings.ReplaceAll(strings.ReplaceAll(value, `"`, ""), "'", "")
	if value == "~" || strings.HasPrefix(value, "~/") {
		home, ok := variables["HOME"]
		if !ok || home == "" {
			return "", false
		}
		value = home + value[1:]
	}
	var result strings.Builder
	for i := 0; i < len(value); {
		switch value[i] {
		case '`':
			return "", false
		case '$':
			name, fallback, length := reference(value[i:])
			if length == 0 {
				return "", false
			}
			found, ok := variables[name]
			if !ok {
				return "", false
			}
			if found == "" && fallback != "" {
				if found, ok = expand(fallback, variables); !ok {
					return "", false
				}
			}
			result.WriteString(found)
			i += length
		default:
			result.WriteByte(value[i])
			i++
		}
	}
	return result.String(), true
}

// reference reads the reference to a variable at the start of text, `$NAME`,
// `${NAME}`, `${NAME-fallback}` or `${NAME:-fallback}`, and returns how long it is,
// zero for anything else.
func reference(text string) (name, fallback string, length int) {
	if len(text) < 2 {
		return "", "", 0
	}
	if text[1] != '{' {
		n := nameLength(text[1:])
		if n == 0 {
			return "", "", 0
		}
		return text[1 : 1+n], "", 1 + n
	}
	depth := 0
	for end := 1; end < len(text); end++ {
		switch text[end] {
		case '{':
			depth++
		case '}':
			if depth--; depth == 0 {
				inner := text[2:end]
				n := nameLength(inner)
				rest := inner[n:]
				switch {
				case n == 0:
				case rest == "":
					return inner, "", end + 1
				case strings.HasPrefix(rest, ":-"):
					return inner[:n], rest[2:], end + 1
				case strings.HasPrefix(rest, "-"):
					return inner[:n], rest[1:], end + 1
				}
				return "", "", 0
			}
		}
	}
	return "", "", 0
}

// nameLength is how many bytes at the start of text name a variable.
func nameLength(text string) int {
	n := 0
	for n < len(text) {
		c := text[n]
		if c != '_' && (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (n == 0 || c < '0' || c > '9') {
			break
		}
		n++
	}
	return n
}

var (
	// zdotdirAssignment matches an assignment of ZDOTDIR where a command starts.
	zdotdirAssignment = regexp.MustCompile(`(?:^|[;&|]|\bthen\b)\s*(?:(?:export|typeset|declare)\s+(?:-[A-Za-z]+\s+)*)?ZDOTDIR=((?:"[^"]*"|'[^']*'|[^\s;&|"'])*)`)
	// zdotdirDefault matches an assignment of ZDOTDIR where it is not set, as
	// `: ${ZDOTDIR:=$HOME/.config/zsh}` writes it.
	zdotdirDefault = regexp.MustCompile(`\$\{ZDOTDIR:?=((?:[^{}]|\{[^{}]*\})*)\}`)
)

// zdotdir is the folder that text, a .zshenv, tells Zsh to read its startup files
// in: set reports that it sets ZDOTDIR, and ok that the folder could be worked
// out, which is the empty one for a ZDOTDIR that it empties.
func zdotdir(text string, variables map[string]string) (directory string, set, ok bool) {
	for _, line := range posix.lines(text) {
		var value string
		if match := zdotdirDefault.FindStringSubmatch(line); match != nil {
			if variables["ZDOTDIR"] != "" {
				continue
			}
			value = match[1]
		} else if match := zdotdirAssignment.FindStringSubmatch(line); match != nil {
			value = match[1]
		} else {
			continue
		}
		set = true
		directory, ok = expand(value, variables)
		if ok {
			variables = withVariable(variables, "ZDOTDIR", directory)
		}
	}
	return directory, set, ok
}

// withVariable is variables with name set to value, without changing the ones
// given.
func withVariable(variables map[string]string, name, value string) map[string]string {
	result := make(map[string]string, len(variables)+1)
	for key, v := range variables {
		result[key] = v
	}
	result[name] = value
	return result
}
