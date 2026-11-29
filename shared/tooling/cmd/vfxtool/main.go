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

// Command vfxtool replaces the Python and shell tools of the repository
// (shared/tools/*.py, shared/tools/*.sh, mygo/tools/*, shared/e2e/run.sh,
// shared/fixtures/*, shared/packaging/linux/build-deb.sh,
// .github/scripts/*.py and .github/actions/install-linux-packages/*.sh)
// with a single Go program. Run `vfxtool <command> --help` for each one.
//
// When executed under the file name "vfox" (vfox.exe on Windows), it answers vfox commands
// like the fake vfox instead: the end-to-end tools install a copy of this binary under that
// name as the stand-in for vfox.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/version-fox/vfox-plus/shared/tooling/internal/fakevfox"
	"github.com/version-fox/vfox-plus/shared/tooling/internal/release"
)

// isFakeVfox tells whether the program was started as vfox: under that name, with the
// extension that Windows gives executables or without it.
func isFakeVfox(program string) bool {
	name := filepath.Base(program)
	if strings.EqualFold(filepath.Ext(name), ".exe") {
		name = name[:len(name)-len(filepath.Ext(name))]
	}
	return name == "vfox"
}

func main() {
	if isFakeVfox(os.Args[0]) {
		if err := fakevfox.Run(os.Args[1:]); err != nil {
			fmt.Fprintf(os.Stderr, "vfox: %v\n", err)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cmd, args := os.Args[1], os.Args[2:]
	run, ok := commands[cmd]
	if !ok {
		fmt.Fprintf(os.Stderr, "vfxtool: unknown command %q\n\n", cmd)
		usage()
		os.Exit(2)
	}
	if err := run(args); err != nil {
		// A release command has written its error as an annotation already.
		if !errors.Is(err, release.ErrReported) {
			fmt.Fprintf(os.Stderr, "vfxtool %s: %v\n", cmd, err)
		}
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `Usage: vfxtool <command> [options]

Commands:
  golicenses          collect Go module licenses (replaces shared/tools/go_licenses.py)
  build               build the mygo application (replaces mygo/tools/build.sh)
  prepare             collect the embedded assets (replaces mygo/tools/prepare.sh)
  profile             lint the plugin profiles, and index the online directory
  coverage            gate unit-test coverage (replaces mygo/tools/coverage.sh)
  measure             measure memory use (replaces shared/tools/measure.sh)
  measure-lightweight measure the memory use of the application in the lightweight mode
  measure-apk         measure the memory use of the phone app on an emulator, cold and paired (with --pair-link-file, drives the paired session)
  phone-link          pair with the end-to-end build of the desktop application and write a pairing link for the phone's emulator
  appicon             write the icons of the phone app (icon.png, icon-foreground.png) into a directory
  webheap             screenshot the web interface, with its JavaScript heap for local diagnosis (replaces shared/tooling/webheap/check.cjs)
  screenshots         capture page screenshots (replaces shared/tools/screenshots.sh)
  demo-projects       make the projects of the pictures, and the settings of the application that list them
  smoke-test          start a graphical application and check that it stays up
  e2e-run             run an end-to-end scenario (replaces shared/e2e/run.sh)
  gateway-check       check the gateway (the Docker image vfox-plus-gateway) against the application
  gateway-shots       take the pictures of the pages of the gateway for the documentation, in a headless Chrome
  frame-phone         frame the screenshot of a phone for the documentation: rounded corners and a grey border
  gnome-session       run a command inside a headless GNOME Shell session, with the AppIndicator extension
  capture             capture vfox CLI fixtures (replaces shared/fixtures/capture.sh)
  fake-vfox           replay captured vfox output (replaces shared/fixtures/fake-vfox.sh)
  build-deb           package a .deb and .tar.gz (replaces shared/packaging/linux/build-deb.sh)
  build-msix          package .msix and .msixbundle for Windows 11, unsigned unless --publisher names a certificate (see shared/packaging/windows)
  rebundle            put signed .msix packages into their .msixbundle again, after the signing
  sign-msix           self-sign the .msix and .msixbundle files and install the bundle on Windows 11 (replaces shared/packaging/windows/Sign-Msix.ps1)
  validate-msix       validate .msix and .msixbundle files without the Windows SDK (--publisher: the publisher of their certificate)
  docs-check          verify every Markdown document has a Chinese counterpart
  sandbox             host side of the Docker sandbox (replaces mygo/sandbox/sandbox.sh + shared/sandbox/sandbox-lib.sh)
  runtask             one sandbox task in a container (replaces mygo/sandbox/run-task.sh + shared/sandbox/task-lib.sh)
  fetch               fetch one apt archive (replaces .github/actions/install-linux-packages/fetch.sh)
  installpkgs         install Ubuntu packages with a prefetch (replaces .../install-linux-packages/install.sh)
  memory-report       comment the memory use on a pull request (replaces .github/scripts/memory_report.py)
  check-version       the version of a release run, checked before anything is built (see release.yml)
  set-version         write the version of a release into the files that carry it
  check-assets        check the files that a release uploads, and print them
  install-check       install the packages of a release on Windows and check the install and the removal (replaces the PowerShell steps of mygo.yml)
`)
}
