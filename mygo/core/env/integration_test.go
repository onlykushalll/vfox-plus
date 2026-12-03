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

//go:build linux || darwin || windows

package env_test

// What the integration tests of the environments share: the real vfox in a real
// environment adds a plugin from a file of this machine, installs a version that a
// server inside the environment serves, uses it in a project of this machine, and
// is cancelled.

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/installs"
	"github.com/version-fox/vfox-plus/mygo/core/profile"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
)

// serverDirectory is where the server of the SDK of the test plugin runs inside an
// environment.
const serverDirectory = "/tmp/vfox-plus-test-server"

// hostEnvironment is the environment of the test.
func hostEnvironment() map[string]string {
	environment := map[string]string{}
	for _, entry := range os.Environ() {
		if name, value, ok := strings.Cut(entry, "="); ok && name != "" {
			environment[name] = value
		}
	}
	return environment
}

// listener collects the output of a process.
type listener struct {
	mu   sync.Mutex
	text strings.Builder
}

func (l *listener) Stdout(chunk []byte) { l.Stderr(chunk) }

func (l *listener) Stderr(chunk []byte) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.text.Write(chunk)
}

func (l *listener) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.text.String()
}

// waitUntil waits until done reports true.
func waitUntil(t *testing.T, what string, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for !done() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// sdk is the SDK of the test plugin, packed as its server serves it.
func sdk(t *testing.T, version string) []byte {
	t.Helper()
	var packed bytes.Buffer
	compressed := gzip.NewWriter(&packed)
	archive := tar.NewWriter(compressed)
	script := "#!/bin/sh\necho testsdk " + version + "\n"
	for _, header := range []tar.Header{
		{Name: "testsdk-" + version + "/", Typeflag: tar.TypeDir, Mode: 0o755},
		{Name: "testsdk-" + version + "/bin/", Typeflag: tar.TypeDir, Mode: 0o755},
		{Name: "testsdk-" + version + "/bin/testsdk", Typeflag: tar.TypeReg, Mode: 0o755, Size: int64(len(script))},
	} {
		if err := archive.WriteHeader(&header); err != nil {
			t.Fatal(err)
		}
		if header.Typeflag == tar.TypeReg {
			if _, err := archive.Write([]byte(script)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err := compressed.Close(); err != nil {
		t.Fatal(err)
	}
	return packed.Bytes()
}

// buildServer builds the server of the SDK for the machine of an environment.
func buildServer(t *testing.T, platform profile.Platform) string {
	t.Helper()
	server := filepath.Join(t.TempDir(), "serve")
	build := exec.Command("go", "build", "-o", server, "./testdata/serve") //nolint:gosec // The server of the test.
	build.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS="+platform.OS, "GOARCH="+platform.Arch)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building the server: %v: %s", err, output)
	}
	return server
}

// run runs a script in the environment of connection and returns what it printed.
func run(t *testing.T, connection *env.Connection, script string, args ...string) string {
	t.Helper()
	output, err := connection.Runner.Run("sh", append([]string{"-c", script, "vfox-plus-test"}, args...), core.ProcessOptions{})
	if err != nil || output.ExitCode != 0 {
		t.Fatalf("%s: %v %+v", script, err, output)
	}
	return strings.TrimSpace(output.Stdout)
}

// environmentTest is an environment of an integration test.
type environmentTest struct {
	connection *env.Connection
	// copy copies a file of this machine to a path of the environment.
	copy func(local, inside string)
	// project is a directory of this machine, and inside is it in the environment,
	// where the user of the environment may write.
	project, inside string
}

// exerciseInstalls looks for the SDKs of an environment besides those of vfox,
// with the places that the profiles of the repository name and the shell and
// tools that the environment has, whose user may not write outside its home. It
// puts them into a home of the test there: those of the user stay as they are.
func exerciseInstalls(t *testing.T, connection *env.Connection) {
	t.Helper()
	home := connection.Environment["HOME"] + "/vfox-plus-test-home"
	environment := maps.Clone(connection.Environment)
	environment["HOME"] = home
	delete(environment, "SDKMAN_DIR")
	delete(environment, "NVM_DIR")
	jdk, node := home+"/.sdkman/candidates/java/21.0.5-tem", home+"/.nvm/versions/node/v22.11.0"
	run(t, connection, `mkdir -p "$1/bin" "$2/bin" && cd "$1" && printf 'JAVA_VERSION="21.0.5"\n' >release && : >bin/java && `+
		`: >"$2/bin/node" && chmod +x bin/java "$2/bin/node" && ln -sfn 21.0.5-tem ../current`, jdk, node)
	t.Cleanup(func() { run(t, connection, `rm -rf "$1"`, home) })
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
		d, _, err := profile.ParseDocument(content)
		if err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		documents[strings.TrimSuffix(filepath.Base(file), ".json")] = d
	}
	machine := installs.Machine{OS: connection.Platform.OS, Environment: environment}
	queries := installs.Queries(machine, profile.NewRegistry(connection.Platform, documents).Installs())
	found, err := env.FindInstalls(context.Background(), connection, environment, queries)
	if err != nil {
		t.Fatal(err)
	}
	results := installs.Results(machine, queries, found)
	for _, want := range []installs.Install{
		{Plugin: "java", Sources: []string{"sdkman"}, Version: "21.0.5-tem", Path: jdk, Resolved: jdk},
		{Plugin: "nodejs", Sources: []string{"nvm"}, Version: "22.11.0", Path: node, Resolved: node},
	} {
		if !slices.ContainsFunc(results, func(got installs.Install) bool { return reflect.DeepEqual(got, want) }) {
			t.Errorf("no %+v among %+v", want, results)
		}
	}
	t.Logf("installs: %+v", results)
}

// exerciseInstallProgram puts the vfox of the environment into another folder of
// its user, as installing vfox there does, through the shell and tools that the
// environment has.
func exerciseInstallProgram(t *testing.T, connection *env.Connection) {
	t.Helper()
	program, err := connection.Files.ReadFile(connection.Executable, 100<<20)
	if err != nil {
		t.Fatal(err)
	}
	directory := connection.Environment["HOME"] + "/vfox-plus-test install/bin"
	t.Cleanup(func() { run(t, connection, `rm -rf "$1"`, path.Dir(directory)) })
	installed, err := env.InstallProgram(context.Background(), connection, directory, "vfox", program)
	if err != nil {
		t.Fatal(err)
	}
	if got := run(t, connection, `"$1" --version && cmp "$1" "$2" && echo same`, installed, connection.Executable); !strings.HasSuffix(got, "same") ||
		!strings.Contains(got, vfox.MinimumVfoxVersion) {
		t.Errorf("%s: %q", installed, got)
	}
}

// exerciseVfox runs the real vfox of an environment as the application does.
func exerciseVfox(t *testing.T, e environmentTest) {
	t.Helper()
	connection := e.connection
	home := connection.Environment["HOME"]
	config := vfox.DefaultLaunchConfig()
	config.Executable, config.BaseEnvironment, config.NeutralDirectory = connection.Executable, connection.Environment, "/"
	config.ExtraEnvironment = map[string]string{"VFOX_PLUS_TEST_SERVER": "http://127.0.0.1:8000"}
	client := vfox.NewClient(connection.Runner, config)
	version, err := client.Version()
	if err != nil || version != vfox.MinimumVfoxVersion {
		t.Fatalf("version %q %v", version, err)
	}
	vfoxRun := func(command vfox.VfoxCommand, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		output := &listener{}
		process, err := client.Start(command, output)
		if err != nil {
			t.Fatal(err)
		}
		if code := process.Wait(); code != 0 {
			t.Fatalf("%s: exit %d: %s", command.CommandLine(), code, output)
		}
		t.Logf("%s: %s", command.CommandLine(), output)
	}
	plugin, err := filepath.Abs("../../../shared/test-plugin/testsdk.lua")
	if err != nil {
		t.Fatal(err)
	}
	temporary := vfox.VfoxTemporaryDirectory(connection.Files, connection.Platform.OS, connection.Environment)
	prepared, err := vfox.PreparePluginSource(connection.Files, plugin, temporary, true)
	if err != nil {
		t.Fatal(err)
	}
	vfoxRun(client.AddPlugin("", prepared.Path, ""))
	prepared.Dispose()
	if connection.Files.IsDir(path.Dir(prepared.Path)) {
		t.Errorf("the copy %s is left", prepared.Path)
	}
	installed, err := client.InstalledSdks()
	if err != nil || len(installed) != 1 || installed[0].Name != "testsdk" {
		t.Fatalf("installed %v %v", installed, err)
	}
	directory := profile.PluginDir(connection.Files, connection.Environment, "testsdk")
	files, err := connection.Files.Tree(directory, profile.PluginEntries...)
	if err != nil {
		t.Fatal(err)
	}
	if read := profile.ReadPlugin(files); read.Detect != profile.CapabilityAbsent {
		t.Errorf("plugin files %+v", read)
	}
	versions, err := client.SearchVersions("testsdk")
	if err != nil || len(versions) != 2 || versions[0].Version != "2.0.0" {
		t.Fatalf("versions %v %v", versions, err)
	}

	archive := filepath.Join(t.TempDir(), "testsdk-2.0.0.tar.gz")
	if err := os.WriteFile(archive, sdk(t, "2.0.0"), 0o644); err != nil { //nolint:gosec // The server in the environment reads it.
		t.Fatal(err)
	}
	run(t, connection, `mkdir -p "$1/sdk"`, serverDirectory)
	e.copy(archive, serverDirectory+"/sdk/testsdk-2.0.0.tar.gz")
	e.copy(buildServer(t, connection.Platform), serverDirectory+"/serve")
	served := &listener{}
	server, err := connection.Runner.Start(serverDirectory+"/serve", []string{serverDirectory}, core.ProcessOptions{}, served)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		server.Kill()
		server.Wait()
	})
	waitUntil(t, "the server", func() bool { return strings.Contains(served.String(), "listening") })
	vfoxRun(client.Install("testsdk", "2.0.0"))
	installedAt, found, err := client.InstallPath("testsdk", "2.0.0")
	if err != nil || !found || !strings.HasPrefix(installedAt, home+"/") {
		t.Errorf("path %q %v %v", installedAt, found, err)
	}

	// What vfox writes into the project is of the user of the environment, whom this
	// machine may not know: the environment removes it.
	t.Cleanup(func() { run(t, connection, `rm -rf "$1/.vfox" "$1/.vfox.toml"`, e.inside) })
	vfoxRun(client.Use("testsdk", "2.0.0", core.UseScopeProject, e.inside))
	if _, err := os.Stat(filepath.Join(e.project, ".vfox.toml")); err != nil {
		t.Errorf("the project file of the environment is not on this machine: %v", err)
	}
	installed, err = client.InstalledSdks()
	if err != nil || len(installed) != 1 || !slices.Contains(installed[0].Versions, "2.0.0") {
		t.Errorf("installed %+v %v", installed, err)
	}

	exerciseInstalls(t, connection)
	exerciseInstallProgram(t, connection)

	// A cancelled command ends inside the environment too.
	process, err := connection.Runner.Start("sleep", []string{"61"}, core.ProcessOptions{}, &listener{})
	if err != nil {
		t.Fatal(err)
	}
	sleeping := func() bool {
		script := `for p in /proc/[0-9]*; do tr '\0' ' ' <"$p/cmdline" 2>/dev/null; echo; done | grep -c '^sleep 61 $' || true`
		if connection.Platform.OS == "darwin" {
			// macOS has no /proc.
			script = `ps -A -o args= | grep -c '^sleep 61$' || true`
		}
		return run(t, connection, script) != "0"
	}
	waitUntil(t, "the command to run", sleeping)
	started := time.Now()
	process.Kill()
	if code := process.Wait(); code == 0 || time.Since(started) > 8*time.Second {
		t.Errorf("exit %d after %v", code, time.Since(started))
	}
	if sleeping() {
		t.Error("the command still runs")
	}
}
