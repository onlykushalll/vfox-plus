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

// Activating vfox in a shell, which only a person asks for.

package shells

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
)

// ErrNotActivatable reports a shell that the application does not activate vfox
// in, such as a distribution of WSL, whose shells are activated in it, or a shell
// whose startup file cannot be told.
var ErrNotActivatable = errors.New("vfox-plus cannot activate vfox in this shell")

// marker is the comment before the line that Activate adds to a startup file.
const marker = "# vfox-plus added the next line to activate vfox (https://vfox.dev)."

// Result is what Activate did.
type Result struct {
	// Shell is the shell as it is now. It may still be inactive, for what its
	// notes say, such as an execution policy.
	Shell Shell `json:"shell"`
	// Changed reports whether a file was changed.
	Changed bool `json:"changed,omitempty"`
	// Manual reports that nothing was changed: the person activates vfox with the
	// Command of the shell, and puts the script at its URL where File says.
	Manual bool `json:"manual,omitempty"`
}

// Activate activates vfox in shell, one that Detect found on the machine, because
// the person asked for it: it appends the line of the activation to the startup
// file, making it where it is missing and keeping what it holds, in its encoding
// and with its line endings; for Nushell it runs the once command of vfox through
// nu. For Clink it changes nothing (Result.Manual). A shell that is activated
// already is left as it is, so that activating it again changes nothing.
//
// The line is the one that vfox documents for the shell, whatever the Command of
// shell says.
func (m Machine) Activate(ctx context.Context, shell Shell) (Result, error) {
	activation, ok := vfox.ActivationOf(shell.VfoxShell)
	if !ok {
		return Result{Shell: shell}, ErrNotActivatable
	}
	if activation.Kind == vfox.ActivationScript {
		return Result{Shell: shell, Manual: true}, nil
	}
	if shell.File == "" {
		return Result{Shell: shell}, ErrNotActivatable
	}
	if err := ctx.Err(); err != nil {
		return Result{Shell: shell}, err
	}
	content, err := m.Files.ReadFile(shell.File, maxStartupFile)
	file := fileOf(shell.File, content, err)
	if file.err != nil {
		return Result{Shell: shell}, fmt.Errorf("reading %s: %w", shell.File, file.err)
	}
	if activation.Kind == vfox.ActivationOnce {
		return m.runOnce(ctx, shell, file, activation.Command)
	}
	return m.addLine(shell, file, activation.Command)
}

// addLine appends line to the startup file of shell, file, unless it activates
// vfox already.
func (m Machine) addLine(shell Shell, file startupFile, line string) (Result, error) {
	if activates(shell.VfoxShell, file.text) {
		return Result{Shell: activated(shell, shell.File)}, nil
	}
	// Another file that the shell reads may activate vfox already.
	if shell.ActivatedIn != "" && shell.ActivatedIn != shell.File {
		content, err := m.Files.ReadFile(shell.ActivatedIn, maxStartupFile)
		if other := fileOf(shell.ActivatedIn, content, err); other.err == nil && activates(shell.VfoxShell, other.text) {
			return Result{Shell: activated(shell, shell.ActivatedIn)}, nil
		}
	}
	newline := m.newline(shell.VfoxShell, file.text)
	if err := m.Files.Append(shell.File, encodeText(addition(file.text, newline, marker, line), file.as)); err != nil {
		return Result{Shell: shell}, fmt.Errorf("adding the activation to %s: %w", shell.File, err)
	}
	return Result{Shell: activated(shell, shell.File), Changed: true}, nil
}

// newline ends the lines of a startup file of text: as it ends them, and for a
// new one as the shell does, CRLF for the profiles of PowerShell on Windows.
func (m Machine) newline(vfoxShell, text string) string {
	switch {
	case strings.Contains(text, "\r\n"):
		return "\r\n"
	case !strings.Contains(text, "\n") && m.OS == "windows" && vfoxShell == "pwsh":
		return "\r\n"
	}
	return "\n"
}

// addition is what lines add to a file of text: after an empty line where it has
// text, each ended by newline.
func addition(text, newline string, lines ...string) string {
	var added strings.Builder
	if text != "" {
		if !strings.HasSuffix(text, "\n") {
			added.WriteString(newline)
		}
		if normalized := strings.ReplaceAll(text, "\r\n", "\n"); !strings.HasSuffix(normalized, "\n\n") && normalized != "\n" {
			added.WriteString(newline)
		}
	}
	for _, line := range lines {
		added.WriteString(line)
		added.WriteString(newline)
	}
	return added.String()
}

