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

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// insetsNode is the rect of the lowest node of the role called name.
func insetsNode(t *testing.T, root *Root, role kit.Role, name string) ui.Rect {
	t.Helper()
	var found ui.Rect
	for _, n := range root.env.Reg.Nodes() {
		if n.Role == role && n.Name == name && n.Rect.Y >= found.Y {
			found = n.Rect
		}
	}
	if found.W == 0 {
		t.Fatalf("no %s %q", role, name)
	}
	return found
}

// The phone draws under the bars of the system, its cutout and the keyboard:
// dialogs and snack bars keep clear of them.
func TestDialogsAndSnackBarsKeepClearOfTheSystem(t *testing.T) {
	f := availNewComputer(t)
	f.profiles["go"] = availGoProfile()
	f.versions["go"] = availGoVersions()
	f.inventory = availGoInventory()
	root := availRoot(t, f)
	const width, height = 411, 891
	tt := ui.NewTester(root.View, width, height)
	// A status bar and the navigation bar of three buttons.
	tt.SetInsets(52, 0, 48, 0)
	availWaitText(t, tt, "Toolchain")
	root.env.ShowSnackbar(kit.Snack{Text: "Saved"})
	settle(tt)
	snack, ok := tt.Find("Saved")
	if !ok {
		t.Fatalf("no snack bar in %q", tt.Texts())
	}
	if tabs := insetsNode(t, root, kit.RoleButton, "Toolchain"); snack.Y+snack.H > tabs.Y {
		t.Errorf("the snack bar %+v covers the navigation bar %+v", snack, tabs)
	}

	availOpenVersions(t, root, tt, "3 versions")
	if err := tt.Click("All distributions"); err != nil {
		t.Fatal(err)
	}
	availWaitText(t, tt, "Distribution")
	clear := func(what string, top, bottom, left float32) {
		t.Helper()
		settle(tt)
		if dialog := insetsNode(t, root, kit.RoleDialog, "Distribution"); dialog.Y < top || dialog.Y+dialog.H > bottom || dialog.X < left {
			t.Errorf("%s: the dialog %+v is not between %v and %v, right of %v", what, dialog, top, bottom, left)
		}
	}
	clear("under the bars", 52, height-48, 0)
	// The keyboard of the search.
	tt.SetInsets(52, 0, 360, 0)
	clear("above the keyboard", 52, height-360, 0)
	// A cutout at the side, as a phone held sideways has.
	tt.SetSize(height, width)
	tt.SetInsets(0, 0, 24, 52)
	clear("beside the cutout", 0, width-24, 52)
}
