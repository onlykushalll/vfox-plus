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
// logs or the environment. Where no answer can be given, the helper ends the ssh
// that asks, which may be that of a jump host rather than the one that the
// application started: ssh would else send an empty answer, and ask again. On
// Windows, where the ssh of Git has a process between itself and the helper, and
// where a child outlives its parent, the application ends the ssh that it
// started with every process that it started (see core.ProcessOptions.Tree).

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
	// sshAskpassHintEnv is how ssh tells its askpass helper what it asks for (see
	// SSHAuthKind).
	sshAskpassHintEnv    = "SSH_ASKPASS_PROMPT" //nolint:gosec // A variable of OpenSSH, not a credential.
	sshAskpassMaxPrompt  = 4096
	sshAskpassMaxAnswer  = 4096
	sshAskpassMaxPrompts = 8
	// sshAskpassExchange bounds each message between the helper and the
	// application, but not the time that a person takes in between.
	sshAskpassExchange = 10 * time.Second
)

// sshAskpassPromptLimit is how long a person has to answer a question, from when
// it is put to them.
var sshAskpassPromptLimit = 90 * time.Second

// hostKeyQuestions are how ssh asks whether to trust a key of a host that it does
// not know, which no answer of vfox+ accepts.
var hostKeyQuestions = []string{"continue connecting (yes/no", "Please type 'yes'"}

// updatedHostKeysQuestion is how ssh asks, with UpdateHostKeys=ask, whether to
// keep the further keys that a host offers, which vfox+ leaves to a terminal.
const updatedHostKeysQuestion = "Accept updated hostkeys?"

var (
	errSSHAuthUnavailable = errors.New("no application is available to answer an SSH authentication prompt")
	errSSHAuthTooMany     = errors.New("ssh asked too often")
)

// SSHAuthKind is what OpenSSH asks of a person.
type SSHAuthKind string

const (
	// SSHAuthSecret asks for a password, a passphrase or a code.
	SSHAuthSecret SSHAuthKind = "secret"
	// SSHAuthConfirm asks whether ssh may do something, such as add a key to the
	// agent.
	SSHAuthConfirm SSHAuthKind = "confirm"
	// SSHAuthNotice tells of something to do elsewhere, such as touching a
	// security key: ssh goes on once it is done, and the question goes.
	SSHAuthNotice SSHAuthKind = "notice"
)

// sshAuthKind is the kind of prompt, which ssh says with hint, the value of
// SSH_ASKPASS_PROMPT. The ssh of Windows keeps the hint of a question of yes or
// no in its environment for the questions that follow, such as a password, so
// that only a question of its own that ends as one does counts as one: those of
// a server, which ssh heads with the user and the host in parentheses, do not.
func sshAuthKind(hint, prompt string) SSHAuthKind {
	switch hint {
	case "confirm":
		if strings.HasSuffix(strings.TrimRight(prompt, " "), "?") && !strings.HasPrefix(prompt, "(") {
			return SSHAuthConfirm
		}
	case "none":
		return SSHAuthNotice
	}
	return SSHAuthSecret
}

// SSHAuthPrompt is a question of OpenSSH about a host.
type SSHAuthPrompt struct {
	// Host is the name of the host that the application signs in to.
	Host string
	// Text is the question in the words of ssh, such as whose password it asks
	// for: through a jump host, that of the jump host.
	Text string
	Kind SSHAuthKind
}

// SSHAuthPrompts answers the questions of OpenSSH: passwords, private-key
// passphrases and keyboard-interactive challenges, whether ssh may do something
// and what to do elsewhere. The application supplies the callback after it has
// made its UI. Answers are transient and are never saved.
type SSHAuthPrompts struct {
	mu     sync.Mutex
	answer func(context.Context, SSHAuthPrompt) (string, error)
	// quitting is done once nobody answers any more, as the application quits.
	quitting context.Context
	quit     context.CancelFunc
	// brokers are those of the sign-ins that run.
	brokers map[*sshAskpassBroker]struct{}
}

// NewSSHAuthPrompts creates the prompt broker that a host and its UI share.
func NewSSHAuthPrompts() *SSHAuthPrompts { return &SSHAuthPrompts{} }

// SetPrompt sets the UI that answers prompts. It may be called after SSH hosts
// have been created; they hold this broker, not a copy of its callback.
//
// For SSHAuthSecret, answer returns the answer; for SSHAuthConfirm, no error
// agrees. For SSHAuthNotice, it shows the notice until ctx is done, and returns
// before that only where the person gives up signing in. An error otherwise is
// that of a person who closed the question.
func (p *SSHAuthPrompts) SetPrompt(answer func(ctx context.Context, prompt SSHAuthPrompt) (string, error)) {
	if p == nil {
		return
	}
	p.mu.Lock()
	p.answer = answer
	p.mu.Unlock()
}

