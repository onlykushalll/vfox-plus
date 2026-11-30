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

// The script that puts a program into an environment, run for real by the shells
// of this machine.

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	core "github.com/version-fox/vfox-plus/mygo/core"
)

// truncating drops the end of the input of the commands that it starts.
type truncating struct{ core.ProcessRunner }

func (r truncating) Start(executable string, args []string, options core.ProcessOptions, listener core.ProcessListener) (core.RunningProcess, error) {
	options.Input = options.Input[:len(options.Input)-1]
	return r.ProcessRunner.Start(executable, args, options, listener)
}

func TestAProgramIsPutIntoAnEnvironmentWholeOrNotAtAll(t *testing.T) {
	for shell, through := range shells(t) {
		t.Run(shell, func(t *testing.T) {
			directory := filepath.Join(t.TempDir(), "a home's", ".local", "bin")
			connection := &Connection{Runner: &remoteRunner{transport: through, native: through.environment}, Environment: through.environment}
			// What follows the end of the script is binary, as that of a program.
			binary := []byte("\x00\x01\r\n\n\xff VFOX_PLUS=x\n\n")
			program := append([]byte("#!/bin/sh\necho vfox version 1.1.0\nexit 0\n"), bytes.Repeat(binary, 1<<16)...)
			path, err := InstallProgram(context.Background(), connection, directory, "vfox", program)
			if err != nil {
				t.Fatal(err)
			}
			if content, err := os.ReadFile(path); err != nil || !bytes.Equal(content, program) || path != directory+"/vfox" { //nolint:gosec // A file of the test.
				t.Fatalf("%s: %d bytes, %v", path, len(content), err)
			}
			if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o755 {
				t.Errorf("%v %v", info.Mode(), err)
			}
			for _, c := range []struct {
				connection *Connection
				program    []byte
				want       string
			}{
				{&Connection{Runner: truncating{connection.Runner}, Environment: through.environment}, program, "incomplete"},
				{connection, []byte("#!/bin/sh\nexit 3\n"), "does not run"},
			} {
				if _, err := InstallProgram(context.Background(), c.connection, directory, "vfox", c.program); err == nil || !strings.Contains(err.Error(), c.want) {
					t.Errorf("%s: %v", c.want, err)
				}
				if content, err := os.ReadFile(path); err != nil || !bytes.Equal(content, program) { //nolint:gosec // A file of the test.
					t.Errorf("%s: the program that was there is gone", c.want)
				}
			}
			if entries, err := os.ReadDir(directory); err != nil || len(entries) != 1 {
				t.Errorf("left behind: %v %v", entries, err)
			}
			if err := os.Mkdir(filepath.Join(directory, "tool"), 0o700); err != nil {
				t.Fatal(err)
			}
			if _, err := InstallProgram(context.Background(), connection, directory, "tool", program); err == nil || !strings.Contains(err.Error(), "folder") {
				t.Errorf("a folder: %v", err)
			}
		})
	}
	if _, err := InstallProgram(context.Background(), &Connection{}, "relative", "vfox", nil); err == nil {
		t.Error("a relative folder is taken")
	}
}
