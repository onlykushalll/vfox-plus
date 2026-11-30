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

// The SSH hosts: the section of the settings that adds, edits and removes them,
// and what the pages say of one that is not connected, or cannot be
// (docs/en/dev/ui-spec.md#ssh-hosts).

import (
	"errors"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	mui "github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/state"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/shapes"
)

// sshSuggestions is the most hosts of the configuration of ssh that the dialog of
// a host offers at once: typing narrows them down.
const sshSuggestions = 8

// sshFailureOf is the failure of ssh that err reports, or nil.
func sshFailureOf(err error) *env.SSHError {
	var failure *env.SSHError
	if errors.As(err, &failure) {
		return failure
	}
	return nil
}

// sshShortFailure is how an SSH host failed, in a few words.
func (a *App) sshShortFailure(failure env.SSHFailure) string {
	switch failure {
	case env.SSHAuthentication:
		return a.T("sshShortAuthentication")
	case env.SSHUnknownHostKey:
		return a.T("sshShortUnknownHostKey")
	case env.SSHChangedHostKey:
		return a.T("sshShortChangedHostKey")
	case env.SSHUnreachable:
		return a.T("sshShortUnreachable")
	case env.SSHUnsupported:
		return a.T("sshShortUnsupported")
	case env.SSHNoClient:
		return a.T("sshShortNoClient")
	}
	return a.T("sshShortFailed")
}

// sshFailureText says why an SSH host cannot be connected to, and what to do
// about it.
func (a *App) sshFailureText(failure env.SSHFailure) string {
	switch failure {
	case env.SSHAuthentication:
		return a.T("sshFailureAuthentication")
	case env.SSHUnknownHostKey:
		return a.T("sshFailureUnknownHostKey")
	case env.SSHChangedHostKey:
		return a.T("sshFailureChangedHostKey")
	case env.SSHUnreachable:
		return a.T("sshFailureUnreachable")
	case env.SSHUnsupported:
		return a.T("sshFailureUnsupported")
	case env.SSHNoClient:
		return a.T("sshFailureNoClient")
	}
	return a.T("sshFailureFailed")
}

// sshCommandShown reports whether the command that connects to a host in a
// terminal helps with a failure.
func sshCommandShown(failure env.SSHFailure) bool {
	switch failure {
	case env.SSHAuthentication, env.SSHUnknownHostKey, env.SSHChangedHostKey, env.SSHFailed:
		return true
	}
	return false
}

// sshStatus says in place of the pages about vfox that an SSH host is not
// connected, or why it cannot be reached, and reports whether it did: a host
// whose vfox fails is shown as the other environments are.
func (a *App) sshStatus(k kit.Ctx, model *state.EnvModel, info env.Info) bool {
	availability := model.Vfox.Availability()
	var err error
	switch {
	case availability == state.VfoxStopped && !info.Running:
		err = model.StartFailure()
	case availability == state.VfoxBroken:
		if err = model.Vfox.Error(); sshFailureOf(err) == nil && !errors.Is(err, env.ErrForgotten) {
			return false
		}
	default:
		return false
	}
	name := a.environmentName(info)
	connect := func() {
		if !info.Running {
			a.startButton(k, info, "start")
			return
		}
		kit.Button(k, kit.ButtonSpec{
			ID: "retry", Kind: kit.TonalButton, Icon: "retry", Label: a.T("actionRetry"),
			OnClick: func() { go model.Vfox.Check() },
		})
	}
	message := kit.StatusSpec{
		Icon: environmentIcon(info.Kind), Shape: shapes.ShapeClover4,
		Title: a.T("environmentNotConnectedTitle", "name", name), Body: a.T("environmentNotConnectedBody"),
		Actions: []func(){connect},
	}
	if err != nil {
		message = kit.StatusSpec{
			Icon: "warning", Shape: shapes.ShapeSoftBurst, IsError: true, Title: a.T("sshFailureTitle", "name", name),
			Body: describeError(err), Actions: []func(){connect},
		}
		if failure := sshFailureOf(err); failure != nil {
			message.Body = a.sshFailureText(failure.Failure)
			message.Extra = func() { a.sshFailureDetails(k, model.ID(), failure) }
		}
	}
	if host, ok := a.workspace.Settings.Settings().SSHHost(info.ID); ok {
		message.Actions = append(message.Actions, func() {
			kit.Button(k, kit.ButtonSpec{
				ID: "edit-host", Kind: kit.OutlinedButton, Icon: "edit", Label: a.T("sshEdit"),
				OnClick: func() { a.editSSHHost(host) },
			})
		})
	}
	mui.Scroll(k.Context).Grow(1).Children(func() {
		kit.StatusMessage(k, message)
	})
	return true
}

