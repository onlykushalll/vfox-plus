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

// Package scene is what the pictures of the overview show: the conveyor of the
// installations, whose stages vfox says as it works, and the map of an
// environment, with its projects over the versions that they use over its
// plugins. Both are laid out here, so that the desktop and the web interface draw
// the same (docs/en/dev/ui-spec.md#overview).
package scene

import (
	"cmp"
	"slices"
	"strings"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
	"github.com/version-fox/vfox-plus/mygo/state"
)

// Scene is what the pictures of one environment show.
type Scene struct {
	Pipeline Pipeline `json:"pipeline"`
	Map      Map      `json:"map"`
}

// Parcel is an installation on the conveyor.
type Parcel struct {
	Task        int    `json:"task"`
	Environment string `json:"environment"`
	Sdk         string `json:"sdk"`
	Version     string `json:"version"`
	// Status is that of the task.
	Status string `json:"status"`
	// Stage is the stage that vfox said it reached, empty before it said any.
	Stage vfox.InstallStage `json:"stage,omitempty"`
	// Progress is how far the download has come, from 0 to 1.
	Progress *float64 `json:"progress,omitempty"`
	// Line is the last line that vfox printed.
	Line string `json:"line,omitempty"`
	// Error is what vfox said of a failure.
	Error string `json:"error,omitempty"`
}

// The stations of the conveyor, which a parcel goes through in this order.
const (
	StationResolve = iota
	StationDownload
	StationVerify
	StationUnpack
	// StationDone is where an installed parcel ends: on the shelf.
	StationDone
)

// Station is where the parcel is on the conveyor: at the stage that vfox said it
// reached, at the first before it said any, and at the end once installed.
func (p Parcel) Station() int {
	if p.Status == string(state.TaskSucceeded) {
		return StationDone
	}
	switch p.Stage {
	case vfox.StageDownloading:
		return StationDownload
	case vfox.StageVerifying:
		return StationVerify
	case vfox.StageUnpacking:
		return StationUnpack
	case vfox.StageInstalled:
		return StationDone
	}
	return StationResolve
}

// Pipeline is the conveyor: the installation on it, those that wait for their
// turn, the oldest first, and the latest that ended, the newest first.
type Pipeline struct {
	Current *Parcel  `json:"current,omitempty"`
	Queue   []Parcel `json:"queue"`
	Ended   []Parcel `json:"ended"`
}

// endedShown is how many installations that ended the conveyor keeps.
const endedShown = 3

// Shown is the parcel that the conveyor shows: the one that runs, or else the one
// that ended last.
func (p Pipeline) Shown() (Parcel, bool) {
	if p.Current != nil {
		return *p.Current, true
	}
	if len(p.Ended) > 0 {
		return p.Ended[0], true
	}
	return Parcel{}, false
}

// IsEmpty reports whether nothing was installed, waits or installs.
func (p Pipeline) IsEmpty() bool { return p.Current == nil && len(p.Queue) == 0 && len(p.Ended) == 0 }

// NewPipeline is the conveyor of tasks, which are listed the newest first.
func NewPipeline(tasks []*state.VfoxTask) Pipeline {
	pipeline := Pipeline{Queue: []Parcel{}, Ended: []Parcel{}}
	type end struct {
		parcel Parcel
		at     time.Time
		// ending is whether the task was cancelled and its process has not exited
		// yet, which ends later than those that have.
		ending bool
	}
	var ends []end
	for _, task := range tasks {
		if !task.Command.IsInstall() {
			continue
		}
		parcel := parcelOf(task)
		switch task.Status() {
		case state.TaskRunning:
			// The conveyor carries one installation; those that run in other
			// environments beside it wait at its start, as they are.
			if pipeline.Current == nil {
				pipeline.Current = &parcel
				continue
			}
			pipeline.Queue = append(pipeline.Queue, parcel)
		case state.TaskQueued:
			pipeline.Queue = append(pipeline.Queue, parcel)
		default:
			at, finished := task.FinishedAt()
			ends = append(ends, end{parcel: parcel, at: at, ending: !finished})
		}
	}
	// Tasks end in another order than they were queued in: those of other
	// environments run beside each other, and a queued one is cancelled while an
	// older one runs.
	slices.SortStableFunc(ends, func(x, y end) int {
		switch {
		case x.ending != y.ending:
			if x.ending {
				return -1
			}
			return 1
		default:
			return y.at.Compare(x.at)
		}
	})
	for _, e := range ends[:min(len(ends), endedShown)] {
		pipeline.Ended = append(pipeline.Ended, e.parcel)
	}
	slices.Reverse(pipeline.Queue)
	return pipeline
}

func parcelOf(task *state.VfoxTask) Parcel {
	parcel := Parcel{
		Task: task.ID, Environment: task.Environment, Sdk: task.Command.Sdk, Version: task.Command.Version,
		Status: string(task.Status()), Stage: task.Stage(),
	}
	if progress, ok := task.Progress(); ok {
		parcel.Progress = &progress
	}
	if line, ok := task.LastLine(); ok {
		parcel.Line = line
	}
	if message, ok := task.ErrorMessage(); ok {
		parcel.Error = message
	}
	return parcel
}

