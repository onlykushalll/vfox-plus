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

//go:build e2e

package main

import (
	"context"
	"encoding/json"
	"log"
	"maps"
	"runtime"
	"sync"

	"github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/profile"
)

// discoverEnvironments plays the environments that the variable
// VFOX_PLUS_E2E_ENVIRONMENTS lists, for the scenarios and the pictures of the
// documentation: a JSON array of fakeEnvironment. Without it, which is how the
// scenarios run, the end-to-end build sees this machine only, whatever
// distributions and containers the machine that runs them has.
func discoverEnvironments(environment map[string]string) func(context.Context) ([]env.Environment, []error) {
	list := environment["VFOX_PLUS_E2E_ENVIRONMENTS"]
	if list == "" {
		return nil
	}
	var fakes []*fakeEnvironment
	if err := json.Unmarshal([]byte(list), &fakes); err != nil {
		log.Fatalf("VFOX_PLUS_E2E_ENVIRONMENTS: %v", err)
	}
	found := make([]env.Environment, len(fakes))
	for i, fake := range fakes {
		fake.application = environment
		found[i] = fake
	}
	return func(context.Context) ([]env.Environment, []error) { return found, nil }
}

// fakeEnvironment is an environment that runs the vfox of the end-to-end
// scenarios (VFOX_PLUS_E2E_VFOX) on the machine of the application.
type fakeEnvironment struct {
	// Kind is `wsl` or `container`, Name and Detail what discovery says about
	// it, Project the folder of the project of a container.
	Kind, Name, Detail, Project string
	// Running reports whether commands can run in it, until it is started.
	Running bool
	// Inventory is the VFOX_PLUS_FAKE_INVENTORY of its fake vfox.
	Inventory string

	application map[string]string
	mu          sync.Mutex
}

// Info implements env.Environment.
func (f *fakeEnvironment) Info() env.Info {
	f.mu.Lock()
	defer f.mu.Unlock()
	return env.Info{
		ID: f.Kind + ":" + f.Name, Kind: env.Kind(f.Kind), Name: f.Name, Detail: f.Detail, Project: f.Project,
		Running: f.Running,
	}
}

// Connect implements env.Environment.
func (f *fakeEnvironment) Connect(context.Context) (*env.Connection, error) {
	if !f.Info().Running {
		return nil, env.ErrNotRunning
	}
	environment := maps.Clone(f.application)
	environment["VFOX_PLUS_FAKE_INVENTORY"] = f.Inventory
	return &env.Connection{
		Platform: profile.Platform{OS: "linux", Arch: runtime.GOARCH}, Runner: core.OsProcessRunner{}, Files: core.LocalFiles{},
		Environment: environment, Executable: f.application["VFOX_PLUS_E2E_VFOX"], Directory: environment["HOME"],
	}, nil
}

// Start implements env.Environment.
func (f *fakeEnvironment) Start(context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Running = true
	return nil
}
