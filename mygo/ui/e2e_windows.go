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

//go:build e2e && windows

package ui

// closeOnSignal does nothing on Windows: the tools that close the window by a signal
// measure memory through /proc, which Windows has not.
func (a *App) closeOnSignal() {}

// profileHeapOnSignal is not supported on Windows; the memory measurement that
// requests it runs on Linux.
func (a *App) profileHeapOnSignal() {}
