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

// The messages of the pictures of the overview: the conveyor of the
// installations, the map of what is in use and the choice between it and the
// lists. Their keys are those of the desktop.
func init() {
	Register(map[string][2]string{
		"viewMap": {
			"Map",
			"地图",
		},
		"viewList": {
			"List",
			"列表",
		},
		"activityView": {
			"Animation: {name}",
			"动画：{name}",
		},
		"activityConveyor": {
			"Conveyor",
			"传送带",
		},
		"activityOrbit": {
			"Orbit",
			"轨道仪表",
		},
		"activityLoom": {
			"Loom",
			"织机",
		},
		"activityLocks": {
			"Locks",
			"船闸",
		},
		"activityRhythm": {
			"Rhythm",
			"节拍",
		},
		"conveyorResolve": {
			"Resolve",
			"解析",
		},
		"conveyorDownload": {
			"Download",
			"下载",
		},
		"conveyorVerify": {
			"Verify",
			"校验",
		},
		"conveyorUnpack": {
			"Unpack",
			"解压",
		},
		"conveyorInstalled": {
			"Installed",
			"已安装",
		},
		"conveyorFailed": {
			"Failed",
			"失败",
		},
		"conveyorShelf": {
			"Versions",
			"版本",
		},
		"conveyorPercent": {
			"{percent}%",
			"{percent}%",
		},
		"conveyorQueued": {
			"{count} waiting",
			"{count} 个等待中",
		},
		"conveyorInstalling": {
			"Installing {name} {version}",
			"正在安装 {name} {version}",
		},
		"conveyorDone": {
			"{name} {version} installed",
			"{name} {version} 已安装",
		},
		"conveyorBroke": {
			"Installing {name} {version} failed",
			"{name} {version} 安装失败",
		},
		"conveyorCancelled": {
			"Installing {name} {version} cancelled",
			"{name} {version} 安装已取消",
		},
		"conveyorStepDone": {
			"done",
			"已完成",
		},
		"conveyorStepCurrent": {
			"in progress",
			"进行中",
		},
		"conveyorStepWaiting": {
			"to come",
			"未开始",
		},
		"mapProjects": {
			"Projects",
			"项目",
		},
		"mapVersions": {
			"Versions",
			"版本",
		},
		"mapPlugins": {
			"Plugins",
			"插件",
		},
		"mapGlobal": {
			"Global",
			"全局",
		},
		"mapDescription": {
			"Map of what is in use. Projects: {projects}, versions: {versions}, plugins: {plugins}. The list shows the same.",
			"正在使用内容的地图。项目：{projects}，版本：{versions}，插件：{plugins}。列表显示同样的内容。",
		},
		"mapNodeGlobal": {
			"Global versions, which new shells use",
			"全局版本，新终端使用",
		},
		"mapNodeProject": {
			"Project {name}",
			"项目 {name}",
		},
		"mapNodeProjectMissing": {
			"Project {name}, which misses versions",
			"项目 {name}，缺少版本",
		},
		"mapNodeVersion": {
			"{name} {version}",
			"{name} {version}",
		},
		"mapNodeVersionMissing": {
			"{name} {version}, not installed",
			"{name} {version}，未安装",
		},
		"mapNodeVersionInstalling": {
			"{name} {version}, installing",
			"{name} {version}，正在安装",
		},
		"mapNodePlugin": {
			"Plugin {name}, installed versions: {count}",
			"插件 {name}，已安装版本数：{count}",
		},
		"mapNodePluginMissing": {
			"Plugin {name}, not added",
			"插件 {name}，未添加",
		},
		"mapNodeMore": {
			"{node}, and {count} more in use",
			"{node}，另有 {count} 个版本在用",
		},
	})
}
