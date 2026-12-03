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

//go:build !windows

package env

// Discovery against a stand-in for a Windows machine with WSL and docker, which
// answers like wsl.exe and docker, and runs what is run inside on this machine.

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"unicode/utf16"

	core "github.com/version-fox/vfox-plus/mygo/core"
)

// machine is the stand-in.
type machine struct {
	t *testing.T
	// distributions are the installed ones, and running those that run.
	distributions []string
	running       map[string]bool
	// utf16 makes wsl.exe write UTF-16, as versions before WSL_UTF8 did.
	utf16 bool
	// insideDocker are the containers that the docker of each distribution has.
	insideDocker map[string][]map[string]any
	// contexts are the contexts of the docker of the machine, and containers
	// those of each.
	contexts   []dockerContext
	containers map[string][]map[string]any
	// home is the home directory inside every environment.
	home string

	mu    sync.Mutex
	calls []string
}

func newMachine(t *testing.T) *machine {
	t.Helper()
	m := &machine{t: t, running: map[string]bool{}, home: t.TempDir(), containers: map[string][]map[string]any{}, insideDocker: map[string][]map[string]any{}}
	bin := filepath.Join(m.home, ".local", "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	stands := map[string]string{
		"vfox":    "#!/bin/sh\necho 'vfox version 1.1.0'\n",
		"wslpath": "#!/bin/sh\necho \"/mnt/c/translated\"\n",
	}
	if runtime.GOOS != "linux" {
		// The distributions and containers that this machine stands for run Linux.
		stands["uname"] = "#!/bin/sh\ncase $1 in -s) echo Linux ;; *) exec /usr/bin/uname \"$@\" ;; esac\n"
	}
	for name, script := range stands {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o700); err != nil { //nolint:gosec // Stand-ins.
			t.Fatal(err)
		}
	}
	return m
}

func (m *machine) host(os string) Host {
	return Host{Runner: m, OS: os, Environment: map[string]string{"SystemRoot": `C:\Windows`, "HOST_ONLY": "yes"}, Registered: func() bool { return len(m.distributions) > 0 }}
}

// inside is the environment of a process inside an environment.
func (m *machine) inside() map[string]string {
	return map[string]string{"HOME": m.home, "PATH": filepath.Join(m.home, ".local", "bin") + ":/usr/bin:/bin", "LANG": "C.UTF-8"}
}

// plan is what the machine does for a command: an output, or a command of this
// machine.
type plan struct {
	stdout, stderr string
	code           int
	local          []string
}

func (m *machine) plan(executable string, args []string, options core.ProcessOptions) (plan, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls = append(m.calls, executable+" "+strings.Join(args, " "))
	if options.Environment["HOST_ONLY"] != "yes" && executable != "sh" {
		m.t.Errorf("%s runs without the environment of the machine: %v", executable, options.Environment)
	}
	switch {
	case strings.HasSuffix(executable, `wsl.exe`):
		if options.Environment["WSL_UTF8"] != "1" {
			m.t.Errorf("wsl.exe without WSL_UTF8")
		}
		return m.wsl(args)
	case executable == "docker" || executable == "docker.exe":
		return m.docker(args, m.containers, m.contexts)
	default:
		return plan{}, &core.ProcessStartError{Executable: executable, Err: errors.New("no such program")}
	}
}

func (m *machine) lines(lines ...string) plan {
	text := strings.Join(lines, "\r\n") + "\r\n"
	if m.utf16 {
		var encoded strings.Builder
		encoded.WriteString("\xff\xfe")
		for _, unit := range utf16.Encode([]rune(text)) {
			encoded.Write(binary.LittleEndian.AppendUint16(nil, unit))
		}
		text = encoded.String()
	}
	return plan{stdout: text}
}

