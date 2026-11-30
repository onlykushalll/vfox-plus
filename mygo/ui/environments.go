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

// The environments that vfox runs in (the machine of the application, the
// distributions of WSL, the development containers and the SSH hosts): the one
// that the pages show, the switcher of the navigation rail and the strip of a
// narrow window, the dialog that chooses another one and starts or connects to
// one, what a page says of a vfox that is read only or cannot run there, and the
// paths that the user chooses for one (docs/en/dev/ui-spec.md#environments).

import (
	"context"
	"strings"
	"time"

	mui "github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/state"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/shapes"
)

// pathTimeout bounds how long it takes to say where a chosen path is in an
// environment.
const pathTimeout = 30 * time.Second

// environmentsHeight is the greatest height in dp of the list of the dialog of
// the environments, beyond which it scrolls: room for about five of them.
const environmentsHeight = 480

// model is the state of the environment that the pages show.
func (a *App) model() *state.EnvModel {
	if model, ok := a.workspace.Model(a.shell.environment); ok {
		return model
	}
	return a.workspace.Local
}

// selectEnvironment shows the pages of the environment with id.
func (a *App) selectEnvironment(id string) {
	if id == env.LocalID {
		id = ""
	}
	if id == a.shell.environment {
		return
	}
	if id != "" {
		if _, ok := a.workspace.Model(id); !ok {
			return
		}
	}
	a.shell.environment = id
	a.shell.selectedSdk, a.shell.registry, a.shell.system = "", false, false
	a.resetEnvironmentPages()
	a.invalidate()
}

// existingModel is the state of an environment that was shown or asked about, or
// nil.
func (a *App) existingModel(id string) *state.EnvModel {
	for _, model := range a.workspace.Models() {
		if model.ID() == id {
			return model
		}
	}
	return nil
}

// environmentInfo is what discovery says about the environment of model now, or
// said last when it no longer lists it.
func (a *App) environmentInfo(model *state.EnvModel) env.Info {
	for _, info := range a.workspace.Environments() {
		if info.ID == model.ID() {
			return info
		}
	}
	return model.Info()
}

// environmentName is what people call an environment.
func (a *App) environmentName(info env.Info) string {
	switch {
	case info.ID == env.LocalID:
		return a.T("environmentLocal")
	case info.Name != "":
		return info.Name
	}
	return info.ID
}

// environmentIcon is the icon of a kind of environment.
func environmentIcon(kind env.Kind) string {
	switch kind {
	case env.KindWSL:
		return "envWsl"
	case env.KindContainer:
		return "envContainer"
	case env.KindSSH:
		return "envSsh"
	}
	return "envLocal"
}

// environmentAbout says what an environment is: its kind, with the image of a
// container or the distribution whose Docker runs it, or the destination of an SSH
// host. It is empty for the machine of the application.
func (a *App) environmentAbout(info env.Info) string {
	var parts []string
	switch info.Kind {
	case env.KindWSL:
		parts = append(parts, a.T("environmentKindWsl"))
	case env.KindContainer:
		parts = append(parts, a.T("environmentKindContainer"))
	case env.KindSSH:
		parts = append(parts, a.T("environmentKindSsh"))
	}
	if info.Detail != "" {
		parts = append(parts, info.Detail)
	}
	return strings.Join(parts, " · ")
}

