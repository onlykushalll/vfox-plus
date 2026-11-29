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

package remote

// The projects of an environment, and what its plugins find on the computer
// (mygo/pair/projects.go and webapi.go). A computer with an older vfox+ has none of
// these routes and answers them with 404.

import (
	"context"
	"errors"
	"net/http"
	"net/url"
)

// Sources of a project, in Project.Source.
const (
	// ProjectAdded is a project that the person added.
	ProjectAdded = "added"
	// ProjectContainer is the project of a development container, in it.
	ProjectContainer = "container"
)

// Projects is what GET /api/projects answers: the projects of an environment, and
// the folders that the computer suggests to add, which are those of the
// development containers.
type Projects struct {
	Projects    []Project `json:"projects"`
	Suggestions []string  `json:"suggestions"`
}

// Find returns the project in the folder path, and false when there is none.
func (p Projects) Find(path string) (Project, bool) {
	for _, project := range p.Projects {
		if project.Path == path {
			return project, true
		}
	}
	return Project{}, false
}

// Project is a folder whose .vfox.toml names the versions that it uses, and what
// vfox says of it.
type Project struct {
	// Path is its folder in the environment, and Name the last element of it.
	Path string `json:"path"`
	Name string `json:"name"`
	// Source is ProjectAdded or ProjectContainer.
	Source string `json:"source"`
	// Loading reports that vfox has not answered about it yet.
	Loading bool `json:"loading"`
	// Error says why it could not be read, empty when it could.
	Error string `json:"error,omitempty"`
	// File reports whether it has a .vfox.toml.
	File  bool          `json:"file"`
	Tools []ProjectTool `json:"tools"`
	// Missing counts the tools that vfox cannot put in effect.
	Missing int `json:"missing"`
}

// ProjectTool is a version that a project asks for, and how vfox answers it.
type ProjectTool struct {
	// Sdk is the name of the plugin, Required the version as the file writes it.
	Sdk      string `json:"sdk"`
	Required string `json:"required"`
	// Current is the version that vfox puts in effect in the project, empty when it
	// cannot.
	Current string `json:"current,omitempty"`
	// Plugin reports whether the plugin is added.
	Plugin bool `json:"plugin"`
	// Candidates are installed versions that the project could use instead of a
	// version that vfox cannot use, newest first.
	Candidates []string `json:"candidates,omitempty"`
}

// Missing reports whether vfox cannot put a version in effect in the project.
func (t ProjectTool) Missing() bool { return t.Current == "" }

// Installable reports whether installing Required is what puts the tool right: it
// is missing, and no installed version stands for it.
func (t ProjectTool) Installable() bool { return t.Missing() && len(t.Candidates) == 0 }

// Detected is an SDK that is on the computer, which a plugin found and vfox can
// link.
type Detected struct {
	// Version is the name that vfox would list it under, Path the directory that
	// holds it and Note what the plugin says about it.
	Version string `json:"version"`
	Path    string `json:"path"`
	Note    string `json:"note,omitempty"`
}

// Detection is what a plugin finds on the computer.
type Detection struct {
	// Unsupported reports that the plugin cannot find SDKs that are installed
	// already.
	Unsupported bool
	// Found are the SDKs that vfox does not know yet.
	Found []Detected
}

// Projects lists the projects of the environment (GET /api/projects).
func (c *Client) Projects(ctx context.Context) (Projects, error) {
	return result[Projects](ctx, c, http.MethodGet, "/api/projects", nil, nil)
}

// ReloadProjects lists the projects, with the computer asking vfox about each
// again, as their .vfox.toml files change by hand, too (GET
// /api/projects?refresh=true).
func (c *Client) ReloadProjects(ctx context.Context) (Projects, error) {
	return result[Projects](ctx, c, http.MethodGet, "/api/projects", url.Values{"refresh": {"true"}}, nil)
}

// AddProject adds the project in folder, one of those that the computer suggests,
// and lists the projects (POST /api/projects). The computer refuses every other
// folder.
func (c *Client) AddProject(ctx context.Context, folder string) (Projects, error) {
	return result[Projects](ctx, c, http.MethodPost, "/api/projects", nil, projectRequest{Path: folder})
}

// RemoveProject forgets a project that was added, whose files stay, and lists the
// projects (DELETE /api/projects?path=).
func (c *Client) RemoveProject(ctx context.Context, folder string) (Projects, error) {
	return result[Projects](ctx, c, http.MethodDelete, "/api/projects", url.Values{"path": {folder}}, nil)
}

// InstallProject queues the installation of the versions that the project in folder
// misses and that only installing puts right, and returns the tasks that do it
// (POST /api/projects/install).
func (c *Client) InstallProject(ctx context.Context, folder string) ([]Task, error) {
	return result[[]Task](ctx, c, http.MethodPost, "/api/projects/install", nil, projectRequest{Path: folder})
}

// Detect lists the SDKs on the computer that the plugin name finds and that vfox
// does not know yet (GET /api/sdks/<name>/detect). The computer answers 404 for a
// plugin that cannot look, which is not an error here (Detection.Unsupported).
func (c *Client) Detect(ctx context.Context, name string) (Detection, error) {
	path, err := sdkPath(name, "/detect")
	if err != nil {
		return Detection{}, err
	}
	found, err := result[[]Detected](ctx, c, http.MethodGet, path, nil, nil)
	if errors.Is(err, ErrNotFound) {
		return Detection{Unsupported: true}, nil
	}
	if err != nil {
		return Detection{}, err
	}
	return Detection{Found: found}, nil
}
