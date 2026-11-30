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

package screens

// What needs the person, on the overview: the projects that miss versions, and what
// the health check of vfox finds.

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// findingsShown is how many findings of the health check the overview lists before
// it is asked for all of them.
const findingsShown = 5

// overviewAttention lists what needs the person: each project that misses versions,
// the SDKs of the system that vfox does not manage yet, and the worst findings of
// the health check, with the action of those that have one, and the way to all of
// them.
// When there is nothing, it says so, with the button that checks the health again. An
// outdated vfox has no health check, so its group is there only for the projects.
// A vfox that does not run is not asked for it on the phone's own (see
// environmentView.ready): the person has the computer check it again.
func (r *Root) overviewAttention(k kit.Ctx, view environmentView) {
	cs := k.Colors()
	projects, _ := r.service.Projects().Value()
	var items []kit.ListItemSpec
	for _, project := range projects.Projects {
		if project.Missing > 0 {
			items = append(items, r.attentionProject(k, project))
		}
	}
	// The health is asked for once the computer has said how vfox is, or could not
	// say.
	known := view.vfox != nil || r.service.Inventory().Err() != nil
	checking := !known
	if known && !view.outdated() {
		if item, ok := r.systemItem(k); ok {
			items = append(items, item)
		}
	}
	findings := 0
	switch {
	case view.ready():
		report := r.service.Doctor("", "")
		value, loaded := report.Value()
		attention := value.Attention()
		switch {
		case report.Err() != nil:
			items = append(items, r.healthFailed(k, report.Err(), r.service.RefreshDoctor))
		case !loaded:
			checking = true
		case len(attention) > 0:
			findings = len(attention)
			if findings > findingsShown && !r.allFindings {
				attention = attention[:findingsShown]
			}
			for i, finding := range attention {
				items = append(items, r.findingItem(k, i, finding))
			}
		case len(items) == 0:
			items = append(items, kit.ListItemSpec{
				ID:       "healthy",
				Leading:  func(ui.Color) { kit.Icon(k, "succeeded", 24, cs.Primary, 1) },
				Title:    i18n.Text("doctorNoProblems"),
				Trailing: func() { r.checkHealthButton(k, r.service.RefreshDoctor) },
			})
		}
	case view.vfox != nil && (view.vfox.Availability == remote.AvailabilityChecking || view.vfox.Availability == remote.AvailabilityUnknown):
		checking = true
	case known && !view.outdated():
		// vfox does not run, or the computer could not say how it is.
		err := r.service.Inventory().Err()
		if view.vfox != nil || err == nil {
			err = remote.ErrUnavailable
		}
		items = append(items, r.healthFailed(k, err, r.checkVfox))
	}
	if len(items) == 0 && !checking {
		return
	}
	ui.Column(k.Key("attention")).Gap(8).Children(func() {
		kit.GroupHeader(k, i18n.Text("attention"), nil)
		if len(items) > 0 {
			kit.ListGroup(k, items...)
		}
		if findings > findingsShown {
			r.findingsToggle(k, findings)
		}
		if checking {
			kit.Label(k, i18n.Text("loading"), kit.Type(kit.BodyMedium), cs.OnSurfaceVariant).Margin(0, 16)
		}
	})
}

// findingsToggle is the button under the findings of the overview that lists all
// of them, or the first ones only.
func (r *Root) findingsToggle(k kit.Ctx, findings int) {
	label, icon := message("findingsShowAll", "n", findings), "expandMore"
	if r.allFindings {
		label, icon = i18n.Text("findingsShowFewer"), "expandLess"
	}
	ui.Row(k.Context).Children(func() {
		kit.Button(k, kit.ButtonSpec{
			ID: "findings-all", Kind: kit.TextButton, Icon: icon, Label: label,
			OnClick: func() { r.allFindings = !r.allFindings },
		})
	})
}

// attentionTitle says how many versions a project misses.
func attentionTitle(project remote.Project) string {
	key := "attentionMissing"
	if project.Missing == 1 {
		key = "attentionMissingOne"
	}
	return strings.NewReplacer("{name}", project.Name, "{n}", strconv.Itoa(project.Missing)).Replace(i18n.Text(key))
}

// missingTools names the versions that a project asks for and misses, such as
// "nodejs 22, golang 1.27.0".
func missingTools(project remote.Project) string {
	var texts []string
	for _, tool := range project.Tools {
		if tool.Missing() {
			texts = append(texts, unbroken(tool.Sdk, tool.Required))
		}
	}
	return summary(texts, ", ")
}

