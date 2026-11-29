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

package state

import (
	"slices"

	"github.com/version-fox/vfox-plus/mygo/core/vfox"
)

// TaskView is the queue of one environment: its tasks run one at a time, beside
// those of the others (see TaskQueue.View).
type TaskView struct {
	queue *TaskQueue
	lane  *lane
}

// Tasks returns the tasks of the environment, newest first.
func (v *TaskView) Tasks() []*VfoxTask {
	return slices.DeleteFunc(v.queue.Tasks(), func(task *VfoxTask) bool { return task.lane != v.lane })
}

// ActiveCount returns the number of queued and running tasks of the
// environment.
func (v *TaskView) ActiveCount() int {
	count := 0
	for _, task := range v.Tasks() {
		if task.Status().IsActive() {
			count++
		}
	}
	return count
}

// Enqueue queues command and returns its task, or the task of an identical
// command that is already queued or running in the environment.
func (v *TaskView) Enqueue(command vfox.VfoxCommand) *VfoxTask {
	return v.queue.enqueue(v.lane, command, nil)
}

// EnqueueWithFinalizer queues command like Enqueue, with a finalizer (see
// TaskQueue.EnqueueWithFinalizer).
func (v *TaskView) EnqueueWithFinalizer(command vfox.VfoxCommand, finalizer func()) *VfoxTask {
	return v.queue.enqueue(v.lane, command, finalizer)
}

// ActiveTask returns the active task of the environment matching the given
// fields, if any. An empty field matches every value.
func (v *TaskView) ActiveTask(operation vfox.VfoxOperation, sdk, version string) *VfoxTask {
	return v.queue.activeTask(v.lane, operation, sdk, version)
}

// HasFinished reports whether any finished task of the environment can be
// cleared.
func (v *TaskView) HasFinished() bool {
	return slices.ContainsFunc(v.Tasks(), func(task *VfoxTask) bool { return !task.Status().IsActive() })
}

// ClearFinished forgets every finished task of the environment.
func (v *TaskView) ClearFinished() { v.queue.clearFinished(v.lane) }

// Retry queues the command of task again, in its environment.
func (v *TaskView) Retry(task *VfoxTask) *VfoxTask { return v.queue.Retry(task) }

// Cancel cancels task.
func (v *TaskView) Cancel(task *VfoxTask) { v.queue.Cancel(task) }

// AddListener calls listener after every change of the queue, of any
// environment.
func (v *TaskView) AddListener(listener func()) Unsubscribe { return v.queue.AddListener(listener) }

// OnFinished calls listener with every task of the environment once it has
// finished, failed or been cancelled; the result stops it.
func (v *TaskView) OnFinished(listener func(*VfoxTask)) Unsubscribe {
	return v.queue.OnFinished(func(task *VfoxTask) {
		if task.lane == v.lane {
			listener(task)
		}
	})
}
