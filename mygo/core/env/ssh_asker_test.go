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

// The askpass helper and the broker of its prompts, with the test binary as an
// ssh that asks (see main_test.go), on every system.

import (
	"context"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
)

// asking is an ssh that asks, with the broker of the application around it.
type asking struct {
	process core.RunningProcess
	output  *buffers
	// input ends the helper once a line is written to it.
	input  *os.File
	runner sshAuthRunner
}

// ask runs an ssh that asks question with the hint of ssh.
func ask(t *testing.T, prompts *SSHAuthPrompts, hint, question string) *asking {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	environment := map[string]string{}
	for _, entry := range os.Environ() {
		if name, value, ok := strings.Cut(entry, "="); ok && name != "" {
			environment[name] = value
		}
	}
	environment[askerVariable] = "1"
	input, hold, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = hold.Close() })
	a := &asking{
		output: &buffers{}, input: hold,
		runner: sshAuthRunner{base: core.OsProcessRunner{}, program: self, askpass: self, name: func() string { return "Sign-in" }, prompts: prompts, asking: &sshAsking{}},
	}
	a.process, err = a.runner.Start(self, []string{hint, question}, core.ProcessOptions{Environment: environment, Stdin: input}, a.output)
	if err := input.Close(); err != nil {
		t.Fatal(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.process.Kill)
	return a
}

// ended waits for the ssh that asks, and returns how it ended and what it said.
func (a *asking) ended(t *testing.T) (code int, stdout, stderr string) {
	t.Helper()
	result := make(chan int, 1)
	go func() { result <- a.process.Wait() }()
	select {
	case code = <-result:
	case <-time.After(30 * time.Second):
		t.Fatal("ssh still asks")
	}
	a.output.mu.Lock()
	defer a.output.mu.Unlock()
	return code, a.output.stdout.String(), a.output.stderr.String()
}

// goesOn checks that ssh went on after its question, and heard from the helper
// what want says.
func (a *asking) goesOn(t *testing.T, want string) {
	t.Helper()
	if code, stdout, stderr := a.ended(t); code != 0 || !strings.Contains(stdout, want) || strings.Contains(stderr, sshRefused) {
		t.Errorf("ssh ended with %d: %q %q, want %q", code, stdout, stderr, want)
	}
}

// isEnded checks that the application ended the ssh that asked, before the
// helper could give it an empty answer.
func (a *asking) isEnded(t *testing.T) {
	t.Helper()
	if code, stdout, stderr := a.ended(t); code == 0 || strings.Contains(stdout, "answered") || !strings.Contains(stderr, sshRefused) {
		t.Errorf("ssh ended with %d: %q %q", code, stdout, stderr)
	}
}

func answering(answer func(context.Context, SSHAuthPrompt) (string, error)) *SSHAuthPrompts {
	prompts := NewSSHAuthPrompts()
	prompts.SetPrompt(answer)
	return prompts
}

// The notice of a security key goes once ssh ends its helper, as it does once the
// key was touched.
func TestANoticeGoesOnceSSHNeedsItNoMore(t *testing.T) {
	asked, gone := make(chan SSHAuthPrompt, 1), make(chan struct{})
	a := ask(t, answering(func(ctx context.Context, prompt SSHAuthPrompt) (string, error) {
		asked <- prompt
		<-ctx.Done()
		close(gone)
		return "", ctx.Err()
	}), "none", "Confirm user presence for key ED25519-SK SHA256:abc")
	if prompt := <-asked; prompt.Kind != SSHAuthNotice || prompt.Host != "Sign-in" {
		t.Errorf("%+v", prompt)
	}
	if _, err := io.WriteString(a.input, "touched\n"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-gone:
	case <-time.After(10 * time.Second):
		t.Fatal("the notice stays")
	}
	a.goesOn(t, "the helper ended")
	if a.runner.asking.current().Err() != nil {
		t.Error("the prompts of the host are refused")
	}
}

// A notice that nobody closes goes after a while, and ssh goes on waiting.
func TestANoticeThatStaysGoes(t *testing.T) {
	limit := sshAskpassPromptLimit
	sshAskpassPromptLimit = 500 * time.Millisecond
	t.Cleanup(func() { sshAskpassPromptLimit = limit })
	ask(t, answering(untilGivenUp), "none", "Confirm user presence").goesOn(t, "exit status 1")
}

// A notice that the person closes ends the sign-in.
func TestAClosedNoticeEndsSSH(t *testing.T) {
	ask(t, answering(func(context.Context, SSHAuthPrompt) (string, error) { return "", context.Canceled }),
		"none", "Confirm user presence").isEnded(t)
}

