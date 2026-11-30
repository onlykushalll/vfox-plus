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

// PowerShell and Windows PowerShell, which say themselves where their profiles
// are: Windows may have moved the documents of the user, such as to OneDrive.

package shells

import (
	"context"
	"encoding/base64"
	"maps"
	"strings"
)

// The names of the profiles of PowerShell: that of its console, which takes the
// line of an activation, and that of every host.
const (
	powerShellProfile = "Microsoft.PowerShell_profile.ps1"
	allHostsProfile   = "profile.ps1"
)

// powerShellScript asks a PowerShell, which loads no profile, for its version,
// its folder, its profiles and its execution policy: each on a line of its own,
// with the value in base64 of UTF-8, which every code page passes on. It has no
// double quotes, which a command line of Windows would have to escape.
const powerShellScript = `function say($name, $value) { 'vfox-plus ' + $name + ' ' + [Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes([string]$value)) }; ` +
	`say version $PSVersionTable.PSVersion; say home $PSHOME; ` +
	`say profile $PROFILE.CurrentUserCurrentHost; say allHosts $PROFILE.CurrentUserAllHosts; ` +
	`say machine $PROFILE.AllUsersCurrentHost; say machineAllHosts $PROFILE.AllUsersAllHosts; ` +
	`say policy (Get-ExecutionPolicy)`

// powerShellAnswer is what a PowerShell says about itself.
type powerShellAnswer struct {
	version, home                               string
	profile, allHosts, machine, machineAllHosts string
	policy                                      string
}

// profiles are the profiles that it reads, that of the user for its console
// first.
func (a powerShellAnswer) profiles() []string {
	return []string{a.profile, a.allHosts, a.machine, a.machineAllHosts}
}

// askPowerShell asks the PowerShell at path about itself.
func (m Machine) askPowerShell(ctx context.Context, path string) (powerShellAnswer, bool) {
	output, err := m.output(ctx, powerShellTimeout, path,
		[]string{"-NoLogo", "-NoProfile", "-NonInteractive", "-Command", powerShellScript}, m.powerShellEnvironment())
	if err != nil {
		return powerShellAnswer{}, false
	}
	// Its last command may fail, such as for an execution policy that cannot be
	// told, which leaves what it said before. Its profile is a whole path unless
	// it cannot tell its folder of documents.
	answer, ok := parsePowerShell(output.Stdout)
	return answer, ok && m.absolute(answer.profile)
}

// parsePowerShell reads what powerShellScript printed. An answer without a
// profile says nothing.
func parsePowerShell(output string) (powerShellAnswer, bool) {
	said := map[string]string{}
	for line := range strings.Lines(output) {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] != "vfox-plus" {
			continue
		}
		var value []byte
		if len(fields) > 2 {
			decoded, err := base64.StdEncoding.DecodeString(fields[2])
			if err != nil {
				continue
			}
			value = decoded
		}
		said[fields[1]] = string(value)
	}
	answer := powerShellAnswer{
		version: said["version"], home: said["home"], profile: said["profile"], allHosts: said["allHosts"],
		machine: said["machine"], machineAllHosts: said["machineAllHosts"], policy: said["policy"],
	}
	return answer, answer.profile != ""
}

// powerShellEnvironment is the environment of a PowerShell that is asked: without
// what a PowerShell that started the application passes on, which would change
// the modules and the execution policy of the one asked, and without telemetry.
func (m Machine) powerShellEnvironment() map[string]string {
	environment := maps.Clone(m.Environment)
	if environment == nil {
		environment = map[string]string{}
	}
	maps.DeleteFunc(environment, func(name, _ string) bool {
		return strings.EqualFold(name, "PSModulePath") || strings.EqualFold(name, "PSExecutionPolicyPreference")
	})
	environment["POWERSHELL_TELEMETRY_OPTOUT"] = "1"
	environment["POWERSHELL_UPDATECHECK"] = "Off"
	return environment
}
