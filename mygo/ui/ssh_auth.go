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

	mui "github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

type sshAuthAnswer struct {
	value string
	err   error
}

// sshAuthShown is the question of ssh that the window shows, which dismiss closes
// as the person would. It is used on the main thread only.
type sshAuthShown struct {
	id      uint64
	dismiss func()
}

// sshAuthPrompt shows a native dialog for a question of OpenSSH: a masked prompt
// for a password, passphrase or code, a question of yes or no, or a notice of
// something to do elsewhere, such as touching a security key. When a browser or
// the phone starts the connection, the same desktop dialog answers it; credentials
// are not sent to that device or stored in settings.
func (a *App) sshAuthPrompt(ctx context.Context, prompt env.SSHAuthPrompt) (string, error) {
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
	id := a.sshAuthID.Add(1)

	show := func() {
		if ctx.Err() != nil {
			finish("", ctx.Err())
			closeFinished()
			return
		}
		a.showWindow()
		a.sshShown = sshAuthShown{id: id, dismiss: func() {
			finish("", context.Canceled)
			closeFinished()
		}}
		a.env.ShowDialog(fmt.Sprintf("ssh-auth-%d", id), func(k kit.Ctx, close func()) kit.DialogSpec {
			setClose(close)
			if done.Load() {
				close()
				closeFinished()
				return kit.DialogSpec{OnClose: closeFinished}
			}
			spec := a.sshAuthDialog(k, prompt, &response, func(value string) {
				submitted.Store(true)
				finish(value, nil)
			}, close)
			spec.OnClose = func() {
				if !submitted.Load() {
					finish("", context.Canceled)
				}
				response = ""
				a.forgetSSHAuth(id)
				closeFinished()
			}
			return spec
		})
		a.invalidate()
	}
	a.desktop.main(show)

	select {
	case answer := <-answers:
		// A second challenge may follow immediately (for example a password and
		// then a one-time code). Wait until this modal has begun closing first.
		<-closedDialog
		return answer.value, answer.err
	case <-ctx.Done():
		finish("", ctx.Err())
		// Without waiting for the main thread, which may wait for the question to
		// go, as it does while the application quits.
		a.desktop.main(func() {
			closeMu.Lock()
			close := closeDialog
			closeMu.Unlock()
			if close != nil {
				close()
			}
			a.forgetSSHAuth(id)
		})
		return "", ctx.Err()
	}
}

// forgetSSHAuth forgets the question of ssh called id, once it is gone.
func (a *App) forgetSSHAuth(id uint64) {
	if a.sshShown.id == id {
		a.sshShown = sshAuthShown{}
	}
}

// dismissSSHAuth closes the question of ssh that the window shows, as the person
// would, as the window goes with it.
func (a *App) dismissSSHAuth() {
	if dismiss := a.sshShown.dismiss; dismiss != nil {
		a.sshShown = sshAuthShown{}
		dismiss()
	}
}

// sshAuthDialog draws one question of OpenSSH. submit receives the answer; the
// caller owns its short-lived result.
func (a *App) sshAuthDialog(k kit.Ctx, prompt env.SSHAuthPrompt, response *string, submit func(string), closeDialog func()) kit.DialogSpec {
	text := prompt.Text
	if text == "" {
		text = a.T("sshAuthPromptFallback")
	}
	question := func() {
		kit.Label(k, text, kit.Type(kit.BodyMedium), k.Colors().OnSurfaceVariant, kit.Breakable())
	}
	note := func(key string) {
		kit.Label(k, a.T(key), kit.Type(kit.BodySmall), k.Colors().OnSurfaceVariant, kit.Breakable())
	}
	textButton := func(id, label string, press func()) func() {
		return func() { kit.Button(k, kit.ButtonSpec{ID: id, Kind: kit.TextButton, Label: a.T(label), OnClick: press}) }
	}
	filledButton := func(id, label string, press func()) func() {
		return func() {
			kit.Button(k, kit.ButtonSpec{ID: id, Kind: kit.FilledButton, Label: a.T(label), OnClick: press})
		}
	}
	spec := kit.DialogSpec{Icon: "envSsh", Title: a.T("sshAuthTitle", "name", prompt.Host), MaxWidth: 520}
	switch prompt.Kind {
	case env.SSHAuthConfirm:
		spec.Content = func() { mui.Column(k.Context).Gap(gapM).Children(question) }
		spec.Actions = []func(){
			textButton("ssh-auth-no", "sshAuthNo", closeDialog),
			filledButton("ssh-auth-yes", "sshAuthYes", func() {
				submit("yes")
				closeDialog()
			}),
		}
	case env.SSHAuthNotice:
		spec.Content = func() {
			mui.Column(k.Context).Gap(gapM).Children(func() {
				question()
				note("sshAuthWaiting")
			})
		}
		spec.Actions = []func(){textButton("ssh-auth-cancel", "actionCancel", closeDialog)}
	default:
		spec.Content = func() {
			mui.Column(k.Context).Gap(gapM).Children(func() {
				question()
				note("sshAuthNotStored")
				kit.TextField(k, kit.TextFieldSpec{
					ID: "ssh-auth-response", Label: a.T("sshAuthResponse"), Text: response, Password: true,
					AutoFocus: true, OnSubmit: func(string) { submitResponse(response, submit, closeDialog) },
				})
			})
		}
		spec.Actions = []func(){
			textButton("ssh-auth-cancel", "actionCancel", closeDialog),
			filledButton("ssh-auth-submit", "sshAuthContinue", func() { submitResponse(response, submit, closeDialog) }),
		}
	}
	return spec
}

func submitResponse(response *string, submit func(string), closeDialog func()) {
	answer := *response
	*response = ""
	submit(answer)
	closeDialog()
}
