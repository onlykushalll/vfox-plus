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

// The card of the overview that says how a terminal of the computer comes to use the
// versions that vfox selects.

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// shellCopiedFor is how long the copy button shows that the command was copied.
const shellCopiedFor = 1200 * time.Millisecond

// shellState is what the card keeps between frames: the shell the person chose, and
// the command that was copied and when.
type shellState struct {
	shell   string
	command string
	copied  time.Time
}

// activationOf is the activation of the chosen shell, or the first one, which is the
// shell of the person at the computer.
func activationOf(activations []remote.Activation, shell string) remote.Activation {
	for _, activation := range activations {
		if activation.Shell == shell {
			return activation
		}
	}
	return activations[0]
}

// activationInstruction says what to do with the command of an activation.
func activationInstruction(activation remote.Activation) string {
	switch activation.Kind {
	case remote.ActivationOnce:
		return strings.ReplaceAll(i18n.Text("shellOnce"), "{shell}", activation.Name)
	case remote.ActivationScript:
		return i18n.Text("shellScript")
	}
	return strings.ReplaceAll(i18n.Text("shellStartup"), "{file}", activation.File)
}

// shellCard says how a terminal of the computer comes to use the versions that vfox
// selects: the shells of its system, what to do for the chosen one, and the command with
// the button that copies it. The button shows a check mark for a moment after the copy.
// There is no card for a computer that says nothing about its shells.
func (r *Root) shellCard(k kit.Ctx, inventory app.Resource[remote.Inventory], state *shellState) {
	value, loaded := inventory.Value()
	if !loaded || len(value.Vfox.Activations) == 0 {
		return
	}
	cs := k.Colors()
	services := k.Services()
	activations := value.Vfox.Activations
	chosen := activationOf(activations, state.shell)
	shells := make([]kit.Choice, len(activations))
	for i, activation := range activations {
		shells[i] = kit.Choice{Value: activation.Shell, Label: activation.Name}
	}
	copied := state.command == chosen.Command && time.Since(state.copied) < shellCopiedFor
	icon := "copy"
	if copied {
		icon = "check"
	}
	card := kit.Card(k, kit.CardSpec{
		ID:      "shell",
		Color:   cs.SurfaceContainerHighest,
		Radius:  kit.CornerLarge,
		Content: cs.OnSurface,
		Name:    i18n.Text("shellTitle"),
		Children: func() {
			ui.Column(k.Context).Padding(16).Gap(12).Children(func() {
				ui.Row(k.Context).Gap(12).Children(func() {
					kit.Icon(k, "terminal", 24, cs.Primary, 0)
					kit.Label(k, i18n.Text("shellTitle"), kit.Emph(kit.TitleMedium), cs.OnSurface, kit.Heading()).Grow(1).Shrink(1)
				})
				ui.Row(k.Context).Children(func() {
					kit.Dropdown(k, kit.DropdownSpec{
						ID:       "activationShell",
						Value:    chosen.Shell,
						Choices:  shells,
						Color:    cs.SurfaceContainerLowest,
						OnSelect: func(shell string) { state.shell = shell },
					}).Shrink(1)
				})
				kit.Label(k, activationInstruction(chosen), kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Breakable())
				kit.Card(k, kit.CardSpec{
					ID:      "command",
					Color:   cs.SurfaceContainerLowest,
					Radius:  kit.CornerMedium,
					Content: cs.OnSurface,
					Children: func() {
						ui.Row(k.Context).Padding(4, 4, 4, 16).Gap(8).Children(func() {
							kit.Label(k, chosen.Command, kit.Type(kit.BodyMedium), cs.OnSurface, kit.Monospace(), kit.Breakable(), kit.Selectable()).
								Grow(1).Shrink(1)
							kit.IconButton(k, kit.IconButtonSpec{
								ID:      "copyCommand",
								Icon:    icon,
								Tooltip: i18n.Text("copyCommand"),
								OnClick: func() {
									services.WriteClipboard(chosen.Command)
									state.command, state.copied = chosen.Command, time.Now()
									// The window is drawn again when the mark goes back to a copy.
									time.AfterFunc(shellCopiedFor, services.Invalidate)
								},
							})
						})
					},
				})
				if chosen.Kind == remote.ActivationScript {
					ui.Row(k.Context).Children(func() {
						kit.Button(k, kit.ButtonSpec{
							ID:      "activationScript",
							Kind:    kit.TextButton,
							Label:   i18n.Text("shellGetScript"),
							Icon:    "openInNew",
							OnClick: func() { r.sdkOpenLink(services, chosen.URL) },
						})
					})
				}
			})
		},
	})
	card.Margin(16, 0, 0, 0)
}
