# vfox+

> [English](../../en/dev/implementation-mygo.md)

vfox-plus 使用 [mygo](https://github.com/egoist/mygo)（Go 桌面应用框架）及其
**原生用户界面**（`ui` 包）构建：无 Web 视图、无 HTML、无 JavaScript。mygo 从
flexbox 布局的元素出发，用自研渲染器绘制窗口，经 GTK 3 打开，无需 C 编译器：
经 [purego](https://github.com/ebitengine/purego) 调用 GTK、GLib、Pango 与 Cairo，
故应用是仅链接 C 库、启动时加载 GTK 3 的约 24 MB 单 Go 可执行文件。mygo 没有
Material 3 Expressive 观感的部件；其元素与无样式部件之上全部为本项目 Go 手写：

| 目录 | 职责 |
| --- | --- |
| [`core/`](../../../mygo/core) | 模型、进程运行器、vfox 客户端及其输出解析、设置存储、带 ICU 消息的翻译目录、[插件配置档案](profiles.md)（`core/profile`：从 `shared/profile`、插件和用户的文件读取、合并并检查各插件的特有之处）、电脑之外的[运行环境](environments.md)（`core/env`）、总览图画的数据（`core/scene`）——无 UI |
| [`state/`](../../../mygo/state) | 可观察控制器、含各[运行环境](environments.md)模型的工作区、任务队列（每个运行环境一次一个改变状态的命令，流式输出、下载进度、取消、重试），以及据此布局总览的图画（`state/scene`） |
| [`ui/`](../../../mygo/ui) | 应用：窗口、带导航的 shell、页面与对话框 |
| [`ui/kit/`](../../../mygo/ui/kit) | 工具包：基于 mygo 元素与无样式部件的 Material 3 Expressive 组件 |
| [`ui/picture/`](../../../mygo/ui/picture) | 总览的[图画](design-system.md#图画)：安装的传送带与在用版本的地图，由桌面与手机端应用绘制 |
| [`ui/mcu/`](../../../mygo/ui/mcu) | 配色：Material 颜色工具的 Go 移植（HCT、CAM16、tonal spot） |
| [`ui/shapes/`](../../../mygo/ui/shapes) | 形状：`androidx.graphics.shapes` 圆角多边形及其形变的 Go 移植 |
| [`assets/`](../../../mygo/assets) | 二进制嵌入物：图标、翻译与许可证（构建时收集） |
| [`pair/`](../../../mygo/pair) | 给其他设备用的服务器：按设置通过 HTTPS 运行它的 `Host`、一次性配对链接及其二维码，以及配对后的设备得到的 API（SDK、仓库、带实时日志的任务、设置）。服务器不提供页面：界面（`/app`）由 Docker 网关提供给浏览器 |
| [`gateway/`](../../../mygo/gateway) 与 [`cmd/vfox-plus-gateway/`](../../../mygo/cmd/vfox-plus-gateway) | Docker 网关：把界面（`/app`，嵌入为单个页面）提供给与它配对的浏览器，并把它们的调用转发给它所配对的 vfox+ |
| [`web/`](../../../mygo/web) | 网页界面的源码（TypeScript、Vite）：构建写出 `gateway/webapp.html`，即网关嵌入的那个单页 |
| [`phone/`](../../../mygo/phone) | 手机端应用，mygo 的安卓原生应用，有自己的包（见[手机端打包](packaging-android.md)） |
| [`main.go`](../../../mygo/main.go) | 组装模型、给其他设备用的服务器与窗口。应用不接受任何参数 |
| [`automation_e2e.go`](../../../mygo/automation_e2e.go) | 仅在构建标签 `e2e` 下链接 mygo 的自动化插件：端到端测试、内存测量与截图经它驱动应用 |

分层见[架构](architecture.md)：`core` 不知道其它层，`state` 只知道
`core`，`ui` 在上。`core`、`state`、`ui/mcu` 与 `ui/shapes` 是无 UI 工具包的纯 Go，
解析器跑 [`fixtures`](fixtures.md) 通过。

## 依赖

- Go（锁定在 [`versions.env`](../../../mygo/versions.env)）；mygo 需要 Go 1.27。

- 运行时 GTK 3、fontconfig 与字体，以及 vfox 1.1.0 或更高：

  ```sh
  sudo apt install libgtk-3-0t64 fontconfig fonts-ubuntu fonts-noto-cjk
  ```

- C 编译器仅单元测试竞态检测需要（`go test -race` 需 cgo）；应用构建不用。

怎样在 Ubuntu 26.04（也包括 WSL2）上装齐这些，以及怎样在开发容器里拥有它们，见[开发环境](environment.md)。

## 日常命令

`vfxtool` 是构建、测试、打包应用的单一 Go 工具
（`../shared/tooling/cmd/vfxtool`）。构建一次放 `PATH`，或每条命令前加
`go -C ../shared/tooling run ./cmd/vfxtool`：

```sh
go -C ../shared/tooling build -o ~/.local/bin/vfxtool ./cmd/vfxtool
```

| 任务 | 命令 |
| --- | --- |
| 收集二进制嵌入的图标、翻译与许可证 | `vfxtool prepare`（`MYGO_SKIP_LICENSES=1` 跳过需 `go mod download` 的 Go 模块许可证） |
| 构建（`build/vfox-plus`） | `vfxtool build build/vfox-plus` |
| 交叉编译 Windows | `vfxtool build --goos windows --goarch amd64\|arm64 build/vfox-plus.exe` |
| 运行 | `vfxtool build build/vfox-plus && build/vfox-plus` |
| 格式检查（CI 有差异即失败） | `golangci-lint fmt --diff` |
| Lint（CI 有发现即失败） | `golangci-lint run` 与 `golangci-lint run --build-tags e2e` |
| 单元测试 | `CGO_ENABLED=1 go test -race -coverprofile=coverage.out ./...` |
| 屏幕普查（单元测试在 `-race` 下跳过它） | `go test ./ui -run TestTheScreensAreWithinTheBudgets` |
| 覆盖率门禁 | `vfxtool coverage coverage.out 85` |
| `.deb`、`.tar.gz`、`.msix`、`.msixbundle` | 见[打包](#打包) |

`vfxtool prepare` 从 [`shared/icons.json`](../../../shared/icons.json) 锁定的 npm 包里切出其中图标的 SVG
（描边与填充各一，见[用户界面如何工作](#用户界面如何工作)），复制 [`shared/i18n`](../../../shared/i18n) 的翻译目录，
并写许可证，全部放进 `mygo/assets`。它要联网两处，其中一处只有第一次需要：下载那个包（1.3 MB，按 SHA-512 校验，
存在用户缓存目录的 `vfox-plus/icons`，或 `VFOX_PLUS_ICONS` 指的目录——可事先放进去；`VFOX_PLUS_NPM_REGISTRY`
指定注册表镜像），以及 Go 模块许可证需要的 `go mod download`。`vfxtool prepare --fetch` 只下载那个包。
结果不提交；[`assets/assets.go`](../../../mygo/assets/assets.go) 的 `//go:embed` 缺失即构建失败。

发布二进制用 `CGO_ENABLED=0`、位置无关（`-buildmode=pie`，Windows 除外）、strip、
关 mygo 原生界面 inspector，约 17 到 24 MB，随系统而定。

## 沙箱

`vfxtool sandbox` 在一次性 Docker 容器跑 CI 检查、端到端测试与打包。只需 Docker，
不改变本机：镜像带 Go、golangci-lint、GTK 3、Xvfb 与 vfox（扩展共享基础镜像，见
[`shared/sandbox`](sandbox.md)），只读看仓库，在缓存卷保留
Go 模块与构建缓存。

| 命令 | 作用 |
| --- | --- |
| `vfxtool sandbox check` | 格式化、golangci-lint（含端到端标签）、`go vet`、带竞态检测的单元测试与覆盖率门禁 |
| `vfxtool sandbox e2e` | 端到端场景，夹具与真实 vfox 各一 |
| `vfxtool sandbox package` | 发布构建与冒烟测试，`.deb` 与 `.tar.gz`（另有 arm64 的 `.deb`，由 lintian 检查），未签名的 `.msix`/`.msixbundle`（由 `validate-msix` 检查），再装入干净 Ubuntu 26.04 容器 |
| `vfxtool sandbox measure` | Home 页与列出 Node.js 版本时的内存 |
| `vfxtool sandbox screenshots` | 各页截图，Java、Flutter 与 Node.js 选项的截图，以及其他设备设置（允许它们的提问、配对手机的二维码）的截图 |
| `vfxtool sandbox census <组>` | 普查的一组屏幕，用容器自己的字体：`census`、`widest`、`sweep-wide` 或 `sweep-rest`。CI 每组跑在一个任务里 |
| `vfxtool sandbox all` | `check`、普查的四组、`e2e` 与 `package` |
| `vfxtool sandbox shell` | 沙箱内交互 shell |
| `vfxtool sandbox clean` | 删除镜像、缓存卷与结果 |

结果写入 `dist/sandbox/mygo/<命令>/`。默认服务器慢时设 `SANDBOX_GOPROXY`
（如 `https://goproxy.cn`）、`SANDBOX_UBUNTU_MIRROR`（Ubuntu 归档）与
`SANDBOX_NPM_REGISTRY`（如 `https://registry.npmmirror.com`，图标的 npm 包）。

## 测试

- **单元测试**覆盖 `core`、`state`、配色与形状。门禁：`core` 与 `state` 合计语句
  85%，`ui` 75%，其组件与页面测试把 `ui` 带到约 90%。
  解析器跑 [`shared/fixtures`](fixtures.md) **全部**用例。
- **组件与页面测试**无窗口跑 mygo 视图，用其 `ui.Tester` 在内存布局绘制、点击、输入、
  推进自有时钟（[`ui/kit`](../../../mygo/ui/kit/behaviour_test.go)）。
  [`ui/app_test.go`](../../../mygo/ui/app_test.go) 对捕获的 vfox 输出跑完整应用，每流一测：Home、
  导航、SDK 列表与详情、安装、使用、卸载、仓库、任务、设置、窄布局、vfox 缺失。设
  `VFOX_PLUS_SNAPSHOTS=<目录>` 让测试写页面 PNG。
- **普查**（[`ui/census_test.go`](../../../mygo/ui/census_test.go)）在五种窗口里画每个屏幕，从 1280 dp 宽到应用能打开的
  最窄 360 dp，任何一个超出[设计系统的预算](design-system.md#预算)就失败（[怎么做](contributing.md#审查界面)）。
- **Golden 测试**比较 Go 配色形状与移植来源 JavaScript 库。[`ui/mcu/testdata`](../../../mygo/ui/mcu/testdata)
  存 82 种子色双主题配色，bit 一致；[`ui/shapes/testdata`](../../../mygo/ui/shapes/testdata) 存形状轮廓，
  尺寸 2% 内一致。各 `testdata` 说明重生成方法：配色需 Node.js 跑 JS 参考实现，形状
  `go run generate.go` 即可，无需 Node.js。
- **端到端场景**从外部驱动构建好的应用，像辅助技术那样。`vfxtool build --e2e` 以标签 `e2e`
  构建，链接 mygo 的[自动化插件](https://github.com/egoist/mygo/blob/v0.11.1/docs/plugins/automation.md)
  （[`automation_e2e.go`](../../../mygo/automation_e2e.go)）：`MYGO_AUTOMATION` 指定 Unix 套接字时，
  应用在其上监听，应答这些请求：列出窗口元素（给屏幕阅读器的那些，带组件设的 key）、按下元素、
  填写输入框、发送按键、截取窗口。场景在 [`shared/tooling`](../../../shared/tooling)
  （`internal/e2erun`）；应用里没有场景代码，只有离线测试插件的配置档案与窄布局的窗口尺寸
  （`VFOX_PLUS_E2E_WINDOW`，形如 `宽x高`）：

  ```sh
  vfxtool build --e2e build/vfox-plus-e2e
  xvfb-run -a -s "-screen 0 1280x800x24" dbus-run-session -- vfxtool e2e-run fake build/vfox-plus-e2e
  VFOX_PLUS_E2E_VFOX=/path/to/vfox xvfb-run -a -s "-screen 0 1280x800x24" dbus-run-session -- \
    vfxtool e2e-run real build/vfox-plus-e2e
  xvfb-run -a -s "-screen 0 1280x800x24" dbus-run-session -- vfxtool e2e-run python build/vfox-plus-e2e
  xvfb-run -a -s "-screen 0 1280x800x24" dbus-run-session -- vfxtool e2e-run plugins build/vfox-plus-e2e
  xvfb-run -a -s "-screen 0 1280x800x24" dbus-run-session -- vfxtool e2e-run tray build/vfox-plus-e2e
  ```

  `fake` 对夹具假 vfox，`python` 对同一个假 vfox，但机器上装着 Python，`real` 对带离线测试插件及其服务器的真实 vfox。`tray` 是托盘图标：在 Linux 上对着一个
  替身托盘宿主，它需要 `dbus-run-session` 给的会话总线（见[托盘](architecture.md#托盘)），
  在 Windows 上对着本机的任务栏。在 Linux 上 `tray` 还让宿主重启一次，`tray-late` 让宿主在窗口关闭之后才出现，图标两次都跟着宿主走。`tray-gnome` 是同一个图标对着一个没有屏幕的真实 GNOME Shell，它在
  `shared/sandbox/gnome.Dockerfile` 的容器里（需要 Docker；构建产物以挂载方式放进去）：

  ```sh
  docker build --tag vfox-plus-gnome --file shared/sandbox/gnome.Dockerfile shared/sandbox
  docker run --rm --init --volume "$PWD:/repo:ro" --workdir /repo \
    --volume "$(command -v vfxtool):/usr/local/bin/vfxtool:ro" \
    --volume "$PWD/build/vfox-plus-e2e:/usr/local/bin/vfox-plus-e2e:ro" vfox-plus-gnome \
    vfxtool gnome-session vfxtool e2e-run tray-gnome /usr/local/bin/vfox-plus-e2e
  ```

  Docker 镜像的网关（[网关](architecture.md#网关)）由 `vfxtool gateway-check` 对着应用检查。它启动允许了其他设备的端到端构建，把镜像作为带独立卷的容器运行（或用 `--binary` 运行程序，它监听本机 8080 端口），并做
  人在浏览器前做的事：用网关日志里的链接配对浏览器，粘贴应用的链接，核对指纹，再通过网关使用应用（它的页面、
  API、事件、一个任务）。它在界面打开时用 `docker stop` 停掉容器，再启动，看它是否仍然配对，最后退出应用，
  看网关此时怎么说。`gateway` 任务运行它：

  ```sh
  docker build -f mygo/Dockerfile -t vfox-plus-gateway mygo
  xvfb-run -a -s "-screen 0 1280x800x24" dbus-run-session -- \
    vfxtool gateway-check --image vfox-plus-gateway build/vfox-plus-e2e
  ```

  Dockerfile 的构建参数默认值就是 `mygo/versions.env` 里的 Go 版本与校验和，两者不一致时任务失败。Ubuntu 软件源或
  Go 代理较慢的地方，可以用构建参数 `UBUNTU_MIRROR` 和 `GOPROXY` 指定别处。

  `vfxtool gateway-shots` 照同样的路线走一遍，只是用无头 Chrome 代替人，并把每一步看到的画面留下来：用户指南里
  网关各页的截图（怎么运行见[截图](contributing.md#截图)）。

  端到端构建还会照 `VFOX_PLUS_E2E_CONTROL` 指定的文件里工具写下的话去做（`close`、`show`、`quit`：用户用关闭按钮和
  图标菜单所做的事），并在 `SIGUSR1` 时关闭窗口。Windows 上的场景由 `run-windows` 任务运行，用 `build` 任务交叉
  编译出的端到端构建。`vfxtool e2e-run` 准备
  全新空家目录，启动应用，等它的窗口出现，跑场景，再结束应用。等待超时即场景失败，并先打印窗口
  当时显示的元素。场景走真实组件、状态、进程 spawn、流式、带 `SIGTERM`（Windows 上 kill）的取消、
  设置文件与 vfox 本体。`vfxtool measure` 与 `vfxtool screenshots` 以同样方式启动应用
  （见[如何测量](memory.md#如何测量)与[截图](contributing.md#截图)）。该构建保留原生用户界面的
  inspector，插件需要它而发布构建不带，所以大约大 0.4 MB。

## 用户界面如何工作

mygo 每帧有变化即调用一次 state 的 view 函数，视图重建窗口元素：容器
（`ui.Row`、`ui.Column`、`ui.Scroll`、`ui.List`）、文本、无观感但处理指针键盘焦点
的部件（`ui.ButtonBase`、`ui.SwitchBase`、`ui.TextInputBase`、`ui.PopoverBase`、
`ui.DialogBase`、`ui.TooltipBase`、`ui.ToastViewportBase`）。帧间保持靠 mygo 在元素
身份（兄弟中位置或 key）下存续。[`ui/kit`](../../../mygo/ui/kit) 在其上实现 Material 3 Expressive
观感，页面由其组件搭建。

- **组件**是 `kit.Ctx`（mygo 上下文与窗口环境）的函数，就地构建元素并返回最外层，
  调用者用元素方法排布（`Grow`、`Margin`、`Width` 等）：`kit.Button(k, kit.ButtonSpec{…})`。
  动作回调在帧构建后由 mygo 执行。
- **动效**是每动画值一阻尼弹簧，Material 3 Expressive 动效方案的 spatial 与 effects
  弹簧（[`motion.go`](../../../mygo/ui/kit/motion.go)），交 mygo `AnimateTo`：精确解，中途变目标保持
  速度，只在动时绘制，静止窗口空闲。动不动由动画设置决定：跟随桌面（默认）、总是动、从不动
  （见[设计系统](design-system.md#动效)）。任何设置下视图都不做元素转场（转场的子元素画在图层里，占内存，
  见[内存](memory.md#动效与内存)）：页面即时切换。加载与波浪进度在 painter 中绘制、不重建视图，
  什么都不动时静止（`Theme.Still`）。
- **浮层**——菜单、tooltip、对话框、snack bar——是 mygo popover、tooltip、dialog 与
  toast，管焦点、Escape 与外部按压；kit 定样式。
- **列表**虚拟：只构建可见行，记行高，千像素跳跃与单步同价。Node.js 版本列表 877 项。
- **registry**（[`registry.go`](../../../mygo/ui/kit/registry.go)）是某次构建组件注册节点的扁平表：
  角色、名称、状态、所在列表项或对话框、点击或输入作用。组件与页面测试用它找操作部件；
  不是无障碍树（mygo 给屏幕阅读器另有一套，端到端场景读的是那一套，见[局限](#局限)）。
- **颜色**运行时从种子色或桌面强调色按 Material 颜色工具（[`ui/mcu`](../../../mygo/ui/mcu)，
  tonal spot 2021）生成。mygo 自有部件（文本框、滚动条、tooltip）经其主题跟随。
- **形状**——头像、swatch、加载指示器——是 Material 3 Expressive 多边形与形变，
  按路径绘制（[`ui/shapes`](../../../mygo/ui/shapes)）。
- **文本**由 Pango 用桌面 sans-serif 排版绘制：Ubuntu 上 Ubuntu Sans，中文字体按系统
  选（Noto Sans CJK），字重按 type scale，桌面文本缩放生效。
- **图标**是 `vfxtool prepare` 从一个 npm 包切出的 Material Symbols Rounded SVG，由 mygo 的
  `ui.Icon` 以文本颜色绘制，每个符号一个描边、一个填充；导航与按钮的填充动画是两者的交叉淡入淡出
  （[`ui/kit/icon.go`](../../../mygo/ui/kit/icon.go)）。SVG 在首次绘制该图标时才解析。

## 打包

发布二进制自包含一切。

Linux 上，共享工具 `vfxtool build-deb` 为 amd64 与 arm64（`--goarch`，拒绝另一种架构的程序）打包为 `vfox-plus_<版本>_amd64.deb` 与 `vfox-plus_<版本>_arm64.deb`，各带一个 `.tar.gz`，含
[`shared/packaging/linux`](../../../shared/packaging/linux) 的桌面入口、AppStream 元数据与图标；
版本取 [`VERSION`](../../../mygo/VERSION)，有测试保证与应用显示一致。应用窗口名
`dev.vfox.VfoxPlus`（Wayland 应用 ID 与 X11 窗口类取自程序名，应用在 mygo 启动 GTK 前
用 `g_set_prgname` 设置），与桌面入口对应。Go 模块、Go 标准库、移植代码与图标
许可证装为 `/usr/share/doc/vfox-plus/THIRD-PARTY-LICENSES` 并在应用内展示
（[`NOTICE.txt`](../../../mygo/NOTICE.txt) 存移植声明；其余 `vfxtool golicenses` 收集，
  不兼容 Apache License 2.0 即失败）。

包依赖 GTK 3（含 mygo 加载的 GLib、Pango、Cairo 等）、fontconfig 与字体
（`fonts-ubuntu` 或 `fonts-noto-core`），推荐中文 `fonts-noto-cjk`、桌面门户、打开链接
的 `xdg-utils`。列表即 `vfxtool runtask` 的 `Depends`
（`shared/tooling/internal/runtask`），CI 装入干净 Ubuntu 容器证明完备。

Windows 11 上，`vfxtool build-msix` 把交叉编译的可执行文件
（`vfxtool build --goos windows --goarch amd64|arm64`）打包为
`vfox-plus_<版本>_<架构>.msix` 与
`vfox-plus_<版本>.msixbundle`，含
[`shared/packaging/windows`](../../../shared/packaging/windows) 的清单、徽标与 bundle 布局。
发布时它以证书的发布者构建包，并用 Artifact Signing 签名（`vfxtool rebundle` 用签好名的包重新生成 bundle，
`vfxtool install-check --trusted` 安装它）；用户用 `Add-AppxPackage` 安装已签名的 bundle，见
[Windows 打包](packaging-windows.md#发布的签名)。
CI 在 Linux 交叉编译打包（未签名），用 `vfxtool validate-msix` 校验，并在 Windows Server 2025（x64）与 ARM 版 Windows 11（arm64）上校验并安装/卸载 bundle。

## 内存

`vfxtool sandbox measure` 测量：Docker 内 Ubuntu 26.04，Xvfb，1280×800 窗口，单进程，
端到端构建（发布构建加 inspector 与测量借以驱动应用的自动化插件，多占至多 1 MB PSS）。

| 状态 | RSS | PSS |
| --- | ---: | ---: |
| Home 页 | 77 MB | 65 MB |
| 列出 Node.js 版本 | 76 MB | 62 MB |

mygo 用处理器绘制，应用阻止 GTK 加载 OpenGL：GDK 打开 OpenGL 连接即映射 Mesa，软件驱动
再加其编译器 LLVM，比应用本身还大（同构建 GDK 打开时 Home 页 PSS 约 78 MB，关闭约
43 MB，其它相同）。这种体量界面 CPU 绘制每帧零点几毫秒，不需要 GPU，内存不依赖本机
驱动。剩下主要是带区域数据的可执行文件、Go 堆、GTK 及其 C 库。Home 页在它地图的水还在流动时读数；版本列表有 877 个版本，
只构建可见行，读数反而少 3 MB（[内存](memory.md#结果)）。

## 局限

- **OpenGL 故意关闭。**mygo 有 GPU 即走 OpenGL 绘制，加载 Mesa，软件驱动再加其编译器
  LLVM：GDK 打开 OpenGL 连接即映射约 35 MB PSS。vfox+ 页面 CPU 绘制零点几毫秒，故应用
  在启动 GTK 前设 `MYGO_GPU=0` 与 `GDK_GL=disable`，走 CPU，除非用户设 `MYGO_GPU`
  （`MYGO_GPU=1` 走 OpenGL）。缩放的窗口是 CPU 最贵的帧；今日机器一帧
  内画完。
- **标题栏是桌面的。**GTK 画标题栏（GNOME Wayland 客户端侧、X11 窗口管理器），随桌面风格；
  mygo 可把标题栏交给应用，本实现暂未用。
- **缩放**走 GTK 3：整数倍，来自 `GDK_SCALE` 或桌面，加桌面文本缩放。
- **mygo 年轻**（写作时 v0.11.1，API 尚变）：版本锁 [`go.mod`](../../../mygo/go.mod)，页面跟现行版本。
- **无障碍**走 mygo ATK 对象，GTK 桥到 AT-SPI，Orca 读窗口。端到端场景经自动化插件读的是同一批
  元素，所以组件给它们命名（图标按钮 tooltip 即其名；任务行说出它的状态）。mygo 读屏支持未在此用
  Orca 试过。
- **输入法**走 GTK 3（IBus、Fcitx、Wayland text input）。
- **Linux x86-64 跑全、测全、打包。**mygo 另有 Windows 与 macOS 后端，应用可为它们及
  Linux arm64 编译（`vfxtool build --goos windows --goarch amd64` 等）。Windows 在 CI 的 `run-windows`
  任务里跑 `fake`、`python`、`plugins` 与 `tray` 场景。Windows 11 打包为
  未签名 `.msixbundle`（x64 与 arm64），CI 校验，发布时签名；CI 的包用 `Add-AppxPackage -AllowUnsigned` 安装
  屏幕的普查在 CI 里也在 Windows（Server 2025 与 2022，以及 ARM 版 11）和 macOS（26 与 15，以及 Intel 上的 15）上取（`census` 任务）：
  一个平台的文字引擎和字体会把布局怎么样，要由那个平台的机器来说。`core` 已跨平台：进程终止（Unix `SIGTERM`、Windows kill）、`PATH` 分隔
  （`:` 与 `;`）、vfox 查找（`vfox` 与 `vfox.exe` 及 Windows 回退目录）、设置位置
  （`~/.config` 与 `%APPDATA%`）。
- **手机端应用是 `mygo/phone`，不在此。**它的屏幕是 mygo 自己的，由 `ui/kit` 搭成，不是安卓 View，也不是 WebView。
  mygo 用 `mygo build -platform android` 为应用写出安卓工程，所以 APK 由本代码构建，见[手机端打包](packaging-android.md)。
  手机经[远端协议](remote-protocol.md#手机端应用)驱动 PC 上的 vfox-plus 实例，它的屏幕遵循[设计系统](design-system.md#手机端应用)
  （见[远端前端](architecture.md#远端前端)）。
