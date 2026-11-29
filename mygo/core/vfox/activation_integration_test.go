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
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
)

// activationOutput is what the SDK of the activation test prints.
const activationOutput = "testsdk from vfox-plus"

// TestTheActivationsInTheShells runs, in each shell of the operating system that is installed, the activation that the
// application offers for it, with the real vfox that VFOX_PLUS_TEST_ACTIVATION_VFOX names, and checks that a new shell
// then runs the global version of an SDK, which it does not before. The shells that VFOX_PLUS_TEST_ACTIVATION_SHELLS
// names, separated by commas, must be installed; CI names those of each system (.github/workflows/mygo.yml). Clink is
// not run: its activation is a script that a person puts into Clink.
//
// Everything is kept in a directory of the test but for what Windows keeps elsewhere: the PowerShell profile, which is
// put back as it was, and the environment of the user, which vfox writes a global version to. Run it there in CI only.
func TestTheActivationsInTheShells(t *testing.T) {
	executable := os.Getenv("VFOX_PLUS_TEST_ACTIVATION_VFOX")
	if executable == "" {
		t.Skip("VFOX_PLUS_TEST_ACTIVATION_VFOX names no vfox to activate (see .github/workflows/mygo.yml)")
	}
	wanted := strings.FieldsFunc(os.Getenv("VFOX_PLUS_TEST_ACTIVATION_SHELLS"), func(r rune) bool { return r == ',' || r == ' ' })
	var tested []string
	for _, activation := range vfox.Activations(runtime.GOOS, nil) {
		if activation.Kind == vfox.ActivationScript {
			continue
		}
		for _, shell := range activationShells(activation.Shell) {
			t.Run(shell.name, func(t *testing.T) {
				binary := shell.find()
				if binary == "" {
					if slices.Contains(wanted, shell.name) {
						t.Fatalf("%s is not installed", shell.name)
					}
					t.Skipf("%s is not installed", shell.name)
				}
				tested = append(tested, shell.name)
				machine := newActivationMachine(t, executable)
				if out, err := machine.run(binary, shell.newShell("testsdk")...); err == nil || strings.Contains(out, activationOutput) {
					t.Fatalf("a new shell runs the SDK before the activation: %v\n%s", err, out)
				}
				shell.activate(t, machine, binary, activation)
				if out, err := machine.run(binary, shell.newShell("testsdk")...); err != nil || !strings.Contains(out, activationOutput) {
					t.Fatalf("a new shell does not run the SDK after %q: %v\n%s", activation.Command, err, out)
				}
			})
		}
	}
	for _, shell := range wanted {
		if !slices.Contains(tested, shell) {
			t.Errorf("%s is wanted, and the application offers no activation of it on %s, or it is not installed", shell, runtime.GOOS)
		}
	}
}

