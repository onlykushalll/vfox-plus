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

// The OpenSSH client of the system signs in to servers of the tests (see
// ssh_server_test.go) as the application runs it, wherever ssh is, Windows
// included: with passwords and codes, through a jump host and with the agent. It
// reads no configuration of ssh but the one that the test writes. The ssh is the
// one that the application runs, or the one that VFOX_PLUS_TEST_SSH_CLIENT
// names, such as the `ssh.exe` of PATH, which on a runner of Windows is that of
// Git: the ssh that the application runs on a computer without the OpenSSH
// client of Windows.

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
)

// signIns is the machine of the application with a configuration of ssh of its
// own, and the questions that ssh asks it.
type signIns struct {
	t         *testing.T
	directory string
	config    string
	known     string
	prompts   *SSHAuthPrompts

	mu    sync.Mutex
	asked []SSHAuthPrompt
}

func newSignIns(t *testing.T) *signIns {
	t.Helper()
	if testShell() == "" {
		t.Skip("no sh runs the commands of the test server")
	}
	if _, err := exec.LookPath("ssh"); err != nil {
		t.Skip("no ssh on this machine")
	}
	directory := t.TempDir()
	return &signIns{
		t: t, directory: directory, config: filepath.Join(directory, "config"),
		known: filepath.Join(directory, "known_hosts"), prompts: NewSSHAuthPrompts(),
	}
}

// block is the configuration of the host name, which server signs user in to.
func hostBlock(name string, server *testSSHServer, user string, lines ...string) string {
	block := []string{"Host " + name, "HostName 127.0.0.1", "Port " + strconv.Itoa(server.port), "User " + user}
	switch user {
	case "password":
		block = append(block, "PreferredAuthentications password", "PubkeyAuthentication no")
	case "mfa":
		block = append(block, "PreferredAuthentications keyboard-interactive", "PubkeyAuthentication no")
	case "key":
		block = append(block, "PreferredAuthentications publickey")
	case "both":
		block = append(block, "PreferredAuthentications publickey,password")
	}
	return strings.Join(append(block, lines...), "\n  ") + "\n"
}

// configure writes the configuration of ssh with the hosts of blocks, which
// knows the keys of trusted.
func (s *signIns) configure(trusted []*testSSHServer, blocks ...string) {
	s.t.Helper()
	var known strings.Builder
	for _, server := range trusted {
		fmt.Fprintf(&known, "[127.0.0.1]:%d %s\n", server.port, server.key)
	}
	empty := filepath.Join(s.directory, "empty")
	every := hostBlockOfAll(filepath.ToSlash(s.known), filepath.ToSlash(empty))
	for file, text := range map[string]string{s.known: known.String(), empty: "", s.config: strings.Join(blocks, "") + every} {
		if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
			s.t.Fatal(err)
		}
	}
}

func hostBlockOfAll(known, empty string) string {
	return "Host *\n  UserKnownHostsFile \"" + known + "\"\n  GlobalKnownHostsFile \"" + empty + "\"\n  IdentityAgent none\n  UpdateHostKeys no\n"
}

// answer has the application answer the questions as with, and keeps them.
func (s *signIns) answer(with func(context.Context, SSHAuthPrompt) (string, error)) {
	s.prompts.SetPrompt(func(ctx context.Context, prompt SSHAuthPrompt) (string, error) {
		s.mu.Lock()
		s.asked = append(s.asked, prompt)
		s.mu.Unlock()
		s.t.Logf("ssh asks (%s): %q", prompt.Kind, prompt.Text)
		return with(ctx, prompt)
	})
}

// secrets answers the questions for a password or a code.
func secrets(_ context.Context, prompt SSHAuthPrompt) (string, error) {
	if strings.Contains(prompt.Text, "Verification code") {
		return testCode, nil
	}
	return testPassword, nil
}

// untilGivenUp answers nothing, until the question goes.
func untilGivenUp(ctx context.Context, _ SSHAuthPrompt) (string, error) {
	<-ctx.Done()
	return "", ctx.Err()
}

func (s *signIns) questions() []SSHAuthPrompt {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.asked)
}