// Layer is a plane of the map, counted from the top.
type Layer int

// The planes of the map.
const (
	LayerProjects Layer = iota
	LayerVersions
	LayerPlugins
)

// NodeKind is what a node of the map stands for.
type NodeKind string

// The kinds of nodes.
const (
	// KindGlobal stands for the versions that new shells use, which an
	// interface names.
	KindGlobal  NodeKind = "global"
	KindProject NodeKind = "project"
	KindVersion NodeKind = "version"
	KindPlugin  NodeKind = "plugin"
)

// NodeState says whether what a node stands for is there.
type NodeState string

// The states of nodes and links.
const (
	StateReady      NodeState = "ready"
	StateMissing    NodeState = "missing"
	StateInstalling NodeState = "installing"
)

// Node is a thing of the map.
type Node struct {
	ID    string   `json:"id"`
	Layer Layer    `json:"layer"`
	Kind  NodeKind `json:"kind"`
	// Label is the name of a project, of a version or of a plugin.
	Label string `json:"label,omitempty"`
	// Sdk is the plugin of a version or of a plugin, Path the folder of a
	// project, and Versions how many versions a plugin has installed.
	Sdk      string    `json:"sdk,omitempty"`
	Path     string    `json:"path,omitempty"`
	Versions int       `json:"versions,omitempty"`
	State    NodeState `json:"state"`
	// X and Z place the node on its plane, from -1 to 1.
	X float64 `json:"x"`
	Z float64 `json:"z"`
}

// Link joins a node to one of the plane under it that it uses.
type Link struct {
	From  string    `json:"from"`
	To    string    `json:"to"`
	State NodeState `json:"state"`
}

// Map is the map of an environment: the nodes of a plane in the order that they
// are placed in, and the links between them.
type Map struct {
	Nodes []Node `json:"nodes"`
	Links []Link `json:"links"`
}

// Project is what the map shows of a project.
type Project struct {
	Name, Path string
	Tools      []state.ProjectTool
}

// The IDs of the nodes.
func versionID(sdk, version string) string { return "version:" + sdk + "@" + version }
func pluginID(sdk string) string           { return "plugin:" + sdk }
func projectID(path string) string         { return "project:" + path }

const globalID = "global"

// builder collects the nodes and links of a map.
type builder struct {
	nodes map[string]*Node
	order []string
	links []Link
}

// node is the node with id, which is made from n the first time.
func (b *builder) node(id string, n Node) *Node {
	if existing, ok := b.nodes[id]; ok {
		return existing
	}
	n.ID = id
	b.nodes[id] = &n
	b.order = append(b.order, id)
	return &n
}

// version is the node of a version of sdk, linked to its plugin.
func (b *builder) version(sdk, version string, state NodeState) *Node {
	plugin := b.node(pluginID(sdk), Node{Layer: LayerPlugins, Kind: KindPlugin, Label: sdk, Sdk: sdk, State: StateMissing})
	id := versionID(sdk, version)
	if existing, ok := b.nodes[id]; ok {
		return existing
	}
	n := b.node(id, Node{Layer: LayerVersions, Kind: KindVersion, Label: version, Sdk: sdk, State: state})
	b.links = append(b.links, Link{From: id, To: plugin.ID, State: state})
	return n
}

// NewMap is the map of an environment that has the installed SDKs, the projects
// and the installations that run or wait: the versions in use, those that the
// projects miss and those that are installed now, over their plugins.
func NewMap(installed []core.InstalledSdk, projects []Project, installs []Parcel) Map {
	b := &builder{nodes: map[string]*Node{}}
	for _, sdk := range installed {
		b.node(pluginID(sdk.Name), Node{
			Layer: LayerPlugins, Kind: KindPlugin, Label: sdk.Name, Sdk: sdk.Name, Versions: len(sdk.Versions), State: StateReady,
		})
	}
	for _, sdk := range installed {
		if !sdk.HasCurrent {
			continue
		}
		global := b.node(globalID, Node{Layer: LayerProjects, Kind: KindGlobal, State: StateReady})
		version := b.version(sdk.Name, sdk.Current, StateReady)
		b.links = append(b.links, Link{From: global.ID, To: version.ID, State: StateReady})
	}
	for _, project := range projects {
		node := b.node(projectID(project.Path), Node{
			Layer: LayerProjects, Kind: KindProject, Label: project.Name, Path: project.Path, State: StateReady,
		})
		for _, tool := range project.Tools {
			name, state := tool.Current, StateReady
			if tool.Missing() {
				name, state = tool.Required, StateMissing
				node.State = StateMissing
			}
			version := b.version(tool.Sdk, name, state)
			b.links = append(b.links, Link{From: node.ID, To: version.ID, State: state})
		}
	}
	for _, parcel := range installs {
		if parcel.Sdk == "" || parcel.Version == "" {
			continue
		}
		id := versionID(parcel.Sdk, parcel.Version)
		node := b.version(parcel.Sdk, parcel.Version, StateInstalling)
		node.State = StateInstalling
		for i, link := range b.links {
			if link.From == id || link.To == id {
				b.links[i].State = StateInstalling
			}
		}
	}
	return b.layout()
}

