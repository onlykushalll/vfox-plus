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

// Installing vfox in an environment that has none, one that does not work or one
// that is too old: the button beside what says so, and the dialog that says what
// the computer would install where, has it installed once the person agrees and
// shows how far it is, with the commands of the package managers for a terminal
// (docs/en/dev/ui-spec.md#installing-vfox). The computer installs it, and goes on
// when the dialog is closed.

import (
	"context"
	"math"
	"strconv"
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// vfoxGuide is the guide of vfox on installing it.
const vfoxGuide = "https://vfox.dev/guides/quick-start.html"

// vfoxInstallable reports whether the phone offers to install vfox in the
// environment that view shows: where it has no vfox, one that is too old, or one
// that does not work in an environment that the computer reached, on a computer
// that can install it.
func (r *Root) vfoxInstallable(view environmentView) bool {
	if view.vfox == nil {
		return false
	}
	switch view.vfox.Availability {
	case remote.AvailabilityNotFound, remote.AvailabilityOutdated:
	case remote.AvailabilityBroken:
		// The computer says how the shells of another environment activate vfox
		// once it has reached it.
		if view.chosen.ID != remote.LocalEnvironment && len(view.vfox.Activations) == 0 {
			return false
		}
	default:
		return false
	}
	return r.service.CanInstallVfox(view.chosen.ID)
}

// installVfoxButton is the button that opens the dialog that installs vfox in the
// chosen environment, or updates it where it is too old.
func (r *Root) installVfoxButton(k kit.Ctx, view environmentView) {
	id, update := view.chosen.ID, view.outdated()
	label := i18n.Text("installVfox")
	if update {
		label = i18n.Text("installVfoxUpdate")
	}
	kit.Button(k, kit.ButtonSpec{
		ID: "installVfox", Kind: kit.FilledButton, Icon: "install", Label: label,
		OnClick: func() { r.openInstallVfox(id, update) },
	})
}

// installDialog is what the dialog that installs vfox keeps from frame to frame.
type installDialog struct {
	// environment is the ID of the environment that vfox is installed in.
	environment string
	// update says that vfox is there already, and too old.
	update bool
	// copied is the command of a package manager that was copied last.
	copied shellState
	// asking is set while the computer is asked to install.
	asking atomic.Bool
	// told says that the computer has said where installing stands, and replanned
	// that it was asked to look again, since it told of an install that vfox has
	// not outlived.
	told, replanned bool
}

// openInstallVfox opens the dialog that installs vfox in the environment with id,
// which says what the computer says of it then, and updates it where update is
// set.
func (r *Root) openInstallVfox(id string, update bool) {
	r.service.ForgetInstaller(id)
	dialog := &installDialog{environment: id, update: update}
	r.env.ShowDialog("installVfox/"+id, func(c kit.Ctx, close func()) kit.DialogSpec {
		return r.installVfoxDialog(c, dialog, close)
	})
}

// installUnanswered is the phase of the dialog while the computer has not said
// where installing stands, and why it has not is known.
const installUnanswered = ""

// installVfoxDialog is the dialog in a frame. It closes where the phone shows
// another environment, such as when the computer lists its own no longer, or no
// computer.
func (r *Root) installVfoxDialog(c kit.Ctx, d *installDialog, close func()) kit.DialogSpec {
	if r.app.Screen() != app.ScreenTabs || r.service.Selected() != d.environment {
		close()
	}
	res := r.service.Installer(d.environment)
	current, phase := r.installShown(d, res)
	title := i18n.Text("installVfoxTitle")
	if d.update {
		title = i18n.Text("installVfoxUpdateTitle")
	}
	dismiss := i18n.Text("close")
	if phase == remote.InstallPlanning || phase == remote.InstallPlanned {
		dismiss = i18n.Text("cancel")
	}
	actions := []func(){func() {
		kit.Button(c, kit.ButtonSpec{ID: "dismiss", Kind: kit.TextButton, Label: dismiss, OnClick: close})
	}}
	confirm := func(label string, click func()) {
		actions = append(actions, func() {
			kit.Button(c, kit.ButtonSpec{
				ID: "confirm", Kind: kit.FilledButton, Label: label, Disabled: d.asking.Load(), OnClick: click,
			})
		})
	}
	switch {
	case phase == installUnanswered:
		confirm(i18n.Text("retry"), func() {
			d.told, d.replanned = false, false
			r.service.ForgetInstaller(d.environment)
		})
	case phase == remote.InstallPlanned:
		confirm(i18n.Text("installVfoxConfirm"), func() { r.installVfox(d, current.Plan.Version) })
	case phase == remote.InstallFailed:
		confirm(i18n.Text("retry"), func() { r.retryInstallVfox(d, current.Plan) })
	case phase == remote.InstallDone && d.environment == remote.LocalEnvironment:
		confirm(i18n.Text("installVfoxTerminals"), func() {
			close()
			r.showTerminals()
		})
	}
	return kit.DialogSpec{
		Icon: "install", Title: title, MaxWidth: 560, Actions: actions,
		Content: func() { r.installVfoxContent(c, d, res, current, phase) },
	}
}

// installShown is what the dialog shows of the installer that the computer
// answered, and the phase it shows it in: one of those of remote.Installer, where
// what the phase needs is known, or installUnanswered. A look for a release that
// failed before the dialog opened is made again, which the computer does only when
// asked to; and so, once, is the look for an install that is done where vfox is
// gone or too old again.
func (r *Root) installShown(d *installDialog, res app.Resource[remote.Installer]) (remote.Installer, string) {
	current, answered := res.Value()
	switch {
	case !answered && res.Err() != nil:
		return current, installUnanswered
	case !answered:
		return current, remote.InstallPlanning
	}
	first := !d.told
	d.told = true
	switch current.Phase {
	case remote.InstallFailed:
		if first && current.Plan == nil {
			r.service.ReplanInstaller(d.environment)
			return current, remote.InstallPlanning
		}
		return current, current.Phase
	case remote.InstallDone:
		switch current.Vfox.Availability {
		case remote.AvailabilityNotFound, remote.AvailabilityBroken, remote.AvailabilityOutdated:
			if !d.replanned {
				d.replanned = true
				r.service.ReplanInstaller(d.environment)
			}
			return current, remote.InstallPlanning
		}
	case remote.InstallPlanned, remote.InstallDownloading, remote.InstallWriting:
	default:
		return current, remote.InstallPlanning
	}
	if current.Plan == nil {
		return current, remote.InstallPlanning
	}
	return current, current.Phase
}

// installVfox has the computer install the release of version that it planned,
// once at a time.
func (r *Root) installVfox(d *installDialog, version string) {
	if d.asking.Swap(true) {
		return
	}
	r.Do(func(ctx context.Context) error {
		defer func() {
			d.asking.Store(false)
			r.invalidate()
		}()
		return r.service.InstallVfox(ctx, d.environment, version)
	}, "")
}

// retryInstallVfox tries again what failed: the install of the release planned,
// or the look for one where there is none.
func (r *Root) retryInstallVfox(d *installDialog, plan *remote.InstallPlan) {
	if plan == nil {
		r.service.ReplanInstaller(d.environment)
		return
	}
	r.installVfox(d, plan.Version)
}

// installVfoxContent is what the dialog says in the phase shown, and why the
// computer did not answer the last time it was asked.
func (r *Root) installVfoxContent(c kit.Ctx, d *installDialog, res app.Resource[remote.Installer], current remote.Installer, phase string) {
	cs := c.Colors()
	say := func(text string, color ui.Color) {
		kit.Label(c, text, kit.Type(kit.BodyMedium), color, kit.Breakable())
	}
	ui.Column(c.Context).Gap(12).Children(func() {
		switch phase {
		case installUnanswered:
			say(sdkErrorText(res.Err()), cs.Error)
			return
		case remote.InstallPlanning:
			ui.Row(c.Key("looking")).Gap(12).AlignItems(ui.Center).Children(func() {
				looking := i18n.Text("installVfoxLooking")
				kit.LoadingIndicator(c, kit.LoadingSpec{ID: "installLooking", Size: 32, Label: looking})
				kit.Label(c, looking, kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Breakable()).Grow(1).Shrink(1)
			})
		case remote.InstallDownloading:
			text := message("installVfoxDownloading", "version", current.Plan.Version)
			value, known := 0.0, current.Progress != nil
			if known {
				value = *current.Progress
				text += " " + strconv.Itoa(int(math.Floor(value*100))) + "%"
			}
			say(text, cs.OnSurface)
			kit.WavyProgress(c, kit.WavySpec{ID: "installProgress", Value: value, Indeterminate: !known, Label: text})
		case remote.InstallWriting:
			text := message("installVfoxWriting", "path", current.Plan.Path)
			say(text, cs.OnSurface)
			kit.WavyProgress(c, kit.WavySpec{ID: "installProgress", Indeterminate: true, Label: text})
		case remote.InstallDone:
			say(message("installVfoxDone", "version", current.Plan.Version, "path", current.Plan.Path), cs.OnSurface)
			if d.environment == remote.LocalEnvironment {
				say(i18n.Text("installVfoxActivate"), cs.OnSurfaceVariant)
			}
		default:
			if phase == remote.InstallFailed {
				reason := current.Error
				if reason == "" {
					reason = i18n.Text("failed")
				}
				say(reason, cs.Error)
			}
			if current.Plan != nil {
				r.installVfoxPlan(c, d, *current.Plan, phase == remote.InstallPlanned)
			}
		}
		if err := res.Err(); err != nil {
			say(sdkErrorText(err), cs.Error)
		}
	})
}

// installVfoxPlan says what installing does, where it waits for the person
// (planned), and offers the commands of the package managers of the environment,
// which a person runs in a terminal there, and the page of the release, which the
// phone opens.
func (r *Root) installVfoxPlan(c kit.Ctx, d *installDialog, plan remote.InstallPlan, planned bool) {
	cs := c.Colors()
	say := func(text string, color ui.Color) {
		kit.Label(c, text, kit.Type(kit.BodyMedium), color, kit.Breakable())
	}
	if planned {
		say(message("installVfoxPlan", "version", plan.Version, "path", plan.Path), cs.OnSurface)
		if plan.Replaces {
			say(i18n.Text("installVfoxReplaces"), cs.OnSurfaceVariant)
		}
		// The chosen environment is that of the dialog.
		if settings, loaded := r.service.Settings().Value(); loaded && settings.VfoxExecutable != "" && settings.VfoxExecutable != plan.Path {
			say(message("installVfoxInsteadOf", "path", settings.VfoxExecutable), cs.OnSurfaceVariant)
		}
	}
	if len(plan.Commands) > 0 {
		kit.Label(c, i18n.Text("installVfoxOrTerminal"), kit.Type(kit.TitleSmall), cs.OnSurface, kit.Heading(), kit.Breakable()).Margin(4, 0, 0, 0)
		for _, command := range plan.Commands {
			name := command.Manager
			if command.Unsigned {
				name = message("installVfoxUnsigned", "manager", name)
			}
			ui.Column(c.Key("command/" + command.Manager)).Gap(4).Children(func() {
				say(name, cs.OnSurfaceVariant)
				r.copyCommand(c, "command", command.Script, &d.copied)
			})
		}
	}
	services := c.Services()
	ui.Row(c.Context).Children(func() {
		kit.Button(c, kit.ButtonSpec{
			ID: "release", Kind: kit.TextButton, Icon: "openInNew", Label: i18n.Text("installVfoxRelease"),
			OnClick: func() { r.sdkOpenLink(services, plan.Page) },
		})
	})
}

// showTerminals shows the shells of the computer, which are on the overview.
func (r *Root) showTerminals() {
	r.app.SelectTab(app.TabOverview)
	r.terminalsAsked = true
}