// Prompt asks the application for an answer to prompt.
func (p *SSHAuthPrompts) Prompt(ctx context.Context, prompt SSHAuthPrompt) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if p == nil {
		return "", errSSHAuthUnavailable
	}
	p.mu.Lock()
	answer, quitting := p.answer, p.quittingLocked()
	p.mu.Unlock()
	if answer == nil || quitting.Err() != nil {
		return "", errSSHAuthUnavailable
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer context.AfterFunc(quitting, cancel)()
	return answer(ctx, prompt)
}

// quittingLocked is done once nobody answers any more. The caller holds p.mu.
func (p *SSHAuthPrompts) quittingLocked() context.Context {
	if p.quitting == nil {
		p.quitting, p.quit = context.WithCancel(context.Background())
	}
	return p.quitting
}

// Refuse ends the questions that wait and refuses those that come: nobody
// answers them any more, as the application quits. The ssh that asks one ends.
func (p *SSHAuthPrompts) Refuse() {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.quittingLocked()
	p.quit()
}

// Close is Refuse, ends the ssh whose questions still wait, and removes what the
// sign-ins that still run leave on disk, as the application quits.
func (p *SSHAuthPrompts) Close() {
	if p == nil {
		return
	}
	p.Refuse()
	p.mu.Lock()
	brokers := make([]*sshAskpassBroker, 0, len(p.brokers))
	for b := range p.brokers {
		brokers = append(brokers, b)
	}
	p.mu.Unlock()
	for _, b := range brokers {
		// Ended before its broker goes: the helper that asks would end only the
		// process between it and the ssh of Git, which would send an empty answer
		// to a jump host. An ssh that asks nothing goes on, such as one that ends a
		// command on its host.
		if b.pending() {
			b.refuse()
		}
		b.Close()
	}
}

// track keeps b until it closes.
func (p *SSHAuthPrompts) track(b *sshAskpassBroker) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.brokers == nil {
		p.brokers = map[*sshAskpassBroker]struct{}{}
	}
	p.brokers[b] = struct{}{}
}

func (p *SSHAuthPrompts) untrack(b *sshAskpassBroker) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.brokers, b)
}

// SSHAskpassMode reports whether this process was started by OpenSSH as its
// askpass helper. main must handle this mode before creating the application.
func SSHAskpassMode() bool { return os.Getenv(sshAskpassModeEnv) == "1" }

// RunSSHAskpass answers OpenSSH's askpass-helper invocation. It writes only the
// answer to stdout. Where the application gives none, it ends the ssh that asks,
// which would else send an empty answer; where the application declines, ssh
// takes the failure of the helper for "no". Failures are silent: ssh reports what
// follows.
func RunSSHAskpass() int {
	if !SSHAskpassMode() || len(os.Args) < 2 {
		return 1
	}
	// The ssh that asks, taken first, while it certainly is the parent.
	asking := parentProcess()
	kind := sshAuthKind(os.Getenv(sshAskpassHintEnv), os.Args[1])
	response, err := askApplication(sshAskpassRequest{Kind: kind, Prompt: os.Args[1]})
	switch {
	case err == nil && response.OK:
		if writeAnswer(response.Answer) != nil {
			return 1
		}
		return 0
	case err == nil && response.Decline:
	case err == nil || kind == SSHAuthSecret:
		// Neither answered nor declined, or the application cannot be asked: a
		// notice that cannot be shown or a question of yes or no is just refused.
		asking.end()
	}
	return 1
}

// askApplication puts request to the application that started ssh, and waits for
// as long as it takes.
func askApplication(request sshAskpassRequest) (sshAskpassResponse, error) {
	var response sshAskpassResponse
	infoPath := os.Getenv(sshAskpassInfoFileEnv)
	if infoPath == "" || len(request.Prompt) > sshAskpassMaxPrompt {
		return response, errSSHAuthUnavailable
	}
	data, err := os.ReadFile(infoPath) //nolint:gosec // The helper reads the short-lived info file named for its own SSH process.
	if err != nil || len(data) > 1024 {
		return response, errors.Join(errSSHAuthUnavailable, err)
	}
	var info sshAskpassInfo
	if err := json.Unmarshal(data, &info); err != nil || info.Address == "" || info.Token == "" {
		return response, errors.Join(errSSHAuthUnavailable, err)
	}
	addressHost, _, err := net.SplitHostPort(info.Address)
	if err != nil || net.ParseIP(addressHost) == nil || !net.ParseIP(addressHost).IsLoopback() {
		return response, errors.Join(errSSHAuthUnavailable, err)
	}
	connection, err := net.DialTimeout("tcp", info.Address, sshAskpassExchange)
	if err != nil {
		return response, err
	}
	defer func() { _ = connection.Close() }()
	request.Token = info.Token
	_ = connection.SetDeadline(time.Now().Add(sshAskpassExchange))
	if err := json.NewEncoder(connection).Encode(request); err != nil {
		return response, err
	}
	// A person answers in their own time; the application ends the connection
	// where it gives no answer.
	_ = connection.SetDeadline(time.Time{})
	if err := json.NewDecoder(io.LimitReader(connection, sshAskpassMaxAnswer+1024)).Decode(&response); err != nil {
		return sshAskpassResponse{}, err
	}
	if response.OK && (len(response.Answer) > sshAskpassMaxAnswer || strings.ContainsAny(response.Answer, "\r\n\x00")) {
		return sshAskpassResponse{}, errSSHAuthUnavailable
	}
	return response, nil
}

