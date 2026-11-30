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

// What links the installs besides those of vfox, for the page of the SDKs of the
// system and for the page of an SDK: a link for each of an added plugin, one task
// that adds a plugin that is not added and links its installs, the question before
// the selected installs are linked, and the dialog that links by hand where the
// computer refuses a link.

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// sourcePlugin is the source of an install that only its plugin found
// (remote.InstallSource), which vfox+ names "system" in the version names that it
// proposes.
const sourcePlugin = "vfox"

// systemPick is an install besides those of vfox that is to be linked, of a plugin
// that is added or not.
type systemPick struct {
	plugin  string
	added   bool
	install remote.OutsideInstall
}

// key tells the install apart from the others.
func (p systemPick) key() systemKey { return systemKey{plugin: p.plugin, path: p.install.Path} }

// linkRefusal is a link of an environment that the computer refused, with why, which
// the person is asked to make by hand.
type linkRefusal struct {
	environment string
	pick        systemPick
	reason      string
}

// linkPicks has the computer link the installs of picks, in the background: those of
// added plugins with a link each, and those of each plugin that is not added with one
// task that adds the plugin and then links them. A link that the computer refuses
// opens the dialog that links by hand, with the reason. Once the links are queued, it
// says done, a key of the i18n catalogs, unless done is ""; it always says which
// plugins it adds.
func (r *Root) linkPicks(picks []systemPick, done string) {
	environment := r.service.Selected()
	var links []systemPick
	var adding []string
	adds := map[string][]remote.LinkedInstall{}
	for _, pick := range picks {
		switch {
		case pick.added && pick.install.Name == "":
			// The computer found no name that is free: the person chooses one.
			r.refuse(linkRefusal{environment: environment, pick: pick})
		case pick.added:
			links = append(links, pick)
		default:
			if !slices.Contains(adding, pick.plugin) {
				adding = append(adding, pick.plugin)
			}
			adds[pick.plugin] = append(adds[pick.plugin], remote.LinkedInstall{
				Version: cmp.Or(pick.install.Name, pick.install.Version, "system"), Path: pick.install.Path,
			})
		}
	}
	if len(links) == 0 && len(adding) == 0 {
		return
	}
	r.Do(func(ctx context.Context) error {
		queued := 0
		for _, pick := range links {
			_, err := r.service.StartTask(ctx, remote.TaskRequest{
				Operation: remote.RequestLink, Sdk: pick.plugin, Version: pick.install.Name, Path: pick.install.Path,
			})
			if reason, refused := refusalOf(err); refused {
				r.refuse(linkRefusal{environment: environment, pick: pick, reason: reason})
				continue
			}
			if err != nil {
				return err
			}
			queued++
		}
		var added, refusals []string
		for _, plugin := range adding {
			_, err := r.service.AddAndLink(ctx, plugin, adds[plugin])
			if reason, refused := refusalOf(err); refused {
				refusals = append(refusals, reason)
				continue
			}
			if err != nil {
				return err
			}
			added = append(added, plugin)
		}
		// One snack bar says it all: another would take its place.
		var said string
		switch {
		case len(added) > 0:
			said = message("systemAdding", "name", strings.Join(added, ", "))
		case queued > 0 && done != "":
			said = i18n.Text(done)
		}
		if said = sdkJoin(" · ", append([]string{said}, refusals...)...); said != "" {
			r.say(said)
		}
		return nil
	}, "")
}

// refusalOf says why the computer refused a request, which it answers with 400, and
// false for any other error, or for none.
func refusalOf(err error) (string, bool) {
	var api *remote.APIError
	if errors.As(err, &api) && api.Status == http.StatusBadRequest {
		return sdkErrorText(err), true
	}
	return "", false
}

