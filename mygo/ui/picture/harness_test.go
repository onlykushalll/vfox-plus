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
	"bytes"
	"image"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	mui "github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/assets"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// drawing is a picture in a window without a window.
type drawing struct {
	t      *testing.T
	env    *kit.Env
	tester *mui.Tester
}

// draw shows what build builds in a window of width by height dp, in the light
// theme or the dark.
func draw(t *testing.T, width, height int, dark, reduced bool, build func(k kit.Ctx)) *drawing {
	t.Helper()
	return drawScaled(t, width, height, 1, dark, reduced, build)
}

// drawScaled is draw with the text of the system scaled by text.
func drawScaled(t *testing.T, width, height int, text float32, dark, reduced bool, build func(k kit.Ctx)) *drawing {
	t.Helper()
	table, err := assets.Files.ReadFile("icons.json")
	if err != nil {
		t.Fatal(err)
	}
	icons, err := fs.Sub(assets.Files, "icons")
	if err != nil {
		t.Fatal(err)
	}
	if err := kit.LoadIcons(table, icons); err != nil {
		t.Fatal(err)
	}
	env := kit.NewEnv(kit.NewTheme(settings.DefaultSeedColor, dark, false, text))
	env.Reg.CollectText = true
	theme := env.Theme.UI()
	tester := mui.NewTester(func(c *mui.Context) {
		c.SetTheme(theme)
		k := env.Begin(c)
		mui.Column(c).Fill().Background(env.Theme.Colors.Surface).Children(func() { build(k) })
	}, width, height)
	tester.SetPreferences(mui.Preferences{ReduceMotion: reduced, TextScale: text})
	tester.Frame()
	return &drawing{t: t, env: env, tester: tester}
}

// advance lets time pass, frame by frame.
func (d *drawing) advance(by time.Duration) {
	for step := 100 * time.Millisecond; by > 0; by -= step {
		d.tester.Advance(min(step, by))
	}
}

// picture is what the window shows, which is kept as name.png in the directory
// that VFOX_PLUS_SNAPSHOTS names, if it is set.
func (d *drawing) picture(name string) image.Image {
	d.t.Helper()
	img := d.tester.Image()
	if dir := os.Getenv("VFOX_PLUS_SNAPSHOTS"); dir != "" {
		var encoded bytes.Buffer
		if err := png.Encode(&encoded, img); err != nil {
			d.t.Fatal(err)
		}
		if err := os.MkdirAll(dir, 0o750); err != nil { //nolint:gosec // The directory is the choice of whoever looks.
			d.t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name+".png"), encoded.Bytes(), 0o600); err != nil { //nolint:gosec // Likewise.
			d.t.Fatal(err)
		}
	}
	return img
}

// differs counts the pixels of a that b has otherwise.
func differs(a, b image.Image) int {
	count := 0
	bounds := a.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r1, g1, b1, _ := a.At(x, y).RGBA()
			r2, g2, b2, _ := b.At(x, y).RGBA()
			if r1 != r2 || g1 != g2 || b1 != b2 {
				count++
			}
		}
	}
	return count
}
