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

//go:build linux || darwin

package env_test

// The real vfox on real hosts over SSH, which the OpenSSH client of this machine
// reaches: with VFOX_PLUS_TEST_SSH_HOSTS set to destinations separated by commas,
// each of which has the vfox of the tests, as CI sets them up on localhost
// (.github/workflows/mygo.yml). Their server, on this machine, listens on the
// port VFOX_PLUS_TEST_SSH_PORT, accepts the key of VFOX_PLUS_TEST_SSH_KEY and,
// when configured, the password of VFOX_PLUS_TEST_SSH_PASSWORD, and has the key
// that VFOX_PLUS_TEST_SSH_KNOWN_HOSTS lists. The hosts that ask for a password
// are asked once each, for the connection that their commands share. The test
// reads no configuration of ssh but the one that it writes, installs a version
// in the home of each key host, and writes a project in a directory of /tmp, so
// it is for hosts made for it.

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
)

// sshWithConfig runs ssh with the configuration of the test in place of those of
// the user who runs it and of the system.
type sshWithConfig struct{ config string }

func (r sshWithConfig) arguments(executable string, args []string) []string {
	if executable == "ssh" {
		return append([]string{"-F", r.config}, args...)
	}
	return args
}

func (r sshWithConfig) Run(executable string, args []string, options core.ProcessOptions) (core.ProcessOutput, error) {
	return core.OsProcessRunner{}.Run(executable, r.arguments(executable, args), options)
}

func (r sshWithConfig) Start(executable string, args []string, options core.ProcessOptions, listener core.ProcessListener) (core.RunningProcess, error) {
	return core.OsProcessRunner{}.Start(executable, r.arguments(executable, args), options, listener)
}

// sshConfig writes a configuration of ssh that knows the keys of hosts that the
// file knownHosts lists, and no others, and that uses no agent.
func sshConfig(t *testing.T, knownHosts string) string {
	t.Helper()
	config := filepath.Join(t.TempDir(), "config")
	text := "Host *\n  UserKnownHostsFile \"" + knownHosts + "\"\n  GlobalKnownHostsFile /dev/null\n  IdentityAgent none\n"
	if err := os.WriteFile(config, []byte(text), 0o600); err != nil { //nolint:gosec // G703: the configuration of the test.
		t.Fatal(err)
	}
	return config
}

// sshKey makes a key in directory and returns the file that holds it and its
// public half, as a line of known hosts names it.
func sshKey(t *testing.T, directory, name string) (file, public string) {
	t.Helper()
	file = filepath.Join(directory, name)
	generate := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", file) //nolint:gosec // The ssh-keygen of the test.
	if output, err := generate.CombinedOutput(); err != nil {
		t.Fatalf("ssh-keygen: %v: %s", err, output)
	}
	text, err := os.ReadFile(file + ".pub") //nolint:gosec // The key that the test made.
	if err != nil {
		t.Fatal(err)
	}
	fields := strings.Fields(string(text))
	return file, fields[0] + " " + fields[1]
}

