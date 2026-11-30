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

package remote

// The shells of an environment (mygo/pair/shells.go). A computer with an older
// vfox+ has no such route and answers it with 404.

import (
	"context"
	"net/http"
	"net/url"

	"github.com/version-fox/vfox-plus/mygo/core/shells"
)

// Shells is what GET /api/shells answers: the shells of the environment,
// whether vfox is activated in each, and those that it lacks. The events of kind
// EventShells tell when it changes.
type Shells struct {
	// Vfox is the state of vfox there.
	Vfox VfoxStatus `json:"vfox"`
	// Loading reports that the computer looks for them, and Loaded that Shells
	// and Available hold what a look found.
	Loading bool `json:"loading"`
	Loaded  bool `json:"loaded"`
	// Error says why the latest look failed.
	Error  string         `json:"error,omitempty"`
	Shells []shells.Shell `json:"shells"`
	// Available are the shells that vfox works with and that the environment
	// lacks; a computer with an older vfox+ says nothing of them.
	Available []shells.Offer `json:"available"`
}

// Shells answers the shells of the environment, after the computer has started to
// look for them where it knew none (GET /api/shells). It does not wait for the
// look.
func (c *Client) Shells(ctx context.Context) (Shells, error) {
	return result[Shells](ctx, c, http.MethodGet, "/api/shells", nil, nil)
}

// RescanShells has the computer look for the shells again, and answers what it
// knows meanwhile (GET /api/shells?refresh=true).
func (c *Client) RescanShells(ctx context.Context) (Shells, error) {
	return result[Shells](ctx, c, http.MethodGet, "/api/shells", url.Values{"refresh": {"true"}}, nil)
}