// attentionProject is the item of a project that misses versions: which, and the
// button that installs those that only installing puts right. It opens the project.
func (r *Root) attentionProject(k kit.Ctx, project remote.Project) kit.ListItemSpec {
	path := project.Path
	item := kit.ListItemSpec{
		ID:       "project/" + path,
		Name:     attentionTitle(project),
		Leading:  func(ui.Color) { kit.Icon(k, "projects", 24, k.Colors().Error, 0) },
		Title:    attentionTitle(project),
		Subtitle: missingTools(project),
		OnClick:  r.openProject(path),
	}
	if count, waiting := r.installable(project); count > 0 {
		item.Trailing = func() {
			kit.Button(k, kit.ButtonSpec{
				ID:       "fill",
				Kind:     kit.TonalButton,
				Label:    i18n.Text("fillMissing"),
				Disabled: waiting == count,
				OnClick:  func() { r.installProject(path, "statusQueued") },
			})
		}
	}
	return item
}

// healthFailed is the item of a health check that failed, or that cannot be made
// since vfox does not run, with the button that checks again as check does.
func (r *Root) healthFailed(k kit.Ctx, err error, check func()) kit.ListItemSpec {
	return kit.ListItemSpec{
		ID:    "healthFailed",
		Title: i18n.Text("doctorTitle"),
		SubtitleWidget: func(ui.Color) {
			kit.Label(k, noticeText(app.KindOf(err)), kit.Type(kit.BodyMedium), k.Colors().Error, kit.Breakable())
		},
		Trailing: func() { r.checkHealthButton(k, check) },
	}
}

// checkHealthButton checks the health of vfox and of the SDKs again, as check
// does.
func (r *Root) checkHealthButton(k kit.Ctx, check func()) {
	kit.Button(k, kit.ButtonSpec{
		ID: "check", Kind: kit.TonalButton, Label: i18n.Text("doctorCheck"), OnClick: check,
	})
}

// checkVfox has the computer check again a vfox that does not run, once.
func (r *Root) checkVfox() {
	r.Do(r.service.CheckVfox, "")
}

// systemItem says how many SDKs of the system vfox does not manage yet and can
// link, where it has found any, and opens their page.
func (r *Root) systemItem(k kit.Ctx) (kit.ListItemSpec, bool) {
	system, loaded := r.service.System().Value()
	if !loaded {
		return kit.ListItemSpec{}, false
	}
	n := unmanaged(system)
	if n == 0 {
		return kit.ListItemSpec{}, false
	}
	title := message("systemOverview", "count", n)
	if n == 1 {
		title = i18n.Text("systemOverviewOne")
	}
	return kit.ListItemSpec{
		ID: "system", Title: title, Wrap: true,
		Leading: func(foreground ui.Color) { kit.Icon(k, "detect", 24, foreground, 0) },
		Trailing: func() {
			kit.Button(k, kit.ButtonSpec{ID: "systemView", Kind: kit.TonalButton, Label: i18n.Text("systemView"), OnClick: r.openSystem})
		},
		OnClick: r.openSystem,
	}, true
}

// findingItem is one finding of the health check: what it is, in a few words, its
// severity, and the action that fixes it, when it has one. A press shows its
// details.
func (r *Root) findingItem(k kit.Ctx, index int, finding remote.DoctorFinding) kit.ListItemSpec {
	env := k.Env
	leading := func(foreground ui.Color) { kit.Icon(k, "health", 24, foreground, 0) }
	if finding.Sdk != "" {
		leading = func(ui.Color) { sdkAvatar(k, finding.Sdk, 40) }
	}
	item := kit.ListItemSpec{
		ID:       index,
		Title:    findingTitle(finding),
		Subtitle: findingSeverity(finding.Severity),
		Wrap:     true,
		Leading:  leading,
		OnClick:  func() { r.showFinding(env, finding) },
	}
	if label, run := r.findingAction(env, finding); run != nil {
		item.Trailing = func() {
			kit.Button(k, kit.ButtonSpec{ID: "fix", Kind: kit.TonalButton, Label: label, OnClick: run})
		}
	}
	return item
}

