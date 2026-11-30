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
// how a person activates it there, and those that it lacks, with where to get
// them; a computer with an older vfox+, which says nothing of its shells, has the
// card of the activations instead.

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
	"github.com/version-fox/vfox-plus/mygo/ui/shapes"
)

// shellCopiedFor is how long the copy button shows that the command was copied.
const shellCopiedFor = 1200 * time.Millisecond

// shellState is what the shells keep between frames: the shell the person chose in
// the card of the activations, or the one open in the list, whether the shells that
// the computer lacks are shown, and the command that was copied and when.
type shellState struct {
	shell   string
	open    string
	more    bool
	command string
	copied  time.Time
}

// terminals lists the shells of the computer and offers those that it lacks, or
// shows the card of the activations for a computer that says nothing of its
// shells.
func (r *Root) terminals(k kit.Ctx, inventory app.Resource[remote.Inventory], state *shellState) {
	found := r.service.Shells()
	value, loaded := found.Value()
	switch {
	case loaded && value.Loaded && (len(value.Shells) > 0 || len(value.Available) > 0):
		r.shellList(k, value.Shells, value.Available, state)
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
// it once it is opened, and after it those that the computer lacks.
func (r *Root) shellList(k kit.Ctx, list []shells.Shell, offers []shells.Offer, state *shellState) {
	count := len(list)
	for _, s := range list {
		if s.ID == state.open {
			count++
		}
	}
	ui.Column(k.Key("terminals")).Gap(8).Children(func() {
		kit.GroupHeader(k, i18n.Text("shellsTitle"), nil)
		if len(list) == 0 {
			kit.Label(k, i18n.Text("shellsNone"), kit.Type(kit.BodyMedium), k.Colors().OnSurfaceVariant).Margin(0, 16)
		} else {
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
		}
		if len(offers) > 0 {
			r.moreShells(k, offers, state)
		}
	})
}

// moreShells is the part after the shells of the computer that offers those that
// vfox works with and that it lacks, folded away until a person opens it.
func (r *Root) moreShells(k kit.Ctx, offers []shells.Offer, state *shellState) {
	cs := k.Colors()
	section := ui.Column(k.Key("more-shells"))
	turn := section.AnimateTo("turn", kit.Flag(state.more), k.Theme().Motion.FastSpatial.Anim())
	names := make([]string, len(offers))
	for i, offer := range offers {
		names[i] = offer.Name
	}
	listed := strings.Join(names, ", ")
	position := kit.PosSingle
	if state.more {
		position = kit.PosFirst
	}
	section.Children(func() {
		kit.ListItem(k, kit.ListItemSpec{
			ID: "shells/more", Title: i18n.Text("shellsMore"), Name: i18n.Text("shellsMore") + ", " + listed,
			Subtitle: listed, SubtitleLines: 3, Position: position,
			Leading: func(ui.Color) {
				kit.Shape(k, shapes.ShapeCookie9, 40, cs.SecondaryContainer, func() {
					kit.Icon(k, "install", 22, cs.OnSecondaryContainer, 0)
				})
			},
			Trailing: func() { kit.Icon(k, "expandMore", 24, cs.OnSurfaceVariant, 0).Rotate(180 * turn) },
			OnClick:  func() { state.more = !state.more },
		})
		kit.Collapsible(k, "offers", state.more, func() {
			ui.Column(k.Context).Gap(2).Margin(2, 0, 0, 0).Children(func() {
				for i, offer := range offers {
					r.offerItem(k, offer, state, kit.PositionOf(i+1, len(offers)+1))
				}
			})
		})
	})
}

// offerItem is a shell that the computer lacks: what to know of it, the button that
// opens its official page on the phone, and the commands that install it on the
// computer, each with the button that copies it.
func (r *Root) offerItem(k kit.Ctx, offer shells.Offer, state *shellState, position kit.Position) {
	services := k.Services()
	id := string(offer.ID)
	item := kit.ListItemSpec{
		ID: "offer/" + id, Title: offer.Name, Subtitle: offerLine(offer), SubtitleLines: 3, Position: position,
		Leading: func(ui.Color) { sdkAvatar(k, offer.Name, 40) },
		Trailing: func() {
			kit.Button(k, kit.ButtonSpec{
				ID: "download/" + id, Kind: kit.TonalButton, Icon: "openInNew", Label: i18n.Text("shellDownload"),
				OnClick: func() { r.sdkOpenLink(services, offer.URL) },
			})
		},
	}
	if len(offer.Commands) > 0 {
		item.Below = func() {
			for i, command := range offer.Commands {
				r.copyCommand(k, "command"+strconv.Itoa(i), command, state)
			}
		}
	}
	kit.ListItem(k, item)
}

// offerLine says what a person should know of a shell that the computer lacks,
// before they get it.
func offerLine(offer shells.Offer) string {
	var said []string
	switch offer.ID {
	case shells.OfferGitBash:
		said = append(said, i18n.Text("shellOfferGitBash"))
	case shells.OfferClink:
		said = append(said, i18n.Text("shellOfferClink"))
	}
	for _, note := range offer.Notes {
		said = append(said, shellNoteText(note))
	}
	return strings.Join(said, " · ")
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
		shells.NoteMinimumVersion: "shellNoteMinimumVersion", shells.NoteCommunityPackage: "shellNoteCommunityPackage",
		shells.NoteMicrosoftRepository: "shellNoteMicrosoftRepository",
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
				// A command of several lines keeps away from the edges of the card.
				kit.Label(k, command, kit.Type(kit.BodyMedium), cs.OnSurface, kit.Monospace(), kit.Breakable(), kit.Selectable()).
					Grow(1).Shrink(1).Padding(8, 0)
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
