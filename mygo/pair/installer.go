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

// Installing vfox in an environment (see
// docs/en/dev/remote-protocol.md#installing-vfox).

package pair

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/version-fox/vfox-plus/mygo/state"
)

// InstallerDTO is where installing vfox in an environment stands.
type InstallerDTO struct {
	Vfox VfoxDTO `json:"vfox"`
	// Phase is idle, planning, planned, downloading, writing, done or failed.
	Phase string `json:"phase"`
	// Plan is what would be installed, once known.
	Plan *InstallPlanDTO `json:"plan,omitempty"`
	// Progress is the part of the release downloaded, from 0 to 1, left out where
	// it is not known.
	Progress *float64 `json:"progress,omitempty"`
	// Error is why planning or installing failed, in English.
	Error string `json:"error,omitempty"`
}

// InstallPlanDTO is the release of vfox that an install would put into an
// environment.
type InstallPlanDTO struct {
	Version string `json:"version"`
	Page    string `json:"page"`
	// Path is where vfox goes, and Replaces whether a file is there already.
	Path     string `json:"path"`
	Replaces bool   `json:"replaces,omitempty"`
	// Commands install vfox with a package manager of the environment instead.
	Commands []PackageCommandDTO `json:"commands"`
}

// PackageCommandDTO installs vfox with a package manager, in a terminal.
type PackageCommandDTO struct {
	Manager string `json:"manager"`
	Script  string `json:"script"`
	// Unsigned reports a repository of packages that nothing signs.
	Unsigned bool `json:"unsigned,omitempty"`
}

func installerDTO(model *state.EnvModel) InstallerDTO {
	current := model.Installer.State()
	dto := InstallerDTO{Vfox: vfoxDTO(model), Phase: string(current.Phase), Error: errText(current.Err)}
	if plan := current.Plan; plan != nil {
		dto.Plan = &InstallPlanDTO{
			Version: plan.Version, Page: plan.Page, Path: plan.Path, Replaces: plan.Replaces, Commands: []PackageCommandDTO{},
		}
		for _, command := range plan.Commands {
			dto.Plan.Commands = append(dto.Plan.Commands, PackageCommandDTO{
				Manager: command.Manager, Script: command.Script, Unsigned: command.Unsigned,
			})
		}
	}
	if current.Phase == state.InstallDownloading && current.Progress >= 0 {
		dto.Progress = &current.Progress
	}
	return dto
}

// serveInstaller answers where installing vfox stands (GET), after having started
// to look for the latest release where nothing is planned, and again with
// ?refresh=true, which alone looks past a failure; and installs the release that
// was planned (POST {version}). Neither waits: the "installer" events tell what
// changes.
func (s *Server) serveInstaller(writer http.ResponseWriter, request *http.Request) {
	if !s.requireSession(writer, request) {
		return
	}
	model := s.modelOf(request)
	switch request.Method {
	case http.MethodGet:
		// The first look checks vfox, which connects to another environment and
		// never starts it.
		model.Vfox.EnsureChecked()
		model.Installer.Plan(request.URL.Query().Get("refresh") == "true")
		writeJSON(writer, installerDTO(model))
	case http.MethodPost:
		if !s.requireSameOrigin(writer, request) {
			return
		}
		var body struct {
			Version string `json:"version"`
		}
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil || body.Version == "" {
			http.Error(writer, "Invalid request.", http.StatusBadRequest)
			return
		}
		if _, err := model.Installer.Install(body.Version); err != nil {
			status := http.StatusBadRequest
			if errors.Is(err, state.ErrNotPlanned) {
				status = http.StatusConflict
			}
			http.Error(writer, err.Error(), status)
			return
		}
		writer.WriteHeader(http.StatusAccepted)
		writeJSON(writer, installerDTO(model))
	default:
		http.Error(writer, "Method not allowed.", http.StatusMethodNotAllowed)
	}
}
