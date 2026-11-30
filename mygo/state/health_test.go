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

package state_test

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/state"
)

// healthModel is a model with a ready vfox whose doctor finds the drift of a
// Flutter, and the count of the reports that it gave.
func healthModel(t *testing.T, runner *testsupport.FakeProcessRunner) (*state.EnvModel, func() int) {
	t.Helper()
	runner.On("doctor --json", testsupport.FixtureOutput("doctor-json-system-not-activated", 1))
	m := modelIn(t, runner, "/home/u", state.WorkspaceOptions{})
	m.Workspace().Start()
	m.Vfox.Check()
	waitFor(t, "the installed SDKs", func() bool { return m.Installed.HasValue() && !m.Installed.IsLoading() })
	return m, func() int { return len(runner.Calls("doctor --json")) }
}

func settled(t *testing.T, m *state.EnvModel) {
	t.Helper()
	waitFor(t, "the report", func() bool { return !m.Doctor.IsLoading() && m.Doctor.HasValue() })
}

func TestTheReportIsReadWhenItIsAskedForAndRefreshedAfterChanges(t *testing.T) {
	runner := systemRunner()
	m, reports := healthModel(t, runner)
	// Nothing reads the report that nothing asked for, not even the changes that
	// refresh it.
	<-m.RefreshDoctorOlderThan(0)
	changePath(t, m, runner, "/opt/vfox")
	if reports() != 0 {
		t.Fatalf("%d reports", reports())
	}
	if findings := m.Findings("flutter", ""); findings != nil {
		t.Errorf("%+v", findings)
	}
	<-m.RefreshDoctor()
	if reports() != 1 {
		t.Fatalf("%d reports", reports())
	}
	if got := m.Findings("flutter", "3.47.7-x64"); len(got) != 1 || got[0].Action() != vfox.ActionReinstall {
		t.Errorf("%+v", got)
	}
	report, _ := m.Doctor.Value()
	if len(report.Drifted("flutter")) != 2 || report.OK || len(report.Findings) != 4 {
		t.Errorf("%+v", report)
	}
	// A report is refreshed when it is older than asked, and not otherwise.
	<-m.RefreshDoctorOlderThan(time.Hour)
	if reports() != 1 {
		t.Fatalf("%d reports", reports())
	}
	<-m.RefreshDoctorOlderThan(0)
	settled(t, m)
	if reports() != 2 {
		t.Fatalf("%d reports", reports())
	}
	// A task, a change of the path of vfox and a change of its configuration
	// refresh it.
	command, err := m.Cli.InstallWithOptions("flutter", "3.47.7-x64", vfox.InstallOptions{Reinstall: true})
	if err != nil {
		t.Fatal(err)
	}
	m.Run(command)
	waitFor(t, "the report after the task", func() bool { return reports() == 3 })
	settled(t, m)
	changePath(t, m, runner, "/usr/local/bin/vfox")
	waitFor(t, "the report of the new vfox", func() bool { return reports() == 4 })
	settled(t, m)
}

// changePath makes the user choose the vfox at path, and waits for the
// application to have read what it has with it.
func changePath(t *testing.T, m *state.EnvModel, runner *testsupport.FakeProcessRunner, path string) {
	t.Helper()
	lists := len(runner.Calls("list"))
	m.UpdatePreference(func(current settings.EnvironmentSettings) settings.EnvironmentSettings {
		current.VfoxExecutable = path
		return current
	})
	waitFor(t, "the list of the new vfox", func() bool {
		return len(runner.Calls("list")) > lists && !m.Vfox.Checking() && !m.Installed.IsLoading()
	})
}

func TestTheReportFollowsTheConfigurationOfVfox(t *testing.T) {
	var ignore atomic.Value
	ignore.Store("[]")
	runner := systemRunner().
		OnDynamic("config --list", func() core.ProcessOutput {
			return core.ProcessOutput{Stdout: "diagnostics.ignore = " + ignore.Load().(string) + "\nproxy.enable = false\n"}
		}).
		On("config proxy.enable true", core.ProcessOutput{}).
		On("config diagnostics.ignore x", core.ProcessOutput{ExitCode: 1, Stderr: "diagnostics.ignore holds a list or a table, which cannot be set from the command line: edit /home/u/.vfox/config.yaml\n"})
	m, reports := healthModel(t, runner)
	<-m.VfoxConfig.Load()
	if !m.VfoxConfig.IsList("diagnostics.ignore") || m.VfoxConfig.IsList("proxy.enable") || m.VfoxConfig.IsList("none") {
		t.Error("the lists of the configuration")
	}
	<-m.RefreshDoctor()
	// A configuration that is read again and did not change refreshes nothing.
	<-m.VfoxConfig.Load()
	if reports() != 1 {
		t.Fatalf("%d reports", reports())
	}
	// One that changed elsewhere, such as in a terminal, does.
	ignore.Store("[sdk.drift]")
	<-m.VfoxConfig.Load()
	settled(t, m)
	if reports() != 2 {
		t.Fatalf("%d reports", reports())
	}
	// So does a setting that the application writes, once.
	if err := m.VfoxConfig.Set("proxy.enable", "true"); err != nil {
		t.Fatal(err)
	}
	settled(t, m)
	if reports() != 3 {
		t.Fatalf("%d reports", reports())
	}
	// One that vfox refuses changes nothing.
	if err := m.VfoxConfig.Set("diagnostics.ignore", "x"); err == nil {
		t.Error("vfox sets no list")
	}
	if reports() != 3 {
		t.Fatalf("%d reports", reports())
	}
}

func TestAnOldOrMissingVfoxIsNotAskedForItsReport(t *testing.T) {
	var old atomic.Bool
	runner := systemRunner().OnDynamic("--version", func() core.ProcessOutput {
		if old.Load() {
			return core.ProcessOutput{Stdout: "vfox version 1.0.13\n"}
		}
		return testsupport.FixtureOutput("version", 0)
	})
	m, reports := healthModel(t, runner)
	<-m.RefreshDoctor()
	old.Store(true)
	m.Vfox.Check()
	// The report of the vfox before goes, as it is not that of the one now.
	waitFor(t, "the old vfox", func() bool { return m.Vfox.Availability() == state.VfoxOutdated && !m.Doctor.HasValue() })
	<-m.RefreshDoctor()
	<-m.RefreshDoctorOlderThan(0)
	command, err := m.Cli.Install("nodejs", "1")
	if err != nil {
		t.Fatal(err)
	}
	task := m.Run(command)
	waitFor(t, "the refused task", func() bool { return task.Status() == state.TaskFailed })
	var outdated *vfox.OutdatedError
	if _, err := m.Cli.DoctorReport("", ""); !errors.As(err, &outdated) || reports() != 1 {
		t.Errorf("%v, %d reports", err, reports())
	}
}

func TestSettledTellsWhenALoadEnded(t *testing.T) {
	resource := state.NewAsyncResource(func() (int, error) { return 0, errBoom })
	if _, ok := resource.Settled(); ok {
		t.Error("a new resource")
	}
	before := time.Now()
	<-resource.Load()
	if at, ok := resource.Settled(); !ok || at.Before(before) {
		t.Errorf("a failure: %v %v", at, ok)
	}
	resource.Reset()
	if _, ok := resource.Settled(); ok {
		t.Error("a reset resource")
	}
	resource.SetValue(1)
	if _, ok := resource.Settled(); !ok {
		t.Error("a value")
	}
}