// findingAction is the label of what can be done about a finding and what does it,
// which asks first where it removes something; none for a finding that nothing
// can be done about.
func (r *Root) findingAction(env *kit.Env, finding remote.DoctorFinding) (string, func()) {
	finding = finding.WithAction()
	request, ok := finding.Request()
	if !ok {
		return "", nil
	}
	run := func() { r.queueTask(request) }
	subject := findingSubject(finding)
	ask := func(icon, title, body, label string) (string, func()) {
		return label, func() { confirmDialog(env, "fix/"+subject, icon, title, body, label, true, run) }
	}
	switch finding.Action {
	case remote.ActionReinstall:
		return ask("refresh", message("findingReinstallTitle", "name", subject), i18n.Text("findingReinstallBody"), i18n.Text("versionReinstall"))
	case remote.ActionUnlink:
		return ask("link", message("findingUnlinkTitle", "name", subject), i18n.Text("findingUnlinkBody"), i18n.Text("findingUnlink"))
	case remote.ActionUnsetAlias:
		return ask("alias", message("findingUnsetAliasTitle", "name", finding.Alias), i18n.Text("findingUnsetAliasBody"),
			i18n.Text("findingUnsetAlias"))
	case remote.ActionAdopt:
		return i18n.Text("doctorAdopt"), run
	case remote.ActionInstall:
		return i18n.Text("fillMissing"), run
	}
	return i18n.Text("systemAddPlugin"), run
}

// showFinding shows what vfox says of a finding: its message, what changed since
// vfox installed or linked the version, and what vfox suggests.
func (r *Root) showFinding(env *kit.Env, finding remote.DoctorFinding) {
	env.ShowDialog("finding", func(c kit.Ctx, close func()) kit.DialogSpec {
		cs := c.Colors()
		actions := []func(){func() {
			kit.Button(c, kit.ButtonSpec{ID: "close", Kind: kit.TextButton, Label: i18n.Text("close"), OnClick: close})
		}}
		if label, run := r.findingAction(env, finding); run != nil {
			actions = append(actions, func() {
				kit.Button(c, kit.ButtonSpec{ID: "fix", Kind: kit.FilledButton, Label: label, OnClick: func() {
					close()
					run()
				}})
			})
		}
		text := finding.Message
		if text == "" {
			text = finding.ID
		}
		title := findingSubject(finding)
		if title == "" {
			title = finding.ID
		}
		return kit.DialogSpec{
			Icon: "health", Title: title,
			Content: func() {
				// The text of the dialog starts where the titles of its groups do.
				kit.Label(c, text, kit.Type(kit.BodyMedium), cs.OnSurface, kit.Breakable()).Margin(0, 16)
				if keys := slices.Sorted(maps.Keys(finding.Detail)); finding.ID == vfox.FindingDrift && len(keys) > 0 {
					kit.GroupHeader(c, i18n.Text("findingChanges"), nil)
					for _, fact := range keys {
						was, now, ok := strings.Cut(finding.Detail[fact], " -> ")
						if !ok {
							continue
						}
						kit.Label(c, message("findingChange", "fact", fact, "was", was, "now", now),
							kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Monospace(), kit.Breakable()).Key("change/"+fact).Margin(4, 16, 0, 16)
					}
				}
				if len(finding.Hints) > 0 || len(finding.Fix) > 0 {
					kit.GroupHeader(c, i18n.Text("findingHints"), nil)
					for i, hint := range finding.Hints {
						kit.Label(c, hint, kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Breakable()).Key("hint"+strconv.Itoa(i)).Margin(4, 16, 0, 16)
					}
					for i, fix := range finding.Fix {
						kit.Label(c, fix, kit.Type(kit.BodyMedium), cs.OnSurface, kit.Monospace(), kit.Breakable(), kit.Selectable()).
							Key("fix"+strconv.Itoa(i)).Margin(8, 16, 0, 16)
					}
				}
			},
			Actions: actions,
		}
	})
}

// findingTitle says in a few words what a finding is, in the language of the
// phone; the message of vfox is in its details.
func findingTitle(finding remote.DoctorFinding) string {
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
		return message(key, "name", findingSubject(finding))
	case finding.Message != "":
		return finding.Message
	}
	return finding.ID
}

// findingSeverity says how bad a finding is, as vfox ranks it.
func findingSeverity(severity string) string {
	switch severity {
	case "error":
		return i18n.Text("findingSeverityError")
	case "warn":
		return i18n.Text("findingSeverityWarning")
	case "info":
		return i18n.Text("findingSeverityNotice")
	}
	return severity
}

// findingSubject names what a finding is about: the SDK, with its version after an @.
func findingSubject(finding remote.DoctorFinding) string {
	switch {
	case finding.Sdk != "" && finding.Version != "":
		return finding.Sdk + "@" + finding.Version
	case finding.Sdk != "":
		return finding.Sdk
	}
	return finding.Version
}
