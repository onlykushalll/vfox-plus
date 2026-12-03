# 界面规约

> [English](../../en/dev/ui-spec.md)

本文描述 vfox-plus 展示什么、做什么。
视觉细节——颜色、形状、字体与动效——见
[设计系统](design-system.md)；文本见
[`shared/i18n`](../../../shared/i18n)，下文以键引用，如 `navOverview`。图标以
[`shared/icons.json`](../../../shared/icons.json) 中的名字引用，如 `toolchain`。

## 窗口与导航

应用有 4 个顶级目的地：

| 目的地 | 标签键 | 图标 | 用途 |
| --- | --- | --- | --- |
| 总览 | `navOverview` | `overview` | 正在运行的、需要处理的和在用的版本。 |
| 项目 | `navProjects` | `projects` | `.vfox.toml` 指定版本的文件夹，以及它们缺什么。 |
| 工具链 | `navToolchain` | `toolchain` | 已安装插件及其版本，以及插件仓库。 |
| 设置 | `navSettings` | `settings` | 外观、语言、其他设备、vfox 可执行文件、vfox 配置、关于。 |

[任务](#任务)没有自己的目的地：它的列表从[任务条](#任务条)和总览打开。

布局按窗口宽度的 Material 3 窗口尺寸类：

- **Compact**（< 600 dp）：底部导航条。
- **Medium 及以上**（≥ 600 dp）：起始边导航栏。菜单按钮在折叠栏（图标下标签）与
  展开栏（图标旁标签）间切换；选择记住（`railExpanded`）。

页面置于圆角面板，距窗口边缘 16 dp。目的地切换在会画转场的界面（网页界面）里用 fade through，在桌面与
手机端应用上立即切换（见[设计系统](design-system.md#动效)）。选中目的地图标填充，其余描边。

最小窗口 360×480 dp。默认 1280×820 dp。

## 通用状态

每个加载数据的视图有 4 种状态：

- **加载中**：居中加载指示器，等待可能较长时配短文本（`availableLoading`）。
- **错误**：soft-burst 形上的错误图标、失败标题（如 `sdksLoadError`）、vfox 错误信息与
  重试按钮（`actionRetry`）。
- **空**：expressive 形上的图标、标题、说明与解决动作（如 `sdksEmptyTitle` 配
  `navAddPlugin`）。
- **内容**。重载时旧内容保留。

长耗时操作永不阻塞界面：都成为[任务](#任务)。

网页界面收不到应用的事件时，顶部出现一个小标签说明正在重新连接（`reconnecting`），事件恢复后消失。它是连接状态
唯一的提示：它在的时候，页面上显示的内容可能是旧的。

## 运行环境

vfox 运行在电脑上和它的[运行环境](environments.md)中。页面一次显示一个环境，起初是电脑本身；总览、项目、工具链与设置属于它，任务属于全部环境。电脑有多个运行环境时，以及显示电脑之外的环境时，界面提供切换：

- 带导航栏的窗口上，桌面与网页界面在栏的菜单按钮下方有一个**切换器**：种类图标（`envLocal`、`envWsl`、`envContainer`、`envSsh`）与健康标记、名称（电脑本身为*这台电脑*，`environmentLocal`）和几个字的状态：可用 vfox 的版本、`environmentShortOutdated`、`environmentShortNoVfox`、`environmentShortBroken`、`environmentStopped`、`environmentStarting` 或 `environmentChecking`；[SSH 主机](#ssh-主机)还有 `environmentNotConnected`、`environmentConnecting` 或无法访问的原因。tooltip 为 `environmentSwitch`。
- 窄窗口与手机端应用在页面上方有一条**环境条**：名称与状态（vfox 可用或只读时改为说明它是什么：`environmentKindWsl`、`environmentKindContainer` 或 `environmentKindSsh`，附镜像、发行版或目标）和切换按钮。
- 两者都打开运行环境**对话框**（`environmentTitle`）：列出各环境的种类、名称、说明与带标记的状态，当前显示的打勾，未运行的带 `environmentStart`，未连接的 SSH 主机带 `environmentConnect`（`envConnect`）；选择一个即显示它的页面。查找时有提示（`environmentDiscovering`），有*刷新*按钮，桌面端还有 `sshAdd`；桌面与网页界面打开对话框时会重新查找。网页界面在浏览器里记住所选环境。
- 网页界面或手机应用显示的环境在电脑查找之后不再列出时（例如容器或 SSH 主机被删除），改为显示电脑，并用 snackbar 说明（`envGone`）；盖在页面上的内容一并关闭。桌面应用仍保留它及其任务，但用户移除正在显示的 SSH 主机后改为显示电脑。

电脑之外、vfox 无法运行的环境在总览、项目与工具链处显示状态页，设置与任务列表照常可达：

- 未运行：`environmentStoppedTitle` / `environmentStoppedBody`，配 `environmentStart`。除这个按钮和对话框里的启动按钮外，没有任何东西会启动环境，除*连接*按钮外也没有任何东西会连接 [SSH 主机](#ssh-主机)；
- 没有 vfox：`environmentNoVfoxTitle` / `environmentNoVfoxBody`、`installVfox`（[安装器](#安装-vfox)），重试，桌面端还可
  前往设置；
- vfox 无法运行或无法进入环境：`environmentBrokenTitle`、原因，能进入环境时带 `installVfox`，重试，桌面端还可前往设置；
- 检查 vfox 时：加载指示器配 `environmentChecking`。

低于 1.1.0 的 vfox（电脑本身也一样）**只读**：页面照常显示它列出的内容，上方横幅说明（`environmentReadOnlyTitle`、`environmentReadOnly`），带 `installVfoxUpdate`（[安装器](#安装-vfox)）与打开安装指南的 `environmentUpgrade`；做改动时说明拒绝原因，不会变成任务。它的总览没有健康检查结果。

在电脑之外的环境中，选目录的输入框填写环境内部的路径（`environmentPathInside`）。当环境能看到电脑上的文件时（发行版挂载的盘、容器的挂载），桌面端提供浏览按钮并转换所选路径，环境看不到时提示 `environmentPathHidden`。

### SSH 主机

桌面应用添加、编辑和移除 [SSH 主机](environments.md#ssh-主机)；网页界面与手机应用列出并连接它们。

- 桌面应用的设置在**其他设备**下面有 **SSH 主机**分区（`sshTitle`）：分段列表列出各主机，带名称首字母头像、名称、带端口的目标和菜单（`sshMore`：`sshEdit` 与 `sshRemove`），其后是 `sshAdd`，没有主机时说明可以添加什么（`sshAddHelp`）。
- 添加（`sshAdd`）或编辑（`sshEditTitle`）主机的对话框填写目标（`sshDestination`，提示 `user@host`），其下是 `~/.ssh/config` 中包含已输入内容的名字筹码（`sshDestinationSuggestions`，最多 8 个）；名称（`sshName`，留空时为目标中的主机名）；端口（`sshPort`，默认 22）；身份文件（`sshIdentityFile`，带浏览按钮）。字段有误时在该字段说明（`sshDestinationInvalid`、`sshNameInvalid`、`sshPortInvalid`、`sshIdentityInvalid`）。添加后用 snackbar 说明（`sshAdded`），其操作显示并连接该主机。
- 移除主机前先确认（`sshRemoveTitle`、`sshRemoveBody`）。
- OpenSSH 需要密码、密钥口令或键盘交互式回答时，桌面端显示遮蔽输入的原生对话框（`sshAuthTitle`、`sshAuthResponse`、`sshAuthContinue`），展示 OpenSSH 的提示，并说明回答不会保存（`sshAuthNotStored`）。是/否问题（例如是否把密钥加入代理）显示问题以及 `sshAuthNo`、`sshAuthYes`；通知（例如请触摸安全密钥）显示内容、说明 ssh 继续后对话框会关闭（`sshAuthWaiting`），并有*取消*。网页或手机发起连接时也会显示这些桌面对话框；轻量模式关闭的窗口会重新打开，关闭窗口即取消它们；回答只留在电脑上。
- 未连接的主机在原本显示 vfox 内容的页面处显示 `environmentNotConnectedTitle` / `environmentNotConnectedBody`，配 `environmentConnect`；网页界面或手机应用正在连接它时显示 `sshConnectingBody`，说明密码或验证码在电脑上输入；无法连接、或连接后无法访问的主机显示 `sshFailureTitle` 和该怎么办（`sshFailureAuthentication`、`sshFailureUnknownHostKey`、`sshFailureChangedHostKey`、`sshFailureUnreachable`、`sshFailureUnsupported`、`sshFailureNoClient` 或 `sshFailureFailed`）、有用时在终端中连接它的命令（带复制按钮；无法访问、系统不受支持或没有 ssh 时不显示）、显示 ssh 原话的 `sshDetails`，以及 `environmentConnect`，已连接时是重试按钮。桌面端两种页面都有 `sshEdit`。网页界面与手机应用用各自的文字说同样的内容，密钥和终端指电脑上的。
- 没有这类页面说明原因时连接失败（例如连接的不是正在显示的主机，或从设置页发起），用 snackbar 告知（`environmentConnectFailed`，附几个字的失败原因 `sshShort…`）。

## vfox 不可用

定位 vfox 时各页（设置除外）显示加载指示器与 `vfoxCheckingTitle`。找不到可执行文件
显示 `vfoxMissingTitle` / `vfoxMissingBody`，四个动作：`installVfox`（[安装器](#安装-vfox)）、
选择可执行文件（`vfoxLocate`）、重试、打开安装指南（<https://vfox.dev/guides/quick-start.html>）。
可执行文件报不出版本显示 `vfoxBrokenTitle` / `vfoxBrokenBody`，动作相同。
设置页始终可达。以上是电脑本身的 vfox；其他环境显示[各自的状态](#运行环境)，低于 1.1.0 的 vfox 只读。

网页界面不能选择电脑上的文件；它用此状态代替除设置与任务列表之外的页面，带同样的四个动作，其中
`vfoxLocate` 打开设置中 vfox 路径一项；vfox 无法运行时显示 `vfoxBrokenTitle` 和错误。它的重试让电脑
[重新查找运行环境](remote-protocol.md#运行环境)，从而重新检查 vfox。电脑上的 vfox+ 较旧、不能安装 vfox 时，
页面保持原样，总览的刷新按钮让电脑重新检查 vfox。

手机端应用在总览、项目与工具链处显示电脑的状态页（任务照常），带 `installVfox`、让电脑重新查找运行环境的 `retry` 与安装
指南。它只向可用的 vfox 询问健康状况与插件找到的安装，只向能运行的 vfox 询问别名；vfox 无法运行时，`doctorCheck` 与
总览的刷新按钮询问一次健康状况，让电脑重新检查。

### 安装 vfox

`installVfox`（vfox 过旧时为 `installVfoxUpdate`）打开关于[安装最新版本](vfox-cli-contract.md#安装-vfox)的对话框
（`installVfoxTitle` / `installVfoxUpdateTitle`）：

- 查找版本时：`installVfoxLooking` 配加载指示器；
- 之后说明装什么、装到哪里（`installVfoxPlan`，适用时加 `installVfoxReplaces`、`installVfoxInsteadOf`），
  `installVfoxOrTerminal` 下是各包管理器的命令（名称、`installVfoxUnsigned` 与复制按钮），`installVfoxRelease`，操作为
  `actionCancel` 与 `installVfoxConfirm`；
- `installVfoxDownloading` 配波浪进度条与百分比，然后 `installVfoxWriting` 配不确定进度条；`actionClose` 后继续进行；
- 完成时 `installVfoxDone`，在本机上还有 `installVfoxActivate` 与 `installVfoxTerminals`（打开总览的[终端](#终端)）；
- 失败以错误色显示原因，带命令与 `actionRetry`。

网页界面在电脑表明能安装 vfox 后才提供安装器（`HEAD /api/vfox/installer`，旧版本 vfox+ 回答 404）；电脑之外的
环境须在运行且进入过。它的 `installVfoxActivate` 说的是电脑上的终端（网页并不运行在电脑上）；它不知道所选的可执行
文件，因此没有 `installVfoxInsteadOf`。对话框在窄窗口中是底部面板，命令滚动时操作按钮保持可见。

手机端应用与网页界面一样在电脑能安装时提供安装器：vfox 缺失时，或电脑上、进入过的环境里 vfox 无法运行时；vfox 过旧时在
环境条下方带 `installVfoxUpdate`。对话框每次打开都重新读取安装状态；失败且没有计划、或装完的 vfox 又失效时让电脑重新查找
一次；关闭后安装继续进行。它按电脑的设置显示 `installVfoxInsteadOf`，在手机浏览器里打开 `installVfoxRelease`，
`installVfoxActivate` 说的是电脑的终端，`installVfoxTerminals` 打开总览并滚动到终端。

## 总览

- 页眉：`navOverview`、`homeSubtitle`（`vfox <版本>`）与可执行文件路径，刷新按钮重新列出插件并再次询问各项目。
- `overviewActivity`（有安装在排队或运行、或本次启动后结束过，或有其他任务在排队或运行时）：所有环境安装的
  [画面](design-system.md#图画)，用页眉所选的模式（`activityConveyor`、`activityOrbit`、`activityLoom`、
  `activityLocks` 或 `activityRhythm`，`activityView` 标明该选择），点击打开[任务列表](#任务)；它下面一排筹码写出所展示
  安装的各阶段（解析、带百分比的下载、校验、解包、已安装，标出已完成、进行中、失败或取消的那个）；运行中的任务与前两个
  排队任务按[任务列表](#任务)的行与顺序显示，其余排队的合为 `tasksMoreQueued` 一行，点击打开列表（只多一个时直接
  列出），页眉带 `tasksAll`。没有安装时不画图，也没有模式选择。
- `overviewAttention`（待处理）：
  - 每个缺版本的[项目](#项目)一项：`overviewMissing`、缺少的版本（`golang 1.27.0, nodejs 22`；超过四个时写前三个与余数
    `+17`），安装能补上其中一些时带 `overviewInstall`（补齐）。点击打开该项目；
  - 有 vfox 可以链接的[系统里的 SDK](#系统里的-sdk) 时：带数量的 `systemOverview` 与打开其页面的 `systemView`；
  - vfox 与已安装 SDK 的健康状况，来自 `vfox doctor --json`（见 [CLI 契约](vfox-cli-contract.md#健康别名与链接版本)）。
    第一次自动询问，任务结束时、点击页眉按钮时，以及桌面端窗口重新获得焦点且报告超过一分钟时再问。vfox 未被要求忽略的结果里最严重的五条各一项
    （先错误、再警告、再提示，同级按 vfox 的插件与版本顺序）：
    插件头像（与插件无关的用 `health` 图标）、用应用语言写的简短说明（`findingTitle…`，带 `<插件>@<版本>`；应用不认识的
    检查项显示 vfox 的消息）、严重程度（`findingSeverityError`、`findingSeverityWarning`、`findingSeverityNotice`），
    项尾是应用能做的事（见[健康结果](#健康结果)）。点击显示详情。超过五条时，下面的按钮 `findingsShowAll` 列出全部，`findingsShowFewer` 收回前五条；不超过五条时
    `doctorProblems` 给出数量。vfox 关于发问进程本身的结果
    （它的 shell 未激活）不列在其中（下面的[终端](#终端)说明哪里激活了 vfox）。询问失败时显示其消息与 `doctorCheck`；
  - 没有其他可报告的内容时是一项 `doctorNoProblems` 加 `doctorCheck`。

  [只读](#运行环境)的 vfox 没有健康检查：这一组只在有项目缺版本时出现。
- `overviewInUse`（在用版本）：在用内容画成环境的[地图](design-system.md#图画)或列成列表，页眉在两者间切换
  （`viewMap` 与 `viewList`，记为设置 `overviewList`；Web 界面的选择记在浏览器里，手机端应用的记在手机上）。点击地图打开节点所代表的东西：项目；全局版本打开工具链；版本或
  插件打开该插件；缺失的打开第一个缺它的项目。[拥挤的地图](design-system.md#图画)把版本并入各自的插件。列表是有使用中版本的插件（头像、版本），点击在工具链中打开（没有时显示
  `homeActiveEmpty`）；随后是每个有 `.vfox.toml` 的项目：[方块标记](#项目)与各工具的版本，缺失的排在前面并带 `✕`（超过四个工具时写前三个
  与余数），点击打开该项目。没有可画
  的内容时只显示列表，不提供切换。
- 本机的[终端](#终端)（`shellsTitle`）。
- `overviewRecent`（没有排队或运行中的任务时）：最近完成的三个任务，带 `tasksAll`。

页面上没有列表里数量的统计，也没有通往导航已能到达的页面的快捷入口。

### 终端

当前运行环境的终端，即应用[找到](vfox-cli-contract.md#查找-shell)的结果，默认终端排在最前，分段列表，页眉带刷新按钮：总览
第一次显示时查找，在用的 vfox 或 WSL 发行版变化后再查，桌面端窗口获得焦点且列表超过一分钟时也再查。每个终端显示按名称生成
的头像、名称与版本（cmd 为 `shellCommandPrompt`，发行版为 `<发行版> (WSL)`），以及 vfox 是否激活：`shellStateActive`、
`shellStateInactive`、`shellStateNotNeeded`、`shellStateUnknown`、`shellStateNotRunning` 或 `shellStateWsl`；默认终端
标 `shellDefault`，有东西让激活无法生效的标 `shellNeedsStep`。

- 项尾：已激活时是填充标记（`current`），应用能激活时是 `shellActivate`，然后是展开按钮（`shellDetails`）。
- 展开后显示程序路径、激活 vfox 的文件（`shellActivatedIn`），或[激活方法](vfox-cli-contract.md#激活-shell)的说明与带复制
  按钮的命令（启动文件里的一行用 `homeShellBody`，Nushell 用 `homeShellOnce`，Clink 用 `homeShellScript` 与
  `homeShellGetScript`），以及提示（`shellNote…`）与各自可复制的命令。
- `shellActivate` 先询问（`shellActivateTitle`；`shellActivateFile` 写明要改的文件，只需运行一次的命令用
  `shellActivateOnce`），然后[写入激活](vfox-cli-contract.md#按需激活)，并说明新窗口是否用上所选版本
  （`shellActivated`）、是否仍被某项阻止（`shellActivatedBlocked`，保持展开），或为什么失败（`shellActivateFailed`）。
- WSL 发行版打开它的[运行环境](#运行环境)，那里的总览列出它自己的终端。

终端之后（没有终端时代以 `shellsNone`）是 vfox 支持而该环境缺少的终端（见
[未安装的 Shell](vfox-cli-contract.md#未安装的-shell)），单独一个分段列表，默认收起：一项，九边饼干形上的下载图标、
`shellsMore` 与它们的名称。点按后在它下面展开，箭头按快速空间弹簧转动，列表按默认空间弹簧长出，再点收起。每项显示按名称生成的头像和名称，下面是应知道的事（Git Bash 为 `shellOfferGitBash`，Clink 为 `shellOfferClink`，
以及提示 `shellNoteMinimumVersion`、`shellNoteCommunityPackage` 或 `shellNoteMicrosoftRepository`），项尾是打开官方页面的
`shellDownload`，下面是每条安装命令与复制按钮。环境什么都不缺时这部分不显示。

Web 界面与手机端应用用同样的文字列出同样的终端，但没有 `shellActivate`：它们复制命令，`shellDownload` 在显示它们的设备上打开
页面（Web 界面只接受 `http` 或 `https` 地址）。电脑上的 vfox+ 不提供缺少的终端时，这部分不显示。电脑上的 vfox+ 不列出终端时，
手机端应用显示[总览](remote-protocol.md#总览)里激活方式的卡片。

### 健康结果

应用能为一项结果做什么，各界面一致（[`vfox.DoctorFinding.Action`](vfox-cli-contract.md#健康别名与链接版本)）：已安装版本
变化或缺命令时 `versionReinstall`，没有记录时 `doctorAdopt`，链接目录消失时 `findingUnlink`，安装未完成时
`overviewInstall`，缺插件时 `systemAddPlugin`，别名失效时 `findingUnsetAlias`，其余（包括变化了的链接版本）什么也不做。会
删除东西的操作先询问：重装（`findingReinstallTitle`、`findingReinstallBody`：vfox 先删掉旧副本，下载失败会让版本消失）、
取消链接（`findingUnlinkTitle`）与删除别名（`findingUnsetAliasTitle`）。

结果详情是标题为 `<插件>@<版本>`、图标 `health` 的对话框：vfox 的消息，版本变化时的 `findingChanges`（每个事实原来与现在
的值，如 Flutter 检出的提交：`findingChange`），以及带建议和可复制命令的 `findingHints`；应用能做的操作按钮在
`actionClose` 旁边。

## 系统里的 SDK

环境里 vfox 安装的版本之外的 SDK，按 SDK 汇总：每个已添加插件找到的安装（`vfox link --detect`，不链接任何东西）、其他
工具装在[档案](profiles.md#安装位置)所列位置的安装，以及未添加插件的命令（见
[CLI 契约](vfox-cli-contract.md#机器上的-sdk)）。页面 `systemTitle` / `systemSubtitle` 由总览的 `systemView` 与工具链页眉的
`detect` 图标打开，带返回工具链的按钮和刷新按钮（查找时是加载指示器）。同时只有少数插件在查找；页面说明哪些在查
（`systemScanning…`），查完一个显示一个。

- 安装有两个及以上来源时，用筛选标签只看一个来源：`systemAllSources`，然后按数量从多到少列出每个来源及其数量；来源
  以自己的名称显示（`nvm`、`SDKMAN!`、`apt` 等），`sourceSystem`、`sourceManual`、`sourceInstaller` 与 `sourcePlugin`
  （只有插件发现的）按界面语言显示。超过六个来源时显示前五个（和选中的那个），`systemMoreSources` /
  `systemFewerSources` 展开或收起其余。
- `systemFound`，带对所显示内容的 `systemSelectAll` / `systemSelectNone`（被筛选隐藏的仍保持选中）；显示了共用目录里的
  安装时，`systemSharedNote` 说明一次为什么这类目录不链接。
- 每个有安装的 SDK 一组，标题是插件名，未添加时带 `systemNotAdded`，并按情况带 `systemAddAndLinkAll`（未添加且有两个
  及以上可链接）、`systemAddPlugin`（未添加且没有可链接的）或 `systemLinkAll`（已添加且有两个及以上可链接）。窄页面上
  标题的按钮换到标题下方。`systemLinkAll` 与 `systemLinkSelected` 一样先询问；其他按钮直接执行。
- 每个安装：插件与版本（读不出版本时为 `systemUnknownVersion`）、目录、来源与插件说明。可链接的带 `detectLink`
  （已添加，排队 `vfox link`）或 `systemAddAndLink`（未添加，先添加插件再链接，提示条显示 `systemAdding`）；点击选中
  （头像变成勾号）。所在目录还装着其他程序的标有 `systemSharedFolder`，不链接：插件已添加时，`systemInstallWithVfox`
  打开该插件可下载的版本并搜索这个版本。
- 选中安装时，页面底部、任务条上方的浮动工具栏提供 `systemSelectNone` 与 `systemLinkSelected`；后者询问
  （`systemLinkTitle`，列出清单，需要先添加的插件用 `systemAddsPlugins` 说明）后链接。vfox 用不了的名称（已安装版本、
  已链接版本、别名）：单个链接时打开[链接对话框](#选择与名称)，带原因（`linkProblem…`）、目录和另一个名称
  `<版本>-<来源>`；批量时桌面端自动改用下一个这样的名称，网页端说明哪些被拒绝及原因，手机端逐个询问。
- 手机端按组显示，满 50 个安装后用 `showMore` 展开；工具栏放不下文字时，`systemSelectNone` 改为 `close` 图标。
- vfox 安装的版本之外什么也没有时 `systemNothing` 配 `systemWhere`，没有插件时带 `navAddPlugin`。
- `systemSuggestions`：命令在 PATH 上、又没有发现任何安装的未添加插件，带命令（`systemSuggestion`）与
  `systemAddPlugin`。
- `systemFailed`：查找失败的插件及原因（vfox 1.1.0 在 Windows 上无法运行时为 `detectBrokenOnWindows`）、
  `systemLinkFolder` 与重试；`systemUnsupported`：不能查找的插件与 `systemLinkFolder`。
- `systemSkipped`：vfox 略过的安装及原因（`systemSkippedInstalled`、`systemSkippedLinked`、`systemSkippedAlias` 或
  vfox 的原话）。

只读的 vfox 不会被询问。对运行旧版 vfox+、没有按 SDK 列出安装的电脑，网页端与手机端显示它的插件找到的内容和可添加的
插件。

## 项目

项目是一个文件夹，它的 `.vfox.toml` 指定了 vfox 在其中生效的版本。一个运行环境的项目是：应用连接过开发容器后它的项目
文件夹，然后是用户添加的文件夹（按[运行环境](environments.md)保存在设置里）。项目要求什么、缺什么，以 vfox 在该文件夹里的
回答为准（见 [CLI 契约](vfox-cli-contract.md#项目)）；第一次显示项目时询问，该环境的任务结束时再问一次。

列表-详情布局，与[工具链](#工具链)一样从 840 dp 起并排，更窄时一次一个窗格，详情带返回按钮。

- **列表**：页眉 `navProjects` 带 `projectsAdd`；每个项目一项：它的方块标记（名称前两个词的首字母，圆角方块，
  取头像的一组颜色，让项目彼此区分）、名称、单行路径与状态：错误色的
  `projectsMissing`、`projectsTools`、`projectsNoFile`、`projectsChecking` 或错误信息。开发容器的项目带
  `projectsContainerTag` 标记。列表下方是 `projectsSuggestions`：电脑创建的开发容器（对发行版则是它的 Docker 创建的）
  中尚未列出的项目文件夹，各带 `projectsAddSuggestion`。容器没有建议。
- **空**：花形上的 `projectsEmptyTitle` / `projectsEmptyBody` 配 `projectsAdd`，下方是建议。
- **详情**：方块标记、名称、路径（可选中、等宽）、刷新按钮；手动添加的项目有菜单 `projectsRemove`（文件保留）。安装能补上
  缺失时，填充按钮 `projectsInstallMissing` 为每个这样的工具排队 `vfox install --yes <插件>@<版本>`；缺的插件 vfox 会自己添加。
  然后是工具的分段列表：头像、`<插件> <版本>`，以及 `projectsUses`、`projectsNotInstalled`、`projectsPluginMissing` 或
  `projectsCandidates`（部分版本号或别名对应的已安装版本）。项尾：一切正常时是勾号，安装中显示任务进度，`projectsInstall`，
  或使用候选版本的 `projectsUse`（多个候选时为拆分按钮），在该文件夹中排队 `vfox use --project <插件>@<版本>`。插件已添加的项
  点击后在工具链中打开，没有任务在安装它时项尾还有菜单 `projectsRemoveTool`，在该文件夹中排队
  `vfox unuse --project <插件>`：vfox 把这个工具从 `.vfox.toml` 里删掉。列表下的 `projectsAddTool` 打开对话框（`projectsAddToolTitle`），选一个已安装插件及其一个版本，
  排队在项目中使用。没有 `.vfox.toml` 时：`projectsNoFileTitle` / `projectsNoFileBody` 配 `projectsAddTool`。读不了的文件夹：
  `projectsError`、原因与重试。
- **添加项目**（`projectsAddTitle`）：字段 `projectsPath`，填该环境中文件夹的完整路径（`projectsPathAbsolute`、
  `useProjectInvalid`），环境能弹出选择器时带浏览按钮，另为每个建议提供一个筛选 Chip。网页界面与手机端应用只能添加建议的
  文件夹。

## 工具链

列表-详情布局。页宽 ≥ 840 dp 时列表（360 dp）与详情并排。详情窗格从不为空：没选插件时显示
第一个有使用中版本的插件，没有就显示第一个插件（页面只是显示它，并不把它当作选中项），切换选中
fade through。完全没有插件时列表（此时是 `sdksEmptyTitle` 与它的动作）占满整页。窄页列表与详情沿
横向 shared axis 互换，详情有返回按钮。

### 列表

- 页眉 `navToolchain`，带刷新按钮、*更新全部插件*（`pluginsUpdateAll`，运行时是加载指示器）、打开
  [系统里的 SDK](#系统里的-sdk) 的图标按钮 `systemTitle`（图标 `detect`）与打开[插件仓库](#插件仓库)的 `navAddPlugin`，以及按
  名过滤的搜索栏（`sdksSearchHint`）。
- 已安装插件分段列表：头像、名称、当前版本（`sdksCurrent` 或 `sdksNoCurrent`）与已安装
  版本数（`sdksVersionCount`）。选中项高亮。
- 空：`sdksEmptyTitle` / `sdksEmptyBody` 配 `navAddPlugin`。

### 详情

- 页眉：72 dp 头像、名称、当前版本标签与插件版本标签（`sdkPluginVersion`）、插件描述。
  动作：更新插件（`sdkUpdatePlugin`，运行时变加载指示器）与菜单
  `actionOpenHomepage`、`sdkRemovePlugin`。窄面板动作移至头像上行。
- 主操作是填充的拆分按钮 `toolchainAddVersion`：按下显示[可下载的版本](#下载版本)，菜单里有 `toolchainDownload`、
  `toolchainLinkExisting`（[链接已装版本](#链接已装版本)）与 `availableInstallByName`
  （[按名称安装对话框](#选择与名称)）。
- 有[配置档案](architecture.md#插件配置档案)的插件，连接按钮组在 `sdkTabVersions` 与 `sdkTabOptions`
  （图标 `options`）间切换。页签淡入淡出切换。

**版本**列出已安装版本，新版在前，各带说明用途的标签：当前版本的 `versionGlobal`、每个使用它的项目的
`versionInProject`、`versionLinked`（第二行以它指向的文件夹结尾）、`versionCopyOf`，以及每个别名的 `@<别名>`。健康检查认为有
问题的版本带 `warning` 图标的标签：变化了的用 `driftTag`，其余用严重程度；它的菜单第一项是 `findingDetails`，显示该
[结果](#健康结果)。

- 当前版本有填充 `current` 图标与强调标签，其它行没有图标；菜单提供
  `versionUseInProject`、`versionUnuse`、`versionCopyPath`、`versionReinstall`
  （`vfox install --reinstall`）、`aliasSet`（[别名对话框](#选择与名称)）与 `versionUninstall`。
- 其它版本为分割按钮：`versionUse` 设全局默认；菜单提供 `versionUseGlobally` 与
  `versionUseInProject`。溢出菜单提供 `versionCopyPath`、`versionReinstall`、`aliasSet` 与
  `versionUninstall`。
- 版本有任务运行时动作变加载指示器。
- 空：`sdkInstalledEmpty` 配 `sdkBrowseVersions`。能查找本机已装版本的插件，先显示 `detectTitle`（见[链接已装版本](#链接已装版本)）。
- 有配置档案的插件，版本名称会被拆开，标题下第二行显示发行版（`Temurin`、`OpenJDK`）与
  类型（`JavaFX`、`x64`、`OpenHarmony`）。

#### 下载版本

这个视图替换页签，上方是返回版本列表的按钮（`sdkVersions`）与标题 `toolchainDownloadTitle`。首次打开跑 `vfox search`。
第一行放：

- **搜索按钮** `availableChoiceButton`（“发行版：Temurin”；选择项的标签来自档案，图标 `registry`）。
  档案里有这样的搜索时（`java`），它会打开[选择对话框](#选择与名称)来决定搜索列出什么；所选值成为
  `vfox search` 的参数，按插件保存在设置里（`searches`），所以重启后仍在，Web 界面里也一样，之前选择的列表立即消失；
- `availableInstallByName`，打开[按名称安装对话框](#选择与名称)，用于列表里没有的版本。

列表加载中或失败时这一行仍在，方便改选，也方便安装列表里没有的版本。随后是：

- 过滤框（`availableSearchHint`，匹配版本与备注）、连接按钮组
  `availableFilterAll` / `availableFilterTagged`（有备注如 LTS）/
  `availableFilterInstalled`，与版本数（`availableCount`）。
- **筛选 Chip**：档案里每个维度只要有一个已列出的版本具有其值，就占一行，行首是维度标签
  （`Support`：LTS、JavaFX；`Channel`：stable、beta、dev、OpenHarmony；`Architecture`：x64、arm64），
  有 Chip 开启时显示 `availableClearFilters`。Chip 是 Material 3 的筛选 Chip
  （见[设计系统](design-system.md#组件)）：同一维度内的值是“或”，维度之间、过滤框与按钮组互相收窄。
- 懒加载分段列表。每版备注成标签，附带工具（`npm 11.19.1`）；搜索列出多个发行版时，还有一个
  发行版标签。尾动作是一个拆分按钮：`versionInstall`，菜单里是 `versionInstallUse`（`vfox install --use`：
  装好后把该版本设为全局默认）；已安装为禁用 `versionInstalled`；安装中为波浪进度配
  `taskDownloading` 与取消按钮。

#### 链接已装版本

机器上已有的 SDK 可以链接进来，不必下载。能查找这类安装的插件（插件文件没有表明它不能；见
[插件配置档案](profiles.md#档案从哪里来)），向 vfox 查询但不链接任何东西（`vfox link --detect <插件>`，见
[CLI 契约](vfox-cli-contract.md#机器上的-sdk)）：查找时显示 `detectLoading`，之后每个安装列出版本、路径与说明，并带 `detectLink`，
排队 `vfox link <插件>@<版本> <路径>`；没有时 `detectNone`，插件说自己不能查找时 `detectUnsupported`。

- 没有任何已安装版本的插件页面上，在 `detectTitle` 下，带刷新按钮，找不到时带 `detectChooseFolder`。
- `systemByOtherTools` 下列出其他工具安装、插件自己没有发现的安装（见[系统里的 SDK](#系统里的-sdk)），不能查找的插件
  也有；链接或用 vfox 安装该版本的方式同上。
- `toolchainLinkExisting` 打开的对话框 `linkExistingTitle` 里，末尾是 `detectChooseFolder`。

`detectChooseFolder`，以及不能查找安装的插件的 `toolchainLinkExisting`，打开[链接对话框](#选择与名称)。

**选项**按插件的档案用分段列表构建。这里放设置，以及没有控件能说明的内容；按钮或对话框已经说过的不再重复
（名称怎么写在“按名称安装”对话框里说明，简写是那里的 Chip）：

- `optionsVariables`：插件读取的每个环境变量一项（Java 与 Flutter 的 GitHub 镜像、Node.js 的下载镜像、
  Flutter 的存储镜像、Node.js 的 C 库，后者带 `optionsVariableAdvanced` 标签），显示变量名、值（若是
  已检查过的镜像则带镜像名）或 `optionsVariableUnset`（默认），以及 `optionsVariableChange`，打开
  [变量对话框](#选择与名称)。开关类变量改为在行尾放开关；
- `optionsLegacy`：vfox 配置里的开关 `configLegacyEnable`，标题下以标签显示插件让 vfox 读取的版本文件
  （`.sdkmanrc`；`.node-version` 与 `.nvmrc`）；策略有影响时（Node.js）再加 `configLegacyStrategy`。
  不读版本文件的插件没有这一节，不受策略影响的插件没有策略的选项；
- `aliasTitle`：该插件的别名（`vfox alias list <插件>`），打开页签时加载，每个带目标与 `aliasUnset`，
  以及 `aliasSet`，打开[别名对话框](#选择与名称)，另有刷新按钮再问一次；没有别名的插件只有这个按钮；
- `optionsTips`（须知），档案里没有控件能说明的几行；
- `optionsDocs`：用应用的语言打开该插件文档的链接。

### 确认与对话框

- 移除插件：`sdkRemoveTitle` / `sdkRemoveBody`（含将删除的版本数），危险确认
  `sdkRemoveConfirm`。
- 卸载：`versionUninstallTitle` 配 `versionUninstallBody`，当前版本用
  `versionUninstallCurrentBody`。
- 重装版本：`findingReinstallTitle` 配 `findingReinstallBody`，危险确认 `versionReinstall`。vfox 不拥有的链接版本不提供
  重装。
- 项目中使用：`useProjectTitle` / `useProjectBody`，目录框配浏览按钮；目录必须存在
  （`useProjectInvalid`）。

对话框按弹簧缩放进入。

#### 选择与名称

- **选择**（`searchChoose…`）：标题为选择项的标签（`Distribution`）的对话框，含过滤框
  （`searchChooseHint`，匹配简称、全称、名称与厂商，两种语言都可）和按档案顺序排列的选择列表，
  常用的在前；每项显示名称、厂商与简称，当前项带对勾，vfox 不带参数时列出的那一项带 `searchChoiceDefault`。
  选中即关闭对话框并列出该项。
- **按名称安装**（`installName…`）：字段 `installNameField`，接受 `vfox install` 中 `<插件>@` 后面的部分
  ，字段下是该插件档案里的指南（名称怎么写）；有档案的插件还有 `installNameExamples`，每个简写一个筛选 Chip，点击
  填入字段，并显示当前所输简写的含义。空名称（`installNameRequired`）、含空格或以短横线开头的名称
  （`installNameInvalid`）会被拒绝。开关 `installUseAfter`（默认关）加上 `--use`。确认后排队
  `vfox install --yes [--use] <插件>@<名称>` 并打开任务列表。
- **链接**（`linkPath…`）：vfox 列出该版本用的名称（`linkVersionField`，规则同版本名称）与放着 SDK 的目录
  （`linkPathField`，带浏览按钮，必填），以及开关 `linkForce`（默认关），让已链接的版本指向别处
  （`--force`）。确认后排队 `vfox link [--force] <插件>@<版本> <路径>` 并打开任务列表。
- **别名**（`aliasSet`）：别名（`aliasField`，空字段里是 `aliasHint`）与它指的版本（`linkVersionField`，初值是打开
  对话框那一行的版本，否则是当前版本）。两者都遵守版本名称的规则。确认后排队
  `vfox alias set <插件> <别名> <版本>`；`aliasUnset` 排队 `vfox alias unset <插件> <别名>`。
- **变量**（`variable…`）：变量的说明与名称；地址类变量有等宽字段 `variableAddress`（地址必须以 `http://`
  或 `https://` 开头，`variableInvalidAddress`），文本类变量有等宽字段 `variableValue`（单行，`variableInvalidText`）；
  `variablePresets` 下档案里的每个值一个 Chip，再加一个取消变量的 Chip `variableDefaultOption`。选择类变量（`musl`、
  `glibc`）只能取这些值（`variableInvalidChoice`）。值会写入设置里的额外环境变量，设置页也会显示。
- **确认取值**（`variableConfirm…`）：设置应用没有内置的值（来自插件自带档案、在线目录或用户文件）之前，弹出带
  `warning` 图标的对话框，显示 `KEY=value`（`variableConfirmBody`），提供 `variableConfirmAction` 与取消。用户手动
  输入的值是自己的选择，不再询问。

## 插件仓库

工具链的一个页面，由 `navAddPlugin` 打开；它的返回按钮，以及在导航里选择工具链，都回到已安装插件。

- 页眉：`pluginsTitle`；动作：刷新、`pluginsAddCustom`。
- 搜索栏（`pluginsSearchHint`，匹配名称与主页）与连接按钮组
  `pluginsFilterAll` / `pluginsFilterOfficial` / `pluginsFilterCommunity`。
- 响应式网格卡：头像、名称、官方 `verified` 图标（tooltip `pluginsOfficial`）、仓库路径、
  打开主页按钮、`pluginsAdd`——已安装显示 `pluginsAdded`，点击在工具链中打开该插件。
- `pluginsAddCustom` 要来源（URL 或 `.zip` / `.lua` 文件路径，文件选择器限类型，
  标签 `pluginsCustomFileType`）与可选别名。vfox 会搬走本地 `.lua` 文件，故应用传
  临时拷贝（见 [CLI 契约](vfox-cli-contract.md#已知问题)）。

## 任务条

页面下方的一条栏，说明正在运行什么，并打开[任务列表](#任务)；窄窗口里在导航条上方。除总览与任务列表（它们自己显示工作）外的
每个页面，在有任务运行或排队，或有未看过的失败时显示。会画转场的界面里，它在页面中收起与展开。

- 任务运行时：加载指示器、最新运行任务的标题（电脑有多个运行环境时带环境名）、`taskDownloading` 或
  `taskStatusRunning`（等待中时 `taskStatusQueued`），然后是其他运行中任务的 `tasksDockRunning` 与排队任务的
  `tasksDockQueued`，进度已知时有波浪进度条，按钮是 `actionCancel` 与 `taskView`。
- 没有排队或运行中的任务但有未看过的失败时：错误图标、`taskFailed`、最多两行 vfox 消息、`taskView` 与
  `tasksDockDismiss`。打开过任务列表或关掉任务条后，失败即视为看过。

## 任务

所有[运行环境](#运行环境)的任务列表，由任务条、总览的 `tasksAll` 与 snack bar 打开。返回按钮回到打开它的页面，导航仍选中
那个目的地。分段列表：先是运行中的，再是按开始顺序排列的排队任务，然后是已结束的（新在前），页眉
`tasksClearFinished`。每任务展示：

- 标记：加载指示器（运行中）、排队时在队列中的位置（每个运行环境从 1 单独计）、`error`（失败），其余为它所涉插件的
  头像，让大量安装的行彼此区分（与插件无关的用 `succeeded` 或 `cancel`）；
- 标题（`taskInstall`、`taskUse` 等）与状态文本，电脑有多个运行环境时状态文本前带环境名；失败显示 vfox 错误信息；
- 安装中显示波浪进度；
- 取消（排队或运行中）、重试（失败或取消）与展开输出开关：命令行与等宽可选输出
  块，配复制按钮。已完成任务只保留最新 500 行，更早的只计数不显示
  （`taskDroppedLines`）。

其它页时任务完成弹 snack bar（`taskSucceeded`），电脑有多个运行环境时带环境名（`taskInEnvironment`）。失败（`taskFailed` 加 vfox 消息）
常驻至手动关闭，提供打开任务列表的 `taskView`；任务条正在显示该失败的页面除外。snack bar 位于任务条上方；网页端中，
与正在显示的消息相同的 snack bar 取代它，一个操作产生的多个任务不会叠出同样的消息。

## 设置

分段列表分组：

- **外观**：主题（`themeSystem` / `themeLight` / `themeDark` 连接按钮组）、动画（`settingsMotion`：
  `motionSystem` / `motionFull` / `motionReduced` 连接按钮组，见[动效](design-system.md#动效)）、
  `settingsSystemColor`（开关）、8 个颜色 swatch（选其一即关桌面色；选中 swatch 变成
  花形）与语言（`languageSystem` / `English` / `简体中文`；语言名永远用本语言书写）。
- **其他设备**：一个分区，其第一项开关让 Docker 网关、手机与其他电脑连接（`settingsRemote`，开关，先要求确认，
  因为它把电脑开放给网络；端口被占用时副标题会说明原因，`webRemoteFailed`）。应用不在自己的电脑上提供
  网页界面，所以没有给它的开关。轻量模式（`settingsLightweight`，让应用在没有窗口时为其他设备继续运行的开关；
  需要其他设备，关闭时副标题会这么说，`settingsNeedsOtherDevices`）。允许其他设备时，列表增加端口（`settingsWebPort`，文本框，按 Enter 或离开文本框时保存，
  不是 1024 到 65535 的端口会被拒绝）、公网地址（`settingsWebPublicAddress`，文本框：反向代理、隧道或网关发布
应用所用的地址，配对链接与二维码会带上它）、公网隧道（`settingsPublish`，先要求确认的开关：Cloudflare 快速隧道）、
*配对手机*（`webPair`：本机的地址，以及一个对话框，里面有配对链接的
  二维码、链接本身、本机有多个地址时的地址选择，和 `webPairNew`），以及证书（`webCertificate`：
  由应用生成，或用户自己的文件，SHA-256 指纹分行显示且可选中）。轻量模式开启且其他设备已允许时，
  *退出 vfox+*（`webQuit`，先确认）结束应用，因为关闭窗口不再退出它。没有窗口时，应用在托盘里有一个
  图标（`trayToolTip` 说明它是什么），菜单有*打开 vfox+*（`trayOpen`）和*退出 vfox+*（`webQuit`，不再确认：没有窗口可以问）。图标是应用图标的狐狸，不带底板；见
  [架构](architecture.md#托盘)。
- **SSH 主机**（桌面端）：用户添加、编辑和移除的[主机](#ssh-主机)。
- **vfox**：可执行文件及其来源（`settingsExecutableDetected`、
  `settingsExecutableCustom` 或 `settingsExecutableMissing`）与版本、浏览按钮，自定义
  可执行文件配 `settingsExecutableDetect`；额外环境变量 `KEY=VALUE` 行，校验
  （`settingsEnvironmentInvalid`）。它们属于当前显示的运行环境，电脑之外的环境在分区标题写明环境名
  （`environmentSettingsHeader`），vfox 路径在对话框中输入（`environmentExecutableChange`、
  `environmentExecutableTitle`）；下面的 vfox 配置也是该环境的。
- **vfox 配置**：[CLI 契约](vfox-cli-contract.md#配置)每键一编辑器——布尔开关（含
  `diagnostics.onUse`）、`legacyVersionFile.strategy` 与 `path.mode` 菜单（`pathModeLegacy`、
  `pathModeBaseline`、`pathModeAggressive`）、其余文本框（回车或失焦保存；清空重置），未知键 `configOther`。保存列表或表的键
  （如 `path.preserve`、`diagnostics.ignore`）`vfox config` 无法设置，按 vfox 打印的样子显示，带 `configListReadOnly`，非空时
  带 `actionReset`。`aliases` 不在这里编辑：插件的别名在它的选项里。
- **关于**：应用名、版本与许可证，源码与 vfox 文档链接，依赖开源许可证含打包的
  Material Symbols 图标（Apache-2.0，Google）。

## 无障碍

- 纯图标按钮都有 tooltip，同时作为无障碍名。
- 选中项、开关、按钮组暴露选中状态。
- 标题标记为标题。
- 平台要求减少动态效果时全部动效瞬时或静止，除非用户在桌面上选了完整动画（`motionFull`）；桌面上选了减弱动画
  （`motionReduced`）时也如此（见[设计系统](design-system.md#动效)）。
- 文本跟平台字号；布局换行不裁剪。

## 手机端应用

手机端应用（[`mygo/phone`](../../../mygo/phone)）的窗口是四个目的地，名称与图标与桌面相同，在屏幕底部的导航条上，
与上文的紧凑布局一样（手机端应用在任何宽度都用导航条），导航条上方是[任务条](#任务条)。

各目的地一次显示电脑的一个[运行环境](#运行环境)，带上述环境条与对话框；vfox 无法运行时目的地说明原因，电脑有多个运行环境时
任务列表写明每个任务所属的环境。

应用自己绘制各条栏，不用系统的页面：目的地的页面在状态栏下以自己的标题开头，标签上方的页面有一条带标题、返回按钮和操作的栏。
系统的返回键与预测性返回手势返回上一页。

标签上方的页面是 SDK 的详情、一个任务及其输出、任务的完整日志，以及配对页。已配对的手机在标签上方什么也不显示，除非它正在检查
保存的电脑（*正在连接电脑…*，带进度指示）。电脑没有响应时，标签上方的条会显示 *电脑没有响应。请检查网络，并确认电脑上的 vfox+ 正在运行。*
并提供 *重试*；这时标签仍然在屏幕上。原本正常的连接中断时，手机会重试，过了五秒仍未恢复才显示这条提示，短暂的中断因此不会让页面移动。

配对页在以下情况显示：手机没有电脑、需要重新配对（*需要重新配对*）、电脑的证书已经改变（*电脑的证书已经改变*）；另外，*配对新链接*
也在标签上方打开它。页面有简短的说明（*如何配对*）与一个配对链接的输入框，三个按钮填入它：*粘贴*、*拍照*（相机读取二维码）与
*相册*（二维码的图片）。*连接* 检查电脑，并打开对话框 *信任这台电脑吗？*。对话框在检查时显示 *正在检查电脑…*，之后显示电脑证书的指纹，
并有 *取消* 与 *信任并配对*。指纹与之前配对时的不同时，一行红字会提醒。只有人点击 *信任并配对*，手机才会配对。

设置里有 *这台手机* 卡片（它配对的电脑、*配对新链接* 与 *断开连接*）、其他设备的连接（*连接*：*其他设备*，含端口与
轻量模式；*配对手机*；以及 *退出 vfox+*，它退出电脑上的应用）、*应用*（*vfox 可执行文件*、*应用语言*、*界面语言* 与
*环境变量*）与 *vfox 配置*，即 vfox 的配置。应用语言是电脑的，手机在电脑上设置它。界面语言是手机自己的偏好，只改变手机的
界面：可以跟随系统的语言，也可以固定为英文或简体中文。

总览画与桌面相同的[图](design-system.md#图画)，数据来自电脑的[场景](remote-protocol.md#场景)：进行中是手机所选模式的安装
画面及其阶段（模式由手机选择并记住），在用版本画成地图或列成列表，同样由手机选择并记住。手指只左右转动图，在图上竖直滑动
用来滚动页面。电脑上的 vfox+ 较旧时不回答场景，总览就只有任务行和列表。

总览列出[健康结果](#健康结果)、[系统里的 SDK](#系统里的-sdk)（工具链的 `detect` 图标也能打开其页面）与电脑的[终端](#终端)。

它的组件、颜色、形状与弹簧与桌面相同，见[设计系统](design-system.md#手机端应用)。
