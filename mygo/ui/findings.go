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

package ui

// What `vfox doctor` finds wrong, with what the application can do about each
// finding and what the finding says, such as how a version changed since vfox
// installed it (docs/en/dev/ui-spec.md#overview).

import (
	mui "github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/state"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// findingSubject is what a finding is about: `<plugin>@<version>`, the plugin,
// or the name of the check where it is about none.
func findingSubject(finding vfox.DoctorFinding) string {
	switch {
	case finding.Sdk == "":
		return finding.ID
	case finding.Version == "":
		return finding.Sdk
	}
	return finding.Sdk + "@" + finding.Version
}

// findingTitle says in a few words what a finding is, in the language of the
// interface; the message of vfox is in its details.
func (a *App) findingTitle(finding vfox.DoctorFinding) string {
	key := map[string]string{
		vfox.FindingDrift: "findingTitleDrift", vfox.FindingNoReceipt: "findingTitleNoReceipt",
		vfox.FindingFingerprintFailed: "findingTitleFingerprint", vfox.FindingLinkDangling: "findingTitleDangling",
		vfox.FindingPayloadEmpty: "findingTitleEmpty", vfox.FindingEnvKeysFailed: "findingTitleEnvKeys",
		vfox.FindingInstallInterrupted: "findingTitleInterrupted", vfox.FindingPluginMissing: "findingTitlePluginMissing",
		vfox.FindingPluginIncompatible: "findingTitleIncompatible", vfox.FindingAliasDangling: "findingTitleAlias",
		vfox.FindingPathShadowed: "findingTitleShadowed", vfox.FindingPathUnusable: "findingTitleUnusable",
	}[finding.ID]
	switch {
	case key != "" && (finding.Sdk != "" || finding.ID == vfox.FindingPathUnusable):
		return a.T(key, "name", findingSubject(finding))
	case finding.Message != "":
		return finding.Message
	}
	return finding.ID
}

// findingSeverity says how bad a finding is, as vfox ranks it.
func (a *App) findingSeverity(severity string) string {
	switch severity {
	case "error":
		return a.T("findingSeverityError")
	case "warn":
		return a.T("findingSeverityWarning")
	case "info":
		return a.T("findingSeverityNotice")
	}
	return severity
}

// findingID tells the findings apart.
func findingID(finding vfox.DoctorFinding) string {
	return finding.ID + ":" + finding.Sdk + "@" + finding.Version + ":" + finding.Message
}

// findingItem is something that vfox finds wrong, with what puts it right. A
// press shows its details.
func (a *App) findingItem(k kit.Ctx, model *state.EnvModel, finding vfox.DoctorFinding) kit.ListItemSpec {
	leading := icon(k, "health")
	if finding.Sdk != "" {
		leading = func(mui.Color) { avatar(k, finding.Sdk, 40) }
	}
	item := kit.ListItemSpec{
		ID:    "doctor:" + findingID(finding),
		Title: a.findingTitle(finding), Subtitle: a.findingSeverity(finding.Severity), Wrap: a.pageWidth(k) < a.wrapItemWidth(),
		Leading: leading,
		OnClick: func() { a.showFinding(model, finding) },
	}
	if label, run := a.findingAction(model, finding); run != nil {
		item.Trailing = func() {
			kit.Button(k, kit.ButtonSpec{ID: "fix:" + findingID(finding), Kind: kit.TonalButton, Label: label, OnClick: run})
		}
	}
	return item
}

// findingAction is the label of what the application can do about a finding and
// what does it, which asks first where it removes something; none for a finding
// that it can do nothing about.
func (a *App) findingAction(model *state.EnvModel, finding vfox.DoctorFinding) (string, func()) {
	run := func() {
		command, err := model.Cli.FixCommand(finding)
		a.runIn(model, command, err)
	}
	ask := func(question confirmation) func() {
		question.OnConfirm = run
		return func() { a.confirm("fix", question) }
	}
	subject := findingSubject(finding)
	switch finding.Action() {
	case vfox.ActionReinstall:
		return a.T("versionReinstall"), ask(confirmation{
			Icon: "refresh", Title: a.T("findingReinstallTitle", "name", subject), Body: a.T("findingReinstallBody"),
			ConfirmLabel: a.T("versionReinstall"), Destructive: true,
		})
	case vfox.ActionAdopt:
		return a.T("doctorAdopt"), run
	case vfox.ActionUnlink:
		return a.T("findingUnlink"), ask(confirmation{
			Icon: "link", Title: a.T("findingUnlinkTitle", "name", subject), Body: a.T("findingUnlinkBody"),
			ConfirmLabel: a.T("findingUnlink"), Destructive: true,
		})
	case vfox.ActionInstall:
		return a.T("overviewInstall"), run
	case vfox.ActionAddPlugin:
		return a.T("systemAddPlugin"), run
	case vfox.ActionUnsetAlias:
		return a.T("findingUnsetAlias"), ask(confirmation{
			Icon: "alias", Title: a.T("findingUnsetAliasTitle", "name", finding.AliasName()), Body: a.T("findingUnsetAliasBody"),
			ConfirmLabel: a.T("findingUnsetAlias"), Destructive: true,
		})
	}
	return "", nil
}

// showFinding shows what vfox says of a finding: its message, what changed since
// vfox installed or linked the version, and what vfox suggests, with what the
// application can do about it.
func (a *App) showFinding(model *state.EnvModel, finding vfox.DoctorFinding) {
	a.env.ShowDialog("finding", func(k kit.Ctx, closeDialog func()) kit.DialogSpec {
		cs := k.Colors()
		actions := []func(){func() {
			kit.Button(k, kit.ButtonSpec{ID: "close", Kind: kit.TextButton, Label: a.T("actionClose"), OnClick: closeDialog})
		}}
		if label, run := a.findingAction(model, finding); run != nil {
			actions = append(actions, func() {
				kit.Button(k, kit.ButtonSpec{ID: "fix", Kind: kit.FilledButton, Label: label, OnClick: func() {
					closeDialog()
					run()
				}})
			})
		}
		title := finding.Message
		if title == "" {
			title = finding.ID
		}
		return kit.DialogSpec{
			Icon: "health", Title: findingSubject(finding), MaxWidth: 560,
			Content: func() {
				// The text of the dialog starts where the titles of its groups do.
				kit.Label(k, title, kit.Type(kit.BodyMedium), cs.OnSurface, kit.Breakable()).Margin(0, gapL)
				if changes := finding.Changes(); len(changes) > 0 {
					kit.GroupHeader(k, a.T("findingChanges"), nil)
					for i, change := range changes {
						kit.Label(k, a.T("findingChange", "fact", change.Fact, "was", change.Was, "now", change.Now),
							kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Monospace(), kit.Breakable(), kit.Selectable()).
							Key("change"+itoa(i)).Margin(gapXS, gapL, 0, gapL)
					}
				}
				if len(finding.Hints) > 0 || len(finding.Fix) > 0 {
					kit.GroupHeader(k, a.T("findingHints"), nil)
					for i, hint := range finding.Hints {
						kit.Label(k, hint, kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Breakable()).Key("hint"+itoa(i)).Margin(gapXS, gapL, 0, gapL)
					}
					for i, fix := range finding.Fix {
						a.commandCard(k, "fix"+itoa(i), fix).Margin(gapS, 0, 0, 0)
					}
				}
			},
			Actions: actions,
		}
	})
}

// findingTags is the tag of a version that vfox finds wrong, by its first
// finding: that it changed since it was installed or linked, or how bad it is.
func (a *App) findingTags(model *state.EnvModel, sdk, version string) []kit.TagSpec {
	finding, ok := versionFinding(model, sdk, version)
	if !ok {
		return nil
	}
	label := a.T("driftTag")
	if finding.ID != vfox.FindingDrift {
		label = a.findingSeverity(finding.Severity)
	}
	return []kit.TagSpec{{Label: label, Icon: "warning"}}
}

// versionFinding is the first finding of a version, which its menu shows.
func versionFinding(model *state.EnvModel, sdk, version string) (vfox.DoctorFinding, bool) {
	findings := model.Findings(sdk, version)
	if len(findings) == 0 {
		return vfox.DoctorFinding{}, false
	}
	return findings[0], true
}

// findingMenu is the entry of the menu of a version that shows its finding.
func (a *App) findingMenu(model *state.EnvModel, sdk, version string) []kit.MenuItem {
	finding, ok := versionFinding(model, sdk, version)
	if !ok {
		return nil
	}
	return []kit.MenuItem{{Label: a.T("findingDetails"), Icon: "health", OnClick: func() { a.showFinding(model, finding) }}}
}
