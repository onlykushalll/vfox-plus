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

// SSH authentication prompts are answered by the application, not by a
// terminal. OpenSSH starts this executable as SSH_ASKPASS; a short-lived,
// loopback-only broker carries each prompt to the application and returns the
// answer. Passwords and verification codes never go in arguments, settings,
// logs or the environment.

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
)

// sshRefused is what vfox-plus adds to the standard error of an ssh that it ended
// because one of its prompts was not answered.
const sshRefused = "vfox-plus: SSH authentication was cancelled."

const (
	sshAskpassModeEnv     = "VFOX_PLUS_INTERNAL_SSH_ASKPASS"      //nolint:gosec // This is an internal mode flag, not a credential.
	sshAskpassInfoFileEnv = "VFOX_PLUS_INTERNAL_SSH_ASKPASS_FILE" //nolint:gosec // This names a short-lived broker file, not a credential.
	sshAskpassMaxPrompt   = 4096
	sshAskpassMaxAnswer   = 4096
	sshAskpassMaxPrompts  = 8
	sshAskpassPromptLimit = 90 * time.Second
)

var errSSHAuthUnavailable = errors.New("no application is available to answer an SSH authentication prompt")

// SSHAuthPrompts answers password, private-key passphrase and keyboard-
// interactive prompts. The application supplies the callback after it has made
// its UI. Answers are transient and are never saved.
type SSHAuthPrompts struct {
	mu     sync.RWMutex
	answer func(context.Context, string, string) (string, error)
}

// NewSSHAuthPrompts creates the prompt broker that a host and its UI share.
func NewSSHAuthPrompts() *SSHAuthPrompts { return &SSHAuthPrompts{} }

// SetPrompt sets the UI that answers prompts. It may be called after SSH hosts
// have been created; they hold this broker, not a copy of its callback.
func (p *SSHAuthPrompts) SetPrompt(answer func(context.Context, string, string) (string, error)) {
	if p == nil {
		return
	}
	p.mu.Lock()
	p.answer = answer
	p.mu.Unlock()
}

// Prompt asks the application for an answer to prompt on host.
func (p *SSHAuthPrompts) Prompt(ctx context.Context, host, prompt string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if p == nil {
		return "", errSSHAuthUnavailable
	}
	p.mu.RLock()
	answer := p.answer
	p.mu.RUnlock()
	if answer == nil {
		return "", errSSHAuthUnavailable
	}
	return answer(ctx, host, prompt)
}

// SSHAskpassMode reports whether this process was started by OpenSSH as its
// askpass helper. main must handle this mode before creating the application.
func SSHAskpassMode() bool { return os.Getenv(sshAskpassModeEnv) == "1" }

// RunSSHAskpass answers OpenSSH's askpass-helper invocation. It writes only the
// answer to stdout; failures are silent because OpenSSH reports the resulting
// authentication failure itself.
func RunSSHAskpass() int {
	if !SSHAskpassMode() || len(os.Args) < 2 {
		return 1
	}
	infoPath := os.Getenv(sshAskpassInfoFileEnv)
	prompt := os.Args[1]
	if infoPath == "" || len(prompt) > sshAskpassMaxPrompt {
		return 1
	}
	data, err := os.ReadFile(infoPath) //nolint:gosec // The helper reads the short-lived info file named for its own SSH process.
	if err != nil || len(data) > 1024 {
		return 1
	}
	var info sshAskpassInfo
	if err := json.Unmarshal(data, &info); err != nil || info.Address == "" || info.Token == "" {
		return 1
	}
	addressHost, _, err := net.SplitHostPort(info.Address)
	if err != nil || net.ParseIP(addressHost) == nil || !net.ParseIP(addressHost).IsLoopback() {
		return 1
	}

	connection, err := net.DialTimeout("tcp", info.Address, 5*time.Second)
	if err != nil {
		return 1
	}
	defer func() { _ = connection.Close() }()
	_ = connection.SetDeadline(time.Now().Add(sshAskpassPromptLimit))
	if err := json.NewEncoder(connection).Encode(sshAskpassRequest{Token: info.Token, Prompt: prompt}); err != nil {
		return 1
	}
	var response sshAskpassResponse
	if err := json.NewDecoder(io.LimitReader(connection, sshAskpassMaxAnswer+1024)).Decode(&response); err != nil || !response.OK || len(response.Answer) > sshAskpassMaxAnswer {
		return 1
	}
	if strings.ContainsAny(response.Answer, "\r\n\x00") {
		return 1
	}
	answer := []byte(response.Answer)
	defer clear(answer)
	if _, err := os.Stdout.Write(answer); err != nil {
		return 1
	}
	if _, err := os.Stdout.Write([]byte{'\n'}); err != nil {
		return 1
	}
	return 0
}