// configuredSSH runs ssh with the configuration of a test in place of those of
// the user who runs it and of the system.
type configuredSSH struct{ config string }

func (r configuredSSH) arguments(executable string, args []string) []string {
	if base := strings.ToLower(filepath.Base(executable)); base == "ssh" || base == "ssh.exe" {
		// With slashes: the ssh of Windows takes the backslashes of the path away
		// where it hands it to the ssh of a jump host.
		return append([]string{"-F", filepath.ToSlash(r.config)}, args...)
	}
	return args
}

func (r configuredSSH) Run(executable string, args []string, options core.ProcessOptions) (core.ProcessOutput, error) {
	return core.OsProcessRunner{}.Run(executable, r.arguments(executable, args), options)
}

func (r configuredSSH) Start(executable string, args []string, options core.ProcessOptions, listener core.ProcessListener) (core.RunningProcess, error) {
	return core.OsProcessRunner{}.Start(executable, r.arguments(executable, args), options, listener)
}

// host is the SSH host of the configuration called target.
func (s *signIns) host() *sshHost {
	s.t.Helper()
	environment := map[string]string{}
	for _, entry := range os.Environ() {
		if name, value, ok := strings.Cut(entry, "="); ok && name != "" && name != "SSH_AUTH_SOCK" {
			environment[name] = value
		}
	}
	h := NewSSHHost(Host{Runner: configuredSSH{s.config}, Environment: environment, OS: runtime.GOOS, SSHAuth: s.prompts},
		settings.SSHHost{ID: "ssh:signin", Name: "Sign-in", Destination: "target"}).(*sshHost)
	if program := os.Getenv("VFOX_PLUS_TEST_SSH_CLIENT"); program != "" {
		h.program = program
	}
	path, err := exec.LookPath(h.program)
	if err != nil {
		s.t.Fatal(err)
	}
	s.t.Logf("ssh: %s", path)
	s.t.Cleanup(func() { Forget(h) })
	return h
}

// text is what no shell on the way may read otherwise.
const text = `a "word" of 'quotes', \backslashes\, $HOME, !, 中文` + "\nand another line"

// say has the host write text, and returns what came back.
func say(h *sshHost) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), sshConnectTimeout)
	defer cancel()
	output, err := h.runner().runContext(ctx, "printf", []string{"%s", text}, core.ProcessOptions{})
	if err == nil && output.ExitCode != 0 {
		err = fmt.Errorf("exit %d: %s", output.ExitCode, output.Stderr)
	}
	return output.Stdout, err
}

// connectAndSay connects to the host and has it say text.
func connectAndSay(t *testing.T, h *sshHost) {
	t.Helper()
	if err := h.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got, err := say(h); err != nil || got != text {
		t.Fatalf("%q %v", got, err)
	}
}

// failsAs checks that err is the failure of an SSH host want.
func failsAs(t *testing.T, err error, want SSHFailure) {
	t.Helper()
	var failure *SSHError
	if !errors.As(err, &failure) || failure.Failure != want {
		t.Errorf("%v, want %s", err, want)
	}
}

// triedNothing checks that no server saw an attempt to sign in, a while after the
// application refused to answer.
func triedNothing(t *testing.T, servers ...*testSSHServer) {
	t.Helper()
	time.Sleep(2 * time.Second)
	for _, server := range servers {
		if attempts := server.seen(); len(attempts) != 0 {
			t.Errorf("the server saw %q", attempts)
		}
	}
}

// askpassWithSpaces is a copy of the test binary in a folder whose name has
// spaces, as the folder of the application on Windows has.
func askpassWithSpaces(t *testing.T) string {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	directory := filepath.Join(t.TempDir(), "Program Files of vfox plus")
	if err := os.MkdirAll(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	copied := filepath.Join(directory, filepath.Base(self))
	source, err := os.Open(self) //nolint:gosec // The test binary.
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = source.Close() }()
	target, err := os.OpenFile(copied, os.O_CREATE|os.O_WRONLY, 0o700) //nolint:gosec // Its copy.
	if err != nil {
		t.Fatal(err)
	}
	_, err = io.Copy(target, source)
	if err = errors.Join(err, target.Close()); err != nil {
		t.Fatal(err)
	}
	return copied
}

