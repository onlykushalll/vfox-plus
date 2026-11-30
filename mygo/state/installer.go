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

// Installing vfox in an environment that has none, or one that is too old or
// broken (see package vfoxinstall and
// docs/en/dev/vfox-cli-contract.md#installing-vfox).

package state

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/core/update"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/core/vfoxinstall"
)

// InstallPhase is where installing vfox stands.
type InstallPhase string

// The phases.
const (
	// InstallIdle: nothing is planned.
	InstallIdle InstallPhase = "idle"
	// InstallPlanning: the latest release is looked for.
	InstallPlanning InstallPhase = "planning"
	// InstallPlanned: the plan says what would be installed, and waits for the
	// person.
	InstallPlanned InstallPhase = "planned"
	// InstallDownloading: the release is downloaded and checked.
	InstallDownloading InstallPhase = "downloading"
	// InstallWriting: vfox is written into the environment, and checked there.
	InstallWriting InstallPhase = "writing"
	// InstallDone: vfox is installed, and the environment checked it.
	InstallDone InstallPhase = "done"
	// InstallFailed: planning or installing failed (see InstallState.Err).
	InstallFailed InstallPhase = "failed"
)

// Busy reports whether work runs.
func (p InstallPhase) Busy() bool {
	return p == InstallPlanning || p == InstallDownloading || p == InstallWriting
}

// InstallPlan is what installing vfox in an environment would do.
type InstallPlan struct {
	// Version is that of the release, and Page its page on GitHub.
	Version, Page string
	// Path is where vfox goes in the environment, and Replaces whether a file is
	// there already.
	Path     string
	Replaces bool
	// Commands are the ways to install vfox with a package manager of the
	// environment instead.
	Commands []vfoxinstall.Command

	directory, goos string
	release         vfoxinstall.Release
}

// InstallState is where installing vfox in an environment stands.
type InstallState struct {
	Phase InstallPhase
	// Plan is what is installed, once known.
	Plan *InstallPlan
	// Progress is the part of the release downloaded, from 0 to 1, and -1 where
	// its size is not known.
	Progress float64
	// Err is why planning or installing failed.
	Err error
}

// planLife is how long a plan is shown before another release may be looked for.
const planLife = 10 * time.Minute

// VfoxInstaller installs vfox in an environment: it plans from the latest
// release, then installs what it planned once asked. Its listeners are told when
// State changes.
type VfoxInstaller struct {
	Notifier
	model *EnvModel

	mu      sync.Mutex
	state   InstallState
	planned time.Time
	// done closes when the work that runs ends.
	done chan struct{}
}

func newVfoxInstaller(model *EnvModel) *VfoxInstaller {
	return &VfoxInstaller{model: model, state: InstallState{Phase: InstallIdle}}
}

// State returns where installing stands.
func (i *VfoxInstaller) State() InstallState {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.state
}

// Plan looks for the latest release and what installing it would do, in the
// background, unless that is known from a moment ago or work runs; again looks
// anew, and alone looks past a failure: a client reads the state again after each
// change, and would never be told of a failure that every read looked past, which
// it would have looked for without end. The result closes once the work ends.
func (i *VfoxInstaller) Plan(again bool) <-chan struct{} {
	return i.start(func(current InstallState, planned time.Time) (InstallState, bool) {
		wanted := again || current.Phase == InstallIdle || current.Phase == InstallPlanned && time.Since(planned) > planLife
		return InstallState{Phase: InstallPlanning}, wanted && !current.Phase.Busy()
	}, func(ctx context.Context) {
		plan, err := i.plan(ctx)
		if err != nil {
			i.set(InstallState{Phase: InstallFailed, Err: err})
			return
		}
		i.mu.Lock()
		i.planned = time.Now()
		i.mu.Unlock()
		i.set(InstallState{Phase: InstallPlanned, Plan: plan})
	})
}

// ErrNotPlanned reports an install that was not planned, or whose plan is of
// another release.
var ErrNotPlanned = errors.New("the release to install is not the one that was planned: look for it again")

