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

// Installing vfox in an environment that has none, or one that is broken or too
// old: the dialog says what will be installed where, installs it once the person
// agrees and says how it goes, and offers the commands of the package managers
// for a terminal (docs/en/dev/ui-spec.md#installing-vfox).

import (
	"math"

	mui "github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/state"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// installButton opens the dialog that installs vfox in the environment of model,
// or that updates it where it is too old.
func (a *App) installButton(k kit.Ctx, model *state.EnvModel, kind kit.ButtonKind) {
	label := a.T("installVfox")
	if model.Vfox.Availability() == state.VfoxOutdated {
		label = a.T("installVfoxUpdate")
	}
	kit.Button(k, kit.ButtonSpec{ID: "install-vfox", Kind: kind, Icon: "install", Label: label, OnClick: func() { a.askInstallVfox(model) }})
}

// askInstallVfox looks for the latest release of vfox and shows what installing
// it in the environment of model does.
func (a *App) askInstallVfox(model *state.EnvModel) {
	update := model.Vfox.Availability() == state.VfoxOutdated
	// Looking again, since what was planned before may have changed.
	if phase := model.Installer.State().Phase; !phase.Busy() {
		model.Installer.Plan(phase != state.InstallIdle)
	}
	a.env.ShowDialog("install-vfox", func(k kit.Ctx, closeDialog func()) kit.DialogSpec {
		current := model.Installer.State()
		title := a.T("installVfoxTitle")
		if update {
			title = a.T("installVfoxUpdateTitle")
		}
		spec := kit.DialogSpec{
			Icon: "install", Title: title, MaxWidth: 560,
			Content: func() { a.installContent(k, model, current) },
		}
		button := func(id string, kind kit.ButtonKind, label string, click func()) func() {
			return func() {
				kit.Button(k, kit.ButtonSpec{ID: id, Kind: kind, Label: label, OnClick: click})
			}
		}
		dismiss := a.T("actionClose")
		if current.Phase == state.InstallIdle || current.Phase == state.InstallPlanning || current.Phase == state.InstallPlanned {
			dismiss = a.T("actionCancel")
		}
		spec.Actions = []func(){button("cancel", kit.TextButton, dismiss, closeDialog)}
		switch {
		case current.Phase == state.InstallPlanned:
			spec.Actions = append(spec.Actions, button("confirm", kit.FilledButton, a.T("installVfoxConfirm"), func() {
				if _, err := model.Installer.Install(current.Plan.Version); err != nil {
					a.notify(describeError(err))
				}
			}))
		case current.Phase == state.InstallFailed:
			spec.Actions = append(spec.Actions, button("confirm", kit.FilledButton, a.T("actionRetry"), func() {
				if current.Plan != nil {
					if _, err := model.Installer.Install(current.Plan.Version); err == nil {
						return
					}
				}
				model.Installer.Plan(true)
			}))
		case current.Phase == state.InstallDone && model.Local():
			spec.Actions = append(spec.Actions, button("confirm", kit.FilledButton, a.T("installVfoxTerminals"), func() {
				closeDialog()
				a.navigate(destOverview)
			}))
		}
		return spec
	})
}

// installContent is what the dialog says in each phase.
func (a *App) installContent(k kit.Ctx, model *state.EnvModel, current state.InstallState) {
	cs := k.Colors()
	body := func(text string, color mui.Color) {
		kit.Label(k, text, kit.Type(kit.BodyMedium), color, kit.Breakable())
	}
	mui.Column(k.Context).Gap(gapM).Children(func() {
		switch current.Phase {
		case state.InstallIdle, state.InstallPlanning:
			mui.Row(k.Context).Gap(gapM).AlignItems(mui.Center).Children(func() {
				kit.LoadingIndicator(k, kit.LoadingSpec{ID: "install-planning", Size: 32, Label: a.T("installVfoxLooking")})
				kit.Label(k, a.T("installVfoxLooking"), kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Breakable()).Grow(1).Shrink(1)
			})
			return
		case state.InstallDownloading:
			progress := 0.0
			text := a.T("installVfoxDownloading", "version", current.Plan.Version)
			if current.Progress >= 0 {
				progress = current.Progress
				text += " " + itoa(int(math.Floor(progress*100))) + "%"
			}
			body(text, cs.OnSurface)
			kit.WavyProgress(k, kit.WavySpec{ID: "install-progress", Value: progress, Indeterminate: current.Progress < 0, Label: text})
			return
		case state.InstallWriting:
			text := a.T("installVfoxWriting", "path", current.Plan.Path)
			body(text, cs.OnSurface)
			kit.WavyProgress(k, kit.WavySpec{ID: "install-progress", Indeterminate: true, Label: text})
			return
		case state.InstallDone:
			body(a.T("installVfoxDone", "version", current.Plan.Version, "path", current.Plan.Path), cs.OnSurface)
			if model.Local() {
				body(a.T("installVfoxActivate"), cs.OnSurfaceVariant)
			}
			return
		case state.InstallFailed:
			body(describeError(current.Err), cs.Error)
		}
		plan := current.Plan
		if plan == nil {
			return
		}
		if current.Phase == state.InstallPlanned {
			body(a.T("installVfoxPlan", "version", plan.Version, "path", plan.Path), cs.OnSurface)
			if plan.Replaces {
				body(a.T("installVfoxReplaces"), cs.OnSurfaceVariant)
			}
			if chosen := model.Preference().VfoxExecutable; chosen != "" && chosen != plan.Path {
				body(a.T("installVfoxInsteadOf", "path", chosen), cs.OnSurfaceVariant)
			}
		}
		if len(plan.Commands) > 0 {
			kit.Label(k, a.T("installVfoxOrTerminal"), kit.Type(kit.TitleSmall), cs.OnSurface, kit.Breakable()).Margin(gapS, 0, 0, 0)
			for _, command := range plan.Commands {
				name := command.Manager
				if command.Unsigned {
					name = a.T("installVfoxUnsigned", "manager", name)
				}
				body(name, cs.OnSurfaceVariant)
				a.commandCard(k, "command:"+command.Manager, command.Script)
			}
		}
		page := plan.Page
		mui.Row(k.Context).Children(func() {
			kit.Button(k, kit.ButtonSpec{ID: "release", Kind: kit.TextButton, Icon: "openInNew", Label: a.T("installVfoxRelease"),
				OnClick: func() { a.openURL(page) }})
		})
	})
}
