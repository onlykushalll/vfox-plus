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

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
)

// answers answers the prompts of the stand-in, and counts them; while refusing
// is set, it refuses each, as a person who closes the dialog does.
type answers struct {
	asked    atomic.Int32
	refusing atomic.Bool
}

func (a *answers) prompt(_ context.Context, prompt SSHAuthPrompt) (string, error) {
	a.asked.Add(1)
	if a.refusing.Load() {
		return "", context.Canceled
	}
	if prompt.Text == "Password:" {
		return "test-password", nil
	}
	return "123456", nil
}

// connected is a host that the user connected to, and its connection.
func connected(t *testing.T, m *sshMachine, destination string) (*sshHost, *Connection) {
	t.Helper()
	host := m.add(destination).(*sshHost)
	t.Cleanup(func() { Forget(host) })
	if err := host.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	connection, err := host.Connect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return host, connection
}

// kill ends the process that holds the shared connection of host, as a broken
// network would end it, and waits until the application knows.
func kill(t *testing.T, host *sshHost) {
	t.Helper()
	master := host.current()
	if master == nil {
		t.Fatal("no shared connection")
	}
	text, err := os.ReadFile(master.socket + ".pid")
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(string(text))
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Kill(pid, syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	select {
	case <-master.done:
	case <-time.After(10 * time.Second):
		t.Fatal("the connection did not end")
	}
}

// callsOf is how many times the stand-in has run, as its log says.
func callsOf(log string) int {
	content, err := os.ReadFile(log) //nolint:gosec // The log of the test.
	if err != nil {
		return 0
	}
	return strings.Count(string(content), "\n")
}

func runVfox(connection *Connection) error {
	output, err := connection.Runner.Run(connection.Executable, nil, core.ProcessOptions{})
	if err == nil && output.ExitCode != 0 {
		err = errors.New(output.Stderr)
	}
	return err
}

// A connection that was lost is opened anew once, by the first of the commands
// that need it, which asks once.
func TestALostSharedConnectionIsOpenedOnce(t *testing.T) {
	m := newSSHMachine(t)
	a := &answers{}
	m.prompts.SetPrompt(a.prompt)
	host, connection := connected(t, m, "me@mfa.test")
	kill(t, host)
	var wait sync.WaitGroup
	for range 3 * sshSlots {
		wait.Go(func() {
			if err := runVfox(connection); err != nil {
				t.Error(err)
			}
		})
	}
	wait.Wait()
	if got := a.asked.Load(); got != 4 || host.current() == nil {
		t.Errorf("asked %d times, want 4: twice to connect and twice anew", got)
	}
}

// A person who closes the prompt is asked no more: not again by ssh, which asks
// for a password up to three times, nor by the other commands, until they
// connect again.
func TestARefusedPromptAsksNoMore(t *testing.T) {
	m := newSSHMachine(t)
	a := &answers{}
	a.refusing.Store(true)
	m.prompts.SetPrompt(a.prompt)
	host := m.add("me@mfa.test").(*sshHost)
	t.Cleanup(func() { Forget(host) })
	var failure *SSHError
	if err := host.Start(context.Background()); !errors.As(err, &failure) || failure.Failure != SSHAuthentication {
		t.Fatalf("%v", err)
	}
	if got := a.asked.Load(); got != 1 || host.Info().Running || !strings.Contains(failure.Message, "cancelled") {
		t.Errorf("asked %d times, running %v: %s", got, host.Info().Running, failure.Message)
	}

	// A connected host that asks anew and is refused is not connected any more.
	a.refusing.Store(false)
	if err := host.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	connection, err := host.Connect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	kill(t, host)
	a.refusing.Store(true)
	a.asked.Store(0)
	err = runVfox(connection)
	if !errors.As(err, &failure) || failure.Failure != SSHAuthentication || !errors.Is(err, ErrNotRunning) || host.Info().Running {
		t.Errorf("%v, running %v", err, host.Info().Running)
	}
	if err := runVfox(connection); !errors.Is(err, ErrNotRunning) {
		t.Errorf("a command after that: %v", err)
	}
	if _, err := host.Connect(context.Background()); !errors.Is(err, ErrNotRunning) {
		t.Errorf("connecting after that: %v", err)
	}
	if got := a.asked.Load(); got != 1 {
		t.Errorf("asked %d times, want once", got)
	}
	a.refusing.Store(false)
	if err := host.Start(context.Background()); err != nil || !host.Info().Running {
		t.Errorf("connecting again: %v", err)
	}
}

// Where the configuration of ssh shares the connections of a host itself, each
// command asks as ssh has it, and one refused prompt refuses those that wait.
func TestTheConfigurationSharesAHostItself(t *testing.T) {
	m := newSSHMachine(t)
	var asked, started atomic.Int32
	var refusing atomic.Bool
	m.prompts.SetPrompt(func(ctx context.Context, prompt SSHAuthPrompt) (string, error) {
		if !refusing.Load() {
			return (&answers{}).prompt(ctx, prompt)
		}
		asked.Add(1)
		// Refused once the four commands run, whose prompts wait.
		for deadline := time.Now().Add(10 * time.Second); callsOf(m.log)-int(started.Load()) < 4 && time.Now().Before(deadline); {
			time.Sleep(10 * time.Millisecond)
		}
		return "", context.Canceled
	})
	host, connection := connected(t, m, "me@own.mfa.test")
	if host.current() != nil {
		t.Fatal("the application shares a connection that ssh shares")
	}
	for _, call := range m.calls() {
		if slices.ContainsFunc(call, func(argument string) bool { return strings.HasPrefix(argument, "ControlMaster=") }) {
			t.Fatalf("a connection of the application: %q", call)
		}
	}
	started.Store(int32(callsOf(m.log))) //nolint:gosec // A few calls.
	refusing.Store(true)
	var wait sync.WaitGroup
	for range 4 {
		wait.Go(func() {
			if err := runVfox(connection); !errors.Is(err, ErrNotRunning) {
				t.Errorf("%v", err)
			}
		})
	}
	wait.Wait()
	if got := asked.Load(); got != 1 || host.Info().Running {
		t.Errorf("asked %d times, running %v", got, host.Info().Running)
	}
}

// A command that is ended while its prompt waits refuses none of the prompts of
// the others.
func TestAnEndedCommandRefusesNoPrompts(t *testing.T) {
	m := newSSHMachine(t)
	var holding atomic.Bool
	held := make(chan struct{})
	m.prompts.SetPrompt(func(ctx context.Context, prompt SSHAuthPrompt) (string, error) {
		if holding.CompareAndSwap(true, false) {
			close(held)
			<-ctx.Done()
			return "", ctx.Err()
		}
		return (&answers{}).prompt(ctx, prompt)
	})
	host, connection := connected(t, m, "me@own.mfa.test")
	runner, found := connection.Runner.(*remoteRunner)
	if !found {
		t.Fatalf("%T", connection.Runner)
	}
	runner.grace = 200 * time.Millisecond
	holding.Store(true)
	process, err := runner.Start(connection.Executable, nil, core.ProcessOptions{}, discard{})
	if err != nil {
		t.Fatal(err)
	}
	<-held
	before := callsOf(m.log)
	other := make(chan error, 1)
	go func() { other <- runVfox(connection) }()
	// The other command runs, and its prompt waits for the one held.
	for deadline := time.Now().Add(10 * time.Second); callsOf(m.log) == before && time.Now().Before(deadline); {
		time.Sleep(10 * time.Millisecond)
	}
	process.Kill()
	process.Wait()
	if err := <-other; err != nil || !host.Info().Running {
		t.Errorf("the other command: %v, running %v", err, host.Info().Running)
	}
}

// A command whose shared connection ends under it lost the host, which stays
// connected.
func TestACommandThatLosesItsSharedConnection(t *testing.T) {
	m := newSSHMachine(t)
	host, connection := connected(t, m, "me@ok.test")
	started := filepath.Join(m.home, "started")
	result := make(chan error, 1)
	go func() {
		_, err := connection.Runner.Run("sh", []string{"-c", `: >"$1"; exec sleep 30`, "x", started}, core.ProcessOptions{})
		result <- err
	}()
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if _, err := os.Stat(started); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the command did not start")
		}
	}
	kill(t, host)
	var failure *SSHError
	if err := <-result; !errors.As(err, &failure) || failure.Failure != SSHUnreachable || !host.Info().Running {
		t.Errorf("%v, running %v", err, host.Info().Running)
	}
}

