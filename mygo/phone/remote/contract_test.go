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

package remote

// Each method of the client makes at least one successful call against the real
// server, and the answer decodes strictly into the type that the client returns.

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/version-fox/vfox-plus/mygo/internal/fakeshells"
)

func TestInventoryReportsVfoxAndEverySection(t *testing.T) {
	s := startServer(t)
	client, rec := s.paired(t)
	inventory, err := client.Inventory(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	strict := strictly[Inventory](t, rec)
	if !strict.Complete || strict.Vfox.Availability != AvailabilityReady {
		t.Fatalf("inventory = %+v, want complete with vfox ready", strict)
	}
	found := false
	for _, sdk := range inventory.Installed.Value {
		found = found || sdk.Name == "nodejs"
	}
	if !found {
		t.Errorf("nodejs is not among the installed SDKs: %+v", inventory.Installed.Value)
	}
	if len(inventory.Registry.Value) == 0 || len(inventory.Config.Value) == 0 {
		t.Errorf("registry or configuration is empty: %d plugins, %d keys",
			len(inventory.Registry.Value), len(inventory.Config.Value))
	}
}

func TestPluginCallsDecodeAsTheClientTypes(t *testing.T) {
	s := startServer(t)
	client, rec := s.paired(t)
	ctx := t.Context()

	if _, err := client.SdkInfo(ctx, "nodejs"); err != nil {
		t.Fatal(err)
	}
	if info := strictly[PluginInfo](t, rec); info.Name != "nodejs" {
		t.Errorf("SdkInfo name = %q", info.Name)
	}

	versions, err := client.Versions(ctx, "nodejs", "")
	if err != nil || len(versions) == 0 {
		t.Fatalf("Versions(nodejs) = %d versions, %v", len(versions), err)
	}
	strictly[[]AvailableVersion](t, rec)

	// The search asks Java for another distribution for this call only; the
	// answer then carries the parts and facets of the profile.
	java, err := client.Versions(ctx, "java", "tem")
	if err != nil || len(java) == 0 {
		t.Fatalf("Versions(java, tem) = %d versions, %v", len(java), err)
	}
	strictly[[]AvailableVersion](t, rec)
	if java[0].Parts == nil {
		t.Errorf("the versions of java carry no parts: %+v", java[0])
	}

	profile, err := client.Profile(ctx, "java")
	if err != nil || profile == nil {
		t.Fatalf("Profile(java) = %v, %v", profile, err)
	}
	strictly[*Profile](t, rec)
	if profile.Search == nil || len(profile.Search.Choices) == 0 {
		t.Errorf("the profile of java has no choice of what to list: %+v", profile.Search)
	}
	// The installed Java versions of the fixtures are taken apart by the profile,
	// with their distribution as the source.
	installed, ok := profile.Installed["17.0.9-tem"]
	if !ok || installed.Source == nil || installed.Source.Value != "tem" {
		t.Errorf("the installed versions of java are %+v, want 17.0.9-tem from tem", profile.Installed)
	}

	if _, err := client.Profile(ctx, "nodejs"); err != nil {
		t.Fatal(err)
	}
	strictly[*Profile](t, rec)

	// A plugin with no profile is not an error.
	if missing, err := client.Profile(ctx, "no-such-plugin"); err != nil || missing != nil {
		t.Errorf("Profile of a plugin without one = %v, %v; want nil, nil", missing, err)
	}

	aliases, err := client.Aliases(ctx, "nodejs")
	if err != nil {
		t.Fatal(err)
	}
	strictly[[]VersionAlias](t, rec)
	if len(aliases) != 1 || aliases[0].Alias != "lts" {
		t.Errorf("the aliases of nodejs = %+v, want lts", aliases)
	}
}

func TestDoctorReportsVfox(t *testing.T) {
	s := startServer(t)
	client, rec := s.paired(t)
	report, err := client.Doctor(t.Context(), "", "")
	if err != nil {
		t.Fatal(err)
	}
	strictly[DoctorReport](t, rec)
	if report.OK || len(report.Findings) != 2 || report.Findings[0].Sdk != "nodejs" || report.Findings[0].Action != ActionReinstall ||
		report.Findings[0].Detail["head"] != "a -> b" || report.Findings[1].Action != ActionUnsetAlias || report.Findings[1].Alias != "old" {
		t.Errorf("the doctor report = %+v, want two findings for nodejs", report)
	}
}

// The SDKs that vfox did not install, as the computer finds them.
func TestTheSystemSDKsAreReadAsTheComputerFindsThem(t *testing.T) {
	s := startServer(t)
	client, rec := s.paired(t)
	ctx := t.Context()
	read := func(first func(context.Context) (System, error)) System {
		t.Helper()
		system, err := first(ctx)
		deadline := time.Now().Add(5 * time.Second)
		for err == nil && system.Scanning && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
			system, err = client.System(ctx)
		}
		if err != nil || system.Scanning {
			t.Fatalf("the system SDKs: %+v, %v", system, err)
		}
		strictly[System](t, rec)
		return system
	}
	system := read(client.System)
	if system.Vfox.Availability != AvailabilityReady || len(system.Plugins) != 4 {
		t.Fatalf("the system SDKs: %+v", system)
	}
	byName := map[string]PluginDetection{}
	for _, plugin := range system.Plugins {
		byName[plugin.Plugin] = plugin
	}
	node := byName["nodejs"]
	if node.State != DetectionDone || len(node.Found) != 2 || len(node.Skipped) != 2 || node.CheckedAt == "" {
		t.Errorf("nodejs: %+v", node)
	}
	want := Skipped{Version: "20", Reason: SkippedLinked, Path: "/opt/node20", Existing: "lts", Message: "20: /opt/node20 is already linked as lts"}
	if node.Skipped[1] != want || node.Skipped[0].Reason != SkippedInstalled {
		t.Errorf("what nodejs leaves out: %+v", node.Skipped)
	}
	if byName["java"].State != DetectionUnsupported || byName["mvn2"].State != DetectionDone || byName["maven"].State != DetectionFailed ||
		byName["maven"].Error == "" || byName["maven"].Reason != "" {
		t.Errorf("the others: %+v", system.Plugins)
	}
	suggested := []Suggestion{{Plugin: "python", Commands: []Command{{Name: "python3", Path: "/usr/bin/python3"}}}}
	if !reflect.DeepEqual(system.Suggestions, suggested) {
		t.Errorf("the suggestions: %+v", system.Suggestions)
	}
	// By SDK: what the added plugins find, and the commands of those that are not.
	sdks := map[string]OutsideSDK{}
	for _, sdk := range system.Outside {
		sdks[sdk.Plugin] = sdk
	}
	python := sdks["python"]
	if python.Added || len(python.Installs) != 0 || !reflect.DeepEqual(python.Commands, suggested[0].Commands) {
		t.Errorf("python: %+v", python)
	}
	installs := map[string]OutsideInstall{}
	for _, install := range sdks["nodejs"].Installs {
		installs[install.Path] = install
	}
	plugin := []InstallSource{{ID: "vfox"}}
	linkable := OutsideInstall{Version: "18.19.0", Name: "18.19.0", Path: "/opt/node18", Sources: plugin}
	shared := OutsideInstall{Version: "system", Path: "/usr/local", Sources: plugin, Note: "the Node.js of the system", Shared: true}
	if !sdks["nodejs"].Added || !reflect.DeepEqual(installs[linkable.Path], linkable) || !reflect.DeepEqual(installs[shared.Path], shared) {
		t.Errorf("nodejs: %+v", sdks["nodejs"])
	}
	read(client.RescanSystem)
}

