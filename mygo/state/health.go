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

// The health of vfox and of the installed SDKs of an environment (`vfox doctor
// --json`, see docs/en/dev/ui-spec.md#overview): when it is asked, and what it
// says of one plugin. It is asked once the overview shows it, and again, if it
// was, after a task, a change of vfox or of its configuration, and when an
// interface refreshes it. A vfox that is too old is never asked.

package state

import (
	"time"

	"github.com/version-fox/vfox-plus/mygo/core/vfox"
)

// RefreshDoctor asks vfox for its report again, such as with the refresh of the
// overview. It does nothing while vfox is not ready, which one that is too old
// never is. The result closes once the report is in.
func (m *EnvModel) RefreshDoctor() <-chan struct{} {
	if m.Vfox.Availability() != VfoxReady {
		return closed()
	}
	return m.Doctor.Load()
}

// RefreshDoctorOlderThan refreshes the report that vfox gave longer ago than age,
// such as when the window gets the focus or the application resumes. It does
// nothing for a report that nothing asked for yet, which is asked for when it is
// shown, while one is being read, whose result closes, and while vfox is not
// ready.
func (m *EnvModel) RefreshDoctorOlderThan(age time.Duration) <-chan struct{} {
	switch {
	case m.Vfox.Availability() != VfoxReady:
		return closed()
	case m.Doctor.IsLoading():
		return m.Doctor.EnsureLoaded()
	}
	settled, ok := m.Doctor.Settled()
	if !ok {
		return closed()
	}
	// The clock of the wall tells how long ago it was, also across a suspension of
	// the machine, which the monotonic clock does not count.
	if elapsed := time.Now().Round(0).Sub(settled.Round(0)); elapsed >= 0 && elapsed < age {
		return closed()
	}
	return m.Doctor.Load()
}

// Findings returns what the report of vfox says about the plugin sdk, about one
// version of it when version is not empty, leaving out the ignored findings; it
// is empty until the report is in (see Doctor).
func (m *EnvModel) Findings(sdk, version string) []vfox.DoctorFinding {
	report, _ := m.Doctor.Value()
	return report.Of(sdk, version)
}

// reloadDoctor reads the report again if it was asked for, so that what changed
// shows. vfox that is not ready is not asked.
func (m *EnvModel) reloadDoctor() {
	if m.Doctor.HasValue() || m.Doctor.Error() != nil || m.Doctor.IsLoading() {
		m.RefreshDoctor()
	}
}
