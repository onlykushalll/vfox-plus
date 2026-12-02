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

//go:build e2e && !windows

package ui

import (
	"errors"
	"log"
	"os"
	"os/signal"
	"runtime"
	"runtime/pprof"
	"syscall"
)

// closeOnSignal closes the window when the process gets SIGUSR1, which is how the tools
// of the end-to-end tests do what the user does with the close button.
func (a *App) closeOnSignal() {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGUSR1)
	go func() {
		for range signals {
			a.closeWindow()
		}
	}()
}

// profileHeapOnSignal writes a post-GC Go heap profile for the opt-in memory
// diagnostic of vfxtool. It runs only in the end-to-end build, after the memory
// readings have been taken, and never in a release application.
func (a *App) profileHeapOnSignal() {
	path := a.environment["VFOX_PLUS_E2E_HEAP_PROFILE"]
	if path == "" {
		return
	}
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGUSR2)
	go func() {
		for range signals {
			runtime.GC()
			temporary := path + ".tmp"
			file, err := os.OpenFile(temporary, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600) //nolint:gosec // The path comes from the opt-in e2e profiling output.
			if err != nil {
				log.Printf("e2e: cannot write heap profile to %s: %v", path, err)
				continue
			}
			writeErr := pprof.WriteHeapProfile(file)
			closeErr := file.Close()
			if err := errors.Join(writeErr, closeErr); err != nil {
				_ = os.Remove(temporary)
				log.Printf("e2e: cannot write heap profile to %s: %v", path, err)
				continue
			}
			if err := os.Rename(temporary, path); err != nil {
				_ = os.Remove(temporary)
				log.Printf("e2e: cannot save heap profile to %s: %v", path, err)
			}
		}
	}()
}
