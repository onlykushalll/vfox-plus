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

// What the findings of `vfox doctor` allow, so that every interface offers the
// same (see docs/en/dev/vfox-cli-contract.md#health-aliases-and-linked-versions).

package vfox

import (
	"cmp"
	"errors"
	"maps"
	"slices"
	"strings"
)

// The IDs of the findings of `vfox doctor` that the application knows. They are
// stable: `diagnostics.ignore` refers to them.
const (
	// FindingDrift: an SDK changed since vfox installed or linked it, such as
	// after `flutter upgrade`.
	FindingDrift = "sdk.drift"
	// FindingNoReceipt: a version from before vfox recorded what it installed.
	FindingNoReceipt = "sdk.no-receipt"
	// FindingFingerprintFailed: a version could not be compared with the record.
	FindingFingerprintFailed = "sdk.fingerprint-failed"
	// FindingLinkDangling: the directory that a linked version points to is gone.
	FindingLinkDangling = "sdk.link-dangling"
	// FindingPayloadEmpty: a version has no commands.
	FindingPayloadEmpty = "sdk.payload-empty"
	// FindingEnvKeysFailed: the plugin could not say what a version needs.
	FindingEnvKeysFailed = "sdk.envkeys-failed"
	// FindingInstallInterrupted: an installation did not finish.
	FindingInstallInterrupted = "sdk.install-interrupted"
	// FindingPluginMissing: installed versions whose plugin is not added.
	FindingPluginMissing = "sdk.plugin-missing"
	// FindingPluginIncompatible: a plugin needs a newer vfox.
	FindingPluginIncompatible = "plugin.incompatible"
	// FindingAliasDangling: an alias names a version that is not installed.
	FindingAliasDangling = "alias.dangling"
	// FindingPathShadowed: another program on the PATH runs instead.
	FindingPathShadowed = "path.shadowed"
	// FindingPathUnusable: a folder of vfox cannot be used (a vfox after 1.1.0).
	FindingPathUnusable = "path.unusable"
)

// FindingAction is what the application can do about a finding.
type FindingAction string

// The actions. The task that carries one out is the one that Client.FixCommand
// builds.
const (
	// ActionNone: nothing; the hints of the finding say what the person can do.
	ActionNone FindingAction = "none"
	// ActionReinstall installs the version again (`vfox install --reinstall`).
	// vfox removes the old copy first, so that a download that fails leaves no
	// version: say so before it is done.
	ActionReinstall FindingAction = "reinstall"
	// ActionAdopt records the version as it is now (`vfox doctor --adopt`).
	ActionAdopt FindingAction = "adopt"
	// ActionUnlink removes a version that links to a directory that is gone
	// (`vfox uninstall`).
	ActionUnlink FindingAction = "unlink"
	// ActionInstall installs a version whose installation did not finish.
	ActionInstall FindingAction = "install"
	// ActionAddPlugin adds the plugin that installed versions miss.
	ActionAddPlugin FindingAction = "addPlugin"
	// ActionUnsetAlias removes an alias that names a version that is gone; the
	// alias is that of AliasName.
	ActionUnsetAlias FindingAction = "unsetAlias"
)

// The commands that `vfox doctor` suggests as the fix of a finding, which tell
// apart what the application can do from what it cannot.
const (
	fixReinstall  = "vfox install --reinstall "
	fixUnsetAlias = "vfox alias unset "
)

// Action says what the application can do about the finding: nothing for one
// that it does not know, for one that only the person can repair, and for one
// that vfox says nothing would repair, such as a linked SDK that changed, which
// vfox does not own and does not replace.
func (f DoctorFinding) Action() FindingAction {
	if f.Sdk == "" {
		return ActionNone
	}
	versioned := f.Version != ""
	switch f.ID {
	case FindingDrift, FindingPayloadEmpty:
		if versioned && f.fixStartsWith(fixReinstall) {
			return ActionReinstall
		}
	case FindingNoReceipt:
		if versioned {
			return ActionAdopt
		}
	case FindingLinkDangling:
		if versioned {
			return ActionUnlink
		}
	case FindingInstallInterrupted:
		if versioned {
			return ActionInstall
		}
	case FindingPluginMissing:
		return ActionAddPlugin
	case FindingAliasDangling:
		if f.AliasName() != "" {
			return ActionUnsetAlias
		}
	}
	return ActionNone
}

func (f DoctorFinding) fixStartsWith(prefix string) bool {
	return slices.ContainsFunc(f.Fix, func(fix string) bool { return strings.HasPrefix(fix, prefix) })
}

