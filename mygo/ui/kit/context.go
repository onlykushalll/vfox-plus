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

package kit

// The contexts that the pages show one of at a time, such as the environments that
// vfox runs in: an item of the list that chooses one, which is also the strip that
// names the chosen one where there is no navigation rail (see NavSwitcher).

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// Health is how a context is doing, which colours and marks its state.
type Health int

// The healths of a context.
const (
	// HealthUnknown has no mark: nothing asked yet.
	HealthUnknown Health = iota
	// HealthGood works.
	HealthGood
	// HealthWarning works, with a limit that the user should know of, such as a
	// vfox that is only read from.
	HealthWarning
	// HealthError does not work.
	HealthError
	// HealthOff does not run.
	HealthOff
)

// ContextSpec describes an item of a context.
type ContextSpec struct {
	// ID identifies the item among its siblings between builds.
	ID any
	// Icon is the icon of the kind of the context.
	Icon string
	// Title is its name.
	Title string
	// About says what it is, such as the image of a container, and State how it is;
	// either may be empty.
	About, State string
	// Health marks the context and colours its state.
	Health Health
	// Current marks the badge of the context that the pages show.
	Current bool
	// Selected highlights the item, in the list that chooses a context.
	Selected bool
	// Trailing builds what is at the end, such as a button that starts it.
	Trailing func()
	// Below builds what is under the item, across its width, such as a button that
	// updates what it names (ListItemSpec.Below).
	Below func()
	// OnClick runs when the user chooses the item.
	OnClick func()
	// Position is where the item sits in its list.
	Position Position
}

// ContextItem is a context: its badge, its name, what it is and how it is.
func ContextItem(c Ctx, s ContextSpec) ui.Element {
	cs := c.Colors()
	var named []string
	for _, part := range []string{s.Title, s.State} {
		if part != "" {
			named = append(named, part)
		}
	}
	item := ListItemSpec{
		ID: s.ID, Position: s.Position, Title: s.Title, Name: strings.Join(named, ", "), Selected: s.Selected,
		Trailing: s.Trailing, Below: s.Below, OnClick: s.OnClick,
		Leading: func(ui.Color) { contextBadge(c, s) },
	}
	if s.About != "" || s.State != "" {
		item.SubtitleWidget = func(foreground ui.Color) {
			ui.Column(c.Context).Children(func() {
				if s.About != "" {
					Label(c, s.About, Type(BodySmall), foreground, Lines(2), Breakable())
				}
				if s.State != "" {
					style := Type(BodyMedium)
					color := cs.OnSurfaceVariant
					if s.Health == HealthError {
						color = cs.Error
					}
					ui.Row(c.Context).Gap(4).Children(func() {
						if s.Health == HealthWarning {
							Icon(c, "warning", style.Line-2, cs.Error, 0).Margin(1, 0, 0, 0)
						}
						Label(c, s.State, style, color, Lines(3), Breakable()).Grow(1).Shrink(1)
					})
				}
			})
		}
	}
	return ListItem(c, item)
}

// contextBadge is the icon of a context on a round surface, which stands out for the
// one that the pages show.
func contextBadge(c Ctx, s ContextSpec) {
	cs := c.Colors()
	background, foreground := cs.SurfaceContainerHighest, cs.OnSurfaceVariant
	if s.Current {
		background, foreground = cs.PrimaryContainer, cs.OnPrimaryContainer
	}
	ui.Box(c.Context).Size(40, 40).Shrink(0).Radius(20).Background(background).Center().Children(func() {
		Icon(c, s.Icon, 24, foreground, 0)
	})
}
