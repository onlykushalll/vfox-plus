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

// SSH hosts against the stand-in for ssh (ssh_fake_test.go), which runs what is
// run on them on this machine.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/profile"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
)

// loginShells are the login shells that stand for those of a host: one that reads
// only what every shell reads the same way (see strictShell), and those of this
// machine.
func loginShells() map[string]string {
	found := map[string]string{"strict": ""}
	for name, options := range map[string]string{"bash": "-c", "dash": "-c", "zsh": "-c", "fish": "-c", "tcsh": "-c", "csh": "-c", "busybox": "sh -c"} {
		if path, err := exec.LookPath(name); err == nil && !strings.ContainsAny(path, " ") {
			found[name] = path + " " + options
		}
	}
	return found
}

// sshTransports are the transports of SSH hosts with each of the login shells,
// whose commands get the variables of environment, and a home of their own.
func sshTransports(t *testing.T, environment map[string]string) map[string]transport {
	t.Helper()
	found := map[string]transport{}
	for name, shell := range loginShells() {
		own := maps.Clone(environment)
		own["HOME"] = t.TempDir()
		host := NewSSHHost(Host{Runner: fakeSSHRunner{shell: shell}, Environment: own, OS: "linux"},
			settings.SSHHost{ID: "ssh:test", Name: "test", Destination: "me@ok.test"}).(*sshHost)
		through := host.transport()
		// The tests change the variables of the transport, which are those of
		// the commands too: the stand-in passes them on.
		found["ssh-"+name] = through
	}
	return found
}

// sshMachine is the machine of the application with the stand-in for ssh, and the
// home of the user of the hosts.
type sshMachine struct {
	t       *testing.T
	home    string
	log     string
	shell   string
	version string
	// os is that of the machine of the application.
	os      string
	prompts *SSHAuthPrompts
}

func newSSHMachine(t *testing.T) *sshMachine {
	t.Helper()
	m := &sshMachine{t: t, home: t.TempDir(), log: filepath.Join(t.TempDir(), "calls"), os: "linux", prompts: NewSSHAuthPrompts()}
	bin := filepath.Join(m.home, ".local", "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "vfox"), []byte("#!/bin/sh\necho 'vfox version 1.1.0'\n"), 0o700); err != nil { //nolint:gosec // A stand-in.
		t.Fatal(err)
	}
	return m
}

func (m *sshMachine) host() Host {
	environment := map[string]string{"HOME": m.home, "PATH": filepath.Join(m.home, ".local", "bin") + ":/usr/bin:/bin"}
	return Host{Runner: fakeSSHRunner{shell: m.shell, log: m.log, version: m.version}, OS: m.os, Environment: environment, SSHAuth: m.prompts}
}

func (m *sshMachine) add(destination string, change ...func(*settings.SSHHost)) Environment {
	spec := settings.SSHHost{ID: "ssh:0123456789ab", Name: "Build box", Destination: destination}
	for _, c := range change {
		c(&spec)
	}
	host := NewSSHHost(m.host(), spec)
	m.t.Cleanup(func() { Release(host) })
	return host
}

// calls are the arguments of the calls of ssh so far.
func (m *sshMachine) calls() [][]string {
	m.t.Helper()
	content, err := os.ReadFile(m.log)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		m.t.Fatal(err)
	}
	var calls [][]string
	for _, line := range strings.Split(strings.TrimSpace(string(content)), "\n") {
		var args []string
		if err := json.Unmarshal([]byte(line), &args); err != nil {
			m.t.Fatal(err)
		}
		calls = append(calls, args)
	}
	return calls
}

