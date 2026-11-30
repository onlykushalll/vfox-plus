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
	"log"
	"os"
	"runtime"

	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/installs"
	"github.com/version-fox/vfox-plus/mygo/core/profile"
	"github.com/version-fox/vfox-plus/mygo/internal/fakemachine"
)

// findInstalls plays the SDKs besides those of vfox of the machine of the
// application, for the scenarios and the pictures: those of the fake machine of
// its operating system (package fakemachine) where the variable
// VFOX_PLUS_E2E_MACHINE is set, and none otherwise, which is how the scenarios
// run, whatever the machine that runs them has.
func findInstalls(environment map[string]string) func(string, map[string][]profile.InstallRule) (installs.Machine, []installs.Install, error) {
	if environment["VFOX_PLUS_E2E_MACHINE"] == "" {
		return fakemachine.None
	}
	root, err := os.MkdirTemp("", "vfox-plus-machine-")
	if err == nil {
		err = fakemachine.Write(root, runtime.GOOS)
	}
	if err != nil {
		log.Fatalf("VFOX_PLUS_E2E_MACHINE: %v", err)
	}
	return fakemachine.Finder(root, runtime.GOOS, env.LocalID)
}