// handName is the version name that the dialog that links by hand proposes for an
// install that the computer would not link under its own: that name with the first of
// what installed it, "system" for what only its plugin found.
func handName(install remote.OutsideInstall) string {
	source := "system"
	if len(install.Sources) > 0 && install.Sources[0].ID != "" && install.Sources[0].ID != sourcePlugin {
		source = install.Sources[0].ID
	}
	if name := cmp.Or(install.Name, install.Version); name != "" {
		return name + "-" + source
	}
	return source
}

// askRefused opens the dialog that links by hand for the oldest link that the
// computer refused, once no dialog is open, so that the person is asked about one at
// a time. A refusal of another environment than the one shown, which the dialog would
// link in, is only said. It runs on the main thread.
func (r *Root) askRefused(env *kit.Env) {
	if env.HasDialog() {
		return
	}
	r.mu.Lock()
	var refusal linkRefusal
	waiting := len(r.refused) > 0
	if waiting {
		refusal, r.refused = r.refused[0], r.refused[1:]
	}
	r.mu.Unlock()
	if !waiting {
		return
	}
	if refusal.environment != r.service.Selected() {
		if refusal.reason != "" {
			env.ShowSnackbar(kit.Snack{Text: refusal.reason})
		}
		return
	}
	pick := refusal.pick
	r.availOpenLinkForm(env, "availLink/"+pick.plugin+"/"+pick.install.Path, pick.plugin, &availLinkForm{
		version: handName(pick.install), folder: pick.install.Path, problem: refusal.reason,
	})
}

// refuse keeps a link that the computer refused, which askRefused asks about.
func (r *Root) refuse(refusal linkRefusal) {
	r.mu.Lock()
	r.refused = append(r.refused, refusal)
	r.mu.Unlock()
	r.invalidate()
}

// say shows text, which is in the words of the application, as a snack bar at the
// next frame.
func (r *Root) say(text string) {
	r.mu.Lock()
	r.said = append(r.said, text)
	r.mu.Unlock()
	r.invalidate()
}

// confirmLinkSelected asks whether the installs selected are to be linked, listing
// each with its folder, and the plugins that are added first, and then links them;
// agreed runs once the person agreed.
func (r *Root) confirmLinkSelected(env *kit.Env, picks []systemPick, agreed func()) {
	title := message("systemLinkTitle", "count", len(picks))
	if len(picks) == 1 {
		title = i18n.Text("systemLinkTitleOne")
	}
	var adding []string
	lines := make([]string, len(picks))
	for i, pick := range picks {
		lines[i] = pick.plugin + "@" + cmp.Or(pick.install.Name, pick.install.Version, "system") + " ← " + pick.install.Path
		if !pick.added && !slices.Contains(adding, pick.plugin) {
			adding = append(adding, pick.plugin)
		}
	}
	env.ShowDialog("systemLinkSelected", func(c kit.Ctx, close func()) kit.DialogSpec {
		cs := c.Colors()
		return kit.DialogSpec{
			Icon: "link", Title: title,
			Content: func() {
				ui.Column(c.Context).Gap(12).Children(func() {
					kit.Label(c, i18n.Text("systemLinkBody"), kit.Type(kit.BodyMedium), cs.OnSurfaceVariant, kit.Breakable())
					if len(adding) > 0 {
						kit.Label(c, message("systemAddsPlugins", "names", strings.Join(adding, ", ")),
							kit.Type(kit.BodyMedium), cs.OnSurface, kit.Breakable())
					}
					for i, line := range lines {
						kit.Label(c, line, kit.Type(kit.BodyMedium), cs.OnSurface, kit.Monospace(), kit.Breakable()).
							Key("line" + strconv.Itoa(i))
					}
				})
			},
			Actions: []func(){
				func() {
					kit.Button(c, kit.ButtonSpec{ID: "cancel", Kind: kit.TextButton, Label: i18n.Text("cancel"), OnClick: close})
				},
				func() {
					kit.Button(c, kit.ButtonSpec{ID: "confirm", Kind: kit.FilledButton, Label: i18n.Text("link"), OnClick: func() {
						close()
						agreed()
						r.linkPicks(picks, "statusQueued")
					}})
				},
			},
		}
	})
}
