# vfox-plus 用户指南

> [English](../../en/user/index.md)

vfox-plus 是 [vfox](https://vfox.dev)（跨平台版本管理器）的图形化前端。遵循
[Material 3 Expressive](https://m3.material.io/) 设计语言，支持英文与简体中文，
跟随桌面主题与强调色。

![vfox+ 总览：需要处理的事项与在用版本地图](https://iili.io/onCRhva.png)

| 项目与它的 `.vfox.toml` 要求的版本 | 深色主题的总览 |
| --- | --- |
| ![项目列表与其中一个项目要求的版本](https://iili.io/oC57Yc7.png) | ![深色主题的总览](https://iili.io/onCRNTv.png) |

| WSL 发行版与开发容器 | 安装的传送带 |
| --- | --- |
| ![vfox 的运行环境：这台电脑、WSL 发行版、开发容器与 SSH 主机](https://iili.io/onC5n8g.png) | ![传送带上正在安装的版本与排队的另一个](https://iili.io/onC5TtR.png) |

| 某 SDK 的已安装版本 | 可安装版本（深色主题） |
| --- | --- |
| ![已安装的 nodejs 版本](https://iili.io/oC55OQ4.png) | ![可安装的 nodejs 版本，深色主题](https://iili.io/oC5RyX4.png) |

| 正在安装 | 可跟随、可取消的任务 |
| --- | --- |
| ![正在安装 nodejs 版本](https://iili.io/oC55K7e.png) | ![任务](https://iili.io/oC55hps.png) |

| 插件仓库 | 设置 |
| --- | --- |
| ![插件](https://iili.io/oC551Bp.png) | ![设置](https://iili.io/oC57l9e.png) |

| 窄窗口的总览 | 窄窗口 SDK 页 |
| --- | --- |
| ![窄窗口的总览](https://iili.io/onCRLZl.png) | ![窄窗口 SDK 页](https://iili.io/oC5RLgt.png) |

| 选择要列出的 Java 发行版 | Temurin，用 Chip 筛选长期支持版 |
| --- | --- |
| ![Java 的发行版](https://iili.io/oC55qmb.png) | ![Temurin 的长期支持版](https://iili.io/oC55zBV.png) |

| Flutter 的通道与架构 | Node.js 的选项 |
| --- | --- |
| ![稳定通道的 Flutter 版本](https://iili.io/oC55d1S.png) | ![Node.js 的选项](https://iili.io/oC55chv.png) |

| 浏览器里的网页界面 |
| --- |
| ![宽窗口里网页界面的总览](https://iili.io/oC55QCQ.png) |

| 手机上的网页界面 | 网页界面里的项目 | 网页界面里的 Java |
| --- | --- | --- |
| ![手机上网页界面的总览](https://iili.io/oC55b3P.png) | ![手机上网页界面里的项目](https://iili.io/oC55rve.png) | ![网页界面里的 Temurin 长期支持版](https://iili.io/oBr2O6G.png) |

| 安卓 App | 它的项目 | 一个插件 |
| --- | --- | --- |
| ![安卓 App 的总览](https://iili.io/oCYaT2p.png) | ![安卓 App 里的项目](https://iili.io/oCYauYN.png) | ![安卓 App 里插件的页面](https://iili.io/oCYa7TX.png) |

## 它能做什么

- 除了电脑上的 vfox，还分别管理每个 WSL 发行版、开发容器和你添加的 SSH 主机里的 vfox（见[运行环境](using.md#运行环境)）。
- 一眼看到在用的内容、需要处理的事项与已安装 SDK 的健康状况：画成流域的项目、版本与插件地图，以及传送带、轨道仪表、织机、
  船闸或节拍形式的安装画面，桌面、浏览器和手机上都有。
- 找出电脑上 vfox 尚未管理的 SDK（包括 nvm、SDKMAN!、pyenv 等版本管理器和 Homebrew、apt、Scoop 等包管理器安装的）
  并链接你选中的、添加所需插件，SDK 在安装或链接后发生变化（如运行 `flutter upgrade`）时提醒你，列出电脑上
  的各种终端（PowerShell、命令提示符、Git Bash、WSL 发行版等）是否激活了 vfox，并在你要求时激活，还提供缺少的终端的官方
  下载页面。
- 认识你的项目：它们的 `.vfox.toml` 要求哪些版本、缺哪些，并安装或改用已安装的版本。
- 安装、卸载、切换 SDK 版本，可全局或仅对当前项目，带实时下载进度。
- 浏览 vfox 插件仓库，添加插件（也支持 URL 或文件）、更新与移除。
- 每次变更都是一条任务，可跟随进度、可取消、可重试。
- 编辑 vfox 配置（代理、仓库源、存储目录、旧版版本文件、缓存、超时）与下载镜像
  等额外环境变量。
- 提供 vfox-java、vfox-nodejs、vfox-flutter、vfox-gradle、vfox-golang、vfox-python、vfox-maven、vfox-php、vfox-dart、vfox-kotlin、vfox-dotnet 与 vfox-cmake 在普通列表之外的功能：选择要列出的 Java
  发行版（共 31 个）、筛选 Chip（LTS、JavaFX、通道、架构、GraalPy，Windows 上 PHP 的 TS 与 NTS 构建，.NET 的发行版，以及 CMake 的候选版）、按名称安装与下载镜像，见
  [Java、Node.js、Flutter、Gradle、Go 与 Python](using.md#javanodejsfluttergradlego-与-python)。vfox-erlang、vfox-clang、vfox-etcd、vfox-deno、vfox-groovy、vfox-scala、vfox-zig 与 vfox-elixir 各有一节：[Erlang 与 Clang](using.md#erlang-与-clang)、[Elixir](using.md#elixir) 与 [etcd、Deno、Groovy、Scala 与 Zig](using.md#etcddenogroovyscala-与-zig)。
- 一步安装并使用某个版本、把机器上已有的 SDK 链接进来、给版本起别名、检查 vfox 与已安装 SDK 的健康状况，
  这些都是 vfox 1.1.0 才有的功能。
- 你允许的话，同一网络里的手机、网关和其他电脑可以连接它（走 HTTPS）；还可以不留窗口地在后台
  运行，见[其他设备与轻量模式](remote.md)。

vfox-plus 通过 vfox 命令行工具干活：可以让它为你[安装](using.md#找不到-vfox-时) vfox，或按
[vfox 安装指南](https://vfox.dev/zh-hans/guides/quick-start.html)自行安装。

## 指南

| 指南 | 内容 |
| --- | --- |
| [安装](install.md) | 在 Linux、Windows 11 或安卓上装 vfox-plus。 |
| [使用](using.md) | 桌面应用：总览、项目、工具链、任务与设置。 |
| [其他设备与轻量模式](remote.md) | 让网关、手机和其他电脑连接，不留窗口地后台运行 vfox-plus。 |
| [手机端 App](android.md) | 用手机操控 PC 上的 vfox-plus。 |
| [网关（Docker）](gateway.md) | 把某个 vfox-plus 的界面显示给与容器配对的浏览器。 |

## 许可证

vfox-plus 采用 [Apache License 2.0](../../../LICENSE)。Material Symbols 由
Google 以 Apache License 2.0 授权。
