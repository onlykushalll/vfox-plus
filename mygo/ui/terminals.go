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

// The shells of the environment on the overview, with whether vfox is activated
// in each, how a person activates it, the activation that the application writes
// once they ask for it, and those that the environment lacks, with where to get
// them (docs/en/dev/ui-spec.md#overview).

import (
	"strings"

	mui "github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/shells"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/state"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/shapes"
)

// terminalsSection lists the shells of the environment of model, and offers those
// that it lacks.
func (a *App) terminalsSection(k kit.Ctx, model *state.EnvModel) {
	cs := k.Colors()
	found := model.Shells
	if !found.HasValue() && found.Error() == nil && !found.IsLoading() {
		found.EnsureLoaded()
	}
	mui.Column(k.Key("terminals")).Children(func() {
		kit.GroupHeader(k, a.T("shellsTitle"), func() {
			a.refreshButton(k, "shells-refresh", found.IsLoading(), func() { found.Load() })
		})
		list, ok := found.Value()
		switch {
		case !ok && found.Error() != nil:
			kit.ListGroup(k, kit.ListItemSpec{
				ID: "shells-error", Title: a.T("shellsError"), Subtitle: describeError(found.Error()), SubtitleLines: 3,
				Leading: icon(k, "terminal"),
				Trailing: func() {
					kit.Button(k, kit.ButtonSpec{ID: "shells-retry", Kind: kit.TonalButton, Label: a.T("actionRetry"), OnClick: func() { found.Load() }})
				},
			})
		case !ok:
			kit.ListGroup(k, kit.ListItemSpec{
				ID: "shells-loading", Title: a.T("shellsLoading"), Leading: icon(k, "terminal"),
				Trailing: func() { kit.LoadingIndicator(k, kit.LoadingSpec{ID: "shells-loading", Size: 24}) },
			})
		case len(list.Shells) == 0:
			kit.Label(k, a.T("shellsNone"), kit.Type(kit.BodyMedium), cs.OnSurfaceVariant).Margin(0, gapL)
		default:
			a.terminalList(k, model, list.Shells)
		}
		if len(list.Available) > 0 {
			a.moreShells(k, list.Available)
		}
	})
}

// moreShells is the part after the shells of the environment that offers those that
// vfox works with and that it lacks, folded away until a person opens it.
func (a *App) moreShells(k kit.Ctx, offers []shells.Offer) {
	cs := k.Colors()
	section := mui.Column(k.Key("more-shells")).Margin(gapS, 0, 0, 0)
	open := a.pages.moreShells
	turn := section.AnimateTo("turn", kit.Flag(open), k.Theme().Motion.FastSpatial.Anim())
	toggle := func() { a.pages.moreShells = !a.pages.moreShells }
	names := make([]string, len(offers))
	for i, offer := range offers {
		names[i] = offer.Name
	}
	listed := strings.Join(names, ", ")
	position := kit.PosSingle
	if open {
		position = kit.PosFirst
	}
	section.Children(func() {
		kit.ListItem(k, kit.ListItemSpec{
			ID: "more", Title: a.T("shellsMore"), Name: a.T("shellsMore") + ", " + listed, Subtitle: listed, SubtitleLines: 3,
			Position: position, OnClick: toggle,
			Leading: func(mui.Color) {
				kit.Shape(k, shapes.ShapeCookie9, 40, cs.SecondaryContainer, func() {
					kit.Icon(k, "install", 22, cs.OnSecondaryContainer, 0)
				})
			},
			Trailing: func() {
				kit.IconButton(k, kit.IconButtonSpec{
					ID: "more-toggle", Icon: "expandMore", Tooltip: a.T("shellsMore"), Rotation: 180 * turn, Selected: open, OnClick: toggle,
				})
			},
		})
		kit.Collapsible(k, "offers", open, func() {
			mui.Column(k.Context).Gap(hairline).Margin(hairline, 0, 0, 0).Children(func() {
				for i, offer := range offers {
					a.offerItem(k, offer, kit.PositionOf(i+1, len(offers)+1))
				}
			})
		})
	})
}