// A question of yes or no is answered, or declined, and ssh goes on either way.
func TestAQuestionOfYesOrNo(t *testing.T) {
	for want, answer := range map[string]error{`answered "yes\n"`: nil, `exit status 1, answered ""`: context.Canceled} {
		a := ask(t, answering(func(_ context.Context, prompt SSHAuthPrompt) (string, error) {
			if prompt.Kind != SSHAuthConfirm {
				t.Errorf("%+v", prompt)
			}
			return "", answer
		}), "confirm", "Add key /home/me/.ssh/id_ed25519 (SHA256:abc) to agent?")
		a.goesOn(t, want)
	}
}

// The ssh of Windows keeps the hint of a question of yes or no in its environment
// for the questions that follow it: a password or a code asked then stays one.
func TestAPasswordWithTheHintOfAnEarlierQuestion(t *testing.T) {
	for _, question := range []string{"me@host's password: ", "(me@host) Verification code: ", "(me@host) Accept the terms of use?"} {
		ask(t, answering(func(_ context.Context, prompt SSHAuthPrompt) (string, error) {
			if prompt.Kind != SSHAuthSecret {
				t.Errorf("%+v", prompt)
			}
			return "secret", nil
		}), "confirm", question).goesOn(t, `answered "secret\n"`)
	}
	ask(t, answering(func(context.Context, SSHAuthPrompt) (string, error) { return "", context.Canceled }),
		"confirm", "me@host's password: ").isEnded(t)
}

// ssh asks whether to trust a key of a host that it does not know, which no
// answer accepts.
func TestNoKeyOfAHostIsTrusted(t *testing.T) {
	for _, question := range []string{
		"The authenticity of host 'jump (192.0.2.1)' can't be established.\nAre you sure you want to continue connecting (yes/no/[fingerprint])? ",
		"Are you sure you want to continue connecting (yes/no)? ",
		"Please type 'yes', 'no' or the fingerprint: ",
	} {
		a := ask(t, answering(func(_ context.Context, prompt SSHAuthPrompt) (string, error) {
			t.Errorf("the application was asked %+v", prompt)
			return "yes", nil
		}), "", question)
		a.goesOn(t, `exit status 1, answered ""`)
	}
	ask(t, answering(secrets), "", "Accept updated hostkeys? (yes/no): ").goesOn(t, `answered "no\n"`)
}

// Where nobody can answer a password, ssh ends instead of sending an empty one.
func TestWithoutAnAnswerSSHEnds(t *testing.T) {
	ask(t, NewSSHAuthPrompts(), "", "me@host's password: ").isEnded(t)
	refusing := answering(secrets)
	refusing.Refuse()
	ask(t, refusing, "", "me@host's password: ").isEnded(t)
}

// Quitting ends an ssh whose question waits.
func TestQuittingEndsSSHThatAsks(t *testing.T) {
	asked := make(chan struct{}, 1)
	prompts := answering(func(ctx context.Context, prompt SSHAuthPrompt) (string, error) {
		asked <- struct{}{}
		return untilGivenUp(ctx, prompt)
	})
	a := ask(t, prompts, "", "me@host's password: ")
	<-asked
	prompts.Close()
	a.isEnded(t)
}

// A helper that cannot reach the application ends the ssh that asks for a
// password, and declines the rest.
func TestAHelperWithoutTheApplication(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for hint, question := range map[string]string{
		"": "me@host's password: ", "confirm": "Add key /home/me/.ssh/id_ed25519 (SHA256:abc) to agent?",
		"none": "Confirm user presence for key ED25519-SK SHA256:abc",
	} {
		environment := map[string]string{}
		for _, entry := range os.Environ() {
			if name, value, ok := strings.Cut(entry, "="); ok && name != "" {
				environment[name] = value
			}
		}
		environment[askerVariable], environment[sshAskpassModeEnv] = "1", "1"
		environment["SSH_ASKPASS"], environment[sshAskpassInfoFileEnv] = self, t.TempDir()+"/gone"
		output, err := core.OsProcessRunner{}.Run(self, []string{hint, question}, core.ProcessOptions{Environment: environment})
		if err != nil {
			t.Fatal(err)
		}
		ended := output.ExitCode != 0 && !strings.Contains(output.Stdout, "the helper ended")
		if ended != (hint == "") {
			t.Errorf("%q: exit %d %q", hint, output.ExitCode, output.Stdout)
		}
	}
}
