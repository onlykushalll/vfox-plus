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

// The shells of an environment, whether vfox is activated in them, and those that
// it lacks (see package core/shells and docs/en/dev/ui-spec.md#overview).

package state

import (
	"errors"
	"slices"
	"time"

	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/shells"
)

// ErrNoShell reports a shell that was not found among those of the environment.
var ErrNoShell = errors.New("there is no such shell in this environment: look for the shells again")

// shellFinder is what finds the shells of the environment and activates vfox in
// them.
func (m *EnvModel) shellFinder() (shells.Finder, error) {
	if finder := m.workspace.options.Shells; finder != nil {
		return finder(m.id), nil
	}
	var machine shells.Machine
	if m.Local() {
		machine = shells.Local(m.workspace.options.Environment, m.workspace.options.Runner)
		for _, info := range m.workspace.Environments() {
			if info.Kind == env.KindWSL {
				machine.Distributions = append(machine.Distributions, info)
			}
		}
	} else {
		if _, _, err := m.Vfox.Machine(); err != nil {
			return nil, err
		}
		connection := m.Vfox.Connection()
		if connection == nil {
			return nil, &env.UnreachableError{Message: "The environment is not connected."}
		}
		machine = shells.Remote(m.Info(), connection)
	}
	if executable, ok := m.Vfox.Executable(); ok {
		machine.Vfox = executable
	}
	return machine, nil
}

// detectShells looks for the shells of the environment, and for those that it
// lacks.
func (m *EnvModel) detectShells() (shells.Detection, error) {
	finder, err := m.shellFinder()
	if err != nil {
		return shells.Detection{}, err
	}
	return finder.Detect(m.workspace.context)
}

// ActivateShell activates vfox in the shell of the environment with id, one that
// Shells found, because the person asked for it, and looks for the shells again
// after a change. It blocks while it writes.
func (m *EnvModel) ActivateShell(id string) (shells.Result, error) {
	found, _ := m.Shells.Value()
	i := slices.IndexFunc(found.Shells, func(s shells.Shell) bool { return s.ID == id })
	if i < 0 {
		return shells.Result{}, ErrNoShell
	}
	finder, err := m.shellFinder()
	if err != nil {
		return shells.Result{Shell: found.Shells[i]}, err
	}
	result, err := finder.Activate(m.workspace.context, found.Shells[i])
	// A failure may have changed a file too, such as half of a line.
	if result.Changed || err != nil {
		m.Shells.Load()
	}
	return result, err
}

// RefreshShells looks for the shells again if they were looked for, as the
// refresh of the overview does.
func (m *EnvModel) RefreshShells() <-chan struct{} {
	if _, ok := m.Shells.Settled(); !ok && !m.Shells.IsLoading() {
		return closed()
	}
	return m.Shells.Load()
}

// RefreshShellsOlderThan looks for the shells again if they were looked for
// longer than age ago, such as when the window gets the focus again: the person
// may have changed a startup file meanwhile.
func (m *EnvModel) RefreshShellsOlderThan(age time.Duration) <-chan struct{} {
	settled, ok := m.Shells.Settled()
	// The clock of the wall counts a suspension of the machine.
	if elapsed := time.Now().Round(0).Sub(settled.Round(0)); !ok || m.Shells.IsLoading() || elapsed >= 0 && elapsed < age {
		return closed()
	}
	return m.Shells.Load()
}