// offerItem is a shell that the environment lacks: what to know of it, the button
// that opens its official page, and the commands that install it, each with the
// button that copies it.
func (a *App) offerItem(k kit.Ctx, offer shells.Offer, position kit.Position) {
	id := string(offer.ID)
	item := kit.ListItemSpec{
		ID: "offer:" + id, Title: offer.Name, Subtitle: a.offerLine(offer), SubtitleLines: 3, Position: position,
		Wrap:    a.pageWidth(k) < a.wrapItemWidth(),
		Leading: func(mui.Color) { avatar(k, offer.Name, 40) },
		Trailing: func() {
			kit.Button(k, kit.ButtonSpec{
				ID: "download:" + id, Kind: kit.TonalButton, Icon: "openInNew", Label: a.T("shellDownload"),
				OnClick: func() { a.openURL(offer.URL) },
			})
		},
	}
	if len(offer.Commands) > 0 {
		item.Below = func() {
			for i, command := range offer.Commands {
				a.commandCard(k, "command"+itoa(i), command)
			}
		}
	}
	kit.ListItem(k, item)
}

// offerLine says what a person should know of a shell that the environment lacks,
// before they get it.
func (a *App) offerLine(offer shells.Offer) string {
	var said []string
	switch offer.ID {
	case shells.OfferGitBash:
		said = append(said, a.T("shellOfferGitBash"))
	case shells.OfferClink:
		said = append(said, a.T("shellOfferClink"))
	}
	for _, note := range offer.Notes {
		said = append(said, a.shellNote(note))
	}
	return strings.Join(said, " · ")
}

// terminalList is the segmented list of the shells, each with what it takes to
// activate vfox in it once it is opened.
func (a *App) terminalList(k kit.Ctx, model *state.EnvModel, list []shells.Shell) {
	open := func(s shells.Shell) bool { return a.pages.openShell == s.ID }
	count := len(list)
	for _, s := range list {
		if open(s) {
			count++
		}
	}
	mui.Column(k.Context).Gap(hairline).Children(func() {
		at := 0
		for _, s := range list {
			a.terminalItem(k, model, s, kit.PositionOf(at, count))
			at++
			if open(s) {
				a.terminalDetail(k, s, at == count-1)
				at++
			}
		}
	})
}

// shellName is what a shell is called in the interface.
func (a *App) shellName(s shells.Shell) string {
	switch s.Family {
	case shells.FamilyCommandPrompt:
		return a.T("shellCommandPrompt")
	case shells.FamilyWSL:
		return s.Name + " (WSL)"
	}
	return s.Name
}

// shellState says whether vfox is activated in a shell.
func (a *App) shellState(s shells.Shell) string {
	switch {
	case s.Family == shells.FamilyWSL && s.State == shells.StateUnknown:
		return a.T("shellStateWsl")
	case s.State == shells.StateActive:
		return a.T("shellStateActive")
	case s.State == shells.StateInactive:
		return a.T("shellStateInactive")
	case s.State == shells.StateNotNeeded:
		return a.T("shellStateNotNeeded")
	case s.State == shells.StateNotRunning:
		return a.T("shellStateNotRunning")
	}
	return a.T("shellStateUnknown")
}

