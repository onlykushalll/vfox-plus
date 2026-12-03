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

// The test binary of the package also stands in, on every system, for the ssh
// that asks and for the askpass helper that it starts.

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"testing"
)

// standInForSSH runs the test binary as the stand-in for the OpenSSH client where
// it is asked to be one; only the tests of the systems with a POSIX shell have
// one (see ssh_fake_test.go).
var standInForSSH = func() {}

// askerVariable makes the test binary an ssh that asks, with the arguments
// <hint> <question>: it runs the askpass helper, with the hint as ssh gives it,
// ends the helper once a line arrives on its standard input, as ssh ends a notice
// that it needs no more, and says how the helper ended.
const askerVariable = "VFOX_PLUS_TEST_ASKER"

func TestMain(m *testing.M) {
	if os.Getenv(askerVariable) != "" {
		syscall.Exit(asker(os.Args[1:]))
	}
	if SSHAskpassMode() {
		syscall.Exit(RunSSHAskpass())
	}
	standInForSSH()
	os.Exit(m.Run())
}

func asker(args []string) int {
	command := exec.Command(os.Getenv("SSH_ASKPASS"), args[1]) //nolint:gosec // The helper that the test configures.
	command.Env = slices.DeleteFunc(os.Environ(), func(entry string) bool { return strings.HasPrefix(entry, askerVariable+"=") })
	if args[0] != "" {
		command.Env = append(command.Env, sshAskpassHintEnv+"="+args[0])
	}
	var answer strings.Builder
	command.Stdout = &answer
	if err := command.Start(); err != nil {
		fmt.Println("the helper did not start:", err)
		return 1
	}
	go func() {
		if _, err := bufio.NewReader(os.Stdin).ReadString('\n'); err == nil {
			_ = command.Process.Kill()
		}
	}()
	err := command.Wait()
	fmt.Printf("the helper ended: %v, answered %q\n", err, answer.String())
	return 0
}