// environmentState says how an environment is, once something asked for it: model
// is nil while nothing did.
func (a *App) environmentState(info env.Info, model *state.EnvModel) (string, kit.Health) {
	local := info.ID == env.LocalID
	ssh := info.Kind == env.KindSSH
	availability, version := state.VfoxUnknown, ""
	if model != nil {
		availability = model.Vfox.Availability()
		version, _ = model.Vfox.Version()
	}
	switch {
	case model != nil && model.Starting():
		return a.startingText(info), kit.HealthUnknown
	case ssh && !info.Running:
		if model != nil && model.StartFailure() != nil {
			return a.sshShortError(model.StartFailure()), kit.HealthError
		}
		return a.T("environmentNotConnected"), kit.HealthOff
	case !local && !info.Running:
		return a.T("environmentStopped"), kit.HealthOff
	}
	switch availability {
	case state.VfoxReady:
		return a.T("homeSubtitle", "version", version), kit.HealthGood
	case state.VfoxOutdated:
		return a.T("environmentOutdated", "version", version), kit.HealthWarning
	case state.VfoxNotFound:
		return a.T("environmentNoVfox"), kit.HealthError
	case state.VfoxBroken:
		if failure := sshFailureOf(model.Vfox.Error()); failure != nil {
			return a.sshShortFailure(failure.Failure), kit.HealthError
		}
		return a.T("environmentBroken"), kit.HealthError
	case state.VfoxStopped:
		return a.T("environmentStopped"), kit.HealthOff
	case state.VfoxChecking:
		return a.T("environmentChecking"), kit.HealthUnknown
	}
	if local {
		return "", kit.HealthUnknown
	}
	return a.T("environmentRunning"), kit.HealthUnknown
}

// startingText says that an environment is being started, or an SSH host
// connected to.
func (a *App) startingText(info env.Info) string {
	if info.Kind == env.KindSSH {
		return a.T("environmentConnecting")
	}
	return a.T("environmentStarting")
}

// sshShortError is why connecting to an SSH host failed, in a few words.
func (a *App) sshShortError(err error) string {
	if failure := sshFailureOf(err); failure != nil {
		return a.sshShortFailure(failure.Failure)
	}
	return a.T("sshShortFailed")
}

// environmentsShown reports whether the choice of the environment has a place: for
// a machine with others, and while the pages show another one than the machine.
func (a *App) environmentsShown() bool {
	return len(a.workspace.Environments()) > 1 || !a.model().Local()
}

// environmentSwitcher is the switcher of the navigation rail, which says how the
// environment is in a few words: the pages say more.
func (a *App) environmentSwitcher() *kit.NavSwitcher {
	model := a.model()
	info := a.environmentInfo(model)
	text, health := a.environmentState(info, model)
	if info.ID == env.LocalID || info.Running {
		switch model.Vfox.Availability() {
		case state.VfoxOutdated:
			text = a.T("environmentShortOutdated")
		case state.VfoxNotFound:
			text = a.T("environmentShortNoVfox")
		case state.VfoxBroken:
			if sshFailureOf(model.Vfox.Error()) == nil {
				text = a.T("environmentShortBroken")
			}
		}
	}
	return &kit.NavSwitcher{
		Icon: environmentIcon(info.Kind), Label: a.environmentName(info), Detail: text, Health: health,
		Tooltip: a.T("environmentSwitch"), OnClick: a.openEnvironments,
	}
}

// environmentStrip is the strip above the pages of a narrow window that names the
// environment that they are of and chooses another one.
func (a *App) environmentStrip(k kit.Ctx) {
	model := a.model()
	info := a.environmentInfo(model)
	text, health := a.environmentState(info, model)
	// The pages say the version of a vfox that is ready, and the banner above them
	// that it is only read: the strip then says what the environment is instead.
	if health == kit.HealthGood || health == kit.HealthWarning {
		text, health = a.environmentAbout(info), kit.HealthUnknown
	}
	mui.Column(k.Context).Padding(gapS, gapL, 0, gapL).Children(func() {
		kit.ContextItem(k, kit.ContextSpec{
			ID: "environment-strip", Position: kit.PosSingle, Current: true, Icon: environmentIcon(info.Kind),
			Title: a.environmentName(info), State: text, Health: health, OnClick: a.openEnvironments,
			Trailing: func() {
				kit.IconButton(k, kit.IconButtonSpec{
					ID: "switch-environment", Icon: "envSwitch", Tooltip: a.T("environmentSwitch"), OnClick: a.openEnvironments,
				})
			},
		})
	})
}