// terminalItem is a shell: whether vfox is activated in it under its name, and at
// its end what activates it, or a mark that it is. A press shows how it is
// activated, with where it is and what keeps it from it, and for a distribution of
// WSL opens it.
func (a *App) terminalItem(k kit.Ctx, model *state.EnvModel, s shells.Shell, position kit.Position) {
	cs := k.Colors()
	name := a.shellName(s)
	if s.Version != "" {
		name += " " + s.Version
	}
	state := a.shellState(s)
	var tags []kit.TagSpec
	if s.Default {
		tags = append(tags, kit.TagSpec{Label: a.T("shellDefault")})
	}
	if s.Blocked() {
		tags = append(tags, kit.TagSpec{Label: a.T("shellNeedsStep"), Icon: "warning"})
	}
	said := []string{name, state}
	for _, tag := range tags {
		said = append(said, tag.Label)
	}
	item := kit.ListItemSpec{
		ID: "shell:" + s.ID, Title: name, Name: strings.Join(said, ", "), Subtitle: state, Position: position,
		Wrap:    a.pageWidth(k) < a.wrapItemWidth(),
		Leading: func(mui.Color) { avatar(k, s.Name, 40) },
		TitleWidget: func(foreground mui.Color) {
			mui.Row(k.Context).Wrap().Gap(gapS).GapY(gapXS).AlignItems(mui.Center).Children(func() {
				kit.Label(k, name, kit.Type(kit.BodyLarge), foreground, kit.Breakable())
				for _, tag := range tags {
					kit.Tag(k, tag)
				}
			})
		},
	}
	if s.Family == shells.FamilyWSL {
		item.Trailing = func() {
			kit.Button(k, kit.ButtonSpec{
				ID: "open:" + s.ID, Kind: kit.TextButton, Label: a.T("shellOpenEnvironment"),
				OnClick: func() { a.selectEnvironment(s.Environment) },
			})
		}
		item.OnClick = func() { a.selectEnvironment(s.Environment) }
	} else {
		item.OnClick = func() {
			if a.pages.openShell == s.ID {
				a.pages.openShell = ""
			} else {
				a.pages.openShell = s.ID
			}
		}
		item.Trailing = func() {
			// With large text the button that opens the details goes under the
			// one that activates, where the row has no room for both.
			mui.Row(k.Context).Wrap().Gap(gapXS).AlignItems(mui.Center).Children(func() {
				switch {
				case s.CanActivate():
					kit.Button(k, kit.ButtonSpec{
						ID: "activate:" + s.ID, Kind: kit.TonalButton, Label: a.T("shellActivate"),
						OnClick: func() { a.askActivate(model, s) },
					})
				case s.State == shells.StateActive:
					kit.Icon(k, "current", 24, cs.Primary, 1)
				}
				turn := float32(0)
				if a.pages.openShell == s.ID {
					turn = 180
				}
				kit.IconButton(k, kit.IconButtonSpec{
					ID: "details:" + s.ID, Icon: "expandMore", Tooltip: a.T("shellDetails", "shell", a.shellName(s)), Rotation: turn,
					Selected: a.pages.openShell == s.ID, OnClick: item.OnClick,
				})
			})
		}
	}
	kit.ListItem(k, item)
}

// terminalDetail is how a shell is activated, what else a person should know of
// it, and where its activation is.
func (a *App) terminalDetail(k kit.Ctx, s shells.Shell, last bool) {
	cs := k.Colors()
	bottom := float32(kit.CornerExtraSmall)
	if last {
		bottom = kit.CornerLargeInc
	}
	el := mui.Column(k.Key("shell-detail:"+s.ID)).Background(cs.SurfaceContainer).Padding(gapM, gapL, gapL, gapL).Gap(gapS)
	kit.Radii{kit.CornerExtraSmall, kit.CornerExtraSmall, bottom, bottom}.Apply(el)
	el.Children(func() {
		say := func(text string) {
			kit.Label(k, text, kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Breakable())
		}
		if s.Path != "" {
			kit.Label(k, s.Path, kit.Type(kit.BodyMedium), cs.OnSurface, kit.Monospace(), kit.Breakable(), kit.Selectable())
		}
		if s.ActivatedIn != "" {
			say(a.T("shellActivatedIn", "file", s.ActivatedIn))
		}
		if s.State != shells.StateActive && s.ActivatedIn == "" && s.Command != "" {
			switch s.Kind {
			case vfox.ActivationOnce:
				say(a.T("homeShellOnce", "shell", a.shellName(s)))
			case vfox.ActivationScript:
				say(a.T("homeShellScript"))
			default:
				if s.File != "" {
					say(a.T("homeShellBody", "file", s.File))
				}
			}
			a.commandCard(k, "command", s.Command)
			if s.Kind == vfox.ActivationScript && s.URL != "" {
				mui.Row(k.Context).Children(func() {
					kit.Button(k, kit.ButtonSpec{
						ID: "activation-script", Kind: kit.TextButton, Label: a.T("homeShellGetScript"), Icon: "openInNew",
						OnClick: func() { a.openURL(s.URL) },
					})
				})
			}
		}
		for i, note := range s.Notes {
			say(a.shellNote(note))
			if note.Command != "" {
				a.commandCard(k, "note"+itoa(i), note.Command)
			}
		}
	})
}

