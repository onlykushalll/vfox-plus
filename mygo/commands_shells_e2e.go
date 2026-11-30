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
	"cmp"
	"runtime"
	"sync"

	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/shells"
	"github.com/version-fox/vfox-plus/mygo/internal/fakeshells"
)

// findShells plays the shells of every environment and those that it lacks, for
// the scenarios and the pictures, whatever the machine that runs them has: those
// of the system that the variable VFOX_PLUS_E2E_SHELLS names, as runtime.GOOS
// does, or of that of the application, in the machine of the application, and
// those of Linux in the others.
func findShells(environment map[string]string) func(string) shells.Finder {
	var mu sync.Mutex
	finders := map[string]*fakeshells.Finder{}
	return func(id string) shells.Finder {
		mu.Lock()
		defer mu.Unlock()
		if finder, ok := finders[id]; ok {
			return finder
		}
		goos := "linux"
		if id == env.LocalID {
			goos = cmp.Or(environment["VFOX_PLUS_E2E_SHELLS"], runtime.GOOS)
		}
		finder := fakeshells.On(goos)
		finders[id] = finder
		return finder
	}
}
