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

package state_test

import (
	"errors"
	"strings"
	"testing"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/state"
)

func TestALinkTakesANameThatNothingHas(t *testing.T) {
	runner := systemRunner().
		On("list", core.ProcessOutput{Stdout: "All installed sdk versions\n└─┬nodejs\n  ├──22.21.0 [alias: lts]\n  └──system (linked → /usr/local)\n"}).
		On("current", core.ProcessOutput{}).
		On("alias list nodejs", core.ProcessOutput{Stdout: "nodejs@lts -> nodejs@22.21.0\nnodejs@old -> nodejs@18.0.0\n"})
	m := systemModel(t, runner, state.WorkspaceOptions{}, "/home/u")
	for _, c := range []struct {
		name    string
		force   bool
		problem state.LinkProblem
		target  string
	}{
		{name: "latest", problem: state.LinkNameInvalid},
		{name: "a b", problem: state.LinkNameInvalid},
		{name: "lts", problem: state.LinkNameAlias, target: "22.21.0"},
		{name: "old", force: true, problem: state.LinkNameAlias, target: "18.0.0"},
		{name: "22.21.0", problem: state.LinkNameInstalled},
		{name: "22.21.0", force: true, problem: state.LinkNameInstalled},
		{name: "system", problem: state.LinkNameLinked, target: "/usr/local"},
		{name: "system", force: true},
		{name: "18-brew"},
	} {
		err := m.CheckLinkName("nodejs", c.name, c.force)
		var refused *state.LinkNameError
		switch {
		case c.problem == "" && err != nil:
			t.Errorf("%s: %v", c.name, err)
		case c.problem != "" && (!errors.As(err, &refused) || refused.Problem != c.problem || refused.Target != c.target):
			t.Errorf("%s: %+v, want %s %q", c.name, err, c.problem, c.target)
		case c.problem != "" && (refused.Sdk != "nodejs" || !strings.Contains(refused.Error(), c.name)):
			t.Errorf("%s: %q", c.name, refused.Error())
		}
		task, err := m.Link("nodejs", c.name, "/opt/node", c.force)
		if (c.problem == "") != (err == nil) || (err == nil) != (task != nil) {
			t.Errorf("link %s: %v %v", c.name, task, err)
		}
		if task != nil {
			waitFor(t, "the link", func() bool { return !task.Status().IsActive() })
		}
	}
	var linked []string
	for _, call := range runner.Calls("link ") {
		linked = append(linked, strings.Join(call.Arguments, " "))
	}
	if strings.Join(linked, ",") != "link --force nodejs@system /opt/node,link nodejs@18-brew /opt/node" {
		t.Errorf("%q", linked)
	}
	if _, err := m.Link("nodejs", "x", " ", false); err == nil {
		t.Error("a link without a folder")
	}
	// Where vfox cannot say the aliases, nothing is linked.
	if _, err := m.Link("ruby", "x", "/opt/ruby", false); err == nil || len(runner.Calls("link ruby")) != 0 {
		t.Errorf("%v", err)
	}
}