type sshAskpassRequest struct {
	Token  string `json:"token"`
	Prompt string `json:"prompt"`
}

type sshAskpassResponse struct {
	OK     bool   `json:"ok"`
	Answer string `json:"answer,omitempty"`
}

type sshAskpassInfo struct {
	Address string `json:"address"`
	Token   string `json:"token"`
}

// sshAsking are the prompts of a host, which once one of them is refused refuses
// those that wait too, without asking: the person said no, or is not there.
type sshAsking struct {
	mu     sync.Mutex
	ctx    context.Context
	cancel context.CancelFunc
	// turn is held while a prompt of the host is asked, and until a refusal of
	// it has ended those that wait for the turn.
	turn chan struct{}
}

// take waits for the turn of a prompt of the host until ctx is done, and returns
// what gives it back.
func (a *sshAsking) take(ctx context.Context) (func(), error) {
	if a == nil {
		return func() {}, ctx.Err()
	}
	a.mu.Lock()
	if a.turn == nil {
		a.turn = make(chan struct{}, 1)
	}
	turn := a.turn
	a.mu.Unlock()
	select {
	case turn <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		<-turn
		return nil, err
	}
	return func() { <-turn }, nil
}

// current is done once a prompt that is asked from now on is refused.
func (a *sshAsking) current() context.Context {
	if a == nil {
		return context.Background()
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.ctx == nil {
		a.ctx, a.cancel = context.WithCancel(context.Background())
	}
	return a.ctx
}

// refuse refuses the prompts that wait since current returned since, one of which
// was refused.
func (a *sshAsking) refuse(since context.Context) {
	if a == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.ctx == since {
		a.cancel()
		a.ctx, a.cancel = nil, nil
	}
}

// sshAuthRunner puts a one-use askpass broker around each local OpenSSH process.
// It wraps only ssh; the commands that the remote runner represents are still
// run on the host as before.
type sshAuthRunner struct {
	base    core.ProcessRunner
	program string
	askpass string
	host    string
	prompts *SSHAuthPrompts
	// asking are the prompts of the host; nil refuses each on its own.
	asking *sshAsking
}

// asks reports whether the application answers the prompts of executable.
func (r sshAuthRunner) asks(executable string) bool {
	return executable == r.program && r.askpass != "" && r.prompts != nil
}

func (r sshAuthRunner) withAskpass(executable string, options core.ProcessOptions) (*sshAskpassBroker, core.ProcessOptions, error) {
	if !r.asks(executable) {
		return nil, options, nil
	}
	broker, err := newSSHAskpassBroker(r.host, r.prompts, r.asking)
	if err != nil {
		return nil, options, fmt.Errorf("start SSH authentication prompt broker: %w", err)
	}
	environment := cloneProcessEnvironment(options.Environment)
	setProcessEnvironment(environment, "SSH_ASKPASS", r.askpass)
	setProcessEnvironment(environment, "SSH_ASKPASS_REQUIRE", "force")
	setProcessEnvironment(environment, sshAskpassModeEnv, "1")
	setProcessEnvironment(environment, sshAskpassInfoFileEnv, broker.infoFile)
	// ssh older than 8.4 knows no SSH_ASKPASS_REQUIRE, and asks the helper only
	// where there is a display and no terminal to ask in.
	if !hasProcessEnvironment(environment, "DISPLAY") {
		environment["DISPLAY"] = "vfox-plus"
	}
	options.Environment = environment
	return broker, options, nil
}

// Run implements core.ProcessRunner. An ssh that asks runs as one that is
// started, which a refused prompt can end.
func (r sshAuthRunner) Run(executable string, args []string, options core.ProcessOptions) (core.ProcessOutput, error) {
	if !r.asks(executable) {
		return r.base.Run(executable, args, options)
	}
	var output buffers
	process, err := r.Start(executable, args, options, &output)
	if err != nil {
		return core.ProcessOutput{}, err
	}
	code := process.Wait()
	output.mu.Lock()
	defer output.mu.Unlock()
	return core.ProcessOutput{
		ExitCode: code,
		Stdout:   strings.ToValidUTF8(output.stdout.String(), "\uFFFD"),
		Stderr:   strings.ToValidUTF8(output.stderr.String(), "\uFFFD"),
	}, nil
}

// Start implements core.ProcessRunner.
func (r sshAuthRunner) Start(executable string, args []string, options core.ProcessOptions, listener core.ProcessListener) (core.RunningProcess, error) {
	broker, options, err := r.withAskpass(executable, options)
	if err != nil {
		return nil, err
	}
	process, err := r.base.Start(executable, args, options, listener)
	if err != nil {
		if broker != nil {
			broker.Close()
		}
		return nil, err
	}
	if broker == nil {
		return process, nil
	}
	broker.own(process)
	return &sshAskpassProcess{RunningProcess: process, broker: broker, listener: listener}, nil
}

type sshAskpassProcess struct {
	core.RunningProcess
	broker   *sshAskpassBroker
	listener core.ProcessListener
	once     sync.Once
	told     sync.Once
}

// Wait implements core.RunningProcess. An ssh that a refused prompt ended fails
// as one that could not sign in.
func (p *sshAskpassProcess) Wait() int {
	code := p.RunningProcess.Wait()
	p.close()
	if code == 0 || !p.broker.wasRefused() {
		return code
	}
	p.told.Do(func() { p.listener.Stderr([]byte(sshRefused + "\n")) })
	return 255
}

func (p *sshAskpassProcess) Kill() {
	p.close()
	p.RunningProcess.Kill()
}

func (p *sshAskpassProcess) close() { p.once.Do(p.broker.Close) }

type sshAskpassBroker struct {
	listener net.Listener
	address  string
	token    string
	infoFile string
	host     string
	prompts  *SSHAuthPrompts
	asking   *sshAsking
	// since is the context of the prompts of the host when the broker was made.
	since    context.Context
	ctx      context.Context
	cancel   context.CancelFunc
	done     chan struct{}
	mu       sync.Mutex
	closed   bool
	active   map[net.Conn]struct{}
	workers  sync.WaitGroup
	requests int
	close    sync.Once
	// process is the ssh that asks, once it runs, and refused is set once one of
	// its prompts was not answered.
	process core.RunningProcess
	refused bool
}

// own gives the broker the ssh that asks, which it ends once a prompt of it is
// refused.
func (b *sshAskpassBroker) own(process core.RunningProcess) {
	b.mu.Lock()
	b.process = process
	refused := b.refused
	b.mu.Unlock()
	if refused {
		process.Kill()
	}
}

// refuse ends the ssh of the broker, a prompt of which was not answered, and
// refuses the prompts of the host that wait: ssh would send an empty answer, and
// ask for a password twice more.
func (b *sshAskpassBroker) refuse() {
	b.mu.Lock()
	if b.closed || b.refused {
		b.mu.Unlock()
		return
	}
	b.refused = true
	process := b.process
	b.mu.Unlock()
	b.asking.refuse(b.since)
	if process != nil {
		process.Kill()
	}
}

// wasRefused reports whether a prompt of the broker was refused.
func (b *sshAskpassBroker) wasRefused() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.refused
}

