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

package core

import "slices"

// The statuses of a task that has not ended, as the task queue and the remote API
// write them.
const (
	taskRunning = "running"
	taskQueued  = "queued"
)

// OrderTasks returns tasks, which are listed the newest first, as the lists of
// tasks show them (docs/en/dev/ui-spec.md#tasks): those that run, then those that
// wait, in the order that they start in, then those that ended, the newest first.
func OrderTasks[T any](newest []T, status func(T) string) []T {
	ordered := make([]T, 0, len(newest))
	var waiting, ended []T
	for _, task := range newest {
		switch status(task) {
		case taskRunning:
			ordered = append(ordered, task)
		case taskQueued:
			waiting = append(waiting, task)
		default:
			ended = append(ended, task)
		}
	}
	slices.Reverse(waiting)
	return append(append(ordered, waiting...), ended...)
}

// WaitingPlaces returns the places in line of the tasks that wait, from 1, by
// their keys, each line, such as an environment, counted on its own; ordered are
// the tasks in the order of OrderTasks.
func WaitingPlaces[T any, K comparable](ordered []T, status func(T) string, line func(T) string, key func(T) K) map[K]int {
	next := map[string]int{}
	places := map[K]int{}
	for _, task := range ordered {
		if status(task) == taskQueued {
			next[line(task)]++
			places[key(task)] = next[line(task)]
		}
	}
	return places
}

// waitingListed is how many tasks that wait a list of the tasks at work names.
const waitingListed = 2

// AtWork returns what the overview lists of the tasks that run and wait, in the
// order of OrderTasks: all that run and the first few that wait, and how many more
// wait. One more task is listed rather than counted, as its line takes no more
// room than the count.
func AtWork[T any](newest []T, status func(T) string) (listed []T, more int) {
	ordered := OrderTasks(newest, status)
	running, waiting := 0, 0
	for _, task := range ordered {
		switch status(task) {
		case taskRunning:
			running++
		case taskQueued:
			waiting++
		}
	}
	shown := min(waiting, waitingListed)
	if waiting-shown == 1 {
		shown = waiting
	}
	return ordered[:running+shown], waiting - shown
}