func (m *machine) wsl(args []string) (plan, error) {
	joined := strings.Join(args, " ")
	switch {
	case joined == "--list --quiet":
		return m.lines(m.distributions...), nil
	case joined == "--list --running --quiet":
		var running []string
		for _, name := range m.distributions {
			if m.running[name] {
				running = append(running, name)
			}
		}
		if len(running) == 0 {
			failed := m.lines("There are no running distributions.")
			failed.code = 1
			return failed, nil
		}
		return m.lines(running...), nil
	case len(args) > 3 && args[0] == "--distribution" && args[2] == "--exec":
		name := args[1]
		m.running[name] = true
		command := args[3:]
		// The docker of the distribution.
		if len(command) > 6 && command[0] == "sh" && command[6] == "docker" {
			containers := map[string][]map[string]any{"default": m.insideDocker[name]}
			inner, err := m.docker(command[7:], containers, []dockerContext{{Name: "default", DockerEndpoint: "unix:///var/run/docker.sock"}})
			if err != nil {
				return plan{}, err
			}
			if inner.local != nil {
				// docker exec: the wrapper in the distribution runs the one in the container.
				return plan{local: append(slices.Clone(command[:6]), inner.local...)}, nil
			}
			inner.stderr = marker + "1\n" + inner.stderr
			return inner, nil
		}
		return plan{local: command}, nil
	default:
		return plan{}, errors.New("unexpected arguments of wsl.exe: " + joined)
	}
}

func (m *machine) docker(args []string, containers map[string][]map[string]any, contexts []dockerContext) (plan, error) {
	dockerContextName := "default"
	if len(args) > 2 && args[0] == "--context" {
		dockerContextName, args = args[1], args[2:]
	}
	switch args[0] {
	case "context":
		var out strings.Builder
		for _, c := range contexts {
			line, _ := json.Marshal(c)
			out.Write(line)
			out.WriteByte('\n')
		}
		return plan{stdout: out.String()}, nil
	case "ps":
		if _, ok := containers[dockerContextName]; !ok {
			return plan{stderr: "Cannot connect to the Docker daemon", code: 1}, nil
		}
		var ids []string
		for _, c := range containers[dockerContextName] {
			ids = append(ids, c["Id"].(string))
		}
		return plan{stdout: strings.Join(ids, "\n")}, nil
	case "inspect":
		var found []map[string]any
		for _, c := range containers[dockerContextName] {
			if slices.Contains(args[3:], c["Id"].(string)) {
				found = append(found, c)
			}
		}
		out, _ := json.Marshal(found)
		return plan{stdout: string(out)}, nil
	case "exec":
		start := slices.Index(args, "sh")
		return plan{local: args[start:]}, nil
	case "start", "unpause":
		return plan{}, nil
	default:
		return plan{}, errors.New("unexpected arguments of docker: " + strings.Join(args, " "))
	}
}

// Run implements core.ProcessRunner.
func (m *machine) Run(executable string, args []string, options core.ProcessOptions) (core.ProcessOutput, error) {
	p, err := m.plan(executable, args, options)
	if err != nil {
		return core.ProcessOutput{}, err
	}
	if p.local != nil {
		return core.OsProcessRunner{}.Run("/usr/bin/env", p.local, core.ProcessOptions{WorkingDirectory: "/", Environment: m.inside(), Input: options.Input})
	}
	return core.ProcessOutput{Stdout: p.stdout, Stderr: p.stderr, ExitCode: p.code}, nil
}

// Start implements core.ProcessRunner.
func (m *machine) Start(executable string, args []string, options core.ProcessOptions, listener core.ProcessListener) (core.RunningProcess, error) {
	p, err := m.plan(executable, args, options)
	if err != nil {
		return nil, err
	}
	if p.local != nil {
		return core.OsProcessRunner{}.Start("/usr/bin/env", p.local, core.ProcessOptions{WorkingDirectory: "/", Environment: m.inside(), Input: options.Input}, listener)
	}
	listener.Stdout([]byte(p.stdout))
	listener.Stderr([]byte(p.stderr))
	return finished(p.code), nil
}

