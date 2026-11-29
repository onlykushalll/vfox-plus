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

package app

// The failed tasks that the person has not seen, which the dock of the tasks shows
// until the person looks at the list of tasks or dismisses the dock. The phone keeps
// them while it runs: after a restart, the failures that the computer still lists
// are news again.

import "github.com/version-fox/vfox-plus/mygo/phone/remote"

// taskIdentity tells a task from every other, also from those of another run of the
// application of the computer, which numbers its tasks from one again.
type taskIdentity struct {
	id      int
	created string
}

// identityOf is the identity of task.
func identityOf(task remote.Task) taskIdentity {
	return taskIdentity{id: task.ID, created: task.CreatedAt}
}

// Unseen reports whether task failed and the person has not seen the failure.
func (s *Service) Unseen(task remote.Task) bool {
	if task.Status != remote.TaskFailed {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.seen[identityOf(task)]
}

// SeeFailures marks every failed task that the phone has read as seen: the person
// sees them in the list of tasks, or has dismissed the dock that showed them. It
// asks for no frame, so the window may call it while it draws.
func (s *Service) SeeFailures() {
	s.mu.Lock()
	defer s.mu.Unlock()
	tasks, loaded := s.tasks.res.Value()
	if !loaded {
		return
	}
	// The failures of tasks that the computer forgot are of no use, so only the
	// listed ones are kept.
	seen := make(map[taskIdentity]bool)
	for _, task := range tasks {
		if task.Status == remote.TaskFailed {
			seen[identityOf(task)] = true
		}
	}
	s.seen = seen
}
