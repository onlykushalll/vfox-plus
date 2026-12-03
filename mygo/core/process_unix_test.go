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

package core_test

import (
	"strings"
	"testing"

	core "github.com/version-fox/vfox-plus/mygo/core"
)

// A child in a session of its own leads a group of processes of its own, apart
// from that of the application and without its terminal.
func TestAChildInASessionOfItsOwn(t *testing.T) {
	for _, own := range []bool{false, true} {
		options := testOptions
		options.NewSession = own
		said := &collector{}
		process, err := core.OsProcessRunner{}.Start("/bin/sh", []string{"-c", `echo "$$ $(ps -o pgid= -p $$)"`}, options, said)
		if err != nil {
			t.Fatal(err)
		}
		code := process.Wait()
		out, errs := said.output()
		if fields := strings.Fields(out); code != 0 || len(fields) != 2 || (fields[0] == fields[1]) != own {
			t.Errorf("NewSession %t: exit %d, %q %q", own, code, out, errs)
		}
	}
}