// A host that the user renamed keeps its connection; one that they removed ends
// it.
func TestTheSharedConnectionOfARenamedAndARemovedHost(t *testing.T) {
	m := newSSHMachine(t)
	a := &answers{}
	m.prompts.SetPrompt(a.prompt)
	before, _ := connected(t, m, "me@mfa.test")
	after := m.add("me@mfa.test").(*sshHost)
	Take(after, before)
	connection, err := after.Connect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := runVfox(connection); err != nil || a.asked.Load() != 2 || after.current() != before.current() {
		t.Errorf("%v, asked %d times", err, a.asked.Load())
	}
	master := after.current()
	Forget(after)
	select {
	case <-master.done:
	case <-time.After(10 * time.Second):
		t.Fatal("the connection of a removed host goes on")
	}
	if _, err := os.Stat(filepath.Dir(master.socket)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("its directory stays: %v", err)
	}
}

// A host that signed in leaves nothing of the sign-in behind, and quitting ends
// its shared connection and removes the directory of its socket.
func TestAReleasedHostLeavesNothingBehind(t *testing.T) {
	temporary := t.TempDir()
	t.Setenv("TMPDIR", temporary)
	m := newSSHMachine(t)
	m.prompts.SetPrompt((&answers{}).prompt)
	host, _ := connected(t, m, "me@mfa.test")
	if left, err := filepath.Glob(filepath.Join(temporary, "vfox-plus-ssh-askpass-*")); err != nil || len(left) != 0 {
		t.Errorf("files of the sign-in stay: %q %v", left, err)
	}
	master := host.current()
	if master == nil {
		t.Fatal("no shared connection")
	}
	Release(host)
	if _, err := os.Stat(filepath.Dir(master.socket)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the directory of the socket stays: %v", err)
	}
	select {
	case <-master.done:
	case <-time.After(10 * time.Second):
		t.Fatal("the connection goes on")
	}
}

