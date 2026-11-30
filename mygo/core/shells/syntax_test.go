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
	"reflect"
	"testing"

	"github.com/version-fox/vfox-plus/mygo/core/vfox"
)

// The lines that vfox documents for each shell activate it, and no other shell.
func TestTheDocumentedLinesActivate(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish", "pwsh"} {
		activation, ok := vfox.ActivationOf(shell)
		if !ok || !activates(shell, activation.Command) {
			t.Errorf("%q does not activate %s", activation.Command, shell)
		}
		for _, other := range []string{"bash", "zsh", "fish", "pwsh"} {
			if other != shell && activates(other, activation.Command) {
				t.Errorf("%q activates %s", activation.Command, other)
			}
		}
	}
	// What the once command of Nushell writes into config.nu, as vfox 1.1.0 does.
	if !activates("nushell", "# vfox configuration\r\nsource ($nu.default-config-dir | path join \"vfox.nu\")\r\n") {
		t.Error("config.nu does not activate Nushell")
	}
}

func TestWhatActivatesVfox(t *testing.T) {
	for _, c := range []struct {
		shell, text string
		want        bool
	}{
		{"bash", `eval "$(/usr/local/bin/vfox activate bash)"`, true},
		{"bash", `eval "$("/home/me/my tools/vfox" activate bash)"`, true},
		{"bash", `eval "$('/c/Program Files/vfox/vfox.exe' activate bash)"`, true},
		{"bash", `eval "$("C:\Program Files\vfox\VFOX.EXE" activate bash)"`, true},
		{"bash", "eval `vfox activate bash`", true},
		{"bash", `source <(vfox activate bash)`, true},
		{"bash", `eval "$($HOME/.vfox/bin/vfox   activate   bash)"`, true},
		{"bash", `eval "$(command -v vfox) activate bash"`, true},
		{"bash", `command -v vfox >/dev/null && eval "$(vfox activate bash)" # vfox`, true},
		{"bash", "export A=1\r\neval \"$(vfox activate bash)\"\r\n", true},
		{"bash", `echo "# not a comment"; eval "$(vfox activate bash)"`, true},
		{"bash", `# eval "$(vfox activate bash)"`, false},
		{"bash", "   #eval \"$(vfox activate bash)\"", false},
		{"bash", `true # eval "$(vfox activate bash)"`, false},
		{"bash", `eval "$(vfox activate zsh)"`, false},
		{"bash", `eval "$(vfox activate bashful)"`, false},
		{"bash", `eval "$(myvfox activate bash)"`, false},
		{"bash", `eval "$(vfox activate-all bash)"`, false},
		{"bash", `echo ${#PATH}; eval "$(vfox activate bash)"`, true},
		{"zsh", `eval "$(vfox activate zsh)"`, true},
		{"fish", `vfox activate fish | source`, true},
		{"fish", `if status is-interactive; "/opt/vfox/vfox" activate fish | source; end`, true},
		{"fish", `source (vfox activate fish | psub)`, true},
		{"fish", `# vfox activate fish | source`, false},
		{"pwsh", `iex "$(& 'C:\Program Files\vfox\vfox.exe' activate pwsh)"`, true},
		{"pwsh", `Invoke-Expression (&vfox activate pwsh | Out-String)`, true},
		{"pwsh", `vfox.exe activate PWSH | Out-String | Invoke-Expression`, true},
		{"pwsh", "<# Invoke-Expression \"$(vfox activate pwsh)\" #>", false},
		{"pwsh", "<#\nInvoke-Expression \"$(vfox activate pwsh)\"\n#>\n", false},
		{"pwsh", "<#\n unclosed\nInvoke-Expression \"$(vfox activate pwsh)\"", false},
		{"pwsh", "<# a #>\nInvoke-Expression \"$(vfox activate pwsh)\"", true},
		{"pwsh", "# Invoke-Expression \"$(vfox activate pwsh)\"", false},
		{"pwsh", "Write-Output 'it`'s'; Invoke-Expression \"$(vfox activate pwsh)\"", true},
		{"nushell", `source vfox.nu`, true},
		{"nushell", `source "~/.config/nushell/vfox.nu"`, true},
		{"nushell", `use ($nu.default-config-dir | path join vfox.nu)`, true},
		{"nushell", `# source ($nu.default-config-dir | path join "vfox.nu")`, false},
		{"nushell", `source myvfox.nu`, false},
		{"nushell", `source vfox.nushell`, false},
		{"nushell", `vfox activate nushell $nu.default-config-dir`, false},
		{"clink", `vfox activate clink`, false},
	} {
		if got := activates(c.shell, c.text); got != c.want {
			t.Errorf("activates(%s, %q) = %v, want %v", c.shell, c.text, got, c.want)
		}
	}
}

