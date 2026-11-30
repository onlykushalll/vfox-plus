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

// Linking an SDK that the environment has already as a version, with a name
// that vfox can take (see docs/en/dev/vfox-cli-contract.md#sdks-on-the-machine).

package state

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/version-fox/vfox-plus/mygo/core/vfox"
)

// LinkProblem is why vfox cannot take a name for a link, or should not.
type LinkProblem string

// The problems.
const (
	// LinkNameInvalid: vfox takes letters, digits, `.`, `_`, `+` and `-`, and not
	// `latest`.
	LinkNameInvalid LinkProblem = "invalid"
	// LinkNameInstalled: a version of that name is installed.
	LinkNameInstalled LinkProblem = "installed"
	// LinkNameLinked: a linked version has the name already; linking it again with
	// force points it elsewhere.
	LinkNameLinked LinkProblem = "linked"
	// LinkNameAlias: an alias has the name. vfox 1.1.0 links it all the same, and
	// the alias then no longer works.
	LinkNameAlias LinkProblem = "alias"
)

// LinkNameError says why a name cannot be linked as a version of Sdk.
type LinkNameError struct {
	Sdk, Name string
	Problem   LinkProblem
	// Target is the directory that the linked version of the name points to, for
	// LinkNameLinked, and the version that the alias names, for LinkNameAlias.
	Target string
}

// Error says what is wrong in English.
func (e *LinkNameError) Error() string {
	subject := e.Sdk + "@" + e.Name
	switch e.Problem {
	case LinkNameInstalled:
		return subject + " is installed already: uninstall it first, or choose another name."
	case LinkNameLinked:
		return subject + " is linked to " + e.Target + " already: point it elsewhere, or choose another name."
	case LinkNameAlias:
		return fmt.Sprintf("%s is an alias of %s@%s, which linking it would break: remove the alias first, or choose another name.",
			e.Name, e.Sdk, e.Target)
	}
	return fmt.Sprintf("%q cannot name a version: use letters, digits, '.', '_', '+' and '-', and not \"latest\".", e.Name)
}

// CheckLinkName returns a *LinkNameError when vfox cannot or should not link a
// directory as the version name of sdk, and nil otherwise; with force, a linked
// version of that name is pointed elsewhere. It asks vfox for the aliases of the
// plugin, and for its installed versions if they are not known, so that it
// blocks.
func (m *EnvModel) CheckLinkName(sdk, name string, force bool) error {
	if !vfox.IsValidLinkName(name) {
		return &LinkNameError{Sdk: sdk, Name: name, Problem: LinkNameInvalid}
	}
	aliases, err := m.Cli.Aliases(sdk)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(aliases, func(alias vfox.VersionAlias) bool {
		return strings.EqualFold(alias.Sdk, sdk) && alias.Alias == name
	})
	if i >= 0 {
		_, version, _ := strings.Cut(aliases[i].Target, "@")
		return &LinkNameError{Sdk: sdk, Name: name, Problem: LinkNameAlias, Target: version}
	}
	<-m.Installed.EnsureLoaded()
	installed, _ := m.InstalledSdk(sdk)
	if !slices.Contains(installed.Versions, name) {
		return nil
	}
	if target := installed.Marks[name].LinkedTo; target != "" {
		if force {
			return nil
		}
		return &LinkNameError{Sdk: sdk, Name: name, Problem: LinkNameLinked, Target: target}
	}
	return &LinkNameError{Sdk: sdk, Name: name, Problem: LinkNameInstalled}
}

// Link checks the name (see CheckLinkName) and queues `vfox link
// <sdk>@<name> <path>`, which links the SDK in path as the version name. It
// blocks while vfox is asked about the name.
func (m *EnvModel) Link(sdk, name, path string, force bool) (*VfoxTask, error) {
	if !vfox.IsValidLinkName(name) {
		return nil, &LinkNameError{Sdk: sdk, Name: name, Problem: LinkNameInvalid}
	}
	command, err := m.Cli.Link(sdk, name, path, force)
	if err != nil {
		return nil, err
	}
	if err := m.CheckLinkName(sdk, name, force); err != nil {
		return nil, err
	}
	return m.Run(command), nil
}

// LinkRequest is an install to link as a version, under the first of Names that
// vfox can take.
type LinkRequest struct {
	Names []string
	Path  string
}

// pendingLinks are what waits for a plugin to be added.
type pendingLinks struct {
	links []LinkRequest
	done  func(linked int, problems []error)
}

// AddAndLink queues adding the plugin that `vfox add` knows as plugin, and once
// vfox has added it, links each install as a version of it (see LinkFirst). done,
// if set, is then told how many it linked and why it did not link the others, on
// a goroutine of its own; when vfox cannot add the plugin, which the task says,
// nothing is linked and done is not told.
func (m *EnvModel) AddAndLink(plugin string, links []LinkRequest, done func(linked int, problems []error)) (*VfoxTask, error) {
	if len(links) == 0 {
		return nil, errors.New("there is nothing to link")
	}
	links = slices.Clone(links)
	for _, link := range links {
		if len(link.Names) == 0 || slices.ContainsFunc(link.Names, func(name string) bool { return !vfox.IsValidLinkName(name) }) {
			return nil, &LinkNameError{Sdk: plugin, Name: strings.Join(link.Names, " "), Problem: LinkNameInvalid}
		}
		if _, err := m.Cli.Link(plugin, link.Names[0], link.Path, false); err != nil {
			return nil, err
		}
	}
	command, err := m.Cli.AddPlugin(plugin, "", "")
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	if m.pending == nil {
		m.pending = map[string]pendingLinks{}
	}
	m.pending[command.Sdk] = pendingLinks{links: links, done: done}
	m.mu.Unlock()
	return m.Run(command), nil
}

// linkPending links what waited for task, which added a plugin, to end.
func (m *EnvModel) linkPending(task *VfoxTask) {
	if task.Command.Operation != vfox.OperationAddPlugin {
		return
	}
	m.mu.Lock()
	pending, ok := m.pending[task.Command.Sdk]
	delete(m.pending, task.Command.Sdk)
	m.mu.Unlock()
	if !ok || task.Status() != TaskSucceeded {
		return
	}
	go func() {
		linked := 0
		var problems []error
		taken := map[string]bool{}
		for _, link := range pending.links {
			link.Names = slices.DeleteFunc(slices.Clone(link.Names), func(name string) bool { return taken[name] })
			queued, err := m.LinkFirst(task.Command.Sdk, link)
			if err != nil {
				problems = append(problems, err)
				continue
			}
			taken[queued.Command.Version] = true
			linked++
		}
		if pending.done != nil {
			pending.done(linked, problems)
		}
	}()
}

// LinkFirst links the SDK of request as a version of sdk under the first of its
// names that vfox can take and should (see Link); where it takes none, it answers
// why it does not take the first. It blocks while vfox is asked about the names.
func (m *EnvModel) LinkFirst(sdk string, request LinkRequest) (*VfoxTask, error) {
	var first error = &LinkNameError{Sdk: sdk, Problem: LinkNameInvalid}
	for i, name := range request.Names {
		task, err := m.Link(sdk, name, request.Path, false)
		var problem *LinkNameError
		if err == nil || !errors.As(err, &problem) {
			return task, err
		}
		if i == 0 {
			first = err
		}
	}
	return nil, first
}
