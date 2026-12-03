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

package env

// An SSH server on this machine for the OpenSSH client of each system to sign in
// to, as a host or as a jump host that forwards to one: with a password, with a
// password and a code, or with a key. It runs the commands of sessions with a sh
// of the machine, where it has one; on Windows, whose shell of Git is of a system
// that vfox-plus does not manage, with a uname that says Linux.

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"golang.org/x/crypto/ssh"
)

const (
	testPassword = "test password"
	testCode     = "123456"
)

// testSSHServer is an SSH server of 127.0.0.1.
type testSSHServer struct {
	port int
	// key is its host key, as a line of known hosts names it.
	key string
	// variables are those of the commands that it runs; nil are those of the test.
	variables []string

	mu        sync.Mutex
	attempts  []string
	connected []net.Conn
	running   []*exec.Cmd
}

// serveSSH runs an SSH server that signs the users "password", "mfa", "key" and
// "both" in, "key" with authorized and "both" with authorized and then a
// password, and forwards to forward alone.
func serveSSH(t *testing.T, authorized ssh.PublicKey, forward string) *testSSHServer {
	t.Helper()
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &testSSHServer{
		port:      listener.Addr().(*net.TCPAddr).Port,
		key:       strings.TrimSpace(string(ssh.MarshalAuthorizedKey(signer.PublicKey()))),
		variables: hostVariables(t),
	}
	config := &ssh.ServerConfig{
		PasswordCallback: func(metadata ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
			server.note(fmt.Sprintf("password %s %d", metadata.User(), len(password)))
			if metadata.User() == "password" && string(password) == testPassword {
				return &ssh.Permissions{}, nil
			}
			return nil, errors.New("refused")
		},
		KeyboardInteractiveCallback: func(metadata ssh.ConnMetadata, ask ssh.KeyboardInteractiveChallenge) (*ssh.Permissions, error) {
			if metadata.User() != "mfa" {
				return nil, errors.New("refused")
			}
			answers, err := ask("", "", []string{"Password: ", "Verification code: "}, []bool{false, false})
			if err != nil {
				return nil, err
			}
			lengths := make([]string, len(answers))
			for i, answer := range answers {
				lengths[i] = fmt.Sprint(len(answer))
			}
			server.note("keyboard " + strings.Join(lengths, " "))
			if slices.Equal(answers, []string{testPassword, testCode}) {
				return &ssh.Permissions{}, nil
			}
			return nil, errors.New("refused")
		},
		PublicKeyCallback: func(metadata ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			if authorized == nil || string(key.Marshal()) != string(authorized.Marshal()) {
				return nil, errors.New("refused")
			}
			switch metadata.User() {
			case "key":
				return &ssh.Permissions{}, nil
			case "both":
				return nil, &ssh.PartialSuccessError{Next: ssh.ServerAuthCallbacks{
					PasswordCallback: func(_ ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
						if string(password) == testPassword {
							return &ssh.Permissions{}, nil
						}
						return nil, errors.New("refused")
					},
				}}
			}
			return nil, errors.New("refused")
		},
	}
	config.AddHostKey(signer)
	var served sync.WaitGroup
	served.Go(func() {
		for {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			server.mu.Lock()
			server.connected = append(server.connected, connection)
			server.mu.Unlock()
			served.Go(func() { server.serve(connection, config, forward, &served) })
		}
	})
	t.Cleanup(func() {
		_ = listener.Close()
		server.mu.Lock()
		for _, connection := range server.connected {
			_ = connection.Close()
		}
		for _, command := range server.running {
			_ = command.Process.Kill()
		}
		server.mu.Unlock()
		served.Wait()
	})
	return server
}

func (s *testSSHServer) note(attempt string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.attempts = append(s.attempts, attempt)
}

// seen are the attempts to sign in so far, which it forgets.
func (s *testSSHServer) seen() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	attempts := s.attempts
	s.attempts = nil
	return attempts
}

