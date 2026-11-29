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

// The development containers of Docker (see
// docs/en/dev/environments.md#development-containers).

package env

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
)

// The labels of development containers
// (https://containers.dev/implementors/reference/#labels).
const (
	labelFolder   = "devcontainer.local_folder"
	labelConfig   = "devcontainer.config_file"
	labelMetadata = "devcontainer.metadata"
)

// dockerEngine is the docker of the machine of the application, or of a running
// distribution of WSL.
type dockerEngine struct {
	// runner runs docker, with environment, in directory, on the machine that
	// has it, which runs os.
	runner      core.ProcessRunner
	environment map[string]string
	directory   string
	os          string
	// via is the distribution that has this docker, empty for the one of the
	// machine of the application.
	via string
	// translate is the path in the distribution of a path of the machine of the
	// application, where via names one; nil otherwise.
	translate func(ctx context.Context, path string) (string, bool)
}

// foldsCase reports whether the paths of the machine of the engine are the same
// in every case, as those of Windows are.
func (e dockerEngine) foldsCase() bool { return e.os == "windows" }

// run runs docker with args, and returns what it printed, or an error with what
// it said.
func (e dockerEngine) run(ctx context.Context, args ...string) ([]byte, error) {
	program := "docker"
	if e.os == "windows" {
		program = "docker.exe"
	}
	output, err := collect(ctx, e.runner, program, args, core.ProcessOptions{WorkingDirectory: e.directory, Environment: e.environment})
	if err != nil {
		return nil, err
	}
	if output.code != 0 {
		message := strings.TrimSpace(string(output.stderr))
		if message == "" {
			message = fmt.Sprintf("exit code %d", output.code)
		}
		return nil, &UnreachableError{Message: "docker " + strings.Join(args, " ") + ": " + message}
	}
	return output.stdout, nil
}

// dockerContext is a context of the docker command line.
type dockerContext struct {
	Name           string `json:"Name"`
	DockerEndpoint string `json:"DockerEndpoint"`
}

// contexts are the contexts of engines on this machine, one for each endpoint:
// the others, such as of a server over SSH, are not looked at, since looking
// could ask for a password or reach a machine that the user does not develop on.
// The result is a single empty context, which stands for the default one, when
// docker does not list contexts.
func (e dockerEngine) contexts(ctx context.Context) ([]string, error) {
	output, err := e.run(ctx, "context", "ls", "--format", "{{json .}}")
	if err != nil {
		var unreachable *UnreachableError
		if errors.As(err, &unreachable) {
			return []string{""}, nil
		}
		return nil, err
	}
	var names, endpoints []string
	for _, line := range strings.Split(string(output), "\n") {
		var c dockerContext
		if json.Unmarshal([]byte(line), &c) != nil || c.Name == "" || slices.Contains(endpoints, c.DockerEndpoint) {
			continue
		}
		if strings.HasPrefix(c.DockerEndpoint, "unix://") || strings.HasPrefix(c.DockerEndpoint, "npipe://") {
			names, endpoints = append(names, c.Name), append(endpoints, c.DockerEndpoint)
		}
	}
	return names, nil
}

// inspected is what `docker inspect` says about a container.
type inspected struct {
	ID      string `json:"Id"`
	Created string `json:"Created"`
	State   struct {
		Status  string `json:"Status"`
		Running bool   `json:"Running"`
		Paused  bool   `json:"Paused"`
	} `json:"State"`
	Config struct {
		Image  string            `json:"Image"`
		User   string            `json:"User"`
		Labels map[string]string `json:"Labels"`
	} `json:"Config"`
	Mounts []struct {
		Source      string `json:"Source"`
		Destination string `json:"Destination"`
	} `json:"Mounts"`
}

func (e dockerEngine) inspect(ctx context.Context, dockerContext string, ids ...string) ([]inspected, error) {
	output, err := e.run(ctx, append(contextArguments(dockerContext), append([]string{"inspect", "--type", "container"}, ids...)...)...)
	if err != nil {
		return nil, err
	}
	var containers []inspected
	if err := json.Unmarshal(output, &containers); err != nil {
		return nil, fmt.Errorf("docker inspect: %w", err)
	}
	return containers, nil
}

func contextArguments(name string) []string {
	if name == "" {
		return nil
	}
	return []string{"--context", name}
}

// container is a development container.
type container struct {
	info   Info
	engine dockerEngine
	// context is the docker context that has it, empty for the default one.
	context string
	id      string
	// created is when the container was made.
	created time.Time
}

// discoverContainers lists the development containers of the contexts of engine,
// one for each project: of two containers of a project, the one that runs, or
// else the one made last. A machine without docker has none; a context whose
// engine does not answer is left out.
func discoverContainers(ctx context.Context, engine dockerEngine) ([]*container, error) {
	contexts, err := engine.contexts(ctx)
	if err != nil {
		var missing *core.ProcessStartError
		if errors.As(err, &missing) {
			return nil, nil
		}
		return nil, err
	}
	var all []*container
	var failures []error
	for _, name := range contexts {
		output, err := engine.run(ctx, append(contextArguments(name), "ps", "--all", "--quiet", "--no-trunc", "--filter", "label="+labelFolder)...)
		if err != nil {
			continue
		}
		ids := strings.Fields(string(output))
		if len(ids) == 0 {
			continue
		}
		containers, err := engine.inspect(ctx, name, ids...)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		for _, c := range containers {
			all = append(all, newContainer(engine, name, c))
		}
	}
	slices.SortStableFunc(all, func(a, b *container) int {
		if a.info.Running != b.info.Running {
			if a.info.Running {
				return -1
			}
			return 1
		}
		return b.created.Compare(a.created)
	})
	listed := map[string]bool{}
	found := slices.DeleteFunc(all, func(c *container) bool {
		repeated := listed[c.info.ID]
		listed[c.info.ID] = true
		return repeated
	})
	slices.SortStableFunc(found, func(a, b *container) int {
		return strings.Compare(strings.ToLower(a.info.Name), strings.ToLower(b.info.Name))
	})
	return found, errors.Join(failures...)
}

