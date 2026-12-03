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

//go:build integration

package installs_test

// The SDKs that other tools installed on the machine of the test, found with the
// places that the profiles of the repository name, as the application finds them:
// on the runners of Linux, macOS and Windows, which come with several (see
// .github/workflows/mygo.yml).

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/version-fox/vfox-plus/mygo/core/installs"
	"github.com/version-fox/vfox-plus/mygo/core/profile"
)

func TestTheSDKsOfThisMachine(t *testing.T) {
	wanted := strings.FieldsFunc(os.Getenv("VFOX_PLUS_TEST_SDKS"), func(r rune) bool { return r == ',' || r == ' ' })
	if len(wanted) == 0 {
		t.Skip("VFOX_PLUS_TEST_SDKS names the plugins whose SDKs the machine has, which CI names for each runner")
	}
	files, err := filepath.Glob("../../../shared/profile/plugins/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no profiles: %v", err)
	}
	documents := map[string]profile.Document{}
	for _, file := range files {
		content, err := os.ReadFile(file) //nolint:gosec // A profile of the repository.
		if err != nil {
			t.Fatal(err)
		}
		document, _, err := profile.ParseDocument(content)
		if err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		documents[strings.TrimSuffix(filepath.Base(file), ".json")] = document
	}
	environment := map[string]string{}
	for _, entry := range os.Environ() {
		if name, value, ok := strings.Cut(entry, "="); ok && name != "" {
			environment[name] = value
		}
	}
	platform := profile.CurrentPlatform()
	machine := installs.Machine{OS: platform.OS, Environment: environment}
	queries := installs.Queries(machine, profile.NewRegistry(platform, documents).Installs())
	found := installs.Results(machine, queries, installs.Local{Machine: machine}.Find(queries))
	listed, err := json.MarshalIndent(found, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d SDKs of other tools:\n%s", len(found), listed)
	// The profiles say of a few places that no version shows there, such as that
	// of the installer of Node.js on Windows.
	versionless := map[string]bool{}
	for _, query := range queries {
		if query.Rule.Version.From == profile.VersionNone {
			versionless[query.Plugin+" "+query.Rule.Source] = true
		}
	}
	for _, install := range found {
		if _, err := os.Stat(install.Path); err != nil { //nolint:gosec // A folder that was found.
			t.Errorf("%s %s: %v", install.Plugin, install.Version, err)
		}
		without := slices.ContainsFunc(install.Sources, func(source string) bool { return versionless[install.Plugin+" "+source] })
		if len(install.Sources) == 0 || install.Version == "" && !without {
			t.Errorf("incomplete: %+v", install)
		}
	}
	for _, plugin := range wanted {
		if !slices.ContainsFunc(found, func(install installs.Install) bool { return install.Plugin == plugin }) {
			t.Errorf("no SDK of %s", plugin)
		}
	}
}