// openEnvironments lists the environments, which it looks for again, to choose one
// and to start one that does not run.
func (a *App) openEnvironments() {
	a.workspace.Discover()
	a.env.ShowDialog("environments", func(k kit.Ctx, closeDialog func()) kit.DialogSpec {
		environments := a.workspace.Environments()
		discovering := a.workspace.Discovering()
		return kit.DialogSpec{
			Icon: "envSwitch", Title: a.T("environmentTitle"), MaxWidth: 560,
			Content: func() {
				if discovering {
					mui.Row(k.Key("discovering")).Gap(gapM).AlignItems(mui.Center).Margin(0, 0, gapM, 0).Children(func() {
						kit.LoadingIndicator(k, kit.LoadingSpec{ID: "discovering", Size: 24, Label: a.T("environmentDiscovering")})
						kit.Label(k, a.T("environmentDiscovering"), kit.Type(kit.BodyMedium), k.Colors().OnSurfaceVariant).Grow(1).Shrink(1)
					})
				}
				mui.Scroll(k.Context).MaxHeight(environmentsHeight).Shrink(1).Children(func() {
					mui.Column(k.Context).Gap(hairline).Children(func() {
						for i, info := range environments {
							a.environmentChoice(k, info, kit.PositionOf(i, len(environments)), closeDialog)
						}
					})
				})
			},
			Actions: []func(){
				func() {
					kit.Button(k, kit.ButtonSpec{
						ID: "environments-add-ssh", Kind: kit.TextButton, Icon: "add", Label: a.T("sshAdd"),
						OnClick: func() {
							closeDialog()
							a.addSSHHost()
						},
					})
				},
				func() {
					kit.Button(k, kit.ButtonSpec{
						ID: "environments-refresh", Kind: kit.TextButton, Icon: "refresh", Label: a.T("actionRefresh"),
						Disabled: discovering, OnClick: func() { a.workspace.Discover() },
					})
				},
				func() {
					kit.Button(k, kit.ButtonSpec{ID: "close", Kind: kit.TextButton, Label: a.T("actionClose"), OnClick: closeDialog})
				},
			},
		}
	})
}

// environmentChoice is an environment of the dialog: what it is and how it is, with
// the button that starts one that does not run, or connects to it. Choosing it
// shows its pages.
func (a *App) environmentChoice(k kit.Ctx, info env.Info, position kit.Position, closeDialog func()) {
	chosen := info.ID == a.model().ID()
	text, health := a.environmentState(info, a.existingModel(info.ID))
	kit.ContextItem(k, kit.ContextSpec{
		ID: "environment:" + info.ID, Position: position, Selected: chosen, Current: chosen,
		Icon: environmentIcon(info.Kind), Title: a.environmentName(info), About: a.environmentAbout(info), State: text, Health: health,
		Trailing: func() {
			switch {
			case info.ID != env.LocalID && !info.Running:
				a.startButton(k, info, "start:"+info.ID)
			case chosen:
				kit.Icon(k, "check", 24, k.Colors().Primary, 0)
			}
		},
		OnClick: func() {
			closeDialog()
			a.selectEnvironment(info.ID)
		},
	})
}

// startButton starts an environment that does not run, or connects to an SSH
// host, which only the user asks for.
func (a *App) startButton(k kit.Ctx, info env.Info, id string) {
	model := a.existingModel(info.ID)
	starting := model != nil && model.Starting()
	label, iconName := a.T("environmentStart"), "envStart"
	if info.Kind == env.KindSSH {
		label, iconName = a.T("environmentConnect"), "envConnect"
	}
	if starting {
		label = a.startingText(info)
	}
	kit.Button(k, kit.ButtonSpec{
		ID: id, Kind: kit.FilledButton, Icon: iconName, Label: label, Disabled: starting,
		OnClick: func() { a.startEnvironment(info) },
	})
}