func TestAnSSHHostIsReachedOnlyOnceTheUserConnects(t *testing.T) {
	m := newSSHMachine(t)
	host := m.add("me@ok.test", func(h *settings.SSHHost) { h.Port, h.IdentityFile = 2222, "/keys/my key" })
	want := Info{
		ID: "ssh:0123456789ab", Kind: KindSSH, Name: "Build box", Detail: "me@ok.test:2222",
		Instance: "me@ok.test\n2222\n/keys/my key",
	}
	if got := host.Info(); !reflect.DeepEqual(got, want) {
		t.Fatalf("info %+v", got)
	}
	if _, err := host.Connect(context.Background()); !errors.Is(err, ErrNotRunning) {
		t.Errorf("before connecting: %v", err)
	}
	if calls := m.calls(); len(calls) != 0 {
		t.Fatalf("ssh ran before the user connected: %q", calls)
	}
	if err := host.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !host.Info().Running {
		t.Error("a connected host runs")
	}
	connection, err := host.Connect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if connection.Platform.OS != runtime.GOOS || connection.Executable != filepath.Join(m.home, ".local", "bin", "vfox") ||
		connection.Directory != m.home || connection.TargetPath != nil || connection.Foreign != nil {
		t.Errorf("connection %+v", connection)
	}
	// The remote command sees none of the local askpass-helper configuration.
	output, err := connection.Runner.Run("sh", []string{"-c", `echo "${SSH_ASKPASS-none} ${SSH_ASKPASS_REQUIRE-unset}"`}, core.ProcessOptions{})
	if err != nil || output.Stdout != "none unset\n" {
		t.Errorf("%q %v", output.Stdout, err)
	}
	output, err = connection.Runner.Run(connection.Executable, nil, core.ProcessOptions{Environment: connection.Environment})
	if err != nil || output.Stdout != "vfox version 1.1.0\n" || output.Stderr != "" {
		t.Errorf("%+v %v", output, err)
	}
	// Every call can ask the local UI for authentication, checks the key of the
	// host, runs the command only and ends the options before the destination.
	// After a look at the configuration, one holds the connection that the others
	// use.
	options := []string{
		"-T", "-x", "-a", "-o", "BatchMode=no", "-o", "ConnectTimeout=10", "-o", "ServerAliveInterval=15",
		"-o", "ServerAliveCountMax=3", "-o", "StrictHostKeyChecking=yes", "-o", "LogLevel=INFO", "-o", "RemoteCommand=none",
		"-o", "ClearAllForwardings=yes", "-o", "PermitLocalCommand=no", "-p", "2222", "-i", "/keys/my key", "-o", "IdentitiesOnly=yes",
		"--", "me@ok.test",
	}
	calls := m.calls()
	if len(calls) < 3 || !slices.Equal(calls[0], append([]string{"-G"}, options...)) {
		t.Fatalf("calls %q", calls)
	}
	socket, found := strings.CutPrefix(calls[1][5], "ControlPath=")
	if !found || !slices.Equal(calls[1][:5], []string{"-o", "ControlMaster=yes", "-o", "ControlPersist=no", "-o"}) {
		t.Fatalf("the call that holds the connection %q", calls[1])
	}
	shared := append([]string{"-o", "ControlMaster=no", "-o", "ControlPath=" + socket}, options...)
	for i, call := range calls[1:] {
		before := shared
		if i == 0 {
			before = append(slices.Clone(calls[1][:6]), options...)
		}
		if len(call) != len(before)+1 || !slices.Equal(call[:len(before)], before) || !strings.HasPrefix(call[len(before)], "sh -c ") {
			t.Errorf("call %q", call)
		}
		for _, argument := range call {
			if strings.Contains(argument, "StrictHostKeyChecking=no") {
				t.Errorf("host keys are checked: %q", call)
			}
		}
	}
	// The socket is in a directory of the user only.
	if info, err := os.Stat(filepath.Dir(socket)); err != nil || info.Mode().Perm() != 0o700 || len(socket) > maxSocketPath {
		t.Errorf("the socket %q: %v %v", socket, info, err)
	}
	Forget(host)
}

func TestAnSSHHostCanAnswerAPasswordAndASecondFactor(t *testing.T) {
	m := newSSHMachine(t)
	var prompts []string
	m.prompts.SetPrompt(func(_ context.Context, question SSHAuthPrompt) (string, error) {
		if question.Host != "Build box" || question.Kind != SSHAuthSecret {
			t.Errorf("the UI prompt names %q: %q", question.Host, question.Kind)
		}
		prompt := question.Text
		prompts = append(prompts, prompt)
		switch prompt {
		case "Password:":
			return "test-password", nil
		case "Verification code:":
			return "123456", nil
		default:
			return "", fmt.Errorf("unexpected authentication prompt %q", prompt)
		}
	})

	host := m.add("me@mfa.test")
	t.Cleanup(func() { Forget(host) })
	if err := host.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	// The commands that follow use the connection, which asks no more.
	connection, err := host.Connect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var wait sync.WaitGroup
	for range 2 * sshSlots {
		wait.Go(func() {
			if output, err := connection.Runner.Run(connection.Executable, nil, core.ProcessOptions{}); err != nil || output.ExitCode != 0 {
				t.Errorf("%+v %v", output, err)
			}
		})
	}
	wait.Wait()
	if len(prompts) != 2 || prompts[0] != "Password:" || prompts[1] != "Verification code:" {
		t.Fatalf("prompts = %q", prompts)
	}
	if calls := fmt.Sprint(m.calls()); strings.Contains(calls, "test-password") || strings.Contains(calls, "123456") {
		t.Errorf("authentication answers appear in SSH arguments: %s", calls)
	}
}