// sshFailureDetails shows the command that connects to the host in a terminal,
// where it helps, and, on request, what ssh said.
func (a *App) sshFailureDetails(k kit.Ctx, id string, failure *env.SSHError) {
	cs := k.Colors()
	if sshCommandShown(failure.Failure) && failure.Command != "" {
		a.commandCard(k, "ssh-command", failure.Command)
	}
	if failure.Message == "" {
		return
	}
	open := a.pages.sshDetails == id
	icon := "expandMore"
	if open {
		icon = "expandLess"
	}
	mui.Row(k.Context).Justify(mui.Center).Children(func() {
		kit.Button(k, kit.ButtonSpec{
			ID: "ssh-details", Kind: kit.TextButton, Icon: icon, Label: a.T("sshDetails"),
			OnClick: func() {
				a.pages.sshDetails = ""
				if !open {
					a.pages.sshDetails = id
				}
			},
		})
	})
	if !open {
		return
	}
	kit.Card(k, kit.CardSpec{
		ID: "ssh-said", Color: cs.SurfaceContainerLowest, Radius: kit.CornerMedium,
		Children: func() {
			mui.Column(k.Context).MinWidth(0).Padding(gapM, gapL).Children(func() {
				kit.Label(k, failure.Message, kit.Type(kit.BodySmall), cs.OnSurfaceVariant, kit.Selectable(), kit.Monospace(), kit.Breakable()).
					MinWidth(0)
			})
		},
	}).MinWidth(0)
}

// sshSection lists the SSH hosts of the settings, which this computer adds, edits
// and removes.
func (a *App) sshSection(k kit.Ctx) {
	var items []kit.ListItemSpec
	for _, host := range a.workspace.Settings.Settings().SSHHosts {
		items = append(items, kit.ListItemSpec{
			ID: "ssh-host:" + host.ID, Title: host.Name, Subtitle: host.Address(),
			// A host is told apart by its name, as an SDK is.
			Leading: func(mui.Color) { kit.Avatar(k, kit.AvatarSpec{Name: host.Name, Size: 40}) },
			Trailing: func() {
				kit.IconButton(k, kit.IconButtonSpec{
					ID: "ssh-more:" + host.ID, Icon: "more", Tooltip: a.T("sshMore", "name", host.Name), MenuAlignEnd: true,
					Menu: []kit.MenuItem{
						{Label: a.T("sshEdit"), Icon: "edit", OnClick: func() { a.editSSHHost(host) }},
						{Label: a.T("sshRemove"), Icon: "uninstall", Danger: true, OnClick: func() { a.confirmRemoveSSHHost(host) }},
					},
				})
			},
		})
	}
	add := kit.ListItemSpec{
		ID: "ssh-add", Title: a.T("sshAdd"), OnClick: a.addSSHHost,
		Leading: func(foreground mui.Color) {
			mui.Box(k.Context).Size(40, 40).Shrink(0).Center().Children(func() { kit.Icon(k, "add", 24, foreground, 0) })
		},
	}
	if len(items) == 0 {
		add.Subtitle = a.T("sshAddHelp")
	}
	kit.GroupHeader(k, a.T("sshTitle"), nil)
	kit.ListGroup(k, append(items, add)...)
}

