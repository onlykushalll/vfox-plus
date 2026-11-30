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

// The programs that finding shells runs, none of which may keep the application
// waiting.

package shells

import (
	"bytes"
	"context"
	"regexp"
	"strings"
	"sync"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
)

// The longest that finding shells and its programs may take.
var (
	// detectTimeout bounds all of Detect.
	detectTimeout = 45 * time.Second
	// powerShellTimeout bounds the question to a PowerShell, whose first start
	// on a slow machine takes seconds; without an answer in time the usual places
	// of its profile are taken.
	powerShellTimeout = 10 * time.Second
	// probeTimeout bounds a program that says its version or where its files are.
	probeTimeout = 5 * time.Second
	// scriptTimeout bounds the script that looks into another machine.
	scriptTimeout = 30 * time.Second
	// activateTimeout bounds the command of Nushell that activates vfox.
	activateTimeout = 60 * time.Second
)

// output runs a program of the machine to its end and returns what it wrote, or
// ends it when it takes longer than timeout or ctx is done.
func (m Machine) output(ctx context.Context, timeout time.Duration, executable string, args []string, environment map[string]string) (core.ProcessOutput, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return core.ProcessOutput{}, err
	}
	var collected collector
	process, err := m.Runner.Start(executable, args, core.ProcessOptions{WorkingDirectory: m.directory(), Environment: environment}, &collected)
	if err != nil {
		return core.ProcessOutput{}, err
	}
	exit := make(chan int, 1)
	go func() { exit <- process.Wait() }()
	select {
	case code := <-exit:
		return collected.output(code), nil
	case <-ctx.Done():
		process.Kill()
		return core.ProcessOutput{}, ctx.Err()
	}
}

// said is what a program printed to standard output, when it exited with zero.
func (m Machine) said(ctx context.Context, timeout time.Duration, executable string, args []string, environment map[string]string) (string, bool) {
	output, err := m.output(ctx, timeout, executable, args, environment)
	if err != nil || output.ExitCode != 0 {
		return "", false
	}
	return output.Stdout, true
}

// collector collects the output of a process.
type collector struct {
	mu             sync.Mutex
	stdout, stderr bytes.Buffer
}

// Stdout implements core.ProcessListener.
func (c *collector) Stdout(chunk []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stdout.Write(chunk)
}

// Stderr implements core.ProcessListener.
func (c *collector) Stderr(chunk []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stderr.Write(chunk)
}

func (c *collector) output(code int) core.ProcessOutput {
	c.mu.Lock()
	defer c.mu.Unlock()
	return core.ProcessOutput{
		ExitCode: code,
		Stdout:   strings.ToValidUTF8(c.stdout.String(), "�"),
		Stderr:   strings.ToValidUTF8(c.stderr.String(), "�"),
	}
}

// versionPattern is a version number, such as 5.2.21, 10.0.22631.4317 or
// 7.5.0-preview.3.
var versionPattern = regexp.MustCompile(`\d+(?:\.\d+)+(?:-[0-9A-Za-z]+(?:\.[0-9A-Za-z]+)*)?`)

// versionIn is the first version number of text, as `--version` prints it.
func versionIn(text string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	return versionPattern.FindString(line)
}
