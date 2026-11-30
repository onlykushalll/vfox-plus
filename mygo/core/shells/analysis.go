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

// Whether each family of shells activates vfox, by the startup files that it
// reads.

package shells

import (
	"slices"
	"strings"
)

// loadRC is the line that has a login shell of Bash load ~/.bashrc, as Git for
// Windows writes it.
const loadRC = "test -f ~/.bashrc && . ~/.bashrc"

// sourceDepth is how deep the files that a startup file reads are followed.
const sourceDepth = 3

// finder looks into the startup files of the shells of one machine.
type finder struct {
	files *startupFiles
	// join joins the elements of a path of the machine.
	join func(elements ...string) string
	// windows reports that the paths are of Windows, which Git Bash may write as
	// MSYS does, /c/Users for C:\Users, and which tell no case apart.
	windows bool
}

// resolve is the file that a startup file means by target, a path as it writes
// it, relative to home.
func (f *finder) resolve(target, home string) string {
	if f.windows {
		// /c/Users/me of MSYS is C:\Users\me.
		if len(target) >= 2 && target[0] == '/' && isLetter(target[1]) && (len(target) == 2 || target[2] == '/') {
			target = strings.ToUpper(target[1:2]) + ":" + target[2:]
		}
		target = strings.ReplaceAll(target, "/", `\`)
		if (len(target) >= 2 && target[1] == ':') || strings.HasPrefix(target, `\\`) {
			return f.join(target)
		}
		return f.join(home, target)
	}
	if strings.HasPrefix(target, "/") {
		return f.join(target)
	}
	return f.join(home, target)
}

// same reports whether two paths name the same file.
func (f *finder) same(a, b string) bool {
	if f.windows {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// below reports whether path is in directory.
func (f *finder) below(path, directory string) bool {
	separator := "/"
	if f.windows {
		separator = `\`
		path, directory = strings.ToLower(path), strings.ToLower(directory)
	}
	return strings.HasPrefix(path, strings.TrimSuffix(directory, separator)+separator)
}

func isLetter(c byte) bool { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }

// chain reads start and the files of the home that it reads in turn, with the
// syntax of posix shells, sourceDepth deep. loads reports whether one of them
// reads target, or may do so with a command whose file cannot be told; target
// itself is not followed.
func (f *finder) chain(start, home, target string, variables map[string]string) (read []startupFile, loads bool) {
	seen := []string{start}
	var follow func(path string, depth int)
	follow = func(path string, depth int) {
		file := f.files.read(path)
		read = append(read, file)
		if !file.exists || file.err != nil {
			return
		}
		unresolved, mentions := false, false
		for _, line := range posix.lines(file.text) {
			mentions = mentions || strings.Contains(line, "bashrc")
			for _, written := range sourced(line) {
				value, ok := expand(written, variables)
				if !ok {
					unresolved = true
					continue
				}
				included := f.resolve(value, home)
				if target != "" && f.same(included, target) {
					loads = true
					continue
				}
				if depth < sourceDepth && f.below(included, home) && !slices.ContainsFunc(seen, func(s string) bool { return f.same(s, included) }) {
					seen = append(seen, included)
					follow(included, depth+1)
				}
			}
		}
		// A loop over files, such as `for f in ~/.{path,bashrc}; do . "$f"`.
		loads = loads || (target != "" && unresolved && mentions)
	}
	follow(start, 0)
	return read, loads
}

// readAll reads the files at paths.
func (f *finder) readAll(paths ...string) []startupFile {
	read := make([]startupFile, len(paths))
	for i, path := range paths {
		read[i] = f.files.read(path)
	}
	return read
}

// activating is the first of the files that activates vfox in the shell that vfox
// calls shell, or empty.
func activating(shell string, files []startupFile) string {
	for _, file := range files {
		if file.exists && file.err == nil && activates(shell, file.text) {
			return file.path
		}
	}
	return ""
}

// settle gives shell its state: activatedIn is the file that activates vfox, if
// one does, and files are those that could. A shell is active when a file
// activates vfox and nothing is in the way, unknown when none does but one that
// may cannot be read, and inactive otherwise.
func settle(shell *Shell, activatedIn string, files []startupFile) {
	shell.ActivatedIn = activatedIn
	switch {
	case activatedIn != "" && !shell.Blocked():
		shell.State = StateActive
		return
	case activatedIn == "":
		for _, file := range files {
			if file.err != nil {
				shell.Notes = append(shell.Notes, Note{Kind: NoteUnreadable, File: file.path, Value: file.err.Error()})
				shell.State = StateUnknown
				return
			}
		}
	}
	shell.State = StateInactive
}

// bashFiles are where the startup files of a Bash are.
type bashFiles struct {
	home      string
	variables map[string]string
	// system are the files of the system that the shell reads besides those of
	// the user.
	system []string
	// login reports that terminals start the shell as a login shell, which reads
	// ~/.bashrc only when the login file loads it; without a login file, loads
	// says whether ~/.bashrc is loaded all the same.
	login, loads bool
}

// bash says whether vfox is activated in a Bash, whose line goes into
// ~/.bashrc. A login shell reads the first of ~/.bash_profile, ~/.bash_login and
// ~/.profile that there is, and ~/.bashrc only as that file has it.
func (f *finder) bash(shell *Shell, files bashFiles) {
	rc := f.join(files.home, ".bashrc")
	shell.File = rc
	read, _ := f.chain(rc, files.home, "", files.variables)
	system := f.readAll(files.system...)
	inRC := activating(shell.VfoxShell, read)
	inSystem := activating(shell.VfoxShell, system)
	all := append(read, system...)
	reached, loginFile, inLogin := true, "", ""
	if files.login {
		for _, name := range []string{".bash_profile", ".bash_login", ".profile"} {
			if path := f.join(files.home, name); f.files.read(path).exists {
				loginFile = path
				break
			}
		}
		if loginFile == "" {
			reached = files.loads
		} else {
			login, loads := f.chain(loginFile, files.home, rc, files.variables)
			reached, inLogin = loads, activating(shell.VfoxShell, login)
			all = append(all, login...)
			// A login file that cannot be read may well load ~/.bashrc.
			reached = reached || login[0].err != nil
		}
	}
	switch {
	case inLogin != "":
		settle(shell, inLogin, all)
	case inSystem != "":
		settle(shell, inSystem, all)
	case reached:
		settle(shell, inRC, all)
	default:
		if loginFile == "" {
			loginFile = f.join(files.home, ".bash_profile")
		}
		shell.Notes = append(shell.Notes, Note{Kind: NoteLoginFile, File: loginFile, Command: loadRC})
		settle(shell, inRC, all)
	}
}

// zshFiles are where the startup files of a Zsh are.
type zshFiles struct {
	home      string
	variables map[string]string
	system    []string
	login     bool
}

// zsh says whether vfox is activated in a Zsh, whose line goes into .zshrc in
// ZDOTDIR, or else in the home. .zshenv may set ZDOTDIR.
func (f *finder) zsh(shell *Shell, files zshFiles) {
	directory := files.variables["ZDOTDIR"]
	if directory == "" {
		directory = files.home
	}
	environment := f.files.read(f.join(directory, ".zshenv"))
	if environment.exists && environment.err == nil {
		if named, set, ok := zdotdir(environment.text, files.variables); set {
			switch {
			case !ok:
				shell.State = StateUnknown
				shell.Notes = append(shell.Notes, Note{Kind: NoteZDotDir, File: environment.path})
				return
			case named == "":
				directory = files.home
			default:
				directory = f.resolve(named, files.home)
			}
		}
	}
	variables := withVariable(files.variables, "ZDOTDIR", directory)
	shell.File = f.join(directory, ".zshrc")
	read, _ := f.chain(shell.File, files.home, "", variables)
	read = append(read, environment)
	if files.login {
		read = append(read, f.readAll(f.join(directory, ".zprofile"), f.join(directory, ".zlogin"))...)
	}
	read = append(read, f.readAll(files.system...)...)
	settle(shell, activating(shell.VfoxShell, read), read)
}

// fish says whether vfox is activated in fish, whose line goes into config.fish
// in configuration/fish. fish also reads the .fish files of conf.d, of the user
// and of the system.
func (f *finder) fish(shell *Shell, configuration, home string, variables map[string]string) {
	shell.File = f.join(configuration, "fish", "config.fish")
	read, _ := f.chain(shell.File, home, "", variables)
	read = append(read, f.readAll("/etc/fish/config.fish")...)
	for _, directory := range []string{f.join(configuration, "fish", "conf.d"), "/etc/fish/conf.d"} {
		for _, name := range slices.Sorted(slices.Values(f.files.listed(directory))) {
			if strings.HasSuffix(name, ".fish") {
				read = append(read, f.files.read(f.join(directory, name)))
			}
		}
	}
	settle(shell, activating(shell.VfoxShell, read), read)
}

// powerShell says whether vfox is activated in a PowerShell with the profiles
// that it reads, the one of the user for its host first, which takes the line;
// without that one, empty, it cannot be told. The execution policy, empty where it
// is not known, may keep all of them from running.
func (f *finder) powerShell(shell *Shell, profiles []string, policy string) {
	if len(profiles) == 0 || profiles[0] == "" {
		shell.State = StateUnknown
		return
	}
	shell.File = profiles[0]
	read := f.readAll(slices.DeleteFunc(slices.Clone(profiles), func(p string) bool { return p == "" })...)
	if strings.EqualFold(policy, "Restricted") || strings.EqualFold(policy, "AllSigned") {
		shell.Notes = append(shell.Notes, Note{
			Kind: NoteExecutionPolicy, Value: policy,
			Command: "Set-ExecutionPolicy -ExecutionPolicy RemoteSigned -Scope CurrentUser",
		})
	}
	settle(shell, activating(shell.VfoxShell, read), read)
}

// nushell says whether vfox is activated in a Nushell that keeps its
// configuration in directory, with config.nu at config.
func (f *finder) nushell(shell *Shell, directory, config string) {
	shell.File = config
	read := f.readAll(config, f.join(directory, "env.nu"))
	script := f.files.read(f.join(directory, "vfox.nu"))
	for _, file := range read {
		if !file.exists || file.err != nil {
			continue
		}
		source, found := nushellActivation(file.text)
		if !found {
			continue
		}
		if besideConfiguration(source) && !script.exists {
			shell.Notes = append(shell.Notes, Note{Kind: NoteScriptMissing, File: script.path})
		}
		settle(shell, file.path, read)
		return
	}
	// Nushell reads the scripts of its autoload folder by itself.
	if autoload := f.files.read(f.join(directory, "autoload", "vfox.nu")); autoload.exists {
		settle(shell, autoload.path, read)
		return
	}
	settle(shell, "", read)
}