// AliasName is the alias that an alias.dangling finding is about, empty for the
// other findings and where vfox does not say it: its fix is `vfox alias unset
// <sdk> <alias>`.
func (f DoctorFinding) AliasName() string {
	if f.ID != FindingAliasDangling {
		return ""
	}
	for _, fix := range f.Fix {
		words, ok := strings.CutPrefix(fix, fixUnsetAlias)
		if !ok {
			continue
		}
		if fields := strings.Fields(words); len(fields) == 2 {
			return fields[1]
		}
	}
	return ""
}

// FactChange is a fact about an SDK that is no longer what vfox recorded, such as
// the commit of a Flutter checkout.
type FactChange struct {
	// Fact names it, such as `head`.
	Fact string `json:"fact"`
	// Was is what vfox recorded and Now what the plugin says of the SDK now, empty
	// where it cannot be read.
	Was string `json:"was"`
	Now string `json:"now"`
}

// Changes are the facts of a sdk.drift finding, by name; other findings have
// none.
func (f DoctorFinding) Changes() []FactChange {
	if f.ID != FindingDrift {
		return nil
	}
	var changes []FactChange
	for _, fact := range slices.Sorted(maps.Keys(f.Detail)) {
		was, now, ok := strings.Cut(f.Detail[fact], " -> ")
		if !ok {
			continue
		}
		changes = append(changes, FactChange{Fact: fact, Was: was, Now: now})
	}
	return changes
}

// ErrNoFix reports that the application can do nothing about a finding.
var ErrNoFix = errors.New("there is nothing to run for this finding")

// FixCommand is the command that does the action of a finding (see
// DoctorFinding.Action), and ErrNoFix for one without an action.
func (c *Client) FixCommand(finding DoctorFinding) (VfoxCommand, error) {
	switch finding.Action() {
	case ActionReinstall:
		return c.InstallWithOptions(finding.Sdk, finding.Version, InstallOptions{Reinstall: true})
	case ActionAdopt:
		return c.DoctorAdopt(finding.Sdk, finding.Version)
	case ActionUnlink:
		return c.Uninstall(finding.Sdk, finding.Version)
	case ActionInstall:
		return c.Install(finding.Sdk, finding.Version)
	case ActionAddPlugin:
		return c.AddPlugin(finding.Sdk, "", "")
	case ActionUnsetAlias:
		return c.AliasUnset(finding.Sdk, finding.AliasName())
	}
	return VfoxCommand{}, ErrNoFix
}

// SeverityRank ranks a severity of vfox, the worst first: an error, a warning, a
// notice, and then any other.
func SeverityRank(severity string) int {
	switch severity {
	case "error":
		return 0
	case "warn":
		return 1
	case "info":
		return 2
	}
	return 3
}

// Attention returns the findings that ask for attention: those that are not
// ignored, the worst first, and those of one severity in the order of vfox, which
// is by plugin and version (so that with many plugins an error of the last one
// comes before the warnings of the first).
func (r DoctorReport) Attention() []DoctorFinding {
	found := slices.DeleteFunc(slices.Clone(r.Findings), func(f DoctorFinding) bool { return f.Ignored })
	slices.SortStableFunc(found, func(x, y DoctorFinding) int { return cmp.Compare(SeverityRank(x.Severity), SeverityRank(y.Severity)) })
	return found
}

// Of returns the findings about the plugin sdk, those about version of it when
// version is not empty, leaving out the ignored ones. vfox writes the names of
// plugins in lower case, so that sdk matches whatever its case.
func (r DoctorReport) Of(sdk, version string) []DoctorFinding {
	var found []DoctorFinding
	for _, finding := range r.Findings {
		if !finding.Ignored && strings.EqualFold(finding.Sdk, sdk) && (version == "" || finding.Version == version) {
			found = append(found, finding)
		}
	}
	return found
}

// Drifted returns, by version, the sdk.drift finding of every version of the
// plugin sdk that changed since vfox installed or linked it, leaving out the
// ignored ones.
func (r DoctorReport) Drifted(sdk string) map[string]DoctorFinding {
	var drifted map[string]DoctorFinding
	for _, finding := range r.Of(sdk, "") {
		if finding.ID != FindingDrift || finding.Version == "" {
			continue
		}
		if drifted == nil {
			drifted = map[string]DoctorFinding{}
		}
		drifted[finding.Version] = finding
	}
	return drifted
}