func newSSHAskpassBroker(host string, prompts *SSHAuthPrompts, asking *sshAsking) (*sshAskpassBroker, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		_ = listener.Close()
		return nil, err
	}
	token := base64.RawURLEncoding.EncodeToString(secret)
	clear(secret)
	file, err := os.CreateTemp("", "vfox-plus-ssh-askpass-*.json")
	if err != nil {
		_ = listener.Close()
		return nil, err
	}
	if err := json.NewEncoder(file).Encode(sshAskpassInfo{Address: listener.Addr().String(), Token: token}); err != nil {
		_ = file.Close()
		_ = os.Remove(file.Name())
		_ = listener.Close()
		return nil, err
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(file.Name())
		_ = listener.Close()
		return nil, err
	}
	since := asking.current()
	ctx, cancel := context.WithCancel(since)
	broker := &sshAskpassBroker{
		listener: listener, address: listener.Addr().String(), token: token, infoFile: file.Name(),
		host: host, prompts: prompts, asking: asking, since: since, ctx: ctx, cancel: cancel,
		done: make(chan struct{}), active: map[net.Conn]struct{}{},
	}
	go broker.serve()
	return broker, nil
}

func (b *sshAskpassBroker) serve() {
	defer close(b.done)
	for {
		connection, err := b.listener.Accept()
		if err != nil {
			return
		}
		b.mu.Lock()
		if b.closed {
			b.mu.Unlock()
			_ = connection.Close()
			continue
		}
		b.active[connection] = struct{}{}
		b.workers.Add(1)
		b.mu.Unlock()
		go b.handle(connection)
	}
}