// The ssh of Windows shares no connection.
func TestTheSSHOfWindowsSharesNoConnection(t *testing.T) {
	m := newSSHMachine(t)
	host := NewSSHHost(Host{Runner: fakeSSHRunner{log: m.log}, OS: "windows", Environment: m.host().Environment}, m.add("ok.test").(*sshHost).spec).(*sshHost)
	if host.shares() {
		t.Error("shares")
	}
}

// A sign-in that fails with an ssh too old to ask the application says so on a
// computer of Windows. Elsewhere such an ssh runs without a terminal, and asks.
func TestTheSSHOfTheComputerThatIsTooOld(t *testing.T) {
	for _, c := range []struct {
		os, version string
		old         bool
	}{
		{"windows", "OpenSSH_for_Windows_8.1p1", true},
		{"windows", "OpenSSH_8.4p1", false},
		{"windows", "", false},
		{"linux", "OpenSSH_8.2p1", false},
	} {
		m := newSSHMachine(t)
		m.os, m.version = c.os, c.version
		var failure *SSHError
		if err := m.add("auth.test").Start(context.Background()); !errors.As(err, &failure) {
			t.Fatalf("%s %q: %v", c.os, c.version, err)
		}
		if got := strings.Contains(failure.Message, "older than 8.4"); got != c.old {
			t.Errorf("%s %q: %s", c.os, c.version, failure.Message)
		}
	}
}

// An ssh older than 8.4 asks the helper only where there is a display, and no
// terminal to ask in: it runs in a session of its own.
func TestTheAskpassHelperHasADisplay(t *testing.T) {
	r := sshAuthRunner{program: "ssh", askpass: "/bin/helper", prompts: NewSSHAuthPrompts()}
	for given, want := range map[string]string{"": "vfox-plus", ":1": ":1"} {
		environment := map[string]string{}
		if given != "" {
			environment["DISPLAY"] = given
		}
		broker, options, err := r.withAskpass("ssh", core.ProcessOptions{Environment: environment})
		if err != nil {
			t.Fatal(err)
		}
		broker.Close()
		if got := options.Environment["DISPLAY"]; got != want {
			t.Errorf("DISPLAY %q, want %q", got, want)
		}
		if !options.NewSession {
			t.Error("the ssh that asks would have the terminal of the application")
		}
	}
}

// The socket of a shared connection lies where its path is short enough.
func TestTheDirectoryOfASocket(t *testing.T) {
	long := filepath.Join(t.TempDir(), strings.Repeat("a", 90))
	if err := os.MkdirAll(long, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, runtime := range []string{"", "relative", long, "/tmp/with space"} {
		directory, socket, err := socketDirectory(map[string]string{"XDG_RUNTIME_DIR": runtime})
		if err != nil {
			t.Fatal(err)
		}
		if filepath.Dir(directory) != "/tmp" || len(socket) > maxSocketPath {
			t.Errorf("%q: %q", runtime, socket)
		}
		if err := os.Remove(directory); err != nil {
			t.Fatal(err)
		}
	}
	short := t.TempDir()
	if len(short)+len("/vfox-plus-ssh-4294967295/s") <= maxSocketPath {
		directory, _, err := socketDirectory(map[string]string{"XDG_RUNTIME_DIR": short})
		if err != nil || filepath.Dir(directory) != short {
			t.Errorf("%q %v", directory, err)
		}
		_ = os.Remove(directory)
	}
}
