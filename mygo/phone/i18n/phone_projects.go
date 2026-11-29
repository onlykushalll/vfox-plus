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

// The messages of the projects tab, of the page of a project, and of their
// dialogs.
func init() {
	Register(map[string][2]string{
		"addProject": {
			"Add project",
			"添加项目",
		},
		"addShort": {
			"Add",
			"添加",
		},
		"addProjectNone": {
			"Add project folders on the computer; the folders of development containers appear here.",
			"请在电脑上添加项目文件夹；开发容器的项目会出现在这里。",
		},
		"noProjects": {
			"No projects yet",
			"还没有项目",
		},
		"noProjectsBody": {
			"Add the folder of a project to see the versions that its .vfox.toml asks for.",
			"添加项目文件夹，查看它的 .vfox.toml 要求的版本。",
		},
		"projectsOld": {
			"Update vfox+ on the computer to see its projects here.",
			"请更新电脑上的 vfox+，才能在这里查看项目。",
		},
		"foundInContainers": {
			"Found in development containers",
			"开发容器中发现",
		},
		"devContainer": {
			"Dev container",
			"开发容器",
		},
		"projectMissing": {
			"{n} missing",
			"缺 {n} 个版本",
		},
		"projectTools": {
			"{n} tools",
			"{n} 个工具",
		},
		"projectToolOne": {
			"1 tool",
			"1 个工具",
		},
		"projectNoFile": {
			"No .vfox.toml",
			"没有 .vfox.toml",
		},
		"noToml": {
			"No .vfox.toml yet",
			"还没有 .vfox.toml",
		},
		"projectUnreadable": {
			"The folder cannot be read",
			"无法读取这个文件夹",
		},
		"removeFromList": {
			"Remove from list",
			"从列表移除",
		},
		"moreVersions": {
			"More versions",
			"更多版本",
		},
		"removeTool": {
			"Remove from project",
			"从项目中移除",
		},
		"filesStay": {
			"The files stay.",
			"文件会保留。",
		},
		"installMissing": {
			"Install missing ({n})",
			"补齐缺失（{n}）",
		},
		"toolUses": {
			"Uses {current}",
			"使用 {current}",
		},
		"toolNotInstalled": {
			"Not installed",
			"未安装",
		},
		"toolNoPlugin": {
			"Plugin not added",
			"插件未添加",
		},
		"toolInstalled": {
			"Installed: {list}",
			"已装：{list}",
		},
		"toolUseVersion": {
			"Use {version}",
			"使用 {version}",
		},
		"toolInstalling": {
			"Installing",
			"正在安装",
		},
		"toolSwitching": {
			"Switching the version",
			"正在切换版本",
		},
		"listSep": {
			", ",
			"、",
		},
		"addTool": {
			"Add tool",
			"添加工具",
		},
		"addToolPlugin": {
			"Plugin",
			"插件",
		},
		"addToolVersion": {
			"Version",
			"版本",
		},
		"addToolNone": {
			"Install a version in Toolchain first.",
			"请先在工具链中安装一个版本。",
		},
	})
}
