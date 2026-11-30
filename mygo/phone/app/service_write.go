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

// The calls that change the computer. Each waits for the network, so the window
// runs it with Do and never calls it on the main thread. When the call succeeds,
// the resources that it can change are marked out of date, and the next read of
// each loads it again; the call's own error is returned, and a failed call changes
// no resource. A call that fails because the computer does not accept the phone
// ends the connection (see observeLocked), and the record stays saved.
//
// What each call marks:
//
//	StartTask, AddPlugin,
//	AddAndLink, UploadPlugin  the list of tasks (the new task is in it)
//	CancelTask, RetryTask     the list, and that task and its log
//	ClearFinished             the list, and every task and log
//	SetSearch                 the plugin's versions (every search) and profile
//	SetVariable               the plugin's profile
//	PutConfig, DeleteConfig   the inventory (its configuration)
//	PutSettings               the settings are set to the answer, and the inventory
//	                          and the doctor are marked (vfox's path can change them)
//	PutWeb                    the web state is set to the answer
//	StartEnvironment          the environments are set to the answer, and every
//	                          resource is marked when it is the chosen one
//	RefreshEnvironments       the environments are set to the answer
//	Detect                    what the plugin detects and the SDKs of the system,
//	                          even when the call fails
//	AddProject, RemoveProject the projects are set to the answer
//	InstallProject            the list of tasks (the new tasks are in it)
//	InstallVfox               where installing vfox stands in its environment is
//	                          set to the answer, and marked (see service_install.go)
//	CheckVfox                 the inventory and the doctor, whether it fails or not
//	WebPairing, Quit          nothing: they change no resource the phone keeps
//
// The changes that the computer makes on its own, such as a task that finishes,
// come as events (see onEvent), not as the answer of a call.

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/version-fox/vfox-plus/mygo/phone/remote"
)

// StartTask queues a task on the computer and returns it.
func (s *Service) StartTask(ctx context.Context, request remote.TaskRequest) (remote.Task, error) {
	var task remote.Task
	err := s.change(func(c *remote.Client) (err error) {
		task, err = c.StartTask(ctx, request)
		return err
	})
	if err == nil {
		s.touch(func() { s.markTasksLocked(none) })
	}
	return task, err
}

// CancelTask cancels the task with id.
func (s *Service) CancelTask(ctx context.Context, id int) error {
	err := s.call(func(c *remote.Client) error {
		return c.CancelTask(ctx, id)
	})
	if err == nil {
		s.touch(func() { s.markTasksLocked(only(id)) })
	}
	return err
}

// RetryTask runs the task with id again.
func (s *Service) RetryTask(ctx context.Context, id int) error {
	err := s.call(func(c *remote.Client) error {
		return c.RetryTask(ctx, id)
	})
	if err == nil {
		s.touch(func() { s.markTasksLocked(only(id)) })
	}
	return err
}

// ClearFinished forgets the finished tasks, so that every task is marked.
func (s *Service) ClearFinished(ctx context.Context) error {
	err := s.call(func(c *remote.Client) error {
		return c.ClearFinished(ctx)
	})
	if err == nil {
		s.touch(func() { s.markTasksLocked(nil) })
	}
	return err
}

// AddPlugin adds a plugin from a source, and returns the task that adds it. Its
// alias is optional.
func (s *Service) AddPlugin(ctx context.Context, source, alias string) (remote.Task, error) {
	var task remote.Task
	err := s.change(func(c *remote.Client) (err error) {
		task, err = c.AddPlugin(ctx, source, alias)
		return err
	})
	if err == nil {
		s.touch(func() { s.markTasksLocked(none) })
	}
	return task, err
}

