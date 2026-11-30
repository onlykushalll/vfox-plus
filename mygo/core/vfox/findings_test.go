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

package vfox_test

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
)

// The findings that vfox 1.1.0 makes, with their fixes, and what the application
// can do about each.
func TestEachFindingAllowsItsAction(t *testing.T) {
	cli := vfox.NewClient(testsupport.FixtureRunner(), vfox.DefaultLaunchConfig())
	for _, c := range []struct {
		finding vfox.DoctorFinding
		action  vfox.FindingAction
		command string
	}{
		{vfox.DoctorFinding{ID: "sdk.drift", Severity: "warn", Sdk: "flutter", Version: "3.47.7", Fix: []string{"vfox install --reinstall flutter@3.47.7"}}, vfox.ActionReinstall, "vfox install --yes --reinstall flutter@3.47.7"},
		// A linked SDK that changed is not the application's to replace.
		{vfox.DoctorFinding{ID: "sdk.drift", Severity: "info", Sdk: "flutter", Version: "system", Hints: []string{"vfox does not own a linked SDK; this is the owner's change."}}, vfox.ActionNone, ""},
		{vfox.DoctorFinding{ID: "sdk.payload-empty", Severity: "warn", Sdk: "nodejs", Version: "1", Fix: []string{"vfox install --reinstall nodejs@1"}}, vfox.ActionReinstall, "vfox install --yes --reinstall nodejs@1"},
		{vfox.DoctorFinding{ID: "sdk.payload-empty", Severity: "error", Sdk: "nodejs", Version: "1", Hints: []string{"Remove that directory by hand, then install the version again."}}, vfox.ActionNone, ""},
		{vfox.DoctorFinding{ID: "sdk.no-receipt", Severity: "info", Sdk: "flutter", Version: "3.44.9", Fix: []string{"vfox doctor --adopt flutter@3.44.9"}}, vfox.ActionAdopt, "vfox doctor --adopt flutter@3.44.9"},
		{vfox.DoctorFinding{ID: "sdk.link-dangling", Severity: "error", Sdk: "java", Version: "11-system", Fix: []string{"vfox uninstall java@11-system"}}, vfox.ActionUnlink, "vfox uninstall java@11-system"},
		{vfox.DoctorFinding{ID: "sdk.install-interrupted", Severity: "warn", Sdk: "java", Version: "21", Fix: []string{"vfox install java@21"}}, vfox.ActionInstall, "vfox install --yes java@21"},
		{vfox.DoctorFinding{ID: "sdk.plugin-missing", Severity: "warn", Sdk: "deno", Fix: []string{"vfox add deno"}}, vfox.ActionAddPlugin, "vfox add deno"},
		{vfox.DoctorFinding{ID: "alias.dangling", Severity: "warn", Sdk: "nodejs", Version: "20.0.0", Message: "The alias lts names nodejs@20.0.0, which is not installed.", Fix: []string{"vfox alias unset nodejs lts"}}, vfox.ActionUnsetAlias, "vfox alias unset nodejs lts"},
		{vfox.DoctorFinding{ID: "alias.dangling", Severity: "warn", Sdk: "nodejs", Version: "20.0.0"}, vfox.ActionNone, ""},
		{vfox.DoctorFinding{ID: "plugin.incompatible", Severity: "warn", Sdk: "deno", Fix: []string{"vfox upgrade"}}, vfox.ActionNone, ""},
		{vfox.DoctorFinding{ID: "sdk.fingerprint-failed", Severity: "warn", Sdk: "flutter", Version: "1"}, vfox.ActionNone, ""},
		{vfox.DoctorFinding{ID: "sdk.envkeys-failed", Severity: "error", Sdk: "flutter", Version: "1"}, vfox.ActionNone, ""},
		{vfox.DoctorFinding{ID: "path.shadowed", Severity: "warn", Sdk: "nodejs", Version: "1"}, vfox.ActionNone, ""},
		{vfox.DoctorFinding{ID: "path.unusable", Severity: "error"}, vfox.ActionNone, ""},
		// What vfox may find later, and what names no SDK, is left to the person.
		{vfox.DoctorFinding{ID: "sdk.something-new", Sdk: "nodejs", Version: "1", Fix: []string{"vfox install --reinstall nodejs@1"}}, vfox.ActionNone, ""},
		{vfox.DoctorFinding{ID: "sdk.no-receipt"}, vfox.ActionNone, ""},
		{vfox.DoctorFinding{ID: "sdk.link-dangling", Sdk: "java"}, vfox.ActionNone, ""},
	} {
		if got := c.finding.Action(); got != c.action {
			t.Errorf("%s %s@%s: action %q, want %q", c.finding.ID, c.finding.Sdk, c.finding.Version, got, c.action)
		}
		command, err := cli.FixCommand(c.finding)
		switch {
		case c.action == vfox.ActionNone && !errors.Is(err, vfox.ErrNoFix):
			t.Errorf("%s: %v", c.finding.ID, err)
		case c.action != vfox.ActionNone && (err != nil || command.CommandLine() != c.command):
			t.Errorf("%s: %q, %v; want %q", c.finding.ID, command.CommandLine(), err, c.command)
		}
	}
	if command, err := cli.FixCommand(vfox.DoctorFinding{ID: "sdk.link-dangling", Sdk: "java", Version: "1"}); err != nil || !command.RequiresHookEnvironment {
		t.Errorf("uninstall without the hook environment: %v %v", command, err)
	}
	if _, err := cli.FixCommand(vfox.DoctorFinding{ID: "sdk.plugin-missing", Sdk: "--all"}); err == nil {
		t.Error("an option as a plugin")
	}
}

