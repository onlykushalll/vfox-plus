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
	// before, when set, is asked before each command whether it may run.
	before func(ctx context.Context) error
}

// allowed asks before whether a command may run.
func (t transport) allowed(ctx context.Context) error {
	if t.before == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	return t.before(ctx)
}

// arguments are the arguments of the program that run argv inside.
func (t transport) arguments(argv ...string) []string {
	return append(slices.Clone(t.prefix), argv...)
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
	process := &remoteProcess{transport: r.transport, listener: listener, grace: grace}
	running, err := r.transport.runner.Start(r.transport.program, arguments, r.transport.options(input), process)
	if err != nil {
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
	killed  bool
	timer   *time.Timer
	done    bool
}

// Stdout implements core.ProcessListener, for the program.
func (p *remoteProcess) Stdout(chunk []byte) { p.listener.Stdout(chunk) }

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
	p.mu.Lock()
	p.done = true
	if p.timer != nil {
		p.timer.Stop()
	}
	// Without the line of the wrapper, what the program said is the reason.
	preamble := p.preamble
	p.preamble, p.forward = nil, true
	p.mu.Unlock()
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
