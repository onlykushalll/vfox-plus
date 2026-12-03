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

import (
	"github.com/egoist/mygo/ui"
)

// A dialog keeps dialogEdge dp from the edges of the window, and has dialogPadding dp of padding.
const (
	dialogEdge    = 24
	dialogPadding = 24
)

// DialogContentWidth is the width in dp that the content of a dialog has, the dialog being at most maxWidth wide (560 when that
// is 0): a window leaves it less when it is narrow. What a dialog holds that has to know its room, a group of segments, is told it.
func DialogContentWidth(c Ctx, maxWidth float32) float32 {
	if maxWidth == 0 {
		maxWidth = 560
	}
	width, _ := dialogRoom(c)
	return min(maxWidth, width-2*dialogEdge) - 2*dialogPadding
}

// dialogRoom is the width and the height in dp of the part of the window that nothing of the system covers, such as the bars, the
// cutout and the keyboard of a phone, which a dialog keeps clear of.
func dialogRoom(c Ctx) (width, height float32) {
	width, height = c.Size()
	top, right, bottom, left := c.SafeArea()
	return width - left - right, height - top - bottom
}

// DialogSpec describes a Material 3 dialog: a modal surface with an icon, a title,
// content and actions. It scales in on a spring and fades in.
type DialogSpec struct {
	// Icon is shown above the title, if any.
	Icon string
	// IconError draws the icon in the colour of errors instead of the secondary
	// colour, for destructive actions.
	IconError bool
	// Title is the headline.
	Title string
	// Content builds the body of the dialog.
	Content func()
	// Actions build the buttons at the bottom, from the left.
	Actions []func()
	// MaxWidth is the widest the dialog gets, in dp; 560 by default.
	MaxWidth float32
	// Tall makes the dialog as high as the window allows, with the content taking
	// the space between the title and the actions: for content that scrolls.
	Tall bool
	// OnClose runs once the dialog begins to close, however it is closed: by one
	// of its buttons, Escape, the key back or a press beside it. What the dialog
	// waits for then comes too late.
	OnClose func()
}

// dialogEntry is a dialog that is open.
type dialogEntry struct {
	id      string
	build   func(c Ctx, close func()) DialogSpec
	closing bool
	shown   bool
	onClose func()
}

// dismiss begins to close the dialog, unless it is closing.
func (d *dialogEntry) dismiss() {
	if d.closing {
		return
	}
	d.closing = true
	if d.onClose != nil {
		d.onClose()
	}
}

// ShowDialog opens a dialog. id identifies it: a dialog with the id that is
// already open is left as it is. build is called for every build of the view,
// with a function that closes the dialog; the application builds the dialogs
// with LayoutDialogs.
func (e *Env) ShowDialog(id string, build func(c Ctx, close func()) DialogSpec) {
	for _, d := range e.dialogs {
		if d.id == id && !d.closing {
			return
		}
	}
	e.dialogs = append(e.dialogs, &dialogEntry{id: id, build: build})
}

// HasDialog reports whether a dialog is open.
func (e *Env) HasDialog() bool {
	for _, d := range e.dialogs {
		if !d.closing {
			return true
		}
	}
	return false
}

// LayoutDialogs builds the open dialogs, above everything else. The application
// calls it once in every build of the view, after its pages.
func (e *Env) LayoutDialogs(c Ctx) {
	if e.dialogGone {
		// While a dialog is modal, the shortcuts of what is behind it register
		// nothing, and so they do in the first frame without it, whose shortcuts
		// tell a phone whether the app takes the key back (egoist/mygo#2524):
		// build one more.
		e.dialogGone = false
		c.Invalidate()
	}
	for i := 0; i < len(e.dialogs); i++ {
		if e.dialogs[i].layout(c) {
			e.dialogs = append(e.dialogs[:i], e.dialogs[i+1:]...)
			i--
			// The frame that is being built still has the dialog, which has faded
			// out: build one more, so that no frame keeps it, for the elements that
			// assistive technology reads are those of the last one.
			c.Invalidate()
			e.dialogGone = true
		}
	}
}

