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

//go:build e2e

package main

import "cmp"

// vfoxReleases is the address that VFOX_PLUS_E2E_VFOX_RELEASES names, where the
// scenarios and the pictures serve releases of vfox of their own; without it,
// an address where nothing answers, so that the end-to-end build never downloads
// vfox from the network.
func vfoxReleases(environment map[string]string) string {
	return cmp.Or(environment["VFOX_PLUS_E2E_VFOX_RELEASES"], "http://127.0.0.1:9/releases/latest")
}
