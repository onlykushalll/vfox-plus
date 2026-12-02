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
// says when vfox cannot run there, or an SSH host cannot be reached. Its screens'
// group owns it, and no other group edits it.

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
		"envKindSsh": {
			"SSH host",
			"SSH 主机",
		},
		"envNotConnected": {
			"Not connected",
			"未连接",
		},
		"envConnect": {
			"Connect",
			"连接",
		},
		"envConnecting": {
			"Connecting…",
			"正在连接…",
		},
		"envConnectFailed": {
			"Cannot connect to {name}: {reason}",
			"无法连接 {name}：{reason}",
		},
		"envNotConnectedTitle": {
			"{name} is not connected",
			"尚未连接 {name}",
		},
		"envNotConnectedBody": {
			"The computer connects only when you ask, with its SSH configuration, keys and agent. It asks for a password or verification code there when needed.",
			"只有你要求时，电脑才会用它的 SSH 配置、密钥和代理连接；需要时会在电脑上询问密码或验证码。",
		},
		"sshConnectingBody": {
			"If the host asks for a password or a verification code, enter it on the computer.",
			"如果主机要求密码或验证码，请在电脑上输入。",
		},
		"sshShortAuthentication": {
			"Sign-in failed",
			"登录失败",
		},
		"sshShortUnknownHostKey": {
			"Unknown host key",
			"主机密钥未知",
		},
		"sshShortChangedHostKey": {
			"Host key changed",
			"主机密钥已变更",
		},
		"sshShortUnreachable": {
			"Unreachable",
			"无法访问",
		},
		"sshShortUnsupported": {
			"Unsupported system",
			"系统不受支持",
		},
		"sshShortNoClient": {
			"ssh not found",
			"未找到 ssh",
		},
		"sshShortFailed": {
			"Connection failed",
			"连接失败",
		},
		"sshFailureTitle": {
			"Cannot connect to {name}",
			"无法连接 {name}",
		},
		"sshFailureAuthentication": {
			"The host refused the sign-in. Check the password or verification code entered on the computer, or configure an SSH key or agent there, then retry:",
			"主机拒绝了登录。请检查在电脑上输入的密码或验证码，或在电脑上配置 SSH 密钥/代理后重试：",
		},
		"sshFailureUnknownHostKey": {
			"Its host key is not known yet. Connect once in a terminal on the computer to check and accept it:",
			"它的主机密钥尚未知。请先在电脑的终端中连接一次，核对并接受它：",
		},
		"sshFailureChangedHostKey": {
			"Its host key changed: someone may be in the way, or it was reinstalled. Check it in a terminal on the computer:",
			"它的主机密钥已变更：可能有人在中间截获，或主机重装过。请在电脑的终端中核实：",
		},
		"sshFailureUnreachable": {
			"Check its address, the network and that an SSH server runs there.",
			"请检查它的地址和网络，并确认其上运行着 SSH 服务器。",
		},
		"sshFailureUnsupported": {
			"vfox+ manages Linux and macOS over SSH, not Windows or other systems.",
			"vfox+ 通过 SSH 管理 Linux 和 macOS，不支持 Windows 等其他系统。",
		},
		"sshFailureNoClient": {
			"Install the OpenSSH client on the computer, then try again.",
			"请在电脑上安装 OpenSSH 客户端，然后重试。",
		},
		"sshFailureFailed": {
			"ssh failed on the computer. The details say why.",
			"电脑上的 ssh 执行失败，原因见详细信息。",
		},
		"sshDetails": {
			"Details",
			"详细信息",
		},
		"errReadOnly": {
			"vfox here is older than 1.1.0. Upgrade it to make changes.",
			"此处的 vfox 低于 1.1.0，升级后才能修改。",
		},
	})
}
