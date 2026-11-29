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

// The plugin registry, a page above the tabs that the toolchain tab opens: the
// plugins that vfox can add, with the search and the filter over them, the actions
// that add them, and the dialog that adds a plugin from its source. The registry's
// list is in plugins_list.go; the dialog is in plugins_add.go; the rules are in
// plugins_rules.go.

import (
	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// pluginsState is what the registry keeps from frame to frame: the search, the filter
// that is on and how many plugins the list shows.
type pluginsState struct {
	query  string
	filter string
	limit  int
}

// pluginsPage is the page of the plugin registry.
func (r *Root) pluginsPage(k kit.Ctx) {
	column := ui.Column(k.Context).Fill()
	st := ui.Local(column, "pluginsState", func() pluginsState {
		return pluginsState{filter: pluginFilterAll, limit: availPageSize}
	})
	column.Children(func() {
		r.pluginsBody(k, st)
	})
}

// pluginsActions returns the actions of the bar of the registry: refreshing it, and
// adding a plugin from its source.
func (r *Root) pluginsActions(k kit.Ctx) []func() {
	env := k.Env
	return []func(){
		func() {
			kit.IconButton(k, kit.IconButtonSpec{
				ID:      "refresh",
				Icon:    "refresh",
				Tooltip: i18n.Text("refresh"),
				OnClick: r.service.RefreshRegistry,
			})
		},
		func() {
			kit.Button(k, kit.ButtonSpec{
				ID:    "addFromSource",
				Kind:  kit.TonalButton,
				Label: i18n.Text("addFromSource"),
				Icon:  "add",
				OnClick: func() {
					r.pluginsOpenAdd(env)
				},
			})
		},
	}
}
