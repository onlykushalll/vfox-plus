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

package scene

import (
	"cmp"
	"slices"
)

// Use is a version of a plugin that is in use.
type Use struct {
	Version string
	State   NodeState
}

// The most versions, plugins or projects that a map shows as bands of their own,
// in a wide picture and in a narrow one. With more, the picture merges each
// version into the node of its plugin (see Merged).
const (
	crowdedAt       = 12
	crowdedNarrowAt = 8
)

// Crowded reports whether the map has more versions in use, plugins or projects
// (with the global versions) than a picture, narrow or wide, shows as bands of
// their own.
func (m Map) Crowded(narrow bool) bool {
	most := crowdedAt
	if narrow {
		most = crowdedNarrowAt
	}
	count := map[NodeKind]int{}
	for _, n := range m.Nodes {
		count[n.Kind]++
	}
	return count[KindVersion] > most || count[KindPlugin] > most || count[KindProject]+count[KindGlobal] > most
}

// stateRank ranks a state by what asks for attention: an installation, then what
// is missing, then what is there.
func stateRank(s NodeState) int {
	switch s {
	case StateInstalling:
		return 0
	case StateMissing:
		return 1
	}
	return 2
}

// Merged is the map with each version in use merged into the node of its plugin,
// for a picture that has no room for a band of versions, such as with every plugin
// of vfox. A plugin shows the version that asks for attention most, one that
// installs or one that is missing, or else its global version, or else its newest;
// it takes the state of that version, and its other versions in use stand behind
// it (Node.InUse). The rivers of a project and of the global versions run into the
// plugins, one for each, in the state that asks for attention most.
func (m Map) Merged() Map {
	nodes := make(map[string]Node, len(m.Nodes))
	global := map[string]bool{}
	for _, n := range m.Nodes {
		nodes[n.ID] = n
	}
	for _, link := range m.Links {
		if nodes[link.From].Kind == KindGlobal {
			global[link.To] = true
		}
	}
	// The versions of each plugin, the newest first, as the map lists them.
	versions := map[string][]Node{}
	for _, n := range m.Nodes {
		if n.Kind == KindVersion {
			versions[n.Sdk] = append(versions[n.Sdk], n)
		}
	}
	merged := Map{Nodes: []Node{}, Links: []Link{}}
	plugin := map[string]string{}
	for _, n := range m.Nodes {
		switch n.Kind {
		case KindVersion:
			continue
		case KindPlugin:
			of := versions[n.Sdk]
			slices.SortStableFunc(of, func(x, y Node) int {
				return cmp.Or(cmp.Compare(stateRank(x.State), stateRank(y.State)), cmp.Compare(flag(global[y.ID]), flag(global[x.ID])))
			})
			n.InUse = nil
			for _, version := range of {
				n.InUse = append(n.InUse, Use{Version: version.Label, State: version.State})
				plugin[version.ID] = n.ID
			}
			// A plugin that is not added stays missing.
			if len(of) > 0 && n.State != StateMissing {
				n.State, n.Progress = of[0].State, of[0].Progress
			}
		}
		merged.Nodes = append(merged.Nodes, n)
	}
	at := map[[2]string]int{}
	for _, link := range m.Links {
		to, ok := plugin[link.To]
		if !ok || nodes[link.From].Kind == KindVersion {
			continue
		}
		key := [2]string{link.From, to}
		if i, seen := at[key]; seen {
			if stateRank(link.State) < stateRank(merged.Links[i].State) {
				merged.Links[i].State = link.State
			}
			continue
		}
		at[key] = len(merged.Links)
		merged.Links = append(merged.Links, Link{From: link.From, To: to, State: link.State})
	}
	return merged
}

// flag is 1 for true and 0 for false.
func flag(b bool) int {
	if b {
		return 1
	}
	return 0
}
