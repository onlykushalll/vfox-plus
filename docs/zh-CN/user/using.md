# 使用 vfox-plus

> [English](../../en/user/using.md)

应用有四个去向：总览、项目、工具链与设置。宽窗口在侧边栏，窄窗口在底部栏。有任务运行时，页面底部的任务条说明它们在做什么。

## 运行环境

![vfox 的运行环境：这台电脑、WSL 发行版、开发容器与 SSH 主机](https://iili.io/onC5n8g.png)

除了电脑上的 vfox，vfox-plus 还管理它找到的每个 WSL 发行版和开发容器里的 vfox：包括 VS Code 与 dev container 工具用电脑上的 Docker，或运行中发行版里的 Docker 创建的容器。它还管理你添加的 [SSH 主机](#ssh-主机)上的 vfox。每个运行环境有自己的插件、SDK、设置和任务。

- 运行环境多于一个时，侧栏顶部的切换器（窄窗口和手机上是页面上方的一条）显示当前查看的环境，点开可看到全部环境及状态。**刷新**会重新查找。
- 查找不改动任何东西：未运行的发行版或容器只有在你按**启动**时才启动。你启动过的发行版在 vfox-plus 运行期间视为已启动，即使 WSL 在它空闲时停止了它。
- 要管理某个环境，其中需要 vfox 1.1.0 或更新版本：可在应用里[安装](#找不到-vfox-时)，或在该环境的设置里填写它的路径。更旧的 vfox（电脑本身也一样）只显示、不修改。
- 其他环境的项目文件夹或 SDK 目录是环境内部的路径。当环境能看到你的文件时（发行版挂载的盘、挂载进容器的文件夹），浏览按钮可以直接选取。
- 任务列表显示所有环境的任务，不同环境的任务并行执行。

### SSH 主机

在桌面应用设置的 **SSH 主机**分区或运行环境列表中，用**添加 SSH 主机**添加经 SSH 访问的 Linux 或 macOS 机器。不支持 Windows 机器。

- **目标**是你 `~/.ssh/config` 里的名字（输入时会提示）、主机名或 `user@host`；名称、端口和身份文件都是可选的。
- vfox-plus 用电脑上的 OpenSSH 客户端登录，沿用它的密钥、代理和配置。OpenSSH 需要密码、密钥口令或键盘交互式回答（例如验证码）时，桌面应用会显示遮蔽输入的提示；经跳板机（`ProxyJump`）时提示会写明是在问谁。ssh 需要确认（例如是否把密钥加入代理）时给出是/否，需要触摸安全密钥时会提示，触摸后提示自动关闭。从网页或手机发起连接也一样。如果轻量模式下窗口已关闭，应用会重新打开窗口来显示提示；关闭窗口即取消提示。回答只用于本次登录，不会保存，也不会发送到浏览器或手机。
- 在 Linux 和 macOS 上，只在连接时问一次：vfox-plus 保持一个由各命令共享的连接，直到你退出它或移除主机。连接中断时下一条命令会重新登录；关闭提示后，主机视为未连接，直到你按**连接**。`~/.ssh/config` 里配置了 `ControlPath` 的主机按你的配置共享。Windows 的 OpenSSH 不能共享连接，每条命令都会询问密码或验证码，请使用密钥或代理。早于 8.4 的 OpenSSH 可能根本无法询问。退出 vfox-plus 时，它会结束正在你的主机上运行的命令；需要重新登录才能结束时（例如 Windows 上用密码的主机），命令会继续运行。
- 从网页界面或手机应用发起的连接会一直等到你在电脑上回答。
- 它只信任你接受过的主机密钥，跳板机的也一样：对新主机，先在终端里连接一次，把 ssh 显示的指纹与主机的核对。（你的 ssh 配置允许跳板机接受新密钥时，它会照办，和在终端里一样。）
- 按**连接**之前不会建立任何连接；连接过的主机一直保持连接，直到你退出 vfox-plus，或它要求重新登录而你关闭了提示。无法连接时，页面会说明原因和做法，并给出可复制的命令。
- 要管理主机，像其他环境一样在其中安装 vfox 1.1.0 或更新版本。
- Web 界面和手机应用列出并连接你的主机；只有桌面应用能添加、编辑和移除它们。

## 总览

- vfox 版本与可执行文件位置，带刷新按钮。
- **进行中**：有安装或任务时，画出正在安装的版本、vfox 所在的阶段（解析、下载、校验、解压）与下载进度，下面列出运行中的任务与
  接下来的两个排队任务。页眉选择画法：**传送带**（一站一站运到版本货架）、各阶段组成的**轨道仪表**、每个安装织一行的**织机**、逐级
  注水的**船闸**，或音符落下的**节拍**。
- **待处理**：缺版本的项目，安装能补上时带**补齐**；[本机 SDK](#本机-sdk) 里 vfox 尚未管理的数量，带**查看**；以及 vfox 与
  已装 SDK 的健康状况。每项结果直接说明问题，例如 `flutter@3.47.7-x64` 有改动（对 vfox 安装的版本运行 `flutter upgrade`
  就会这样），并给出能做的操作：**重装**、**纳入**、**取消链接**、**安装**、**添加插件**或**删除别名**，删除东西前会先询问
  （vfox 重装前会先删掉旧副本）。点一项查看改了什么以及 vfox 的建议。这里列出最严重的五条（错误在前），**显示全部**列出其余。**检查健康**让 vfox
  重新检查。
- **在用版本**：画成流域的地图：插件是泉眼，被使用的版本是水潭，项目与全局版本是小岛，由河流相连，可以拖动旋转；也可以切到
  **列表**：有在用版本的插件，以及你的项目和其中每个工具的版本。点节点或行打开对应页面。
- **终端**：本机的各种 Shell 以及各自是否激活了 vfox：Windows 上有 PowerShell 7、Windows PowerShell、命令提示符、Git Bash、
  Nushell 与各 WSL 发行版，Linux 与 macOS 上有 Bash、Zsh、fish、Nushell 与 PowerShell。展开一个可看到写入启动文件的那一行
  或要运行的命令（带复制按钮），以及阻止激活的原因（如 PowerShell 的执行策略）。**激活**会在你同意后替你写入，并说明改哪个
  文件；Clink 需手动设置。WSL 发行版会打开它的[运行环境](#运行环境)，里面有它自己的终端。展开下面的**更多终端**，可看到
  vfox 支持而电脑上没有的终端，如 fish、Nushell 或 PowerShell，Windows 上还有 Git for Windows 与让命令提示符使用项目版本的
  Clink。**下载**打开其官方页面；系统的包管理器能安装时，复制命令到终端里运行。vfox-plus 本身不安装任何终端。
- **最近任务**：没有任务运行时显示。

## 本机 SDK

![其他工具在电脑上安装的 SDK，按 SDK 列出](https://iili.io/oC55Xvn.png)

从总览的**查看**或工具链的“地球放大镜”图标打开**本机 SDK**页面，它按 SDK 列出电脑上除了 vfox 版本之外的东西：其他工具
安装的 SDK（nvm、fnm、Volta、SDKMAN!、asdf、mise、pyenv、conda、uv、pnpm、Homebrew、apt 及 LLVM 的 apt 包、Snap、Scoop，
以及 Windows 与 macOS 的安装程序等，在各插件[档案](../dev/profiles.md#安装位置)所列的位置查找，不运行任何东西），以及插件
找到的安装（`vfox link --detect`，不改动任何东西）。筛选标签可以只看某一来源。

- **链接**把一个安装链接为其插件的版本，文件保留在原处。插件还没添加时，**添加并链接**先添加插件；SDK 标题上的按钮链接它的
  全部安装。
- 选中多个后用**链接所选**，它会先列出要链接的内容。vfox 用不了的名称会请你换一个。
- 目录里还装着其他程序的安装（如 `/usr`）不链接，否则这些程序都会进入 PATH：用**用 vfox 安装**改装这个版本。
- **可添加的插件**：PATH 上有其命令、但没有发现任何安装的插件。
- 无法查找或查找失败的插件提供**手动链接**。vfox 1.1.0 在 Windows 上无法用 java 与 golang 插件查找，请手动链接目录。
- **已跳过**说明 vfox 为何略过某个安装，例如同名版本已安装。

## 项目

![项目列表与其中一个项目要求的版本](https://iili.io/oC57Yc7.png)

添加项目文件夹，查看它的 `.vfox.toml` 要求哪些版本，以及 vfox 在那里能用哪些。开发容器的项目文件夹会被建议。电脑上可以
添加任意文件夹；网页界面与手机端应用只能添加建议的文件夹。

- **补齐缺失**安装每个缺失的版本（缺的插件 vfox 会先添加），每个工具也有自己的**安装**。
- 版本只写了一部分（如 `nodejs = "22"`）或写别名时，vfox 无法使用它；**使用 22.21.0** 把它指到的已安装版本写入项目。
- **添加工具**让项目使用某个插件的已安装版本。工具菜单里的**从项目中移除**再把它从项目的 `.vfox.toml` 删掉。
- **从列表移除**只忘掉项目，文件保留。

## 工具链

已安装插件列表，标出当前版本，带**更新全部插件**、打开插件仓库的**添加插件**与打开[本机 SDK](#本机-sdk) 的图标。点一个看详情：描述、主页、**添加版本**，
应用认识的插件（见 [Java、Node.js、Flutter、Gradle、Go 与 Python](#javanodejsfluttergradlego-与-python)）还有两个页签
**版本**与**选项**。宽窗口里详情始终是打开的，你没选时是在用的那个插件。

**版本**列出已装版本，最新在前，标签说明每个版本的用途：**全局**、**项目：**某项目、**链接**、**副本**与 `@别名`。当前版本有标记，
其它版本可设为全局默认。每个版本还可固定到某个项目（在其目录下）、复制安装路径、重装（先确认）、命名别名或卸载。健康检查认为有问题的版本带标签（如
**已变化**），菜单里有**详情**。链接版本显示它指向的
文件夹，卸载只删链接；别名当版本用，**选项**页签列出、命名与删除别名。移除插件本身会删掉它的全部版本，操作前会确认。

**添加版本**显示可下载的版本：按文本过滤，只看带备注（如 LTS）的或只看已安装的。安装显示实时下载进度，可取消。列表里每个版本
都有**安装**，旁边的菜单里有**安装并使用**。**按名称安装…** 用 vfox 能理解的名称安装列表里没有的版本，例如用 `24` 安装最新的
Node.js 24，勾选**安装后使用**可一次装好即用。**添加版本**菜单里的**链接本机已有…**把机器上已有的 SDK 纳入管理，不必重下：能
查找的插件会列出找到的安装（`vfox link --detect`），其后是其他工具安装的（见[本机 SDK](#本机-sdk)），逐个**链接**；**选择文件夹…**按你写的目录与版本名链接。没有任何已装版本的
插件，页面上直接显示找到的安装。

### Java、Node.js、Flutter、Gradle、Go 与 Python

插件 [vfox-java](https://github.com/version-fox/vfox-java)、
[vfox-nodejs](https://github.com/version-fox/vfox-nodejs)、
[vfox-flutter](https://github.com/version-fox/vfox-flutter)、
[vfox-gradle](https://github.com/version-fox/vfox-gradle)、
[vfox-golang](https://github.com/version-fox/vfox-golang) 与 [vfox-python](https://github.com/version-fox/vfox-python) 的功能不止列出版本，vfox-plus
把这些功能都提供出来：桌面应用与网关的 Web 界面都有，手机端 App 也有，差别见[与桌面应用的区别](android.md#与桌面应用的区别)。用别名添加的插件，如
`vfox add --alias coffee java`，与它所自出的插件提供同样的功能：

- **Java 的发行版。** 单独的 `vfox search java` 只列出 jdk.java.net 上的 OpenJDK。列表上方的
  按钮（**发行版：OpenJDK**）会打开 31 个发行版的列表，例如 Temurin、Zulu、Liberica、Corretto 与
  GraalVM，可以按名称、简称或厂商筛选；**全部发行版**一次列出所有发行版约 2700 个版本，并标明每个版本
  属于哪个发行版。你的选择会被记住，下次打开该插件和重启之后仍然生效；它保存在桌面应用的设置里，所以
  Web 界面和手机端 App 显示的是同一个选择。这和 `vfox search java tem` 是一回事。
- **筛选 Chip。** 列表上方的 Chip 按插件对版本的说明来收窄列表：Java 有 LTS 与 JavaFX，Node.js 有 LTS，
  Flutter 有通道（stable、beta、dev、OpenHarmony）与架构（x64、arm64），Python 有 GraalPy 与 GraalPy Community 两种实现。同一行的 Chip 是“或”的关系，
  不同行互相收窄。
- **按名称安装。** 有些名称由 vfox 在安装时解析：`24` 是最新的 Node.js 24，`latest` 是所有版本中最新的，
  `stable` 与 `beta` 是 Flutter 通道当前指向的版本，`21-tem` 是最新的 Temurin 21，`21-zulu-fx` 是带
  JavaFX 的 Zulu 21，`28.ea-open` 是抢先体验版的 OpenJDK，`3.13` 是最新的 Python 3.13，`3.13t` 是它的自由线程版，`latest` 是最新的 Gradle、Go 或标准 CPython 版本。对话框会为该插件给出这样的名称，并说明
  各自的含义。通道会被它指向的版本替换，之后在**版本**里看到的就是那个版本名。
- **已安装的名称。** 已安装的 Java 版本会标出发行版（带 JavaFX 时也标出），已安装的 Flutter 版本会标出架构。链接版本保留你起的名称（如 `17-system`）。

| 中文界面里的 Java | 中文界面里的选项 |
| --- | --- |
| ![中文界面里 Java 的可安装版本](https://iili.io/oC57o9n.png) | ![中文界面里 Node.js 的选项](https://iili.io/oC57un4.png) |

**选项**页签放的是这个插件特有的内容：

- **插件变量**：插件读取的变量，并提供已检查过的镜像可选：Java 与 Flutter 的 GitHub 镜像、Node.js 的
  下载镜像、Flutter 的存储镜像、Gradle 镜像列表、Go 镜像与 Python 的 python.org 和 uv-build 镜像，它们会加到本应用运行的每条 vfox 命令里，应用会检查地址以 `http://` 或
  `https://` 开头。
- **版本文件**：一个开关，下面是该插件读取的文件：Java 的 `.sdkmanrc`，Node.js 的 `.node-version` 与
  `.nvmrc`（vfox 1.1.0 上双向生效：离开项目切回全局），Gradle 的 `gradle/wrapper/gradle-wrapper.properties`，Python 的 `.python-version`；
  Node.js 与 Python 还有“文件里写的版本怎么选”的选项。
- **须知**：容易让人意外、又没有按钮能说明的几件事，例如不写发行版的 Java 是 jdk.java.net 上的 OpenJDK，只保留
  最新的版本；又如 vfox 管理的 Flutter 不能原地升级，又如部分版本号（如 `3.13`）不会选中自由线程版（`3.13t`）或预发布版。名称怎么写、常用的名称，在**按名称安装**对话框里。
- **纳入、漂移与盖住**：机器上已有 JDK、Gradle、Flutter、Go 或 Python 时，**链接本机已有…**纳入管理，不必重下；SDK 被原地改动时总览**待处理**与 `vfox use` 报告漂移（**重装**，旧安装用**纳入**）；别的工具盖住 vfox 的版本时健康检查指明是谁与做法（`path.mode`、`path.preserve`）。
- **文档**：该插件讲解自身的页面，使用你的语言。

页签的内容来自插件的[配置档案](../dev/profiles.md)。应用内置 version-fox 组织插件的档案，并从在线目录更新（最多每天
一次，设置了更新镜像时经镜像访问）；插件也可以自带档案；设置文件旁 `profiles/` 里你自己的文件优先于它们。应用本身没有
提供的值（例如只有插件提到的镜像），设置前会先展示并请你确认。

### Maven 与 PHP

插件 [vfox-maven](https://github.com/version-fox/vfox-maven) 与 [vfox-php](https://github.com/version-fox/vfox-php) 的功能同样不止列出版本：桌面应用与 Web 界面都有，手机端 App 也有：

- **按名称安装。** `latest` 安装最新的稳定版；预发布版按名称安装，如 `4.0.0-rc-7`。PHP 的 `latest` 是最新的发行版，在 Windows 上是它的线程安全构建。
- **PHP 的构建。** 在 Linux 和 macOS 上，不带后缀的版本是非线程安全构建，`-zts` 名称指线程安全构建，如 `8.5.12-zts`；`vfox search php` 不列出 `-zts` 构建。在 Windows 上，不带后缀的版本是线程安全构建，`-nts` 指非线程安全构建。
- **筛选 Chip。** Windows 上 PHP 有一个“构建”筛选，带 TS 与 NTS 两个 Chip。Linux 和 macOS 没有这个筛选。
- **构建选项。** 在 Linux 和 macOS 上，**选项**页签列出 PEAR、mhash 与 PCRE JIT，各有一个**更改**按钮。PHP 7.4 及以后默认不包含 PEAR，`PHP_WITH_PEAR=yes` 才会构建 `pear` 与 `pecl`；PHP 8.4 及以后默认不包含 mhash 函数，`PHP_WITH_MHASH=yes` 才会构建。两者设置后 configure 都会打印弃用警告。PCRE JIT 默认开启。
- **自由文本的选项。** `PHP_CONFIGURE_OPTIONS` 与 `MAKEFLAGS` 接受任意文本，所以**选项**页签不提供它们。请在*设置 → 环境变量*里以 `KEY=VALUE` 的形式设置；应用会把这一列表传给每条 vfox 命令。
- **本机已有的安装。** **链接本机已有…**会列出 `M2_HOME` 与 `MAVEN_HOME` 指向的 Maven，以及系统软件包、Homebrew、SDKMAN、asdf、mise、Scoop 与 Chocolatey 装的 Maven；Maven 1 探测不到，请用**选择文件夹…**。PHP 也会列出机器上已有的 PHP。两者都需要 vfox 1.1.0 或更高版本。
- **Java 运行时。** Maven 需要 Java 运行时，但插件不会安装它：把 JDK 放进 `PATH` 或设置 `JAVA_HOME`。Maven 1.1 只能在 JDK 8 上运行。
- **构建耗时。** 在 Linux 和 macOS 上，PHP 从源码编译，需要一段时间。编译前会先检查依赖并列出缺少的软件包，缺少时不会开始编译。
- **Windows 运行库。** 在 Windows 上，缺少 Visual C++ 2015-2022 运行库时，安装会在 Windows 请求授权后将其添加。

### Dart、Kotlin 与 .NET

插件 [vfox-dart](https://github.com/version-fox/vfox-dart)、
[vfox-kotlin](https://github.com/version-fox/vfox-kotlin) 与
[vfox-dotnet](https://github.com/version-fox/vfox-dotnet) 在三个界面里也提供这些功能：

- **Dart 的通道。** `stable`、`dev` 与 `beta` 安装该通道上最新的版本，在安装时解析。同时发布在多个通道上的版本会为每个通道各列一次，所以 `vfox search dart` 可能出现两个相同的版本号，注记里写有通道；**通道**筛选可以选择其一。`latest` 是列表中版本号最大的版本，可能是 dev 构建；最新的稳定版请用 `stable`。插件不安装 arm64 构建，尽管 Dart 的官方归档里有 Linux、macOS 和 Windows 的 arm64 SDK。
- **Kotlin。** 版本要完整写出，如 `2.1.0`；`latest` 是 Kotlin 发布页面上最新的版本。若该页面无法读取，搜索与安装会报出原因，而不会猜测版本。有预编译包的平台会一并安装 Kotlin/Native。`kotlinc` 与 `kotlinc-native` 需要 PATH 上有 Java 17 或更高版本，插件不会安装。
- **.NET 的名称与变体。** 通道或发行版如 `8`、`8.0` 或 `8.0.34` 会安装 SDK；`-runtime` 与 `-aspnetcore` 安装较小的发行版，**发行版**筛选可以按它们收窄列表。通道与 `latest` 选的是最新稳定版，只有通道里没有稳定版时才选预览版；`11.0.0-rc.3` 这样的完整版本号直接指定预览版。找不到适用于本机平台的匹配版本时，安装会报错并指出该版本，且不安装任何东西。插件会设置 `DOTNET_ROOT` 与 `PATH`；Linux 上的 SDK 还需要 ICU、libssl 与 zlib。
- **本机已有的安装与变量。** **链接本机已有…**会列出机器上已有的 SDK —— Dart SDK（包括 Flutter 自带的）、来自 SDKMAN、asdf、mise、Homebrew、IDE 自带与 `KOTLIN_HOME` 的 Kotlin 编译器，以及 `DOTNET_ROOT` 与 `DOTNET_HOME` 指向的 .NET SDK —— 需要 vfox 1.1.0 或更高版本。这三个插件不读取变量，也没有旧版版本文件，所以**选项**页签只有说明、可安装的名称与文档。

### CMake

插件 [vfox-cmake](https://github.com/version-fox/vfox-cmake) 在三个界面里也提供这些功能：

- **名称。** 版本要完整写出，如 `3.31.6`；候选版写成 `4.5.0-rc1`。`3.31` 这样的版本线不是发行版，安装会失败。`latest` 安装最新的正式版。
- **候选版。** 插件把候选版排在它所属的正式版之后；还没有正式版的候选版排在最后，所以只要列表里有正式版，`latest` 就是正式版。**候选版**筛选为 `rc1` 到 `rc6` 各设一个 Chip，保留以它结尾的版本。
- **本机已有的安装。** **链接本机已有…**会列出 `PATH`、`CMAKE_HOME`、常见的系统位置里的 CMake，以及 Homebrew、Scoop 或 Chocolatey 装的 CMake。`CMAKE_HOME` 请在*设置 → 环境变量*里以 `KEY=VALUE` 的形式设置：应用会把这一列表传给每条 vfox 命令。
- **要求。** 插件需要 vfox 1.1.0 或更高版本，并要能访问 jsDelivr（版本列表）与 cmake.org（安装包），没有可设置的镜像。它不读取变量，也没有旧版版本文件，所以**选项**页签只有说明、可安装的名称与文档。

### Erlang 与 Clang

插件 [vfox-erlang](https://github.com/version-fox/vfox-erlang) 与 [vfox-clang](https://github.com/version-fox/vfox-clang) 在三个界面里也提供这些功能。vfox-erlang 在 Linux、macOS（Apple 芯片与 Intel）与 Windows（x86-64 与 arm64）上检查过；Windows arm64 上 Erlang/OTP 29.x 会在下载前被拒绝，因为它没有 32 位安装器（[vfox-erlang #48](https://github.com/version-fox/vfox-erlang/issues/48)、[#49](https://github.com/version-fox/vfox-erlang/issues/49)）。vfox-clang 在 Linux、macOS（Apple 芯片与 Intel）与 Windows x86-64 上检查过；在 Windows arm64 上安装停止（[vfox-clang #17](https://github.com/version-fox/vfox-clang/issues/17)）。

- **预编译的 Erlang/OTP。** 在 Linux 上，**预编译构建**选项选一个 Ubuntu 版本（20.04、22.04 或 24.04），就用它的预编译构建安装 Erlang/OTP，而不从源码编译。此时版本列表是预编译构建，按发行版号列出，如 `29.1.2`；最新的构建因版本而异，在 Ubuntu 20.04 上是 28.4.2。名称 `OTP-29.1.2` 也会安装该发行版的预编译构建。预编译安装按发行版号记录，所以请用 `erlang@29.1.2` 运行它：`vfox exec erlang@OTP-29.1.2` 找不到它，会开始安装它，未设置 `USE_PREBUILT_OTP` 时这是一次源码构建。选项留空则从源码编译，需要很长时间，并需要插件源码编译页面中列出的编译工具。选择了预编译构建时，`latest` 是列表中最新的发行版。搜索缓存按插件保存，与选项无关，所以使用预编译构建前请关闭它，见插件的预编译页面。预编译压缩包在解压前，会按 Bob 的 `builds.txt` 为它列出的 SHA-256 校验，安装会打印 `Verifying checksum`；没有列出 SHA-256 的构建会带着警告安装。
- **Erlang 的设置。** `OTP_CONFIGURE_ARGS` 把参数传给 configure，如 `--without-javac`；`MAKEFLAGS` 设置 make 的选项，如 `-j8`。请在*设置 → 环境变量*里以 `KEY=VALUE` 的形式设置。
- **文档。** **选项**页签链接到 vfox-erlang 的文档网站（英文与简体中文），以及它的预编译页面、源码编译页面和 README。
- **Windows。** 在 Windows x86-64 上，`vfox exec erlang@29.1.2 -- erl` 按裸名找不到 `erl`（[vfox#787](https://github.com/version-fox/vfox/issues/787)）。`-- erl.exe` 可以运行它。安装使用官方安装器，插件不校验它，所以会提示未提供校验和。从 1.2.6 起，`erlang@OTP-<版本号>` 也会安装该版本。在 Windows arm64 上，发行版发布 32 位安装器时插件就使用它：`erlang@28.5.0.9` 可以安装，`-- erl.exe` 可以运行。29.x 只发布 64 位安装器，所以在 Windows arm64 上 `erlang@29.1.2` 会在下载前停止，并给出说明（[vfox-erlang #48](https://github.com/version-fox/vfox-erlang/issues/48)；[#49](https://github.com/version-fox/vfox-erlang/issues/49) 提出了这项需求）。
- **Clang。** `latest` 安装列表中标为 latest 的版本。**Conda 频道**选项选择 pixi 安装 clang 所用的 conda 频道，预设为 prefix.dev 与清华镜像；留空则为 conda-forge。每次安装先下载 pixi，约需 1 至 2 分钟，再从频道下载 clang，在 250 至 850 kB/s 的网络上约需 6 至 14 分钟。在 GitHub 的 macOS 运行器上（网络很快），`latest` 的安装在 Apple 芯片上用了 6 秒，在 Intel 上用了 15 秒，安装的 clang 可以运行。
- **Windows。** 在 Windows 上，`vfox exec clang@23.1.6 -- clang` 会运行 shell 的 PATH 上的 clang（如果有，例如 LLVM 安装程序装的），而不是 vfox 装的那个；`-- clang.exe` 运行的是 vfox 装的那个（[vfox#787](https://github.com/version-fox/vfox/issues/787)）。在 Windows arm64 上安装停止：插件只读取 pixi 的 x86-64 Windows 压缩包，而 README 只列出 Windows x86_64（[vfox-clang #17](https://github.com/version-fox/vfox-clang/issues/17)）。
- **Clang 的 GitHub 地址。** 插件用 `GITHUB_URL` 获取版本列表与 pixi 的下载。它没有预设，请在*设置 → 环境变量*里把它设为保持 GitHub 路径的镜像。镜像最好也提供每个压缩包旁边的 `.sha256` 文件：没有它时，安装会提示未提供校验和；镜像返回其他错误时，安装会停止。
- **pixi 的校验和。** Clang 安装时下载的 pixi 压缩包，会在解压之前按 pixi 在旁边发布的 SHA-256 校验。pixi 没有发布时，安装会打印 `WARNING: Checksum is not provided, skip verify...` 并跳过校验；读不到 SHA-256 时，安装停止。
- **本机已有的安装。** **链接本机已有…**运行的 `vfox link --detect clang` 会找出机器上已有的 clang，如 conda、Homebrew 与系统 llvm 目录中的安装，并链接它们，而不再安装一份。需要 vfox 1.1.0 或更高版本。在 Linux、macOS 与 Windows 上检查过。在 macOS 上它找到了 Homebrew 的 llvm；在 Windows（x86-64 与 arm64）上它找到了 LLVM 安装程序装的 clang 与 Visual Studio 自带的 clang。不加 `-y` 时不会链接任何东西。
- **家目录。** 源码编译 Erlang/OTP 时，若安装路径含单引号、双引号、美元符号、反引号、空格、制表符或换行符，会在下载之前停止并说明是哪个字符。安装路径位于 `VFOX_HOME` 下；未设置 `VFOX_HOME` 时，位于用户主目录下的 vfox 目录中。把 `VFOX_HOME` 设为不含这些字符的路径后，检查即可通过。预编译构建可以在含空格的路径下安装。

### Elixir

插件 [vfox-elixir](https://github.com/version-fox/vfox-elixir) 在三个界面里提供这些功能。它在 Linux（x86-64 与 arm64）、macOS（Apple 芯片与 Intel）与 Windows（x86-64 与 arm64）上检查过。在 Windows 上，列表是安装包的列表：`latest` 安装的是 `1.19.5-elixir-otp-28`。安装包能完成，并且与 Erlang/OTP 28 一起可以运行，例如 `vfox exec erlang@28.5.0.9 elixir@1.19.5-elixir-otp-28 -- elixir.bat -v`，输出 `Elixir 1.19.5 (compiled with Erlang/OTP 28)`（x86-64 与 arm64 都检查过）。在 Windows arm64 上，`erlang@29.1.2` 会被拒绝，因为它没有发布 32 位安装器（[vfox-erlang #48](https://github.com/version-fox/vfox-erlang/issues/48)、[#49](https://github.com/version-fox/vfox-erlang/issues/49)）。

- **先装 Erlang/OTP。** Elixir 用 Erlang/OTP 编译，运行时也需要 PATH 上有 `erl`。vfox 不会为 Elixir 安装 Erlang/OTP。源码构建在 PATH 上没有 `erlc` 时，会使用 vfox 已安装的 Erlang/OTP 的 `erlc`。请先用 erlang 插件安装 Erlang/OTP，再与 Elixir 一起运行，例如 `vfox exec erlang@29.1.2 elixir@1.20.5 -- elixir --version`。单独运行 `vfox exec elixir@1.20.5 -- elixir --version` 会以 `exec: erl: not found` 失败。
- **预编译构建。** 在 Linux 上，**预编译构建**选项用 hex.pm 的预编译构建安装 Elixir，而不从源码编译。构建名称带有它所需的 Erlang/OTP 版本，如 `1.20.5-otp-29`，`vfox search elixir hex` 只列出这样的名称。不带 `-otp-N` 后缀的名称（如 `1.20.5`）不会列出；如果手动输入，安装会打印警告，并且这个构建可能无法用你的 Erlang/OTP 运行。选项不改变 `vfox search elixir`，它列出的是发行版。选项留空则从源码编译：源码构建约需一分钟，`VFOX_HOME` 的路径中不能有空格，也不能有引号、美元符号或 & 这样的 shell 字符；预编译构建不受此限制。
- **校验和。** 预编译构建会按 hex.pm 的 `builds.txt` 为它发布的 SHA-256 校验。索引中没有 SHA-256 的构建，会带警告安装，并且不做校验。
- **版本。** `latest` 是列表的第一行：Linux 上是 `1.20-latest`，检查时它运行为 1.20.5。使用预编译构建时，`latest` 会在下载前停止，请输入 `1.20.5-otp-29` 这样的构建名称。请完整写出版本，如 `1.20.5`。源码构建中，`1.16` 这样的部分版本号不是发行版，因为它的标签不存在。
- **搜索。** 无论选项如何，`vfox search elixir` 都列出发行版；`vfox search elixir hex` 列出预编译构建。插件文档说 vfox 对每次搜索的列表最多保留 12 小时。
- **本机已有的安装。** **链接本机已有…**运行的 `vfox link --detect elixir` 会找出机器上已有的 Elixir 安装，来自 asdf、mise、Homebrew、Scoop、系统目录与 PATH，并链接它们，而不再安装一份。需要 vfox 1.1.0 或更高版本。在 Linux 上检查过；在 macOS 与 Windows 上只运行了探测，那里没有其他 Elixir，所以没有找到可链接的安装。
- **文档。** **选项**页签链接到 vfox-elixir 的文档网站（英文与简体中文），以及它的 README。

### etcd、Deno、Groovy、Scala 与 Zig

插件 [vfox-etcd](https://github.com/version-fox/vfox-etcd)、[vfox-deno](https://github.com/version-fox/vfox-deno)、[vfox-groovy](https://github.com/version-fox/vfox-groovy)、[vfox-scala](https://github.com/version-fox/vfox-scala) 与 [vfox-zig](https://github.com/version-fox/vfox-zig) 在三个界面里也提供这些功能，但受限于它们当前的列表：

- **名称。** Deno、Groovy、Scala 与 Zig 的 `latest` 安装列表中的第一个版本（Zig 的 `latest` 是最新的稳定版），Zig 的 `nightly` 安装其 master 分支的开发版。Groovy 接受完整的版本名，如 `4.0.33`，不接受 `4` 这样的部分版本号；它的列表把每个预发布版排在对应的正式版之下。Scala 接受完整的版本名，如 `3.10.1`，不接受 `3` 或 `2.13` 这样的部分版本号。Deno 还接受 `2`、`2.1` 这样的版本线，安装该线上最新的发行版。Zig 接受完整的版本名，如 `0.17.1`，以及备注中的 Mach 名称，如 `mach-latest`，不接受 `0.17` 这样的部分版本号。etcd 接受完整的版本名，如 `3.7.3`，可以带 `v`，但不接受 `3.5` 这样的部分版本号；`latest` 安装列表的第一行，即最新的发行版。
- **归档镜像。** Groovy 的**归档镜像**选项提供 dlcdn.apache.org，它是 Apache 归档的另一个副本，archive.apache.org 较慢时可以使用。它只保留当前的发行版，所以较旧的版本不会出现在列表中。没有提供清华镜像：检查时它能列出版本，但其下载被拒绝。
- **阶段。** Groovy 的**阶段**筛选可以选出预发布版或孵化版。
- **下载。** Scala 2.10.4 及更早的版本从 scala-lang.org 下载；Scala 2.10.5 及之后的版本，以及全部 Scala 3，从 GitHub 下载。从 GitHub 下载时，若 Scala 发布了 `.sha256` 文件，就据此校验；没有时安装会说明未校验。列表中标为 LTS 的 Scala 3.9.0 以其版本号安装。
- **JDK。** Groovy 与 Scala 运行需要 JDK，插件都不安装。检查时，Scala 2.10.4 无法在所检查的 JDK 25 上运行。
- **校验和。** Deno 与 Groovy 在发行版提供校验文件时据此校验（Deno 为 `.sha256sum`，Groovy 为 `.sha256`），没有时会说明未校验。etcd 用其发行版的 `SHA256SUMS` 文件校验。没有该文件的 3.4.0 之前的发行版（如 0.3.0），会用插件固定的校验和检查，安装时会说明；3.4.0 及以后没有该文件的发行版会被拒绝。
- **Deno。** 列表从 0.36.0 开始，它是 Linux x86-64 上第一个有下载文件的发行版。插件在解压后为 Deno 设置可执行位，所以 0.36.0 可以运行。0.2.3 之前的插件安装的 0.36.0 没有可执行位：请重新安装它。
- **Zig。** 列表需要 ziglang.org：它无法访问时，整个列表都会失败。machengine.org 是可选的：无法访问时，列表只显示官方发行版，并给出警告。列表中没有的名称会被拒绝，什么也不会安装。vfox 1.1.0 的 `exec` 不接受 `latest`、`nightly` 或 Mach 名称，请用 `vfox list` 显示的版本名；`vfox use` 可以接受这些名称。ziglang.org 没有发布的 Mach 构建从 pkg.hexops.org 下载，仍然按索引中的校验和检查。
- **本机已有的安装。** **链接本机已有…**运行的 `vfox link --detect zig` 会找出机器上已有的 Zig 安装，来自 asdf、mise、zvm、Scoop、系统目录与 PATH，并链接它们，而不再安装一份。无法运行的 zig 不会被列出，vfox 管理的安装与 VFOX_HOME 下的任何内容也不会被列出。需要 vfox 1.1.0 或更高版本。在 Linux 与 Windows（x86-64 与 arm64）上检查过：Scoop 与 Program Files 中两个 zig 版本的副本被找到，vfox 自己的安装被排除。
- **etcd。** 失败构建由 `BUILD_WITH_FAILPOINT=yes` 开启，它会按所选版本从源码构建，并启用 failpoint。需要 PATH 上有 Git、Go 和 GNU Make，并且比安装发行版耗时更长。在 Linux 与 macOS 上检查过：3.4.32、3.5.12、3.6.0 与 3.7.4 在 x86-64 Linux 上能构建出带 failpoint 的版本；3.5.12 在 arm64 Linux 与两种 Mac 上也能。没有 gofail 目标的发行版（如 3.5.5）会在克隆之前被拒绝，安装时会指出该版本；哪些发行版有 gofail 目标，见插件文档的 failpoint 页面。请用 `GOFAIL_HTTP` 检查结果。只有值 `yes` 会开启该构建：`1` 与 `YES` 会被拒绝，`no` 或留空则安装官方构建。**选项**页签不为它提供开关。从 0.2.5 起，这些拒绝不再打印 Lua 栈追踪（[vfox-etcd #31](https://github.com/version-fox/vfox-etcd/issues/31)）。
- **Windows 上的 failpoint。** 在 Windows 上不构建 failpoint：安装会说明 `BUILD_WITH_FAILPOINT` 只支持 Linux 与 macOS，然后安装该版本的官方 Windows 构建；它按发行版的 SHA256SUMS 校验，并且不带 failpoint。
- **Windows。** 在 Windows 上，`vfox exec` 按裸名找不到 `deno`、`etcd` 或 `zig`（[vfox#787](https://github.com/version-fox/vfox/issues/787)）。带 `.exe` 的名称可以运行它们，例如 `vfox exec deno@2.9.8 -- deno.exe --version`。
- **Windows arm64。** vfox-etcd 没有 Windows arm64 构建：3.5.12、3.6.0 与 3.7.4 只发布 amd64 的 Windows zip。安装会停止，并给出一条消息，指明该平台没有构建并给出发行页面，不打印栈追踪（[vfox-etcd #28](https://github.com/version-fox/vfox-etcd/issues/28)）。Deno 与 Zig 会安装并运行它们的 arm64 构建（以 Deno 2.9.8 与 Zig 0.17.1 检查过），`.exe` 名称同上。Groovy 与 Scala 会安装，并在检查时安装的 Temurin JDK 21 上运行。
- **文档。** etcd 的**选项**页签链接到 vfox-etcd 的文档网站（英文与简体中文）、它的文档与 README。vfox-deno 与 vfox-groovy 的**选项**页签链接各自的文档（英文与简体中文）以及 README。

### Windows 上的 vfox exec

Git Bash（随 Git for Windows 安装）会在 vfox 收到参数之前，改写以 `/` 开头的参数。因此 `vfox exec erlang@28.5.0.9 -- cmd.exe /c echo hi` 会打印 cmd 的横幅：cmd 收到的是 `C:/`，而不是 `/c`。在 Git Bash 中请写成 `//c`（`cmd.exe //c echo hi`），或为该命令设置 `MSYS_NO_PATHCONV=1`。PowerShell 与 cmd 原样传递 `/c`，vfox 也原样传递参数。

## 插件仓库

在工具链里点**添加插件**打开。

- 搜索仓库，按官方/社区过滤。
- 每张卡片说明插件是否已装，可打开其主页。
- 从仓库、URL 或本地 `.zip`/`.lua` 文件添加插件。
- 已装插件在自己的页面更新与移除，工具链里可一键更新全部插件。

## 任务

安装（含安装并使用、重装、链接与探测链接、别名设置与删除、doctor 纳入）、卸载、切换、添加、移除、更新都会成为一条任务。有任务运行或排队时，
页面底部的任务条显示正在运行的任务、进度与**取消**；失败后任务条一直提示，直到你看过。**查看**或总览上的**全部任务**打开列表：运行中的在前，随后是按开始顺序编号的排队任务，然后是已结束的（最新在前）。每条任务显示
状态（排队、运行、成功、失败、已取消），运行中的安装有实时进度，输出日志附
带丢弃行数；失败任务的完整日志保留在磁盘并显示位置。失败或取消的任务可重试，已完成的可以清除。在别的页面时任务完成会有
消息提示。

## 设置

- **外观**：浅色、深色或跟随系统；**动画**（跟随系统；完整，即系统要求减少动态效果时也动；或减弱，占内存最少）；
  用桌面强调色或自选色板；语言（English 或简体中文）。
- **其他设备**：同一网络中的手机、网关和其他电脑是否可以通过 HTTPS 连接，没有窗口时是否为它们
  继续运行（轻量模式）。见[其他设备与轻量模式](remote.md)。
- **vfox**：用哪个可执行文件（自动探测，也可自选）与下载镜像等额外环境变量。
- **vfox 配置**：代理、仓库源、存储目录、旧版版本文件、缓存与超时、诊断（`diagnostics.onUse`）与 PATH 顺序（默认
  `path.mode` 为 `baseline`）——开关、菜单与文本框；清空文本框即恢复默认。`path.preserve` 与 `diagnostics.ignore` 是列表，
  `vfox config` 无法设置：请在 `config.yaml` 里编辑，或重置。别名（`vfox alias`）与链接版本（`vfox link`）从 vfox 读取。
- **关于**：版本、源码与依赖许可证。

## 找不到 vfox 时

找不到 vfox 可执行文件，或找到的不能用时，每个页面都提供安装 vfox、定位可执行文件、重试与打开安装指南。
设置页始终可用，可手动指向 vfox。早于 1.1.0 的 vfox 只读：页面显示它已有的内容、提供更新，不做任何改动。
其他[运行环境](#运行环境)会说明各自缺少什么，并提供在那里安装 vfox。

**安装 vfox**（或**更新 vfox**）先说明最新版本和安装位置，再动手：vfox-plus 下载官方压缩包，仅当其 SHA-256 与 GitHub
公布的一致才保留，把 `vfox` 放到 `~/.local/bin`（Windows 上为 `%LOCALAPPDATA%\Programs\vfox`），不需要管理员权限。
机器上已有的包管理器（`winget`、Scoop、Homebrew、apt、dnf、yum 或 AUR）的安装命令也会列出，可改在终端里运行。之后在
[终端](#总览)里为你的 Shell 激活 vfox。电脑上的 vfox+ 足够新时，网页界面与手机端应用也提供同样的功能。

![安装 vfox 的对话框，附包管理器的命令](https://iili.io/oC57Bat.png)