// A plugin of the registry is added with the SDKs of the computer to link, by the
// task that adds it; the computer refuses, with why, a plugin that it cannot add so.
func TestAPluginIsAddedWithTheSDKsToLink(t *testing.T) {
	s := startServer(t)
	client, rec := s.paired(t)
	links := []LinkedInstall{{Version: "1.23.4", Path: "/usr/local/go"}}
	task, err := client.AddAndLink(t.Context(), "golang", links)
	if err != nil {
		t.Fatal(err)
	}
	strictly[Task](t, rec)
	if task.Operation != OperationAddPlugin || task.Sdk != "golang" {
		t.Errorf("the task is %+v", task)
	}
	var refused *APIError
	_, err = client.AddAndLink(t.Context(), "no-such-plugin", links)
	if !errors.As(err, &refused) || refused.Status != http.StatusBadRequest || refused.Message == "" {
		t.Errorf("a plugin that is not in the registry: %v", err)
	}
}

// The shells of the computer, with their activation and notes, and those that it
// lacks, as the computer finds them.
func TestTheShellsAreReadAsTheComputerFindsThem(t *testing.T) {
	s := startServer(t)
	client, rec := s.paired(t)
	ctx := t.Context()
	read := func(first func(context.Context) (Shells, error)) Shells {
		t.Helper()
		found, err := first(ctx)
		deadline := time.Now().Add(5 * time.Second)
		for err == nil && (found.Loading || !found.Loaded) && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
			found, err = client.Shells(ctx)
		}
		if err != nil || !found.Loaded || found.Loading {
			t.Fatalf("the shells: %+v, %v", found, err)
		}
		strictly[Shells](t, rec)
		return found
	}
	found := read(client.Shells)
	if !reflect.DeepEqual(found.Shells, fakeshells.Of("windows")) || found.Error != "" {
		t.Errorf("the shells: %+v", found)
	}
	if len(found.Available) == 0 || !reflect.DeepEqual(found.Available, fakeshells.Available("windows")) {
		t.Errorf("the shells that the computer lacks: %+v", found.Available)
	}
	read(client.RescanShells)
}

