# 手机端 App

> [English](../../en/user/android.md)

手机端 App 用手机操控 PC 上的 vfox-plus。它是安卓原生应用，在手机上名为 vfox+：它不是窗口里的网页，
而是自己绘制界面，并直接调用 PC 上的 vfox-plus，所以 PC 上要开启*其他设备*。界面里指向其他网站的链接
（如插件主页）会在手机的浏览器里打开。

## 安装

按[安装](install.md#安卓)所说，安装最新 GitHub release 中的 `.apk`。手机端 App 的包名是
`dev.vfox.vfoxplus`，与之前在窗口里显示网页界面的安卓客户端相同。手机端 App 不会接手那个客户端保存的
东西，所以替换那个客户端之后需要重新配对手机。如果安卓拒绝在那个客户端上覆盖安装，先卸载它。

## 配对手机

手机需要能到达 PC：同一 Wi-Fi，或其他网络路由。

1. 在 PC 上打开 vfox-plus，进入*设置 → 其他设备*，打开*其他设备*，并在随后的询问中点**允许**（Allow）。
2. 在 PC 的防火墙中放行其他设备的端口（默认 8369）。
3. 在 PC 上点*配对手机*旁的**显示二维码**（Show code）。PC 会显示一个二维码和它的链接；点**复制链接**
   （Copy link）即可复制链接。
4. 在手机上打开 vfox+。配对界面有三种获取链接的方式，并排放着。

   **拍照**（Photo）用相机拍下二维码。安卓会请求一次相机权限。如果拒绝，App 会提示*相机权限未开启*，
   并提供**打开设置**（Open settings），或改为选择图片。把相机对准二维码，点**拍摄**（Take the photo）。

   **相册**（Picture）从手机的相册中选一张二维码图片。只能读取 PNG 与 JPEG 图片。

   **粘贴**（Paste）粘贴你复制的链接，然后点**连接**（Connect）。也可以把链接输入或粘贴到*配对链接*
   （Pairing link）输入框里，再点**连接**。

   拍照或选图之后不需要点**连接**：App 读到二维码后就立即检查 PC。

5. App 检查 PC 后显示*信任这台电脑吗？*（Trust this computer?），并给出 PC 证书的 SHA-256 指纹。把它与
   PC 上*设置 → 其他设备*里*证书*（Certificate）一项下显示的 SHA-256 指纹核对。
6. 只有两个指纹一致时，才点**信任并配对**（Trust and pair）。App 会保存 PC 的地址与指纹；证书若不是安卓
   本来就信任的，还会固定它：此后只接受这个证书，拒绝任何其他证书。

截图用的是英文界面。

| 配对界面 | 询问是否信任这台电脑 |
| --- | --- |
| ![手机端 App 的配对界面（英文界面）：配对链接输入框，以及 Paste、Photo、Picture 三个按钮](https://iili.io/oBPsvSt.png) | ![询问是否信任这台电脑的对话框：PC 证书的指纹，以及 Cancel 与 Trust and pair 两个按钮](https://iili.io/oBPL9xj.png) |

链接一次性有效，五分钟后过期。如果 App 提示链接无效、已使用或已过期，请在 PC 上重新生成。

深链 `vfoxplus://pair?link=…` 会打开配对界面并填入链接，同样去检查 PC。它不会自行配对：仍需核对指纹，
并点**信任并配对**。

## 四个目的地

底部栏有四个目的地，与桌面应用相同：**总览**（Overview）、**项目**（Projects）、**工具链**（Toolchain）与
**设置**（Settings）。有任务在运行、排队或失败时，它们上方的任务条会说明，点它打开任务列表。它们显示的内容与桌面应用相同，
差别见[与桌面应用的区别](#与桌面应用的区别)。

| 总览 | 项目 | 工具链 | 设置 |
| --- | --- | --- | --- |
| ![手机端 App 的总览](https://iili.io/oCYaT2p.png) | ![手机端 App 的项目页](https://iili.io/oCYauYN.png) | ![手机端 App 的工具链](https://iili.io/oCYalCG.png) | ![手机端 App 的设置](https://iili.io/oBPsQlS.png) |

电脑或它的发行版、容器、主机上没有 vfox、vfox 无法运行或低于 1.1.0 时，App 提供**安装 vfox**（Install vfox）或
**更新 vfox**（Update vfox），由电脑像[桌面应用那样](using.md#找不到-vfox-时)完成（电脑上的 vfox+ 足够新时）。

**总览**显示 vfox 的版本与刷新按钮；**进行中**（Activity）画出正在安装的版本及 vfox 所在阶段（解析、下载、校验、解压），
画法由页眉选择（**传送带** Conveyor、**轨道仪表** Orbit、**织机** Loom、**船闸** Locks 或**节拍** Rhythm），下面是排队与运行
中的任务；**待处理**（Needs attention）列出缺版本的项目（带**补齐**（Install））、电脑上 vfox 尚未管理的 SDK（带**查看**
（View），打开**电脑上的 SDK**（SDKs on the computer）页面：按 SDK 列出其他工具安装的版本，可按来源筛选，点**链接**
（Link），插件未添加时点**添加并链接**（Add and link），也可以多选后点**链接所选**（Link N selected）；目录里还装着其他程序
的安装，在插件添加后提供**用 vfox 安装**（Install with vfox）），以及健康检查的结果（最严重的在前，其余点**显示全部**（Show all）查看），各带能做的操作，如**重装**（Reinstall）、**纳入**
（Adopt）或**取消链接**（Unlink），点开看改了什么；**在用版本**（In use）是项目、它们使用的版本与插件组成的河流地图，也可以
换成**列表**（List）：每个 SDK 的全局版本与每个项目用到的版本。左右拖动地图或传送带可以转动它，点地图上的节点打开它代表的
东西。下面的**终端**（Terminals）列出电脑上的各种 Shell 以及是否激活了 vfox；展开一个查看激活命令并点**复制**（Copy）。
Clink 另有**获取 clink_vfox.lua**（Get clink_vfox.lua）。它下面的**更多终端**（More shells）列出 vfox 支持而电脑上没有的终端：
**下载**（Download）在手机上打开官方页面，**复制**（Copy）复制安装命令，到电脑上运行。电脑上的 vfox+ 较旧时显示**在终端中使用这些版本**（Use the versions
in a terminal），按所选 Shell 说明。没有任务在运行时，**最近任务**（Recent tasks）列出最后三个，**全部任务**（All tasks）打开
全部。

**项目**列出由 `.vfox.toml` 指定所用版本的文件夹，在电脑上添加；**添加项目**（Add project）提供电脑上开发容器的项目。
项目页写出文件要求的每个版本以及补救办法：**安装**（Install）、**使用**（Use）名称所指的某个已安装版本，或用**补齐缺失**
（Install missing）安装所有靠安装能补上的版本。**添加工具**（Add tool）把某个插件的已安装版本固定到项目里，工具菜单里的**从项目中移除**
（Remove from project）再把它删掉，刷新按钮重新读取文件。**从列表移除**（Remove from list）忘掉添加过的项目，文件保留。

**工具链**列出已安装的插件及其当前版本，并可搜索；**全部更新**（Update all）更新它们，**添加插件**（Add plugin）打开
插件仓库。在仓库里搜索，用**全部**（All）、**官方**（Official）或**社区**（Community）筛选，在某个插件上点**添加**
（Add）；每张卡片上的**主页**（Homepage）按钮会在浏览器里打开插件主页。**从来源添加**（Add from source）按来源
地址（*Source URL*，来源地址）添加插件，别名可选。同一个对话框里的**上传并添加**（Upload & add）下面，**选择文件**
（Choose a file）会打开手机的文件选择器：选一个不超过 32 MiB 的 `.zip` 压缩包或 `.lua` 脚本，App 把它发给 PC，由 PC
按它添加插件，别名用你填写的那个。别的文件会被立即拒绝。

点开一个插件进入它的页面。**添加版本**（Add version）下载版本，**链接本机已有…**（Link one on this computer…）
把 PC 上已有的 SDK 纳入 vfox-plus，**按名称安装…**（Install by name…）安装下载列表里没有的版本。能在 PC 上查找
SDK 的插件，会把找到的列在**本机发现**（Found on this computer）下，每个带**链接**（Link），其他工具安装的也一并列出。**版本**（Versions）页签
列出已安装版本，带**全局**（Global）、使用它的项目、**链接**（Linked）或它所复制的版本等标签；每个版本可以**设为全局**
（Use globally）、**重装**（Reinstall）、**命名别名**（Name alias）或**卸载**（Uninstall）。**选项**（Options）页签只在
插件有选项时出现，包含**插件变量**（Plugin variables，每项都有**更改**（Change））、**版本文件**（Version files）、
**别名**（Aliases，每个都可以**删除别名**（Remove alias））、**须知**（Notes）与**文档**（Documentation）。下载版本
时可以搜索可安装版本，用列表上方的筛选 Chip 收窄，再**安装**（Install）或**安装并使用**（Install and use）。

任务列表列出 PC 上以任务运行的操作及其状态。点开一条任务即可看到它的输出，然后用**取消**（Cancel）、**重试**
（Retry）、**完整日志**（Full log）或**复制日志**（Copy log）。**清除已完成**（Clear finished）会忘掉已完成的任务。
排队或运行中的任务结束时会有消息提示，并带**查看**（View）按钮；正在看任务列表时不提示成功，任务条显示的失败也不再提示。失败的消息会一直保留，直到你关闭它。

| 插件页面 | 添加插件 | 任务 |
| --- | --- | --- |
| ![nodejs 页面与已安装版本](https://iili.io/oCYa7TX.png) | ![从来源或文件添加插件的对话框](https://iili.io/oCCkmLG.png) | ![任务列表](https://iili.io/oCYaYjn.png) |

**设置**从上到下有以下几节：

- **这台手机**（This phone）：*已连接到*（Connected to）PC 的地址，有**配对新链接**（Pair a new link）
  与**断开连接**（Disconnect）。
- **连接**（Connections）：**其他设备**（Other devices）开关。打开时会询问*允许其他设备？*（Allow other
  devices?），点**允许**（Allow）；关闭时会询问*停止其他设备的访问？*（Stop other devices?），点**停止**
  （Stop），这台手机也会断开。然后是**端口**（Port）、**配对手机**（Pair a phone）及其**显示二维码**
  （Show code，为另一台设备显示配对链接的二维码）、**轻量模式**（Lightweight mode），以及**退出 vfox+**
  （Quit vfox+）。退出前会要求用**退出**（Quit）确认；它会结束 PC 上的 vfox-plus，断开所有设备，并取消
  正在运行的任务。
- **应用**（Application）：**vfox 可执行文件**（vfox executable）、**应用语言**（Application language，
  由 PC 保存）与**界面语言**（Interface language，只改变这台手机的界面）。两者都有*跟随系统*（system）、
  *English* 与*简体中文*。然后是**环境变量**（Environment variables），每行一个 `KEY=value`，用**保存**
  （Save）保存。
- **vfox 配置**（vfox config）：PC 上 vfox 的设置。打开某一项的**操作**（Actions）菜单，选**修改**（Edit）
  来更改它，或选**重置**（Reset）来删除它。

App 跟随手机的深色主题；文字大小与动效跟随系统设置。

| 深色主题的配对界面 | 深色主题的总览 |
| --- | --- |
| ![深色主题下手机端 App 的配对界面](https://iili.io/oBPsjov.png) | ![深色主题下手机端 App 的总览](https://iili.io/oCYaxEv.png) |

## 手机无法连到 PC 时

如果手机与 PC 断开，App 会继续尝试。几秒后仍连不上 PC 时，顶部会出现一条提示：“电脑没有响应。请检查网络，
并确认电脑上的 vfox+ 正在运行。”并提供**重试**（Retry）。

会话结束后，配对界面会显示*需要重新配对*（This phone must pair again）。这发生在 PC 上的 vfox-plus 重新启动
之后、关闭*其他设备*之后，以及 24 小时的会话到期之后。在 PC 上复制新链接，然后在配对界面点**粘贴**
（Paste），再点**连接**（Connect）。

如果 PC 的证书变了，App 会拒绝连接，并显示*电脑的证书已经改变*（The computer's certificate changed）。
重新配对之前，按第 5 步在 PC 的设置里核对指纹。

## 与桌面应用的区别

- **相机**拍下二维码，不是实时扫描。
- **项目**在电脑上添加（开发容器的文件夹除外），手机也不能复制安装路径。
- **终端**在电脑上激活：手机只复制激活命令。
- **SSH 主机**在 PC 上添加、编辑和移除；手机可连接它们。OpenSSH 需要密码或验证码时，提示会显示在 PC 上，回答不会发送到手机。
- **证书、公网地址与公网隧道**只在 PC 上设置。
- **断开连接**只在这台手机上忘记 PC。PC 上的会话会保持到 24 小时后过期，PC 不会撤销它。
