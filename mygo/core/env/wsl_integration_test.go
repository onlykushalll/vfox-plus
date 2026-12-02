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

//go:build windows

package env_test

// The real vfox in a real distribution of the Windows Subsystem for Linux: with
// VFOX_PLUS_TEST_WSL_DISTRIBUTION set to one that has vfox at
// /usr/local/bin/vfox, as CI imports for it (.github/workflows/mygo.yml). The
// test terminates the distribution, and adds a plugin and installs a version in
// the home of its user, so it is for a distribution made for it. CI runs it in
// the installed package of the release too, as the application runs there, and
// says its family in VFOX_PLUS_TEST_PACKAGE.

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
)

// wsl runs wsl.exe with args, and returns what it wrote and how it ended.
func wsl(args ...string) (string, error) {
	command := exec.Command("wsl.exe", args...) //nolint:gosec // The wsl.exe of the test.
	command.Env = append(os.Environ(), "WSL_UTF8=1")
	output, err := command.CombinedOutput()
	return string(output), err
}

// terminate stops the distribution and waits until WSL has not listed it as running
// for two seconds: on a runner of CI, it was listed again a moment after
// --terminate returned.
func terminate(t *testing.T, name string) {
	t.Helper()
	if output, err := wsl("--terminate", name); err != nil {
		t.Fatalf("wsl.exe --terminate %s: %v: %s", name, err, output)
	}
	listed := time.Now()
	for deadline := listed.Add(time.Minute); time.Since(listed) < 2*time.Second; time.Sleep(200 * time.Millisecond) {
		// wsl.exe says in words, and may exit with a failure, that none runs.
		output, _ := wsl("--list", "--running", "--quiet")
		if slices.ContainsFunc(strings.Split(output, "\n"), func(line string) bool { return strings.TrimSpace(line) == name }) {
			listed = time.Now()
		}
		if time.Now().After(deadline) {
			t.Fatalf("the distribution %s still runs", name)
		}
	}
}

// whileStopped terminates the distribution and checks it, up to three times, and
// returns what the last check found: on a runner of CI, WSL may start a
// terminated distribution again a while later, longer than terminate waits.
func whileStopped(t *testing.T, name string, check func() error) error {
	t.Helper()
	var found error
	for attempt := range 3 {
		terminate(t, name)
		if found = check(); found == nil {
			return nil
		}
		t.Logf("attempt %d: %v", attempt+1, found)
	}
	return found
}

// packageFamily is the family of the package that the process runs in, empty
// outside of one.
func packageFamily() string {
	var length uint32 = 256
	name := make([]uint16, length)
	status, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetCurrentPackageFamilyName").Call(
		uintptr(unsafe.Pointer(&length)), uintptr(unsafe.Pointer(&name[0]))) //nolint:gosec // G103: the call writes into them.
	if status != 0 {
		return ""
	}
	return syscall.UTF16ToString(name)
}

