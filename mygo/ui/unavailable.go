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
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/state"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/shapes"
)

// unavailablePage tells the user that vfox cannot be used and what to do about
// it.
func (a *App) unavailablePage(k kit.Ctx) {
	model := a.model()
	if !model.Local() {
		a.remoteUnavailablePage(k, model)
		return
	}
	kit.Pane(k, func() {
		vfoxController := model.Vfox
		switch vfoxController.Availability() {
		case state.VfoxNotFound, state.VfoxBroken:
			missing := vfoxController.Availability() == state.VfoxNotFound
			executable, ok := vfoxController.Executable()
			if !ok {
				executable = "vfox"
			}
			message := kit.StatusSpec{
				Icon: "notFound", Shape: shapes.ShapeClover4, Title: a.T("vfoxMissingTitle"), Body: a.T("vfoxMissingBody"),
			}
			if !missing {
				message = kit.StatusSpec{
					Icon: "warning", Shape: shapes.ShapeSoftBurst, IsError: true, Title: a.T("vfoxBrokenTitle"),
					Body: a.T("vfoxBrokenBody", "path", executable),
				}
			}
			message.Actions = []func(){
				func() { a.installButton(k, model, kit.FilledButton) },
				func() {
					kit.Button(k, kit.ButtonSpec{
						ID: "locate", Kind: kit.TonalButton, Icon: "folder", Label: a.T("vfoxLocate"), OnClick: a.locateVfox,
					})
				},
				func() {
					kit.Button(k, kit.ButtonSpec{
						ID: "retry", Kind: kit.OutlinedButton, Icon: "retry", Label: a.T("actionRetry"),
						OnClick: func() { go model.Vfox.Apply(model.Preference()) },
					})
				},
				func() {
					kit.Button(k, kit.ButtonSpec{
						ID: "guide", Kind: kit.TextButton, Icon: "openInNew", Label: a.T("vfoxInstallGuide"),
						OnClick: func() { a.openURL(linkVfoxInstall) },
					})
				},
			}
			kit.StatusMessage(k, message)
		default:
			a.loadingView(k, a.T("vfoxCheckingTitle"))
		}
	}).Grow(1)
}

// locateVfox lets the user show where vfox is on the machine of the application.
func (a *App) locateVfox() {
	model := a.workspace.Local
	a.choose(chooseOptions{Title: a.T("vfoxLocate"), Initial: "/usr/local/bin"}, func(path string) {
		model.UpdatePreference(func(current settings.EnvironmentSettings) settings.EnvironmentSettings {
			current.VfoxExecutable = path
			return current
		})
	})
}
