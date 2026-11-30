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

package picture

import (
	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// narrowPicture is the width of the window in dp below which the pictures are
// drawn for a narrow one.
const narrowPicture = 560

// textLimit is how much the text of a picture grows with the text of the
// interface: beyond it, names meet one another, and what the pictures say is
// beside them in text that grows without limit.
const textLimit = 1.3

// textScale is the scale of the text of a picture.
func textScale(k kit.Ctx) float32 { return min(max(k.Theme().TextScale, 1), textLimit) }

// canvas is the element that a picture is drawn on, on which the toolkit sets
// text as at 100 %: it sets no line of a canvas lower than a line of the text of
// the theme, which grows with the text of the system without limit, while the text
// of a picture, which the picture scales itself, grows to 130 % at the most
// (textLimit).
func canvas(k kit.Ctx) ui.Element {
	theme := *k.Context.Theme()
	theme.FontSize /= max(k.Theme().TextScale, 1)
	return ui.Themed(k.Context, &theme).Background(ui.Transparent)
}

// present makes el the picture that draw draws: the registry knows it by its
// name as what click presses, and the ring of the keyboard focus is around it.
func present(k kit.Ctx, el ui.Element, name string, click func(), draw func(p *ui.Painter, r ui.Rect)) {
	var node *kit.Node
	if click != nil {
		node = k.Env.Reg.Add(kit.Node{Role: kit.RoleButton, Name: name, Enabled: true, Click: click})
	}
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if node != nil {
			node.Rect = r
		}
		draw(p, r)
	})
	if el.FocusVisible() {
		ring := k.Colors().Secondary
		el.DrawOver(func(p *ui.Painter, r ui.Rect) { kit.DrawFocusRing(p, r, kit.Uniform(kit.CornerExtraLarge), ring) })
	}
}
