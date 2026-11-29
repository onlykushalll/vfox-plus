# vfox-plus 用户指南

> [English](../../en/user/index.md)

vfox-plus 是 [vfox](https://vfox.dev)（跨平台版本管理器）的图形化前端。遵循
[Material 3 Expressive](https://m3.material.io/) 设计语言，支持英文与简体中文，
跟随桌面主题与强调色。

![vfox+ 主页](https://iili.io/nmPt4s9.png)

| 某 SDK 的已安装版本 | 可安装版本（深色主题） |
| --- | --- |
| ![已安装的 nodejs 版本](https://iili.io/nD3UCUQ.png) | ![可安装的 nodejs 版本，深色主题](https://iili.io/nmsEYaR.png) |

| 正在安装 | 可跟随、可取消的任务 |
| --- | --- |
| ![正在安装 nodejs 版本](https://iili.io/nmserve.png) | ![任务](https://iili.io/nD3UuzF.png) |

| 插件仓库 | 简体中文设置 |
| --- | --- |
| ![插件](https://iili.io/nmPmysS.png) | ![设置](https://iili.io/oFDBArX.png) |

| 窄窗口主页 | 窄窗口 SDK 页 |
| --- | --- |
| ![窄窗口主页](https://iili.io/nmsehps.png) | ![窄窗口 SDK 页](https://iili.io/nyiVOCB.png) |

| 选择要列出的 Java 发行版 | Temurin，用 Chip 筛选长期支持版 |
| --- | --- |
| ![Java 的发行版](https://iili.io/nmscPIe.png) | ![Temurin 的长期支持版](https://iili.io/nmsE73v.png) |

| Flutter 的通道与架构 | Node.js 的选项 |
| --- | --- |
| ![稳定通道的 Flutter 版本](https://iili.io/nmiddRn.png) | ![Node.js 的选项](https://iili.io/nmixiJf.png) |

| 手机上的网页界面 | 网页界面里的 Java |
| --- | --- |
| ![手机上的网页界面主页](https://iili.io/nmiu8kG.png) | ![网页界面里的 Temurin 长期支持版](https://iili.io/nmiADFt.png) |

## 它能做什么

- 除了电脑上的 vfox，还分别管理每个 WSL 发行版和开发容器里的 vfox（见[运行环境](using.md#运行环境)）。
- 一眼看到在用的内容、需要处理的事项与已安装 SDK 的健康状况：项目、版本与插件组成的地图，以及安装逐站前进的传送带，
  桌面、浏览器和手机上都有。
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

vfox-plus 通过 vfox 命令行工具干活，vfox 需另行安装（见
[vfox 安装指南](https://vfox.dev/zh-hans/guides/quick-start.html)）。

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