// finished is a process that has ended.
type finished int

func (f finished) Wait() int { return int(f) }
func (finished) Kill()       {}

// stop stops a distribution.
func (m *machine) stop(name string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.running, name)
}

func (m *machine) called(prefix string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var found []string
	for _, call := range m.calls {
		if strings.Contains(call, prefix) {
			found = append(found, call)
		}
	}
	return found
}

func devContainer(id, folder, status string, extra map[string]any) map[string]any {
	c := map[string]any{
		"Id":      id,
		"Created": "2026-11-29T10:00:00.5Z",
		"State":   map[string]any{"Status": status, "Running": status == "running" || status == "paused", "Paused": status == "paused"},
		"Config": map[string]any{
			"Image": "vsc-" + id, "User": "root",
			"Labels": map[string]string{labelFolder: folder, labelConfig: folder + "/.devcontainer/devcontainer.json"},
		},
		"Mounts": []map[string]string{{"Source": folder, "Destination": "/workspaces/" + baseName(folder)}},
	}
	for key, value := range extra {
		c[key] = value
	}
	return c
}

func TestWSLDiscovery(t *testing.T) {
	for _, old := range []bool{false, true} {
		m := newMachine(t)
		m.utf16 = old
		m.distributions = []string{"Ubuntu", "docker-desktop", "Debian 测试", "Rancher-Desktop"}
		m.running["Ubuntu"] = true
		found, failures := Discover(context.Background(), m.host("windows"))
		if len(failures) != 0 {
			t.Fatal(failures)
		}
		var infos []Info
		for _, e := range found {
			infos = append(infos, e.Info())
		}
		want := []Info{
			{ID: "wsl:Ubuntu", Kind: KindWSL, Name: "Ubuntu", Running: true},
			{ID: "wsl:Debian 测试", Kind: KindWSL, Name: "Debian 测试"},
		}
		if !reflect.DeepEqual(infos, want) {
			t.Errorf("old %v: %+v", old, infos)
		}
		// A stopped distribution stays stopped.
		if _, err := found[1].Connect(context.Background()); !errors.Is(err, ErrNotRunning) {
			t.Errorf("got %v", err)
		}
		if calls := m.called("Debian 测试 --exec"); len(calls) != 0 {
			t.Errorf("started: %q", calls)
		}
		if err := found[1].Start(context.Background()); err != nil {
			t.Fatal(err)
		}
		if calls := m.called("--distribution Debian 测试 --exec true"); len(calls) != 1 {
			t.Errorf("calls %q", calls)
		}
	}
}

// A distribution that WSL stopped after the application connected to it is not
// started again by the commands that follow, unless the user started it.
func TestACommandDoesNotStartADistributionThatStopped(t *testing.T) {
	trust := trustRunning
	trustRunning = 0
	t.Cleanup(func() { trustRunning = trust })
	m := newMachine(t)
	m.distributions = []string{"Ubuntu"}
	m.running["Ubuntu"] = true
	found, failures := Discover(context.Background(), m.host("windows"))
	if len(failures) != 0 || len(found) != 1 {
		t.Fatal(found, failures)
	}
	connection, err := found[0].Connect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := connection.Runner.Run("true", nil, core.ProcessOptions{}); err != nil {
		t.Fatal(err)
	}
	m.stop("Ubuntu")
	before := len(m.called("Ubuntu --exec"))
	if _, err := connection.Runner.Run("true", nil, core.ProcessOptions{}); !errors.Is(err, ErrNotRunning) {
		t.Errorf("run: %v", err)
	}
	if _, err := connection.Runner.Start("true", nil, core.ProcessOptions{}, discard{}); !errors.Is(err, ErrNotRunning) {
		t.Errorf("start: %v", err)
	}
	if connection.Files.IsDir("/") {
		t.Error("a folder of a stopped distribution was looked for")
	}
	if after := len(m.called("Ubuntu --exec")); after != before {
		t.Errorf("a command reached the stopped distribution: %q", m.called("Ubuntu --exec"))
	}
	Keep(found[0])
	if _, err := connection.Runner.Run("true", nil, core.ProcessOptions{}); err != nil {
		t.Errorf("a distribution that the user started: %v", err)
	}
}