// shellNote says a note of a shell.
func (a *App) shellNote(note shells.Note) string {
	switch note.Kind {
	case shells.NoteExecutionPolicy:
		return a.T("shellNoteExecutionPolicy", "value", note.Value)
	case shells.NoteLoginFile:
		return a.T("shellNoteLoginFile", "file", note.File)
	case shells.NoteMintty:
		return a.T("shellNoteMintty", "value", note.Value)
	case shells.NoteGlobalOnly:
		return a.T("shellNoteGlobalOnly")
	case shells.NoteClinkNotStarted:
		return a.T("shellNoteClinkNotStarted")
	case shells.NoteScriptMissing:
		return a.T("shellNoteScriptMissing", "file", note.File)
	case shells.NoteUnreadable:
		return a.T("shellNoteUnreadable", "file", note.File, "value", note.Value)
	case shells.NoteZDotDir:
		return a.T("shellNoteZdotdir", "file", note.File)
	case shells.NoteMinimumVersion:
		return a.T("shellNoteMinimumVersion", "value", note.Value)
	case shells.NoteCommunityPackage:
		return a.T("shellNoteCommunityPackage")
	case shells.NoteMicrosoftRepository:
		return a.T("shellNoteMicrosoftRepository")
	}
	return string(note.Kind)
}

// commandCard is a command in the monospaced font, with the button that copies it.
func (a *App) commandCard(k kit.Ctx, id, command string) mui.Element {
	cs := k.Colors()
	return kit.Card(k, kit.CardSpec{
		ID: id, Color: cs.SurfaceContainerLowest, Radius: kit.CornerMedium,
		Children: func() {
			// A word of a command, such as the destination of ssh, may be longer than the room.
			mui.Row(k.Context).MinWidth(0).Padding(0, gapXS, 0, gapL).AlignItems(mui.Center).Children(func() {
				// A command of several lines keeps away from the edges of the card.
				kit.Label(k, command, kit.Type(kit.BodyMedium), cs.OnSurface, kit.Selectable(), kit.Monospace(), kit.Breakable()).
					Grow(1).Shrink(1).MinWidth(0).Padding(gapS, 0)
				kit.IconButton(k, kit.IconButtonSpec{ID: "copy", Icon: "copy", Tooltip: a.T("actionCopy"), OnClick: func() {
					a.copy(command)
					a.notify(a.T("actionCopied"))
				}})
			})
		},
	}).MinWidth(0)
}

// askActivate asks whether vfox is to be activated in the shell, saying what
// changes, and activates it.
func (a *App) askActivate(model *state.EnvModel, s shells.Shell) {
	name := a.shellName(s)
	a.env.ShowDialog("shell-activate", func(k kit.Ctx, closeDialog func()) kit.DialogSpec {
		return kit.DialogSpec{
			Icon: "terminal", Title: a.T("shellActivateTitle", "shell", name), MaxWidth: 560,
			Content: func() {
				body := a.T("shellActivateFile", "file", s.File)
				if s.Kind == vfox.ActivationOnce {
					body = a.T("shellActivateOnce", "shell", name)
				}
				kit.Label(k, body, kit.Type(kit.BodyMedium), k.Colors().OnSurfaceVariant, kit.Breakable())
				a.commandCard(k, "activation", s.Command).Margin(gapM, 0, 0, 0)
			},
			Actions: []func(){
				func() {
					kit.Button(k, kit.ButtonSpec{ID: "cancel", Kind: kit.TextButton, Label: a.T("actionCancel"), OnClick: closeDialog})
				},
				func() {
					kit.Button(k, kit.ButtonSpec{ID: "confirm", Kind: kit.FilledButton, Label: a.T("shellActivate"), OnClick: func() {
						closeDialog()
						a.activate(model, s.ID, name)
					}})
				},
			},
		}
	})
}

// activate activates vfox in a shell in the background, and says what came of it.
func (a *App) activate(model *state.EnvModel, id, name string) {
	go func() {
		result, err := model.ActivateShell(id)
		a.post(func() {
			switch {
			case err != nil:
				a.notify(a.T("shellActivateFailed", "shell", name, "error", describeError(err)))
			case result.Shell.State == shells.StateActive || result.Changed && len(result.Shell.Notes) == 0:
				a.notify(a.T("shellActivated", "shell", name))
			default:
				// Something keeps the shell from reading the line, which its notes say.
				a.pages.openShell = id
				a.notify(a.T("shellActivatedBlocked", "shell", name))
			}
		})
	}()
}
