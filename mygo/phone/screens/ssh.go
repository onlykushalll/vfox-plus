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

package screens

// The SSH hosts of the computer: what a tab says of one that is not connected, or
// cannot be reached, and why connecting to one failed. The computer adds, edits
// and removes them; the phone connects to them.

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// sshPage is what the page of an SSH host keeps between frames: whether it shows
// what ssh said, of the host with the ID, and the copy of its command.
type sshPage struct {
	details string
	copy    shellState
}

// sshFailureMessages are the keys of the short and of the whole message of each
// failure of SSH, by the reason that the computer gives.
var sshFailureMessages = map[string][2]string{
	remote.SSHAuthentication: {"sshShortAuthentication", "sshFailureAuthentication"},
	remote.SSHUnknownHostKey: {"sshShortUnknownHostKey", "sshFailureUnknownHostKey"},
	remote.SSHChangedHostKey: {"sshShortChangedHostKey", "sshFailureChangedHostKey"},
	remote.SSHUnreachable:    {"sshShortUnreachable", "sshFailureUnreachable"},
	remote.SSHUnsupported:    {"sshShortUnsupported", "sshFailureUnsupported"},
	remote.SSHNoClient:       {"sshShortNoClient", "sshFailureNoClient"},
	remote.SSHFailed:         {"sshShortFailed", "sshFailureFailed"},
}

// sshFailure are the keys of the messages of a failure; a reason of a newer
// computer is a failure.
func sshFailure(reason string) [2]string {
	if keys, ok := sshFailureMessages[reason]; ok {
		return keys
	}
	return sshFailureMessages[remote.SSHFailed]
}

// sshShortFailure is how an SSH host failed, in a few words.
func sshShortFailure(reason string) string { return i18n.Text(sshFailure(reason)[0]) }

// sshCommandHelps reports whether the command that connects to a host in a
// terminal helps with a failure.
func sshCommandHelps(reason string) bool {
	return reason != remote.SSHUnreachable && reason != remote.SSHUnsupported && reason != remote.SSHNoClient
}

// isSSH reports whether an environment is an SSH host.
func isSSH(e remote.Environment) bool { return environmentKind(e) == remote.EnvironmentSSH }

// sshMessage says in place of a tab that the SSH host that is chosen is not
// connected, or why it cannot be reached, and reports whether it did: one whose
// vfox fails is shown as the other environments are.
func (r *Root) sshMessage(k kit.Ctx, view environmentView, show func(kit.StatusSpec)) bool {
	e := view.chosen
	if !isSSH(e) {
		return false
	}
	stopped := view.vfox.Availability == remote.AvailabilityStopped && !e.Running
	named := strings.NewReplacer("{name}", environmentName(e))
	connect := func() {
		if !e.Running {
			r.environmentStartButton(k, e)
			return
		}
		kit.Button(k, kit.ButtonSpec{
			ID: "environmentRetry", Kind: kit.TonalButton, Label: i18n.Text("retry"), Icon: "retry", OnClick: r.refreshEnvironments,
		})
	}
	failure := e.Failure
	switch {
	case stopped && r.environmentStarting(e):
		// While it connects, the computer may ask there for a password or a code.
		show(kit.StatusSpec{
			Icon: environmentIcon(e), Title: named.Replace(i18n.Text("envNotConnectedTitle")), Body: i18n.Text("sshConnectingBody"),
			Actions: []func(){connect},
		})
	case stopped && failure == nil:
		show(kit.StatusSpec{
			Icon: environmentIcon(e), Title: named.Replace(i18n.Text("envNotConnectedTitle")), Body: i18n.Text("envNotConnectedBody"),
			Actions: []func(){connect},
		})
	case failure != nil && (stopped || view.vfox.Availability == remote.AvailabilityBroken):
		show(kit.StatusSpec{
			Icon: "error", IsError: true, Title: named.Replace(i18n.Text("sshFailureTitle")), Body: i18n.Text(sshFailure(failure.Reason)[1]),
			Extra: func() { r.sshDetails(k, e.ID, *failure) }, Actions: []func(){connect},
		})
	default:
		return false
	}
	return true
}

// tellUnconnected says why the SSH hosts that the phone asked for could not be
// connected to, where no page does: the tabs about vfox of the host that is shown
// explain it.
func (r *Root) tellUnconnected(k kit.Ctx) {
	r.mu.Lock()
	unconnected := r.unconnected
	r.unconnected = nil
	r.mu.Unlock()
	if len(unconnected) == 0 {
		return
	}
	list, _ := r.service.Environments().Value()
	_, above := r.app.Top()
	for _, e := range unconnected {
		if r.service.Selected() == e.ID && r.app.Tab() != app.TabSettings && !above {
			continue
		}
		reason := remote.SSHFailed
		for _, listed := range list.Environments {
			if listed.ID == e.ID && listed.Failure != nil {
				reason = listed.Failure.Reason
			}
		}
		k.Env.ShowSnackbar(kit.Snack{Text: message("envConnectFailed", "name", environmentName(e), "reason", sshShortFailure(reason))})
	}
}

// sshDetails shows the command that connects to the host in a terminal of the
// computer, where it helps, and, on request, what ssh said.
func (r *Root) sshDetails(k kit.Ctx, id string, failure remote.SSHFailure) {
	cs := k.Colors()
	if failure.Command != "" && sshCommandHelps(failure.Reason) {
		r.copyCommand(k, "sshCommand", failure.Command, &r.ssh.copy)
	}
	if failure.Message == "" {
		return
	}
	open := r.ssh.details == id
	icon := "expandMore"
	if open {
		icon = "expandLess"
	}
	ui.Row(k.Context).Justify(ui.Center).Children(func() {
		kit.Button(k, kit.ButtonSpec{
			ID: "sshDetails", Kind: kit.TextButton, Label: i18n.Text("sshDetails"), Icon: icon,
			OnClick: func() {
				r.ssh.details = ""
				if !open {
					r.ssh.details = id
				}
			},
		})
	})
	if !open {
		return
	}
	kit.Card(k, kit.CardSpec{
		ID: "sshSaid", Color: cs.SurfaceContainerLowest, Radius: kit.CornerMedium, Content: cs.OnSurface,
		Children: func() {
			ui.Column(k.Context).MinWidth(0).Padding(12, 16).Children(func() {
				kit.Label(k, failure.Message, kit.Type(kit.BodySmall), cs.OnSurfaceVariant, kit.Monospace(), kit.Breakable(), kit.Selectable())
			})
		},
	}).MinWidth(0)
}