// startEnvironment starts the environment of info, or connects to it, on the
// request of the user, and says when it cannot.
func (a *App) startEnvironment(info env.Info) {
	model, ok := a.workspace.Model(info.ID)
	if !ok || model.Starting() {
		return
	}
	name := a.environmentName(info)
	result := a.workspace.StartEnvironment(info.ID)
	go func() {
		if err := <-result; err != nil {
			a.post(func() {
				switch {
				case info.Kind != env.KindSSH:
					a.notify(a.T("environmentStartFailed", "name", name, "error", describeError(err)))
				case !a.explains(info.ID):
					// The page of the host says why, and what to do.
					a.notify(a.T("environmentConnectFailed", "name", name, "reason", a.sshShortError(err)))
				}
			})
		}
	}()
}

// explains reports whether the page that is shown is one that says why the
// environment of id cannot run vfox.
func (a *App) explains(id string) bool {
	return a.model().ID() == id && a.shell.destination != destSettings && a.shell.destination != destTasks
}

// taskPlace names the environment of a task, for a machine with more than one; it
// is empty for a machine with only its own.
func (a *App) taskPlace(task *state.VfoxTask) string {
	local := task.Environment == "" || task.Environment == env.LocalID
	if local {
		if len(a.workspace.Environments()) < 2 {
			return ""
		}
		return a.T("environmentLocal")
	}
	if model, ok := a.workspace.Model(task.Environment); ok {
		return a.environmentName(a.environmentInfo(model))
	}
	return task.Environment
}

// readOnlyBanner says above the pages of an environment that its vfox is only read
// from, and how to upgrade it.
func (a *App) readOnlyBanner(k kit.Ctx) mui.Element {
	version, _ := a.model().Vfox.Version()
	cs := k.Colors()
	return kit.Card(k, kit.CardSpec{
		ID: "read-only", Color: cs.SecondaryContainer, Radius: kit.CornerLarge, Content: cs.OnSecondaryContainer,
		Children: func() {
			mui.Row(k.Context).Wrap().Gap(gapM).GapY(gapS).Padding(gapM, gapL).AlignItems(mui.Center).Children(func() {
				kit.Icon(k, "warning", 24, cs.Error, 0)
				mui.Column(k.Context).Grow(1).Shrink(1).Basis(scaled(k, 280)).Children(func() {
					kit.Label(k, a.T("environmentReadOnlyTitle", "version", version), kit.Emph(kit.TitleSmall), cs.OnSecondaryContainer,
						kit.Breakable())
					kit.Label(k, a.T("environmentReadOnly"), kit.Type(kit.BodyMedium), cs.OnSecondaryContainer, kit.Breakable())
				})
				a.installButton(k, a.model(), kit.FilledButton)
				kit.Button(k, kit.ButtonSpec{
					ID: "upgrade", Kind: kit.TextButton, Icon: "openInNew", Label: a.T("environmentUpgrade"),
					OnClick: func() { a.openURL(linkVfoxInstall) },
				})
			})
		},
	})
}

