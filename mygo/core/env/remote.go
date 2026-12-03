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

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
)

// The wrapper runs a command inside an environment that a program such as
// wsl.exe or docker reaches into. It says which process it is, which the command
// keeps, so that it can be asked to end; changes into the directory; reads the
// changes of the environment from its input, a line `NAME=value` or `-NAME` each,
// up to an empty line; and becomes the command, which reads the rest of the input
// when there is one. The values never appear on a command line, which every user
// of the machine can read, and need no quoting.
//
// It is one line, for the command lines of Windows, and its variables have names
// that no environment uses, since it must not change them.
const wrapper = `echo "` + marker + `$$" >&2; cd -- "$1" || exit 126; vfox_plus_input=$2; shift 2; ` +
	`while IFS= read -r vfox_plus_line; do case $vfox_plus_line in '') break ;; -*) unset "${vfox_plus_line#-}" ;; *) export "$vfox_plus_line" ;; esac; done; ` +
	`if [ "$vfox_plus_input" = yes ]; then exec "$@"; fi; exec "$@" </dev/null`

// marker starts the line that the wrapper writes to standard error first, which
// ends with its process.
const marker = "vfox-plus-process "

// wrapperName is what the wrapper calls itself ($0).
const wrapperName = "vfox-plus"

// killGrace is how long a command that was asked to end may take before the
// program that reaches into the environment is ended too.
const killGrace = 10 * time.Second

// transport is how a program of the machine of the application, or of a
// distribution, runs a command inside an environment.
type transport struct {
	// runner spawns the program, with environment, in directory.
	runner      core.ProcessRunner
	environment map[string]string
	directory   string
	// program is the program, and prefix what comes before the command inside:
	// `--distribution Ubuntu --exec` of wsl.exe, or `exec -i <container>` of
	// docker.
	program string
	prefix  []string
	// compose, when set, makes the arguments of the program that run argv
	// inside, instead of prefix and argv, such as those of ssh, which sends one
	// command that the login shell of the host reads.
	compose func(argv []string) []string
	// framed reports that what a command writes to standard output follows the
	// line outputMarker: what comes before it, such as what the startup files of
	// a login shell print, is dropped.
	framed bool
	// failure, when set, says why the program ended without the command, where
	// the wrapper did not run (ran is false), or took the command with it, such
	// as a connection that was lost; nil leaves the output to the caller.
	failure func(output core.ProcessOutput, ran bool) error
	// slots, when set, holds a token for each command that connects to the
	// environment, so that no more than its capacity connect at once.
	slots chan struct{}
	// before, when set, is asked before each command whether it may run, and
	// readies what it needs to.
	before func(ctx context.Context) error
	// holds, when set, reports that a command that connects keeps its slot until
	// it ends, as where each one takes a session of a shared connection.
	holds func() bool
	// patience, when set, is how long a short look into the environment may take,
	// instead of connectTimeout: as where a person may be asked to sign in.
	patience time.Duration
}

// limit is how long a short look into the environment may take.
func (t transport) limit() time.Duration {
	if t.patience > 0 {
		return t.patience
	}
	return connectTimeout
}

// limitOf is how long a short look into the environment that runner reaches may
// take.
func limitOf(runner core.ProcessRunner) time.Duration {
	if remote, ok := runner.(*remoteRunner); ok {
		return remote.transport.limit()
	}
	return connectTimeout
}

// allowed asks before whether a command may run.
func (t transport) allowed(ctx context.Context) error {
	if t.before == nil {
		return nil
	}
	return t.before(ctx)
}

// arguments are the arguments of the program that run argv inside.
func (t transport) arguments(argv ...string) []string {
	if t.compose != nil {
		return t.compose(argv)
	}
	return append(slices.Clone(t.prefix), argv...)
}

