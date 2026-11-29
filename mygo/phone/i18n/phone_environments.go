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

// This file holds the messages of the environments that vfox runs in on the
// computer: the strip above the tabs, the choice of an environment and what a tab
// says when vfox cannot run there. Its screens' group owns it, and no other group
// edits it.

package i18n

func init() {
	Register(map[string][2]string{
		"envTitle": {
			"Environments",
			"运行环境",
		},
		"envThisComputer": {
			"This computer",
			"这台电脑",
		},
		"envKindWsl": {
			"WSL distribution",
			"WSL 发行版",
		},
		"envKindContainer": {
			"Development container",
			"开发容器",
		},
		"envGone": {
			"That environment is gone; this computer is shown.",
			"该运行环境已不存在，现在显示这台电脑。",
		},
		"envSwitch": {
			"Switch environment",
			"切换运行环境",
		},
		"envRunning": {
			"Running",
			"运行中",
		},
		"envStopped": {
			"Not running",
			"未运行",
		},
		"envStarting": {
			"Starting…",
			"正在启动…",
		},
		"envStart": {
			"Start",
			"启动",
		},
		"envChecking": {
			"Checking vfox…",
			"正在检查 vfox…",
		},
		"envOutdated": {
			"vfox {version} is older than 1.1.0: read only",
			"vfox {version} 低于 1.1.0：只读",
		},
		"envNoVfox": {
			"vfox is not installed",
			"未安装 vfox",
		},
		"envBroken": {
			"vfox does not work",
			"vfox 无法运行",
		},
		"envDiscovering": {
			"Looking for environments…",
			"正在查找运行环境…",
		},
		"envStoppedTitle": {
			"{name} is not running",
			"{name} 未运行",
		},
		"envStoppedBody": {
			"vfox+ starts nothing on its own. Start it to see and change its SDKs.",
			"vfox+ 不会自行启动任何环境。启动后即可查看和管理其中的 SDK。",
		},
		"envNoVfoxTitle": {
			"vfox is not installed in {name}",
			"{name} 中未安装 vfox",
		},
		"envNoVfoxBody": {
			"Install vfox 1.1.0 or newer there, or give its path in the settings, then try again.",
			"请在其中安装 vfox 1.1.0 或更新版本，或在设置中填写它的路径，然后重试。",
		},
		"envBrokenTitle": {
			"vfox does not work in {name}",
			"{name} 中的 vfox 无法运行",
		},
		"errReadOnly": {
			"vfox here is older than 1.1.0. Upgrade it to make changes.",
			"此处的 vfox 低于 1.1.0，升级后才能修改。",
		},
	})
}