func (s *testSSHServer) serve(raw net.Conn, config *ssh.ServerConfig, forward string, served *sync.WaitGroup) {
	connection, channels, requests, err := ssh.NewServerConn(raw, config)
	if err != nil {
		_ = raw.Close()
		return
	}
	defer func() { _ = connection.Close() }()
	served.Go(func() { ssh.DiscardRequests(requests) })
	for opened := range channels {
		switch opened.ChannelType() {
		case "direct-tcpip":
			var to struct {
				Host   string
				Port   uint32
				Origin string
				From   uint32
			}
			if err := ssh.Unmarshal(opened.ExtraData(), &to); err != nil || fmt.Sprintf("%s:%d", to.Host, to.Port) != forward {
				_ = opened.Reject(ssh.Prohibited, "not forwarded")
				continue
			}
			target, err := net.Dial("tcp", forward)
			if err != nil {
				_ = opened.Reject(ssh.ConnectionFailed, err.Error())
				continue
			}
			channel, channelRequests, err := opened.Accept()
			if err != nil {
				_ = target.Close()
				continue
			}
			served.Go(func() { ssh.DiscardRequests(channelRequests) })
			served.Go(func() { _, _ = io.Copy(channel, target); _ = channel.Close() })
			served.Go(func() { _, _ = io.Copy(target, channel); _ = target.Close() })
		case "session":
			channel, channelRequests, err := opened.Accept()
			if err != nil {
				continue
			}
			served.Go(func() {
				for request := range channelRequests {
					var command struct{ Line string }
					if request.Type != "exec" || ssh.Unmarshal(request.Payload, &command) != nil {
						_ = request.Reply(false, nil)
						continue
					}
					_ = request.Reply(true, nil)
					served.Go(func() { s.run(channel, command.Line) })
				}
			})
		default:
			_ = opened.Reject(ssh.UnknownChannelType, "not served")
		}
	}
}

// run runs line as the login shell of a user of the host would, and ends the
// session of channel with how it ended.
func (s *testSSHServer) run(channel ssh.Channel, line string) {
	status := 127
	if shell := testShell(); shell != "" {
		arguments, done, err := shellArguments(line)
		defer done()
		command := exec.Command(shell, arguments...) //nolint:gosec // The commands of the application under test.
		command.Stdout, command.Stderr, command.Env = channel, channel.Stderr(), s.variables
		var stdin io.WriteCloser
		if err == nil {
			stdin, err = command.StdinPipe()
		}
		if err == nil {
			err = command.Start()
		}
		if err == nil {
			s.mu.Lock()
			s.running = append(s.running, command)
			s.mu.Unlock()
			go func() { _, _ = io.Copy(stdin, channel); _ = stdin.Close() }()
			err = command.Wait()
		}
		var exit *exec.ExitError
		switch {
		case err == nil:
			status = 0
		case errors.As(err, &exit) && exit.ExitCode() >= 0:
			status = exit.ExitCode()
		default:
			status = 255
		}
	}
	// The status goes before the end of the output: ssh, which has no input
	// left, may close the session as soon as the output ends, which
	// x/crypto/ssh answers at once, so that nothing more of the session would
	// go, and ssh would exit with 255.
	_, _ = channel.SendRequest("exit-status", false, ssh.Marshal(struct{ Status uint32 }{uint32(status)})) //nolint:gosec // An exit status.
	_ = channel.CloseWrite()
	_ = channel.Close()
}

// shellArguments are the arguments that have sh run line, and what removes the
// file that it may leave. On Windows the shell reads the line from a file: the
// shell of Git splits the command line of a program of Windows in its own way.
func shellArguments(line string) ([]string, func(), error) {
	if runtime.GOOS != "windows" {
		return []string{"-c", line}, func() {}, nil
	}
	script, err := os.CreateTemp("", "vfox-plus-test-line-*")
	if err != nil {
		return nil, func() {}, err
	}
	_, err = script.WriteString(line + "\n")
	return []string{filepath.ToSlash(script.Name())}, func() { _ = os.Remove(script.Name()) }, errors.Join(err, script.Close())
}

// testShell is a POSIX shell of the machine, which runs the commands of a test
// server: that of Git on Windows, empty without one.
func testShell() string {
	if runtime.GOOS != "windows" {
		return "/bin/sh"
	}
	if programs := os.Getenv("ProgramFiles"); programs != "" {
		shell := filepath.Join(programs, "Git", "usr", "bin", "sh.exe")
		if _, err := os.Stat(shell); err == nil { //nolint:gosec // G703: the folder of Git of Windows.
			return shell
		}
	}
	return ""
}

// hostVariables are the variables of the commands of a test server: on Windows,
// with a uname that says Linux and the programs of Git first on the PATH.
func hostVariables(t *testing.T) []string {
	t.Helper()
	if runtime.GOOS != "windows" || testShell() == "" {
		return nil
	}
	directory := t.TempDir()
	uname := "#!/bin/sh\ncase $1 in -m) echo x86_64 ;; *) echo Linux ;; esac\n"
	if err := os.WriteFile(filepath.Join(directory, "uname"), []byte(uname), 0o700); err != nil { //nolint:gosec // A stand-in.
		t.Fatal(err)
	}
	return append(os.Environ(), "PATH="+strings.Join([]string{directory, filepath.Dir(testShell()), os.Getenv("PATH")}, ";"))
}