// addSSHHost asks for a new SSH host.
func (a *App) addSSHHost() { a.editSSHHost(settings.SSHHost{}) }

// editSSHHost asks for what host connects to, a new one where it has no ID, and
// saves it.
func (a *App) editSSHHost(host settings.SSHHost) {
	editing := host.ID != ""
	destination, name, identity, port := host.Destination, host.Name, host.IdentityFile, ""
	// A name that was taken from the destination follows it.
	if name == settings.HostName(destination) {
		name = ""
	}
	if host.Port != 0 {
		port = strconv.Itoa(host.Port)
	}
	var destinationProblem, nameProblem, portProblem, identityProblem string
	var aliases []string
	// The configuration of ssh of this computer is read apart, and a dialog that
	// closed meanwhile takes nothing of it.
	go func() {
		found := env.SSHConfigAliases(runtime.GOOS, a.environment)
		a.post(func() { aliases = found })
	}()
	a.env.ShowDialog("ssh-host", func(k kit.Ctx, closeDialog func()) kit.DialogSpec {
		submit := func() {
			saved := settings.SSHHost{
				ID: host.ID, Name: strings.TrimSpace(name), Destination: strings.TrimSpace(destination),
				IdentityFile: strings.TrimSpace(identity),
			}
			destinationProblem, nameProblem, portProblem, identityProblem = "", "", "", ""
			if !settings.ValidDestination(saved.Destination) {
				destinationProblem = a.T("sshDestinationInvalid")
			}
			if text := strings.TrimSpace(port); text != "" {
				number, err := strconv.Atoi(text)
				if err != nil || number < 1 || !settings.ValidSSHPort(number) {
					portProblem = a.T("sshPortInvalid")
				}
				saved.Port = number
			}
			if saved.IdentityFile != "" && (!settings.ValidIdentityFile(saved.IdentityFile) || !wholePath(saved.IdentityFile)) {
				identityProblem = a.T("sshIdentityInvalid")
			}
			if saved.Name == "" {
				saved.Name = settings.HostName(saved.Destination)
			}
			if destinationProblem == "" && !settings.ValidSSHName(saved.Name) {
				nameProblem = a.T("sshNameInvalid")
			}
			if destinationProblem+nameProblem+portProblem+identityProblem != "" {
				return
			}
			closeDialog()
			if !editing {
				saved.ID = settings.NewSSHHostID()
			}
			a.updateSettings(func(s *settings.AppSettings) { s.SetSSHHost(saved) })
			if !editing {
				a.announceSSHHost(saved)
			}
		}
		title := a.T("sshAdd")
		if editing {
			title = a.T("sshEditTitle", "name", host.Name)
		}
		confirm := a.T("actionSave")
		if !editing {
			confirm = a.T("projectsAddSuggestion")
		}
		return kit.DialogSpec{
			Icon: "envSsh", Title: title, MaxWidth: 560,
			Content: func() {
				mui.Column(k.Context).Gap(gapM).Children(func() {
					kit.TextField(k, kit.TextFieldSpec{
						ID: "ssh-destination", Label: a.T("sshDestination"), Hint: "user@host", Text: &destination, Monospace: true,
						Error: destinationProblem, AutoFocus: true, OnSubmit: func(string) { submit() },
						OnChange: func(string) { destinationProblem = "" },
					})
					a.sshAliasChips(k, aliases, destination, func(alias string) { destination, destinationProblem = alias, "" })
					kit.TextField(k, kit.TextFieldSpec{
						ID: "ssh-name", Label: a.T("sshName"), Hint: settings.HostName(strings.TrimSpace(destination)), Text: &name, Error: nameProblem,
						OnSubmit: func(string) { submit() }, OnChange: func(string) { nameProblem = "" },
					})
					kit.TextField(k, kit.TextFieldSpec{
						ID: "ssh-port", Label: a.T("sshPort"), Hint: "22", Text: &port, Error: portProblem,
						OnSubmit: func(string) { submit() }, OnChange: func(string) { portProblem = "" },
					})
					kit.TextField(k, kit.TextFieldSpec{
						ID: "ssh-identity", Label: a.T("sshIdentityFile"), Hint: "~/.ssh/id_ed25519", Text: &identity, Monospace: true,
						Error: identityProblem, OnSubmit: func(string) { submit() }, OnChange: func(string) { identityProblem = "" },
						Trailing: func() {
							kit.IconButton(k, kit.IconButtonSpec{ID: "ssh-identity-browse", Icon: "folder", Tooltip: a.T("actionBrowse"), OnClick: func() {
								options := chooseOptions{Title: a.T("sshIdentityChoose"), Initial: filepath.Join(a.home(), ".ssh")}
								a.choose(options, func(chosen string) { identity, identityProblem = chosen, "" })
							}})
						},
					})
				})
			},
			Actions: []func(){
				func() {
					kit.Button(k, kit.ButtonSpec{ID: "cancel", Kind: kit.TextButton, Label: a.T("actionCancel"), OnClick: closeDialog})
				},
				func() {
					kit.Button(k, kit.ButtonSpec{ID: "confirm", Kind: kit.FilledButton, Label: confirm, OnClick: submit})
				},
			},
		}
	})
}

