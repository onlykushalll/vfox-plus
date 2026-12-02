# 开发环境

> [English](../../en/dev/environment.md)

如何配置一台参与 vfox-plus 开发的机器：Ubuntu 26.04 LTS，单独使用或在 Windows 11 的
WSL2 中，或者用装齐了这一切的开发容器。要装什么取决于你做什么：

| 你想 | 你需要 |
| --- | --- |
| 在编辑器里一次拥有全部工具，且不改动你的机器 | Docker，以及能打开开发容器的编辑器（见[开发容器](#开发容器)） |
| 跑全部检查、端到端测试与打包，且不改动你的机器 | Docker，以及构建 `vfxtool` 用的 Go（见[沙箱](#沙箱)） |
| 快速编辑并测试 Go 代码 | Go、几个软件包与 golangci-lint（见[Go 与本机工具](#go-与本机工具)） |
| 构建手机端应用 | JDK 17、Android SDK 与 NDK（见 [Android](#android)） |
| 在模拟器上运行手机端应用 | KVM、一台 adb 设备，或 CI（见[模拟器与 KVM](#模拟器与-kvm)） |

固定的版本在 [`mygo/versions.env`](../../../mygo/versions.env) 与
[`mygo/phone/versions.env`](../../../mygo/phone/versions.env)。下面的命令直接读取它们，
所以某个版本改了，本页不会过时；开发容器的镜像在构建时也读取它们。

## 沙箱

`vfxtool sandbox` 在用后即弃的 Docker 容器里运行 CI 的检查、端到端测试与打包
（见[共享沙箱](sandbox.md)），所以只需装 Docker，机器上也什么都不会变：不动工具链，
不动家目录，不动已安装的 vfox。Docker Engine 可用，rootful 或 rootless 皆可
（`vfxtool sandbox` 会区分）。在 WSL2 中，把 Engine 装在发行版里；它需要 systemd
（见 [WSL2](#wsl2)）。

`vfxtool` 是 Go 程序：先用下一节的 Go 构建一次，之后一切都经它运行。第一次运行要构建
镜像，需要一些时间。

```sh
go -C shared/tooling build -o ~/.local/bin/vfxtool ./cmd/vfxtool
vfxtool sandbox all
```

网络慢时，设置 `SANDBOX_UBUNTU_MIRROR`、`SANDBOX_GOPROXY` 与 `SANDBOX_NPM_REGISTRY`（见
[mygo 指南](implementation-mygo.md#沙箱)）。

## 开发容器

[`.devcontainer`](../../../.devcontainer) 描述了一个容器，下面各节要装的东西它都有，所以你什么都不用装：
Ubuntu 26.04，固定版本的 Go、golangci-lint 与 vfox，CI 安装的软件包，一块虚拟显示，JDK、带 NDK 的 Android SDK、
mygo CLI，以及 Docker。VS Code（装有 Dev Containers 扩展）、GitHub Codespaces 与
[开发容器 CLI](https://github.com/devcontainers/cli) 都能打开它。镜像面向 x86-64，与它所装的压缩包一致；
在别的处理器上，Docker 以模拟方式运行它。

在 VS Code 里打开仓库，运行 *Dev Containers: Reopen in Container*（在容器中重新打开）。在终端里，Docker 运行时：

```sh
npm install --global @devcontainers/cli
devcontainer up --workspace-folder .
devcontainer exec --workspace-folder . bash
```

首次启动要构建镜像，需要几分钟，下载约 1 GB，占用 3.6 GB 磁盘，然后运行
[`devcontainer.json`](../../../.devcontainer/devcontainer.json) 的 `postCreateCommand`：把 `vfxtool`
构建到 `/home/vscode/go/bin`（用户的 `~/go/bin`，在 `PATH` 上），下载 Go 模块，并准备应用内嵌的资源（不含 Go 模块的许可证，那只有打包才需要；不带 `MYGO_SKIP_LICENSES` 的 `vfxtool prepare` 会收集它们），并写出手机端应用的图标（`vfxtool appicon mygo/phone/resources`）。
之后，[mygo 指南](implementation-mygo.md#日常命令)与[参与贡献](contributing.md#工作流)里的命令照写的样子就能运行：

```sh
cd mygo
golangci-lint run && CGO_ENABLED=1 go test -race ./...
vfxtool build --e2e build/vfox-plus-e2e
xvfb-run -a -s "-screen 0 1280x800x24" dbus-run-session -- vfxtool e2e-run real build/vfox-plus-e2e
```

`VFOX_PLUS_E2E_VFOX` 指向镜像装的 vfox，版本就是 `mygo/versions.env` 固定的，所以对真实 vfox 的场景不用加前缀，
也没有你的 `~/.vfox` 可碰。`ANDROID_HOME` 已设好，`cd mygo/phone && mygo build -platform android`
即可构建手机端应用（见 [Android](#android)）。

容器带 init 进程运行（`init`），用来回收测试留下的进程；并带 1 GB 共享内存（`--shm-size`），因为软件渲染和
内嵌的测试服务器需要的，比 Docker 默认给容器的 64 MB 多。沙箱的容器也是这样运行的。

### 重建

Dockerfile 在构建镜像时读取 `mygo/versions.env` 与 `mygo/phone/versions.env`，CI 与沙箱也这样做，所以那里改了
某个版本（比如一次 `git pull`），重建容器时它就会进入容器：*Dev Containers: Rebuild Container*（重建容器），或
`devcontainer up --workspace-folder . --remove-existing-container`。工具在 `/usr/local` 与 `/opt`，供用户使用而不是修改。
用户下载的东西放在 `/home/vscode` 下，两个 Docker 卷让它们在容器重建后得以保留：`vfox-plus-devcontainer-go`
（Go 的模块与构建缓存）与 `vfox-plus-devcontainer-gradle`（Gradle 与手机端应用的库）。`docker volume rm` 可删除它们。

### 网络慢时

沙箱的那些变量在这里同样有效。在启动编辑器或 CLI 的环境里设置 `SANDBOX_UBUNTU_MIRROR`（构建镜像时用）、
`SANDBOX_GOPROXY` 与 `SANDBOX_NPM_REGISTRY`（它们以 `GOPROXY` 与 `VFOX_PLUS_NPM_REGISTRY` 进入容器）。
Go、golangci-lint、vfox 与 Android 命令行工具分别来自 go.dev、GitHub 与 dl.google.com，mygo CLI 来自 Go 模块代理
（`SANDBOX_GOPROXY` 只在容器运行时到达它，构建镜像时不到），各个 feature 来自 ghcr.io，
它们都没有可指定的镜像（连不上 ghcr.io 时怎么办，见[容器里的 Docker](#容器里的-docker)）。
你的 `~/.gradle` 不是容器的：mygo 为安卓工程运行的 Gradle 在容器里的用户目录是 `/home/vscode/.gradle`（`$GRADLE_USER_HOME`），它的下载镜像要放在那里，而不是仓库里（见[构建](packaging-android.md#构建)）。

### Rootless Docker

Rootless Docker 把容器的 root 映射为你，把其余用户都映射为从属用户，而从属用户不能写你的文件：在以 `vscode`
运行的容器里，仓库是只读的。在启动编辑器或 CLI 的环境里设置 `VFOX_PLUS_DEVCONTAINER_USER=root`（写在
`~/.profile` 里，先于 `code .` 或 `devcontainer up`），容器就以 root 运行，也就是容器外的你：它写的文件归你。
用 Docker Desktop、以 root 运行的 Docker Engine 或 Codespaces 时不要动它。此时用户是 `vscode`，有 `sudo` 且无需密码，
在 Linux 上它会取得你的 uid（`updateRemoteUserUID`）。

### 容器里的 Docker

Docker Engine 在容器里运行，有自己的镜像，靠
[`docker-in-docker`](https://github.com/devcontainers/features/tree/main/src/docker-in-docker)
feature，它让容器成为特权容器。`vfxtool sandbox`，以及[参与贡献](contributing.md#markdown)里的许可证头检查与
Markdown 检查，在里面照写的样子就能工作（CI 就在里面跑这两项检查）。场景 `tray-gnome` 与网关镜像也要用 Docker，
还没有在容器里试过。容器本身已经是带有沙箱工具的用后即弃环境，
所以只有沙箱固定下来的那些才需要在里面再用沙箱：装进干净 Ubuntu 的安装测试（`package`）、内存（`measure`）与桌面应用的截图
（`screenshots`）。不允许特权容器、或连不上 ghcr.io（feature 的来源）的地方，从 `devcontainer.json` 的 `features`
里删掉 `docker-in-docker` 一项；其余一切都不需要它。`node` 一项也来自 ghcr.io：连不上时把它一并删掉，
自己装 Node.js 22.12 或更高版本，`mygo/web` 要用。

### 限制

- 没有模拟器，也没有 KVM（见[模拟器与 KVM](#模拟器与-kvm)）：用 CI 的 `emulator` 任务，或像[没有 KVM 时](#没有-kvm-时)那样用一台 adb 设备。
- 没有显示。应用的窗口需要显示：测试在 `xvfb` 里运行；端到端构建为工具提供自己的回环链接，测试不需要浏览器。
- 没有 Chrome，`vfxtool webheap` 驱动的那个（见 [Go 与本机工具](#go-与本机工具)）。自己装一个，用 `--chrome` 指定。
- git worktree 是这样一个文件夹：它的 `.git` 是个文件，指向它所属的克隆，而那在容器挂载的文件夹之外，所以 git
  在容器里用不了（Go 仍能构建）。请打开那个克隆。

## Go 与本机工具

Go 用它的发布压缩包，并对照 `mygo/versions.env` 固定的校验和（`go.mod` 要求 1.27.4
或更高）。在仓库根目录运行：

```sh
. ./mygo/versions.env
curl -fsSL -o /tmp/go.tar.gz "https://go.dev/dl/go$GO_VERSION.linux-amd64.tar.gz"
echo "$GO_SHA256  /tmp/go.tar.gz" | sha256sum --check --strict -
sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf /tmp/go.tar.gz
echo 'export PATH="$HOME/.local/bin:/usr/local/go/bin:$PATH"' >> ~/.profile
```

golangci-lint 用固定的版本，安装方式与沙箱相同：

```sh
. ./mygo/versions.env
archive="golangci-lint-$GOLANGCI_LINT_VERSION-linux-amd64"
curl -fsSL -o "/tmp/$archive.tar.gz" \
  "https://github.com/golangci/golangci-lint/releases/download/v$GOLANGCI_LINT_VERSION/$archive.tar.gz"
echo "$GOLANGCI_LINT_SHA256  /tmp/$archive.tar.gz" | sha256sum --check --strict -
tar -xzf "/tmp/$archive.tar.gz" -C /tmp
install -D -m 755 "/tmp/$archive/golangci-lint" ~/.local/bin/golangci-lint
```

Ubuntu 软件包与 CI 安装的相同（[`mygo.yml`](../../../.github/workflows/mygo.yml) 中的
`LINUX_PACKAGES`）：

```sh
sudo apt install build-essential libgtk-3-0t64 fontconfig fonts-ubuntu fonts-noto-cjk \
  xvfb xauth dbus-x11
```

`build-essential` 只为单元测试的竞态检测器，它需要 C 编译器；应用本身构建时不需要。
GTK 3 与字体是应用启动时要加载的。`xvfb`、`xauth` 与 `dbus-x11` 给端到端测试一块虚拟显示。
要像 CI 那样检查 `.deb`，再装 `lintian desktop-file-utils`。应用没有窗口时代表它的托盘图标不需要库：端到端场景 `tray` 要在
`dbus-run-session` 给的会话总线里运行，因为它用一个替身托盘宿主（见[托盘](architecture.md#托盘)）。要在自己的桌面上
看到这个图标，桌面需要是 GNOME（带它的 AppIndicator 扩展）或 Windows。场景 `tray-gnome` 在
`shared/sandbox/gnome.Dockerfile` 的容器里运行，所以需要 Docker。构建、测试与打包的命令见
[mygo 指南](implementation-mygo.md#日常命令)。

`vfxtool webheap` 给 Web 界面截图（拍一个页面，或 Java 发行版之类的场景），附带看一眼它的 JavaScript 堆做本地诊断，
`vfxtool gateway-shots` 拍网关各页的截图，它们都驱动一个讲 DevTools Protocol 的 Chrome：用
`--chrome` 指定，或让工具去找 `google-chrome`、`chromium` 之类（见[截图](contributing.md#截图)，
那里还说明了哪种 Chrome 能给出你要的尺寸）。对真实 vfox 的端到端场景在沙箱里运行，沙箱自带固定版本的
vfox，所以不会碰你的 `~/.vfox`。

## Node 与 Web 界面

Web 界面是 TypeScript 加 Vite，源码在 `mygo/web`（Node 22.12 起；开发容器与 CI 装 Node 26）。
它的构建把页面打成 `mygo/gateway/webapp.html` 这单个文件供网关嵌入，所以仓库里的页面是生成物：
改源码，别改页面。

```sh
cd mygo/web
npm ci                  # 装一次，或 package-lock.json 变化时再装
npm run dev             # 对着运行中的应用开发，见下
npm test                # 页面的单元测试（esc、i18n helper）
npm run build           # 类型检查、打包，写回 ../gateway/webapp.html
```

`npm run dev` 以热重载供页面，并把 `/api` 代理到一个运行中的应用：先起一个
（比如带 fixture 的端到端构建，截图就是这么做的），再
`VFOX_WEB_PROXY=http://127.0.0.1:PORT npm run dev`，打开它打印的地址。
CI 构建页面、跑它的测试，构建产物与提交的不一致就失败所以改完源码要一起构建提交。

## Android

手机端应用用 mygo CLI 构建，mygo 为安卓工程运行 Gradle。它需要 JDK 17 或更新的（CI 用 Temurin 17；Gradle 9.1.0 能在 17 到 25 上运行）、platform 36 与 build-tools 36.0.0 和 35.0.0（后者是 Android Gradle 插件要的）的 Android SDK，以及 NDK 28.2.13676358（应用的 Go 代码由它编译）。这些版本钉在 [`mygo/phone/versions.env`](../../../mygo/phone/versions.env) 里。设好 `ANDROID_HOME` 之后，按钉住的版本装好软件包与 CLI：

```sh
. ./mygo/phone/versions.env
sdkmanager platform-tools "platforms;android-$ANDROID_SDK_PLATFORM" "build-tools;$ANDROID_SDK_BUILD_TOOLS" \
  "build-tools;$ANDROID_GRADLE_BUILD_TOOLS" "ndk;$ANDROID_NDK_VERSION"
go install "github.com/egoist/mygo/cmd/mygo@v$MYGO_VERSION"
```

CLI 装在 `$(go env GOPATH)/bin`，它要在 `PATH` 上。然后按[打包页](packaging-android.md#构建)所说构建应用。构建不需要 KVM，
模拟器需要。

## 模拟器与 KVM

[`phone.yml`](../../../.github/workflows/phone.yml) 的 `emulator` 任务把手机端应用装到模拟器
（API 36、`google_apis`、x86_64）上，并在那里运行 `vfxtool phone-link` 与 `vfxtool measure-apk`。没有硬件加速，模拟器不会启动
x86_64 镜像，在 Linux 上硬件加速就是 KVM，所以要在你的机器上做同样的事，`/dev/kvm` 必须可用。CI 用 runner
上的 udev 规则启用它。本仓库其他任何事都不需要 KVM。

### 检查

在 Ubuntu 里：

```sh
grep -cE '\b(vmx|svm)\b' /proc/cpuinfo   # 大于 0：处理器提供虚拟化
ls -l /dev/kvm                           # kvm_intel 或 kvm_amd 加载后才存在
id -nG | grep -w kvm                     # 你可以使用它：/dev/kvm 的所属组
journalctl -k -b | grep -E 'Hyper-V: (Host Build|Nested features)'
```

最后一行是给 WSL2 的。`Nested features: 0x0` 表示 Windows 没有把虚拟化提供给 WSL2 虚拟机，
Ubuntu 里的任何操作都改变不了；非 0 的值表示提供了（能用的那台机器上是 `0x4a0000`）。
`journalctl --list-boots` 与 `journalctl -k -b -<n>` 会对更早的几次启动显示同样的行，由此可知变化
发生在哪一天。`sudo apt install cpu-checker` 添加的 `kvm-ok` 会用文字告诉你。

### 让它工作

- 在 WSL2 上，它需要 Windows 11、固件里打开的虚拟化（Intel VT-x 或 AMD-V，SVM），以及
  `%UserProfile%\.wslconfig` 里的 `nestedVirtualization`，该项除非文件另有说明，默认为 `true`
  （[微软文档](https://learn.microsoft.com/zh-cn/windows/wsl/wsl-config)）。更改之后，在 Windows 终端里
  运行 `wsl --shutdown` 重启 WSL2。
- 下一步需要 WSL2 有 systemd：`/etc/wsl.conf` 里 `[boot]` 下的 `systemd=true`。WSL2 内核把 KVM 构建
  为模块，systemd 运行时，处理器提供该扩展，udev 就会加载 `kvm_intel` 或 `kvm_amd`。如果
  `/proc/cpuinfo` 里有 `vmx` 或 `svm` 而 `/dev/kvm` 仍然没有，运行 `sudo modprobe kvm_intel`（或
  `kvm_amd`）会告诉你原因。
- `/dev/kvm` 属于 `kvm` 组：`sudo usermod -aG kvm "$USER"`，然后开一个新会话（在 WSL2 里是
  `wsl --shutdown`，它也会结束 WSL2 里运行的一切）。想省掉新会话，就用 CI 用的那条规则把设备开放给所有人：
  它立刻生效，已经在运行的程序也包括在内，重启之后仍然有效；只有一个人使用的电脑上，没有谁需要被挡在外面：

  ```sh
  echo 'KERNEL=="kvm", GROUP="kvm", MODE="0666", OPTIONS+="static_node=kvm"' | sudo tee /etc/udev/rules.d/99-kvm4all.rules
  sudo udevadm control --reload-rules
  sudo udevadm trigger --name-match=kvm
  ```

  这时 `ls -l /dev/kvm` 显示 `crw-rw-rw-`。下面这条直接问内核 KVM 能不能用，能用就打印 12
  （`PermissionError` 说明你还不能使用这个设备）：

  ```sh
  python3 -I -c 'import fcntl,os; print(fcntl.ioctl(os.open("/dev/kvm", os.O_RDWR), 0xAE00))'
  ```

### 已知问题：AMD 处理器，2026 年 10 月的 Windows 更新之后

Windows 11 的累积更新 KB5127648（2026 年 10 月；版本 26100.9711，25H2 上是 26200.9711）让 AMD
处理器上的 WSL2 失去了虚拟化：`/proc/cpuinfo` 里没有 `svm`，没有 `/dev/kvm`，
`Nested features: 0x0`，加载模块时是 `kvm_amd: SVM not supported by CPU`，尽管 `.wslconfig` 没错，
固件里 SVM 也开着。WSL 询问 Windows 处理器能做什么，回答以 `ERROR_INVALID_DATA` 失败，WSL 便一声不响地
把嵌套虚拟化省掉了。报告来自 Zen 2 到 Zen 4 的 AMD 处理器，其中有一份报告说一台 Intel 笔记本没受影响。
[microsoft/WSL#41917](https://github.com/microsoft/WSL/issues/41917) 在跟踪它。在一台开发机上，内核日志
能看出是哪一天：2026-10-13 的那次启动有 `Host Build 10.0.26100.9444`、`Nested features: 0x4a0000` 和
`kvm_amd: Nested Virtualization enabled`，2026-10-14 的那次启动是 `Host Build 10.0.26100.9711` 和
`Nested features: 0x0`。

微软在 2026-10-26 写道，它相信修复会在第二天通过 Windows 更新发出。在 Windows 里安装提供的更新，重启，
运行 `wsl --shutdown`，再按上面的方法检查。在那之前，可以在管理员终端里用
`wusa /uninstall /kb:5127648` 卸载该更新（它是安全更新，而且有人用这种方法卸载不掉）。WSL 3.0.4 只是多了一条
警告 `wsl: Failed to detect nested virtualization support, error: ERROR_INVALID_DATA`，并没有解决问题。

### 没有 KVM 时

- 让 CI 来做：`phone.yml` 的 `emulator` 任务在每个改动了该工作流所监视路径的 Pull Request 上运行
  （见[持续集成](contributing.md#持续集成)），并上传 `memory-android`、`screenshot-android`、
  `phone-e2e-android` 与 `phone-pictures`。
- `vfxtool measure-apk` 需要 `PATH` 上有 `adb`（`sudo apt install adb`）、Android SDK 构建工具里的 `aapt2`
  （它在 `$ANDROID_HOME/build-tools` 里找，或用 `--aapt2` 指定的那个）和 `adb devices` 列得出的一台
  设备：开了无线调试的手机（`adb pair`，再 `adb connect`），或运行在 Windows 一侧、经那里的 adb 服务器连上的
  模拟器（在 WSL 里设置 `ANDROID_ADB_SERVER_ADDRESS` 与 `ANDROID_ADB_SERVER_PORT`，让那台服务器用
  `adb -a nodaemon server` 监听，并让 Windows 防火墙放行）。它的数字属于那台设备，不能与 CI 的模拟器比较。

### 自己的模拟器

KVM 能用之后，模拟器需要 SDK 的命令行工具，即 `mygo/phone/versions.env` 固定的那个版本（dl.google.com 上的
`commandlinetools-linux-<build>_latest.zip`，按它的校验和核对，解压到 `$ANDROID_HOME/cmdline-tools/latest`），以及三个包。
下载约 3 GB，`sdkmanager` 会要求你接受 Android SDK 的许可：

```sh
export ANDROID_HOME=$HOME/Android/Sdk
export PATH=$ANDROID_HOME/cmdline-tools/latest/bin:$ANDROID_HOME/platform-tools:$ANDROID_HOME/emulator:$PATH
sdkmanager --licenses
sdkmanager platform-tools emulator "system-images;android-36;google_apis;x86_64"
avdmanager create avd -n pixel6 -k "system-images;android-36;google_apis;x86_64" -d pixel_6
emulator -avd pixel6 -no-window -no-audio -no-boot-anim -no-snapshot -gpu swiftshader_indirect &
adb wait-for-device && adb shell getprop sys.boot_completed   # 启动完成后是 1，约一分钟
```

`pixel_6` 是 1080×2400、420 dpi，和 CI 的模拟器一样。`~/.android/avd/pixel6.avd/config.ini` 里有
`hw.camera.back=virtualscene` 时，模拟器的后置摄像头显示一间客厅（`avdmanager` 写的是 `emulated`，只是一段
普通动画）。手机端应用用原生界面，它的画面由 GPU 绘制，所以模拟器要有 GPU：保留 `-gpu swiftshader_indirect`（CI 测内存用的软件 GPU），或改用 `-gpu host`（本机的 GPU）；屏幕上画着大图时模拟器退出的话，用 CI 拍指南用图时用的 `-gpu lavapipe`。去掉 `-no-window` 就能在显示器上
（WSLg）看到模拟器。不想自己构建、直接装 CI 构建好的 APK，可以从该 Pull Request 的运行里下载：
`gh run download RUN -n vfox-plus-android-amd64`。

### 运行 App

模拟器启动后（`adb devices` 能列出它），构建手机端应用并安装，然后与你机器上的应用配对：

```sh
# 只需一次，在仓库根目录（开发容器里已经做过）
vfxtool prepare --root mygo && vfxtool appicon mygo/phone/resources
cd mygo/phone && mygo build -platform android/amd64
adb install -r dist/android/*.apk
```

模拟器把你的机器当作 `10.0.2.2`。其他设备的服务器的配对链接是 `https://` 地址，所以证书要写有 `10.0.2.2`。做一份写有 `10.0.2.2` 的自签名证书，
交给应用：

```sh
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -days 30 \
  -subj /CN=vfox-plus-emulator -addext subjectAltName=IP:10.0.2.2,IP:127.0.0.1 \
  -keyout key.pem -out cert.pem
```

启动应用（`vfxtool build build/vfox-plus && build/vfox-plus`），在它的设置里开启*其他设备*，再选择
*证书 → 浏览…* 和文件 `cert.pem`、`key.pem`。（也可以在启动前把这些设置写进
`~/.config/vfox-plus/settings.json`：`"webRemote": true`、
`"webCertificate": "/path/cert.pem"` 与 `"webKey": "/path/key.pem"`。）

端到端构建（`vfxtool build --e2e`）既不需要证书，也不用替换地址：环境里有 `VFOX_PLUS_E2E_ADDRESSES=10.0.2.2` 时，它
为自己生成的证书写的就是 `10.0.2.2`，设置里和*显示二维码*给出的链接也是。指南里的图就是这样拍的
（[截图](contributing.md#截图)）。

点*配对手机*旁的*显示二维码*，复制链接，把其中你机器的地址换成 `10.0.2.2`，然后在模拟器上以深链打开它：

```sh
adb shell am start -a android.intent.action.VIEW -d "vfoxplus://pair?link=https://10.0.2.2:PORT/auth/connect/TOKEN"
```

应用会打开配对屏，链接已经填好。核对它显示的证书指纹与设置里显示的、以及 `openssl x509 -in cert.pem -noout -fingerprint -sha256` 打印的相同，然后点*信任并配对*。

`vfxtool measure-apk` 在同一个模拟器上运行：它用 `-r` 把 APK 装在已有的应用上，冷启动，并在给出配对链接时经深链配对，见[内存页](memory.md#手机端应用)。

## WSL2

- **systemd** 是上面几步与 rootless Docker 都需要的。在 `/etc/wsl.conf` 里 `[boot]` 下写
  `systemd=true`，然后 `wsl --shutdown`。
- **内存**默认是机器的一半，除非 `%UserProfile%\.wslconfig` 在 `[wsl2]` 下写了 `memory=<大小>`。
  Go 代码的竞态测试、Docker 构建与 Chrome 是吃内存的。
- 图形程序的**显示**来自 WSLg（`.wslconfig` 里的 `guiApplications` 除非另有说明为 `true`）。需要显示但不要窗口的
  测试用 `xvfb` 或沙箱。
- Linux 文件系统里（`~/...`）的**文件**比 `/mnt/c` 下的快得多：把仓库克隆到 Linux 家目录里。
- **开发容器**可与 Docker Desktop 的 WSL 集成配合，也可与发行版里的 Docker Engine 配合。在 VS Code 的 WSL
  窗口里打开克隆（在发行版里运行 `code .`），再在容器中重新打开。Engine 是 rootless 的，就先设置
  `VFOX_PLUS_DEVCONTAINER_USER=root`（见 [Rootless Docker](#rootless-docker)）。