// enter waits for a slot of the transport, until ctx is done, and returns what
// frees it.
func (t transport) enter(ctx context.Context) (func(), error) {
	if t.slots == nil {
		return func() {}, nil
	}
	select {
	case t.slots <- struct{}{}:
		return sync.OnceFunc(func() { <-t.slots }), nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (t transport) options(input []byte) core.ProcessOptions {
	return core.ProcessOptions{WorkingDirectory: t.directory, Environment: t.environment, Input: input}
}

// remoteRunner is a core.ProcessRunner that runs processes in an environment.
type remoteRunner struct {
	transport transport
	// native is the environment that a process inside gets when none is changed.
	native map[string]string
	// grace overrides killGrace in tests.
	grace time.Duration
}

var _ core.ProcessRunner = (*remoteRunner)(nil)

// command returns the arguments of the program and its input, for executable
// with args and options. A nil environment keeps that of the environment; an
// empty directory is the root.
func (r *remoteRunner) command(executable string, args []string, options core.ProcessOptions) ([]string, []byte) {
	directory := options.WorkingDirectory
	if directory == "" {
		directory = "/"
	}
	input := "no"
	if options.Input != nil {
		input = "yes"
	}
	argv := append([]string{"sh", "-c", wrapper, wrapperName, directory, input, executable}, args...)
	var stdin bytes.Buffer
	for _, line := range changes(r.native, options.Environment) {
		stdin.WriteString(line)
		stdin.WriteByte('\n')
	}
	stdin.WriteByte('\n')
	stdin.Write(options.Input)
	return r.transport.arguments(argv...), stdin.Bytes()
}

var variableName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// changes are the lines that turn the environment native into wanted: nothing
// for a nil one. A variable whose name a shell cannot set, and a value of
// several lines, are left as they are.
func changes(native, wanted map[string]string) []string {
	if wanted == nil {
		return nil
	}
	var lines []string
	for _, name := range slices.Sorted(maps.Keys(native)) {
		if _, ok := wanted[name]; !ok && variableName.MatchString(name) {
			lines = append(lines, "-"+name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(wanted)) {
		value := wanted[name]
		if old, ok := native[name]; ok && old == value {
			continue
		}
		if variableName.MatchString(name) && !strings.ContainsAny(value, "\n\r\x00") {
			lines = append(lines, name+"="+value)
		}
	}
	return lines
}

// outputMarker is the line that precedes, on standard output, what a command of
// a framed transport writes there.
const outputMarker = "vfox-plus-output\n"

// cutOutput drops what comes before the output of a command of a framed
// transport and reports whether the marker was found. The marker may follow other
// text on its line, which a startup file printed without ending it.
func cutOutput(stdout []byte) (rest []byte, found bool) {
	_, rest, found = bytes.Cut(stdout, []byte(outputMarker))
	return rest, found
}

// cutMarker finds the line of the wrapper in what a command wrote to standard
// error, and returns the process that it names and what follows it: what comes
// before is of the program that reaches into the environment, such as a warning
// of wsl.exe.
func cutMarker(stderr []byte) (process int, rest []byte, found bool) {
	for start := 0; start < len(stderr); {
		end := bytes.IndexByte(stderr[start:], '\n')
		if end < 0 {
			return 0, nil, false
		}
		line := strings.TrimRight(string(stderr[start:start+end]), "\r")
		if number, ok := strings.CutPrefix(line, marker); ok {
			if process, err := strconv.Atoi(number); err == nil && process > 0 {
				return process, stderr[start+end+1:], true
			}
		}
		start += end + 1
	}
	return 0, nil, false
}

// result is what a command inside wrote: the failure of the program that reaches
// into the environment, and of starting the command there, are errors, as they
// are on the machine of the application.
func (r *remoteRunner) result(executable string, output core.ProcessOutput) (core.ProcessOutput, error) {
	_, rest, found := cutMarker([]byte(output.Stderr))
	if !found {
		if r.transport.failure != nil {
			if err := r.transport.failure(output, false); err != nil {
				return core.ProcessOutput{}, err
			}
		}
		message := strings.TrimSpace(output.Stderr)
		if message == "" {
			message = strings.TrimSpace(output.Stdout)
		}
		if message == "" {
			message = r.transport.program + " exited with code " + strconv.Itoa(output.ExitCode)
		}
		return core.ProcessOutput{}, &UnreachableError{Message: message}
	}
	output.Stderr = string(rest)
	if r.transport.framed {
		if rest, found := cutOutput([]byte(output.Stdout)); found {
			output.Stdout = string(rest)
		}
	}
	if r.transport.failure != nil {
		if err := r.transport.failure(output, true); err != nil {
			return core.ProcessOutput{}, err
		}
	}
	// The shell says so with these codes that it could not run the command; vfox
	// exits with neither.
	if output.ExitCode == 126 || output.ExitCode == 127 {
		message := strings.TrimSpace(output.Stderr)
		if message == "" {
			message = executable + " cannot be run"
		}
		return core.ProcessOutput{}, &core.ProcessStartError{Executable: executable, Err: errors.New(message)}
	}
	return output, nil
}

// Run implements core.ProcessRunner.
func (r *remoteRunner) Run(executable string, args []string, options core.ProcessOptions) (core.ProcessOutput, error) {
	if err := r.transport.allowed(context.Background()); err != nil {
		return core.ProcessOutput{}, err
	}
	leave, err := r.transport.enter(context.Background())
	if err != nil {
		return core.ProcessOutput{}, err
	}
	defer leave()
	arguments, input := r.command(executable, args, options)
	output, err := r.transport.runner.Run(r.transport.program, arguments, r.transport.options(input))
	if err != nil {
		return core.ProcessOutput{}, err
	}
	return r.result(executable, output)
}

// runContext is Run, which ends the command when ctx is done.
func (r *remoteRunner) runContext(ctx context.Context, executable string, args []string, options core.ProcessOptions) (core.ProcessOutput, error) {
	if err := r.transport.allowed(ctx); err != nil {
		return core.ProcessOutput{}, err
	}
	leave, err := r.transport.enter(ctx)
	if err != nil {
		return core.ProcessOutput{}, err
	}
	defer leave()
	arguments, input := r.command(executable, args, options)
	output, err := collect(ctx, r.transport.runner, r.transport.program, arguments, r.transport.options(input))
	if err != nil {
		return core.ProcessOutput{}, err
	}
	return r.result(executable, core.ProcessOutput{
		ExitCode: output.code,
		Stdout:   strings.ToValidUTF8(string(output.stdout), "\uFFFD"),
		Stderr:   strings.ToValidUTF8(string(output.stderr), "\uFFFD"),
	})
}

// Start implements core.ProcessRunner. The output of the command is what follows
// the line of the wrapper on standard error, and all of standard output.
func (r *remoteRunner) Start(executable string, args []string, options core.ProcessOptions, listener core.ProcessListener) (core.RunningProcess, error) {
	if err := r.transport.allowed(context.Background()); err != nil {
		return nil, err
	}
	arguments, input := r.command(executable, args, options)
	grace := r.grace
	if grace <= 0 {
		grace = killGrace
	}
	// A command that runs for long, such as an installation, holds its slot only
	// until it has connected.
	leave, err := r.transport.enter(context.Background())
	if err != nil {
		return nil, err
	}
	process := &remoteProcess{transport: r.transport, listener: listener, grace: grace, leave: leave}
	running, err := r.transport.runner.Start(r.transport.program, arguments, r.transport.options(input), process)
	if err != nil {
		leave()
		return nil, err
	}
	process.mu.Lock()
	process.running = running
	process.mu.Unlock()
	return process, nil
}

// maxPreamble is the most of the standard error that a remoteProcess keeps while
// it waits for the line of the wrapper.
const maxPreamble = 64 << 10

// remoteProcess is a command that runs in an environment.
type remoteProcess struct {
	transport transport
	listener  core.ProcessListener
	grace     time.Duration

	mu      sync.Mutex
	running core.RunningProcess
	// process is the process inside, once the wrapper said which it is.
	process int
	// preamble is the standard error before the line of the wrapper.
	preamble []byte
	// forward reports that the standard error goes to the listener as it comes.
	forward bool
	// pending is the standard output of a framed transport before outputMarker,
	// and output reports that the standard output goes to the listener as it
	// comes.
	pending []byte
	output  bool
	// leave frees the slot of the transport that the command holds.
	leave  func()
	killed bool
	timer  *time.Timer
	done   bool
}

// Stdout implements core.ProcessListener, for the program.
func (p *remoteProcess) Stdout(chunk []byte) {
	if !p.transport.framed {
		p.listener.Stdout(chunk)
		return
	}
	p.mu.Lock()
	if !p.output {
		p.pending = append(p.pending, chunk...)
		rest, found := cutOutput(p.pending)
		switch {
		case found:
			chunk = rest
		case len(p.pending) > maxPreamble:
			chunk = p.pending
		default:
			p.mu.Unlock()
			return
		}
		p.output, p.pending = true, nil
	}
	p.mu.Unlock()
	if len(chunk) > 0 {
		p.listener.Stdout(chunk)
	}
}

// Stderr implements core.ProcessListener, for the program.
func (p *remoteProcess) Stderr(chunk []byte) {
	p.mu.Lock()
	if p.forward {
		p.mu.Unlock()
		p.listener.Stderr(chunk)
		return
	}
	p.preamble = append(p.preamble, chunk...)
	process, rest, found := cutMarker(p.preamble)
	switch {
	case found:
		p.process = process
	case len(p.preamble) > maxPreamble:
		rest = p.preamble
	default:
		p.mu.Unlock()
		return
	}
	p.forward, p.preamble = true, nil
	signal := p.killed && p.process > 0
	p.mu.Unlock()
	// The command is connected.
	if p.transport.holds == nil || !p.transport.holds() {
		p.leave()
	}
	if signal {
		p.signal(process)
	}
	if len(rest) > 0 {
		p.listener.Stderr(rest)
	}
}

// Wait implements core.RunningProcess.
func (p *remoteProcess) Wait() int {
	p.mu.Lock()
	running := p.running
	p.mu.Unlock()
	code := running.Wait()
	p.leave()
	p.mu.Lock()
	p.done = true
	if p.timer != nil {
		p.timer.Stop()
	}
	// Without the line of the wrapper, what the program said is the reason.
	preamble, pending := p.preamble, p.pending
	p.preamble, p.forward, p.pending, p.output = nil, true, nil, true
	p.mu.Unlock()
	if len(pending) > 0 {
		p.listener.Stdout(pending)
	}
	if len(preamble) > 0 {
		p.listener.Stderr(preamble)
	}
	return code
}

// Kill implements core.RunningProcess: the command is asked to end with SIGTERM
// inside the environment, since neither wsl.exe nor docker passes signals on
// (https://github.com/moby/moby/issues/9098), and the program that reaches into
// the environment is ended too when the command takes longer than the grace. A
// command whose process the wrapper has not named yet is asked once it has.
func (p *remoteProcess) Kill() {
	p.mu.Lock()
	if p.killed || p.done {
		p.mu.Unlock()
		return
	}
	p.killed = true
	p.timer = time.AfterFunc(p.grace, p.running.Kill)
	process := p.process
	p.mu.Unlock()
	if process > 0 {
		p.signal(process)
	}
}

// signal sends SIGTERM to process inside the environment. The program that does
// goes on when the application quits at once.
func (p *remoteProcess) signal(process int) {
	running, err := p.transport.runner.Start(p.transport.program,
		p.transport.arguments("sh", "-c", `kill -TERM "$1"`, wrapperName, strconv.Itoa(process)),
		p.transport.options(nil), discard{})
	if err == nil {
		go running.Wait()
	}
}

// discard drops the output of a process.
type discard struct{}

func (discard) Stdout([]byte) {}
func (discard) Stderr([]byte) {}

// collected is what a process wrote, as it wrote it, and how it exited.
type collected struct {
	stdout, stderr []byte
	code           int
}

// buffers collects the output of a process.
type buffers struct {
	mu             sync.Mutex
	stdout, stderr bytes.Buffer
}

func (b *buffers) Stdout(chunk []byte) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.stdout.Write(chunk)
}

func (b *buffers) Stderr(chunk []byte) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.stderr.Write(chunk)
}

// collect runs executable to its end, or ends it when ctx is done, and returns
// what it wrote.
func collect(ctx context.Context, runner core.ProcessRunner, executable string, args []string, options core.ProcessOptions) (collected, error) {
	if err := ctx.Err(); err != nil {
		return collected{}, err
	}
	var output buffers
	process, err := runner.Start(executable, args, options, &output)
	if err != nil {
		return collected{}, err
	}
	exit := make(chan int, 1)
	go func() { exit <- process.Wait() }()
	select {
	case code := <-exit:
		output.mu.Lock()
		defer output.mu.Unlock()
		return collected{stdout: output.stdout.Bytes(), stderr: output.stderr.Bytes(), code: code}, nil
	case <-ctx.Done():
		process.Kill()
		return collected{}, ctx.Err()
	}
}
