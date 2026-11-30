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

package picture_test

import (
	"fmt"
	"image"
	"testing"
	"time"

	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/picture"
)

// The text of a picture grows with the text of the system to 130 % at the most,
// the room of its lines too, so that at 200 % a picture looks as it does at 130 %.
func TestAtTwiceTheTextThePicturesLookAsAtThirtyPercentMore(t *testing.T) {
	atlas := picture.AtlasSpec{ID: "atlas", Map: officialMap(), Global: "Global",
		Bands: [3]string{"Projects", "Versions", "Plugins"}}
	for _, mode := range picture.Modes {
		activity := conveyorSpec(history())
		activity.Mode = mode
		shown := func(text float32) image.Image {
			d := drawScaled(t, 411, 1100, text, false, true, func(k kit.Ctx) {
				picture.Activity(k, activity)
				picture.Atlas(k, atlas)
			})
			d.advance(time.Second)
			return d.picture(fmt.Sprintf("%s-text-%v", mode, text))
		}
		if n := differs(shown(1.3), shown(2)); n != 0 {
			t.Errorf("%s: %d pixels differ", mode, n)
		}
	}
}