// Without a distribution registered, wsl.exe is not run: it would offer to
// install WSL. Elsewhere than on Windows, it is never run.
func TestNoWSLWithoutADistribution(t *testing.T) {
	m := newMachine(t)
	if found, failures := Discover(context.Background(), m.host("windows")); len(found) != 0 || len(failures) != 0 {
		t.Errorf("%v %v", found, failures)
	}
	m.distributions = []string{"Ubuntu"}
	Discover(context.Background(), m.host("linux"))
	if calls := m.called("wsl.exe"); len(calls) != 0 {
		t.Errorf("calls %q", calls)
	}
}

func TestWSLConnection(t *testing.T) {
	m := newMachine(t)
	m.distributions = []string{"Ubuntu"}
	m.running["Ubuntu"] = true
	found, _ := Discover(context.Background(), m.host("windows"))
	connection, err := found[0].Connect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if connection.Platform.OS != "linux" || connection.Executable != filepath.Join(m.home, ".local", "bin", "vfox") || connection.Directory != m.home {
		t.Errorf("%+v", connection)
	}
	output, err := connection.Runner.Run(connection.Executable, nil, core.ProcessOptions{Environment: connection.Environment})
	if err != nil || output.Stdout != "vfox version 1.1.0\n" {
		t.Errorf("%q %v", output.Stdout, err)
	}
	for windows, want := range map[string]string{
		`\\wsl.localhost\Ubuntu\home\me\project`: "/home/me/project",
		`\\WSL$\ubuntu\tmp\`:                     "/tmp",
		`\\wsl.localhost\Ubuntu`:                 "/",
		`C:\Users\me\project`:                    "/mnt/c/translated",
		`\\wsl.localhost\Debian\home`:            "",
		`\\server\share`:                         "",
	} {
		got, ok := connection.TargetPath(context.Background(), windows)
		if got != want || ok != (want != "") {
			t.Errorf("%s: %q %v", windows, got, ok)
		}
	}
}

func TestContainerDiscovery(t *testing.T) {
	m := newMachine(t)
	m.contexts = []dockerContext{
		{Name: "default", DockerEndpoint: "unix:///var/run/docker.sock"},
		{Name: "same", DockerEndpoint: "unix:///var/run/docker.sock"},
		{Name: "remote", DockerEndpoint: "ssh://me@server"},
		{Name: "rootless", DockerEndpoint: "unix:///run/user/1000/docker.sock"},
		{Name: "down", DockerEndpoint: "npipe:////./pipe/down"},
	}
	old := devContainer("111111111111aaaa", "/home/me/zeta", "exited", map[string]any{"Created": "2026-11-28T10:00:00Z"})
	m.containers["default"] = []map[string]any{old, devContainer("222222222222bbbb", "/home/me/zeta", "exited", map[string]any{"Created": "2026-11-28T10:00:00.1Z"})}
	m.containers["rootless"] = []map[string]any{
		devContainer("333333333333cccc", `C:\code\alpha`, "paused", nil),
		devContainer("444444444444dddd", "/home/me/beta", "running", nil),
		devContainer("555555555555eeee", "/home/me/beta", "exited", map[string]any{"Created": "2026-11-30T10:00:00Z"}),
	}
	found, failures := Discover(context.Background(), m.host("linux"))
	if len(failures) != 0 {
		t.Fatal(failures)
	}
	var names []string
	var ids []string
	for _, e := range found {
		info := e.Info()
		names = append(names, info.Name+" "+info.Detail+" "+map[bool]string{true: "running", false: "stopped"}[info.Running])
		ids = append(ids, info.ID)
		if info.Kind != KindContainer || !strings.HasPrefix(info.ID, "container:") || len(info.ID) != len("container:")+12 {
			t.Errorf("info %+v", info)
		}
	}
	want := []string{"alpha vsc-333333333333cccc stopped", "beta vsc-444444444444dddd running", "zeta vsc-222222222222bbbb stopped"}
	if !reflect.DeepEqual(names, want) {
		t.Errorf("%q", names)
	}
	if calls := m.called("--context remote"); len(calls) != 0 {
		t.Errorf("a server was looked at: %q", calls)
	}
	// The ID is of the project, not of the container.
	m.containers["default"] = []map[string]any{devContainer("999999999999ffff", "/home/me/zeta", "exited", nil)}
	again, _ := Discover(context.Background(), m.host("linux"))
	if again[2].Info().ID != ids[2] {
		t.Errorf("zeta %s, was %s", again[2].Info().ID, ids[2])
	}
	// A paused container is unpaused, a stopped one started.
	if err := found[0].Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := found[2].Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(m.called("--context rootless unpause 333333333333cccc")) != 1 || len(m.called("--context default start 222222222222bbbb")) != 1 {
		t.Errorf("calls %q", m.called("start"))
	}
	if _, err := found[0].Connect(context.Background()); !errors.Is(err, ErrNotRunning) {
		t.Errorf("a paused container: %v", err)
	}
}

func TestContainerConnection(t *testing.T) {
	m := newMachine(t)
	m.contexts = []dockerContext{{Name: "default", DockerEndpoint: "unix:///var/run/docker.sock"}}
	m.containers["default"] = []map[string]any{devContainer("123456789abcdef0", "/home/me/project", "running", map[string]any{
		"Config": map[string]any{
			"Image": "vsc-project", "User": "root",
			"Labels": map[string]string{labelFolder: "/home/me/project", labelMetadata: `[
				{"containerUser": "other"},
				{"remoteUser": "vscode", "remoteEnv": {"LANG": null, "EXTRA": "${containerEnv:HOME}:${localEnv:HOST_ONLY:no}:${containerEnv:UNSET:fallback}"}},
				{"remoteEnv": {"WHERE": "${containerWorkspaceFolder}/${localWorkspaceFolderBasename} ${unknownThing}"}}
			]`},
		},
	})}
	found, failures := Discover(context.Background(), m.host("linux"))
	if len(found) != 1 || len(failures) != 0 {
		t.Fatal(found, failures)
	}
	connection, err := found[0].Connect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if connection.Directory != "/workspaces/project" || connection.Workspace != connection.Directory || connection.Executable == "" {
		t.Errorf("%+v", connection)
	}
	environment := connection.Environment
	if _, ok := environment["LANG"]; ok || environment["EXTRA"] != m.home+":yes:fallback" || environment["WHERE"] != "/workspaces/project/project ${unknownThing}" {
		t.Errorf("environment %v", environment)
	}
	for _, call := range m.called(" exec ") {
		if !strings.Contains(call, "--context default exec --interactive --workdir / --user vscode 123456789abcdef0 sh -c ") {
			t.Errorf("call %q", call)
		}
	}
	output, err := connection.Runner.Run("sh", []string{"-c", `echo "$EXTRA ${LANG-unset}"`}, core.ProcessOptions{Environment: environment})
	if err != nil || output.Stdout != m.home+":yes:fallback unset\n" {
		t.Errorf("%q %v", output.Stdout, err)
	}
	for local, want := range map[string]string{"/home/me/project": "/workspaces/project", "/home/me/project/src/": "/workspaces/project/src", "/home/me/projects": ""} {
		if got, ok := connection.TargetPath(context.Background(), local); got != want || ok != (want != "") {
			t.Errorf("%s: %q %v", local, got, ok)
		}
	}
}

// A folder that the user chooses on Windows is found in a container whose mounts
// name it in another case, and in a container of a distribution as the
// distribution names it.
func TestTheChosenFolderIsFoundInContainers(t *testing.T) {
	m := newMachine(t)
	m.distributions = []string{"Ubuntu"}
	m.running["Ubuntu"] = true
	m.contexts = []dockerContext{{Name: "desktop-linux", DockerEndpoint: "npipe:////./pipe/dockerDesktopLinuxEngine"}}
	m.containers["desktop-linux"] = []map[string]any{devContainer("aaaaaaaaaaaa1111", `c:\Code\shared`, "running", nil)}
	m.insideDocker["Ubuntu"] = []map[string]any{devContainer("bbbbbbbbbbbb2222", "/home/me/own", "running", nil)}
	found, failures := Discover(context.Background(), m.host("windows"))
	if len(failures) != 0 {
		t.Fatal(failures)
	}
	for _, e := range found {
		if e.Info().Kind != KindContainer {
			continue
		}
		connection, err := e.Connect(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		chosen := map[string]string{
			`C:\code\shared`:     "/workspaces/shared",
			`C:\code\Shared\src`: "/workspaces/shared/src",
			`C:\code\sharedx`:    "",
		}
		if e.Info().Via == "Ubuntu" {
			// wslpath stands for /mnt/c/translated, which the container does not see.
			chosen = map[string]string{
				`\\wsl.localhost\Ubuntu\home\me\own\src`: "/workspaces/own/src",
				`\\wsl.localhost\Ubuntu\home\me\Own`:     "",
				`C:\Users\me`:                            "",
			}
		}
		for local, want := range chosen {
			if got, ok := connection.TargetPath(context.Background(), local); got != want || ok != (want != "") {
				t.Errorf("%s in %s: %q %v, want %q", local, e.Info().Name, got, ok, want)
			}
		}
	}
}

// The containers of the docker of a distribution are listed once, and those that
// the docker of the machine sees too belong to it.
func TestContainersOfDistributions(t *testing.T) {
	m := newMachine(t)
	m.distributions = []string{"Ubuntu", "Stopped"}
	m.running["Ubuntu"] = true
	m.contexts = []dockerContext{{Name: "desktop-linux", DockerEndpoint: "npipe:////./pipe/dockerDesktopLinuxEngine"}}
	shared := devContainer("aaaaaaaaaaaa1111", `C:\code\shared`, "running", nil)
	m.containers["desktop-linux"] = []map[string]any{shared}
	m.insideDocker["Ubuntu"] = []map[string]any{shared, devContainer("bbbbbbbbbbbb2222", "/home/me/own", "running", nil)}
	found, failures := Discover(context.Background(), m.host("windows"))
	if len(failures) != 0 {
		t.Fatal(failures)
	}
	var details []string
	for _, e := range found {
		details = append(details, e.Info().Name+" "+e.Info().Detail)
		if via := e.Info().Via; (e.Info().Name == "own") != (via == "Ubuntu") {
			t.Errorf("%s: via %q", e.Info().Name, via)
		}
	}
	want := []string{"Ubuntu ", "Stopped ", "shared vsc-aaaaaaaaaaaa1111", "own Ubuntu · vsc-bbbbbbbbbbbb2222"}
	if !reflect.DeepEqual(details, want) {
		t.Errorf("%q", details)
	}
}

func TestMetadata(t *testing.T) {
	for label, user := range map[string]string{
		``: "", `{"remoteUser": "me"}`: "me", `[{"containerUser": "a"}, {"containerUser": "b"}]`: "b",
		`[{"remoteUser": "r"}, {"containerUser": "c"}]`: "r", `[1, {"remoteUser": "x"}]`: "x", `not json`: "",
	} {
		if got := parseMetadata(label).user(); got != user {
			t.Errorf("%q: %q", label, got)
		}
	}
}