// writeAnswer writes answer to standard output, where ssh reads it.
func writeAnswer(answer string) error {
	line := []byte(answer + "\n")
	defer clear(line)
	_, err := os.Stdout.Write(line)
	return err
}

// askingProcess is the process that started the askpass helper: the ssh that
// asks.
type askingProcess struct {
	pid     int
	process *os.Process
}

// parentProcess is the process that started this one.
func parentProcess() askingProcess {
	pid := os.Getppid()
	process, err := os.FindProcess(pid)
	if err != nil {
		return askingProcess{}
	}
	return askingProcess{pid: pid, process: process}
}

// end ends the ssh that asks, unless it has ended: the helper of one that ended
// has another parent, which must be left alone.
func (a askingProcess) end() {
	if a.process == nil || a.pid <= 1 || os.Getppid() != a.pid {
		return
	}
	_ = a.process.Kill()
}

type sshAskpassRequest struct {
	Token  string      `json:"token"`
	Kind   SSHAuthKind `json:"kind"`
	Prompt string      `json:"prompt"`
}

// sshAskpassResponse is what the application tells the helper: an answer, or
// that it declines, which ssh takes for "no"; neither ends the ssh that asks.
type sshAskpassResponse struct {
	OK      bool   `json:"ok"`
	Answer  string `json:"answer,omitempty"`
	Decline bool   `json:"decline,omitempty"`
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
	// name is the name of the host as the person sees it now.
	name    func() string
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
	broker, err := newSSHAskpassBroker(r.name, r.prompts, r.asking)
	if err != nil {
		return nil, options, fmt.Errorf("start SSH authentication prompt broker: %w", err)
	}
	environment := cloneProcessEnvironment(options.Environment)
	// ssh sets the hint only of what it asks so: one of the application would
	// stand for each of the others.
	deleteProcessEnvironment(environment, sshAskpassHintEnv)
	setProcessEnvironment(environment, "SSH_ASKPASS", r.askpass)
	setProcessEnvironment(environment, "SSH_ASKPASS_REQUIRE", "force")
	setProcessEnvironment(environment, sshAskpassModeEnv, "1")
	setProcessEnvironment(environment, sshAskpassInfoFileEnv, broker.infoFile)
	// ssh older than 8.4 knows no SSH_ASKPASS_REQUIRE, and asks the helper only
	// where there is a display and no terminal to ask in: it starts without the
	// terminal that the application may have been started from.
	if !hasProcessEnvironment(environment, "DISPLAY") {
		environment["DISPLAY"] = "vfox-plus"
	}
	options.Environment = environment
	options.NewSession = true
	// Refusing a prompt ends the ssh of a jump host with the rest.
	options.Tree = true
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
		Stdout:   strings.ToValidUTF8(output.stdout.String(), "�"),
		Stderr:   strings.ToValidUTF8(output.stderr.String(), "�"),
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

// Kill implements core.RunningProcess. ssh ends before the questions that it
// asks do, so that no empty answer reaches it; the helper of another ssh, as that
// of a jump host, ends that one.
func (p *sshAskpassProcess) Kill() {
	p.RunningProcess.Kill()
	p.close()
}

func (p *sshAskpassProcess) close() { p.once.Do(p.broker.Close) }

type sshAskpassBroker struct {
	listener net.Listener
	address  string
	token    string
	infoFile string
	name     func() string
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
// refuses the prompts of the host that wait.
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

// pending reports whether a helper waits for what the application says to its
// question.
func (b *sshAskpassBroker) pending() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.active) > 0
}

// wasRefused reports whether a prompt of the broker was refused.
func (b *sshAskpassBroker) wasRefused() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.refused
}

func newSSHAskpassBroker(name func() string, prompts *SSHAuthPrompts, asking *sshAsking) (*sshAskpassBroker, error) {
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
		name: name, prompts: prompts, asking: asking, since: since, ctx: ctx, cancel: cancel,
		done: make(chan struct{}), active: map[net.Conn]struct{}{},
	}
	prompts.track(broker)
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
		b.mu.Unlock()
		go b.handle(connection)
	}
}

