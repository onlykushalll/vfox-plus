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

// The commands of an SSH host that the user connected to share one connection,
// as ssh shares one with ControlMaster, so that a host that asks for a password
// or a verification code is asked once (see
// docs/en/dev/environments.md#sharing-a-connection). The application holds the
// connection as a process of its own: an ssh that runs cat on the host with its
// standard input held open, which ends when the application ends, however it
// ends, so that no connection of the application outlives it. The ssh of Windows
// shares none, and where the configuration of ssh shares the connections of a
// host itself, it goes on doing so.

package env

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
)

// sshShare is the connection that the commands of a host share. Its zero value
// holds none.
type sshShare struct {
	mu sync.Mutex
	// master holds the connection, nil without one.
	master *sshMaster
	// opening is the one that is being opened, nil while none is.
	opening *sshOpening
	// never is set once the commands of the host cannot share one, as where the
	// configuration of ssh shares them itself.
	never atomic.Bool
}

// sshOpening is a connection that is being opened, which the commands that need
// it wait for; it is given up once none of them waits any more.
type sshOpening struct {
	done    chan struct{}
	err     error
	waiting int
	cancel  context.CancelFunc
}

// sshMaster is the ssh that holds a shared connection.
type sshMaster struct {
	// socket is in a directory of its own.
	socket string
	// input is the write end of its standard input.
	input *os.File
	// done is closed once it ended.
	done chan struct{}
}

// close ends the connection once the commands that use it have ended: the cat
// that holds it reads the end of its input, and ssh ends with its last session.
// The socket goes at once, so that nothing connects to it anymore, and with it
// what the application would leave behind if it quit meanwhile.
func (m *sshMaster) close() {
	_ = m.input.Close()
	_ = os.RemoveAll(filepath.Dir(m.socket))
}

// ended reports whether the ssh of the connection has ended.
func (m *sshMaster) ended() bool {
	select {
	case <-m.done:
		return true
	default:
		return false
	}
}

// shares reports whether the commands of the host can share a connection.
func (h *sshHost) shares() bool { return h.host.OS != "windows" && !h.link.shared.never.Load() }

// current is the connection that the commands of the host share now, or nil.
func (h *sshHost) current() *sshMaster {
	s := &h.link.shared
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.master == nil || s.master.ended() {
		return nil
	}
	return s.master
}

// share opens a connection for the commands of the host to share, unless there
// is one or they share none, and waits for it until ctx is done. One that is
// being opened is waited for, so that its prompts are asked once.
func (h *sshHost) share(ctx context.Context) error {
	if !h.shares() {
		return nil
	}
	s := &h.link.shared
	s.mu.Lock()
	if s.master != nil && !s.master.ended() {
		s.mu.Unlock()
		return nil
	}
	opening := s.opening
	if opening == nil {
		// The time that a person has to answer is that of a connection, not of the
		// command that happened to need it first.
		own, cancel := context.WithTimeout(context.WithoutCancel(ctx), sshConnectTimeout)
		opening = &sshOpening{done: make(chan struct{}), cancel: cancel}
		s.master, s.opening = nil, opening
		go h.finishOpening(own, opening)
	}
	opening.waiting++
	s.mu.Unlock()
	select {
	case <-opening.done:
		return opening.err
	case <-ctx.Done():
		s.mu.Lock()
		defer s.mu.Unlock()
		opening.waiting--
		if opening.waiting == 0 && s.opening == opening {
			s.opening = nil
			opening.cancel()
		}
		return ctx.Err()
	}
}

// finishOpening opens the connection of opening and keeps it, unless it was
// given up meanwhile.
func (h *sshHost) finishOpening(ctx context.Context, opening *sshOpening) {
	defer opening.cancel()
	master, err := h.open(ctx)
	if h.forgotten.Load() {
		err = ErrForgotten
	}
	s := &h.link.shared
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.opening == opening && err == nil {
		s.master = master
	} else if master != nil {
		master.close()
	}
	if s.opening == opening {
		s.opening = nil
	}
	opening.err = err
	close(opening.done)
}

