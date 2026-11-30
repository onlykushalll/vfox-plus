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

package testsupport_test

// The machine of every official plugin is the one that the pictures show, and what its files say must hold
// together as what vfox says of one machine does.

import (
	"slices"
	"strings"
	"testing"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
)

// officialMachine is what `vfox list` says is installed on the machine, by plugin.
func officialMachine(t *testing.T) map[string]vfox.SdkVersions {
	t.Helper()
	machine := map[string]vfox.SdkVersions{}
	for _, sdk := range vfox.ParseInstalledTree(testsupport.FixtureOutput("list-official", 0).Stdout) {
		machine[sdk.Name] = sdk
	}
	return machine
}

func TestTheOfficialMachineHasEveryPluginInSeveralVersions(t *testing.T) {
	machine := officialMachine(t)
	if len(machine) != len(testsupport.OfficialPlugins) || len(machine) != 20 {
		t.Errorf("the machine has %d plugins, want the 20 of OfficialPlugins", len(machine))
	}
	for _, plugin := range testsupport.OfficialPlugins {
		if versions := machine[plugin].Versions; len(versions) < 2 {
			t.Errorf("%s has the versions %q, want several", plugin, versions)
		}
	}
	for _, current := range vfox.ParseCurrent(testsupport.FixtureOutput("current-official", 0).Stdout) {
		if current.HasVersion && !slices.Contains(machine[current.Name].Versions, current.Version) {
			t.Errorf("%s@%s is in use and not installed", current.Name, current.Version)
		}
	}
}

// A version that is installed is one that the search of its plugin lists, but for a version that is linked, and for
// the prebuilt builds of Elixir, which `vfox search elixir hex` lists and the search without an argument does not.
func TestTheSearchesOfTheOfficialMachineListWhatIsInstalled(t *testing.T) {
	runner := testsupport.OfficialRunner()
	machine := officialMachine(t)
	for _, plugin := range testsupport.OfficialPlugins {
		searches := []string{"search " + plugin}
		if plugin == "java" {
			searches = append(searches, "search java tem", "search java all")
		}
		var listed []string
		for _, search := range searches {
			output, err := runner.Run("vfox", strings.Fields(search), core.ProcessOptions{})
			if err != nil || output.ExitCode != 0 {
				t.Fatalf("%s: exit %d, %v", search, output.ExitCode, err)
			}
			for _, version := range vfox.ParseSearch(output.Stdout) {
				listed = append(listed, version.Version)
			}
		}
		if len(listed) < 4 {
			t.Errorf("%s lists %q only", plugin, listed)
		}
		for _, version := range machine[plugin].Versions {
			linked := machine[plugin].Marks[version].LinkedTo != ""
			prebuilt := plugin == "elixir" && strings.Contains(version, "-otp-")
			if !linked && !prebuilt && !slices.Contains(listed, version) {
				t.Errorf("%s@%s is installed and its search does not list it", plugin, version)
			}
		}
		info, err := runner.Run("vfox", []string{"info", plugin, "--format", vfox.PluginInfoTemplate}, core.ProcessOptions{})
		if err != nil || info.ExitCode != 0 {
			t.Fatalf("info %s: exit %d, %v", plugin, info.ExitCode, err)
		}
		if said, ok := vfox.ParsePluginInfo(info.Stdout); !ok || said.Name != plugin || said.Description == "" {
			t.Errorf("info %s says %+v", plugin, said)
		}
	}
}

