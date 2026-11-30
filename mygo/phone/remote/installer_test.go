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

import (
	"context"
	"crypto/tls"
	"errors"
	"net/url"
	"runtime"
	"testing"
	"time"

	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/internal/fakemachine"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/pair"
	"github.com/version-fox/vfox-plus/mygo/state"
)

// startInstallingServer starts a desktop server of a machine of Linux whose home
// is home, which looks for the releases of vfox at releases.
func startInstallingServer(t *testing.T, home, releases string) *testServer {
	t.Helper()
	certFile, keyFile, fingerprint, err := pair.EnsureServerCert(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	pairOfFiles, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		t.Fatal(err)
	}
	workspace := state.NewWorkspace(state.WorkspaceOptions{
		Runner: testsupport.FixtureRunner(), SettingsStore: settings.NewMemorySettingsStore(settings.DefaultSettings()),
		Environment: map[string]string{"HOME": home}, OS: "linux", FindInstalls: fakemachine.None, VfoxReleases: releases,
	})
	t.Cleanup(workspace.Dispose)
	workspace.Start()
	control := &fakeControl{}
	server, err := pair.NewServer(pair.Options{
		Workspace: workspace, TLSCertFile: certFile, TLSKeyFile: keyFile, Control: control,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Close() })
	base, err := url.Parse(server.BaseURL())
	if err != nil {
		t.Fatal(err)
	}
	return &testServer{server: server, base: base, fingerprint: fingerprint, certificate: pairOfFiles.Certificate[0], control: control}
}

// The computer plans an install of vfox, installs the release that it planned
// and no other, tells of it, and answers each step as the client reads it.
func TestTheComputerInstallsTheReleaseOfVfoxThatItPlanned(t *testing.T) {
	releases := testsupport.VfoxReleases(t, runtime.GOARCH, []byte("#!/bin/sh\n"), nil)
	home := t.TempDir()
	s := startInstallingServer(t, home, releases.URL+"/latest")
	client, rec := s.paired(t)
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	told := make(chan string, 1)
	streamed := make(chan struct{})
	listening, stop := context.WithCancel(ctx)
	go func() {
		defer close(streamed)
		_ = client.Events(listening, func(kind, _ string) {
			if kind == EventHello || kind == EventInstaller {
				select {
				case told <- kind:
				case <-listening.Done():
				}
			}
		})
	}()
	defer func() {
		stop()
		<-streamed
	}()
	if kind := <-told; kind != EventHello {
		t.Fatalf("the stream opens with %q", kind)
	}

	read := func(first func(context.Context) (Installer, error), phase string) Installer {
		t.Helper()
		installer, err := first(ctx)
		for err == nil && installer.Phase != phase && installer.Phase != InstallFailed {
			select {
			case <-told:
			case <-time.After(10 * time.Millisecond):
			}
			installer, err = client.Installer(ctx)
		}
		if err != nil || installer.Phase != phase {
			t.Fatalf("waiting for %s: %+v, %v", phase, installer, err)
		}
		strictly[Installer](t, rec)
		return installer
	}
	if installs, err := client.InstallsVfox(ctx); !installs || err != nil {
		t.Errorf("whether the computer installs vfox: %v, %v", installs, err)
	}
	if installs, err := client.In("container:none").InstallsVfox(ctx); installs || err != nil {
		t.Errorf("an environment that is not listed: %v, %v", installs, err)
	}
	planned := read(client.Installer, InstallPlanned)
	if planned.Plan == nil || planned.Plan.Version != "1.1.0" || planned.Plan.Path != home+"/.local/bin/vfox" || planned.Plan.Replaces {
		t.Fatalf("the plan is %+v", planned.Plan)
	}
	if _, err := client.InstallVfox(ctx, "1.0.0"); !errors.Is(err, ErrConflict) {
		t.Errorf("installing a release that was not planned: %v, want ErrConflict", err)
	}
	if _, err := client.InstallVfox(ctx, "1.1.0"); err != nil {
		t.Fatal(err)
	}
	strictly[Installer](t, rec)
	if done := read(client.Installer, InstallDone); done.Vfox.Availability != AvailabilityReady || done.Plan.Version != "1.1.0" {
		t.Errorf("after the install: %+v", done)
	}
	if again := read(client.ReplanInstaller, InstallPlanned); !again.Plan.Replaces {
		t.Errorf("the plan after the install replaces nothing: %+v", again.Plan)
	}
	if _, err := client.In("container:none").Installer(ctx); !errors.Is(err, ErrNotFound) {
		t.Errorf("the installer of an environment that is not listed: %v, want ErrNotFound", err)
	}
}
