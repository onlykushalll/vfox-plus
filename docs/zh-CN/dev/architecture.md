# 架构

> [English](../../en/dev/architecture.md)

vfox-plus 是 [vfox](https://vfox.dev) 命令行工具的图形化前端。它使用
[mygo](https://github.com/egoist/mygo)（Go 桌面应用框架）及其原生用户界面构建：
无 Web 视图、无 HTML、无 JavaScript。mygo 从 flexbox 布局的元素出发，用自研渲染器
绘制窗口，经 GTK 3 打开，无需 C 编译器。

## 仓库布局

```mermaid
---
config:
  theme: base
  themeVariables:
    fontFamily: "system-ui, -apple-system, 'Segoe UI', 'Noto Sans', 'Noto Sans CJK SC', 'PingFang SC', 'Microsoft YaHei', sans-serif"
    lineColor: "#7C79A8"
    primaryColor: "#FFE9D0"
    primaryBorderColor: "#F28C1B"
    primaryTextColor: "#3B2200"
    clusterBkg: "#F4F2FF"
    clusterBorder: "#B9B3F5"
    titleColor: "#1E1470"
    edgeLabelBackground: "#FFFFFF"
  flowchart:
    curve: basis
    wrappingWidth: 320
    subGraphTitleMargin:
      top: 10
      bottom: 8
---
flowchart TB
    accTitle: 仓库布局
    accDescr: docs 存放文档，shared 存放应用使用的资源，mygo 是应用、Docker 镜像的网关和手机端应用，.github 是 CI 工作流。
    subgraph docs["<b>docs/</b> · 全部文档，先按语言、再按受众分类"]
        direction LR
        d1("<b>en/user/</b><br/>用户指南：安装、使用、<br/>远端与安卓") ~~~ d2("<b>en/dev/</b><br/>开发者规约<br/>（本文档在这里）") ~~~ d3("<b>zh-CN/user/</b><br/>简体中文用户指南") ~~~ d4("<b>zh-CN/dev/</b><br/>简体中文开发者规约")
    end
    subgraph shared["<b>shared/</b> · 应用使用的机器可读资源"]
        direction LR
        s1("<b>i18n/</b><br/>翻译目录<br/>（ARB：带 ICU 消息的 JSON）") ~~~ s2("<b>icons.json</b><br/>界面使用的<br/>Material Symbols") ~~~ s3("<b>fixtures/</b><br/>捕获的 vfox 输出<br/>及期望解析结果") ~~~ s4("<b>test-plugin/</b><br/>对真实 vfox 做端到端测试的<br/>离线 vfox 插件")
        s5("<b>packaging/linux/</b><br/>桌面入口、AppStream 元数据和图标，<br/><code>vfxtool build-deb</code> 打包") ~~~ s6("<b>packaging/windows/</b><br/>MSIX 清单、徽标和 bundle 布局，<br/>为 Windows 11 打包，<br/><code>vfxtool build-msix</code>") ~~~ s7("<b>tooling/</b><br/><code>vfxtool</code>：构建、测试、<br/>打包一切的 Go 工具") ~~~ s8("<b>sandbox/</b><br/>Docker 沙箱的共享部分")
    end
    subgraph code["<b>应用</b>与<b>自动化</b>"]
        direction LR
        m("<b>mygo/</b><br/>桌面应用及其远程服务器（Go；不接受任何参数），<br/>以及 Docker 镜像的网关") ~~~ a("<b>mygo/phone/</b><br/>手机端应用：mygo 的<br/>安卓原生应用") ~~~ g("<b>.github/</b><br/>CI 与发布工作流：仓库检查、构建、<br/>手机端应用、内存报告、开发容器、<br/>沙箱和发布")
    end
    docs ~~~ shared ~~~ code

    classDef docs fill:#E4E0FF,stroke:#5A4BE8,color:#1E1470,stroke-width:1.5px,rx:12,ry:12
    classDef shared fill:#FFE9D0,stroke:#F28C1B,color:#3B2200,stroke-width:1.5px,rx:12,ry:12
    classDef app fill:#D9F2EA,stroke:#13836B,color:#06332A,stroke-width:1.5px,rx:12,ry:12
    classDef ci fill:#ECEBF3,stroke:#8E8BA8,color:#2B2840,stroke-width:1.5px,rx:12,ry:12
    class d1,d2,d3,d4 docs
    class s1,s2,s3,s4,s5,s6,s7,s8 shared
    class m,a app
    class g ci
    style docs fill:#F4F2FF,stroke:#B9B3F5,stroke-width:1.5px,rx:16,ry:16
    style shared fill:#F4F2FF,stroke:#B9B3F5,stroke-width:1.5px,rx:16,ry:16
    style code fill:#F4F2FF,stroke:#B9B3F5,stroke-width:1.5px,rx:16,ry:16
```

应用从 `shared/` 读取共享资源，从不复制，保证翻译或夹具只改一处。

## 分层

应用分三层，依赖只向下。

```mermaid
---
config:
  theme: base
  themeVariables:
    fontFamily: "system-ui, -apple-system, 'Segoe UI', 'Noto Sans', 'Noto Sans CJK SC', 'PingFang SC', 'Microsoft YaHei', sans-serif"
    lineColor: "#7C79A8"
    primaryColor: "#FFE9D0"
    primaryBorderColor: "#F28C1B"
    primaryTextColor: "#3B2200"
    clusterBkg: "#F4F2FF"
    clusterBorder: "#B9B3F5"
    titleColor: "#1E1470"
    edgeLabelBackground: "#FFFFFF"
  flowchart:
    curve: basis
    wrappingWidth: 320
    subGraphTitleMargin:
      top: 10
      bottom: 8
---
flowchart TB
    accTitle: 应用的分层
    accDescr: UI 依赖 State，State 依赖 Core，Core 以子进程运行 vfox 命令行。
    subgraph UI["<b>UI</b> · mygo/ui"]
        direction LR
        ui1(["页面"]) ~~~ ui2(["组件<br/>ui/kit"]) ~~~ ui3(["主题<br/>ui/mcu · ui/shapes"]) ~~~ ui4(["动效"]) ~~~ ui5(["平台集成"])
    end
    subgraph State["<b>State</b> · mygo/state"]
        direction LR
        st1(["设置"]) ~~~ st2(["vfox 可用性"]) ~~~ st3(["已安装 SDK"]) ~~~ st4(["插件仓库"]) ~~~ st5(["配置"]) ~~~ st6(["任务队列"]) ~~~ st7(["各运行环境<br/>的模型"])
    end
    subgraph Core["<b>Core</b> · mygo/core · 无 UI 框架"]
        direction LR
        co1(["模型"]) ~~~ co2(["进程运行器"]) ~~~ co3(["vfox 客户端与<br/>输出解析"]) ~~~ co4(["设置存储"]) ~~~ co5(["运行环境<br/>core/env"])
    end
    UI --> State --> Core
    Core -->|"子进程"| vfox(["各运行环境中的<br/>vfox 命令行"])

    classDef ui fill:#E4E0FF,stroke:#5A4BE8,color:#1E1470,stroke-width:1.5px
    classDef state fill:#FFE9D0,stroke:#F28C1B,color:#3B2200,stroke-width:1.5px
    classDef core fill:#D9F2EA,stroke:#13836B,color:#06332A,stroke-width:1.5px
    classDef ext fill:#17123F,stroke:#17123F,color:#FFFFFF,stroke-width:1.5px
    class ui1,ui2,ui3,ui4,ui5 ui
    class st1,st2,st3,st4,st5,st6,st7 state
    class co1,co2,co3,co4,co5 core
    class vfox ext
    style UI fill:#F4F2FF,stroke:#B9B3F5,stroke-width:1.5px,rx:16,ry:16
    style State fill:#F4F2FF,stroke:#B9B3F5,stroke-width:1.5px,rx:16,ry:16
    style Core fill:#F4F2FF,stroke:#B9B3F5,stroke-width:1.5px,rx:16,ry:16
    linkStyle default stroke-width:2px
```

**Core** 是不依赖 UI 框架的纯 Go，包含：

- 领域模型（`InstalledSdk`、`PluginInfo`、`AvailablePlugin`、
  `AvailableVersion`、`ConfigEntry`、`UseScope`）；
- *进程运行器*接口，按平台进程 API 实现，另有在其他运行环境中运行进程的实现；测试用脚本化替身；
- 电脑之外的[运行环境](environments.md)（`core/env`）：发现它们，在其中运行 vfox、读取文件；
- *vfox 客户端*：组装命令行、运行只读查询并解析输出，把改变状态的操作描述为
  *命令*（值）而不直接执行；
- *设置存储*；
- 带 ICU 消息的*翻译目录*（`core/i18n`）；
- *插件配置档案*（`core/profile`），见下；
- 其他工具安装的 SDK（`core/installs`，在档案列出的位置查找，其他环境里由 `core/env` 查找；见
  [机器上的 SDK](vfox-cli-contract.md#机器上的-sdk)）；
- [安装 vfox](vfox-cli-contract.md#安装-vfox)（`core/vfoxinstall`）。

它用 `shared/fixtures` 测试。

**State** 把 core 结果变成 UI 可观察状态。`Workspace` 保存设置、任务队列，以及每个[运行环境](environments.md)的模型（`EnvModel`：它的 vfox、已安装 SDK、插件仓库、配置和健康状况），首次用到时创建。最重要的是*任务队列*：每个改变状态的命令（安装、卸载、使用、取消使用、添加、移除、更新）都排队，**每个运行环境一次执行一个**，因为 vfox 不锁数据目录。每个任务流式输出进程内容、提取下载进度、保留有界日志并总结失败。任务结束重载它所在环境的已安装 SDK。

**UI** 按[界面规约](ui-spec.md)和[设计系统](design-system.md)渲染状态。桌面集成
（浏览器、文件选择器、剪贴板、强调色）藏在小*平台服务*接口后，UI 测试可替换。
Material 3 Expressive 组件在 `ui/kit`，基于 mygo 元素与无样式部件；
配色（`ui/mcu`，Material 颜色工具的 Go 移植）与形状（`ui/shapes`，
`androidx.graphics.shapes` 的 Go 移植）和 `core`、`state` 一样是无 UI 框架的纯 Go。

源码中三层是 `mygo/core`、`mygo/state`、`mygo/ui`
（`ui/kit`、`ui/mcu`、`ui/shapes` 属 UI 层）；`core` 不知道其它层，`state` 只知道
`core`。

## 插件配置档案

vfox 对每个插件都用同样的方式列出、安装、选择与移除版本，但插件提供的更多，这些在 vfox 的输出里一点也看不出来：
`vfox search java tem` 列出 Java 的一个发行版，而 `vfox search java` 只列出 OpenJDK；`nodejs@24` 安装最新的
Node.js 24；插件还会读取把下载指向镜像的环境变量与 `.nvmrc` 之类的版本文件。不了解这些，界面只能提供所有插件共有的功能，
第一版的 Web 界面就是这样只显示了 Java 的 OpenJDK 列表（[#43](https://github.com/version-fox/vfox-plus/issues/43)）。

*配置档案*把这些写成三个界面共用的数据：搜索的选项、安装的简写、变量、版本文件、筛选、版本名的读法，以及两种语言的说明、
须知和链接。[插件配置档案](profiles.md)说明格式、来源（用户、插件自带的 `lib/vfox-plus.json`、在线目录、应用内置与推断）
和安全规则。代码里：

- `core/profile` 读取、检查并合并档案，是无 UI 框架的纯 Go；`core/profile/builtin` 是应用内置的档案，由
  `vfxtool prepare` 从 `shared/profile/plugins` 复制进资源。
- `state.Workspace` 用内置档案、用户档案和在线目录缓存（`profile.Catalog`）创建注册表，并在后台刷新在线目录；
  端到端构建不带在线目录。每个 `state.EnvModel` 按自己运行环境的平台使用它（`Profiles`）。
- `state.SdkDetailController` 先按 vfox 里的名称查找插件的档案，再按 `vfox info` 报告的名称查找（用
  `vfox add --alias` 添加的插件仍有档案）；读取已安装插件的文件（`Files`：自带档案、Lua 读取的设置、能否检测已装版本），
  两者到达或注册表变化时重新查找；搜索随之改变时重新列出版本。界面显示的是 `EffectiveProfile`，包含推断部分与按版本列表生成的筛选。
- 控制器保存所选的搜索与筛选。`SetSearch` 会忘掉之前的列表与筛选（有人要列表时才加载）；`ChooseSearch` 对用户所做的
  选择同样处理，并交给 `SearchMemory`，`Workspace` 用 `searches` 设置实现它，所以选择在详情关闭和重启后仍在，各个界面
  也一致。`EnvModel.SetPluginVariable` 按变量检查值，存入该运行环境的额外环境变量，那里的每个 vfox 进程都带着它运行；
  对应用没有内置的值，界面会先询问（`Variable.NeedsConfirmation`）。

档案里的文字用两种语言写在数据旁边，而不放进翻译目录，因为 Web 界面通过 HTTP 获取它们，页面本身也不带翻译目录。

## 与 vfox 对话

GUI 从不直接读写 vfox 文件，一切走命令行，见
[CLI 契约](vfox-cli-contract.md)。这让 GUI 跨 vfox 版本保持正确，也让 vfox 保持
自身不变式。契约还列出解析器必须容忍的现行 vfox 输出 quirks。

只读查询并发跑且便宜（每次约 10 ms）；只有 `vfox search` 和 `vfox available`
可能联网。在其他[运行环境](environments.md)中，同样的命令经 `wsl.exe`、`docker exec` 或 `ssh` 运行。

在 Windows 上，应用是窗口子系统的程序（`-H=windowsgui`），启动任何进程都不带控制台窗口（`core.HideConsole`）：
否则每运行一次 `vfox`、`wsl.exe`、`docker.exe`、`ssh.exe` 或 `cloudflared`，屏幕上就会闪现一个控制台。

## 设置

GUI 自身设置存为 JSON：

- Linux：`$XDG_CONFIG_HOME/vfox-plus/settings.json`（默认
  `~/.config/vfox-plus/settings.json`）；
- Windows：`%APPDATA%/vfox-plus/settings.json`。

| 键 | 类型 | 默认 | 含义 |
| --- | --- | --- | --- |
| `theme` | string | `"system"` | `system`、`light` 或 `dark`。 |
| `useSystemColor` | boolean | `true` | 从桌面强调色派生颜色。 |
| `seedColor` | integer (ARGB) | `0xFFF28C1B` | 不用强调色时的种子颜色。 |
| `motion` | string | `"system"` | `system`、`full` 或 `reduced`：窗口动多少（见[动效](design-system.md#动效)）。 |
| `language` | string | `"system"` | `system`、`english` 或 `simplifiedChinese`。 |
| `vfoxExecutable` | string | 无 | 电脑上的 vfox 路径；无表示自动探测。 |
| `extraEnvironment` | object | `{}` | 给电脑上 vfox 的额外环境变量，如镜像。 |
| `environments` | object | 无 | 其他[运行环境](environments.md)的 `vfoxExecutable` 与 `extraEnvironment`，以环境 ID 为键：`{"wsl:Ubuntu": {"extraEnvironment": {}}}`。 |
| `sshHosts` | array | 无 | 用户添加的 [SSH 主机](environments.md#ssh-主机)，按添加顺序：`[{"id": "ssh:0123456789ab", "name": "Build box", "destination": "ci@build.example.com", "port": 2222, "identityFile": "~/.ssh/build"}]`，其中 `port` 和 `identityFile` 可以没有。无效的条目忽略。 |
| `railExpanded` | boolean | `false` | 导航栏是否显示标签。 |
| `overviewList` | boolean | `false` | 总览是否用列表显示正在使用的内容，而不画[地图](ui-spec.md#总览)。 |
| `lightweight` | boolean | `false` | 其他设备可以连接时，关闭窗口后应用不退出，继续无窗口运行。 |
| `webRemote` | boolean | `false` | 允许网络中的其他设备通过 HTTPS 连接：Docker 网关、手机与其他电脑。 |
| `webInterface`、`remoteAccess` | boolean | 无 | 已退役：应用不在自己的电脑上提供 Web 界面。只读，用来让它们从文件中被丢弃，且从不写入。 |
| `webPort` | integer | 无 | 其他设备连接的端口，1024 到 65535；无表示 8369。 |
| `webCertificate`、`webKey` | string | 无 | 其他设备得到的证书与私钥的 PEM 文件；无表示由应用自己生成证书。 |
| `webPublicAddress` | string | 无 | 别的东西（反向代理、隧道或网关）为其他设备发布服务器的地址，如 `https://vfox.example.com`。配对链接与二维码随之使用它。 |
| `searches` | object | `{}` | 为某个插件选择的搜索列表，以插件名为键：`{"java": "tem"}`。默认值没有条目。 |
| `updateMirror`     | string          | `""`         | GitHub 镜像前缀，如 `https://gh-proxy.org/`。空为直连。用于自身更新与插件配置档案。 |

未知键必须保留或忽略，不得拒绝。

vfox 配置（代理、仓库、存储目录等）**不是**这些设置的一部分：它属于 vfox，经
`vfox config` 编辑。

## 查找 vfox

未配置可执行文件时，GUI 先搜 `PATH`，再搜桌面启动器 `PATH` 常缺的常见安装位置：

- Linux：`/usr/local/bin`、`/usr/bin`、`~/.local/bin`、`~/bin`、
  `~/.linuxbrew/bin`、`/home/linuxbrew/.linuxbrew/bin` 和 `/snap/bin`，找 `vfox`；
- macOS（例如 [SSH 主机](environments.md#ssh-主机)）：Linux 的各处以及 `/opt/homebrew/bin`；
- Windows：`%ProgramFiles%/vfox`、`%LOCALAPPDATA%/Programs/vfox`、
  `%LOCALAPPDATA%/Microsoft/WindowsApps`、`~/scoop/shims` 和 `~/.vfox/bin`，找
  `vfox.exe`（`PATH` 按 `;` 分隔，条目可以带引号）。Windows 的变量名不区分大小写：它把 `PATH` 写作 `Path`。

用户也可自选可执行文件。vfox 缺失或损坏时，GUI 说明如何安装，并保持设置可达。
[其他运行环境](environments.md#查看内部)用各自的 `PATH` 在同样的位置查找。

## 自身更新

`core/update` 检查 `version-fox/vfox-plus` 的 GitHub releases 并下载对应平台的包：`GET
https://api.github.com/repos/version-fox/vfox-plus/releases/latest` 给出最新标签与附件，下载走
`https://github.com/.../releases/download/...`，可按 `updateMirror` 设置（如 `https://gh-proxy.org/`）加前缀，
github.com 慢的地方走镜像。检查本身直连，镜像只用于下载，镜像失败回退直连。下载不自行安装：`.deb` 留给 `dpkg`，
`.msixbundle` 留给安装器。发布工作流发布的就是下面这些附件名。
`TestPlatformAssetPrefersDebAndFallsBackToTarball` 锁定首选与回退之间的选择：

| 平台 | 首选 | 回退 |
| --- | --- | --- |
| Linux amd64 | `vfox-plus_<版本>_amd64.deb` | `vfox-plus-<版本>-linux-x64.tar.gz` |
| Linux arm64 | `vfox-plus_<版本>_arm64.deb` | `vfox-plus-<版本>-linux-arm64.tar.gz` |
| Windows x64/arm64 | `vfox-plus_<版本>_x64.msix` / `vfox-plus_<版本>_arm64.msix` | `vfox-plus_<版本>.msixbundle` |

发布的其他附件（APK、snap、Windows 可执行文件压缩包与 `vfxtool.exe`）不提供下载，检查只认上面的名字。

桌面启动时静默检查一次，结果填入设置页；设置页的更新区（`updateSection`）有检查按钮、镜像输入框、
下载按钮和旁边的发布页链接。只有比 `ui.Version` 新的版本才显示下载，否则显示已是最新。远程 API 带着
`updateMirror` 设置（`GET` 与 `PUT /api/settings`），其他设备的界面都不检查更新：更新属于应用所在的机器。

## 依赖

运行时依赖必须属于 Apache 软件基金会许可证分类的 A 或 B 类
（见 <https://www.apache.org/legal/resolved>）：ASF 产品允许的即可——宽松许可证
（如 Apache-2.0、MIT、BSD、Unlicense）或弱 copyleft 许可证（如 MPL-2.0、
EPL-2.0）。X 类（GPL、AGPL 等强 copyleft）排除在外。
B 类依赖按自身许可证及其条件发布（声明保留、源码可得）；应用原样链接。应用框架
mygo 为 MIT 许可证，其链接的 Go 模块 purego 为 Apache License 2.0，文本塑形
`go-text/typesetting` 为 Unlicense 或 BSD，`golang.org/x` 模块与 Go 标准库为 BSD；
TOML 解析器 `BurntSushi/toml`（MIT，vfox 用的同一个）读取项目的 `.vfox.toml`；
二维码编码器 `skip2/go-qrcode`（MIT）把设置里的配对链接编码成
二维码供手机端扫描；二维码解码器 `makiuchi-d/gozxing`（MIT，ZXing 的 Go 移植）读取照片里的二维码，供手机端配对；`mygo/ui/mcu` 与 `mygo/ui/shapes` 中的移植代码来自 Apache License 2.0 与 MIT 许可证
的库，声明随应用发布（[`mygo/NOTICE.txt`](../../../mygo/NOTICE.txt)）。应用不链接 LGPL 的
GTK 3、GLib、Pango 和 Cairo：mygo 启动时从系统加载，包按
`vfxtool runtask`（`shared/tooling/internal/runtask`）声明依赖。托盘图标在 Linux 上不需要系统的库：
应用用 `godbus/dbus`（BSD-2-Clause）通过会话总线说 StatusNotifierItem 协议，由桌面的面板画出图标（见[托盘](#托盘)）。公网隧道运行
`cloudflared`（Apache-2.0），只有当人开启隧道时应用才下载它（见[远端前端](#远端前端)）。`mygo` 中 SSH 主机的测试还使用 `golang.org/x/crypto`（SSH 服务器，BSD-3-Clause），应用从不构建它。应用不含 X 类
强 copyleft 代码；若有 B 类弱 copyleft 依赖，按其许可证发布。`shared/tooling`
中的构建工具（`vfxtool`，不随应用发布）还用 `go-github`（内存报告的 GitHub API）、
`nfpm`（Debian 打包库）、`go-licenses`（许可证分类）、`go-getter`（带校验和的断点续传，用于包预取与图标的 npm 包）、`chromedp`
（启动 Chrome 并讲 DevTools Protocol，用于 Web 堆的测量与 Web 界面的截图，MIT）、`golang.org/x/image`
（绘制 Windows 徽标的矢量光栅化库，BSD-3-Clause）、`golang.org/x/tools`（覆盖率文件的解析器，
BSD-3-Clause）、`golang.org/x/sys`
（`vfxtool sign-msix` 的 Windows 调用：提权用的令牌、证书库；BSD-3-Clause）与 `godbus/dbus`（会话总线，端到端测试用它做
替身托盘宿主，以及向 GNOME Shell 提问；BSD-2-Clause），均为 A 类。图标是 Google 的 Material Symbols Rounded（Apache-2.0），由 `vfxtool prepare` 从
`shared/icons.json` 锁定的 npm 包 `@iconify-json/material-symbols` 切出：该包在构建时下载并校验，
不链接，只有所用符号的 SVG 被嵌入。
Windows `.msix` 与 `.msixbundle` 无额外运行时依赖：Go 可执行文件自包含，包自带徽标。
优先用平台与技术官方库而非第三方包，依赖声明旁注明用途。

## 内存

低内存占用是项目目标。应用：

- 列表懒加载（仅 Node.js 版本列表就近 900 条）；
- 每个已完成任务只在内存保留最新 500 行（运行时保留 2000 行），已完成任务
  最多记 50 条；失败任务的完整日志落盘，只保留最新 20 个文件；
- 只打包使用的图标（63 个符号，描边与填充各一，SVG 共约 70 KB，首次绘制时才解析）；
- 不可见动画停止，桌面不画转场，因为它的图层一直占着内存（见[设计系统](design-system.md#动效)）；
- 最后一帧两秒后，归还绘制时撑大的 Go 堆；
- 不缓存 vfox 可廉价重产的数据；
- 没有窗口时，告诉系统它暂时不要自己文件的页（常驻内存少 11 MB），Go 调度器最多用四个处理器，
  因为每个处理器都带着自己的内存缓存（见[内存页](memory.md#轻量模式)）。

[内存页](memory.md)记录应用占用。

## 远端前端

应用是桌面应用，没有命令行：不接受任何参数，它还做什么由设置决定。其中之一是是否允许其他设备连接。
`mygo/pair` 包放着给它们用的服务器，由 `Host` 按设置运行；窗口和已配对页面都会改写这些设置。应用不在它所在的电脑上提供
Web 界面：Docker 网关把界面提供给浏览器；手机端应用则是同一 API 的原生客户端，有自己的界面。

```mermaid
---
config:
  theme: base
  themeVariables:
    fontFamily: "system-ui, -apple-system, 'Segoe UI', 'Noto Sans', 'Noto Sans CJK SC', 'PingFang SC', 'Microsoft YaHei', sans-serif"
    lineColor: "#7C79A8"
    primaryColor: "#FFE9D0"
    primaryBorderColor: "#F28C1B"
    primaryTextColor: "#3B2200"
    clusterBkg: "#F4F2FF"
    clusterBorder: "#B9B3F5"
    titleColor: "#1E1470"
    edgeLabelBackground: "#FFFFFF"
  flowchart:
    curve: basis
    wrappingWidth: 320
    subGraphTitleMargin:
      top: 10
      bottom: 8
---
flowchart TB
    accTitle: 设置如何决定其他设备能否连接
    accDescr: Host 读取设置 webRemote、webPort 与证书。webRemote 开启时，它为 Docker 网关、手机与其他电脑运行一个 HTTPS 服务器。窗口生成配对链接，已配对的页面则修改设置。
    set(["<b>设置</b><br/>webRemote · webPort<br/>webCertificate · lightweight"]) --> host("<b>pair.Host</b><br/>跟随设置，<br/>立即启动与停止")
    rem("<b>远程服务器</b><br/>0.0.0.0，设置里的端口，<br/>只讲 HTTPS，<br/>会话 24 小时")
    host -->|webRemote| rem
    rem --> b2(["<b>网关、手机<br/>与其他电脑</b>"])
    win(["<b>窗口</b><br/>配对手机"]) -->|"RemoteLink"| host
    web(["<b>已配对的页面</b><br/>其他设备 · 轻量模式 · 退出"]) -->|"PUT /api/web · POST /api/quit"| set

    classDef cfg fill:#E4E0FF,stroke:#5A4BE8,color:#1E1470,stroke-width:1.5px
    classDef own fill:#FFE9D0,stroke:#F28C1B,color:#3B2200,stroke-width:1.5px,rx:12,ry:12
    classDef client fill:#17123F,stroke:#17123F,color:#FFFFFF,stroke-width:1.5px
    class set,win,web cfg
    class host,rem own
    class b2 client
    linkStyle default stroke-width:2px
```

- **其他设备**（`webRemote`）在 `0.0.0.0` 和设置里的端口上起服务器，只讲 HTTPS，没有证书 `pair.NewServer`
  拒绝启动。证书是 `webCertificate` 与 `webKey` 指定的那一份，或由应用在设置旁为自己生成的（`EnsureServerCert`），
  设置里显示它的指纹供核对。*配对手机*为它生成链接（`Host.RemoteLink`），链接里带用户选的本机地址，并画成二维码
  （`pair.QRMatrix`）。关闭它会关掉服务器和它持有的所有连接，已配对页面的 server-sent events 也在内，会话随之结束。
  端口被占用，或证书加载失败，设置会用 `Status.RemoteError` 说明。
- **公网地址**让电脑所在网络之外的设备也能连接。设置 `webPublicAddress` 写明用户自己的反向代理、隧道或网关在哪里发布服务器。
  设置里的开关*公网隧道*则改用 Cloudflare 快速隧道发布（`pair.Tunnel`），开启前先确认：应用运行 `cloudflared`（依次取
  `VFOX_PLUS_CLOUDFLARED` 指定的、应用旁边的、下载过的与 `PATH` 上的；都没有时下载一次固定版本并用 SHA-256 校验，
  见 `pair/cloudflared.go`），取它打印的随机 `trycloudflare.com` 地址，随服务器一起结束。配对链接与二维码带的是公网地址。
- **设置立即生效。**`Host` 监听设置并应用差异（`Host.Apply`）；它再通知自己的监听者，窗口据此重绘，已配对的页面通过
  `web` 事件得知。
- **已配对的页面**可以改变其他设备如何连接，并退出应用（`PUT /api/web`、`POST /api/quit`，仅限同源且已配对）。
- **端到端构建**（`e2e` 标签）在 `VFOX_PLUS_E2E_LINK` 指定了存放链接的文件时，还会启动一个回环服务器（`LocalLink`）。那个链接用来把网关与应用配对，工具经由该网关为界面拍照与测量。发布的构建没有它
  （`mygo/pair/loopback_e2e.go` 与 `loopback_off.go`）。

### 窗口与轻量模式

每个用户运行一个应用。mygo 的 `RequestSingleInstanceLock` 让第二个应用把自己的启动转交给第一个
并结束，第一个打开窗口（`App.showWindow`），已有窗口则把它带到前台。端到端构建由测试启动，
无论机器上还有什么在运行，所以跳过这把锁。

```mermaid
---
config:
  theme: base
  themeVariables:
    fontFamily: "system-ui, -apple-system, 'Segoe UI', 'Noto Sans', 'Noto Sans CJK SC', 'PingFang SC', 'Microsoft YaHei', sans-serif"
    lineColor: "#7C79A8"
    primaryColor: "#FFE9D0"
    primaryBorderColor: "#F28C1B"
    primaryTextColor: "#3B2200"
    clusterBkg: "#F4F2FF"
    clusterBorder: "#B9B3F5"
    titleColor: "#1E1470"
    edgeLabelBackground: "#FFFFFF"
  flowchart:
    curve: basis
    wrappingWidth: 320
    subGraphTitleMargin:
      top: 10
      bottom: 8
---
stateDiagram-v2
    accTitle: 窗口与轻量模式
    accDescr: 应用带着窗口启动。关闭窗口时应用退出，除非轻量模式开启且其他设备可以连接，此时它无窗口继续运行，释放窗口占用的东西，并在托盘里放一个图标。在图标的菜单里选打开，或再次启动应用，会重新打开窗口；从图标的菜单、设置、已配对的页面退出，或收到信号，应用结束。
    direction LR
    [*] --> window: 启动
    window --> quit: 关闭窗口，<br/>轻量模式关闭<br/>或没有其他设备
    window --> background: 关闭窗口，<br/>轻量模式开启且<br/>其他设备已允许
    background --> window: 托盘图标 ·<br/>再次启动
    background --> quit: 退出 · 信号
    window --> quit: 退出
    quit --> [*]

    classDef busy fill:#FFE9D0,stroke:#F28C1B,color:#3B2200,stroke-width:1.5px
    classDef stop fill:#ECEBF3,stroke:#8E8BA8,color:#2B2840,stroke-width:1.5px
    class window busy
    class background busy
    class quit stop
```

关闭最后一个窗口（`OnWindowAllClosed`）会让应用退出，除非 `Settings.Lightweight` 开启且
`Host.Status().Remote`。此时 `App.releaseWindow` 放掉窗口占用的全部东西（控件、页面、列表、任务上的监听、
本为窗口准备的工作），在托盘里放上图标（见[托盘](#托盘)），并把 Go 的内存还给系统，两秒后如果窗口仍关着，
再告诉系统它暂时不要自己文件的页（`App.scheduleTrim`，见
[内存页](memory.md#应用对文件页做了什么)）；之后打开的窗口从干净状态开始。任务、给其他设备的服务器及其会话继续，因为它们不属于窗口。mygo 的界面库（GTK 3 及其库）仍留在内存里，所以轻量模式
只省几 MB，而不是大部分内存（见[内存页](memory.md#轻量模式)）。

即使两个模型同机并存（如两个用户的应用共用一个 vfox 数据目录，或端到端测试），变更命令依然
串行：每条任务在 vfox 进程运行时持有跨进程锁（设置旁 `tasks.lock`，`core.ProcessLock`），
进程内队列之外再加一道。

### 托盘

应用没有窗口时，由托盘里的一个图标代表它。它在应用测试的两种桌面上受支持：Windows 11，图标在通知区域；
GNOME，由 Shell 的 AppIndicator 扩展把它显示在面板里（Ubuntu 默认启用这个扩展）。其他桌面不受支持：
KDE Plasma 和托盘是旧式（XEmbed）的桌面，请用户换到 GNOME，或者不用这个图标，没有图标时应用照常运行。
代码并不拒绝它们（Linux 上会话总线上有 StatusNotifierWatcher 就会创建图标；macOS 则是菜单栏），
但这些都没有测试，也不作承诺。菜单有*打开 vfox+*和*退出 vfox+*。没有窗口的进程原本缺少的两样东西，回到窗口的路和结束应用的路，由它提供。代码在
`mygo/ui/tray.go`，Linux 的图标在 `mygo/ui/tray_linux.go`，mygo 的图标在 `mygo/ui/tray_other.go`。

- **何时。**`App.releaseWindow` 在放掉窗口时创建图标（`showTray`），`App.openWindow` 把它移除
  （`hideTray`），所以应用有窗口时没有图标，内存最要紧的那个状态不为它占用任何东西。
- **身份。**Linux 上图标是 StatusNotifierItem 协议的一个条目，由代码自己（用 godbus）放到会话总线上，不通过桌面的库。
  条目带着应用的 ID，桌面凭它保存对这个图标的设置。每次出现都是会话总线上的一个新条目，用一个名字：
  `org.freedesktop.StatusNotifierItem-PID-N`，N 是计数器。打开窗口时放掉这个名字，桌面于是把图标从面板里拿掉并忘记该条目；
  再次关窗时，下一个名字的新条目出现。Windows 与 macOS 上，ID 保留用户给图标定下的位置（mygo 0.9.1 遵守这一点）。
  这是协议的做法，也是 GNOME Shell 能正确处理的做法。应用以前加载的库（libayatana-appindicator3）在应用的整个生命周期里只保留一个条目：
  GNOME Shell 对同一 ID 重新注册的条目保留着原来隐藏的指示器，图标在第一次出现之后就留在面板外，而且每次出现都会留下一个隐藏的指示器
  （每次约 1.6 MB 的 Shell 内存）。`vfxtool e2e-run tray-gnome` 检查这两点。
- **与窗口一样是一道接缝。**`desktop.newTray` 接收 `trayOptions`（PNG、提示文字、由标签与点击组成的条目、以及激活时做什么），
  返回 `trayIcon`（`Update`、`Destroy`）。`newNativeTray` 在 Linux 上把条目放到总线上，在 Windows 与 macOS 上调用 `mygo.NewTray`；
  测试用一个记录器（`fakeTray`）替换它，并由它点击条目。
- **回到窗口靠菜单。**Linux 上条目本身就是菜单（`ItemIsMenu`），点击图标即显示菜单，不需要激活。条目也实现了 `Activate`，
  供那些不显示菜单、而是对点击调用 `Activate` 的桌面使用，它同样打开窗口。
- **等待宿主。**图标由会话总线上的宿主显示，即 StatusNotifierWatcher。没有会话总线就没有图标。会话总线在、但上面没有
  谁拥有 `org.kde.StatusNotifierWatcher` 时，图标照常创建并等着，等待期间不占用与总线的连接：它保存文字与菜单，
  先等五秒，之后每次仍没有就加倍等待、最长一分钟（`waitForHost`），每次都用一条随即放掉的连接询问总线 watcher 有没有 owner，
  检查用的是 `NameHasOwner`，它不会启动服务。
  watcher 有了 owner 以后，图标才连上总线并显示，之后 watcher 每次重新启动都再接管一次（外壳重启时，它没有原来的图标）
  （`watchOwners`）。
- **没有托盘不算错误。**没有会话总线，或者向 watcher 注册失败：日志里一行（"no icon in the tray: ..."），应用不带图标继续运行。
  再次启动它，仍是回到窗口的路。
- **移除。**图标由一个 goroutine 在请求窗口的那次选择返回之后移除，因为桌面的库不指望菜单项的所有者在该项的处理函数里消失
  （`hideTray`）；应用结束时则立即移除（`OnWillQuit` → `removeTray`），因为 Windows 会一直显示已经退出的程序的图标，直到指针划过。
  在 Linux 上放掉名字同样把图标拿掉。
- **语言。**标签使用设置里的语言，而别的设备可以在没有窗口可画时修改它：设置上的一个监听（`refreshTray`）在语言变了时重写菜单。
- **图片。**`tray.png` 32×32 像素，是应用图标的狐狸，不带底板（橙色在浅色和深色面板上都看得清）。仓库里不放图片，所以由
  `vfxtool prepare` 用 `appicon.RenderFox` 绘制，`mygo/assets` 内嵌，与其他收集来的资源一样被 git 忽略。在 Linux 上，条目自己带着
  图片的像素（协议的 `IconPixmap`，alpha 在前），桌面不需要找文件。
- **打包。**图标什么也不链接，包也不为它声明库：应用通过会话总线说协议，图标由桌面的面板画出。

图标的内存开销见[内存页](memory.md#托盘图标)。它在四个层面上测试：

- **逻辑**：`ui` 的单元测试，把托盘换成一个记录器（`fakeTray`），由它选择条目；Linux 上条目本身（图片、菜单、总线上的名字）也有单元测试。
- **协议**：用一个替身托盘宿主，CI 的运行器需要它，因为运行器没有面板：工具链的 `trayhost` 包在会话总线上拥有
  `org.kde.StatusNotifierWatcher`，像 GNOME 的 AppIndicator 扩展那样读取条目及其 dbusmenu，并选择条目
  （godbus，BSD-2-Clause，是它唯一的依赖）。`vfxtool e2e-run tray`（`build` 任务的一步）关闭窗口，检查图标、它的 ID、
  提示文字、图片（条目自己带的像素，32×32 的狐狸，无底板）和菜单；选*打开 vfox+*（窗口回来，条目离开总线）；并确认应用不打开任何链接
  （一个注册为链接处理程序的、代替用户浏览器的程序什么也不会收到）；从菜单退出（应用以 0 结束，条目离开总线）。
  然后宿主重新启动一次，图标跟着新的宿主走；再之后，在窗口关闭时还没有宿主的地方运行应用，宿主出现以后图标由它接管（`tray-late`）。
- **Shell**：用真正的 GNOME Shell。`vfxtool gnome-session` 在 `shared/sandbox/gnome.Dockerfile` 的容器里，在没有屏幕的 Ubuntu GNOME Shell 50
  （mutter 无需 GPU 就能提供 Wayland）里运行一条命令，并启用 AppIndicator 扩展；`vfxtool e2e-run tray-gnome`（`tray-gnome` 任务运行）
  是对着它的场景：应用关闭窗口，Shell 在面板里为它放一个指示器并为它生成菜单（用 `org.gnome.Shell.Eval` 读取，Shell 在不安全模式下提供它），
  像用户那样选择*打开 vfox+*和*退出 vfox+*，做法是让扩展发出点击事件，应用照做。窗口回来时 Shell 隐藏图标；
  每次关窗后，面板里只剩当前的这一个指示器，上一次的已经离开。应用结束时它把图标撤掉，这一切之后 Shell 仍在运行。
- **Windows**：`run-windows` 任务在 Windows Server 2025（x64）与 Windows 11 ARM 上，用 Windows 的端到端构建，
  在运行器的桌面上（那里有 `explorer.exe` 及其任务栏）运行 `vfxtool e2e-run fake`、`vfxtool e2e-run python`、`vfxtool e2e-run plugins` 与 `vfxtool e2e-run tray`。
  窗口回来、应用结束按端到端构建的控制文件的要求发生，因为点击任务栏的图标不是程序该做的事。图标的位置由应用向桌面
  询问（mygo 的 `Tray.Bounds`，即 `Shell_NotifyIconGetRect`），应用为它创建的每个图标把答案写进日志：在
  Windows Server 2025 上，图标两次创建都在通知区域得到了位置。桌面能不能说出图标在哪，由场景自己添加的一个普通图标
  来查明，用 `Shell_NotifyIconW` 和每个程序都用的结构（`tray_windows_probe.go`），应用的图标拿它来对照。在 Windows 11
  ARM 的运行器上，shell 不接受任何程序的图标（连那个普通图标也被这个调用拒绝，而 `explorer.exe` 及其任务栏与测试在
  同一个桌面、会话和用户下），所以那里不检查图标的位置：场景用一条 NOTE 说明，并检查能检查的，也就是窗口和应用。
  场景的第一行会说它运行在哪个 Windows 上。

控制文件是端到端构建的 `VFOX_PLUS_E2E_CONTROL`：工具往里写 `close`、`show` 或 `quit`，应用就做用户用关闭按钮和
菜单的两个条目所做的事，并把文件删掉。mygo 的自动化插件没有关闭窗口的办法，Windows 也没有可发的信号。

### 服务器与手机端应用

给其他设备用的服务器（`mygo/pair` 包）提供一次性链接与会过期的会话。配对后的设备得到的是服务器的 API：
已安装 SDK 的安装/使用/卸载、插件仓库的添加/更新/删除、带 server-sent events 实时进度与日志的任务、以及设置。
服务器不提供页面，界面由网关提供（见下文）。界面使用的 HTTP 接口见[远端协议](remote-protocol.md)。

手机端应用（`mygo/phone`）是同一个 API 的原生客户端，它没有自己的页面：它是为安卓构建的 mygo 应用，屏幕由 `ui/kit`
的组件搭成，与桌面应用同一主题（种子色 `#F28C1B`）。它用电脑设置里的配对链接与电脑配对，配对前两边的证书指纹要由人对比，
然后驱动那台电脑上的 vfox-plus 实例。[远端协议](remote-protocol.md#手机端应用)说明它怎样配对、保持会话与调用接口。
它的包有 `remote`（API 的客户端）、`pairing`（配对链接与指纹）、`store`（保存的电脑及其会话）、`app`（连接与屏幕所示的数据）、
`screens`（界面）与 `i18n`（它的文字，中英两种）。

Web 界面遵循[设计系统](design-system.md)（种子色、形状、动效），资源全部内联（favicon 也是），因为网关提供的是
单个无外部请求的嵌入页面。网关在 `/manifest.webmanifest` 提供的 Web 应用清单让 Chromium 系浏览器能把该页面安装为应用，图标相同。

### 网关

Docker 镜像（`mygo/Dockerfile`）是远端服务器的第二种客户端，与手机端应用并列，而不是应用的一个实例。它的程序
是 `mygo/cmd/vfox-plus-gateway`，不接受任何参数；它的包是 `mygo/gateway`。它用 `mygo/pair` 的证书与指纹，
不用窗口、界面库和 vfox，所以不需要 cgo 就能构建成一个约 10 MB 的静态二进制，镜像就是这个二进制放在
`scratch` 上，再加机构证书和用户 10001 的主目录。想通过自己选定的地址（比如容器主机）使用某个 vfox-plus
界面的人，把网关配对给它。

```mermaid
---
config:
  theme: base
  themeVariables:
    fontFamily: "system-ui, -apple-system, 'Segoe UI', 'Noto Sans', 'Noto Sans CJK SC', 'PingFang SC', 'Microsoft YaHei', sans-serif"
    lineColor: "#7C79A8"
    primaryColor: "#FFE9D0"
    primaryBorderColor: "#F28C1B"
    primaryTextColor: "#3B2200"
    clusterBkg: "#F4F2FF"
    clusterBorder: "#B9B3F5"
    titleColor: "#1E1470"
    edgeLabelBackground: "#FFFFFF"
  flowchart:
    curve: basis
    wrappingWidth: 320
    subGraphTitleMargin:
      top: 10
      bottom: 8
---
flowchart LR
    accTitle: 网关的两次配对
    accDescr: 浏览器用网关的证书经 HTTPS 与网关配对，持有 cookie vfox-plus-gateway。网关经 HTTPS 与某个实例的远端服务器配对，以人核对过的证书为唯一的根，持有 cookie vfox-plus-session。网关提供自己的页面与界面页面，并转发实例的 API。
    b(["<b>浏览器</b>"]) -->|"HTTPS，网关的证书<br/>cookie <code>vfox-plus-gateway</code>"| g("<b>网关</b><br/>自己的页面与界面，<br/>以及反向代理")
    g -->|"HTTPS，人核对过的证书就是根<br/>cookie <code>vfox-plus-session</code>"| r("<b>某个实例的</b><br/><b>远端服务器</b>")

    classDef own fill:#FFE9D0,stroke:#F28C1B,color:#3B2200,stroke-width:1.5px,rx:12,ry:12
    classDef client fill:#17123F,stroke:#17123F,color:#FFFFFF,stroke-width:1.5px
    class g,r own
    class b client
    linkStyle default stroke-width:2px
```

- **两次配对，按协议来。** 浏览器用一次性链接（`/auth/connect/<token>`，五分钟，网关启动时打印）与网关配对，
  并持有自己的会话。它的 cookie 是 `vfox-plus-gateway` 而不是 `vfox-plus-session`：cookie 属于主机而不属于
  端口，同一主机上网关与实例的 cookie 否则就成了同一个。网关与实例配对的方式和手机端应用一样：人把实例的
  配对链接粘贴到网关的页面上，网关查看证书（`certificateOf`），拿到的会话 cookie 归网关所有。系统根证书
  担保的证书直接信任；应用自己生成的证书则以指纹显示，与应用设置里的核对，只有人说两者一致才信任并固定。
  任何连接都不会跳过证书校验（不使用 `InsecureSkipVerify`）：被查看的证书取自一次校验失败的连接的错误，其中
  有对方出示的证书；被固定的证书保存在网关的状态里，并成为连到那个实例的连接的唯一根证书，所以它像任何证书
  一样被校验，有效期和用途也在内，所用的名字是它自己有的（应用把这台电脑的各个地址写进了证书，而网关可能用
  另一个地址到达这台电脑）。被信任的就是展示过的那个证书：人同意时会再看一次，不同的会被拒绝。之后证书若
  变了，就不会带着网关的会话去连，并带着警告再次询问。明文 HTTP 只用于回环地址，仅供端到端测试使用。粘贴的链接里的地址会检查形式
  （`hostPattern`、`checkAddress`）：主机名或 IP 地址，加上 1 到 65535 的端口；解析器会当作另一种写法的地址的数字
  （`127.1`、`2130706433`、`0x7f.1`）既不是主机名也不是地址，主机名用不到的字符同样不行。关于地址，说的仅此而已。
  人可以指定哪些主机并不受限制，因为实例可能在任何地方，而与网关配对的人被信任可以这样做（用户指南里这么说）；
  运行网关的人授权的目标清单才能限制它，网关没有这样的清单。
- **网关自己提供什么，什么属于实例。** 页面 `/`、`/auth/connect/`、`/api/token`、`/gateway/` 下的表单、
  `/app` 的界面页面及其清单 `/manifest.webmanifest` 属于网关（见[远端协议](remote-protocol.md#网关)）。
  实例不提供页面。`/api/*` 的路由属于实例，由 `httputil.ReverseProxy` 带着网关的会话转发；页面调用它们，
  而页面与网关由同一份源码构建，所以网关与实例的版本不同时，它们对路由的看法可能不一致。事件随到随发。
  代理从请求里去掉属于浏览器和网关、不属于实例的东西（cookie、`Origin`、`Referer`、`Authorization`、
  `Forwarded`、`X-Forwarded-*`、`X-Real-Ip` 和 `Sec-Fetch-*`：实例会拒绝来源指向另一台主机的修改，而网关在转发前
  已用 `http.CrossOriginProtection` 按自己的来源检查过），并去掉应答里的 `Set-Cookie`。
- **保持配对。** 实例的会话 24 小时，随实例结束。`keepPaired` 在网关启动时和之后每六小时续期一次：用
  `GET /api/token`（已配对设备可以为第二台设备生成链接），再用那个链接配对；连不上的实例五分钟后重试，会话
  保留，因为实例可能在会话结束前恢复；实例返回 `401` 就把会话标记为结束（`invalidate`），网关的页面
  请人给新链接。请求总以开始时的实例和会话结束，哪怕网关中途重新配对了。
- **它记住什么。** `gateway.json`（权限 `0600`：里面有它在实例处的会话，和人核对过的实例证书）和网关自己的证书——由
  `pair.EnsureServerCert` 生成的 `serve-cert.pem` 与 `serve-key.pem`，或人放进去的 `cert.pem` 与 `key.pem`——都在
  用户配置目录的 `vfox-plus-gateway` 下（镜像里是一个卷）。浏览器的会话不记：重新启动的网关会打印新链接。
- **停止。** 页面的事件永不结束，开着界面的浏览器会让 `docker stop` 等满整个宽限期：网关让在途的请求再
  完成一秒，然后以代码 0 结束。
- **CodeQL 怎么看它。** 网关配对时会向人输入的地址发请求，`go/request-forgery` 会报告这一点。对值做检查去不掉它
  （网关就是为这个而存在的），上面对形式的检查是这条查询当作校验的东西：它认可对正则表达式的任何一次匹配，不管
  表达式写了什么。它并不能让网关免受已与之配对的人的影响，不应该被这样理解。
- **测试。** 包测试让网关对着 `mygo/pair` 的真实服务器运行，包括明文 HTTP 和用应用生成的证书的 HTTPS。
  `vfxtool gateway-check` 让镜像（或程序）对着应用本身运行（见[实现指南](implementation-mygo.md)）。