func TestTheFilesThatACommandReads(t *testing.T) {
	for line, want := range map[string][]string{
		`. ~/.bashrc`:                                {"~/.bashrc"},
		"\t. \"$HOME/.bashrc\"":                      {`"$HOME/.bashrc"`},
		`[ -f ~/.bashrc ] && . ~/.bashrc`:            {"~/.bashrc"},
		`test -f ~/.profile && . ~/.profile; . ~/x`:  {"~/.profile", "~/x"},
		`if [ -r x ]; then source "$HOME"/.rc; fi`:   {`"$HOME"/.rc`},
		`case $- in *i*) . ~/.bashrc;; esac`:         {"~/.bashrc"},
		`{ . ${HOME}/.bashrc; }`:                     {"${HOME}/.bashrc"},
		`for f in a; do . "$f"; done`:                {`"$f"`},
		`find . -name '*.sh'`:                        nil,
		`cd ..; ls . x`:                              nil,
		`sourceforge ~/.bashrc; echo "resource ~/x"`: nil,
	} {
		if got := sourced(line); !reflect.DeepEqual(got, want) {
			t.Errorf("sourced(%q) = %q, want %q", line, got, want)
		}
	}
}

func TestExpandingWords(t *testing.T) {
	variables := map[string]string{"HOME": "/home/me", "XDG_CONFIG_HOME": "", "SET": "/set"}
	for value, want := range map[string]string{
		"~":                                   "/home/me",
		"~/.bashrc":                           "/home/me/.bashrc",
		`"$HOME/.bashrc"`:                     "/home/me/.bashrc",
		`"$HOME"/.bashrc`:                     "/home/me/.bashrc",
		"${HOME}/.bashrc":                     "/home/me/.bashrc",
		"'$HOME/literal'":                     "$HOME/literal",
		"${XDG_CONFIG_HOME:-$HOME/.config}/z": "/home/me/.config/z",
		"${XDG_CONFIG_HOME-~/.config}":        "/home/me/.config",
		"${XDG_CONFIG_HOME:-${HOME}/c}":       "/home/me/c",
		"${SET:-/fallback}":                   "/set",
		"$XDG_CONFIG_HOME/zsh":                "/zsh",
		"plain/path":                          "plain/path",
		"$UNKNOWN":                            "?",
		"${UNKNOWN:-x}":                       "?",
		"$(pwd)/x":                            "?",
		"`pwd`":                               "?",
		"${HOME/x}":                           "?",
		"${}":                                 "?",
		"${HOME":                              "?",
		"$1":                                  "?",
		"cost$":                               "?",
		"${XDG_CONFIG_HOME:-$(echo)}":         "?",
		"~user/.bashrc":                       "~user/.bashrc",
	} {
		got, ok := expand(value, variables)
		if !ok {
			got = "?"
		}
		if got != want {
			t.Errorf("expand(%q) = %q, want %q", value, got, want)
		}
	}
	if _, ok := expand("~/x", map[string]string{}); ok {
		t.Error("a home that is not known")
	}
}

func TestZdotdir(t *testing.T) {
	variables := map[string]string{"HOME": "/home/me", "XDG_CONFIG_HOME": "", "ZDOTDIR": ""}
	for text, want := range map[string]struct {
		directory string
		set, ok   bool
	}{
		"":                                    {},
		"# ZDOTDIR=/x":                        {},
		"echo ZDOTDIR=/x":                     {},
		"ZDOTDIR=$HOME/z":                     {"/home/me/z", true, true},
		"export ZDOTDIR=~/z":                  {"/home/me/z", true, true},
		"typeset -gx ZDOTDIR=\"$HOME/a b\"":   {"/home/me/a b", true, true},
		"[[ -d x ]] && export ZDOTDIR='/q'":   {"/q", true, true},
		"ZDOTDIR=$HOME/a\nZDOTDIR=$ZDOTDIR/b": {"/home/me/a/b", true, true},
		"export ZDOTDIR=${ZDOTDIR:-$HOME/d}":  {"/home/me/d", true, true},
		`: "${ZDOTDIR:=${HOME}/e}"`:           {"/home/me/e", true, true},
		"ZDOTDIR=$UNKNOWN/z":                  {"", true, false},
	} {
		directory, set, ok := zdotdir(text, variables)
		if directory != want.directory || set != want.set || ok != want.ok {
			t.Errorf("zdotdir(%q) = %q %v %v, want %+v", text, directory, set, ok, want)
		}
	}
	// A default leaves a ZDOTDIR that the environment sets.
	if _, set, _ := zdotdir(`: ${ZDOTDIR:=/e}`, map[string]string{"ZDOTDIR": "/set"}); set {
		t.Error("the default replaced ZDOTDIR")
	}
}

func TestTheVersionsThatProgramsPrint(t *testing.T) {
	for text, want := range map[string]string{
		"GNU bash, version 5.2.21(1)-release (x86_64-pc-linux-gnu)\nCopyright": "5.2.21",
		"zsh 5.9 (x86_64-ubuntu-linux-gnu)":                                    "5.9",
		"fish, version 4.0.1":                                                  "4.0.1",
		"0.101.0":                                                              "0.101.0",
		"PowerShell 7.5.0-preview.3":                                           "7.5.0-preview.3",
		"\r\nMicrosoft Windows [版本 10.0.22631.4317]\r\n":                       "10.0.22631.4317",
		"no version":                                                           "",
	} {
		if got := versionIn(text); got != want {
			t.Errorf("versionIn(%q) = %q, want %q", text, got, want)
		}
	}
}
