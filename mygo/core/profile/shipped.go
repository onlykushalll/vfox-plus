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

package profile

import (
	"slices"
	"sync"
)

// shipped are the profiles of the application, each read when it is first asked
// for: read all at once, they would stay in memory for as long as the
// application runs, and most of them describe plugins that the computer does not
// have.
type shipped struct {
	names []string
	read  func(plugin string) (Document, bool)

	mu   sync.Mutex
	kept map[string]Document
}

// document returns the profile of the plugin, if the application ships one. With
// keep, what is read is kept for the next time.
func (s *shipped) document(plugin string, keep bool) (Document, bool) {
	if !slices.Contains(s.names, plugin) {
		return Document{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if d, ok := s.kept[plugin]; ok {
		return d, true
	}
	d, ok := s.read(plugin)
	if ok && keep {
		if s.kept == nil {
			s.kept = make(map[string]Document)
		}
		s.kept[plugin] = d
	}
	return d, ok
}

// forget lets go of what was read.
func (s *shipped) forget() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.kept = nil
}
