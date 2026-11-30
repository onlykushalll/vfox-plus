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

import (
	"encoding/base64"
	"net/url"
	"strings"
)

// RootPath is the path of the tabs, where the history of the window starts.
const RootPath = "/"

// PageKind tells the pages above the tabs apart.
type PageKind int

// The kinds of pages.
const (
	// PageSDK is the detail of an SDK, which is named by its plugin.
	PageSDK PageKind = iota + 1
	// PageDownload is the versions of an SDK that can be downloaded, which is named
	// by its plugin.
	PageDownload
	// PagePlugins is the plugin registry.
	PagePlugins
	// PageProject is a project, which is named by its folder.
	PageProject
	// PageTasks is the list of tasks.
	PageTasks
	// PageTask is a task and its output.
	PageTask
	// PageLog is the full log of a task.
	PageLog
	// PagePair is the pairing with a new link.
	PagePair
	// PageSystem is the SDKs of the system that vfox does not manage yet.
	PageSystem
)

// Page is a page above the tabs.
type Page struct {
	// Kind is the kind of the page.
	Kind PageKind
	// Name is the SDK of PageSDK and PageDownload, the folder of PageProject, and
	// the ID of the task of PageTask and PageLog. It is empty for the other kinds.
	Name string
	// Search is what the list of PageDownload is searched for when it opens, such as
	// the version of an install that vfox is to install instead of linking it. It is
	// empty for the other kinds, and for a list that opens with every version.
	Search string
}

// valid reports whether p has a kind, the name that the kind needs, and a search
// only where the kind has one.
func (p Page) valid() bool {
	if p.Search != "" && p.Kind != PageDownload {
		return false
	}
	switch p.Kind {
	case PageSDK, PageDownload, PageProject, PageTask, PageLog:
		return p.Name != ""
	case PagePlugins, PageTasks, PagePair, PageSystem:
		return p.Name == ""
	}
	return false
}

// segmentEncoding writes the folder of a project, or the search of a list of
// versions, as one segment of a path. A folder holds slashes, and the router of the
// window reads an escaped slash as a slash and cleans the path that has it, so the
// segment must have neither.
var segmentEncoding = base64.RawURLEncoding

// Path returns the path of the page, which the history of the window shows:
// /sdk/<name>, /sdk/<name>/download, /sdk/<name>/download/search/<search>,
// /plugins, /project/<folder>, /tasks, /tasks/<id>, /tasks/<id>/log, /pair or
// /system. A name is escaped as one segment of the path, and the folder of a project
// and the search are encoded (see segmentEncoding).
func (p Page) Path() string {
	switch p.Kind {
	case PageSDK:
		return "/sdk/" + url.PathEscape(p.Name)
	case PageDownload:
		path := "/sdk/" + url.PathEscape(p.Name) + "/download"
		if p.Search != "" {
			path += "/search/" + segmentEncoding.EncodeToString([]byte(p.Search))
		}
		return path
	case PagePlugins:
		return "/plugins"
	case PageProject:
		return "/project/" + segmentEncoding.EncodeToString([]byte(p.Name))
	case PageTasks:
		return "/tasks"
	case PageTask:
		return "/tasks/" + url.PathEscape(p.Name)
	case PageLog:
		return "/tasks/" + url.PathEscape(p.Name) + "/log"
	case PagePair:
		return "/pair"
	case PageSystem:
		return "/system"
	}
	return RootPath
}

// ParsePage returns the page that a path shows, which Path makes. It returns
// false for the root, and for a path that is no page.
func ParsePage(path string) (Page, bool) {
	if !strings.HasPrefix(path, "/") {
		return Page{}, false
	}
	segments := strings.Split(path[1:], "/")
	switch {
	case len(segments) == 1 && segments[0] == "plugins":
		return Page{Kind: PagePlugins}, true
	case len(segments) == 1 && segments[0] == "tasks":
		return Page{Kind: PageTasks}, true
	case len(segments) == 1 && segments[0] == "pair":
		return Page{Kind: PagePair}, true
	case len(segments) == 1 && segments[0] == "system":
		return Page{Kind: PageSystem}, true
	case len(segments) == 2 && segments[0] == "sdk":
		return named(PageSDK, segments[1])
	case len(segments) == 3 && segments[0] == "sdk" && segments[2] == "download":
		return named(PageDownload, segments[1])
	case len(segments) == 5 && segments[0] == "sdk" && segments[2] == "download" && segments[3] == "search":
		return searchPage(segments[1], segments[4])
	case len(segments) == 2 && segments[0] == "project":
		return folderPage(segments[1])
	case len(segments) == 2 && segments[0] == "tasks":
		return named(PageTask, segments[1])
	case len(segments) == 3 && segments[0] == "tasks" && segments[2] == "log":
		return named(PageLog, segments[1])
	}
	return Page{}, false
}

// named returns the page of a kind that is named by an escaped path segment.
func named(kind PageKind, escaped string) (Page, bool) {
	name, err := url.PathUnescape(escaped)
	if err != nil || name == "" {
		return Page{}, false
	}
	return Page{Kind: kind, Name: name}, true
}

// folderPage returns the page of the project whose folder a segment encodes.
func folderPage(segment string) (Page, bool) {
	folder, ok := decoded(segment)
	if !ok {
		return Page{}, false
	}
	return Page{Kind: PageProject, Name: folder}, true
}

// searchPage returns the page of the versions of the plugin that an escaped segment
// names, searched for what a segment encodes.
func searchPage(plugin, segment string) (Page, bool) {
	page, ok := named(PageDownload, plugin)
	search, found := decoded(segment)
	if !ok || !found {
		return Page{}, false
	}
	page.Search = search
	return page, true
}

// decoded is what a segment of segmentEncoding encodes, which is not empty.
func decoded(segment string) (string, bool) {
	text, err := segmentEncoding.DecodeString(segment)
	if err != nil || len(text) == 0 {
		return "", false
	}
	return string(text), true
}