// unshare ends the shared connection once the commands that use it have ended,
// and gives up one that is being opened.
func (h *sshHost) unshare() {
	s := &h.link.shared
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.master != nil {
		s.master.close()
		s.master = nil
	}
	if s.opening != nil {
		s.opening.cancel()
		s.opening = nil
	}
}

// open opens a connection for the commands of the host to share: nil without an
// error where they share none.
func (h *sshHost) open(ctx context.Context) (*sshMaster, error) {
	configured, known, err := h.configure(ctx)
	switch {
	case err != nil:
		return nil, err
	case !known:
		// The command that runs next says what is wrong.
		return nil, nil
	case configured:
		h.link.shared.never.Store(true)
		return nil, nil
	}
	directory, socket, err := socketDirectory(h.host.Environment)
	if err != nil {
		h.link.shared.never.Store(true)
		return nil, nil
	}
	input, hold, err := os.Pipe()
	if err != nil {
		return nil, errors.Join(err, os.Remove(directory))
	}
	options := h.transport().options(nil)
	options.Stdin = input
	arguments := append([]string{"-o", "ControlMaster=yes", "-o", "ControlPersist=no", "-o", "ControlPath=" + socket},
		h.compose([]string{"cat"})...)
	output := &sshMasterOutput{ready: make(chan struct{})}
	process, err := h.authRunner().Start(h.program, arguments, options, output)
	_ = input.Close() // The child holds its own.
	if err != nil {
		return nil, errors.Join(err, hold.Close(), os.Remove(directory))
	}
	master := &sshMaster{socket: socket, input: hold, done: make(chan struct{})}
	exited := make(chan int, 1)
	go func() {
		exited <- process.Wait()
		close(master.done)
		_ = hold.Close()
		_ = os.RemoveAll(directory)
	}()
	select {
	case <-output.ready:
		// Signed in, it asks no more: the broker of its prompts goes, which would
		// else stay as long as the connection.
		if asked, ok := process.(*sshAskpassProcess); ok {
			asked.close()
		}
		if info, err := os.Lstat(socket); err != nil || info.Mode()&os.ModeSocket == 0 {
			// ssh could not make the socket, and holds a connection that no command
			// would use.
			h.link.shared.never.Store(true)
			master.close()
			return nil, nil
		}
		return master, nil
	case code := <-exited:
		return nil, h.failure(core.ProcessOutput{ExitCode: code, Stderr: output.said()}, false)
	case <-ctx.Done():
		process.Kill()
		return nil, ctx.Err()
	}
}

// configure reads the configuration of ssh for the host: whether it reaches the
// host through a jump host or a proxy command, which the host keeps (see
// options), and whether it shares the connections of the host itself, with a
// ControlPath (shared). known is false where ssh does not say what its
// configuration is.
func (h *sshHost) configure(ctx context.Context) (shared, known bool, err error) {
	output, err := collect(ctx, h.host.Runner, h.program, append([]string{"-G"}, h.options()...), h.transport().options(nil))
	if err != nil || output.code != 0 {
		return false, false, err
	}
	proxied := false
	for line := range strings.Lines(string(output.stdout)) {
		name, value, found := strings.Cut(strings.TrimSpace(line), " ")
		if !found || value == "none" {
			continue
		}
		switch strings.ToLower(name) {
		case "controlpath":
			shared = true
		case "proxyjump", "proxycommand":
			proxied = true
		}
	}
	h.link.proxied.Store(proxied)
	return shared, true, nil
}

// maxSocketPath is the longest path of a socket that ssh can make: the 104 bytes
// of sun_path of macOS (108 of Linux), one of which ends it, less the 17 of the
// suffix under which ssh makes the socket.
const maxSocketPath = 104 - 1 - 17

// socketDirectory makes a directory for the user only that holds the socket of a
// shared connection: in the runtime directory of the session, where the path
// stays short enough, else in /tmp.
func socketDirectory(environment map[string]string) (directory, socket string, err error) {
	for _, base := range []string{environment["XDG_RUNTIME_DIR"], "/tmp"} {
		// ssh reads `%` as a token, and splits the value of an option at spaces.
		if !filepath.IsAbs(base) || strings.ContainsAny(base, " \t\"'%") {
			continue
		}
		if directory, err = os.MkdirTemp(base, "vfox-plus-ssh-"); err != nil {
			continue
		}
		if socket = filepath.Join(directory, "s"); len(socket) <= maxSocketPath {
			return directory, socket, nil
		}
		_ = os.Remove(directory)
	}
	return "", "", errors.New("there is no directory for the socket of a shared SSH connection")
}