// What a plugin finds is not installed yet, and what it leaves out as installed or linked is there.
func TestTheDetectionsOfTheOfficialMachineAgreeWithWhatIsInstalled(t *testing.T) {
	runner := testsupport.OfficialRunner()
	machine := officialMachine(t)
	found := 0
	for _, plugin := range testsupport.OfficialPlugins {
		output, err := runner.Run("vfox", []string{"link", "--detect", plugin}, core.ProcessOptions{})
		if err != nil {
			t.Fatal(err)
		}
		detection := vfox.ParseDetection(plugin, output.Stdout)
		found += len(detection.Found)
		for _, install := range detection.Found {
			if slices.Contains(machine[plugin].Versions, install.Version) {
				t.Errorf("%s@%s is found to be linked, and it is installed", plugin, install.Version)
			}
		}
		for _, skipped := range detection.Skipped {
			marks := machine[plugin].Marks[skipped.Existing]
			switch skipped.Reason {
			case vfox.SkipInstalled:
				if !slices.Contains(machine[plugin].Versions, skipped.Existing) {
					t.Errorf("%s leaves out %q as installed, and it is not", plugin, skipped.Message)
				}
			case vfox.SkipLinked:
				if marks.LinkedTo != skipped.Path {
					t.Errorf("%s leaves out %q as linked, and %s is linked to %q", plugin, skipped.Message, skipped.Existing, marks.LinkedTo)
				}
			}
		}
	}
	if found == 0 {
		t.Error("no plugin finds anything")
	}
}

// An alias stands for a version that is installed, or `vfox doctor` says that it does not, and the marks of the list
// and what `vfox alias list` prints agree.
func TestTheAliasesOfTheOfficialMachineAgreeWithTheListAndTheDoctor(t *testing.T) {
	runner := testsupport.OfficialRunner()
	machine := officialMachine(t)
	report, ok := vfox.ParseDoctorReport(testsupport.FixtureOutput("doctor-json-official-not-activated", 1).Stdout)
	if !ok {
		t.Fatal("the report of the doctor does not parse")
	}
	dangling := map[string]bool{}
	for _, finding := range report.Findings {
		if finding.ID == "alias.dangling" {
			dangling[finding.Sdk+"@"+finding.Version] = true
		}
	}
	all, err := runner.Run("vfox", []string{"alias", "list"}, core.ProcessOptions{})
	if err != nil {
		t.Fatal(err)
	}
	aliases := vfox.ParseAliasList(all.Stdout)
	marked := 0
	for plugin, sdk := range machine {
		of, err := runner.Run("vfox", []string{"alias", "list", plugin}, core.ProcessOptions{})
		if err != nil {
			t.Fatal(err)
		}
		own := vfox.ParseAliasList(of.Stdout)
		for _, alias := range own {
			if alias.Sdk != plugin {
				t.Errorf("alias list %s lists %+v", plugin, alias)
			}
		}
		for version, marks := range sdk.Marks {
			for _, alias := range marks.Aliases {
				marked++
				if !slices.ContainsFunc(own, func(a vfox.VersionAlias) bool { return a.Alias == alias && a.Target == plugin+"@"+version }) {
					t.Errorf("the list marks %s@%s as %s, and alias list does not say so", plugin, version, alias)
				}
			}
		}
	}
	installed := 0
	for _, alias := range aliases {
		sdk, version, _ := strings.Cut(alias.Target, "@")
		switch there := slices.Contains(machine[sdk].Versions, version); {
		case there:
			installed++
		case !dangling[alias.Target]:
			t.Errorf("the alias %s of %s names %s, which is not installed, and the doctor says nothing", alias.Alias, alias.Sdk, alias.Target)
		}
	}
	if installed != marked || len(dangling) != len(aliases)-installed {
		t.Errorf("%d aliases of installed versions and %d marks; %d findings of dangling aliases among %d aliases", installed, marked, len(dangling), len(aliases))
	}
}

// The findings of the doctor are about versions that are installed, but for the findings of what is not there.
func TestTheFindingsOfTheOfficialMachineAreAboutWhatItHas(t *testing.T) {
	machine := officialMachine(t)
	report, ok := vfox.ParseDoctorReport(testsupport.FixtureOutput("doctor-json-official", 1).Stdout)
	if !ok || len(report.Findings) == 0 {
		t.Fatal("the report of the doctor does not parse, or finds nothing")
	}
	for _, finding := range report.Findings {
		switch finding.ID {
		case "path.not-activated", "alias.dangling", "sdk.plugin-missing":
			continue
		}
		if !slices.Contains(machine[finding.Sdk].Versions, finding.Version) {
			t.Errorf("%s is about %s@%s, which is not installed", finding.ID, finding.Sdk, finding.Version)
		}
	}
}
