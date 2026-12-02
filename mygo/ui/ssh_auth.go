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
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/egoist/mygo"
	mui "github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

type sshAuthAnswer struct {
	value string
	err   error
}

// sshAuthPrompt shows a native, masked prompt for OpenSSH. When a browser or the
// phone starts the connection, the same desktop prompt answers it; credentials
// are not sent to that device or stored in settings.
func (a *App) sshAuthPrompt(ctx context.Context, host, prompt string) (string, error) {
	select {
	case a.sshAuthTurn <- struct{}{}:
		defer func() { <-a.sshAuthTurn }()
	case <-ctx.Done():
		return "", ctx.Err()
	}

	answers := make(chan sshAuthAnswer, 1)
	var finished sync.Once
	var closed sync.Once
	var done atomic.Bool
	var submitted atomic.Bool
	var closeMu sync.Mutex
	var closeDialog func()
	response := ""
	closedDialog := make(chan struct{})
	finish := func(value string, err error) {
		finished.Do(func() {
			done.Store(true)
			answers <- sshAuthAnswer{value: value, err: err}
		})
	}
	closeFinished := func() { closed.Do(func() { close(closedDialog) }) }
	setClose := func(close func()) {
		closeMu.Lock()
		closeDialog = close
		closeMu.Unlock()
	}

	show := func() {
		if ctx.Err() != nil {
			finish("", ctx.Err())
			closeFinished()
			return
		}
		a.showWindow()
		id := fmt.Sprintf("ssh-auth-%d", a.sshAuthID.Add(1))
		a.env.ShowDialog(id, func(k kit.Ctx, close func()) kit.DialogSpec {
			setClose(close)
			if done.Load() {
				close()
				closeFinished()
				return kit.DialogSpec{OnClose: closeFinished}
			}
			spec := a.sshAuthDialog(k, host, prompt, &response, func(value string) {
				submitted.Store(true)
				finish(value, nil)
			}, close)
			spec.OnClose = func() {
				if !submitted.Load() {
					finish("", context.Canceled)
				}
				response = ""
				closeFinished()
			}
			return spec
		})
		a.invalidate()
	}
	mygo.App.WhenReady(show)

	select {
	case answer := <-answers:
		// A second challenge may follow immediately (for example a password and
		// then a one-time code). Wait until this modal has begun closing first.
		<-closedDialog
		return answer.value, answer.err
	case <-ctx.Done():
		finish("", ctx.Err())
		mygo.RunOnMain(func() {
			closeMu.Lock()
			close := closeDialog
			closeMu.Unlock()
			if close != nil {
				close()
			}
		})
		return "", ctx.Err()
	}
}

// sshAuthDialog draws one password, passphrase or keyboard-interactive prompt.
// submit receives the response; the caller owns its short-lived result.
func (a *App) sshAuthDialog(k kit.Ctx, host, prompt string, response *string, submit func(string), closeDialog func()) kit.DialogSpec {
	if prompt == "" {
		prompt = a.T("sshAuthPromptFallback")
	}
	return kit.DialogSpec{
		Icon: "envSsh", Title: a.T("sshAuthTitle", "name", host), MaxWidth: 520,
		Content: func() {
			mui.Column(k.Context).Gap(gapM).Children(func() {
				kit.Label(k, prompt, kit.Type(kit.BodyMedium), k.Colors().OnSurfaceVariant, kit.Breakable())
				kit.Label(k, a.T("sshAuthNotStored"), kit.Type(kit.BodySmall), k.Colors().OnSurfaceVariant, kit.Breakable())
				kit.TextField(k, kit.TextFieldSpec{
					ID: "ssh-auth-response", Label: a.T("sshAuthResponse"), Text: response, Password: true,
					AutoFocus: true, OnSubmit: func(string) { submitResponse(response, submit, closeDialog) },
				})
			})
		},
		Actions: []func(){
			func() {
				kit.Button(k, kit.ButtonSpec{ID: "ssh-auth-cancel", Kind: kit.TextButton, Label: a.T("actionCancel"), OnClick: closeDialog})
			},
			func() {
				kit.Button(k, kit.ButtonSpec{
					ID: "ssh-auth-submit", Kind: kit.FilledButton, Label: a.T("sshAuthContinue"),
					OnClick: func() { submitResponse(response, submit, closeDialog) },
				})
			},
		},
	}
}

func submitResponse(response *string, submit func(string), closeDialog func()) {
	answer := *response
	*response = ""
	submit(answer)
	closeDialog()
}
