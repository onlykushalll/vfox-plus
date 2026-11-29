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

import "github.com/egoist/mygo/ui"

// NodeAt is the node of the map that (x, y) of an element of w by h dp is on, as
// the map is first shown.
func NodeAt(s AtlasSpec, x, y, w, h float32) string {
	a := &atlas{spec: s, pitch: atlasPitch, text: 1}
	return a.nodeAt(x, y, ui.Rect{W: w, H: h})
}