// activated is shell once file activates vfox in it.
func activated(shell Shell, file string) Shell {
	shell.ActivatedIn = file
	shell.Notes = slices.DeleteFunc(slices.Clone(shell.Notes), func(n Note) bool {
		return n.Kind == NoteScriptMissing || n.Kind == NoteUnreadable
	})
	shell.State = StateActive
	if shell.Blocked() {
		shell.State = StateInactive
	}
	return shell
}

// runOnce has Nushell run command, the once command of vfox, which writes vfox.nu
// into the folder of its configuration and has config.nu, file, read it. Where
// the configuration reads it already but vfox.nu is missing, only the script is
// written again.
func (m Machine) runOnce(ctx context.Context, shell Shell, file startupFile, command string) (Result, error) {
	if shell.Path == "" || file.as != utf8Text {
		return Result{Shell: shell}, ErrNotActivatable
	}
	script := m.Files.Join(shell.File[:max(strings.LastIndexAny(shell.File, `/\`), 0)], "vfox.nu")
	activatedIn := shell.File
	source, sourced := nushellActivation(file.text)
	// env.nu may read the script, or the autoload folder hold it.
	if !sourced && shell.ActivatedIn != "" && shell.ActivatedIn != shell.File {
		content, err := m.Files.ReadFile(shell.ActivatedIn, maxStartupFile)
		if other := fileOf(shell.ActivatedIn, content, err); other.exists && other.err == nil {
			if strings.HasSuffix(other.path, "vfox.nu") {
				return Result{Shell: activated(shell, other.path)}, nil
			}
			source, sourced = nushellActivation(other.text)
			activatedIn = other.path
		}
	}
	run := "mkdir $nu.default-config-dir; "
	if sourced {
		if _, err := m.Files.ReadFile(script, maxStartupFile); !besideConfiguration(source) || err == nil {
			return Result{Shell: activated(shell, activatedIn)}, nil
		}
		run += strings.TrimSuffix(command, " | save --append $nu.config-path") + " | ignore"
	} else {
		activatedIn = shell.File
		// `save --append` would join the comment that vfox adds to the last line.
		if file.text != "" && !strings.HasSuffix(file.text, "\n") {
			if err := m.Files.Append(shell.File, []byte(m.newline(shell.VfoxShell, file.text))); err != nil {
				return Result{Shell: shell}, fmt.Errorf("adding the activation to %s: %w", shell.File, err)
			}
		}
		run += command
	}
	output, err := m.output(ctx, activateTimeout, shell.Path, []string{"--no-config-file", "--commands", run}, m.vfoxEnvironment())
	if err != nil {
		return Result{Shell: shell}, fmt.Errorf("running %s: %w", shell.Path, err)
	}
	if output.ExitCode != 0 {
		message := strings.TrimSpace(core.StripANSI(output.Stderr))
		if message == "" {
			message = strings.TrimSpace(core.StripANSI(output.Stdout))
		}
		if message == "" {
			message = fmt.Sprintf("exit code %d", output.ExitCode)
		}
		return Result{Shell: shell}, fmt.Errorf("running %q in Nushell: %s", command, message)
	}
	// What the command was to write is there.
	written := shell.File
	if sourced {
		written = script
	}
	content, err := m.Files.ReadFile(written, maxStartupFile)
	if after := fileOf(written, content, err); !after.exists || (!sourced && !activates(shell.VfoxShell, after.text)) {
		return Result{Shell: shell}, fmt.Errorf("running %q in Nushell did not write %s", command, written)
	}
	return Result{Shell: activated(shell, activatedIn), Changed: true}, nil
}

// vfoxEnvironment is the environment of a command that runs vfox: that of the
// machine, without the session of an activated shell (see vfox.VfoxEnvironment),
// and with the folder of vfox first on PATH.
func (m Machine) vfoxEnvironment() map[string]string {
	environment := vfox.VfoxEnvironment(vfox.VfoxLaunchConfig{BaseEnvironment: maps.Clone(m.Environment)}, false)
	if m.Vfox == "" {
		return environment
	}
	directory, separator, name := m.Vfox[:max(strings.LastIndexAny(m.Vfox, `/\`), 0)], ":", "PATH"
	if m.OS == "windows" {
		separator = ";"
		for key := range environment {
			if strings.EqualFold(key, name) {
				name = key
			}
		}
	}
	if directory != "" {
		if path := environment[name]; path != "" {
			directory += separator + path
		}
		environment[name] = directory
	}
	return environment
}
