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

// Installing vfox in an environment that has none, one that does not work or one
// that is too old (see remote.Client.Installer): the computer downloads and
// installs the release, and the phone says what it would do and how far it is.
// What the computer says is kept by environment, so that a dialog follows the
// installation of its own whatever the phone shows. Whether the computer installs
// vfox at all is asked apart, once: the computer looks for the latest release as
// it answers, and a page that only offers the dialog need not ask it again.

import (
	"context"
	"errors"

	"github.com/version-fox/vfox-plus/mygo/phone/remote"
)

// CanInstallVfox reports whether the computer can install vfox in the
// environment with id, as GET /api/environments names it, and is false until the
// computer has answered. The phone asks it once, and the computer then starts to
// look for the latest release where nothing is planned. A computer with an older
// vfox+ cannot; the phone asks it again after Refresh, or when it connects anew.
func (s *Service) CanInstallVfox(environment string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	e := s.offers.at(environment)
	if c := s.client; c != nil {
		if _, answered := e.res.Value(); !answered {
			load(s, c, e, c.In(environment).Installer)
		}
	}
	_, answered := e.res.Value()
	return answered
}

// Installer returns where installing vfox in the environment with id stands,
// which the computer starts to look for the latest release to answer, where
// nothing is planned. An event of the installation marks it out of date. A
// computer with an older vfox+ says nothing of it, which is a failed resource.
func (s *Service) Installer(environment string) Resource[remote.Installer] {
	s.mu.Lock()
	defer s.mu.Unlock()
	e := s.installers.at(environment)
	if c := s.client; c != nil {
		load(s, c, e, c.In(environment).Installer)
	}
	return e.res
}

// ForgetInstaller drops what the phone knows of installing vfox in the
// environment with id, so that the next read of Installer says what the computer
// says then, and nothing of before. The dialog that installs calls it as it opens.
func (s *Service) ForgetInstaller(environment string) {
	s.touch(func() { s.installers.drop(environment) })
}

// ReplanInstaller is ForgetInstaller, with the computer looking for the latest
// release again; Installer then says where that stands.
func (s *Service) ReplanInstaller(environment string) {
	s.touch(func() {
		s.installers.drop(environment)
		if c := s.client; c != nil {
			load(s, c, s.installers.at(environment), c.In(environment).ReplanInstaller)
		}
	})
}

// InstallVfox has the computer install the release of vfox of version that it
// planned for the environment with id; the installer is set to the answer. A
// conflict, where no plan of that version waits any more, is no error: the next
// read of Installer says what the computer says then.
func (s *Service) InstallVfox(ctx context.Context, environment, version string) error {
	var answer remote.Installer
	err := s.call(func(c *remote.Client) (err error) {
		answer, err = c.In(environment).InstallVfox(ctx, version)
		return err
	})
	s.touch(func() {
		e := s.installers.at(environment)
		if err == nil {
			set(e, answer)
		}
		// The computer is read again either way: an event that came while the call
		// waited may tell of a state after the answer.
		e.dirty = true
	})
	if errors.Is(err, remote.ErrConflict) {
		return nil
	}
	return err
}
