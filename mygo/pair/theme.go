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

// The colour scheme of the application, which the web interface shows too (see docs/en/dev/remote-protocol.md#theme).

package pair

import (
	"fmt"
	"net/http"

	"github.com/version-fox/vfox-plus/mygo/ui/mcu"
)

// ThemeDTO is the colour scheme of the application: the seed that it is generated from, and the colour of every role of
// the light and of the dark scheme, by the name that the style sheet gives it (surface-container-low), as #rrggbb.
type ThemeDTO struct {
	Seed  string            `json:"seed"`
	Light map[string]string `json:"light"`
	Dark  map[string]string `json:"dark"`
}

// themeOf is the scheme of seed.
func themeOf(seed uint32) ThemeDTO {
	return ThemeDTO{Seed: hexColor(seed), Light: roles(seed, false), Dark: roles(seed, true)}
}

// roles are the colours of the light or of the dark scheme of seed, by their names.
func roles(seed uint32, dark bool) map[string]string {
	colors := map[string]string{}
	for _, token := range mcu.Generate(seed, dark).Tokens() {
		colors[token.Name] = hexColor(token.ARGB)
	}
	return colors
}

// hexColor writes a colour (0xAARRGGBB) as the style sheet does, without its alpha.
func hexColor(argb uint32) string { return fmt.Sprintf("#%06x", argb&0xFFFFFF) }

// seed is the colour that the scheme of the application is made from: what the application says, and for a server that
// nothing controls, what the settings choose.
func (s *Server) seed() uint32 {
	if s.control != nil {
		return s.control.Seed()
	}
	return s.workspace.Settings.Settings().ColorSeed(0)
}

// serveTheme answers the colour scheme of the application (GET). The events say web when it changed.
func (s *Server) serveTheme(writer http.ResponseWriter, request *http.Request) {
	if !s.requireSession(writer, request) {
		return
	}
	if request.Method != http.MethodGet {
		http.Error(writer, "Method not allowed.", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(writer, themeOf(s.seed()))
}
