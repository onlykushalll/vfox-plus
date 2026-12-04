# 手机端打包

> [English](../../en/dev/packaging-android.md)

手机端是 [`mygo/phone`](../../../mygo/phone)：mygo 的安卓原生应用。它的屏幕是 mygo 的原生用户界面，既不是 Android View，也不是 WebView。它与运行 vfox-plus 的电脑配对，然后经[远端协议](remote-protocol.md)显示那台电脑上的 SDK、插件与任务。用户装好 `.apk` 后与电脑配对，见[安装](../user/install.md#安卓)与[安卓 App](../user/android.md)。

应用由 mygo 构建：`mygo build -platform android` 从 `mygo/phone` 写出安卓工程，运行 Gradle，并把 APK 与 AAB 写到 `mygo/phone/dist/android/`。仓库里没有安卓工程。

## 布局

| 路径 | 内容 |
| --- | --- |
| `main.go` | 入口。在 Linux 上，于 `mygo/` 目录运行 `go run ./phone`，即可在手机大小的窗口里打开应用，供开发用。 |
| `app/` | 应用的模型：屏幕所显示的页面、标签页与后端。 |
| `screens/` | 由 mygo 绘制的屏幕：配对屏，四个标签页（总览、项目、工具链与设置）以及标签页之上的页面。 |
| `pairing/` | 配对链接、电脑证书的指纹，以及从照片中读出承载链接的二维码。 |
| `remote/` | [远端协议](remote-protocol.md)的客户端。 |
| `store/` | 应用在两次启动之间保存的内容。 |
| `i18n/` | 文本，英文与简体中文。 |
| `internal/androidrecreate/` | 应用自带的安卓 Kotlin 代码，由 `mygo build` 编入应用：安卓重建 Activity 时（比如换了壁纸配色或打开粗体文字），不让 Activity 带着的链接再打开一次，并让系统返回键仍归应用处理；这两点 mygo 0.11.1 都做不到。 |
| `resources/` | 图标的源文件。`vfxtool appicon` 在构建前写出它们（见[图标](#图标)）。 |
| `mygo.json` | 应用本身：名称、标识 `dev.vfox.vfoxplus`、slug、版本、URL 协议 `vfoxplus`，以及安卓的自适应图标。 |
| `versions.env` | 钉住的版本（见[钉住的版本](#钉住的版本)）。 |

## 配对

配对从一条配对链接开始。`vfoxplus://pair?link=<链接>`（协议名取自 `mygo.json`）打开配对屏，链接已经填好。用户核对证书的指纹，然后点*信任并配对*（英文界面为 Trust and pair）。这是唯一信任证书、并完成配对的按钮。配对成功时，应用记一行日志：`vfoxplus: paired host=<主机> fingerprint=<指纹>`。

`vfxtool measure-apk` 走的就是这条路径。它查找那行日志，以及按钮与标签页的文字（见[维护者注记](#维护者注记)）。

## 构建

构建需要 [`mygo/phone/versions.env`](../../../mygo/phone/versions.env) 钉住的工具（见[钉住的版本](#钉住的版本)）：JDK 17、平台 36 与构建工具 36.0.0 和 35.0.0 的 Android SDK、NDK 28.2.13676358（应用的 Go 代码由它的 clang 为各个 ABI 编译），以及 mygo CLI。[安卓](environment.md#android)一节说明怎样安装它们，[开发容器](environment.md#开发容器)里则全部装好了。mygo 为安卓工程运行的 Gradle，首次构建时要下载它的发行版与依赖，需要几分钟；它们留在 Gradle 的用户目录里：本机是 `~/.gradle`，容器里是 `/home/vscode/.gradle`。

在仓库根目录，用[沙箱](environment.md#沙箱)所说的方法构建 `vfxtool`，然后运行：

```sh
vfxtool prepare --root mygo
vfxtool appicon mygo/phone/resources
cd mygo/phone
mygo build -platform android
```

`mygo build -platform android` 生成 APK（发布签名并发布的就是它）与 AAB。`-platform android/amd64` 只生成 x86_64 的那一对，模拟器运行的就是它，CI 构建的也是它。资源要先准备、图标要先写，并且都要在仓库根目录做：手机端应用会编译 `mygo` 模块，它内嵌 `mygo/assets`，所以要先运行 `vfxtool prepare`（开发容器创建时已运行过）；`vfxtool appicon` 的路径相对于仓库根目录，若在 `mygo/phone` 里运行，图标会写到 `mygo/phone/mygo/phone` 下面。

配置里没有 keystore，所以 `mygo build` 用本机的 debug 密钥签名（Gradle 在首次构建时生成它）。这样的 APK 只供测试：发布时会替换它的签名（见[签名状态](#签名状态)）。产物在 `mygo/phone/dist/` 中，被 git 忽略。要把 APK 装到模拟器或手机上，用 `adb install -r`，见[运行 App](environment.md#运行-app)。

在 Linux 上，于 `mygo/` 目录运行 `go run ./phone`，会在手机大小的窗口里打开同一个应用，看屏幕时比模拟器快。

## 钉住的版本

| 变量 | 钉住的内容 |
| --- | --- |
| `MYGO_VERSION` | mygo CLI，用 `go install github.com/egoist/mygo/cmd/mygo@v<版本>` 安装。它必须与 `mygo/go.mod` 中 `mygo` 模块的版本一致。 |
| `JAVA_VERSION` | JDK，17：mygo 0.11 为安卓工程运行的 Gradle 9.1.0 与 Android Gradle 插件 8.13 至少要它（mygo 用 17 到 25 都能构建）。CI 用 Temurin 17，开发容器用 Ubuntu 软件源里的 OpenJDK 17。 |
| `ANDROID_CMDLINE_TOOLS_BUILD`、`ANDROID_CMDLINE_TOOLS_SHA256` | 开发容器安装的 SDK 命令行工具：dl.google.com 发布的 zip 文件名中的构建号，及其校验和。 |
| `ANDROID_SDK_PLATFORM`、`ANDROID_SDK_BUILD_TOOLS` | 平台 `android-36` 与构建工具 36.0.0，后者含 `aapt2` 与 `apksigner`。 |
| `ANDROID_GRADLE_BUILD_TOOLS` | 构建工具 35.0.0：Android Gradle 插件除上面那些之外还要它，缺了它会在构建中途下载，而在 SDK 不可写的地方（如开发容器）下载会失败。 |
| `ANDROID_NDK_VERSION` | NDK，28.2.13676358。 |
| `ANDROID_EMULATOR_API`、`ANDROID_SYSTEM_IMAGE_TARGET` | [CI](#持续集成) 的模拟器：API 36、x86_64，用 AOSP 的 `default` 镜像，开机后没有 Google 的应用与应用抢处理器。 |
| `ANDROID_PICTURES_IMAGE_TARGET` | 拍指南用图的模拟器的系统镜像，也是 AOSP 的 `default`。 |

CI、开发容器及其检查（[`devcontainer.yml`](../../../.github/workflows/devcontainer.yml)）都读取这个文件，所以改动会传到它们全部。

## 图标

仓库里不放二进制文件。`vfxtool appicon mygo/phone/resources` 从应用图标的路径绘制 `icon.png` 与 `icon-foreground.png`（见[应用图标](design-system.md#应用图标)），两者都被 git 忽略。自适应图标的背景是 `#1B1268`，由 `mygo.json` 指定。CI 与[开发容器](environment.md#开发容器)在构建前写出图标。

## 签名状态

安卓只会把更新装在用同一把密钥签名的应用上，遇到别的密钥会拒绝（`INSTALL_FAILED_UPDATE_INCOMPATIBLE`）。所以 vfox-plus 的每个发布版本都用**发布密钥**签名：一把密钥，存为仓库 `release` 环境里的 secret，每次发布都用它。新版本直接装在旧版本上，应用数据与电脑的配对都保留。

APK 分两步签名，见 [`release.yml`](../../../.github/workflows/release.yml)：

- `build` 任务用 mygo 生成 APK，用运行器的 debug 密钥签名，并以 `vfox-plus-android-unsigned` 上传。这个任务没有任何 secret，所以发布密钥不会到达它。
- `sign-windows` 任务在批准之后用 [`shared/scripts/sign-apk.ps1`](../../../shared/scripts/sign-apk.ps1) 签名 APK。`zipalign -f -P 16 4` 重新对齐（原生库按 16 KB 页对齐），`apksigner sign` 用发布密钥替换 debug 签名。脚本随后检查签名，检查证书里已没有 `CN=Android Debug`，并用 `zipalign -c` 检查签名之后对齐仍然成立。任务把 APK 写到 `dist-android/vfox-plus_<版本>.apk`。`vfxtool check-assets` 在发布之前要求这样的文件恰有一个。

**演练。** 发布在合并之前无法试：它从 `main` 手动发起，发布密钥又在只有 `main` 与标签能用的环境里。所以每当手机端应用或这个脚本有改动，[`phone.yml`](../../../.github/workflows/phone.yml) 的 `signing` 任务就像发布那样在 Windows 运行器上运行同一个脚本。密钥由任务自己生成（一个口令谁也不知道的 PKCS12 keystore），APK 是 `build` 任务用 debug 密钥生成的那个。任务先检查构建出的 APK 确实是 mygo 的 debug 签名，再签名，最后检查结果带的是演练的证书，没有 debug 证书。演练够不到的是只属于发布的部分：密钥从哪里来（下面四个 secret）、给 Windows 包签名的 Azure 步骤、批准，以及版本。这些靠在 `main` 上对 Release 工作流做一次 dry run 来试：Actions，Release，Run workflow，勾选 `dry-run`（构建并签名一切，不推送任何东西）。改过签名之后做一次，设置好环境之后也做一次。

没有下面四个 secret，任务拒绝运行：`ANDROID_RELEASE_KEYSTORE_BASE64`（base64 编码的 keystore）、`ANDROID_RELEASE_STORE_PASSWORD`、`ANDROID_RELEASE_KEY_ALIAS` 与 `ANDROID_RELEASE_KEY_PASSWORD`。它们只放在 `release` 环境里，仓库其他地方没有，也只有 `sign-windows` 读取。keystore 写到运行器的临时文件中，无论结果如何都会删除。

运行要在 `sign-windows` 签名 Windows 包与 APK 之前，等 `@version-fox/vfox-maintainers` 或 `@version-fox/vfox-committers` 的成员批准一次；批准之后发布紧接着进行，不再等第二次。仓库管理员发起的运行可以跳过审批。只有来自 `main` 或 `v*` 标签的运行能使用这个环境。GitHub 不显示 secret 的值，维护者也不分享。如需这四个 secret 的实际值，请联系 <https://github.com/linghengqian>。

设置发布密钥只需一次。先在仓库设置里建 `release` 环境（Environments）：Required reviewers 选两个团队 `vfox-maintainers` 与 `vfox-committers`，勾选 "Allow administrators to bypass configured protection rules"，Deployment branches and tags 只允许 `main` 与 `v*`。然后把 keystore 与口令放进密码管理器，并另存一份：没有它们，以后的任何发布都不能升级已装的应用。

```sh
keytool -genkeypair -v -keystore vfox-plus-release.jks -alias vfox-plus \
  -keyalg RSA -keysize 4096 -validity 10000
base64 -w0 vfox-plus-release.jks | gh secret set ANDROID_RELEASE_KEYSTORE_BASE64 --env release -R version-fox/vfox-plus
gh secret set ANDROID_RELEASE_STORE_PASSWORD --env release -R version-fox/vfox-plus
gh secret set ANDROID_RELEASE_KEY_ALIAS --env release -R version-fox/vfox-plus
gh secret set ANDROID_RELEASE_KEY_PASSWORD --env release -R version-fox/vfox-plus
```

`.jks` 文件不要放进仓库：`*.jks` 与 `*.keystore` 已被忽略。

## 版本与更新

安卓只接受用同一把签名密钥、且 `versionCode` 更高的更新。发布时，版本写进带有它的文件，其中包括 `mygo/VERSION` 与 `mygo/phone/mygo.json` 的 `version`（由 `vfxtool set-version` 完成），所以手机显示的版本与桌面应用相同。`versionCode` 是 mygo 的默认值，即 `主版本 × 10000 + 次版本 × 100 + 补丁号`，1.2.3 为 10203。因此次版本号与补丁号必须小于 100，否则版本码就不再随版本递增。

由 debug 密钥签名的 APK，例如 CI 或你本机的 `mygo build` 生成的，不是发布版本：它不能升级到发布版本，发布版本也不能升级它。先卸载它，这同时也会忘掉与电脑的配对。

## 持续集成

[`phone.yml`](../../../.github/workflows/phone.yml) 构建应用，并在模拟器上驱动它。应用、它所配对的代码、共享工具与钉住的版本有改动时运行：

- `build` 任务生成 x86_64 的 APK 与 AAB，用 debug 密钥签名，以 `vfox-plus-android-amd64` 上传。它与 `emulator` 任务用 [`shared/scripts/android-packages.sh`](../../../shared/scripts/android-packages.sh) 安装所需的 Android SDK 内容，最多试三次：Google 的这类下载中途断开过（`Premature EOF`）。
- `emulator` 任务在虚拟显示中，对着假 vfox 启动桌面应用的端到端构建，并设 `VFOX_PLUS_E2E_ADDRESSES=10.0.2.2`（模拟器访问运行器的地址）：各标签页里有的，与真人看到的一样，是已安装的 SDK、项目（`vfxtool demo-projects`）和可安装的插件（[`shared/scripts/phone-desktop.sh`](../../../shared/scripts/phone-desktop.sh)）。它启动模拟器（API 36、AOSP 镜像、x86_64，软件 GPU），驱动应用两次，每次都重新安装，运行 `vfxtool measure-apk`：它经回环服务器与桌面应用配对，之后每打开一次配对链接都向应用要一个给 `10.0.2.2` 的新链接（`--loopback-link-file`、`--link-host`），因为链接只有五分钟有效，冷启动与配对前的检查可能耗掉这么久。配对会话里它让设备只用移动网络（`--mobile-network`，前提是这样仍连得上电脑）：某些模拟器上它模拟的 WiFi 每隔几秒就掉线，在两种网络之间每切换一次，应用的连接就断一次；冷启动仍在设备起始的网络上进行。第一次对着装了 Node.js、Java 与 Flutter 的机器：它安装 APK，冷启动五次并在每次启动后测量（那一行取中位数，见[手机端应用](memory.md#手机端应用)），在配对对话框开着时按返回键（对话框必须关上，应用必须仍在前台，`--check-back-key`），读配对链接的输入框向键盘要的是什么（地址键盘、不自动大写、不纠错，`--check-input-type`），然后经深链配对，逐个访问四个标签页并截图，测量配对后的内存，打开 Java 的发行版选择框，它必须在状态栏与导航栏之间（`--check-dialog-insets`），点按“在用版本”地图上的一个项目，它的项目页必须打开（`--check-map-tap`），在插件仓库页上用无障碍的粗体文字让安卓重建 Activity，之后仍须显示插件仓库、返回键须回到工具链且应用仍在前台（`--check-back-after-recreation`），应用的日志里有错误则失败。第二次以同样的方式配对应用，并顺带拍图（`--pictures`，见[截图](contributing.md#截图)）：Pull Request 与推送时仍对着那台小机器，手动触发的运行里则用单独的模拟器、对着装满官方插件的机器，拍的是[手机端 App 指南](../user/android.md)用的图。某轮运行若因为模拟器坏掉而失败——模拟器不再响应（比如进程已退出）、安卓因 `system_server` 结束而带着所有应用一起重启、System UI 或桌面没有响应、或没有任何网络能连上电脑（[`shared/scripts/phone-broken.sh`](../../../shared/scripts/phone-broken.sh)）——任务换一台新模拟器把它再跑一次：任务的第一轮连同内存（[`shared/scripts/phone-memory.sh`](../../../shared/scripts/phone-memory.sh)），或 Pull Request 与推送时的拍图（[`shared/scripts/phone-pictures.sh`](../../../shared/scripts/phone-pictures.sh)）。失败那次留下的东西在 `phone-e2e-android` 里的 `first-measurement` 或 `shots-of-the-first-try`。配对对话框说电脑没有响应时（模拟器的网络还没起来就可能这样；点按信任之后、配对途中网络断开也一样），它关掉对话框并重新打开链接，一共最多试三次，并在输出里说明；若在它关掉之前提示已换成了信任对话框（慢模拟器会显示上一次尝试的提示），就直接在那里确认；若没有出现任何对话框（模拟器可能在链接重新打开之后才处理关闭提示的点按），就再打开一次链接。失败的运行会保留屏幕、应用的日志，以及设备对自己网络的说法。冷启动读不到内存时（比如应用在读数之前就结束了），会保留设备日志、屏幕与 `dumpsys activity exit-info` 的报告，错误信息给出应用进程最近一次结束的记录，以及安卓是否重启过。第一次运行的冷启动测量是构件 `memory-android`；截图、应用日志、失败的证据、配对后的测量，以及五次冷启动的读数与每次完整的 `dumpsys meminfo` 报告，是构件 `phone-e2e-android`；拍下的图是构件 `phone-pictures`（指南用的是手动触发那次的）。
- `signing` 任务在 Windows 运行器上用发布用的脚本和它自己生成的密钥演练发布的签名（见[签名状态](#签名状态)）。`shared/scripts/sign-apk.ps1` 有改动时它也运行。

[`release.yml`](../../../.github/workflows/release.yml) 生成发布用的 APK 并签名（见[签名状态](#签名状态)）。[`memory.yml`](../../../.github/workflows/memory.yml) 在 `mygo` 或 `phone` 结束时报告 Pull Request 的内存（见[Pull Request 中的内存](memory.md#pull-request-中的内存)）。

## 维护者注记

- `vfxtool measure-apk` 查找应用显示与记录的文字，英文与简体中文都有：确认按钮的标签、电脑没有响应的提示与关闭它的按钮的标签、配对链接输入框的标签（`--check-input-type`）、四个标签页的标签、Java 发行版选择框及进入它的各标签（`--check-dialog-insets`，`insets.go`），“在用版本”地图、它打开的项目页与返回按钮的标签（`--check-map-tap`，`mapcheck.go`，里面还记着该项目在地图上的位置；`--check-back-after-recreation`，`recreation.go`，像拍图的运行那样打开插件仓库），以及配对时记下的那行日志（见 `shared/tooling/internal/measureapk/measureapk.go`）。拍图的那次运行还要找总览上在用版本的标题*在用版本*（In use）、它打开的那个 SDK 的行（`nodejs`）与该页上更新插件的按钮*更新*（Update）、工具链、插件仓库与添加插件对话框里的按钮*添加插件*（Add plugin）、*从来源添加*（Add from source）与*取消*（Cancel）、总览上安装项目所缺版本的按钮*补齐*（Install）与打开任务列表的按钮*全部任务*（All tasks），以及更新插件和安装版本的任务名称（在紧挨着它的 `pictures.go` 里）。改应用里的这些文字时，要与这些文件在同一次提交中一起改，否则测量失败。
- `mygo/phone/versions.env` 与 `mygo/go.mod` 钉住同一个 mygo 版本。`JAVA_VERSION` 跟随 mygo 为项目运行的 Gradle：只有连同能运行新 JDK 的 Gradle 的 mygo 一起升级时，才提高它。
- 不要手改 `mygo.json` 的 `version`：`vfxtool set-version` 会与 `mygo/VERSION` 一起写它。