// perRow is how many nodes a row of a plane holds before another one starts,
// widestStep how far apart, of half the plane, the nodes of a single row stand at
// most, so that their names have room in a narrow window, and widestRowStep how
// far apart the rows stand at most, of half the depth of the plane. The pictures
// show the map turned a little, which moves what is farther back to the left:
// lean is how far to the right, of half the plane, a node stands for each half
// depth that it is back, so that the nodes show evenly spaced.
const (
	perRow        = 6
	widestStep    = 0.7
	widestRowStep = 1.2
	lean          = 0.085
)

// layout places the nodes of each plane, in an order that crosses few links: the
// plugins by name, the versions under them, the newest first, and the top plane
// over the middle of what each of its nodes uses.
func (b *builder) layout() Map {
	planes := map[Layer][]*Node{}
	for _, id := range b.order {
		n := b.nodes[id]
		planes[n.Layer] = append(planes[n.Layer], n)
	}
	plugins := planes[LayerPlugins]
	slices.SortStableFunc(plugins, func(x, y *Node) int { return cmp.Compare(x.Sdk, y.Sdk) })
	place(plugins)
	rank := map[string]int{}
	for i, n := range plugins {
		rank[n.Sdk] = i
	}
	versions := planes[LayerVersions]
	slices.SortStableFunc(versions, func(x, y *Node) int {
		return cmp.Or(cmp.Compare(rank[x.Sdk], rank[y.Sdk]), vfox.CompareVersions(y.Label, x.Label))
	})
	place(versions)
	// The barycentre of what a node of the top plane uses; the global node is
	// first among those over the same place.
	used := map[string][]float64{}
	for _, link := range b.links {
		if from, to := b.nodes[link.From], b.nodes[link.To]; from.Layer == LayerProjects {
			used[from.ID] = append(used[from.ID], to.X)
		}
	}
	// A node that uses nothing goes after the others.
	centre := func(n *Node) float64 {
		if len(used[n.ID]) == 0 {
			return 2
		}
		total := 0.0
		for _, x := range used[n.ID] {
			total += x
		}
		return total / float64(len(used[n.ID]))
	}
	tops := planes[LayerProjects]
	slices.SortStableFunc(tops, func(x, y *Node) int {
		return cmp.Or(cmp.Compare(centre(x), centre(y)), cmp.Compare(strings.ToLower(x.Label), strings.ToLower(y.Label)))
	})
	place(tops)
	result := Map{Nodes: []Node{}, Links: b.links}
	if result.Links == nil {
		result.Links = []Link{}
	}
	for _, plane := range [][]*Node{tops, versions, plugins} {
		for _, n := range plane {
			result.Nodes = append(result.Nodes, *n)
		}
	}
	return result
}

// place spreads the nodes of a plane, in their order from left to right, centred
// on it. The nodes of a single row stand apart, up to widestStep between two, so
// that their names have room on a narrow window. More than perRow nodes go on
// several rows in a zigzag, each node as it shows a little to the right of the one
// before, so that none stands behind another and the order from the left stays
// that of the links.
func place(nodes []*Node) {
	rows := (len(nodes) + perRow - 1) / perRow
	if len(nodes) < 2 {
		return
	}
	if rows == 1 {
		step := min(widestStep, 2/float64(len(nodes)-1))
		for i, n := range nodes {
			n.X = (float64(i) - float64(len(nodes)-1)/2) * step
		}
		return
	}
	rowStep := min(widestRowStep, 2/float64(rows-1))
	// How far to each side the zigzag goes, leaving room for the lean.
	half := 1 - lean*rowStep*float64(rows-1)/2
	for i, n := range nodes {
		n.Z = (float64(i%rows) - float64(rows-1)/2) * rowStep
		n.X = -half + float64(i)*2*half/float64(len(nodes)-1) + lean*n.Z
	}
}

// Of is the scene of model, from what is known now: the conveyor of the
// installations of every environment, and the map of model. What the map shows of
// the projects is what vfox said of them; asking again is for the caller.
func Of(model *state.EnvModel, tasks []*state.VfoxTask) Scene {
	scene := Scene{Pipeline: NewPipeline(tasks)}
	installed, _ := model.Installed.Value()
	var projects []Project
	for _, ref := range model.Projects.List() {
		status, ok := model.Projects.Status(ref.Path).Value()
		if !ok {
			status = state.Project{}
		}
		projects = append(projects, Project{Name: ref.Name(), Path: ref.Path, Tools: status.Tools})
	}
	var installs []Parcel
	for _, task := range tasks {
		if task.Environment == model.ID() && task.Command.IsInstall() && task.Status().IsActive() {
			installs = append(installs, parcelOf(task))
		}
	}
	scene.Map = NewMap(installed, projects, installs)
	return scene
}
