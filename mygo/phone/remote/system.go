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

// The SDKs of an environment that vfox did not install (mygo/pair/system.go). A
// computer with an older vfox+ has no such route and answers it with 404.

import (
	"context"
	"net/http"
	"net/url"
)

// System is what GET /api/system answers: what is known now of the SDKs that vfox
// did not install. The events of kind EventSystem tell when it changes.
type System struct {
	// Vfox is the state of vfox there: nothing is looked for unless it is ready.
	Vfox VfoxStatus `json:"vfox"`
	// Scanning reports that the computer still looks.
	Scanning bool `json:"scanning"`
	// Error says why the added plugins are not known.
	Error string `json:"error,omitempty"`
	// Plugins are the added plugins, with what each finds.
	Plugins []PluginDetection `json:"plugins"`
	// Suggestions are the plugins that could be added.
	Suggestions []Suggestion `json:"suggestions"`
}

// Detection states, in PluginDetection.State.
const (
	DetectionPending     = "pending"
	DetectionRunning     = "running"
	DetectionDone        = "done"
	DetectionUnsupported = "unsupported"
	DetectionFailed      = "failed"
)

// ReasonBrokenOnWindows is the PluginDetection.Reason of a detection that vfox
// 1.1.0 cannot run on Windows: the person links the folder by hand.
const ReasonBrokenOnWindows = "brokenOnWindows"

// PluginDetection is what is known of the SDKs of one added plugin. While it
// looks again, Found, Skipped and Error are those of the look before.
type PluginDetection struct {
	Plugin string `json:"plugin"`
	// State is one of the Detection constants.
	State string `json:"state"`
	// Found are the SDKs that vfox can link, Skipped those that it leaves out.
	Found   []Detected `json:"found"`
	Skipped []Skipped  `json:"skipped"`
	Error   string     `json:"error,omitempty"`
	Reason  string     `json:"reason,omitempty"`
	// CheckedAt is when the plugin looked last, as RFC 3339.
	CheckedAt string `json:"checkedAt,omitempty"`
}

// Reasons of Skipped.Reason.
const (
	// SkippedInstalled: a version of that name is installed.
	SkippedInstalled = "installed"
	// SkippedLinked: the directory is linked as a version already.
	SkippedLinked = "linked"
	// SkippedAlias: an alias of that name names a version.
	SkippedAlias = "alias"
	// SkippedOther: a reason that the computer does not know.
	SkippedOther = "other"
)

// Skipped is an SDK that a plugin found and vfox leaves out.
type Skipped struct {
	Version string `json:"version"`
	// Reason is one of the Skipped constants.
	Reason string `json:"reason"`
	// Path is its directory, which is said of one that is linked already.
	Path string `json:"path,omitempty"`
	// Existing is the version that stands in its way.
	Existing string `json:"existing,omitempty"`
	// Message is what vfox says of it, in English.
	Message string `json:"message"`
}

// Suggestion is a plugin that is not added although commands of its SDK are on the
// PATH of the environment.
type Suggestion struct {
	Plugin   string    `json:"plugin"`
	Commands []Command `json:"commands"`
}

// Command is a command of the PATH.
type Command struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// System answers what is known of the SDKs that vfox did not install, after the
// computer has started to look for what is not (GET /api/system). It does not wait
// for the looks.
func (c *Client) System(ctx context.Context) (System, error) {
	return result[System](ctx, c, http.MethodGet, "/api/system", nil, nil)
}

// RescanSystem has the computer look for everything again, and answers what is
// known meanwhile (GET /api/system?refresh=true).
func (c *Client) RescanSystem(ctx context.Context) (System, error) {
	return result[System](ctx, c, http.MethodGet, "/api/system", url.Values{"refresh": {"true"}}, nil)
}
