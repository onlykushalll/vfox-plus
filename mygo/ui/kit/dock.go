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

// The dock of the work that runs: a bar at the bottom of the pages that says what
// runs wherever the person is, and opens the list of tasks
// (docs/en/dev/design-system.md#task-dock).

import "github.com/egoist/mygo/ui"

// dockScope is the scope of the nodes of the task dock, which the census takes as fixed at the foot of the page.
const dockScope = "task-dock"

// DockSpec describes the task dock.
type DockSpec struct {
	// ID identifies the dock among its siblings between builds.
	ID string
	// Failed marks a task that failed, with an error icon in place of the loading
	// indicator.
	Failed bool
	// Title names the task, and Detail says how it stands.
	Title, Detail string
	// Progress is how far the task has come, from 0 to 1; negative for a task that
	// does not say.
	Progress float64
	// Actions build the buttons at the end.
	Actions []func()
	// OnClick opens the list of tasks.
	OnClick func()
}

// TaskDock is the dock of the work that runs.
func TaskDock(c Ctx, s DockSpec) ui.Element {
	cs := c.Colors()
	name := s.Title
	if s.Detail != "" {
		name += ", " + s.Detail
	}
	leave := c.Env.Reg.EnterScope(dockScope)
	defer leave()
	return Card(c, CardSpec{
		ID: s.ID, Color: cs.SurfaceContainerHigh, Radius: CornerLargeInc, Content: cs.OnSurface, Name: name,
		OnClick: s.OnClick,
		Children: func() {
			ui.Column(c.Context).Padding(8, 8, 8, 16).Gap(4).Children(func() {
				ui.Row(c.Context).Wrap().Gap(12).GapY(4).AlignItems(ui.Center).Children(func() {
					if s.Failed {
						Icon(c, "error", 24, cs.Error, 1)
					} else {
						LoadingIndicator(c, LoadingSpec{ID: "dock-busy", Size: 32, Label: s.Title})
					}
					// The text keeps a room to be read in, and the buttons go under it
					// where both do not fit.
					ui.Column(c.Context).Grow(1).Shrink(1).Basis(200 * c.Env.Theme.TextScale).MinWidth(0).Children(func() {
						Label(c, s.Title, Type(TitleSmall), cs.OnSurface, Lines(3), Breakable())
						if s.Detail != "" {
							color, options := cs.OnSurfaceVariant, []LabelOption{Lines(2), Breakable()}
							if s.Failed {
								// The list of the tasks has the message of a failure in full.
								color, options = cs.Error, append(options, Excerpt())
							}
							Label(c, s.Detail, Type(BodySmall), color, options...)
						}
					})
					ui.Row(c.Context).Gap(4).AlignItems(ui.Center).Children(func() {
						for _, action := range s.Actions {
							action()
						}
					})
				})
				if !s.Failed && s.Progress >= 0 {
					WavyProgress(c, WavySpec{ID: "dock-progress", Value: s.Progress, Label: s.Title})
				}
			})
		},
	})
}
