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

//go:build !e2e

package main

import (
	"context"
	"runtime"

	"github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
)

// discoverEnvironments looks for the places that vfox runs in besides this
// machine: the distributions of WSL and the development containers of Docker,
// without starting or changing any.
func discoverEnvironments(environment map[string]string) func(context.Context) ([]env.Environment, []error) {
	host := env.Host{Runner: core.OsProcessRunner{}, Environment: environment, OS: runtime.GOOS}
	return func(ctx context.Context) ([]env.Environment, []error) { return env.Discover(ctx, host) }
}

// sshHosts makes the environments of the SSH hosts that the user added, which the
// ssh of this machine reaches once the user connects to them.
func sshHosts(environment map[string]string, auth ...*env.SSHAuthPrompts) func(settings.SSHHost) env.Environment {
	var prompts *env.SSHAuthPrompts
	if len(auth) > 0 {
		prompts = auth[0]
	}
	host := env.Host{Runner: core.OsProcessRunner{}, Environment: environment, OS: runtime.GOOS, SSHAuth: prompts}
	return func(spec settings.SSHHost) env.Environment { return env.NewSSHHost(host, spec) }
}