func TestAnSSHHostWithoutOptionsOfItsOwn(t *testing.T) {
	m := newSSHMachine(t)
	if err := m.add("ok.test").Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	call := m.calls()[0]
	for _, option := range []string{"-p", "-i", "IdentitiesOnly=yes"} {
		if slices.Contains(call, option) {
			t.Errorf("%s is of a host that names it: %q", option, call)
		}
	}
}

// What the startup files of the login shell print is not the output of a command.
func TestTheOutputOfAHostStartsAtItsMarker(t *testing.T) {
	m := newSSHMachine(t)
	host := m.add("noisy.test")
	if err := host.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	connection, err := host.Connect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	output, err := connection.Runner.Run("sh", []string{"-c", "echo out; echo err >&2"}, core.ProcessOptions{})
	if err != nil || output.Stdout != "out\n" || output.Stderr != "err\n" {
		t.Errorf("%+v %v", output, err)
	}
	var stdout, stderr strings.Builder
	process, err := connection.Runner.Start("sh", []string{"-c", "echo out; echo err >&2"}, core.ProcessOptions{},
		listenerFunc{func(chunk []byte) { stdout.Write(chunk) }, func(chunk []byte) { stderr.Write(chunk) }})
	if err != nil {
		t.Fatal(err)
	}
	if code := process.Wait(); code != 0 || stdout.String() != "out\n" || stderr.String() != "err\n" {
		t.Errorf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
	if content, err := connection.Files.ReadFile(filepath.Join(m.home, ".local", "bin", "vfox"), 64); err != nil || !strings.HasPrefix(string(content), "#!/bin/sh\n") {
		t.Errorf("%q %v", content, err)
	}
}

// listenerFunc is a listener of two functions.
type listenerFunc struct{ stdout, stderr func([]byte) }

func (l listenerFunc) Stdout(chunk []byte) { l.stdout(chunk) }
func (l listenerFunc) Stderr(chunk []byte) { l.stderr(chunk) }

func TestTheFailuresOfSSH(t *testing.T) {
	for destination, want := range map[string]struct {
		failure SSHFailure
		said    string
		command string
	}{
		"me@auth.test":     {SSHAuthentication, "Permission denied (publickey,password).", "ssh -p 2222 me@auth.test"},
		"unknown.test":     {SSHUnknownHostKey, "Host key verification failed.", "ssh -p 2222 unknown.test"},
		"changed.test":     {SSHChangedHostKey, "known_hosts:3", "ssh -p 2222 changed.test"},
		"unreachable.test": {SSHUnreachable, "Connection refused", "ssh -p 2222 unreachable.test"},
		"silent.test":      {SSHFailed, "ssh exited with code 255", "ssh -p 2222 silent.test"},
		"windows.test":     {SSHUnsupported, "is not recognized", "ssh -p 2222 windows.test"},
		"appliance.test":   {SSHFailed, "Unknown command", "ssh -p 2222 appliance.test"},
	} {
		m := newSSHMachine(t)
		host := m.add(destination, func(h *settings.SSHHost) { h.Port = 2222 })
		err := host.Start(context.Background())
		var failure *SSHError
		var unreachable *UnreachableError
		if !errors.As(err, &failure) || !errors.As(err, &unreachable) {
			t.Errorf("%s: %v", destination, err)
			continue
		}
		if failure.Failure != want.failure || !strings.Contains(failure.Message, want.said) || failure.Command != want.command ||
			failure.Host != host.Info().Detail || strings.Contains(failure.Message, "\r") {
			t.Errorf("%s: %+v", destination, failure)
		}
		if text := err.Error(); !strings.Contains(text, host.Info().Detail) || !strings.Contains(text, failure.Message) || unreachable.Message != text {
			t.Errorf("%s: %q", destination, text)
		}
		if host.Info().Running {
			t.Errorf("%s: a host that failed is not connected", destination)
		}
		// Whether a host runs Windows is asked only where ssh ran a command that
		// failed.
		asked := slices.ContainsFunc(m.calls(), func(call []string) bool { return call[len(call)-1] == "cmd /c ver" })
		if want := destination == "windows.test" || destination == "appliance.test"; asked != want {
			t.Errorf("%s: asked for Windows %v", destination, asked)
		}
	}
}

// A host that the user keeps connected stays so after it failed, and says why.
func TestAConnectedHostSaysWhyItCannotBeReached(t *testing.T) {
	m := newSSHMachine(t)
	host := m.add("unreachable.test")
	Keep(host)
	if !host.Info().Running {
		t.Fatal("a kept host is connected")
	}
	_, err := host.Connect(context.Background())
	var failure *SSHError
	if !errors.As(err, &failure) || failure.Failure != SSHUnreachable || !host.Info().Running {
		t.Errorf("%v, running %v", err, host.Info().Running)
	}
}

func TestALostConnectionIsUnreachable(t *testing.T) {
	m := newSSHMachine(t)
	host := m.add("ok.test")
	if err := host.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	connection, err := host.Connect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	_, err = connection.Runner.Run("sh", []string{"-c", "echo 'Connection to ok.test closed by remote host.' >&2; exit 255"}, core.ProcessOptions{})
	var failure *SSHError
	if !errors.As(err, &failure) || failure.Failure != SSHUnreachable {
		t.Errorf("%v", err)
	}
	// A program that exits so is not.
	output, err := connection.Runner.Run("sh", []string{"-c", "echo 'broken' >&2; exit 255"}, core.ProcessOptions{})
	if err != nil || output.ExitCode != 255 || output.Stderr != "broken\n" {
		t.Errorf("%+v %v", output, err)
	}
}

func TestAHostWithoutSSHOnThisMachine(t *testing.T) {
	host := NewSSHHost(Host{Runner: missingRunner{}, OS: "linux"}, settings.SSHHost{ID: "ssh:a", Name: "a", Destination: "a"})
	var failure *SSHError
	if err := host.Start(context.Background()); !errors.As(err, &failure) || failure.Failure != SSHNoClient {
		t.Errorf("%v", err)
	}
}

// missingRunner finds no program.
type missingRunner struct{}

func (missingRunner) Run(executable string, _ []string, _ core.ProcessOptions) (core.ProcessOutput, error) {
	return core.ProcessOutput{}, &core.ProcessStartError{Executable: executable, Err: exec.ErrNotFound}
}

func (missingRunner) Start(executable string, _ []string, _ core.ProcessOptions, _ core.ProcessListener) (core.RunningProcess, error) {
	return nil, &core.ProcessStartError{Executable: executable, Err: exec.ErrNotFound}
}

// A host that does not answer in time is unreachable.
func TestAHostThatDoesNotAnswerInTime(t *testing.T) {
	host := NewSSHHost(Host{Runner: hangingRunner{}, OS: "linux"}, settings.SSHHost{ID: "ssh:a", Name: "a", Destination: "a"})
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	var failure *SSHError
	if err := host.Start(ctx); !errors.As(err, &failure) || failure.Failure != SSHUnreachable || host.Info().Running {
		t.Errorf("%v", err)
	}
}

// hangingRunner runs programs that never end, until they are killed.
type hangingRunner struct{}

func (hangingRunner) Run(string, []string, core.ProcessOptions) (core.ProcessOutput, error) {
	return core.ProcessOutput{}, errors.New("not used")
}

func (hangingRunner) Start(string, []string, core.ProcessOptions, core.ProcessListener) (core.RunningProcess, error) {
	return &hanging{ended: make(chan struct{})}, nil
}

type hanging struct {
	ended chan struct{}
	once  sync.Once
}

func (h *hanging) Wait() int { <-h.ended; return -15 }
func (h *hanging) Kill()     { h.once.Do(func() { close(h.ended) }) }

// A host of another system than Linux and macOS is not worked with, and macOS is.
func TestTheSystemsOfSSHHosts(t *testing.T) {
	for system, want := range map[string]SSHFailure{
		"FreeBSD arm64": SSHUnsupported, "MINGW64_NT-10.0-26100 x86_64": SSHUnsupported, "SunOS i86pc": SSHUnsupported, "Darwin arm64": "",
	} {
		m := newSSHMachine(t)
		name, machine, _ := strings.Cut(system, " ")
		uname := fmt.Sprintf("#!/bin/sh\ncase $1 in -s) echo '%s' ;; -m) echo '%s' ;; esac\n", name, machine)
		if err := os.WriteFile(filepath.Join(m.home, ".local", "bin", "uname"), []byte(uname), 0o700); err != nil { //nolint:gosec // A stand-in.
			t.Fatal(err)
		}
		host := m.add("ok.test")
		err := host.Start(context.Background())
		var failure *SSHError
		if want != "" {
			if !errors.As(err, &failure) || failure.Failure != want || !strings.Contains(strings.ToLower(failure.Message), strings.ToLower(name)) {
				t.Errorf("%s: %v", system, err)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s: %v", system, err)
		}
		connection, err := host.Connect(context.Background())
		if err != nil || connection.Platform != (profile.Platform{OS: "darwin", Arch: "arm64"}) || connection.Executable == "" {
			t.Errorf("%s: %+v %v", system, connection, err)
		}
	}
}

// A host that the user removed or changed is reached no more, by it or by a
// connection to it.
func TestARemovedHostIsReachedNoMore(t *testing.T) {
	m := newSSHMachine(t)
	host := m.add("ok.test")
	if err := host.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	connection, err := host.Connect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	Forget(host)
	before := len(m.calls())
	if _, err := host.Connect(context.Background()); !errors.Is(err, ErrForgotten) || host.Info().Running {
		t.Errorf("connect: %v", err)
	}
	if err := host.Start(context.Background()); !errors.Is(err, ErrForgotten) {
		t.Errorf("start: %v", err)
	}
	if _, err := connection.Runner.Run("true", nil, core.ProcessOptions{}); !errors.Is(err, ErrForgotten) {
		t.Errorf("run: %v", err)
	}
	if _, err := connection.Runner.Start("true", nil, core.ProcessOptions{}, discard{}); !errors.Is(err, ErrForgotten) {
		t.Errorf("start a process: %v", err)
	}
	if connection.Files.IsDir("/") {
		t.Error("a folder of a removed host was looked for")
	}
	if after := len(m.calls()); after != before {
		t.Errorf("ssh ran after the host was removed: %d calls", after-before)
	}
	// Forgetting says nothing to a discovered environment.
	Forget(&distribution{})
}

// A command that is cancelled on a host ends there, although ssh passes no signal
// on.
func TestACancelledCommandOfAHostEnds(t *testing.T) {
	for name, shell := range loginShells() {
		t.Run(name, func(t *testing.T) {
			m := newSSHMachine(t)
			m.shell = shell
			host := m.add("ok.test")
			if err := host.Start(context.Background()); err != nil {
				t.Fatal(err)
			}
			connection, err := host.Connect(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			pidFile := filepath.Join(m.home, "pid")
			output := &lines{arrived: make(chan struct{}, 1)}
			process, err := connection.Runner.Start("sh", []string{"-c", `echo $$ >"$1"; echo ready; exec sleep 60`, "x", pidFile}, core.ProcessOptions{}, output)
			if err != nil {
				t.Fatal(err)
			}
			output.waitFor(t, "ready")
			content, err := os.ReadFile(pidFile) //nolint:gosec // The file of the test.
			if err != nil {
				t.Fatal(err)
			}
			pid, err := strconv.Atoi(strings.TrimSpace(string(content)))
			if err != nil {
				t.Fatal(err)
			}
			started := time.Now()
			process.Kill()
			if code := process.Wait(); code == 0 || time.Since(started) > killGrace-time.Second {
				t.Errorf("exit %d after %v", code, time.Since(started))
			}
			deadline := time.Now().Add(10 * time.Second)
			for alive(pid) {
				if time.Now().After(deadline) {
					t.Fatalf("the command %d still runs on the host", pid)
				}
				time.Sleep(20 * time.Millisecond)
			}
		})
	}
}

// alive reports whether the process pid runs.
func alive(pid int) bool { return syscall.Kill(pid, 0) == nil }

// No more than the slots of a host connect at once: a server drops connections
// beyond its MaxStartups.
func TestAHostTakesSomeCommandsAtOnce(t *testing.T) {
	counter := &countingRunner{release: make(chan struct{})}
	host := NewSSHHost(Host{Runner: counter, OS: "linux"}, settings.SSHHost{ID: "ssh:a", Name: "a", Destination: "a"}).(*sshHost)
	runner := host.runner()
	var wait sync.WaitGroup
	for range 3 * sshSlots {
		wait.Go(func() { _, _ = runner.Run("true", nil, core.ProcessOptions{}) })
	}
	deadline := time.Now().Add(10 * time.Second)
	for counter.running() < sshSlots && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(100 * time.Millisecond)
	if got := counter.running(); got != sshSlots {
		t.Errorf("%d commands at once, want %d", got, sshSlots)
	}
	// A command that waits for a slot gives up with its context.
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := runner.runContext(ctx, "true", nil, core.ProcessOptions{}); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("waiting: %v", err)
	}
	close(counter.release)
	wait.Wait()
}

// countingRunner counts the programs that run at once, which end when release is
// closed.
type countingRunner struct {
	mu      sync.Mutex
	count   int
	release chan struct{}
}

func (c *countingRunner) running() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.count
}

func (c *countingRunner) Run(string, []string, core.ProcessOptions) (core.ProcessOutput, error) {
	c.mu.Lock()
	c.count++
	c.mu.Unlock()
	<-c.release
	c.mu.Lock()
	c.count--
	c.mu.Unlock()
	return core.ProcessOutput{Stderr: marker + "1\n"}, nil
}

func (c *countingRunner) Start(string, []string, core.ProcessOptions, core.ProcessListener) (core.RunningProcess, error) {
	return nil, errors.New("not used")
}

// A command that runs for long frees its slot once it has connected.
func TestACommandThatRunsFreesItsSlot(t *testing.T) {
	m := newSSHMachine(t)
	host := m.add("ok.test").(*sshHost)
	runner := host.runner()
	output := &lines{arrived: make(chan struct{}, 1)}
	var processes []core.RunningProcess
	for range sshSlots + 1 {
		process, err := runner.Start("sh", []string{"-c", "echo ready; exec sleep 30"}, core.ProcessOptions{}, output)
		if err != nil {
			t.Fatal(err)
		}
		processes = append(processes, process)
	}
	for _, process := range processes {
		process.Kill()
	}
	for _, process := range processes {
		process.Wait()
	}
	if len(host.link.slots) != 0 {
		t.Errorf("%d slots are held", len(host.link.slots))
	}
}

// The words of a command are what printf writes: every byte but zero, which no
// argument holds.
func TestTheCommandOfAHostKeepsEveryByte(t *testing.T) {
	var all []byte
	for b := 1; b < 256; b++ {
		all = append(all, byte(b))
	}
	text := string(all) + strings.Repeat(`'\!`+"\n"+"é中 %s \\0101 $x `y` \"z\"", 100)
	command := `printf '%b' ` + words(text)
	split, err := strictShell(command)
	if err != nil {
		t.Fatal(err)
	}
	for _, shell := range []string{"sh", "bash", "dash"} {
		path, err := exec.LookPath(shell)
		if err != nil {
			continue
		}
		output, err := exec.Command(path, append([]string{"-c", `printf %b "$@"`, "x"}, split[2:]...)...).Output() //nolint:gosec // The shell of the test.
		if err != nil || string(output) != text {
			t.Errorf("%s: %v %q", shell, err, output)
		}
	}
	// And the whole command of a host is one that every login shell reads, which
	// runs the program with its arguments as they are.
	split, err = strictShell(loginCommand([]string{"printf", "<%s>", string(all), `'\!` + "\n"}))
	if err != nil {
		t.Fatal(err)
	}
	output, err := exec.Command(split[0], split[1:]...).Output() //nolint:gosec // The command of the test.
	if want := "\n" + outputMarker + "<" + string(all) + "><'\\!\n>"; err != nil || string(output) != want {
		t.Errorf("%v %q", err, output)
	}
}

// The probe of a system without /proc, such as macOS, finds the variables that
// awk sees.
func TestTheProbeWithoutProc(t *testing.T) {
	environment := map[string]string{
		"HOME": t.TempDir(), "PATH": "/usr/bin:/bin", "MULTI": "a=b\nsecond line\n", "EMPTY": "", "QUOTES": `"'\$x $(false) *`,
		"UNICODE": "中文",
	}
	runner := &remoteRunner{transport: transport{runner: core.OsProcessRunner{}, environment: environment, directory: "/", program: "env", prefix: []string{}}}
	for _, script := range []string{probeScript, strings.ReplaceAll(probeScript, procEnvironment, "/nowhere/environ")} {
		output, err := runner.Run("sh", []string{"-c", script}, core.ProcessOptions{})
		if err != nil || output.ExitCode != 0 {
			t.Fatalf("%+v %v", output, err)
		}
		found, err := parseProbe(output.Stdout)
		if err != nil {
			t.Fatal(err)
		}
		for name, value := range environment {
			if got, ok := found.native[name]; !ok || got != value {
				t.Errorf("%s: %q %v, want %q", name, got, ok, value)
			}
		}
		for name := range found.native {
			if strings.HasPrefix(name, "vfox_plus_") {
				t.Errorf("%s is of the probe", name)
			}
		}
	}
}

func TestTheSSHOfTheMachine(t *testing.T) {
	windows := Host{OS: "windows", Environment: map[string]string{"SystemRoot": `C:\Windows`}}
	system := `C:\Windows\System32\OpenSSH\ssh.exe`
	windows.Exists = func(path string) bool { return path == system }
	if got := sshProgram(windows); got != system {
		t.Errorf("%q", got)
	}
	windows.Exists = func(string) bool { return false }
	if got := sshProgram(windows); got != "ssh.exe" {
		t.Errorf("%q", got)
	}
	windows.Exists = nil
	if got := sshProgram(windows); got != "ssh.exe" {
		t.Errorf("this machine has no C:\\Windows: %q", got)
	}
	if got := sshProgram(Host{OS: "linux"}); got != "ssh" {
		t.Errorf("%q", got)
	}
}

// Windows takes the names of variables whatever their case: a shell of MSYS, such
// as Git Bash, starts programs with SystemRoot written SYSTEMROOT, which must not
// have the application run the ssh of Git, or whatever wsl.exe PATH finds.
func TestTheProgramsOfWindowsAreFoundWhateverTheCaseOfTheNames(t *testing.T) {
	windows := Host{OS: "windows", Environment: map[string]string{"SYSTEMROOT": `C:\Windows`}}
	windows.Exists = func(string) bool { return true }
	if got := sshProgram(windows); got != `C:\Windows\System32\OpenSSH\ssh.exe` {
		t.Errorf("%q", got)
	}
	if got := newWSL(windows).program; got != `C:\Windows\System32\wsl.exe` {
		t.Errorf("%q", got)
	}
	if got := hostDirectory("windows", map[string]string{"SYSTEMDRIVE": "D:"}); got != `D:\` {
		t.Errorf("%q", got)
	}
}

func TestTheCommandThatConnectsInATerminal(t *testing.T) {
	for _, c := range []struct {
		goos string
		spec settings.SSHHost
		want string
	}{
		{"linux", settings.SSHHost{Destination: "me@build"}, "ssh me@build"},
		{"linux", settings.SSHHost{Destination: `AD\me@build`, Port: 22}, `ssh -p 22 'AD\me@build'`},
		{"linux", settings.SSHHost{Destination: "主机", IdentityFile: "~/.ssh/my key's"}, `ssh -i '~/.ssh/my key'\''s' 主机`},
		{"windows", settings.SSHHost{Destination: `AD\me@build`, IdentityFile: `C:\Users\me\.ssh\id`}, `ssh -i C:\Users\me\.ssh\id AD\me@build`},
		{"windows", settings.SSHHost{Destination: "build", IdentityFile: `C:\Users\me\my keys\id`}, `ssh -i "C:\Users\me\my keys\id" build`},
	} {
		if got := terminalCommand(c.goos, c.spec); got != c.want {
			t.Errorf("%q, want %q", got, c.want)
		}
	}
}

func TestWhatSSHSaidIsKeptAtItsEnd(t *testing.T) {
	long := strings.Repeat("a line of a banner\n", 200) + "me@host: Permission denied (publickey)."
	got := said(core.ProcessOutput{Stderr: long, ExitCode: 255})
	if len(got) > maxSaid+10 || !strings.HasPrefix(got, "…\n") || !strings.HasSuffix(got, "Permission denied (publickey).") {
		t.Errorf("%d bytes: %q", len(got), got[:40])
	}
	if got := said(core.ProcessOutput{Stdout: "out\r\n", ExitCode: 1}); got != "out" {
		t.Errorf("%q", got)
	}
}