func TestTheReportOfAMachineWithSDKsOfItsOwn(t *testing.T) {
	output := testsupport.FixtureOutput("doctor-json-system", 1)
	report, ok := vfox.ParseDoctorReport(output.Stdout)
	if !ok {
		t.Fatal(output.Stdout)
	}
	drifted := report.Drifted("Flutter")
	if len(drifted) != 2 || drifted["3.47.7-x64"].Action() != vfox.ActionReinstall || drifted["system"].Action() != vfox.ActionNone {
		t.Errorf("drifted %+v", drifted)
	}
	want := []vfox.FactChange{{Fact: "head", Was: "9e4f1c0a6b7d8e2f3a4b5c6d7e8f9a0b1c2d3e4f", Now: "7c1a2f9d0e8b4a6c5d3e2f1a0b9c8d7e6f5a4b3c"}}
	if got := drifted["3.47.7-x64"].Changes(); !reflect.DeepEqual(got, want) {
		t.Errorf("changes %+v", got)
	}
	var ids []string
	for _, finding := range report.Of("flutter", "") {
		ids = append(ids, finding.ID+" "+finding.Version)
	}
	if strings.Join(ids, ",") != "sdk.no-receipt 3.44.9-x64,sdk.drift 3.47.7-x64,sdk.drift system" {
		t.Errorf("flutter %q", ids)
	}
	if got := report.Of("java", "11-system"); len(got) != 1 || got[0].Detail["target"] != "/opt/jdk-11" {
		t.Errorf("java %+v", got)
	}
	if got := report.Of("java", "21"); got != nil || report.Drifted("java") != nil {
		t.Errorf("java 21 %+v", got)
	}
	report.Findings[1].Ignored = true
	if got := report.Drifted("flutter"); len(got) != 1 {
		t.Errorf("an ignored finding counts: %+v", got)
	}
	// What the application leaves out keeps the details of what it keeps.
	outside, _ := vfox.ParseDoctorReport(testsupport.FixtureOutput("doctor-json-system-not-activated", 1).Stdout)
	if kept := outside.AboutTheMachine(); kept.OK || len(kept.Findings) != 4 || len(kept.Findings[1].Detail) != 1 {
		t.Errorf("%+v", kept)
	}
}

func TestTheWorstFindingsAskForAttentionFirst(t *testing.T) {
	finding := func(sdk, severity string, ignored bool) vfox.DoctorFinding {
		return vfox.DoctorFinding{Sdk: sdk, Severity: severity, Ignored: ignored}
	}
	report := vfox.DoctorReport{Findings: []vfox.DoctorFinding{
		finding("clang", "info", false), finding("clang", "warn", false), finding("dart", "error", true),
		finding("java", "odd", false), finding("php", "warn", false), finding("zig", "error", false),
	}}
	var got []string
	for _, f := range report.Attention() {
		got = append(got, f.Sdk+" "+f.Severity)
	}
	if want := "zig error,clang warn,php warn,clang info,java odd"; strings.Join(got, ",") != want {
		t.Errorf("%v", got)
	}
	if report.Findings[0].Sdk != "clang" || len(report.Findings) != 6 {
		t.Errorf("the report changed: %+v", report.Findings)
	}
}

func TestChangesOfAFactThatCannotBeRead(t *testing.T) {
	finding := vfox.DoctorFinding{ID: "sdk.drift", Detail: map[string]string{"launcher": "a.jar -> ", "head": "x -> y", "bad": "no arrow"}}
	want := []vfox.FactChange{{Fact: "head", Was: "x", Now: "y"}, {Fact: "launcher", Was: "a.jar"}}
	if got := finding.Changes(); !slices.Equal(got, want) {
		t.Errorf("%+v", got)
	}
	finding.ID = "path.shadowed"
	if finding.Changes() != nil {
		t.Error("only drift has changes")
	}
}
