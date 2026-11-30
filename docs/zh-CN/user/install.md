# 安装 vfox-plus

> [English](../../en/user/install.md)

vfox-plus 靠 [vfox](https://vfox.dev/zh-hans/guides/quick-start.html) 干活，没有它不能工作：可以先装 vfox，也可以在
应用运行后让它安装（见[找不到 vfox 时](using.md#找不到-vfox-时)）。

## Linux

需要 GTK 3、fontconfig 与字体，以及 vfox 1.1.0 或更高：

```sh
sudo apt install libgtk-3-0t64 fontconfig fonts-ubuntu fonts-noto-cjk
```

vfox-plus 无窗口运行时（[轻量模式](remote.md#轻量模式)）显示的托盘图标不需要单独的包：在 GNOME 上由 Shell 的
AppIndicator 扩展画出，Ubuntu 默认启用它。桌面不显示托盘图标时，vfox-plus 就没有托盘图标，其他照常。

从[最新的 GitHub release](https://github.com/version-fox/vfox-plus/releases/latest) 下载适合你电脑（amd64 或 arm64）的 `.deb` 或 `.tar.gz`，二选一（Ubuntu 26.04 装包，示例为 amd64）：

```sh
sudo apt install ./vfox-plus*_amd64.deb
vfox-plus
```

或把 `.tar.gz` 解到任意位置，运行 `./vfox-plus`。

release 里每个 `.deb` 与 `.tar.gz` 都带有构建证明，它说明是本仓库的发布工作流构建了它。要核对下载的文件，
用 [GitHub CLI](https://cli.github.com/)：

```sh
gh attestation verify vfox-plus_<version>_amd64.deb --repo version-fox/vfox-plus
```

apt 与 dpkg 不检查它：构建证明说明的是，这个文件就是工作流构建出的那一个。

GitHub release 的 classic snap（amd64）则手动安装（strict 限制会挡住 vfox-plus 所驱动的工具链，
所以不上架商店）：

```sh
sudo snap install --dangerous --classic vfox-plus_*.snap
```

这个 snap 基于 core26 基础（Ubuntu 26.04），第一次安装时 snapd 会把它一并装上。
旁加载的 snap 不会自动更新：新版本下载新的 `.snap`，同样命令再装一次。

vfox-plus 是桌面应用：不接受任何参数，需要桌面会话来显示窗口。想同时在手机上用，
在它的设置里允许其他设备（见[其他设备与轻量模式](remote.md)）；浏览器通过[网关](gateway.md)连接它。

## Windows 11

从[最新的 GitHub release](https://github.com/version-fox/vfox-plus/releases/latest) 下载 `.msixbundle`，用管理员 PowerShell 安装：

```powershell
Add-AppxPackage -Path .\vfox-plus_<version>.msixbundle
```

bundle 由 Windows 信任的证书签名，所以不需要 `-AllowUnsigned`。签名发布之前的版本发布者不同，因而是另一个包，
会与新版本并存：先把它卸载。查看已安装的包，并卸载其中一个：

```powershell
Get-AppxPackage -Name dev.vfox.VfoxPlus | Select-Object PackageFullName, Publisher
Remove-AppxPackage -Package <PackageFullName>
```

## 安卓

从[最新的 GitHub release](https://github.com/version-fox/vfox-plus/releases/latest) 下载 `vfox-plus_<版本>.apk` 到手机，打开它，并在安卓提示时允许安装。这个 APK 用本项目的发布密钥签名，每个版本都是同一把：新版本直接装在旧版本上，数据与和 PC 的配对都保留。（它所取代的旧安卓客户端用另一种形式保存配对，所以第一次装在它上面之后需要重新配对：见[手机端 App](android.md#安装)。）用别的密钥签名的 APK（例如开发构建）不能装在它上面：要先卸载它，这会忘记与 PC 的配对。要从电脑安装，先开启 USB 调试，再运行 `adb install -r vfox-plus_<版本>.apk`。

然后与 PC 上的 vfox-plus 配对，见[手机端 App](android.md)。

## Docker

Docker 镜像是[网关](gateway.md)：它把某台电脑上运行着的 vfox-plus 的网页界面，显示给
与它配对的浏览器。镜像里没有 vfox，也没有窗口，所以它不能代替上面的安装。从仓库构建（暂未发布）并
运行：

```sh
docker build -f mygo/Dockerfile -t vfox-plus-gateway mygo
docker run --rm -p 8080:8080 vfox-plus-gateway
```