func TestTheSSHOfTheSystemSignsInWithAPassword(t *testing.T) {
	s := newSignIns(t)
	server := serveSSH(t, nil, "")
	s.configure([]*testSSHServer{server}, hostBlock("target", server, "password"))
	s.answer(secrets)
	h := s.host()
	h.askpass = askpassWithSpaces(t)
	connectAndSay(t, h)
	for _, question := range s.questions() {
		if question.Kind != SSHAuthSecret || question.Host != "Sign-in" || !strings.Contains(question.Text, "password") {
			t.Errorf("asked %+v", question)
		}
	}
	for _, attempt := range server.seen() {
		if attempt != fmt.Sprintf("password password %d", len(testPassword)) {
			t.Errorf("the server saw %q", attempt)
		}
	}
	if shares := runtime.GOOS != "windows"; shares && len(s.questions()) != 1 {
		t.Errorf("asked %d times for the shared connection", len(s.questions()))
	}
}

func TestTheSSHOfTheSystemAnswersAPasswordAndACode(t *testing.T) {
	s := newSignIns(t)
	server := serveSSH(t, nil, "")
	s.configure([]*testSSHServer{server}, hostBlock("target", server, "mfa"))
	s.answer(secrets)
	connectAndSay(t, s.host())
	for _, attempt := range server.seen() {
		if attempt != fmt.Sprintf("keyboard %d %d", len(testPassword), len(testCode)) {
			t.Errorf("the server saw %q", attempt)
		}
	}
}

func TestAClosedQuestionSendsNothing(t *testing.T) {
	for _, user := range []string{"password", "mfa"} {
		t.Run(user, func(t *testing.T) {
			s := newSignIns(t)
			server := serveSSH(t, nil, "")
			s.configure([]*testSSHServer{server}, hostBlock("target", server, user))
			s.answer(func(context.Context, SSHAuthPrompt) (string, error) { return "", context.Canceled })
			failsAs(t, s.host().Start(context.Background()), SSHAuthentication)
			triedNothing(t, server)
			if asked := s.questions(); len(asked) != 1 {
				t.Errorf("asked %d times", len(asked))
			}
		})
	}
}

// Through a jump host, an ssh of its own signs in to it, without the options of
// the destination.
func TestThroughAJumpHost(t *testing.T) {
	target := serveSSH(t, nil, "")
	jump := serveSSH(t, nil, "127.0.0.1:"+strconv.Itoa(target.port))
	jumped := func(t *testing.T, trusted ...*testSSHServer) *signIns {
		t.Helper()
		s := newSignIns(t)
		s.configure(trusted, hostBlock("target", target, "password", "ProxyJump jump"), hostBlock("jump", jump, "password"))
		target.seen()
		jump.seen()
		return s
	}

	t.Run("an unknown key of the jump host is refused", func(t *testing.T) {
		s := jumped(t, target)
		s.answer(secrets)
		failsAs(t, s.host().Start(context.Background()), SSHUnknownHostKey)
		if asked := s.questions(); len(asked) != 0 {
			t.Errorf("the application was asked %+v", asked)
		}
		content, err := os.ReadFile(s.known)
		if err != nil || strings.Contains(string(content), jump.key) {
			t.Errorf("the key of the jump host is trusted: %v\n%s", err, content)
		}
		triedNothing(t, jump, target)
	})

	t.Run("each is asked, in its own time", func(t *testing.T) {
		s := jumped(t, target, jump)
		var first sync.Once
		s.answer(func(ctx context.Context, prompt SSHAuthPrompt) (string, error) {
			first.Do(func() { time.Sleep(sshDialTimeout + 2*time.Second) })
			return secrets(ctx, prompt)
		})
		connectAndSay(t, s.host())
		if len(jump.seen()) == 0 || len(target.seen()) == 0 {
			t.Error("a server was not signed in to")
		}
	})

	t.Run("a closed question sends nothing", func(t *testing.T) {
		s := jumped(t, target, jump)
		s.answer(func(context.Context, SSHAuthPrompt) (string, error) { return "", context.Canceled })
		failsAs(t, s.host().Start(context.Background()), SSHAuthentication)
		triedNothing(t, jump, target)
	})

	t.Run("giving up while asked sends nothing", func(t *testing.T) {
		s := jumped(t, target, jump)
		s.answer(untilGivenUp)
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := s.host().Start(ctx); err == nil {
			t.Error("connected")
		}
		triedNothing(t, jump, target)
	})

	t.Run("quitting answers nothing", func(t *testing.T) {
		temporary := t.TempDir()
		t.Setenv("TMPDIR", temporary)
		t.Setenv("TMP", temporary)
		s := jumped(t, target, jump)
		asked := make(chan struct{}, 8)
		s.answer(func(ctx context.Context, prompt SSHAuthPrompt) (string, error) {
			asked <- struct{}{}
			return untilGivenUp(ctx, prompt)
		})
		h := s.host()
		result := make(chan error, 1)
		go func() { result <- h.Start(context.Background()) }()
		select {
		case <-asked:
		case err := <-result:
			t.Fatalf("connecting ended before a question: %v", err)
		case <-time.After(time.Minute):
			t.Fatal("nothing is asked")
		}
		s.prompts.Refuse()
		select {
		case err := <-result:
			if err == nil {
				t.Error("connected")
			}
		case <-time.After(30 * time.Second):
			t.Fatal("connecting goes on")
		}
		triedNothing(t, jump, target)
		s.prompts.Close()
		if left, err := filepath.Glob(filepath.Join(temporary, "vfox-plus-ssh-askpass-*")); err != nil || len(left) != 0 {
			t.Errorf("files of the sign-in stay: %q %v", left, err)
		}
	})
}