// A finding says what runs to put it right, with the facts that it found.
func TestAFindingSaysWhatRunsToPutItRight(t *testing.T) {
	for _, c := range []struct {
		action string
		want   TaskRequest
	}{
		{ActionReinstall, TaskRequest{Operation: RequestInstall, Sdk: "x", Version: "1", Reinstall: true}},
		{ActionAdopt, TaskRequest{Operation: RequestDoctorAdopt, Sdk: "x", Version: "1"}},
		{ActionUnlink, TaskRequest{Operation: RequestUninstall, Sdk: "x", Version: "1"}},
		{ActionInstall, TaskRequest{Operation: RequestInstall, Sdk: "x", Version: "1"}},
		{ActionAddPlugin, TaskRequest{Operation: RequestAdd, Source: "x"}},
		{ActionUnsetAlias, TaskRequest{Operation: RequestAliasUnset, Sdk: "x", Alias: "lts"}},
	} {
		got, ok := DoctorFinding{Sdk: "x", Version: "1", Alias: "lts", Action: c.action}.Request()
		if !ok || got != c.want {
			t.Errorf("%s: %+v %v", c.action, got, ok)
		}
	}
	for _, action := range []string{"", ActionNone, "later"} {
		if got, ok := (DoctorFinding{Sdk: "x", Action: action}).Request(); ok {
			t.Errorf("%q runs %+v", action, got)
		}
	}
}

func TestChoicesVariablesAndConfigAreWritten(t *testing.T) {
	s := startServer(t)
	client, _ := s.paired(t)
	ctx := t.Context()

	if err := client.SetSearch(ctx, "java", "all"); err != nil {
		t.Fatalf("SetSearch: %v", err)
	}

	const mirror = "https://npmmirror.com/mirrors/node"
	if err := client.SetVariable(ctx, "nodejs", "VFOX_NODEJS_MIRROR", mirror); err != nil {
		t.Fatalf("SetVariable: %v", err)
	}
	profile, err := client.Profile(ctx, "nodejs")
	if err != nil || profile == nil {
		t.Fatalf("Profile(nodejs) = %v, %v", profile, err)
	}
	if got := variableValue(profile, "VFOX_NODEJS_MIRROR"); got != mirror {
		t.Errorf("the variable reads %q after SetVariable, want %q", got, mirror)
	}
	if err := client.SetVariable(ctx, "nodejs", "VFOX_NODEJS_MIRROR", ""); err != nil {
		t.Fatalf("SetVariable to the default: %v", err)
	}

	if err := client.PutConfig(ctx, "proxy.url", "http://proxy.example:8080"); err != nil {
		t.Fatalf("PutConfig: %v", err)
	}
	if err := client.DeleteConfig(ctx, "proxy.url"); err != nil {
		t.Fatalf("DeleteConfig: %v", err)
	}
}

func variableValue(profile *Profile, key string) string {
	for _, variable := range profile.Variables {
		if variable.Key == key {
			return variable.Value
		}
	}
	return ""
}