// TestTheHealthCheckWithTheRealVfox runs the health check of the application with the real vfox that
// VFOX_PLUS_TEST_ACTIVATION_VFOX names, outside an activated shell, as a graphical application runs it. vfox finds
// there that its caller is not activated, which it exits with 1 for on Linux and macOS; the application reads the
// report all the same, and leaves that finding out of it.
func TestTheHealthCheckWithTheRealVfox(t *testing.T) {
	executable := os.Getenv("VFOX_PLUS_TEST_ACTIVATION_VFOX")
	if executable == "" {
		t.Skip("VFOX_PLUS_TEST_ACTIVATION_VFOX names no vfox to check (see .github/workflows/mygo.yml)")
	}
	machine := newActivationMachine(t, executable)
	environment := map[string]string{}
	for _, variable := range machine.environment {
		key, value, _ := strings.Cut(variable, "=")
		environment[key] = value
	}
	config := vfox.VfoxLaunchConfig{
		Executable: machine.vfox(), BaseEnvironment: environment, NeutralDirectory: machine.home,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	command := exec.CommandContext(ctx, config.Executable, "doctor", "--json") //nolint:gosec // G204: the vfox of the test.
	command.Env, command.Dir = machine.environment, machine.home
	said, err := command.Output()
	raw, ok := vfox.ParseDoctorReport(string(said))
	if !ok {
		t.Fatalf("vfox doctor --json: %v\n%s", err, said)
	}
	t.Logf("vfox doctor --json: %v\n%s", err, said)
	if !slices.ContainsFunc(raw.Findings, notActivated) {
		t.Errorf("vfox does not find that its caller is not activated, which this test is about: %+v", raw.Findings)
	}

	report, err := vfox.NewClient(core.OsProcessRunner{}, config).DoctorReport("", "")
	if err != nil {
		t.Fatalf("the health check: %v", err)
	}
	if slices.ContainsFunc(report.Findings, notActivated) || len(report.Findings) != len(raw.Findings)-1 {
		t.Errorf("the health check shows %+v of %+v", report.Findings, raw.Findings)
	}
	for _, finding := range report.Findings {
		if finding.Severity == "error" && !finding.Ignored {
			t.Errorf("a healthy machine has the error %+v", finding)
		}
	}
	if !report.OK {
		t.Errorf("a healthy machine is not OK: %+v", report)
	}
}

func notActivated(finding vfox.DoctorFinding) bool { return finding.ID == "path.not-activated" }

// activationShell is a shell that takes an activation.
type activationShell struct {
	// name is what VFOX_PLUS_TEST_ACTIVATION_SHELLS calls it, and find where it is, empty where it is not.
	name string
	find func() string
	// newShell are the arguments that run command in a new shell, which reads the files that a shell reads at its start.
	newShell func(command string) []string
	// activate carries out the activation, as its kind says.
	activate func(t *testing.T, machine activationMachine, binary string, activation vfox.Activation)
}

// activationShells are the shells that take the activation of the shell that vfox calls name: on Windows, PowerShell
// is Windows PowerShell too, which comes with the system.
func activationShells(name string) []activationShell {
	onPath := func(binary string) func() string {
		return func() string {
			path, err := exec.LookPath(binary)
			if err != nil {
				return ""
			}
			return path
		}
	}
	interactive := func(command string) []string { return []string{"-i", "-c", command} }
	powerShell := func(name, binary string) activationShell {
		return activationShell{
			name: name, find: onPath(binary),
			newShell: func(command string) []string { return []string{"-NoLogo", "-Command", command} },
			activate: addToPowerShellProfile,
		}
	}
	switch name {
	case "bash":
		find := onPath("bash")
		if runtime.GOOS == "windows" {
			// The bash on the PATH of Windows may be that of WSL; the one of Git is meant.
			find = func() string {
				path := filepath.Join(os.Getenv("ProgramFiles"), "Git", "bin", "bash.exe")
				if _, err := os.Stat(path); err != nil { //nolint:gosec // G703: where Git installs itself, by the environment of the runner.
					return ""
				}
				return path
			}
		}
		return []activationShell{{name: name, find: find, newShell: interactive, activate: addToStartupFile}}
	case "zsh", "fish":
		return []activationShell{{name: name, find: onPath(name), newShell: interactive, activate: addToStartupFile}}
	case "pwsh":
		shells := []activationShell{powerShell("pwsh", "pwsh")}
		if runtime.GOOS == "windows" {
			shells = append(shells, powerShell("powershell", "powershell"))
		}
		return shells
	case "nushell":
		return []activationShell{{
			name: name, find: onPath("nu"),
			newShell: func(command string) []string { return []string{"--login", "-c", command} },
			activate: func(t *testing.T, machine activationMachine, binary string, activation vfox.Activation) {
				if out, err := machine.run(binary, "-c", activation.Command); err != nil {
					t.Fatalf("%q: %v\n%s", activation.Command, err, out)
				}
			},
		}}
	}
	return nil
}

// addToStartupFile adds the line of an activation to its startup file, in the home of the machine.
func addToStartupFile(t *testing.T, machine activationMachine, _ string, activation vfox.Activation) {
	t.Helper()
	if activation.Kind != vfox.ActivationStartup || !strings.HasPrefix(activation.File, "~/") {
		t.Fatalf("the activation of %s names no file of the home: %+v", activation.Shell, activation)
	}
	appendLine(t, filepath.Join(machine.home, filepath.FromSlash(activation.File[len("~/"):])), activation.Command)
}

// addToPowerShellProfile adds the line of an activation to the profile that PowerShell names in $PROFILE, and puts the
// file back as it was when the test ends: Windows keeps it among the documents of the user, which the test cannot move.
func addToPowerShellProfile(t *testing.T, machine activationMachine, binary string, activation vfox.Activation) {
	t.Helper()
	if activation.File != "$PROFILE" {
		t.Fatalf("the activation of PowerShell goes into %q, not $PROFILE", activation.File)
	}
	out, err := machine.run(binary, "-NoProfile", "-NoLogo", "-Command", "$PROFILE")
	profile := strings.TrimSpace(out)
	if err != nil || !filepath.IsAbs(profile) {
		t.Fatalf("$PROFILE of %s is %q: %v", binary, profile, err)
	}
	before, err := os.ReadFile(profile) //nolint:gosec // G304: the profile that PowerShell names.
	missing := errors.Is(err, fs.ErrNotExist)
	if err != nil && !missing {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if missing {
			err = os.Remove(profile)
		} else {
			err = os.WriteFile(profile, before, 0o600) //nolint:gosec // G306, G703: what was there before.
		}
		if err != nil {
			t.Errorf("put %s back: %v", profile, err)
		}
	})
	appendLine(t, profile, activation.Command)
}