// Where no connection is shared, each command asks, one after another, and each
// question gets the whole time that a person has.
func TestQuestionsThatWaitGetTheirOwnTime(t *testing.T) {
	limit := sshAskpassPromptLimit
	sshAskpassPromptLimit = 5 * time.Second
	t.Cleanup(func() { sshAskpassPromptLimit = limit })
	s := newSignIns(t)
	server := serveSSH(t, nil, "")
	var lines []string
	if runtime.GOOS != "windows" {
		// A ControlPath of the configuration shares nothing without a ControlMaster.
		directory, err := os.MkdirTemp("/tmp", "vfox-plus-test-")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(directory) })
		lines = []string{"ControlPath " + directory + "/c"}
	}
	s.configure([]*testSSHServer{server}, hostBlock("target", server, "password", lines...))
	s.answer(func(ctx context.Context, prompt SSHAuthPrompt) (string, error) {
		select {
		case <-time.After(3 * time.Second):
			return secrets(ctx, prompt)
		case <-ctx.Done():
			return "", ctx.Err()
		}
	})
	h := s.host()
	if err := h.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	var wait sync.WaitGroup
	for range 3 {
		wait.Go(func() {
			if got, err := say(h); err != nil || got != text {
				t.Errorf("%q %v", got, err)
			}
		})
	}
	wait.Wait()
}

// key makes a key of the test in its folder, and returns its public half and the
// file that holds it.
func (s *signIns) key() (ssh.PublicKey, string) {
	s.t.Helper()
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		s.t.Fatal(err)
	}
	authorized, err := ssh.NewPublicKey(public)
	if err != nil {
		s.t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKey(private, "")
	if err != nil {
		s.t.Fatal(err)
	}
	file := filepath.Join(s.directory, "key")
	if err := os.WriteFile(file, pem.EncodeToMemory(block), 0o600); err != nil {
		s.t.Fatal(err)
	}
	return authorized, file
}

// startAgent runs an ssh-agent of the test, and returns its socket.
func startAgent(t *testing.T) string {
	t.Helper()
	// The socket of the agent has to be short.
	directory, err := os.MkdirTemp("/tmp", "vfox-plus-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(directory) })
	socket := filepath.Join(directory, "agent")
	agent := exec.Command("ssh-agent", "-D", "-a", socket) //nolint:gosec // The agent of the test.
	if err := agent.Start(); err != nil {
		t.Skipf("no ssh-agent: %v", err)
	}
	t.Cleanup(func() { _ = agent.Process.Kill(); _ = agent.Wait() })
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if _, err := os.Stat(socket); err == nil {
			return socket
		}
		if time.Now().After(deadline) {
			t.Fatal("the agent did not start")
		}
	}
}