// sshAliasChips offers the hosts of the configuration of ssh that hold what is
// typed, to choose the destination from.
func (a *App) sshAliasChips(k kit.Ctx, aliases []string, typed string, choose func(alias string)) {
	var shown []string
	needle := strings.ToLower(strings.TrimSpace(typed))
	exact := false
	for _, alias := range aliases {
		exact = exact || alias == strings.TrimSpace(typed)
	}
	for _, alias := range aliases {
		if (exact || strings.Contains(strings.ToLower(alias), needle)) && len(shown) < sshSuggestions {
			shown = append(shown, alias)
		}
	}
	if len(shown) == 0 {
		return
	}
	mui.Column(k.Key("ssh-aliases")).Gap(gapS).Children(func() {
		kit.Label(k, a.T("sshDestinationSuggestions"), kit.Type(kit.LabelLarge), k.Colors().OnSurfaceVariant, kit.Breakable())
		mui.Row(k.Context).Wrap().Gap(gapS).GapY(gapS).Children(func() {
			for _, alias := range shown {
				kit.FilterChip(k, kit.ChipSpec{
					ID: "ssh-alias:" + alias, Label: alias, Selected: strings.TrimSpace(typed) == alias,
					OnClick: func() { choose(alias) },
				})
			}
		})
	})
}

// wholePath reports whether path names a file wherever ssh runs: a whole path, or
// one of the home.
func wholePath(path string) bool {
	return filepath.IsAbs(path) || path == "~" || strings.HasPrefix(path, "~/") ||
		runtime.GOOS == "windows" && strings.HasPrefix(path, `~\`)
}

// announceSSHHost says that a host was added, and offers to connect to it.
func (a *App) announceSSHHost(host settings.SSHHost) {
	a.env.ShowSnackbar(kit.Snack{
		Text: a.T("sshAdded", "name", host.Name), Action: a.T("environmentConnect"),
		OnAction: func() {
			a.selectEnvironment(host.ID)
			if model, ok := a.workspace.Model(host.ID); ok {
				a.startEnvironment(model.Info())
			}
		},
	})
	a.invalidate()
}

// confirmRemoveSSHHost removes a host once the user agrees: the pages of it give
// way to those of this computer.
func (a *App) confirmRemoveSSHHost(host settings.SSHHost) {
	a.confirm("ssh-remove", confirmation{
		Title: a.T("sshRemoveTitle", "name", host.Name), Body: a.T("sshRemoveBody"), ConfirmLabel: a.T("sshRemove"),
		Icon: "uninstall", Destructive: true,
		OnConfirm: func() {
			if a.shell.environment == host.ID {
				a.selectEnvironment(env.LocalID)
			}
			a.updateSettings(func(s *settings.AppSettings) { s.RemoveSSHHost(host.ID) })
		},
	})
}