func TestSSHHosts(t *testing.T) {
	destinations := os.Getenv("VFOX_PLUS_TEST_SSH_HOSTS")
	if destinations == "" {
		t.Skip("set VFOX_PLUS_TEST_SSH_HOSTS to hosts with vfox to test with a real SSH server")
	}
	port, err := strconv.Atoi(os.Getenv("VFOX_PLUS_TEST_SSH_PORT"))
	key, knownHosts := os.Getenv("VFOX_PLUS_TEST_SSH_KEY"), os.Getenv("VFOX_PLUS_TEST_SSH_KNOWN_HOSTS")
	if err != nil || key == "" || knownHosts == "" {
		t.Fatalf("set VFOX_PLUS_TEST_SSH_PORT, VFOX_PLUS_TEST_SSH_KEY and VFOX_PLUS_TEST_SSH_KNOWN_HOSTS: port %v", err)
	}
	config := sshConfig(t, knownHosts)
	var mu sync.Mutex
	asked := map[string]int{}
	prompts := env.NewSSHAuthPrompts()
	prompts.SetPrompt(func(_ context.Context, question env.SSHAuthPrompt) (string, error) {
		host, prompt := question.Host, question.Text
		mu.Lock()
		asked[host]++
		again := (host == "password" || host == "mfa") && asked[host] > 1
		mu.Unlock()
		if again {
			// A code that is good once, as many are.
			return "", fmt.Errorf("%s asked again: %q", host, prompt)
		}
		lower := strings.ToLower(prompt)
		switch {
		case strings.Contains(lower, "verification") || strings.Contains(lower, "code"):
			return os.Getenv("VFOX_PLUS_TEST_SSH_CODE"), nil
		case strings.Contains(lower, "password"):
			return os.Getenv("VFOX_PLUS_TEST_SSH_PASSWORD"), nil
		default:
			return "", fmt.Errorf("unexpected SSH authentication prompt %q", prompt)
		}
	})
	machine := func(config string) env.Host {
		return env.Host{Runner: sshWithConfig{config}, Environment: hostEnvironment(), OS: runtime.GOOS, SSHAuth: prompts}
	}
	specs := []settings.SSHHost{}
	authOnly := map[string]bool{}
	for i, destination := range strings.Split(destinations, ",") {
		specs = append(specs, settings.SSHHost{
			ID: "ssh:" + strconv.Itoa(i), Name: destination, Destination: destination, Port: port, IdentityFile: key,
		})
	}
	for _, auth := range []struct {
		variable string
		name     string
		identity bool
	}{
		{"VFOX_PLUS_TEST_SSH_PASSWORD_HOST", "password", false},
		{"VFOX_PLUS_TEST_SSH_MFA_HOST", "mfa", true},
	} {
		destination := os.Getenv(auth.variable)
		if destination == "" {
			continue
		}
		identity := ""
		if auth.identity {
			identity = key
		}
		spec := settings.SSHHost{
			ID: "ssh:" + auth.name, Name: auth.name, Destination: destination, Port: port, IdentityFile: identity,
		}
		specs = append(specs, spec)
		authOnly[destination] = true
	}

	for _, spec := range specs {
		t.Run(spec.Destination, func(t *testing.T) {
			ctx := context.Background()
			host := env.NewSSHHost(machine(config), spec)
			t.Cleanup(func() { env.Forget(host) })
			if _, err := host.Connect(ctx); !errors.Is(err, env.ErrNotRunning) {
				t.Errorf("before the user connected: %v", err)
			}
			if err := host.Start(ctx); err != nil {
				t.Fatal(err)
			}
			if !host.Info().Running {
				t.Error("the host that connected does not run")
			}
			connection, err := host.Connect(ctx)
			if err != nil {
				t.Fatal(err)
			}
			home := connection.Environment["HOME"]
			// The hosts run on this machine, whose system they are.
			if connection.Platform.OS != runtime.GOOS || connection.Executable == "" || home == "" || connection.Directory != home {
				t.Fatalf("connection %+v", connection)
			}
			if authOnly[spec.Destination] {
				// More commands than sign in at once, over the one connection.
				var wait sync.WaitGroup
				for range 12 {
					wait.Go(func() {
						output, err := connection.Runner.Run(connection.Executable, []string{"--version"}, core.ProcessOptions{Environment: connection.Environment})
						if err != nil || output.ExitCode != 0 || !strings.Contains(output.Stdout, "vfox version 1.1.0") {
							t.Errorf("authenticated vfox: %+v %v", output, err)
						}
					})
				}
				wait.Wait()
				mu.Lock()
				defer mu.Unlock()
				if asked[spec.Name] != 1 {
					t.Errorf("asked %d times, want once", asked[spec.Name])
				}
				return
			}

			// The project is a directory with a space, which the user of the host may
			// write.
			project, err := os.MkdirTemp("/tmp", "vfox-plus ssh ")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := os.RemoveAll(project); err != nil {
					t.Error(err)
				}
			})
			if err := os.Chmod(project, 0o777); err != nil { //nolint:gosec // The user of the host writes it.
				t.Fatal(err)
			}
			// The server of the SDK runs in a directory that the next host makes anew.
			t.Cleanup(func() { run(t, connection, `rm -rf "$1"`, serverDirectory) })
			exerciseVfox(t, environmentTest{
				connection: connection,
				copy: func(local, inside string) {
					t.Helper()
					scp := exec.Command("scp", "-q", "-B", "-F", config, "-P", strconv.Itoa(port), "-i", key, //nolint:gosec // The scp of the test.
						"-o", "IdentitiesOnly=yes", local, spec.Destination+":"+inside)
					if output, err := scp.CombinedOutput(); err != nil {
						t.Fatalf("scp: %v: %s", err, output)
					}
				},
				project: project, inside: project,
			})
		})
	}

	// A person who closes the prompt is asked once: ssh, which asks for a
	// password up to three times, is ended.
	t.Run("a refused prompt", func(t *testing.T) {
		destination := os.Getenv("VFOX_PLUS_TEST_SSH_PASSWORD_HOST")
		if destination == "" {
			t.Skip("no host with a password")
		}
		var count atomic.Int32
		refusing := env.NewSSHAuthPrompts()
		refusing.SetPrompt(func(context.Context, env.SSHAuthPrompt) (string, error) {
			count.Add(1)
			return "", context.Canceled
		})
		on := machine(config)
		on.SSHAuth = refusing
		host := env.NewSSHHost(on, settings.SSHHost{ID: "ssh:refused", Name: "refused", Destination: destination, Port: port})
		t.Cleanup(func() { env.Forget(host) })
		err := host.Start(context.Background())
		var failure *env.SSHError
		if !errors.As(err, &failure) || failure.Failure != env.SSHAuthentication || count.Load() != 1 {
			t.Errorf("asked %d times: %v", count.Load(), err)
		}
	})

	// Why the computer cannot connect to a host is told apart from what the real
	// ssh says.
	t.Run("failures", func(t *testing.T) {
		directory := t.TempDir()
		stranger, _ := sshKey(t, directory, "stranger")
		_, another := sshKey(t, directory, "another")
		write := func(name, text string) string {
			file := filepath.Join(directory, name)
			if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
			return file
		}
		spec := specs[0]
		_, address, found := strings.Cut(spec.Destination, "@")
		if !found {
			address = spec.Destination
		}
		if port != 22 {
			address = "[" + address + "]:" + strconv.Itoa(port)
		}
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		closed := listener.Addr().(*net.TCPAddr).Port
		if err := listener.Close(); err != nil {
			t.Fatal(err)
		}
		refused, elsewhere := spec, spec
		refused.IdentityFile = stranger
		elsewhere.Port = closed
		for name, c := range map[string]struct {
			config string
			spec   settings.SSHHost
			want   env.SSHFailure
		}{
			"an unknown host key":   {sshConfig(t, write("none", "")), spec, env.SSHUnknownHostKey},
			"a changed host key":    {sshConfig(t, write("changed", address+" "+another+"\n")), spec, env.SSHChangedHostKey},
			"a key that is refused": {config, refused, env.SSHAuthentication},
			"a port that is closed": {config, elsewhere, env.SSHUnreachable},
		} {
			t.Run(name, func(t *testing.T) {
				host := env.NewSSHHost(machine(c.config), c.spec)
				err := host.Start(context.Background())
				var failure *env.SSHError
				if !errors.As(err, &failure) {
					t.Fatalf("got %v", err)
				}
				t.Log(failure)
				if failure.Failure != c.want || !strings.HasSuffix(failure.Command, " "+c.spec.Destination) || host.Info().Running {
					t.Errorf("failure %q, command %q, running %v", failure.Failure, failure.Command, host.Info().Running)
				}
			})
		}
	})
}