func newContainer(engine dockerEngine, dockerContext string, c inspected) *container {
	folder := c.Config.Labels[labelFolder]
	// The project keeps its ID when the container is built again.
	sum := sha256.Sum256([]byte(engine.via + "\x00" + folder + "\x00" + c.Config.Labels[labelConfig]))
	name := baseName(folder)
	if name == "" {
		name = c.ID[:min(12, len(c.ID))]
	}
	detail := c.Config.Image
	if engine.via != "" {
		detail = engine.via + " · " + detail
	}
	// A time that cannot be read counts as the oldest.
	created, _ := time.Parse(time.RFC3339Nano, c.Created)
	return &container{
		engine: engine, context: dockerContext, id: c.ID, created: created,
		info: Info{
			ID: "container:" + hex.EncodeToString(sum[:6]), Kind: KindContainer, Name: name, Detail: detail, Via: engine.via,
			Running: c.State.Running && !c.State.Paused, Project: folder, Instance: c.ID,
		},
	}
}

// Info implements Environment.
func (c *container) Info() Info { return c.info }

// Connect implements Environment: commands run as the user of the development
// container, with the variables that its configuration adds for them.
func (c *container) Connect(ctx context.Context) (*Connection, error) {
	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	current, err := c.engine.inspect(ctx, c.context, c.id)
	if err != nil {
		return nil, err
	}
	if len(current) != 1 || !current[0].State.Running || current[0].State.Paused {
		return nil, ErrNotRunning
	}
	metadata := parseMetadata(current[0].Config.Labels[labelMetadata])
	user := metadata.user()
	if user == "" {
		user = current[0].Config.User
	}
	prefix := append(contextArguments(c.context), "exec", "--interactive", "--workdir", "/")
	if user != "" {
		prefix = append(prefix, "--user", user)
	}
	program := "docker"
	if c.engine.os == "windows" {
		program = "docker.exe"
	}
	runner := &remoteRunner{transport: transport{
		runner: c.engine.runner, environment: c.engine.environment, directory: c.engine.directory,
		program: program, prefix: append(prefix, c.id),
	}}
	found, err := probe(ctx, runner)
	if err != nil {
		return nil, err
	}
	folder := c.info.Project
	workspace := ""
	for _, mount := range current[0].Mounts {
		if samePath(mount.Source, folder, c.engine.foldsCase()) {
			workspace = mount.Destination
		}
	}
	add := metadata.environment(substitution{
		container: found.native, local: c.engine.environment, localFolder: folder, containerFolder: workspace,
	})
	connection, err := connection(ctx, runner, found, add, nil)
	if err != nil {
		return nil, err
	}
	if workspace != "" {
		connection.Directory, connection.Workspace = workspace, workspace
	}
	mounts := current[0].Mounts
	connection.TargetPath = func(ctx context.Context, local string) (string, bool) {
		// The mounts of the containers of a distribution name its paths.
		if c.engine.translate != nil {
			translated, ok := c.engine.translate(ctx, local)
			if !ok {
				return "", false
			}
			local = translated
		}
		best, source := "", ""
		for _, mount := range mounts {
			if rest, ok := below(local, mount.Source, c.engine.foldsCase()); ok && len(mount.Source) > len(source) {
				best, source = strings.TrimSuffix(mount.Destination, "/")+rest, mount.Source
			}
		}
		if source == "" {
			return "", false
		}
		if best == "" {
			best = "/"
		}
		return best, true
	}
	return connection, nil
}

// below reports whether path is source or below it, and returns the rest of it
// with slashes, empty or starting with one. fold takes the letters of both case
// for the same.
func below(path, source string, fold bool) (string, bool) {
	path = strings.ReplaceAll(path, `\`, "/")
	source = strings.TrimRight(strings.ReplaceAll(source, `\`, "/"), "/")
	if len(path) < len(source) {
		return "", false
	}
	prefix, rest := path[:len(source)], path[len(source):]
	if same := prefix == source || fold && strings.EqualFold(prefix, source); !same {
		return "", false
	}
	switch {
	case rest == "" || rest == "/":
		return "", true
	case strings.HasPrefix(rest, "/"):
		return strings.TrimRight(rest, "/"), true
	}
	return "", false
}

// samePath reports whether two paths of the machine of an engine are one.
func samePath(a, b string, fold bool) bool {
	rest, ok := below(a, b, fold)
	return ok && rest == ""
}

// Start implements Environment.
func (c *container) Start(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	command := "start"
	if current, err := c.engine.inspect(ctx, c.context, c.id); err == nil && len(current) == 1 && current[0].State.Paused {
		command = "unpause"
	}
	_, err := c.engine.run(ctx, append(contextArguments(c.context), command, c.id)...)
	return err
}
