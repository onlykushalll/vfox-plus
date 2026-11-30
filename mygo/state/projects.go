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

// The projects of an environment: the folders whose .vfox.toml names the versions
// that they use, how vfox answers each, and what puts the missing ones right (see
// docs/en/dev/ui-spec.md#projects).

package state

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
)

// ProjectSource is why a project is listed.
type ProjectSource string

// The sources of projects.
const (
	// ProjectAdded is a project that the user added.
	ProjectAdded ProjectSource = "added"
	// ProjectContainer is the project of a development container, in it.
	ProjectContainer ProjectSource = "container"
)

// ProjectRef is a project that the pages list.
type ProjectRef struct {
	// Path is its folder in the environment.
	Path   string
	Source ProjectSource
}

// Name is the last element of the folder of the project.
func (r ProjectRef) Name() string {
	trimmed := strings.TrimRight(r.Path, `/\`)
	if name := trimmed[strings.LastIndexAny(trimmed, `/\`)+1:]; name != "" {
		return name
	}
	return r.Path
}

// ProjectTool is a version that a project asks for, and how vfox answers it.
type ProjectTool struct {
	// Sdk is the name of the plugin, Required the version as the file writes it.
	Sdk, Required string
	// Current is the version that vfox puts in effect in the project, empty when it
	// cannot.
	Current string
	// Plugin reports whether the plugin is added.
	Plugin bool
	// Candidates are the installed versions that a Required that vfox cannot use
	// names in part, such as `21` for `21.0.8+9`, newest first: the project can use
	// one of them instead.
	Candidates []string
}

// Missing reports whether vfox cannot put a version in effect in the project.
func (t ProjectTool) Missing() bool { return t.Current == "" }

// Installable reports whether installing Required is what puts the tool right: it
// is missing, and no installed version stands for it.
func (t ProjectTool) Installable() bool { return t.Missing() && len(t.Candidates) == 0 }

// Project is what vfox says of a project.
type Project struct {
	// Path is its folder in the environment.
	Path string
	// File reports whether it has a .vfox.toml.
	File bool
	// Tools are the versions that the file asks for, by name.
	Tools []ProjectTool
}

// Missing is the number of tools that vfox cannot put in effect.
func (p Project) Missing() int {
	count := 0
	for _, tool := range p.Tools {
		if tool.Missing() {
			count++
		}
	}
	return count
}

// ErrNoDirectory reports that the folder of a project is not there.
var ErrNoDirectory = errors.New("the folder is not there")

// ErrNotAbsolute reports that a folder is not named by an absolute path.
var ErrNotAbsolute = errors.New("a project folder needs an absolute path")

// ProjectsController keeps the projects of one environment and what vfox says of
// each. Its listeners are told when the list changes, and when what vfox says of
// a project does.
type ProjectsController struct {
	Notifier
	model *EnvModel

	mu        sync.Mutex
	resources map[string]*AsyncResource[Project]
}

func newProjectsController(model *EnvModel) *ProjectsController {
	return &ProjectsController{model: model, resources: map[string]*AsyncResource[Project]{}}
}

// List returns the projects: that of a development container first, once it was
// connected to, and then those that the user added, in their order.
func (c *ProjectsController) List() []ProjectRef {
	var list []ProjectRef
	if connection := c.model.Vfox.Connection(); connection != nil && connection.Workspace != "" {
		list = append(list, ProjectRef{Path: connection.Workspace, Source: ProjectContainer})
	}
	for _, folder := range c.model.Preference().Projects {
		if !slices.ContainsFunc(list, func(ref ProjectRef) bool { return ref.Path == folder }) {
			list = append(list, ProjectRef{Path: folder, Source: ProjectAdded})
		}
	}
	return list
}

// Suggestions are the folders of the projects of the development containers that
// the machine of the environment created and that are not listed: those of the
// Docker of the computer for the computer, and of a distribution for it. None are
// of the machine of an SSH host.
func (c *ProjectsController) Suggestions() []string {
	info := c.model.Info()
	via := ""
	switch info.Kind {
	case env.KindWSL:
		via = info.Name
	case env.KindContainer, env.KindSSH:
		return nil
	}
	listed := c.List()
	var suggestions []string
	for _, other := range c.model.workspace.Environments() {
		if other.Kind != env.KindContainer || other.Via != via || other.Project == "" ||
			slices.Contains(suggestions, other.Project) ||
			slices.ContainsFunc(listed, func(ref ProjectRef) bool { return ref.Path == other.Project }) {
			continue
		}
		suggestions = append(suggestions, other.Project)
	}
	return suggestions
}

// Add adds the project in folder, which has to be an absolute path of a folder of
// the environment; adding a listed one changes nothing. It returns the path as the
// list holds it. For another environment than the machine of the application, it
// blocks while the folder is looked at.
func (c *ProjectsController) Add(folder string) (string, error) {
	found, err := c.Find(folder)
	if err != nil {
		return "", err
	}
	c.Keep(found)
	return found, nil
}

// Find returns folder as the projects keep it, once it is a directory of the
// environment. It reaches into the environment, which takes a while in another
// one than the computer.
func (c *ProjectsController) Find(folder string) (string, error) {
	files, goos, err := c.model.Vfox.Machine()
	if err != nil {
		return "", err
	}
	folder, err = cleanFolder(goos, folder)
	if err != nil {
		return "", err
	}
	if !files.IsDir(folder) {
		return "", fmt.Errorf("%s: %w", folder, ErrNoDirectory)
	}
	return folder, nil
}

// Keep adds the folder that Find returned to the projects, unless it is one of
// them.
func (c *ProjectsController) Keep(folder string) {
	if slices.ContainsFunc(c.List(), func(ref ProjectRef) bool { return ref.Path == folder }) {
		return
	}
	c.model.UpdatePreference(func(current settings.EnvironmentSettings) settings.EnvironmentSettings {
		if !slices.Contains(current.Projects, folder) {
			current.Projects = append(current.Projects, folder)
		}
		return current
	})
	c.NotifyListeners()
}

// cleanFolder is folder, an absolute path of a machine of goos, without what
// does not matter in it.
func cleanFolder(goos, folder string) (string, error) {
	folder = strings.TrimSpace(folder)
	if goos == "windows" {
		// The drive of a path of Windows is no volume to the filepath of another
		// system, where the application runs for a distribution.
		drive := len(folder) > 2 && folder[1] == ':'
		if filepath.VolumeName(folder) == "" && !strings.HasPrefix(folder, `\\`) && !drive {
			return "", ErrNotAbsolute
		}
		return filepath.Clean(folder), nil
	}
	if !strings.HasPrefix(folder, "/") {
		return "", ErrNotAbsolute
	}
	return path.Clean(folder), nil
}

// Remove forgets the project in folder that the user added; its files stay.
func (c *ProjectsController) Remove(folder string) {
	c.model.UpdatePreference(func(current settings.EnvironmentSettings) settings.EnvironmentSettings {
		current.Projects = slices.DeleteFunc(current.Projects, func(p string) bool { return p == folder })
		return current
	})
	c.mu.Lock()
	delete(c.resources, folder)
	c.mu.Unlock()
	c.NotifyListeners()
}

// Status is what vfox says of the project in folder, which loads when it is asked
// for and again when a task of the environment finishes.
func (c *ProjectsController) Status(folder string) *AsyncResource[Project] {
	c.mu.Lock()
	defer c.mu.Unlock()
	if resource, ok := c.resources[folder]; ok {
		return resource
	}
	resource := NewAsyncResource(func() (Project, error) { return c.read(folder) })
	resource.AddListener(c.NotifyListeners)
	c.resources[folder] = resource
	return resource
}

// Ensure loads what vfox says of the project in folder unless it was loaded or
// is loading; a load that failed is not tried again until something changes. The
// result closes once the load settles.
func (c *ProjectsController) Ensure(folder string) (*AsyncResource[Project], <-chan struct{}) {
	resource := c.Status(folder)
	if resource.HasValue() || resource.Error() != nil {
		done := make(chan struct{})
		if !resource.IsLoading() {
			close(done)
			return resource, done
		}
	}
	return resource, resource.EnsureLoaded()
}

// read asks vfox about the project in folder.
func (c *ProjectsController) read(folder string) (Project, error) {
	project := Project{Path: folder}
	files, _, err := c.model.Vfox.Machine()
	if err != nil {
		return project, err
	}
	if !files.IsDir(folder) {
		return project, fmt.Errorf("%s: %w", folder, ErrNoDirectory)
	}
	content, err := files.ReadFile(files.Join(folder, vfox.ProjectFile), vfox.MaxProjectFile)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return project, nil
	case err != nil:
		return project, err
	}
	project.File = true
	requirements, err := vfox.ParseProjectFile(content)
	if err != nil || len(requirements) == 0 {
		return project, err
	}
	installed, err := c.model.Cli.InstalledSdks()
	if err != nil {
		return project, err
	}
	current, err := c.model.Cli.CurrentIn(folder)
	if err != nil {
		return project, err
	}
	for _, requirement := range requirements {
		tool := ProjectTool{Sdk: requirement.Sdk, Required: requirement.Version}
		for _, one := range current {
			if strings.EqualFold(one.Name, tool.Sdk) && one.HasVersion {
				tool.Current = one.Version
			}
		}
		for _, sdk := range installed {
			if !strings.EqualFold(sdk.Name, tool.Sdk) {
				continue
			}
			tool.Sdk, tool.Plugin = sdk.Name, true
			if tool.Missing() {
				tool.Candidates = candidates(sdk, tool.Required)
			}
		}
		project.Tools = append(project.Tools, tool)
	}
	return project, nil
}

// candidates are the installed versions of sdk that required names in part, or
// by an alias: `21` names `21.0.8`, and `21-tem` names `21.0.8-tem`.
func candidates(sdk core.InstalledSdk, required string) []string {
	number, suffix, _ := strings.Cut(required, "-")
	var found []string
	for _, version := range sdk.Versions {
		named := strings.HasPrefix(version, number+".") &&
			(suffix == "" || strings.HasSuffix(version, "-"+suffix))
		if named || version == required || slices.Contains(sdk.Marks[version].Aliases, required) {
			found = append(found, version)
		}
	}
	return found
}

// InstallMissing queues the installation of every version that the project in
// folder asks for and that only installing puts right (see
// ProjectTool.Installable): vfox adds a plugin that is missing. The result has
// the tasks, and an error says which versions vfox cannot be asked for.
func (c *ProjectsController) InstallMissing(folder string) ([]*VfoxTask, error) {
	project, err := c.read(folder)
	if err != nil {
		return nil, err
	}
	var tasks []*VfoxTask
	var failures []error
	for _, tool := range project.Tools {
		if !tool.Installable() {
			continue
		}
		command, err := c.model.Cli.Install(tool.Sdk, tool.Required)
		if err != nil {
			failures = append(failures, fmt.Errorf("%s@%s: %w", tool.Sdk, tool.Required, err))
			continue
		}
		tasks = append(tasks, c.model.Run(command))
	}
	return tasks, errors.Join(failures...)
}

// reload loads again what was asked for.
func (c *ProjectsController) reload() {
	c.mu.Lock()
	resources := make([]*AsyncResource[Project], 0, len(c.resources))
	for _, resource := range c.resources {
		resources = append(resources, resource)
	}
	c.mu.Unlock()
	for _, resource := range resources {
		resource.Load()
	}
}

// reset forgets what was asked for, such as when the environment changed.
func (c *ProjectsController) reset() {
	c.mu.Lock()
	resources := c.resources
	c.resources = map[string]*AsyncResource[Project]{}
	c.mu.Unlock()
	for _, resource := range resources {
		resource.Dispose()
	}
	c.NotifyListeners()
}

func (c *ProjectsController) dispose() {
	c.reset()
	c.Dispose()
}