func (b *sshAskpassBroker) handle(connection net.Conn) {
	defer func() {
		b.mu.Lock()
		delete(b.active, connection)
		b.mu.Unlock()
		_ = connection.Close()
	}()
	_ = connection.SetDeadline(time.Now().Add(sshAskpassExchange))
	var request sshAskpassRequest
	if err := json.NewDecoder(io.LimitReader(connection, sshAskpassMaxPrompt+1024)).Decode(&request); err != nil ||
		len(request.Prompt) > sshAskpassMaxPrompt || subtle.ConstantTimeCompare([]byte(request.Token), []byte(b.token)) != 1 {
		return
	}
	_ = connection.SetDeadline(time.Time{})
	// The helper ends where ssh wants no answer any more, as ssh ends the notice of
	// a security key once the key was touched: its question goes with it.
	ctx, cancel := context.WithCancel(b.ctx)
	defer cancel()
	gone := make(chan struct{})
	go func() {
		var nothing [1]byte
		_, _ = connection.Read(nothing[:])
		close(gone)
		cancel()
	}()
	if containsAny(request.Prompt, hostKeyQuestions) {
		// ssh asks where StrictHostKeyChecking is "ask", as it is for a jump host
		// unless its configuration says otherwise: the ssh of a jump host gets none
		// of the options of the destination. ssh fails, and says that the key is
		// not known.
		b.respond(connection, sshAskpassResponse{Decline: true})
		return
	}
	if strings.HasPrefix(request.Prompt, updatedHostKeysQuestion) {
		b.respond(connection, sshAskpassResponse{OK: true, Answer: "no"})
		return
	}
	answer, late, release, err := b.ask(ctx, request)
	// Only once a refusal has ended those that wait is the next prompt of the host
	// asked.
	defer release()
	select {
	case <-gone:
		return
	default:
	}
	switch {
	case request.Kind == SSHAuthConfirm:
		if err != nil {
			b.respond(connection, sshAskpassResponse{Decline: true})
			return
		}
		b.respond(connection, sshAskpassResponse{OK: true, Answer: "yes"})
	case request.Kind == SSHAuthNotice:
		// A notice that stayed unanswered goes, and ssh goes on waiting; one that
		// the person closed ends the sign-in.
		if err != nil && !late {
			b.refuse()
			b.respond(connection, sshAskpassResponse{})
		}
	case err == nil && len(answer) <= sshAskpassMaxAnswer && !strings.ContainsAny(answer, "\r\n\x00"):
		b.respond(connection, sshAskpassResponse{OK: true, Answer: answer})
	default:
		b.refuse()
		b.respond(connection, sshAskpassResponse{})
	}
}

// ask puts request to the application once the questions of the host before it
// are answered, and gives them sshAskpassPromptLimit from then on; late reports
// that nobody answered in that time. release gives the turn back.
func (b *sshAskpassBroker) ask(ctx context.Context, request sshAskpassRequest) (answer string, late bool, release func(), err error) {
	release = func() {}
	b.mu.Lock()
	b.requests++
	allowed := b.requests <= sshAskpassMaxPrompts && !b.refused
	b.mu.Unlock()
	if !allowed {
		return "", false, release, errSSHAuthTooMany
	}
	done, err := b.asking.take(ctx)
	if err != nil {
		return "", false, release, err
	}
	limited, cancel := context.WithTimeout(ctx, sshAskpassPromptLimit)
	defer cancel()
	name := ""
	if b.name != nil {
		name = b.name()
	}
	answer, err = b.prompts.Prompt(limited, SSHAuthPrompt{Host: name, Text: request.Prompt, Kind: request.Kind})
	late = err != nil && ctx.Err() == nil && errors.Is(limited.Err(), context.DeadlineExceeded)
	return answer, late, done, err
}

// respond tells the helper at the other end of connection what to do.
func (b *sshAskpassBroker) respond(connection net.Conn, response sshAskpassResponse) {
	_ = connection.SetWriteDeadline(time.Now().Add(sshAskpassExchange))
	_ = json.NewEncoder(connection).Encode(response)
}

// Close ends the broker, whose prompts go; the helpers that wait for an answer
// end the ssh that asked, where it still runs. It waits for nothing of the
// application, which may ask it from the thread that shows the prompts.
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
		if b.infoFile != "" {
			_ = os.Remove(b.infoFile)
		}
		b.prompts.untrack(b)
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
	deleteProcessEnvironment(environment, name)
	environment[name] = value
}

// deleteProcessEnvironment removes name, in whatever case it is written, as
// Windows reads variables.
func deleteProcessEnvironment(environment map[string]string, name string) {
	for key := range environment {
		if strings.EqualFold(key, name) {
			delete(environment, key)
		}
	}
}