// Install installs the release of the plan, which must be of version, in the
// background. The result closes once the work ends.
func (i *VfoxInstaller) Install(version string) (<-chan struct{}, error) {
	var plan *InstallPlan
	var refusal error
	done := i.start(func(current InstallState, _ time.Time) (InstallState, bool) {
		switch {
		case current.Phase == InstallDownloading || current.Phase == InstallWriting:
			refusal = errors.New("vfox is being installed already")
		case current.Plan == nil || current.Plan.Version != version || current.Phase != InstallPlanned && current.Phase != InstallFailed:
			// Such as while the latest release is looked for again.
			refusal = ErrNotPlanned
		default:
			plan = current.Plan
			return InstallState{Phase: InstallDownloading, Plan: plan, Progress: -1}, true
		}
		return current, false
	}, func(ctx context.Context) {
		if err := i.install(ctx, plan); err != nil {
			i.set(InstallState{Phase: InstallFailed, Plan: plan, Err: err})
			return
		}
		i.set(InstallState{Phase: InstallDone, Plan: plan, Progress: 1})
	})
	if refusal != nil {
		return nil, refusal
	}
	return done, nil
}

// start runs work in the background, in the state that next makes of the one that
// there is, which it takes with the state, unless next declines, as it does while
// work runs. The result closes once the work that runs ends.
func (i *VfoxInstaller) start(next func(InstallState, time.Time) (InstallState, bool), work func(context.Context)) <-chan struct{} {
	i.mu.Lock()
	wanted, ok := next(i.state, i.planned)
	if !ok {
		done, busy := i.done, i.state.Phase.Busy()
		i.mu.Unlock()
		if busy {
			return done
		}
		return closed()
	}
	done := make(chan struct{})
	i.state, i.done = wanted, done
	i.mu.Unlock()
	i.NotifyListeners()
	go func() {
		defer close(done)
		work(i.model.workspace.context)
	}()
	return done
}

func (i *VfoxInstaller) set(state InstallState) {
	i.mu.Lock()
	i.state = state
	i.mu.Unlock()
	i.NotifyListeners()
}

// machine is the machine of the environment: its operating system and
// architecture, and the environment of its processes.
func (i *VfoxInstaller) machine() (goos, goarch string, environment map[string]string, connection *env.Connection, err error) {
	m := i.model
	if m.Local() {
		goos = m.workspace.options.OS
		if goos == "" {
			goos = runtime.GOOS
		}
		return goos, runtime.GOARCH, m.workspace.options.Environment, nil, nil
	}
	connection = m.Vfox.Connection()
	if connection == nil {
		return "", "", nil, nil, &env.UnreachableError{Message: "The environment is not connected."}
	}
	return connection.Platform.OS, connection.Platform.Arch, connection.Environment, connection, nil
}

func (i *VfoxInstaller) client() *http.Client {
	if client := i.model.workspace.options.HTTPClient; client != nil {
		return client
	}
	return http.DefaultClient
}

