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

//go:build !windows

package env

// A stand-in for the OpenSSH client, which the test binary becomes: it reads the
// options as ssh does, and has a login shell of this machine run the command, as
// an SSH server has the login shell of the user run it. It shares a connection as
// ssh does: the one that holds it listens on the socket of its ControlPath, which
// the others connect to, and which sign in no more.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"

	core "github.com/version-fox/vfox-plus/mygo/core"
)

const (
	// fakeSSHVariable makes the test binary the stand-in.
	fakeSSHVariable = "VFOX_PLUS_FAKE_SSH"
	// fakeSSHShell is the login shell of the host, a command and its option that
	// takes a command line, separated by spaces; empty reads the command as every
	// login shell would (see strictShell).
	fakeSSHShell = "VFOX_PLUS_FAKE_SSH_SHELL"
	// fakeSSHLog, when set, is a file that gets the arguments of each call.
	fakeSSHLog = "VFOX_PLUS_FAKE_SSH_LOG"
	// fakeSSHVersion, when set, is the version that the stand-in says it is.
	fakeSSHVersion = "VFOX_PLUS_FAKE_SSH_VERSION"
)

func init() {
	standInForSSH = func() {
		if os.Getenv(fakeSSHVariable) != "" {
			// Not os.Exit, which has a binary of a run that measures coverage say, on
			// the standard error that the tests read, that it has nowhere to write it.
			syscall.Exit(fakeSSH(os.Args[1:]))
		}
	}
}

// fakeSSHRunner runs ssh as the stand-in, and every other program as it is.
type fakeSSHRunner struct{ shell, log, version string }

func (r fakeSSHRunner) rewrite(executable string, options core.ProcessOptions) (string, core.ProcessOptions) {
	// The ssh of a computer of Windows is ssh.exe, which starts in C:\.
	if executable == "ssh.exe" {
		executable, options.WorkingDirectory = "ssh", "/"
	}
	if executable != "ssh" {
		return executable, options
	}
	environment := maps.Clone(options.Environment)
	environment[fakeSSHVariable], environment[fakeSSHShell], environment[fakeSSHLog] = "1", r.shell, r.log
	environment[fakeSSHVersion] = r.version
	// The application executable stands in for ssh here. It must not mistake
	// that process for the askpass child; fakeSSHAskpass sets the marker on its
	// own child environment below.
	delete(environment, sshAskpassModeEnv)
	// A stand-in that the race detector watches ends at once.
	environment["GORACE"] = "atexit_sleep_ms=0"
	options.Environment = environment
	binary, err := os.Executable()
	if err != nil {
		panic(err)
	}
	return binary, options
}

func (r fakeSSHRunner) Run(executable string, args []string, options core.ProcessOptions) (core.ProcessOutput, error) {
	executable, options = r.rewrite(executable, options)
	return core.OsProcessRunner{}.Run(executable, args, options)
}

func (r fakeSSHRunner) Start(executable string, args []string, options core.ProcessOptions, listener core.ProcessListener) (core.RunningProcess, error) {
	executable, options = r.rewrite(executable, options)
	return core.OsProcessRunner{}.Start(executable, args, options, listener)
}