// sshMasterOutput is what the ssh of a shared connection writes.
type sshMasterOutput struct {
	// ready is closed once the command of the connection runs on the host.
	ready chan struct{}

	mu             sync.Mutex
	stdout, stderr []byte
	connected      bool
}

// Stdout implements core.ProcessListener.
func (o *sshMasterOutput) Stdout(chunk []byte) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.connected {
		return
	}
	o.stdout = append(o.stdout, chunk...)
	if _, found := cutOutput(o.stdout); found {
		o.connected, o.stdout = true, nil
		close(o.ready)
	} else if len(o.stdout) > maxPreamble {
		o.stdout = o.stdout[len(o.stdout)-len(outputMarker):]
	}
}

// Stderr implements core.ProcessListener.
func (o *sshMasterOutput) Stderr(chunk []byte) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.stderr = append(o.stderr, chunk...)
	if len(o.stderr) > maxPreamble {
		o.stderr = o.stderr[len(o.stderr)-maxPreamble:]
	}
}

// said is what ssh wrote to standard error.
func (o *sshMasterOutput) said() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return strings.ToValidUTF8(string(o.stderr), "�")
}

// sshShareEnded is what vfox-plus adds to the standard error of a command whose
// shared connection ended under it, of which ssh says nothing.
const sshShareEnded = "vfox-plus: the shared SSH connection to the host closed."

// sshShareEndWait is how long a command that ssh ended with the code of its own
// waits to learn that its shared connection ended with it.
const sshShareEndWait = 500 * time.Millisecond

// sshSharedRunner runs the ssh of the commands of a host over the connection that
// they share, while there is one.
type sshSharedRunner struct {
	base core.ProcessRunner
	host *sshHost
}

// use adds to the arguments of ssh those that use the shared connection, when
// there is one, which it returns too.
func (r sshSharedRunner) use(executable string, args []string) ([]string, *sshMaster) {
	if executable != r.host.program {
		return args, nil
	}
	master := r.host.current()
	if master == nil {
		return args, nil
	}
	return append([]string{"-o", "ControlMaster=no", "-o", "ControlPath=" + master.socket}, args...), master
}

// lost reports whether the shared connection of a command that ssh ended with
// code ended with it.
func lost(master *sshMaster, code int) bool {
	if master == nil || code != 255 {
		return false
	}
	select {
	case <-master.done:
		return true
	case <-time.After(sshShareEndWait):
		return false
	}
}

// Run implements core.ProcessRunner.
func (r sshSharedRunner) Run(executable string, args []string, options core.ProcessOptions) (core.ProcessOutput, error) {
	args, master := r.use(executable, args)
	output, err := r.base.Run(executable, args, options)
	if err == nil && lost(master, output.ExitCode) {
		output.Stderr += sshShareEnded + "\n"
	}
	return output, err
}

// Start implements core.ProcessRunner.
func (r sshSharedRunner) Start(executable string, args []string, options core.ProcessOptions, listener core.ProcessListener) (core.RunningProcess, error) {
	args, master := r.use(executable, args)
	process, err := r.base.Start(executable, args, options, listener)
	if err != nil || master == nil {
		return process, err
	}
	return &sshSharedProcess{RunningProcess: process, master: master, listener: listener}, nil
}

// sshSharedProcess is a command that uses a shared connection.
type sshSharedProcess struct {
	core.RunningProcess
	master   *sshMaster
	listener core.ProcessListener
	told     sync.Once
}

// Wait implements core.RunningProcess.
func (p *sshSharedProcess) Wait() int {
	code := p.RunningProcess.Wait()
	p.told.Do(func() {
		if lost(p.master, code) {
			p.listener.Stderr([]byte(sshShareEnded + "\n"))
		}
	})
	return code
}