func TestSettingsWebAndQuit(t *testing.T) {
	s := startServer(t)
	client, rec := s.paired(t)
	ctx := t.Context()

	if _, err := client.Settings(ctx); err != nil {
		t.Fatal(err)
	}
	strictly[AppSettings](t, rec)

	// An empty map is sent too, so that a patch can clear the variables.
	english := LanguageEnglish
	noVariables := map[string]string{}
	if _, err := client.PutSettings(ctx, SettingsPatch{Language: &english, ExtraEnvironment: &noVariables}); err != nil {
		t.Fatal(err)
	}
	if updated := strictly[AppSettings](t, rec); updated.Language != LanguageEnglish {
		t.Errorf("language after the patch = %q, want %q", updated.Language, LanguageEnglish)
	}

	if _, err := client.Web(ctx); err != nil {
		t.Fatal(err)
	}
	strictly[WebState](t, rec)
	lightweight := true
	if _, err := client.PutWeb(ctx, WebPatch{Lightweight: &lightweight}); err != nil {
		t.Fatal(err)
	}
	if web := strictly[WebState](t, rec); !web.Lightweight {
		t.Errorf("lightweight after the patch = false")
	}

	code, err := client.WebPairing(ctx, "192.168.1.10")
	if err != nil {
		t.Fatal(err)
	}
	strictly[PairingCode](t, rec)
	if !strings.HasPrefix(code.URL, "https://192.168.1.10:8369/auth/connect/") || !strings.Contains(code.SVG, "<svg") {
		t.Errorf("the pairing code = %q, svg of %d bytes", code.URL, len(code.SVG))
	}

	if err := client.Quit(ctx); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for s.control.quits.Load() == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the server did not ask the application to quit")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestTasksStartListFollowAndFinish(t *testing.T) {
	s := startServer(t)
	client, rec := s.paired(t)
	ctx := t.Context()

	started, err := client.StartTask(ctx, TaskRequest{Operation: RequestInstall, Sdk: "nodejs", Version: "22.21.0"})
	if err != nil {
		t.Fatal(err)
	}
	if task := strictly[Task](t, rec); task.ID != started.ID || task.Operation != OperationInstall {
		t.Fatalf("StartTask = %+v", task)
	}

	tasks, err := client.Tasks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	strictly[[]Task](t, rec)
	listed := false
	for _, task := range tasks {
		listed = listed || task.ID == started.ID
	}
	if !listed {
		t.Errorf("task %d is not in the list", started.ID)
	}

	if _, err := client.Task(ctx, started.ID); err != nil {
		t.Fatal(err)
	}
	strictly[Task](t, rec)

	// A task that succeeded or is still running has no complete log.
	if _, err := client.TaskLog(ctx, started.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("TaskLog of a task without one = %v, want ErrNotFound", err)
	}
	if err := client.CancelTask(ctx, started.ID); err != nil {
		t.Fatal(err)
	}

	// A version that does not exist fails, and the desktop keeps its full log.
	failed, err := client.StartTask(ctx, TaskRequest{Operation: RequestInstall, Sdk: "nodejs", Version: "99.0.0"})
	if err != nil {
		t.Fatal(err)
	}
	strictly[Task](t, rec)
	waitForStatus(t, client, failed.ID, TaskFailed)
	waitForFullLog(t, client, failed.ID)
	log, err := client.TaskLog(ctx, failed.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(log, "no such version") {
		t.Errorf("the full log is %q", log)
	}
	if err := client.RetryTask(ctx, failed.ID); err != nil {
		t.Fatal(err)
	}
	if err := client.ClearFinished(ctx); err != nil {
		t.Fatal(err)
	}

	if _, err := client.AddPlugin(ctx, "https://example.test/vfox-plugin-demo.git", "demo"); err != nil {
		t.Fatal(err)
	}
	if added := strictly[Task](t, rec); added.Operation != OperationAddPlugin {
		t.Errorf("AddPlugin operation = %q, want %q", added.Operation, OperationAddPlugin)
	}

	// A plugin file goes to the same route as a form, which the server of the desktop reads as it
	// reads the one that the web interface sends. The file arrives under its own name, and not
	// under the path that it had on the phone, and the alias goes with it.
	script := "-- a plugin\nPLUGIN = {name = 'demo'}\n"
	if _, err := client.UploadPlugin(ctx, "/storage/cache/picked/1/demo.lua", strings.NewReader(script), int64(len(script)), "demo-file"); err != nil {
		t.Fatalf("UploadPlugin: %v", err)
	}
	uploaded := strictly[Task](t, rec)
	if uploaded.Operation != OperationAddPlugin {
		t.Errorf("UploadPlugin operation = %q, want %q", uploaded.Operation, OperationAddPlugin)
	}
	if !strings.Contains(uploaded.CommandLine, "/demo.lua") || strings.Contains(uploaded.CommandLine, "picked") {
		t.Errorf("the uploaded file is added as %q, want it under the name demo.lua alone", uploaded.CommandLine)
	}
}

// waitForFullLog polls until the desktop has kept the complete log of the task.
func waitForFullLog(t *testing.T, client *Client, id int) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		task, err := client.Task(t.Context(), id)
		if err != nil {
			t.Fatal(err)
		}
		if task.HasFullLog {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("task %d kept no full log", id)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
