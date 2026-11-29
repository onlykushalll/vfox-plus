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

package main

import (
	"github.com/version-fox/vfox-plus/shared/tooling/internal/appicon"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/build"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/builddeb"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/buildmsix"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/capture"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/coverage"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/docscheck"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/e2erun"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/fakevfox"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/fetch"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/gatewaycheck"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/gnomesession"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/golicenses"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/installpkgs"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/measure"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/measureapk"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/measurelightweight"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/memoryreport"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/msixinstall"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/phoneframe"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/phonelink"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/prepare"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/profiles"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/release"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/runtask"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/sandbox"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/screenshots"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/signmsix"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/smoketest"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/validatemsix"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/webheap"
)

func init() {
	commands["golicenses"] = golicenses.Run
	commands["build"] = build.Run
	commands["prepare"] = prepare.Run
	commands["profile"] = profiles.Run
	commands["coverage"] = coverage.Run
	commands["measure"] = measure.Run
	commands["measure-lightweight"] = measurelightweight.Run
	commands["measure-apk"] = measureapk.Run
	commands["phone-link"] = phonelink.Run
	commands["appicon"] = appicon.Run
	commands["webheap"] = webheap.Run
	commands["screenshots"] = screenshots.Run
	commands["demo-projects"] = screenshots.DemoProjects
	commands["smoke-test"] = smoketest.Run
	commands["e2e-run"] = e2erun.Run
	commands["gateway-check"] = gatewaycheck.Run
	commands["gateway-shots"] = gatewaycheck.Shots
	commands["frame-phone"] = phoneframe.Run
	commands["gnome-session"] = gnomesession.Run
	commands["capture"] = capture.Run
	commands["fake-vfox"] = fakevfox.Run
	commands["build-deb"] = builddeb.Run
	commands["build-msix"] = buildmsix.Run
	commands["rebundle"] = buildmsix.RunRebundle
	commands["sign-msix"] = signmsix.Run
	commands["validate-msix"] = validatemsix.Run
	commands["docs-check"] = docscheck.Run
	commands["sandbox"] = sandbox.Run
	commands["runtask"] = runtask.Run
	commands["fetch"] = fetch.Run
	commands["installpkgs"] = installpkgs.Run
	commands["memory-report"] = memoryreport.Run
	commands["check-version"] = release.CheckVersionRun
	commands["set-version"] = release.SetVersionRun
	commands["check-assets"] = release.CheckAssetsRun
	commands["install-check"] = msixinstall.Run
}