// systemAgent is the IdentityAgent of the agent of Windows, a service of the
// system that only the ssh of Windows reaches, and skips the test without one.
func systemAgent(t *testing.T) string {
	t.Helper()
	if os.Getenv("VFOX_PLUS_TEST_SSH_CLIENT") != "" {
		t.Skip("the agent of Windows serves the ssh of Windows")
	}
	list := exec.Command(filepath.Join(os.Getenv("SystemRoot"), `System32\OpenSSH\ssh-add.exe`), "-l") //nolint:gosec // That of the system.
	output, err := list.CombinedOutput()
	// 1 says that the agent holds no key, 2 that there is none.
	var exit *exec.ExitError
	if err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1) {
		t.Skipf("no agent of Windows: %v %s", err, output)
	}
	// The ssh of Windows takes its pipe where SSH_AUTH_SOCK names none.
	return "SSH_AUTH_SOCK"
}

// With AddKeysToAgent ask, ssh asks yes or no once the server takes the key, and
// a server that wants a password besides asks for it after: the ssh of Windows
// keeps the hint of the first question in its environment for the second, which
// stays a password. The key is not added to the agent.
func TestAPasswordAfterAKeyThatSSHAsksToAdd(t *testing.T) {
	s := newSignIns(t)
	var agent string
	if runtime.GOOS == "windows" {
		agent = systemAgent(t)
	} else {
		agent = startAgent(t)
	}
	authorized, key := s.key()
	server := serveSSH(t, authorized, "")
	s.configure([]*testSSHServer{server}, hostBlock("target", server, "both",
		"IdentityFile \""+filepath.ToSlash(key)+"\"", "IdentitiesOnly yes", "IdentityAgent "+agent, "AddKeysToAgent ask"))
	s.answer(func(ctx context.Context, prompt SSHAuthPrompt) (string, error) {
		if prompt.Kind == SSHAuthConfirm {
			return "", context.Canceled
		}
		return secrets(ctx, prompt)
	})
	connectAndSay(t, s.host())
	var kinds []SSHAuthKind
	for _, question := range s.questions() {
		kinds = append(kinds, question.Kind)
	}
	if !slices.Contains(kinds, SSHAuthConfirm) || !slices.Contains(kinds, SSHAuthSecret) {
		t.Errorf("asked %+v", s.questions())
	}
}

// With AddKeysToAgent ask, ssh asks yes or no before it adds a key to the agent.
func TestTheAgentIsAskedYesOrNo(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the agent of Windows is a service of the system")
	}
	s := newSignIns(t)
	authorized, key := s.key()
	socket := startAgent(t)
	identities := func() string {
		list := exec.Command("ssh-add", "-l") //nolint:gosec // The agent of the test.
		list.Env = append(os.Environ(), "SSH_AUTH_SOCK="+socket)
		output, _ := list.CombinedOutput()
		return string(output)
	}
	server := serveSSH(t, authorized, "")
	s.configure([]*testSSHServer{server}, hostBlock("target", server, "key",
		"IdentityFile \""+filepath.ToSlash(key)+"\"", "IdentityAgent "+socket, "AddKeysToAgent ask"))
	for _, agreed := range []bool{false, true} {
		s.answer(func(_ context.Context, prompt SSHAuthPrompt) (string, error) {
			if prompt.Kind != SSHAuthConfirm {
				return "", fmt.Errorf("asked %+v", prompt)
			}
			if !agreed {
				return "", context.Canceled
			}
			return "yes", nil
		})
		h := s.host()
		connectAndSay(t, h)
		Forget(h)
		if got := identities(); strings.Contains(got, "ED25519") != agreed {
			t.Errorf("agreed %v, the agent holds %q", agreed, got)
		}
	}
	if asked := s.questions(); len(asked) != 2 {
		t.Errorf("asked %+v", asked)
	}
}
