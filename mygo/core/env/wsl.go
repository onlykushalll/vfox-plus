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

// The distributions of the Windows Subsystem for Linux, through wsl.exe (see
// docs/en/dev/environments.md#windows-subsystem-for-linux).

package env

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf16"

	core "github.com/version-fox/vfox-plus/mygo/core"
)

// utilityDistributions are the distributions that tools keep for themselves,
// which nobody develops in.
var utilityDistributions = []string{"docker-desktop", "docker-desktop-data", "rancher-desktop", "rancher-desktop-data"}

// trustRunning is how long a distribution that was seen to run is taken to run,
// so that commands that follow each other ask wsl.exe about it once. WSL stops a
// distribution after 15 seconds without work by default.
var trustRunning = 5 * time.Second

// distribution is a distribution of WSL.
type distribution struct {
	info Info
	wsl  wsl
	// kept is set once the user started the distribution in the application,
	// which starts it again after WSL stops it.
	kept atomic.Bool

	mu sync.Mutex
	// seen is when it was last seen to run.
	seen time.Time
}

// Keep makes the commands that follow start the distribution again after it
// stopped (see the function Keep).
func (d *distribution) Keep() { d.kept.Store(true) }

// stillRuns refuses, with ErrNotRunning, a command in a distribution that WSL
// stopped since the application connected to it, which the command would start,
// unless the user started it in the application.
func (d *distribution) stillRuns(ctx context.Context) error {
	if d.kept.Load() {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if time.Since(d.seen) < trustRunning {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	running, err := d.wsl.running(ctx)
	if err != nil {
		return err
	}
	if !running[d.info.Name] {
		return ErrNotRunning
	}
	d.seen = time.Now()
	return nil
}

// wsl is how wsl.exe is run on the machine of the application.
type wsl struct {
	host    Host
	program string
}

func newWSL(host Host) wsl {
	program := "wsl.exe"
	if root := core.Variable(host.OS, host.Environment, "SystemRoot"); root != "" {
		// Not whatever `PATH` finds first.
		program = root + `\System32\wsl.exe`
	}
	return wsl{host: host, program: program}
}

// transport runs a command in the distribution called name, without a shell of
// its own.
func (w wsl) transport(name string) transport {
	return transport{
		runner: w.host.Runner, environment: w.environment(), directory: hostDirectory(w.host.OS, w.host.Environment),
		program: w.program, prefix: []string{"--distribution", name, "--exec"},
	}
}

// environment is that of wsl.exe: that of the application, which asks it to
// write UTF-8.
func (w wsl) environment() map[string]string {
	environment := maps.Clone(w.host.Environment)
	if environment == nil {
		environment = map[string]string{}
	}
	environment["WSL_UTF8"] = "1"
	return environment
}

// list is the output of wsl.exe with args, and whether it exited with zero.
func (w wsl) list(ctx context.Context, args ...string) ([]string, bool, error) {
	output, err := collect(ctx, w.host.Runner, w.program, args, w.transport("").options(nil))
	if err != nil {
		return nil, false, err
	}
	var lines []string
	for _, line := range strings.Split(decodeWSL(output.stdout), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	return lines, output.code == 0, nil
}

// names are the distributions that are installed, besides those of tools.
func (w wsl) names(ctx context.Context) ([]string, error) {
	lines, ok, err := w.list(ctx, "--list", "--quiet")
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("listing the distributions of WSL: %s", strings.Join(lines, " "))
	}
	return slices.DeleteFunc(lines, func(name string) bool {
		return slices.ContainsFunc(utilityDistributions, func(utility string) bool { return strings.EqualFold(name, utility) })
	}), nil
}

// running are the names that run now. wsl.exe says in words, in the language of
// the user, that none does, which names none of them.
func (w wsl) running(ctx context.Context) (map[string]bool, error) {
	lines, _, err := w.list(ctx, "--list", "--running", "--quiet")
	if err != nil {
		return nil, err
	}
	running := make(map[string]bool, len(lines))
	for _, line := range lines {
		running[line] = true
	}
	return running, nil
}

// discoverWSL lists the distributions of WSL. It runs wsl.exe only when Windows
// has one registered: without WSL, wsl.exe offers to install it.
func discoverWSL(ctx context.Context, host Host) ([]*distribution, error) {
	registered := host.Registered
	if registered == nil {
		registered = wslRegistered
	}
	if !registered() {
		return nil, nil
	}
	w := newWSL(host)
	names, err := w.names(ctx)
	if err != nil {
		return nil, err
	}
	running, err := w.running(ctx)
	if err != nil {
		return nil, err
	}
	found := make([]*distribution, len(names))
	for i, name := range names {
		found[i] = &distribution{wsl: w, info: Info{ID: "wsl:" + name, Kind: KindWSL, Name: name, Running: running[name]}}
	}
	return found, nil
}

// decodeWSL reads what wsl.exe writes: UTF-8 when it follows WSL_UTF8, and the
// little-endian UTF-16 of Windows before it did.
func decodeWSL(output []byte) string {
	if !bytes.Contains(output, []byte{0}) {
		return string(bytes.TrimPrefix(output, []byte("\uFEFF")))
	}
	units := make([]uint16, len(output)/2)
	for i := range units {
		units[i] = binary.LittleEndian.Uint16(output[2*i:])
	}
	return strings.TrimPrefix(string(utf16.Decode(units)), "\uFEFF")
}

// Info implements Environment.
func (d *distribution) Info() Info { return d.info }

// Connect implements Environment. A distribution that stopped since it was
// listed stays stopped.
func (d *distribution) Connect(ctx context.Context) (*Connection, error) {
	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	running, err := d.wsl.running(ctx)
	if err != nil {
		return nil, err
	}
	if !running[d.info.Name] {
		return nil, ErrNotRunning
	}
	d.mu.Lock()
	d.seen = time.Now()
	d.mu.Unlock()
	transport := d.wsl.transport(d.info.Name)
	transport.before = d.stillRuns
	runner := &remoteRunner{transport: transport}
	found, err := probe(ctx, runner)
	if err != nil {
		return nil, err
	}
	connection, err := connection(ctx, runner, found, nil, isWindowsMount)
	if err != nil {
		return nil, err
	}
	connection.TargetPath = d.targetPath(runner)
	connection.Foreign = isWindowsMount
	return connection, nil
}

// windowsMount is a drive of Windows as a distribution mounts it, whose programs,
// such as the vfox of Windows, are not those of the distribution.
var windowsMount = regexp.MustCompile(`^/mnt/[a-z]/`)

func isWindowsMount(path string) bool { return windowsMount.MatchString(path) }

// drivePath is a path of a drive of Windows.
var drivePath = regexp.MustCompile(`^[A-Za-z]:[\\/]`)

// targetPath translates a path of Windows into one of the distribution: one of
// its own files, as Windows shares them, or one of a drive that it mounts.
func (d *distribution) targetPath(runner *remoteRunner) func(context.Context, string) (string, bool) {
	return func(ctx context.Context, windows string) (string, bool) {
		slashed := strings.ReplaceAll(windows, `\`, "/")
		for _, prefix := range []string{"//wsl.localhost/", "//wsl$/"} {
			if len(slashed) < len(prefix) || !strings.EqualFold(slashed[:len(prefix)], prefix) {
				continue
			}
			name, rest, _ := strings.Cut(slashed[len(prefix):], "/")
			if !strings.EqualFold(name, d.info.Name) {
				return "", false
			}
			return "/" + strings.TrimSuffix(rest, "/"), true
		}
		if !drivePath.MatchString(windows) {
			return "", false
		}
		output, err := runner.runContext(ctx, "wslpath", []string{"-a", "-u", windows}, core.ProcessOptions{})
		if err != nil || output.ExitCode != 0 {
			return "", false
		}
		path := strings.TrimSpace(output.Stdout)
		return path, strings.HasPrefix(path, "/")
	}
}

// Start implements Environment: running a command starts the distribution.
func (d *distribution) Start(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	transport := d.wsl.transport(d.info.Name)
	output, err := collect(ctx, transport.runner, transport.program, transport.arguments("true"), transport.options(nil))
	if err != nil {
		return err
	}
	if output.code != 0 {
		return &UnreachableError{Message: strings.TrimSpace(decodeWSL(output.stderr) + decodeWSL(output.stdout))}
	}
	return nil
}