// appendLine adds a line to a file, which it makes with its directory where they are not there.
func appendLine(t *testing.T, path, line string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600) //nolint:gosec // G304: a startup file of the test.
	if err != nil {
		t.Fatal(err)
	}
	_, err = file.WriteString("\n" + line + "\n")
	if closed := file.Close(); err == nil {
		err = closed
	}
	if err != nil {
		t.Fatal(err)
	}
}

// activationMachine is a home with vfox on the PATH, which has an SDK in use globally.
type activationMachine struct {
	home        string
	environment []string
}

// newActivationMachine makes a machine with the vfox at executable, and a global version of the test plugin that a
// directory of the test is linked as.
func newActivationMachine(t *testing.T, executable string) activationMachine {
	t.Helper()
	home := t.TempDir()
	name := "vfox"
	if runtime.GOOS == "windows" {
		name = "vfox.exe"
	}
	bin := filepath.Join(home, "bin")
	copyFile(t, executable, filepath.Join(bin, name), 0o755)
	sdk := filepath.Join(home, "testsdk")
	// A shell of Unix runs the script, Windows the command file beside it.
	writeFile(t, filepath.Join(sdk, "bin", "testsdk"), "#!/bin/sh\necho '"+activationOutput+"'\n", 0o755)
	writeFile(t, filepath.Join(sdk, "bin", "testsdk.cmd"), "@echo "+activationOutput+"\r\n", 0o755)
	plugin := filepath.Join(home, "testsdk.lua")
	copyFile(t, filepath.Join("..", "..", "..", "shared", "test-plugin", "testsdk.lua"), plugin, 0o600)
	// PowerShell on Windows names its profile among the documents, where there are some.
	if err := os.MkdirAll(filepath.Join(home, "Documents"), 0o700); err != nil {
		t.Fatal(err)
	}

	machine := activationMachine{home: home}
	for _, variable := range os.Environ() {
		key, _, _ := strings.Cut(variable, "=")
		switch upper := strings.ToUpper(key); {
		case strings.HasPrefix(upper, "VFOX_"), strings.HasPrefix(upper, "__VFOX_"), strings.HasPrefix(upper, "XDG_"),
			upper == "HOME", upper == "USERPROFILE", upper == "APPDATA", upper == "LOCALAPPDATA", upper == "ZDOTDIR",
			upper == "BASH_ENV", upper == "PATH":
		default:
			machine.environment = append(machine.environment, variable)
		}
	}
	machine.environment = append(machine.environment,
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "HOME="+home, "USERPROFILE="+home,
		"APPDATA="+filepath.Join(home, "AppData", "Roaming"), "LOCALAPPDATA="+filepath.Join(home, "AppData", "Local"),
		"XDG_CONFIG_HOME="+filepath.Join(home, ".config"), "XDG_DATA_HOME="+filepath.Join(home, ".local", "share"),
		"ZDOTDIR="+home, "TERM=dumb")

	vfoxPath := machine.vfox()
	// vfox changes the versions of a shell that it knows only.
	shell := "__VFOX_SHELL=bash"
	if runtime.GOOS == "windows" {
		shell = "__VFOX_SHELL=pwsh"
	}
	for _, arguments := range [][]string{
		{"add", "--source", plugin, "testsdk"},
		{"link", "testsdk@1.0.0", sdk},
		{"use", "--global", "testsdk@1.0.0"},
	} {
		if out, err := machine.with(shell).run(vfoxPath, arguments...); err != nil {
			t.Fatalf("vfox %v: %v\n%s", arguments, err, out)
		}
	}
	return machine
}

// vfox is where the vfox of the machine is.
func (m activationMachine) vfox() string {
	if runtime.GOOS == "windows" {
		return filepath.Join(m.home, "bin", "vfox.exe")
	}
	return filepath.Join(m.home, "bin", "vfox")
}

// with is the machine with one more variable of the environment.
func (m activationMachine) with(variable string) activationMachine {
	m.environment = append(slices.Clone(m.environment), variable)
	return m
}

// run runs a program in the home of the machine, and returns what it printed.
func (m activationMachine) run(binary string, arguments ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	command := exec.CommandContext(ctx, binary, arguments...) //nolint:gosec // G204: a shell or the vfox of the test.
	command.Env, command.Dir = m.environment, m.home
	// A shell that is interactive may leave a process behind that holds the output.
	command.WaitDelay = 10 * time.Second
	out, err := command.CombinedOutput()
	return string(out), err
}

func copyFile(t *testing.T, from, to string, mode os.FileMode) {
	t.Helper()
	content, err := os.ReadFile(from) //nolint:gosec // G304: a file that the test names.
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, to, string(content), mode)
}

func writeFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil { //nolint:gosec // G306: the test runs its scripts.
		t.Fatal(err)
	}
}
