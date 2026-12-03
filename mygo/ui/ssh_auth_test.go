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

package ui

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// asks puts question of ssh to the application, as the broker of a sign-in does,
// and returns what the application answers.
func (ta *testApp) asks(ctx context.Context, question env.SSHAuthPrompt) <-chan sshAuthAnswer {
	answered := make(chan sshAuthAnswer, 1)
	go func() {
		value, err := ta.app.sshAuthPrompt(ctx, question)
		answered <- sshAuthAnswer{value: value, err: err}
	}()
	return answered
}

// answered draws frames until the application answers.
func (ta *testApp) answered(answers <-chan sshAuthAnswer) sshAuthAnswer {
	ta.t.Helper()
	var answer sshAuthAnswer
	ta.until("the answer", func() bool {
		select {
		case answer = <-answers:
			return true
		default:
			return false
		}
	})
	ta.settle()
	return answer
}

var password = env.SSHAuthPrompt{Host: "Build box", Text: "me@build's password: ", Kind: env.SSHAuthSecret}

// A question of ssh goes with the window in the lightweight mode, as one that the
// person closed, and the next one opens a window.
func TestAQuestionOfSSHGoesWithTheWindow(t *testing.T) {
	ta := lightweightApp(t)
	first := ta.asks(context.Background(), password)
	ta.until("the question", func() bool { return ta.text(password.Text) })
	ta.app.windowsClosed()
	ta.app.env.Reg.CollectText = true
	if got := ta.answered(first); !errors.Is(got.err, context.Canceled) {
		t.Fatalf("%+v", got)
	}
	opened := len(ta.desktop.windows)
	second := ta.asks(context.Background(), password)
	ta.until("the next question", func() bool { return ta.text(password.Text) })
	if len(ta.desktop.windows) != opened+1 {
		t.Errorf("%d windows opened", len(ta.desktop.windows)-opened)
	}
	ta.settle()
	ta.fill(ta.field("Password or verification code"), "secret", false)
	ta.button("Continue")
	if got := ta.answered(second); got.value != "secret" || got.err != nil {
		t.Errorf("%+v", got)
	}
}

// A question of yes or no takes no password, and a notice, such as that of a
// security key, shows until ssh goes on, or until the person gives up.
func TestTheOtherQuestionsOfSSH(t *testing.T) {
	ta := sshApp(t, windowWidth, windowHeight, testBuild)
	confirm := env.SSHAuthPrompt{Host: testBuild.Name, Text: "Add key /home/me/.ssh/id_ed25519 to agent?", Kind: env.SSHAuthConfirm}
	for button, agreed := range map[string]bool{"Yes": true, "No": false} {
		answers := ta.asks(context.Background(), confirm)
		ta.until("the question", func() bool { return ta.text(confirm.Text) })
		ta.settle()
		if _, ok := ta.find(kit.RoleTextField, "Password or verification code"); ok {
			t.Error("a question of yes or no asks for a password")
		}
		ta.button(button)
		if got := ta.answered(answers); (got.err == nil) != agreed || agreed && got.value != "yes" {
			t.Errorf("%s: %+v", button, got)
		}
	}

	notice := env.SSHAuthPrompt{Host: testBuild.Name, Text: "Confirm user presence for key ED25519-SK", Kind: env.SSHAuthNotice}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	answers := ta.asks(ctx, notice)
	ta.until("the notice", func() bool { return ta.text(notice.Text) })
	ta.settle()
	ta.mustText("ssh goes on once this is done, and this question closes.")
	// ssh went on.
	cancel()
	if got := ta.answered(answers); !errors.Is(got.err, context.Canceled) {
		t.Errorf("%+v", got)
	}
	ta.until("the notice to go", func() bool { return !ta.text(notice.Text) })

	// The person gives up.
	answers = ta.asks(context.Background(), notice)
	ta.until("the notice", func() bool { return ta.text(notice.Text) })
	ta.settle()
	ta.button("Cancel")
	if got := ta.answered(answers); got.err == nil {
		t.Errorf("%+v", got)
	}
}

// Closing the window lets go of the plugin that it shows, which nothing then
// loads anew.
func TestClosingTheWindowLetsGoOfThePluginThatItShows(t *testing.T) {
	ta := lightweightApp(t)
	ta.openPlugin("nodejs")
	ta.loaded()
	asked := func() int { return len(ta.runner.Calls("info nodejs")) }
	ta.app.windowsClosed()
	before := asked()
	command, err := ta.app.model().Cli.UpdatePlugin("nodejs")
	if err != nil {
		t.Fatal(err)
	}
	task := ta.app.model().Run(command)
	select {
	case <-task.Done():
	case <-time.After(10 * time.Second):
		t.Fatalf("the update goes on: %s", task.Status())
	}
	// A page of the plugin would ask for it again as the task ended.
	time.Sleep(200 * time.Millisecond)
	if got := asked(); got != before {
		t.Errorf("the plugin is asked for %d more times", got-before)
	}
	if task.Command.Operation != vfox.OperationUpdatePlugin {
		t.Errorf("%s", task.Command.Operation)
	}
}
