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

// The shells of the computer on the overview, whether vfox is activated in each,
// and how a person activates it there; a computer with an older vfox+, which says
// nothing of its shells, has the card of the activations instead.

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/shells"
	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// shellCopiedFor is how long the copy button shows that the command was copied.
const shellCopiedFor = 1200 * time.Millisecond

// shellState is what the shells keep between frames: the shell the person chose in
// the card of the activations, or the one open in the list, and the command that
// was copied and when.
type shellState struct {
	shell   string
	open    string
	command string
	copied  time.Time
}

// terminals lists the shells of the computer, or shows the card of the
// activations for a computer that says nothing of them.
func (r *Root) terminals(k kit.Ctx, inventory app.Resource[remote.Inventory], state *shellState) {
	found := r.service.Shells()
	value, loaded := found.Value()
	switch {
	case loaded && value.Loaded && len(value.Shells) > 0:
		r.shellList(k, value.Shells, state)
	case !loaded && found.Err() != nil:
		r.shellCard(k, inventory, state)
	case loaded && !value.Loading && value.Error != "":
		cs := k.Colors()
		ui.Column(k.Key("terminals")).Gap(8).Children(func() {
			kit.GroupHeader(k, i18n.Text("shellsTitle"), nil)
			kit.Label(k, value.Error, kit.Type(kit.BodyMedium), cs.Error, kit.Breakable()).Margin(0, 16)
		})
	}
}

// shellList is the list of the shells, each with what it takes to activate vfox in
// it once it is opened.
func (r *Root) shellList(k kit.Ctx, list []shells.Shell, state *shellState) {
	count := len(list)
	for _, s := range list {
		if s.ID == state.open {
			count++
		}
	}
	ui.Column(k.Key("terminals")).Gap(8).Children(func() {
		kit.GroupHeader(k, i18n.Text("shellsTitle"), nil)
		ui.Column(k.Context).Gap(2).Children(func() {
			at := 0
			for _, s := range list {
				r.shellItem(k, s, state, kit.PositionOf(at, count))
				at++
				if s.ID == state.open {
					r.shellDetail(k, s, state, at == count-1)
					at++
				}
			}
		})
	})
}

// phoneShellName is what a shell is called.
func phoneShellName(s shells.Shell) string {
	switch s.Family {
	case shells.FamilyCommandPrompt:
		return i18n.Text("shellCommandPrompt")
	case shells.FamilyWSL:
		return s.Name + " (WSL)"
	}
	return s.Name
}

// shellStateText says whether vfox is activated in a shell.
func shellStateText(s shells.Shell) string {
	switch {
	case s.Family == shells.FamilyWSL && s.State == shells.StateUnknown:
		return i18n.Text("shellStateWsl")
	case s.State == shells.StateActive:
		return i18n.Text("shellStateActive")
	case s.State == shells.StateInactive:
		return i18n.Text("shellStateInactive")
	case s.State == shells.StateNotNeeded:
		return i18n.Text("shellStateNotNeeded")
	case s.State == shells.StateNotRunning:
		return i18n.Text("shellStateNotRunning")
	}
	return i18n.Text("shellStateUnknown")
}

// shellItem is a shell with whether vfox is activated in it, which a press opens;
// a distribution of WSL opens its environment.
func (r *Root) shellItem(k kit.Ctx, s shells.Shell, state *shellState, position kit.Position) {
	cs := k.Colors()
	name := phoneShellName(s)
	if s.Version != "" {
		name += " " + s.Version
	}
	said := shellStateText(s)
	words := []string{said}
	if s.Default {
		words = append(words, i18n.Text("shellDefault"))
	}
	if s.Blocked() {
		words = append(words, i18n.Text("shellNeedsStep"))
	}
	subtitle := strings.Join(words, " · ")
	click := func() {
		if state.open == s.ID {
			state.open = ""
		} else {
			state.open = s.ID
		}
	}
	trailing := "expandMore"
	turn := float32(0)
	if state.open == s.ID {
		turn = 180
	}
	if s.Family == shells.FamilyWSL {
		click = func() { r.service.SelectEnvironment(s.Environment) }
		trailing = "chevronRight"
	}
	kit.ListItem(k, kit.ListItemSpec{
		ID: "shell/" + s.ID, Title: name, Name: name + ", " + subtitle, Subtitle: subtitle, SubtitleLines: 2, Position: position,
		Leading: func(ui.Color) { sdkAvatar(k, s.Name, 40) },
		Trailing: func() {
			ui.Row(k.Context).Gap(8).AlignItems(ui.Center).Children(func() {
				if s.State == shells.StateActive {
					kit.Icon(k, "current", 24, cs.Primary, 1)
				}
				kit.Icon(k, trailing, 24, cs.OnSurfaceVariant, 0).Rotate(turn)
			})
		},
		OnClick: click,
	})
}