func TestDistributionsOfWSL(t *testing.T) {
	name := os.Getenv("VFOX_PLUS_TEST_WSL_DISTRIBUTION")
	if name == "" {
		t.Skip("set VFOX_PLUS_TEST_WSL_DISTRIBUTION to a distribution of WSL that has vfox at /usr/local/bin/vfox")
	}
	if want := os.Getenv("VFOX_PLUS_TEST_PACKAGE"); want != "" {
		if got := packageFamily(); got != want {
			t.Fatalf("the test runs in the package %q, want %q", got, want)
		}
	}
	host := env.Host{Runner: core.OsProcessRunner{}, Environment: hostEnvironment(), OS: "windows"}
	ctx := context.Background()
	discover := func() env.Environment {
		t.Helper()
		found, failures := env.Discover(ctx, host)
		for _, failure := range failures {
			t.Log(failure)
		}
		for _, e := range found {
			if e.Info().ID == "wsl:"+name {
				return e
			}
		}
		t.Fatalf("the distribution is not listed: %v", found)
		return nil
	}

	// A distribution that does not run is listed as such, and only Start starts
	// it.
	var distribution env.Environment
	if err := whileStopped(t, name, func() error {
		distribution = discover()
		if info := distribution.Info(); info.Running || info.Kind != env.KindWSL || info.Name != name {
			return fmt.Errorf("info %+v", info)
		}
		switch _, err := distribution.Connect(ctx); {
		case err == nil:
			return errors.New("a stopped distribution connected")
		case !errors.Is(err, env.ErrNotRunning):
			return fmt.Errorf("connecting to a stopped distribution: %w", err)
		case discover().Info().Running:
			return errors.New("looking into the distribution started it")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := distribution.Start(ctx); err != nil {
		t.Fatal(err)
	}
	// Last, once everything else that the test did in the distribution is undone, a
	// terminated distribution is stopped again.
	t.Cleanup(func() {
		if err := whileStopped(t, name, func() error {
			if discover().Info().Running {
				return errors.New("the distribution still runs")
			}
			return nil
		}); err != nil {
			t.Error(err)
		}
	})
	distribution = discover()
	if !distribution.Info().Running {
		t.Fatal("the distribution did not start")
	}
	// As the application keeps a distribution that the user started: WSL stops
	// one that nothing runs in for a while, as while the server of the test is
	// built.
	env.Keep(distribution)
	connection, err := distribution.Connect(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if connection.Platform.OS != "linux" || connection.Platform.Arch != "amd64" || connection.Executable != "/usr/local/bin/vfox" ||
		connection.Environment["HOME"] != "/root" || connection.Directory != "/root" {
		t.Fatalf("connection %+v", connection)
	}

	// The arguments and the variables arrive as they are: wsl.exe runs no shell of
	// its own, and the command lines of Windows quote them.
	values := []string{
		"a b", `"quoted"`, "it's", "$HOME", "; echo no", "*", "中文", `back\slash`, `trailing\`, `a\"b`, "%PATH%", "^&|<>()!", "-n", "--",
	}
	value := ` spaced "value" $x 'y' \ 中文 `
	environment := maps.Clone(connection.Environment)
	environment["VFOX_PLUS_TEST_VALUE"] = value
	output, err := connection.Runner.Run("sh", append([]string{"-c", `printf '%s\n' "$VFOX_PLUS_TEST_VALUE" "$@"`, "vfox-plus-test"}, values...),
		core.ProcessOptions{Environment: environment, WorkingDirectory: "/tmp"})
	if want := value + "\n" + strings.Join(values, "\n") + "\n"; err != nil || output.ExitCode != 0 || output.Stdout != want {
		t.Errorf("%v %+v, want %+q", err, output, want)
	}
	// A command reads its input.
	output, err = connection.Runner.Run("sh", []string{"-c", "cat"}, core.ProcessOptions{Input: []byte("first\nsecond 中文\n")})
	if err != nil || output.Stdout != "first\nsecond 中文\n" {
		t.Errorf("%v %+v", err, output)
	}
	// A program that is not there cannot start.
	var cannotStart *core.ProcessStartError
	if _, err := connection.Runner.Run("/usr/local/bin/missing", nil, core.ProcessOptions{}); !errors.As(err, &cannotStart) {
		t.Errorf("a missing program: %v", err)
	}

	// The paths of the distribution as Windows shares them, and those of the drives
	// of Windows, which it mounts.
	for windows, inside := range map[string]string{`\\wsl.localhost\` + name + `\tmp`: "/tmp", `\\wsl$\` + name + `\root\`: "/root"} {
		if got, ok := connection.TargetPath(ctx, windows); !ok || got != inside {
			t.Errorf("%s: %q %v", windows, got, ok)
		}
	}
	if got, ok := connection.TargetPath(ctx, `\\wsl.localhost\another\tmp`); ok {
		t.Errorf("a path of another distribution: %q", got)
	}
	mounted := func(windows string) string {
		t.Helper()
		inside, ok := connection.TargetPath(ctx, windows)
		if !ok || !strings.HasPrefix(inside, "/mnt/") {
			t.Fatalf("%s: %q %v", windows, inside, ok)
		}
		return inside
	}
	// The temporary directory may be named by its short names, which Linux does
	// not know.
	temporary, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	project := filepath.Join(temporary, "my project")
	if err := os.MkdirAll(project, 0o700); err != nil {
		t.Fatal(err)
	}

	exerciseVfox(t, environmentTest{
		connection: connection,
		copy:       func(local, inside string) { run(t, connection, `cp "$1" "$2"`, mounted(local), inside) },
		project:    project, inside: mounted(project),
	})
}
