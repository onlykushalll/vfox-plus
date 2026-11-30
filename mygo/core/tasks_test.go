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

package core_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/version-fox/vfox-plus/mygo/core"
)

func TestTasksAreListedAsTheyRun(t *testing.T) {
	// The newest first, as the queue lists them: each a status and its number.
	status := func(task string) string { name, _, _ := strings.Cut(task, " "); return name }
	newest := []string{"queued 8", "running 7", "failed 6", "queued 5", "queued 4", "succeeded 3", "running 2", "queued 1"}
	want := []string{"running 7", "running 2", "queued 1", "queued 4", "queued 5", "queued 8", "failed 6", "succeeded 3"}
	if got := core.OrderTasks(newest, status); !slices.Equal(got, want) {
		t.Errorf("%v", got)
	}
	listed, more := core.AtWork(newest, status)
	if want := []string{"running 7", "running 2", "queued 1", "queued 4"}; !slices.Equal(listed, want) || more != 2 {
		t.Errorf("%v and %d more", listed, more)
	}
	// One more is listed rather than counted.
	listed, more = core.AtWork(newest[1:], status)
	if want := []string{"running 7", "running 2", "queued 1", "queued 4", "queued 5"}; !slices.Equal(listed, want) || more != 0 {
		t.Errorf("%v and %d more", listed, more)
	}
	if listed, more := core.AtWork(newest[5:6], status); len(listed) != 0 || more != 0 {
		t.Errorf("%v and %d more", listed, more)
	}
	// Each line counts its own: the odd numbers wait in one, the even in another.
	line := func(task string) string { return task[len(task)-1:] }
	odd := func(task string) string {
		if (line(task)[0]-'0')%2 == 1 {
			return "odd"
		}
		return "even"
	}
	places := core.WaitingPlaces(core.OrderTasks(newest, status), status, odd, line)
	if want := map[string]int{"1": 1, "4": 1, "5": 2, "8": 2}; !maps.Equal(places, want) {
		t.Errorf("%v", places)
	}
}