// shellDetail is how a shell is activated, what else a person should know of it,
// and where its activation is.
func (r *Root) shellDetail(k kit.Ctx, s shells.Shell, state *shellState, last bool) {
	cs := k.Colors()
	bottom := float32(kit.CornerExtraSmall)
	if last {
		bottom = kit.CornerLargeInc
	}
	el := ui.Column(k.Key("shell-detail/"+s.ID)).Background(cs.SurfaceContainer).Padding(12, 16, 16, 16).Gap(8)
	kit.Radii{kit.CornerExtraSmall, kit.CornerExtraSmall, bottom, bottom}.Apply(el)
	el.Children(func() {
		say := func(text string) {
			kit.Label(k, text, kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Breakable())
		}
		if s.Path != "" {
			kit.Label(k, s.Path, kit.Type(kit.BodySmall), cs.OnSurfaceVariant, kit.Monospace(), kit.Breakable(), kit.Selectable())
		}
		if s.ActivatedIn != "" {
			say(message("shellActivatedIn", "file", s.ActivatedIn))
		}
		if s.State != shells.StateActive && s.ActivatedIn == "" && s.Command != "" {
			say(activationInstruction(remote.Activation{Name: phoneShellName(s), Kind: string(s.Kind), File: s.File}))
			r.copyCommand(k, "command", s.Command, state)
			if s.Kind == remote.ActivationScript && s.URL != "" {
				ui.Row(k.Context).Children(func() {
					services := k.Services()
					kit.Button(k, kit.ButtonSpec{
						ID: "activationScript", Kind: kit.TextButton, Label: i18n.Text("shellGetScript"), Icon: "openInNew",
						OnClick: func() { r.sdkOpenLink(services, s.URL) },
					})
				})
			}
		}
		for i, note := range s.Notes {
			say(shellNoteText(note))
			if note.Command != "" {
				r.copyCommand(k, "note"+strconv.Itoa(i), note.Command, state)
			}
		}
	})
}

// shellNoteText says a note of a shell.
func shellNoteText(note shells.Note) string {
	key := map[shells.NoteKind]string{
		shells.NoteExecutionPolicy: "shellNoteExecutionPolicy", shells.NoteLoginFile: "shellNoteLoginFile",
		shells.NoteMintty: "shellNoteMintty", shells.NoteGlobalOnly: "shellNoteGlobalOnly",
		shells.NoteClinkNotStarted: "shellNoteClinkNotStarted", shells.NoteScriptMissing: "shellNoteScriptMissing",
		shells.NoteUnreadable: "shellNoteUnreadable", shells.NoteZDotDir: "shellNoteZdotdir",
	}[note.Kind]
	if key == "" {
		return string(note.Kind)
	}
	return message(key, "value", note.Value, "file", note.File)
}

// copyCommand is a command in the monospaced font with the button that copies it,
// which shows a check mark for a moment after the copy.
func (r *Root) copyCommand(k kit.Ctx, id, command string, state *shellState) {
	cs := k.Colors()
	services := k.Services()
	icon := "copy"
	if state.command == command && time.Since(state.copied) < shellCopiedFor {
		icon = "check"
	}
	kit.Card(k, kit.CardSpec{
		ID:      id,
		Color:   cs.SurfaceContainerLowest,
		Radius:  kit.CornerMedium,
		Content: cs.OnSurface,
		Children: func() {
			ui.Row(k.Context).Padding(4, 4, 4, 16).Gap(8).Children(func() {
				kit.Label(k, command, kit.Type(kit.BodyMedium), cs.OnSurface, kit.Monospace(), kit.Breakable(), kit.Selectable()).
					Grow(1).Shrink(1)
				kit.IconButton(k, kit.IconButtonSpec{
					ID:      "copyCommand",
					Icon:    icon,
					Tooltip: i18n.Text("copyCommand"),
					OnClick: func() {
						services.WriteClipboard(command)
						state.command, state.copied = command, time.Now()
						// The window is drawn again when the mark goes back to a copy.
						time.AfterFunc(shellCopiedFor, services.Invalidate)
					},
				})
			})
		},
	})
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
				r.copyCommand(k, "command", chosen.Command, state)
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
