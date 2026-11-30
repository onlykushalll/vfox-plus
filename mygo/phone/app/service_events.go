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

import "github.com/version-fox/vfox-plus/mygo/phone/remote"

// onEvent applies an event of the computer's stream to the resources it names. The
// events carry no data but the environment: the resources are marked out of date,
// and each is loaded again when it is read next. client is the connection of the
// stream; the events of a connection that was replaced are ignored.
//
//	task          the tasks, every task and every log, and the pictures of the
//	              overview
//	inventory     of the chosen environment: the inventory, the doctor, the
//	              versions, the profiles, the aliases, the plugins' information,
//	              what the plugins detect (installed SDKs change them all), the
//	              SDKs of the system and the pictures
//	vfox          the environments, and of the chosen one the inventory, the
//	              doctor, the projects, what the plugins detect, the SDKs of the
//	              system, the shells and the pictures
//	projects      of the chosen environment: the projects and the pictures
//	system        of the chosen environment: the SDKs of the system
//	shells        of the chosen environment: the shells
//	installer     of the environment that it names: where installing vfox stands,
//	              and of the chosen one the settings, whose vfox executable an
//	              install changes
//	environments  the environments
//	web           the web state
//	hello         everything (the stream has just opened, after a break or a
//	              pause), and the phone is paired
func (s *Service) onEvent(client *remote.Client, kind, environment string) {
	s.mu.Lock()
	if s.client != client {
		s.mu.Unlock()
		return
	}
	if environment == "" {
		environment = remote.LocalEnvironment
	}
	chosen := environment == s.selectedLocked()
	switch kind {
	case remote.EventHello:
		s.markAllLocked()
		s.state, s.cause = Paired, nil
	case remote.EventTask:
		s.markTasksLocked(nil)
	case remote.EventEnvironments:
		s.environments.dirty = true
	case remote.EventInventory:
		if !chosen {
			break
		}
		s.inventory.dirty = true
		s.pictures.dirty = true
		s.doctors.mark(nil)
		s.versions.mark(nil)
		s.profiles.mark(nil)
		s.aliases.mark(nil)
		s.infos.mark(nil)
		s.detections.mark(nil)
		s.system.dirty = true
	case remote.EventSystem:
		if chosen {
			s.system.dirty = true
		}
	case remote.EventShells:
		if chosen {
			s.shells.dirty = true
		}
	case remote.EventInstaller:
		s.installers.mark(func(key string) bool { return key == environment })
		if chosen {
			s.settings.dirty = true
		}
	case remote.EventVfox:
		s.environments.dirty = true
		if chosen {
			s.inventory.dirty = true
			s.pictures.dirty = true
			s.doctors.mark(nil)
			// The computer says nothing of a project while it checks vfox.
			s.projects.dirty = true
			s.detections.mark(nil)
			s.system.dirty = true
			s.shells.dirty = true
		}
	case remote.EventProjects:
		if chosen {
			s.projects.dirty = true
			s.pictures.dirty = true
		}
	case remote.EventWeb:
		s.web.dirty = true
	}
	s.mu.Unlock()
	s.notify()
}
