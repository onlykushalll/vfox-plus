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

// Role is what a node is, as an accessibility tree would say it.
type Role string

// The roles of the nodes.
const (
	RoleButton    Role = "button"
	RoleTab       Role = "tab"
	RoleListItem  Role = "listitem"
	RoleMenuItem  Role = "menuitem"
	RoleSwitch    Role = "switch"
	RoleTextField Role = "textfield"
	RoleText      Role = "text"
	RoleIcon      Role = "icon"
	RoleDialog    Role = "dialog"
	// RoleActions is the row of the actions of a dialog, RoleMenu the panel of a menu and RoleInput the line of text that a text field
	// holds: only a registry that collects text has them, for the census to ask where they are.
	RoleActions Role = "actions"
	RoleMenu    Role = "menu"
	RoleInput   Role = "input"
)

// Node is what a frame knows about one widget: where it is, what it is
// called and what a click on it does. Interactive widgets register one, and,
// when the registry collects text, every label and every icon does, too.
type Node struct {
	// Role says what the widget is.
	Role Role
	// Name is the accessible name: the label, or the tooltip of icon buttons.
	Name string
	// Text is the text that a label shows.
	Text string
	// Size is the size in dp of the text of a label (before the text scale of
	// the user is applied) or of an icon, Weight the weight of the text, Color
	// the colour that the label or the icon was asked for, as it is before it
	// is drawn over what is behind it, and Mono says that a label is in the
	// monospaced font. They tell the census of a screen what it cannot read
	// from the image.
	Size   float32
	Weight int
	Color  ui.Color
	Mono   bool
	// Natural is the width in dp that a text of a single line wants, which is more than its Rect when the text is cut
	// short with an ellipsis. It is 0 for a text that wraps.
	Natural float32
	// Lines is how many lines a label may have when it is limited to more than one, and Needs how many lines the text takes
	// at the width the label was drawn with: a label that needs more lines than it may have ends with an ellipsis. Both are
	// 0 for a label that has no limit or is limited to one line, which Natural tells.
	Lines, Needs int
	// Heading says that a text is the title of a group or of a card: it is copy, and the census counts it where it says that a text is
	// cut, whatever its size, where a name that a title of a row may be is not.
	Heading bool
	// Choice says that the widget is one of the alternatives of a group, a
	// segment of a button group or a filter chip, and not an action of its own.
	Choice bool
	// Position is where a list item sits in its list, and Holds the scope of the widgets in it (its title): a
	// widget is in the row if it has that scope, whatever else is drawn over the row.
	Position Position
	Holds    string
	// PadLeft and PadRight are the padding in dp at the sides of a row of a list: what the row holds is meant to be
	// inside it.
	PadLeft, PadRight float32
	// Rect is where the widget was drawn last, in dp of the window. It is empty
	// for a widget that no frame has drawn yet.
	Rect ui.Rect
	// Seen is the part of Rect that shows, inside the scroll containers around the widget: what a person can see of a text that is
	// partly scrolled away. Only texts and the lines of text fields have it. Clipped says that a scroll container cuts the text, in
	// part or wholly: its letters are drawn in part, and what is in the place of the rest is not theirs.
	Seen    ui.Rect
	Clipped bool
	// Enabled says whether the widget reacts to input.
	Enabled bool
	// Selected says whether the widget is selected or switched on.
	Selected bool
	// Modal says that the widget belongs to a dialog or a popup, which block
	// everything below them.
	Modal bool
	// Scope names what the widget is in: the title of the list item that holds it,
	// or "dialog", which finds a widget that the window has not drawn, because it
	// scrolled out of view.
	Scope string
	// Tooltip is shown when the pointer rests on the widget.
	Tooltip string
	// Initial says that a text is the initial of a name in an avatar, not copy: a name may be cut short without
	// being a budget failure.
	Initial bool
	// Excerpt says that a text is the start of data that is read in full elsewhere, which may be cut short too.
	Excerpt bool
	// Click does what a click on the widget does.
	Click func()
	// Fill puts text into a text field and, with submit, presses Enter.
	Fill func(text string, submit bool)
	// Value reads the text of a text field.
	Value func() string
}

// Registry collects the nodes of a frame.
type Registry struct {
	// CollectText makes labels and icons register, too. Only tests need them.
	CollectText bool

	nodes  []*Node
	modal  bool
	scope  string
	builds uint64
}

func (r *Registry) begin() {
	clear(r.nodes)
	r.nodes = r.nodes[:0]
	r.builds++
	r.modal = false
	r.scope = ""
}

// Builds counts the builds of the view the registry has seen.
func (r *Registry) Builds() uint64 { return r.builds }

// Add registers a node and returns it, so that the drawing of the widget can
// tell where it is.
func (r *Registry) Add(n Node) *Node {
	n.Modal = n.Modal || r.modal
	if n.Scope == "" {
		n.Scope = r.scope
	}
	node := &n
	r.nodes = append(r.nodes, node)
	return node
}

// SetModal makes the nodes added from now on modal, until it is called with
// false. Dialogs, menus and tooltips call it around their content: a tooltip is
// what the census of its screen reads, over what it covers.
func (r *Registry) SetModal(modal bool) { r.modal = modal }

// EnterScope makes the nodes added from now on belong to what is called name, until
// the function it returns is called.
func (r *Registry) EnterScope(name string) (leave func()) {
	previous := r.scope
	r.scope = name
	return func() { r.scope = previous }
}

// Nodes returns the nodes of the last build, in the order they were built:
// later nodes are on top of earlier ones.
func (r *Registry) Nodes() []*Node { return r.nodes }

// Visible reports whether the widget has been drawn.
func (n *Node) Visible() bool { return n.Rect.W > 0 && n.Rect.H > 0 }

// Inside reports whether the node lies inside the other.
func (n *Node) Inside(other *Node) bool {
	return n.Visible() && other.Visible() &&
		n.Rect.X >= other.Rect.X && n.Rect.Y >= other.Rect.Y &&
		n.Rect.X+n.Rect.W <= other.Rect.X+other.Rect.W+0.5 && n.Rect.Y+n.Rect.H <= other.Rect.Y+other.Rect.H+0.5
}
