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
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// findingsShown is how many findings of the health check the overview lists.
const findingsShown = 5

// The kinds of finding that have an action on the overview: an SDK's receipt that is
// missing, which is adopted, and an SDK whose files differ from its receipt, which is
// installed again.
const (
	findingNoReceipt = "sdk.no-receipt"
	findingDrift     = "sdk.drift"
)

// overviewAttention lists what needs the person: each project that misses versions,
// and the first findings of the health check, with the action of those that have one.
// When there is nothing, it says so, with the button that checks the health again. An
// outdated vfox has no health check, so its group is there only for the projects.
func (r *Root) overviewAttention(k kit.Ctx, view environmentView) {
	cs := k.Colors()
	projects, _ := r.service.Projects().Value()
	var items []kit.ListItemSpec
	for _, project := range projects.Projects {
		if project.Missing > 0 {
			items = append(items, r.attentionProject(k, project))
		}
	}
	// The health is asked for once the computer has said whether vfox is new enough to
	// check it, or could not say.
	known := view.vfox != nil || r.service.Inventory().Err() != nil
	checking := !known
	if known && !view.outdated() {
		report := r.service.Doctor("", "")
		value, loaded := report.Value()
		switch {
		case report.Err() != nil:
			items = append(items, r.healthFailed(k, report.Err()))
		case !loaded:
			checking = true
		case len(value.Findings) > 0:
			for i, finding := range value.Findings[:min(len(value.Findings), findingsShown)] {
				items = append(items, r.findingItem(k, i, finding))
			}
		case len(items) == 0:
			items = append(items, kit.ListItemSpec{
				ID:       "healthy",
				Leading:  func(ui.Color) { kit.Icon(k, "succeeded", 24, cs.Primary, 1) },
				Title:    i18n.Text("doctorNoProblems"),
				Trailing: func() { r.checkHealthButton(k) },
			})
		}
	}
	if len(items) == 0 && !checking {
		return
	}
	ui.Column(k.Key("attention")).Gap(8).Children(func() {
		kit.GroupHeader(k, i18n.Text("attention"), nil)
		if len(items) > 0 {
			kit.ListGroup(k, items...)
		}
		if checking {
			kit.Label(k, i18n.Text("loading"), kit.Type(kit.BodyMedium), cs.OnSurfaceVariant).Margin(0, 16)
		}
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
	return strings.Join(texts, ", ")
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

// healthFailed is the item of a health check that failed, with the button that checks
// again.
func (r *Root) healthFailed(k kit.Ctx, err error) kit.ListItemSpec {
	return kit.ListItemSpec{
		ID:    "healthFailed",
		Title: i18n.Text("doctorTitle"),
		SubtitleWidget: func(ui.Color) {
			kit.Label(k, noticeText(app.KindOf(err)), kit.Type(kit.BodyMedium), k.Colors().Error, kit.Breakable())
		},
		Trailing: func() { r.checkHealthButton(k) },
	}
}

// checkHealthButton checks the health of vfox and of the SDKs again.
func (r *Root) checkHealthButton(k kit.Ctx) {
	kit.Button(k, kit.ButtonSpec{
		ID: "check", Kind: kit.TonalButton, Label: i18n.Text("doctorCheck"), OnClick: r.service.RefreshDoctor,
	})
}

// findingItem is one finding of the health check: what it is about, its severity, and
// the action that fixes it, when it has one.
func (r *Root) findingItem(k kit.Ctx, index int, finding remote.DoctorFinding) kit.ListItemSpec {
	title := finding.Message
	if title == "" {
		title = finding.ID
	}
	subtitle := finding.Severity
	if subject := findingSubject(finding); subject != "" {
		subtitle = subject + " · " + finding.Severity
	}
	item := kit.ListItemSpec{
		ID:       index,
		Title:    title,
		Subtitle: subtitle,
	}
	switch finding.ID {
	case findingNoReceipt:
		item.Trailing = func() {
			kit.Button(k, kit.ButtonSpec{
				ID:    "adopt",
				Kind:  kit.TonalButton,
				Label: i18n.Text("doctorAdopt"),
				OnClick: func() {
					r.queueTask(remote.TaskRequest{Operation: remote.RequestDoctorAdopt, Sdk: finding.Sdk, Version: finding.Version})
				},
			})
		}
	case findingDrift:
		item.Trailing = func() {
			kit.Button(k, kit.ButtonSpec{
				ID:    "reinstall",
				Kind:  kit.TonalButton,
				Label: i18n.Text("versionReinstall"),
				OnClick: func() {
					r.queueTask(remote.TaskRequest{Operation: remote.RequestInstall, Sdk: finding.Sdk, Version: finding.Version, Reinstall: true})
				},
			})
		}
	}
	return item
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