// fakeSSH is ssh with the arguments args.
func fakeSSH(args []string) int {
	if log := os.Getenv(fakeSSHLog); log != "" {
		line, _ := json.Marshal(args)
		file, err := os.OpenFile(log, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600) //nolint:gosec // The log of the test.
		if err == nil {
			_, _ = file.Write(append(line, '\n'))
			_ = file.Close()
		}
	}
	destination := ""
	var command []string
	configured := false
	options := map[string]string{}
	for i := 0; i < len(args) && destination == ""; i++ {
		switch args[i] {
		case "-T", "-x", "-a":
		case "-G":
			configured = true
		case "-V":
			version := os.Getenv(fakeSSHVersion)
			if version == "" {
				version = "OpenSSH_9.9p1"
			}
			fmt.Fprintf(os.Stderr, "%s, OpenSSL 3\n", version)
			return 0
		case "-o":
			i++
			name, value, _ := strings.Cut(args[i], "=")
			if _, set := options[name]; !set {
				options[name] = value
			}
		case "-p", "-i":
			i++
		case "--":
			destination, command = args[i+1], args[i+2:]
		default:
			fmt.Fprintf(os.Stderr, "unknown option %q\r\n", args[i])
			return 255
		}
	}
	if destination == "" {
		fmt.Fprint(os.Stderr, "usage: ssh destination command\r\n")
		return 255
	}
	line := strings.Join(command, " ")
	host := destination[strings.LastIndexByte(destination, '@')+1:]
	// A host whose name starts so is shared by the configuration.
	name, own := strings.CutPrefix(host, "own.")
	if configured {
		fmt.Printf("hostname %s\ncontrolmaster false\ncontrolpersist no\n", host)
		if own {
			fmt.Println("controlpath /home/me/.ssh/control-%C")
		}
		return 0
	}
	fail := func(code int, lines ...string) int {
		for _, one := range lines {
			fmt.Fprintf(os.Stderr, "%s\r\n", one)
		}
		return code
	}
	// A command over a shared connection ends with it, as ssh ends one.
	var shared net.Conn
	if socket := options["ControlPath"]; socket != "" && options["ControlMaster"] == "no" {
		if connection, err := net.Dial("unix", socket); err == nil {
			// Closed when the process ends, which ends it for the holder.
			shared = connection
			name = ""
		}
	}
	switch name {
	case "auth.test":
		return fail(255, destination+": Permission denied (publickey,password).")
	case "unknown.test":
		return fail(255, "No ED25519 host key is known for unknown.test and you have requested strict checking.",
			"Host key verification failed.")
	case "changed.test":
		return fail(255, "@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@",
			"@    WARNING: REMOTE HOST IDENTIFICATION HAS CHANGED!     @", "IT IS POSSIBLE THAT SOMEONE IS DOING SOMETHING NASTY!",
			"Offending ED25519 key in /home/me/.ssh/known_hosts:3",
			"Host key for changed.test has changed and you have requested strict checking.", "Host key verification failed.")
	case "unreachable.test":
		return fail(255, "ssh: connect to host unreachable.test port 22: Connection refused")
	case "silent.test":
		return 255
	case "mfa.test":
		for _, challenge := range []struct{ prompt, answer string }{
			{"Password:", "test-password"}, {"Verification code:", "123456"},
		} {
			answer, err := fakeSSHAskpass(challenge.prompt)
			if err != nil || answer != challenge.answer {
				return fail(255, "Permission denied (keyboard-interactive).")
			}
		}
	case "windows.test":
		if line == "cmd /c ver" {
			fmt.Print("\r\nMicrosoft Windows [Version 10.0.26100.1]\r\n")
			return 0
		}
		return fail(1, "'sh' is not recognized as an internal or external command,", "operable program or batch file.")
	case "appliance.test":
		return fail(1, "% Unknown command or computer name, or unable to find computer address")
	case "noisy.test":
		// What the startup files of the login shell print, without ending the line.
		fmt.Print("Welcome to noisy.test")
		fmt.Fprint(os.Stderr, "a warning of a startup file")
	}
	var words []string
	if shell := os.Getenv(fakeSSHShell); shell != "" {
		words = append(strings.Fields(shell), line)
	} else {
		var err error
		if words, err = strictShell(line); err != nil {
			return fail(1, "login shell: "+err.Error())
		}
	}
	if socket := options["ControlPath"]; socket != "" && options["ControlMaster"] == "yes" {
		held, err := holdFakeConnection(socket)
		if err != nil {
			return fail(255, "unix_listener: "+err.Error())
		}
		defer held()
	}
	child := exec.Command(words[0], words[1:]...) //nolint:gosec // The commands of the tests.
	child.Env = slices.DeleteFunc(os.Environ(), func(entry string) bool {
		return strings.HasPrefix(entry, "VFOX_PLUS_FAKE_SSH") || strings.HasPrefix(entry, "SSH_ASKPASS") ||
			strings.HasPrefix(entry, sshAskpassModeEnv) || strings.HasPrefix(entry, sshAskpassInfoFileEnv)
	})
	if home := os.Getenv("HOME"); home != "" {
		child.Dir = home
	}
	// The streams go through the stand-in, so that ending it closes them, while
	// what runs on the host goes on, as behind a real ssh.
	child.Stdin = struct{ io.Reader }{os.Stdin}
	child.Stdout = struct{ io.Writer }{os.Stdout}
	child.Stderr = struct{ io.Writer }{os.Stderr}
	err := child.Start()
	if err == nil {
		if shared != nil {
			go func() {
				_, _ = io.Copy(io.Discard, shared)
				_ = child.Process.Kill()
				syscall.Exit(255)
			}()
		}
		err = child.Wait()
	}
	var exit *exec.ExitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &exit):
		if exit.ExitCode() < 0 {
			// A server tells of a command that a signal ended, and ssh exits so.
			return 255
		}
		return exit.ExitCode()
	}
	return fail(127, err.Error())
}

