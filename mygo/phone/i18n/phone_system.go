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

// The messages of the shells of the computer, the SDKs of its system and the
// actions of the findings. Their keys are those of the desktop; the computer of the
// phone is where the desktop says "this computer".
func init() {
	Register(map[string][2]string{
		"shellsTitle": {
			"Terminals",
			"终端",
		},
		"shellCommandPrompt": {
			"Command Prompt",
			"命令提示符",
		},
		"shellsNone": {
			"No shells were found.",
			"没有找到终端。",
		},
		"shellStateActive": {
			"Activated",
			"已激活",
		},
		"shellStateInactive": {
			"Not activated",
			"未激活",
		},
		"shellStateNotNeeded": {
			"Global versions only",
			"仅全局版本",
		},
		"shellStateUnknown": {
			"Activation unknown",
			"激活状态未知",
		},
		"shellStateNotRunning": {
			"Not running",
			"未运行",
		},
		"shellStateWsl": {
			"WSL distribution",
			"WSL 发行版",
		},
		"shellDefault": {
			"Default",
			"默认",
		},
		"shellOpenEnvironment": {
			"Open",
			"打开",
		},
		"shellActivatedIn": {
			"Activated in {file}",
			"已在 {file} 中激活",
		},
		"shellDetails": {
			"How to activate {shell}",
			"{shell} 的激活方法",
		},
		"shellNoteExecutionPolicy": {
			"The execution policy {value} keeps PowerShell from running its profile. Allow it with:",
			"执行策略 {value} 阻止 PowerShell 运行配置文件。用下面的命令放行：",
		},
		"shellNoteLoginFile": {
			"Login shells do not read ~/.bashrc. Add this line to {file}:",
			"登录终端不读取 ~/.bashrc。请把下面这行加到 {file}：",
		},
		"shellNoteMintty": {
			"In the window of Git Bash, vfox {value} asks nothing: name the version, as in vfox use nodejs@24.11.1.",
			"在 Git Bash 自带窗口里，vfox {value} 不会提问：请写明版本，如 vfox use nodejs@24.11.1。",
		},
		"shellNoteGlobalOnly": {
			"Only global versions reach cmd; project and session versions need Clink.",
			"cmd 只能使用全局版本；项目和会话版本需要 Clink。",
		},
		"shellNoteClinkNotStarted": {
			"New cmd windows do not start Clink. Start it in them with:",
			"新开的 cmd 窗口不会启动 Clink。用下面的命令开启：",
		},
		"shellNoteScriptMissing": {
			"config.nu reads {file}, which is missing: activate again to write it.",
			"config.nu 读取的 {file} 不存在：重新激活即可写入。",
		},
		"shellNoteUnreadable": {
			"{file} cannot be read: {value}",
			"无法读取 {file}：{value}",
		},
		"shellNoteZdotdir": {
			"{file} moves the startup files of Zsh in a way that cannot be followed.",
			"{file} 改变了 Zsh 启动文件的位置，无法确定。",
		},
		"shellNoteMinimumVersion": {
			"Version {value} or newer",
			"需要 {value} 或更高版本",
		},
		"shellNoteCommunityPackage": {
			"The community package may be older",
			"社区软件包可能版本较旧",
		},
		"shellNoteMicrosoftRepository": {
			"Installed from Microsoft's package repository",
			"从 Microsoft 软件源安装",
		},
		"shellsMore": {
			"More shells",
			"更多终端",
		},
		"shellDownload": {
			"Download",
			"下载",
		},
		"shellOfferGitBash": {
			"Part of Git for Windows",
			"包含在 Git for Windows 中",
		},
		"shellOfferClink": {
			"For Command Prompt",
			"供命令提示符使用",
		},
		"systemTitle": {
			"SDKs on the computer",
			"电脑上的 SDK",
		},
		"systemSubtitle": {
			"SDKs that other tools installed, which vfox can use where they are",
			"其他工具安装的 SDK，vfox 可以原地使用",
		},
		"systemScanning": {
			"Looking with the plugins…",
			"插件正在查找…",
		},
		"systemScanningPlugins": {
			"Looking with {names}…",
			"正在用 {names} 查找…",
		},
		"systemFound": {
			"Ready to link",
			"可以链接",
		},
		"systemNone": {
			"The plugins find nothing that vfox does not manage.",
			"插件没有找到 vfox 尚未管理的 SDK。",
		},
		"systemNoPlugins": {
			"Add plugins to find the SDKs of this computer.",
			"添加插件后即可查找本机 SDK。",
		},
		"systemLinkTitle": {
			"Link {count} SDKs?",
			"链接 {count} 个 SDK？",
		},
		"systemLinkBody": {
			"vfox links each as a version of its plugin; their files stay where they are.",
			"vfox 把它们链接为各自插件的版本，文件保留在原处。",
		},
		"systemUnsupported": {
			"Plugins that cannot look",
			"无法自动查找的插件",
		},
		"systemLinkFolder": {
			"Link a folder",
			"手动链接",
		},
		"systemFailed": {
			"Looking failed",
			"查找失败",
		},
		"systemSkipped": {
			"Left out",
			"已跳过",
		},
		"systemSkippedInstalled": {
			"{version} is installed already",
			"同名版本 {version} 已安装",
		},
		"systemSkippedLinked": {
			"Linked as {version} already",
			"已链接为 {version}",
		},
		"systemSkippedAlias": {
			"{version} is an alias",
			"{version} 是别名",
		},
		"systemSuggestions": {
			"Plugins to add",
			"可添加的插件",
		},
		"systemSuggestion": {
			"Found {commands}",
			"发现 {commands}",
		},
		"systemAddPlugin": {
			"Add plugin",
			"添加插件",
		},
		"systemView": {
			"View",
			"查看",
		},
		"detectBrokenOnWindows": {
			"vfox 1.1.0 cannot look with this plugin on Windows: link its folder.",
			"vfox 1.1.0 在 Windows 上无法用该插件查找：请手动链接目录。",
		},
		"driftTag": {
			"Changed",
			"已变化",
		},
		"findingDetails": {
			"Details",
			"详情",
		},
		"findingChanges": {
			"What changed",
			"变化内容",
		},
		"findingChange": {
			"{fact}: {was} → {now}",
			"{fact}：{was} → {now}",
		},
		"findingHints": {
			"What to do",
			"处理建议",
		},
		"findingReinstallTitle": {
			"Reinstall {name}?",
			"重新安装 {name}？",
		},
		"findingReinstallBody": {
			"vfox removes the copy that is there first: if the download fails, no version is left.",
			"vfox 会先删除现有版本：如果下载失败，将不再保留任何版本。",
		},
		"findingUnlink": {
			"Unlink",
			"取消链接",
		},
		"findingUnlinkTitle": {
			"Unlink {name}?",
			"取消链接 {name}？",
		},
		"findingUnlinkBody": {
			"The folder that it links to is gone: only the link is removed.",
			"链接指向的目录已不存在：只移除这个链接。",
		},
		"findingUnsetAlias": {
			"Remove alias",
			"删除别名",
		},
		"findingUnsetAliasTitle": {
			"Remove the alias {name}?",
			"删除别名 {name}？",
		},
		"findingUnsetAliasBody": {
			"The version that it names is gone.",
			"它指向的版本已不存在。",
		},
		"configListReadOnly": {
			"Set in config.yaml.",
			"在 config.yaml 中设置。",
		},
		"systemCannotLook": {
			"This plugin cannot look for installs.",
			"该插件无法自动查找已安装的 SDK。",
		},
		"systemLinkAllCounted": {
			"Link all ({count})",
			"全部链接（{count}）",
		},
		// The installs that the computer lists by SDK, which other tools made.
		"systemSourceChip": {
			"{name} ({count})",
			"{name}（{count}）",
		},
		"sourceSystem": {
			"System",
			"系统",
		},
		"sourceManual": {
			"Installed by hand",
			"手动安装",
		},
		"sourceInstaller": {
			"Installer",
			"安装程序",
		},
		"sourcePlugin": {
			"Plugin",
			"插件发现",
		},
		"systemSelectAll": {
			"Select all",
			"全选",
		},
		"systemSelectNone": {
			"Clear",
			"清除",
		},
		"systemLinkSelected": {
			"Link {count} selected",
			"链接所选（{count}）",
		},
		"systemLinkTitleOne": {
			"Link 1 SDK?",
			"链接 1 个 SDK？",
		},
		"systemAddsPlugins": {
			"vfox+ adds these plugins first: {names}.",
			"vfox+ 会先添加这些插件：{names}。",
		},
		"systemNotAdded": {
			"Plugin not added",
			"插件未添加",
		},
		"systemAddAndLink": {
			"Add and link",
			"添加并链接",
		},
		"systemAddAndLinkAll": {
			"Add and link all",
			"添加并全部链接",
		},
		"systemLinkAll": {
			"Link all",
			"全部链接",
		},
		"systemUnknownVersion": {
			"Unknown version",
			"版本未知",
		},
		"systemSharedFolder": {
			"Shared folder",
			"共用目录",
		},
		"systemSharedNote": {
			"Shared folders hold other programs too: install their versions with vfox instead of linking them.",
			"共用目录里还有其他程序：请用 vfox 安装这些版本，不要链接它们。",
		},
		"systemMoreSources": {
			"{count} more",
			"更多 {count} 个",
		},
		"systemFewerSources": {
			"Fewer",
			"收起",
		},
		"systemInstallWithVfox": {
			"Install with vfox",
			"用 vfox 安装",
		},
		"systemAdding": {
			"Adding {name}, then linking it",
			"正在添加 {name}，随后链接",
		},
		"systemNothing": {
			"No other SDKs found",
			"没有发现其他 SDK",
		},
		"systemWhere": {
			"vfox+ looks where tools such as nvm, SDKMAN!, pyenv, Homebrew, apt and Scoop install SDKs, and asks the plugins.",
			"vfox+ 会查找 nvm、SDKMAN!、pyenv、Homebrew、apt、Scoop 等工具安装 SDK 的位置，并询问插件。",
		},
		"systemOverviewOne": {
			"1 SDK not managed by vfox",
			"1 个 SDK 未由 vfox 管理",
		},
		"systemOverview": {
			"{count} SDKs not managed by vfox",
			"{count} 个 SDK 未由 vfox 管理",
		},
		"shellNeedsStep": {
			"Needs a step",
			"需处理",
		},
		"findingTitleDrift": {
			"{name} changed",
			"{name} 有改动",
		},
		"findingTitleNoReceipt": {
			"{name} has no install record",
			"{name} 没有安装记录",
		},
		"findingTitleFingerprint": {
			"{name} cannot be checked",
			"无法检查 {name}",
		},
		"findingTitleDangling": {
			"{name} lost its folder",
			"{name} 链接的目录已丢失",
		},
		"findingTitleEmpty": {
			"{name} has no commands",
			"{name} 缺少可执行命令",
		},
		"findingTitleEnvKeys": {
			"{name} cannot be set up",
			"{name} 无法配置环境",
		},
		"findingTitleInterrupted": {
			"{name} is half installed",
			"{name} 未安装完成",
		},
		"findingTitlePluginMissing": {
			"{name} has no plugin",
			"{name} 缺少插件",
		},
		"findingTitleIncompatible": {
			"{name} needs a newer vfox",
			"{name} 需要更新版本的 vfox",
		},
		"findingTitleAlias": {
			"{name} has a broken alias",
			"{name} 有失效的别名",
		},
		"findingTitleShadowed": {
			"{name} is shadowed on PATH",
			"{name} 在 PATH 上被遮盖",
		},
		"findingTitleUnusable": {
			"A vfox folder cannot be used",
			"vfox 的目录无法使用",
		},
		"findingSeverityError": {
			"Error",
			"错误",
		},
		"findingSeverityWarning": {
			"Warning",
			"警告",
		},
		"findingSeverityNotice": {
			"Notice",
			"提示",
		},
	})
}
