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

package i18n

// The messages of the toolchain tab, of the page of a plugin, and of the page of
// the versions to download.
func init() {
	Register(map[string][2]string{
		"addPlugin": {
			"Add plugin",
			"添加插件",
		},
		"addVersion": {
			"Add version",
			"添加版本",
		},
		"downloadVersion": {
			"Download a version…",
			"下载版本…",
		},
		"downloadTitle": {
			"Download a version",
			"下载版本",
		},
		"linkOne": {
			"Link one on this computer…",
			"链接本机已有…",
		},
		"linkOneTitle": {
			"Link one on this computer",
			"链接本机已有版本",
		},
		"versionsTab": {
			"Versions ({n})",
			"版本（{n}）",
		},
		"oneVersion": {
			"1 version",
			"1 个版本",
		},
		"tagGlobal": {
			"Global",
			"全局",
		},
		"tagInProject": {
			"In {project}",
			"项目：{project}",
		},
		"tagLinked": {
			"Linked",
			"链接",
		},
		"tagCopyOf": {
			"Copy of {version}",
			"副本（{version}）",
		},
		"foundHere": {
			"Found on this computer",
			"本机发现",
		},
		"detecting": {
			"Looking…",
			"正在查找…",
		},
		"nothingFound": {
			"Nothing found",
			"没有找到",
		},
		"chooseFolder": {
			"Choose a folder…",
			"选择文件夹…",
		},
	})
}