// holdFakeConnection listens on socket for the commands that share the
// connection, and writes the process that holds it next to it. The result ends
// the connection once the commands that use it have ended.
func holdFakeConnection(socket string) (func(), error) {
	listener, err := net.Listen("unix", socket)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(socket+".pid", []byte(strconv.Itoa(os.Getpid())), 0o600); err != nil {
		return nil, err
	}
	var users sync.WaitGroup
	go func() {
		for {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			users.Go(func() {
				_, _ = io.Copy(io.Discard, connection)
				_ = connection.Close()
			})
		}
	}()
	return func() {
		users.Wait()
		_ = listener.Close()
		_ = os.Remove(socket + ".pid")
	}, nil
}

func fakeSSHAskpass(prompt string) (string, error) {
	command := exec.Command(os.Getenv("SSH_ASKPASS"), prompt) //nolint:gosec // The helper is the executable configured for this test.
	command.Env = slices.DeleteFunc(os.Environ(), func(entry string) bool { return strings.HasPrefix(entry, fakeSSHVariable) })
	command.Env = append(command.Env, sshAskpassModeEnv+"=1")
	answer, err := command.Output()
	return strings.TrimSuffix(string(answer), "\n"), err
}

// strictShell splits command as every login shell does: sh, bash, zsh, fish and
// csh read words of letters, digits and a few marks, and quoted text without the
// characters that one of them reads there, in the same way, and refuse a long
// word. Anything else is an error.
func strictShell(command string) ([]string, error) {
	var words []string
	var word strings.Builder
	started := false
	finish := func() error {
		if !started {
			return nil
		}
		if word.Len() > 1024 {
			return errors.New("word too long")
		}
		words = append(words, word.String())
		word.Reset()
		started = false
		return nil
	}
	for i := 0; i < len(command); i++ {
		switch c := command[i]; {
		case c == ' ':
			if err := finish(); err != nil {
				return nil, err
			}
		case c == '\'':
			end := strings.IndexByte(command[i+1:], '\'')
			if end < 0 {
				return nil, errors.New("unmatched quote")
			}
			quoted := command[i+1 : i+1+end]
			// csh reads `!` and a line break within quotes, and fish a backslash
			// before another or before the quote that ends.
			if strings.ContainsFunc(quoted, func(r rune) bool { return r < 0x20 || r >= 0x7f || r == '!' }) ||
				strings.Contains(quoted, `\\`) || strings.HasSuffix(quoted, `\`) {
				return nil, fmt.Errorf("a quoted word that shells read differently: %q", quoted)
			}
			word.WriteString(quoted)
			started = true
			i += end + 1
		case c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("-_./", c) >= 0:
			word.WriteByte(c)
			started = true
		default:
			return nil, fmt.Errorf("a character that shells read differently: %q", c)
		}
	}
	if err := finish(); err != nil {
		return nil, err
	}
	if len(words) == 0 {
		return nil, errors.New("no command")
	}
	return words, nil
}