// AddAndLink adds the plugin of the registry, which the computer then links the
// installs as versions of, and returns the task that adds it. The computer links
// them once vfox has added the plugin, in tasks of their own, each under the next
// name that vfox takes where one is taken.
func (s *Service) AddAndLink(ctx context.Context, plugin string, links []remote.LinkedInstall) (remote.Task, error) {
	var task remote.Task
	err := s.change(func(c *remote.Client) (err error) {
		task, err = c.AddAndLink(ctx, plugin, links)
		return err
	})
	if err == nil {
		s.touch(func() { s.markTasksLocked(none) })
	}
	return task, err
}

// UploadPlugin adds a plugin from a file of the phone, and returns the task that adds
// it. The file is a .zip archive or a .lua script, at most remote.MaxPluginFile bytes,
// and it is read as it is sent. A file that is neither, or is larger, is refused before
// anything is sent (KindNotPluginFile, KindFileTooLarge), and so is a file that cannot
// be read (KindFileUnreadable). The alias is optional.
func (s *Service) UploadPlugin(ctx context.Context, path, alias string) (remote.Task, error) {
	// The path is a copy that the picker of the system made in the app's cache, not text
	// that the user typed. Clean only normalises its spelling.
	file, err := os.Open(filepath.Clean(path))
	if err != nil {
		return remote.Task{}, fmt.Errorf("%w: %w", ErrFileUnreadable, err)
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil {
		return remote.Task{}, fmt.Errorf("%w: %w", ErrFileUnreadable, err)
	}
	// Anything but a file would fail while it is sent, and the failure of its reading would
	// look like the failure of the connection.
	if !info.Mode().IsRegular() {
		return remote.Task{}, fmt.Errorf("%w: %s is not a file", ErrFileUnreadable, filepath.Base(path))
	}
	var task remote.Task
	err = s.change(func(c *remote.Client) (err error) {
		task, err = c.UploadPlugin(ctx, filepath.Base(path), file, info.Size(), alias)
		return err
	})
	if err == nil {
		s.touch(func() { s.markTasksLocked(none) })
	}
	return task, err
}

// SetSearch chooses what the plugin name lists. An empty value is the plugin's
// default.
func (s *Service) SetSearch(ctx context.Context, name, value string) error {
	err := s.call(func(c *remote.Client) error {
		return c.SetSearch(ctx, name, value)
	})
	if err == nil {
		s.touch(func() {
			s.versions.mark(func(key versionsKey) bool { return key.name == name })
			s.profiles.mark(func(key string) bool { return key == name })
		})
	}
	return err
}

// SetVariable sets the environment variable key of the plugin name. An empty value
// takes it away.
func (s *Service) SetVariable(ctx context.Context, name, key, value string) error {
	err := s.call(func(c *remote.Client) error {
		return c.SetVariable(ctx, name, key, value)
	})
	if err == nil {
		s.touch(func() {
			s.profiles.mark(func(k string) bool { return k == name })
		})
	}
	return err
}

// PutConfig sets a key of the vfox configuration.
func (s *Service) PutConfig(ctx context.Context, key, value string) error {
	err := s.change(func(c *remote.Client) error {
		return c.PutConfig(ctx, key, value)
	})
	if err == nil {
		s.touch(func() { s.inventory.dirty = true })
	}
	return err
}

// DeleteConfig resets a key of the vfox configuration to its default.
func (s *Service) DeleteConfig(ctx context.Context, key string) error {
	err := s.change(func(c *remote.Client) error {
		return c.DeleteConfig(ctx, key)
	})
	if err == nil {
		s.touch(func() { s.inventory.dirty = true })
	}
	return err
}

// PutSettings changes the settings that patch sets, and returns all of them.
func (s *Service) PutSettings(ctx context.Context, patch remote.SettingsPatch) (remote.AppSettings, error) {
	// The answer is of the environment that is chosen now, also where another one
	// is chosen while it comes.
	s.mu.Lock()
	target := s.settings
	s.mu.Unlock()
	var settings remote.AppSettings
	err := s.call(func(c *remote.Client) (err error) {
		settings, err = c.PutSettings(ctx, patch)
		return err
	})
	if err == nil {
		s.touch(func() {
			set(target, settings)
			s.inventory.dirty = true
			s.doctors.mark(nil)
		})
	}
	return settings, err
}

// PutWeb changes how other devices connect, and returns the new state.
func (s *Service) PutWeb(ctx context.Context, patch remote.WebPatch) (remote.WebState, error) {
	var state remote.WebState
	err := s.call(func(c *remote.Client) (err error) {
		state, err = c.PutWeb(ctx, patch)
		return err
	})
	if err == nil {
		s.touch(func() { set(s.web, state) })
	}
	return state, err
}

// WebPairing makes a pairing link and its QR code for another device. host names
// the address to use; empty lets the computer choose.
func (s *Service) WebPairing(ctx context.Context, host string) (remote.PairingCode, error) {
	var code remote.PairingCode
	err := s.call(func(c *remote.Client) (err error) {
		code, err = c.WebPairing(ctx, host)
		return err
	})
	return code, err
}

// StartEnvironment starts the environment with id, which does not run.
func (s *Service) StartEnvironment(ctx context.Context, id string) error {
	var listed remote.Environments
	err := s.call(func(c *remote.Client) (err error) {
		listed, err = c.StartEnvironment(ctx, id)
		return err
	})
	if err == nil {
		s.touch(func() {
			set(s.environments, listed)
			if id == s.selectedLocked() {
				s.markAllLocked()
			}
		})
		return nil
	}
	// The list says why an SSH host could not be connected to.
	var now remote.Environments
	if s.call(func(c *remote.Client) (listErr error) {
		now, listErr = c.Environments(ctx)
		return listErr
	}) == nil {
		s.touch(func() { set(s.environments, now) })
	}
	return err
}

// RefreshEnvironments has the computer look for the environments again.
func (s *Service) RefreshEnvironments(ctx context.Context) error {
	var listed remote.Environments
	err := s.call(func(c *remote.Client) (err error) {
		listed, err = c.RefreshEnvironments(ctx)
		return err
	})
	if err == nil {
		s.touch(func() { set(s.environments, listed) })
	}
	return err
}

// Quit ends the desktop application. The stream of the computer then breaks, and
// the phone shows the computer as unreachable.
func (s *Service) Quit(ctx context.Context) error {
	return s.call(func(c *remote.Client) error {
		return c.Quit(ctx)
	})
}

// AddProject adds the project in folder, one of those that the computer suggests.
// The list of the projects is the phone's own and changes nothing of vfox, so an
// environment whose vfox is outdated takes it.
func (s *Service) AddProject(ctx context.Context, folder string) error {
	return s.projectList(func(c *remote.Client) (remote.Projects, error) {
		return c.AddProject(ctx, folder)
	})
}

// RemoveProject forgets a project that was added. Its files stay.
func (s *Service) RemoveProject(ctx context.Context, folder string) error {
	return s.projectList(func(c *remote.Client) (remote.Projects, error) {
		return c.RemoveProject(ctx, folder)
	})
}

// projectList runs a call that changes which projects the chosen environment has,
// and sets the list to its answer, unless another environment was chosen while it
// ran.
func (s *Service) projectList(fn func(c *remote.Client) (remote.Projects, error)) error {
	s.mu.Lock()
	target := s.projects
	s.mu.Unlock()
	var listed remote.Projects
	err := s.call(func(c *remote.Client) (err error) {
		listed, err = fn(c)
		return err
	})
	if err == nil {
		s.touch(func() { set(target, listed) })
	}
	return err
}

// InstallProject queues the installation of the versions that the project in folder
// misses, and returns the tasks.
func (s *Service) InstallProject(ctx context.Context, folder string) ([]remote.Task, error) {
	var tasks []remote.Task
	err := s.change(func(c *remote.Client) (err error) {
		tasks, err = c.InstallProject(ctx, folder)
		return err
	})
	if err == nil {
		s.touch(func() { s.markTasksLocked(none) })
	}
	return tasks, err
}

// RefreshProjects marks the projects out of date, so that the next read has the
// computer ask vfox about them again.
func (s *Service) RefreshProjects() {
	s.touch(func() { s.projects.dirty, s.projectsAnew = true, true })
}

// RefreshShells has the computer look for the shells again at the next read.
func (s *Service) RefreshShells() {
	s.touch(func() { s.shells.dirty, s.shellsAnew = true, true })
}

// RescanSystem has the computer look for the SDKs of the system again at the next
// read.
func (s *Service) RescanSystem() {
	s.touch(func() { s.system.dirty, s.systemAnew = true, true })
}

// Detect has the computer look again with the plugin name, whose look failed, and
// waits for it. What the plugin finds and the SDKs of the system, which keep it, are
// marked out of date, whether it finds anything or fails again.
func (s *Service) Detect(ctx context.Context, name string) error {
	err := s.call(func(c *remote.Client) error {
		_, err := c.Detect(ctx, name)
		return err
	})
	s.touch(func() {
		s.system.dirty = true
		s.detections.mark(func(key string) bool { return key == name })
	})
	return err
}

// RefreshDoctor marks the health of vfox and of the installed SDKs out of date, so
// that the next read has the computer check it again.
func (s *Service) RefreshDoctor() {
	s.touch(func() { s.doctors.mark(nil) })
}

// CheckVfox has the computer check again the vfox of the chosen environment,
// which does not run, by asking once for its health, which the computer checks it
// for; the inventory and the health are read again. The error says that vfox
// still does not run. The reads of the health ask it of a vfox that runs only,
// since the computer tells of each check.
func (s *Service) CheckVfox(ctx context.Context) error {
	err := s.call(func(c *remote.Client) error {
		_, err := c.Doctor(ctx, "", "")
		return err
	})
	s.touch(func() {
		s.inventory.dirty = true
		s.doctors.mark(nil)
	})
	return err
}

// change runs a call that changes vfox of the chosen environment, which an
// outdated vfox cannot do: the phone says so itself, with ErrReadOnly, once the
// inventory has said that it is.
func (s *Service) change(fn func(c *remote.Client) error) error {
	s.mu.Lock()
	inventory, loaded := s.inventory.res.Value()
	s.mu.Unlock()
	if loaded && inventory.Vfox.Availability == remote.AvailabilityOutdated {
		return ErrReadOnly
	}
	return s.call(fn)
}

// call runs fn with the connection of the phone, in the chosen environment, and
// then reads what the answer says about the connection. Without a paired computer
// it returns ErrUnpaired.
func (s *Service) call(fn func(c *remote.Client) error) error {
	s.mu.Lock()
	client := s.client
	var scoped *remote.Client
	if client != nil {
		scoped = s.scopedLocked()
	}
	s.mu.Unlock()
	if client == nil {
		return remote.ErrUnpaired
	}
	err := fn(scoped)
	s.mu.Lock()
	s.observeLocked(client, err)
	s.mu.Unlock()
	s.notify()
	return err
}

// touch runs mark with s.mu held, and asks the window for a frame.
func (s *Service) touch(mark func()) {
	s.mu.Lock()
	mark()
	s.mu.Unlock()
	s.notify()
}

// markTasksLocked marks the list of tasks, the pictures of the overview, and the
// tasks and logs whose ID match out of date. A nil match marks every one. The caller holds s.mu.
func (s *Service) markTasksLocked(match func(id int) bool) {
	s.tasks.dirty = true
	// The conveyor carries the installations, and the map shows what installs.
	s.pictures.dirty = true
	s.task.mark(match)
	s.logs.mark(match)
}

// none matches no task: the list alone is marked.
func none(int) bool { return false }

// only returns the match of the task with id.
func only(id int) func(int) bool {
	return func(key int) bool { return key == id }
}
