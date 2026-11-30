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

// This file holds the messages of installing vfox where it is missing, does not
// work or is too old: the button, the dialog, and what the tabs say of a
// computer without a vfox that works. Those of the dialog have the keys and the
// texts of the desktop (shared/i18n), except where the shells are those of the
// computer. Its screens' group owns it, and no other group edits it.

package i18n

func init() {
	Register(map[string][2]string{
		"installVfox": {
			"Install vfox",
			"安装 vfox",
		},
		"installVfoxUpdate": {
			"Update vfox",
			"更新 vfox",
		},
		"installVfoxTitle": {
			"Install vfox",
			"安装 vfox",
		},
		"installVfoxUpdateTitle": {
			"Update vfox",
			"更新 vfox",
		},
		"installVfoxLooking": {
			"Looking for the latest release…",
			"正在查找最新版本…",
		},
		"installVfoxPlan": {
			"vfox {version} from github.com/version-fox/vfox goes to {path}, once its SHA-256 matches the one GitHub publishes.",
			"来自 github.com/version-fox/vfox 的 vfox {version} 校验 SHA-256 与 GitHub 公布的一致后，安装到 {path}。",
		},
		"installVfoxReplaces": {
			"It replaces the file there.",
			"该位置已有的文件会被替换。",
		},
		"installVfoxInsteadOf": {
			"vfox+ then uses it instead of {path}.",
			"之后 vfox+ 使用它，不再使用 {path}。",
		},
		"installVfoxOrTerminal": {
			"Or run in a terminal",
			"或在终端运行",
		},
		"installVfoxUnsigned": {
			"{manager} (its packages are not signed)",
			"{manager}（软件包未签名）",
		},
		"installVfoxRelease": {
			"Release page",
			"发布页面",
		},
		"installVfoxConfirm": {
			"Install",
			"安装",
		},
		"installVfoxDownloading": {
			"Downloading vfox {version}…",
			"正在下载 vfox {version}…",
		},
		"installVfoxWriting": {
			"Installing to {path}…",
			"正在安装到 {path}…",
		},
		"installVfoxDone": {
			"vfox {version} is installed at {path}.",
			"vfox {version} 已安装到 {path}。",
		},
		"installVfoxActivate": {
			"Activate it in a shell of the computer to use it in a terminal there.",
			"在电脑的终端中激活后即可在命令行使用。",
		},
		"installVfoxTerminals": {
			"Show terminals",
			"查看终端",
		},
		"vfoxInstallGuide": {
			"Installation guide",
			"安装指南",
		},
		"vfoxMissingTitle": {
			"vfox is not installed on the computer",
			"电脑上未安装 vfox",
		},
		"vfoxMissingBody": {
			"vfox+ manages your SDKs through the vfox command line tool. Install vfox, or give its path in the settings.",
			"vfox+ 通过 vfox 命令行工具管理 SDK。请安装 vfox，或在设置中填写它的路径。",
		},
		"vfoxBrokenTitle": {
			"vfox does not work on the computer",
			"电脑上的 vfox 无法运行",
		},
	})
}