func (b *sshAskpassBroker) handle(connection net.Conn) {
	defer b.workers.Done()
	defer func() {
		b.mu.Lock()
		delete(b.active, connection)
		b.mu.Unlock()
		_ = connection.Close()
	}()
	_ = connection.SetDeadline(time.Now().Add(sshAskpassPromptLimit))
	var request sshAskpassRequest
	if err := json.NewDecoder(io.LimitReader(connection, sshAskpassMaxPrompt+1024)).Decode(&request); err != nil ||
		len(request.Prompt) > sshAskpassMaxPrompt || subtle.ConstantTimeCompare([]byte(request.Token), []byte(b.token)) != 1 {
		return
	}

	b.mu.Lock()
	b.requests++
	allowed := b.requests <= sshAskpassMaxPrompts && !b.refused
	b.mu.Unlock()
	response := sshAskpassResponse{}
	release := func() {}
	if allowed {
		if done, err := b.asking.take(b.ctx); err == nil {
			release = done
			ctx, cancel := context.WithTimeout(b.ctx, sshAskpassPromptLimit)
			answer, err := b.prompts.Prompt(ctx, b.host, request.Prompt)
			cancel()
			if err == nil && len(answer) <= sshAskpassMaxAnswer && !strings.ContainsAny(answer, "\r\n\x00") {
				response.OK, response.Answer = true, answer
			}
		}
	}
	if !response.OK {
		b.refuse()
	}
	// Only now, after a refusal, is the next prompt of the host asked.
	release()
	_ = json.NewEncoder(connection).Encode(response)
}

func (b *sshAskpassBroker) Close() {
	b.close.Do(func() {
		// Closed before the prompts are cancelled, which then refuse nothing: the
		// ssh that asked has ended.
		b.mu.Lock()
		b.closed = true
		b.mu.Unlock()
		b.cancel()
		b.mu.Lock()
		_ = b.listener.Close()
		for connection := range b.active {
			_ = connection.Close()
		}
		b.mu.Unlock()
		<-b.done
		b.workers.Wait()
		b.token = ""
		if b.infoFile != "" {
			_ = os.Remove(b.infoFile)
			b.infoFile = ""
		}
	})
}

func cloneProcessEnvironment(environment map[string]string) map[string]string {
	cloned := make(map[string]string, len(environment)+5)
	for key, value := range environment {
		cloned[key] = value
	}
	return cloned
}

func hasProcessEnvironment(environment map[string]string, name string) bool {
	for key := range environment {
		if strings.EqualFold(key, name) {
			return true
		}
	}
	return false
}

func setProcessEnvironment(environment map[string]string, name, value string) {
	for key := range environment {
		if strings.EqualFold(key, name) {
			delete(environment, key)
		}
	}
	environment[name] = value
}
