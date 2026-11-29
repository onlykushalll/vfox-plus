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

package picture

// What the desktop and the phone app say beside the pictures: the stages of an
// installation in a row of chips under the conveyor, and the messages of a
// parcel and of a node, which both applications keep under the same keys
// (docs/en/dev/ui-spec.md#overview).

import (
	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/scene"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
)

// ParcelMessage is the key of the message that says what an installation does, or
// did; its arguments are the name and the version of the parcel.
func ParcelMessage(p scene.Parcel) string {
	switch p.Status {
	case scene.StatusSucceeded:
		return "conveyorDone"
	case scene.StatusFailed:
		return "conveyorBroke"
	case scene.StatusCancelled:
		return "conveyorCancelled"
	}
	return "conveyorInstalling"
}

// NodeMessage is the key of the message that says what a node of the map stands
// for, with its arguments: pairs of names and values.
func NodeMessage(n scene.Node) (key string, args []any) {
	switch n.Kind {
	case scene.KindGlobal:
		return "mapNodeGlobal", nil
	case scene.KindProject:
		key = "mapNodeProject"
		if n.State == scene.StateMissing {
			key = "mapNodeProjectMissing"
		}
		return key, []any{"name", n.Label}
	case scene.KindVersion:
		key = "mapNodeVersion"
		switch n.State {
		case scene.StateMissing:
			key = "mapNodeVersionMissing"
		case scene.StateInstalling:
			key = "mapNodeVersionInstalling"
		}
		return key, []any{"name", n.Sdk, "version", n.Label}
	}
	if n.State == scene.StateMissing {
		return "mapNodePluginMissing", []any{"name", n.Sdk}
	}
	return "mapNodePlugin", []any{"name", n.Sdk, "count", n.Versions}
}

// StageWords are the words of the stages under the conveyor.
type StageWords struct {
	// Names name the stages: resolve, download, verify, unpack and installed.
	Names [5]string
	// Percent writes how far a download has come, from 0 to 100.
	Percent func(int) string
	// What a stage says of itself to assistive technology, beside its name.
	Done, Current, Waiting, Failed, Cancelled string
}

// Stages are the stages of an installation in a row of chips: those that are
// over, the one that it is at, and those to come.
func Stages(k kit.Ctx, parcel scene.Parcel, words StageWords) ui.Element {
	cs := k.Colors()
	icons := [5]string{"search", "install", "verified", "unpack", "succeeded"}
	at, status := parcel.Station(), parcel.Status
	return ui.Row(k.Key("steps")).Wrap().Gap(8).GapY(4).Children(func() {
		for i, name := range words.Names {
			icon, said := icons[i], words.Waiting
			background, foreground := cs.SurfaceContainerHigh, cs.OnSurfaceVariant
			switch {
			case i < at || status == scene.StatusSucceeded:
				background, foreground, icon, said = cs.TertiaryContainer, cs.OnTertiaryContainer, "check", words.Done
			case i != at:
			case status == scene.StatusRunning:
				background, foreground, said = cs.PrimaryContainer, cs.OnPrimaryContainer, words.Current
				if i == scene.StationDownload && parcel.Progress != nil {
					name += " " + words.Percent(int(*parcel.Progress*100+0.5))
				}
			case status == scene.StatusFailed:
				background, foreground, icon, said = cs.ErrorContainer, cs.OnErrorContainer, "error", words.Failed
			case status == scene.StatusCancelled:
				icon, said = "cancel", words.Cancelled
			}
			ui.Row(k.Context).Key(i).AlignItems(ui.Center).Gap(4).Padding(4, 12, 4, 8).
				Radius(kit.CornerSmall).Background(background).Label(name + ", " + said).Children(func() {
				kit.Icon(k, icon, 18, foreground, 0)
				kit.Label(k, name, kit.Type(kit.LabelLarge), foreground)
			})
		}
	})
}