// plan looks for the latest release and where it would go.
func (i *VfoxInstaller) plan(ctx context.Context) (*InstallPlan, error) {
	goos, goarch, environment, connection, err := i.machine()
	if err != nil {
		return nil, err
	}
	directory, err := vfoxinstall.Directory(goos, environment)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	latest := i.model.workspace.options.VfoxReleases
	if latest == "" {
		latest = vfoxinstall.LatestAPI
	}
	release, err := update.Check(ctx, i.client(), latest)
	if err != nil {
		return nil, fmt.Errorf("looking for the latest release of vfox: %w", err)
	}
	picked, err := vfoxinstall.Pick(release, goos, goarch)
	if err != nil {
		return nil, err
	}
	separator := "/"
	if goos == "windows" {
		separator = `\`
	}
	plan := &InstallPlan{
		Version: picked.Version, Page: picked.Page, Path: directory + separator + vfox.ExecutableName(goos),
		directory: directory, goos: goos, release: picked,
	}
	has := map[string]bool{}
	searched := withHomebrew(goos, environment)
	if connection == nil {
		for _, command := range vfox.FindCommands(goos, searched, vfoxinstall.Programs(goos), nil) {
			has[command.Name] = true
		}
		_, err := os.Stat(plan.Path)
		plan.Replaces = !errors.Is(err, fs.ErrNotExist)
	} else {
		found, err := env.FindCommands(ctx, connection, searched, vfoxinstall.Programs(goos))
		if err != nil {
			return nil, err
		}
		for _, command := range found {
			has[command.Name] = true
		}
		output, err := connection.Runner.Run("sh", []string{"-c", `[ -e "$1" ] && echo there; true`, "vfox-plus", plan.Path},
			core.ProcessOptions{WorkingDirectory: "/", Environment: connection.Environment})
		if err != nil {
			return nil, err
		}
		plan.Replaces = strings.TrimSpace(output.Stdout) == "there"
	}
	plan.Commands = vfoxinstall.Commands(goos, func(program string) bool { return has[program] })
	return plan, nil
}

// withHomebrew is environment with the folders that Homebrew installs into at the
// end of its PATH, which an application that a Mac's desktop started and the
// commands of an SSH session often leave out.
func withHomebrew(goos string, environment map[string]string) map[string]string {
	var folders string
	switch goos {
	case "darwin":
		folders = "/opt/homebrew/bin:/usr/local/bin"
	case "linux":
		folders = "/home/linuxbrew/.linuxbrew/bin"
	default:
		return environment
	}
	searched := maps.Clone(environment)
	if searched == nil {
		searched = map[string]string{}
	}
	searched["PATH"] = strings.TrimPrefix(environment["PATH"]+":"+folders, ":")
	return searched
}

// install downloads the release of plan, writes vfox where it goes and has the
// environment use it.
func (i *VfoxInstaller) install(ctx context.Context, plan *InstallPlan) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	temporary, err := os.MkdirTemp("", "vfox-plus-install-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(temporary) }()
	mirror := i.model.Settings.Settings().UpdateMirror
	var shown float64
	archive, err := update.Download(ctx, i.client(), plan.release.Asset, mirror, temporary, func(progress float64) {
		// Told often enough to move, and no more.
		if progress >= 0 && progress < 1 && progress-shown < 0.01 && progress >= shown {
			return
		}
		shown = progress
		i.set(InstallState{Phase: InstallDownloading, Plan: plan, Progress: progress})
	})
	if err != nil {
		return err
	}
	program, err := vfoxinstall.Extract(archive, plan.goos)
	if err != nil {
		return err
	}
	i.set(InstallState{Phase: InstallWriting, Plan: plan, Progress: 1})
	m := i.model
	if m.Local() {
		err = writeProgram(ctx, m.workspace.options.Runner, plan.Path, program)
	} else {
		connection := m.Vfox.Connection()
		if connection == nil {
			return &env.UnreachableError{Message: "The environment is not connected."}
		}
		_, err = env.InstallProgram(ctx, connection, plan.directory, vfox.ExecutableName(plan.goos), program)
	}
	if err != nil {
		return fmt.Errorf("installing vfox into %s: %w", plan.Path, err)
	}
	i.use(plan.Path)
	if availability := m.Vfox.Availability(); availability != VfoxReady {
		reason := m.Vfox.Error()
		if reason == nil {
			reason = errors.New(string(availability))
		}
		return fmt.Errorf("vfox %s is installed, but cannot be used: %w", plan.Version, reason)
	}
	return nil
}

// use has the environment run the vfox at path, the one that was installed: it
// forgets an executable that the person chose, and chooses path where the
// environment would find another vfox before it.
func (i *VfoxInstaller) use(path string) {
	m := i.model
	choose := func(executable string) {
		m.UpdatePreference(func(current settings.EnvironmentSettings) settings.EnvironmentSettings {
			current.VfoxExecutable = executable
			return current
		})
	}
	check := func() {
		if m.Local() {
			m.Vfox.Apply(m.Preference())
			return
		}
		m.Vfox.Configure(m.Preference())
		m.Vfox.Check()
	}
	if chosen := m.Preference().VfoxExecutable; chosen != "" && chosen != path {
		choose("")
	}
	check()
	if executable, _ := m.Vfox.Executable(); executable != path {
		choose(path)
		check()
	}
}

// writeProgram writes content as the program at path on the machine of the
// application: into a new file beside it first, which replaces it once it runs
// `--version`.
func writeProgram(ctx context.Context, runner core.ProcessRunner, path string, content []byte) error {
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o755); err != nil { //nolint:gosec // A folder of programs of the user.
		return err
	}
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		return fmt.Errorf("%s is a folder", path)
	}
	extension := filepath.Ext(path)
	file, err := os.CreateTemp(directory, ".vfox-plus-*"+extension)
	if err != nil {
		return err
	}
	temporary := file.Name()
	defer func() { _ = os.Remove(temporary) }()
	_, err = file.Write(content)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err := os.Chmod(temporary, 0o755); err != nil { //nolint:gosec // A program of the user.
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	output, err := runner.Run(temporary, []string{"--version"}, core.ProcessOptions{WorkingDirectory: directory})
	var start *core.ProcessStartError
	switch {
	case errors.As(err, &start), errors.Is(err, exec.ErrNotFound):
		return fmt.Errorf("the program does not run on this machine: %w", err)
	case err != nil:
		return err
	case output.ExitCode != 0:
		return fmt.Errorf("the program does not run on this machine: exit code %d", output.ExitCode)
	}
	if err := os.Rename(temporary, path); err != nil {
		return fmt.Errorf("replacing %s, which may be running: %w", path, err)
	}
	return nil
}