// remoteUnavailablePage says why vfox cannot be used in another environment than
// the machine of the application, and what to do about it.
func (a *App) remoteUnavailablePage(k kit.Ctx, model *state.EnvModel) {
	info := a.environmentInfo(model)
	name := a.environmentName(info)
	retry := func() {
		kit.Button(k, kit.ButtonSpec{
			ID: "retry", Kind: kit.TonalButton, Icon: "retry", Label: a.T("actionRetry"),
			OnClick: func() { go model.Vfox.Check() },
		})
	}
	settingsPage := func() {
		kit.Button(k, kit.ButtonSpec{
			ID: "settings", Kind: kit.OutlinedButton, Icon: "settings", Label: a.T("navSettings"),
			OnClick: func() { a.navigate(destSettings) },
		})
	}
	// vfox is installed in an environment that was reached.
	install := func(actions ...func()) []func() {
		if model.Vfox.Connection() == nil {
			return actions
		}
		return append([]func(){func() { a.installButton(k, model, kit.FilledButton) }}, actions...)
	}
	kit.Pane(k, func() {
		if info.Kind == env.KindSSH && a.sshStatus(k, model, info) {
			return
		}
		switch model.Vfox.Availability() {
		case state.VfoxStopped:
			kit.StatusMessage(k, kit.StatusSpec{
				Icon: environmentIcon(info.Kind), Shape: shapes.ShapeClover4,
				Title: a.T("environmentStoppedTitle", "name", name), Body: a.T("environmentStoppedBody"),
				Actions: []func(){func() { a.startButton(k, info, "start") }},
			})
		case state.VfoxNotFound:
			kit.StatusMessage(k, kit.StatusSpec{
				Icon: "notFound", Shape: shapes.ShapeClover4,
				Title: a.T("environmentNoVfoxTitle", "name", name), Body: a.T("environmentNoVfoxBody"),
				Actions: install(retry, settingsPage),
			})
		case state.VfoxBroken:
			body := ""
			if err := model.Vfox.Error(); err != nil {
				body = describeError(err)
			}
			kit.StatusMessage(k, kit.StatusSpec{
				Icon: "warning", Shape: shapes.ShapeSoftBurst, IsError: true,
				Title: a.T("environmentBrokenTitle", "name", name), Body: body, Actions: install(retry, settingsPage),
			})
		default:
			a.loadingView(k, a.T("environmentChecking"))
		}
	}).Grow(1)
}

// canBrowse reports whether the paths that the user chooses on the machine of the
// application can be found in the environment of model.
func canBrowse(model *state.EnvModel) bool {
	if model.Local() {
		return true
	}
	connection := model.Vfox.Connection()
	return connection != nil && connection.TargetPath != nil
}

// choosePath lets the user choose a file or a directory of the machine of the
// application that the environment of model sees, and runs onChosen with its path
// there, on the main thread; onHidden runs when the environment does not see it.
func (a *App) choosePath(model *state.EnvModel, options chooseOptions, onChosen func(path string), onHidden func()) {
	if model.Local() {
		a.choose(options, onChosen)
		return
	}
	connection := model.Vfox.Connection()
	// The chooser starts where the user is on the machine of the application.
	options.Initial = a.home()
	a.choose(options, func(chosen string) {
		go func() {
			target, found := "", false
			if connection != nil && connection.TargetPath != nil {
				ctx, cancel := context.WithTimeout(context.Background(), pathTimeout)
				defer cancel()
				target, found = connection.TargetPath(ctx, chosen)
			}
			a.post(func() {
				if !found {
					onHidden()
					return
				}
				onChosen(target)
			})
		}()
	})
}

// askExecutable sets the path of vfox in another environment than the machine of
// the application.
func (a *App) askExecutable(model *state.EnvModel) {
	text := model.Preference().VfoxExecutable
	name := a.environmentName(a.environmentInfo(model))
	a.env.ShowDialog("executable", func(k kit.Ctx, closeDialog func()) kit.DialogSpec {
		submit := func() {
			closeDialog()
			value := strings.TrimSpace(text)
			model.UpdatePreference(func(current settings.EnvironmentSettings) settings.EnvironmentSettings {
				current.VfoxExecutable = value
				return current
			})
		}
		return kit.DialogSpec{
			Icon: "terminal", Title: a.T("environmentExecutableTitle", "name", name), MaxWidth: 560,
			Content: func() {
				kit.TextField(k, kit.TextFieldSpec{
					ID: "path", Label: a.T("settingsExecutable"), Helper: a.T("environmentExecutableHelp"), AutoFocus: true,
					Text: &text, Monospace: true, OnSubmit: func(string) { submit() },
				})
			},
			Actions: []func(){
				func() {
					kit.Button(k, kit.ButtonSpec{ID: "cancel", Kind: kit.TextButton, Label: a.T("actionCancel"), OnClick: closeDialog})
				},
				func() {
					kit.Button(k, kit.ButtonSpec{ID: "confirm", Kind: kit.FilledButton, Label: a.T("actionSave"), OnClick: submit})
				},
			},
		}
	})
}