// layout builds a dialog; it reports that the dialog is gone.
func (d *dialogEntry) layout(c Ctx) bool {
	cs := c.Colors()
	closeDialog := func() {
		d.dismiss()
		c.Invalidate()
	}
	spec := d.build(c, closeDialog)
	d.onClose = spec.OnClose
	motion := c.Env.Theme.Motion
	reg := c.Env.Reg
	open, arrived := true, false
	dialog := ui.DialogBase(c.Context, &open, func(backdrop, panel ui.Element) {
		reg.SetModal(true)
		defer reg.SetModal(false)
		visible := d.shown && !d.closing
		fade := backdrop.AnimateTo("fade", Flag(visible), motion.DefaultEffects.Anim())
		arrived = d.closing && backdrop.Arrived("fade")
		backdrop.Background(cs.Scrim.Alpha(0.32 * fade))
		pose := ui.Pose{Scale: c.Env.scaled(0.8), Fade: 1}
		if visible {
			pose = ui.Pose{}
		}
		settlePose(c, panel, pose, motion.DefaultSpatial)

		maxWidth := spec.MaxWidth
		if maxWidth == 0 {
			maxWidth = 560
		}
		// The scrim covers the whole window, and the dialog stands in the part of it that nothing of the system covers.
		top, right, bottom, left := c.SafeArea()
		backdrop.Padding(top, right, bottom, left)
		roomWidth, roomHeight := dialogRoom(c)
		width := min(maxWidth, roomWidth-2*dialogEdge)
		node := reg.Add(Node{Role: RoleDialog, Name: spec.Title, Enabled: true, Modal: true})
		panel.MinWidth(min(width, 280)).MaxWidth(width).Padding(dialogPadding).Radius(CornerExtraLarge).
			Background(cs.SurfaceContainerHigh).MaxHeight(roomHeight - 2*dialogEdge).Gap(0).Label(spec.Title).
			Draw(func(_ *ui.Painter, r ui.Rect) { node.Rect = r })
		if spec.Tall {
			panel.Height(roomHeight - 2*dialogEdge)
		}
		Elevation(c, panel, 3)
		panel.Children(func() {
			defer reg.EnterScope("dialog")()
			// The back button of a mouse closes the dialog, as Escape does, which the dialog takes by itself. A press of back on
			// Android comes as both keys, and closes it once. The shortcut is made inside the dialog: while a dialog is modal, one of
			// the page behind it registers nothing.
			if c.Shortcut(0, ui.KeyBack) {
				closeDialog()
			}
			centred := spec.Icon != ""
			if centred {
				iconColor := cs.Secondary
				if spec.IconError {
					iconColor = cs.Error
				}
				Icon(c, spec.Icon, 24, iconColor, 0).AlignSelf(ui.Center).Margin(0, 0, 16, 0)
			}
			var title []LabelOption
			if centred {
				title = append(title, Centered())
			}
			Label(c, spec.Title, Type(HeadlineSmall), cs.OnSurface, title...).Role(ui.RoleHeading).Level(2)
			if spec.Content != nil {
				if spec.Tall {
					ui.Column(c.Context).Margin(16, 0, 0, 0).Children(spec.Content).Grow(1).Shrink(1)
				} else {
					// The content scrolls where the window has not the room for it, and the title and the actions stay where a
					// person can reach them: a window of 480 dp, the least that the application opens in, is shorter than the
					// dialogs of the mirrors and of the pairing.
					ui.Scroll(c.Context).Margin(16, 0, 0, 0).Shrink(1).Children(func() {
						ui.Column(c.Context).Children(spec.Content)
					})
				}
			}
			if len(spec.Actions) > 0 {
				row := ui.Row(c.Context).Justify(ui.End).Wrap().Gap(8).GapY(8).Margin(24, 0, 0, 0)
				if reg.CollectText {
					// Where the actions are is what the census asks of a dialog: they are in it, and in the window.
					actions := reg.Add(Node{Role: RoleActions, Name: spec.Title, Enabled: true})
					row.Draw(func(_ *ui.Painter, r ui.Rect) { actions.Rect = r })
				}
				row.Children(func() {
					for _, action := range spec.Actions {
						action()
					}
				})
			}
		})
	})
	// Escape and a press on the scrim close the dialog, after the spring has
	// taken it out.
	if !open || dialog.Dismissed() {
		d.dismiss()
		c.Invalidate()
	}
	if !d.shown {
		d.shown = true
		c.AnimationFrame()
	}
	return arrived
}
