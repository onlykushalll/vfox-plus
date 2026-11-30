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

package shells

import (
	"testing"
	"time"
)

// DetectScript is the script that looks into another machine.
const DetectScript = detectScript

// ShortenPowerShellTimeout gives PowerShell d to answer in a test.
func ShortenPowerShellTimeout(t *testing.T, d time.Duration) {
	t.Helper()
	before := powerShellTimeout
	powerShellTimeout = d
	t.Cleanup(func() { powerShellTimeout = before })
}

// ShortenScriptTimeout gives the script of another machine d in a test.
func ShortenScriptTimeout(t *testing.T, d time.Duration) {
	t.Helper()
	before := scriptTimeout
	scriptTimeout = d
	t.Cleanup(func() { scriptTimeout = before })
}
