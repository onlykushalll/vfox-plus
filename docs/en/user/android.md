# The phone app

> [简体中文](../../zh-CN/user/android.md)

The phone app drives the vfox-plus on your PC from your phone. It is a native
Android app, named vfox+ on the phone: it is not a web page in a window. It draws
its own screens and calls the vfox-plus on your PC directly, so *Other devices*
must be turned on there. Links to other sites, such as the homepage of a plugin,
open in the browser of the phone.

## Install

Install the `.apk` of the latest GitHub release, as [Install](install.md#android)
describes. The phone app has the package name `dev.vfox.vfoxplus`, the same as the
earlier Android client, which showed the web interface in a window. The phone app
does not take over what that client kept, so once it has replaced that client you
pair the phone again. If Android refuses to install over that client, uninstall it
first.

## Pair the phone

The phone must reach the PC, on the same Wi-Fi or on another network route.

1. On the PC, open vfox-plus, go to *Settings → Other devices* and turn on
   *Other devices*. Confirm with **Allow** (允许).
2. Allow the port of other devices (8369 by default) in the firewall of the PC.
3. On the PC, tap **Show code** (显示二维码) next to *Pair a phone*. The PC shows a
   QR code and its link; **Copy link** (复制链接) copies the link.
4. On the phone, open vfox+. The pairing page has three ways to get the link, side by
   side.

   **Photo** (拍照) takes a photo of the code with the camera. Android asks for the
   camera once. If you refuse, the app says *Camera access is off* and offers
   **Open settings** (打开设置), or a picture instead. Point the camera at the code and
   tap **Take the photo** (拍摄).

   **Picture** (相册) chooses a picture of the code from the library of the phone.
   Only PNG and JPEG pictures can be read.

   **Paste** (粘贴) pastes the link that you copied. Then tap **Connect** (连接). You can
   also type or paste the link into the field *Pairing link* (配对链接) and tap
   **Connect**.

   A photo or a picture needs no **Connect**: the app checks the PC as soon as it reads
   the code.

5. The app checks the PC and shows *Trust this computer?* (信任这台电脑吗？) with the
   SHA-256 fingerprint of the certificate of the PC. Compare it with the fingerprint
   that the PC shows in *Settings → Other devices*, in the *Certificate* (证书) row.
6. Only when the two fingerprints match, tap **Trust and pair** (信任并配对). The app
   saves the address and the fingerprint of the PC and, unless Android already trusts
   its certificate, pins it: from then on the app accepts that certificate only, and
   refuses any other one.

| The pairing page | The question that asks to trust the computer |
| --- | --- |
| ![The pairing page of the phone app, with the field for the pairing link and the buttons Paste, Photo and Picture](https://iili.io/oBPsvSt.png) | ![The question Trust this computer?, with the fingerprint of the certificate of the PC and the buttons Cancel and Trust and pair](https://iili.io/oBPL9xj.png) |

The link works once and expires after five minutes. If the app says that the link is
invalid, already used or expired, make a new one on the PC.

The deep link `vfoxplus://pair?link=…` opens the pairing page with the link filled in,
and checks the PC in the same way. It never pairs by itself: you still compare the
fingerprint and tap **Trust and pair**.

## The four destinations

The bottom bar has four destinations, those of the desktop application: **Overview** (总览),
**Projects** (项目), **Toolchain** (工具链) and **Settings** (设置). While a task runs, waits or has
failed, a bar above them says so; tap it to open the list of the tasks. They show what the desktop
application shows, with the differences that
[What differs from the desktop application](#what-differs-from-the-desktop-application) lists.

| Overview | Projects | Toolchain | Settings |
| --- | --- | --- | --- |
| ![The overview of the phone app](https://iili.io/oCYaT2p.png) | ![The projects in the phone app](https://iili.io/oCYauYN.png) | ![The toolchain in the phone app](https://iili.io/oCYalCG.png) | ![The settings of the phone app](https://iili.io/oBPsQlS.png) |

Where the computer, or a distribution, a container or a host of it, has no vfox, one that does not work or one
older than 1.1.0, the app offers **Install vfox** (安装 vfox) or **Update vfox** (更新 vfox), which the computer
carries out as [its application does](using.md#when-vfox-is-missing), where its vfox+ is new enough to.

**Overview** shows the version of vfox with a refresh button; **Activity** (进行中), the installations that
run with the stage that vfox is at (resolve, download, verify, unpack), pictured in the mode that its header
chooses (**Conveyor** 传送带, **Orbit** 轨道仪表, **Loom** 织机, **Locks** 船闸 or **Rhythm** 节拍), with the
tasks that wait or run; **Needs attention** (待处理), the projects that miss versions, with **Install** (补齐),
the SDKs of the computer that vfox does not manage yet, with **View** (查看), which opens **SDKs on the
computer** (电脑上的 SDK): what other tools installed, by SDK, filtered by what installed them. Tap **Link**
(链接), or **Add and link** (添加并链接) where the plugin is not added yet, or select several and tap **Link N
selected** (链接所选); a folder that holds other programs too offers **Install with vfox** (用 vfox 安装) once its
plugin is added. Then the findings of the health check, the worst first (the rest after
**Show all**), each with what can be done about it, such as **Reinstall** (重装), **Adopt** (纳入) or **Unlink** (取消链接), and its details,
which say what changed; and **In use** (在用版本), a map of your projects, the versions that they use and the
plugins drawn as rivers, or the same as a **List** (列表): the global version of each SDK and the versions
that each project uses. Drag the map or the conveyor sideways to turn it, and tap a node of the map to open
what it stands for. Below them, **Terminals** (终端) lists the shells of the computer with whether vfox is
activated in each; open one for the command that activates it and tap **Copy** (复制). Clink also has **Get
clink_vfox.lua** (获取 clink_vfox.lua). **More shells** (更多终端) below them lists those that vfox works
with and that the computer lacks: **Download** (下载) opens the official page of one on the phone, and **Copy**
copies the command that installs it, to run on the computer. With a computer whose vfox+ is older, **Use the versions in a
terminal** (在终端中使用这些版本) says the same for the shell that you choose. While nothing runs,
**Recent tasks** (最近任务) lists the last three, and **All tasks** (全部任务) opens them all.

**Projects** lists the folders whose `.vfox.toml` names the versions that they use, which you add on
the computer; **Add project** (添加项目) offers those of its development containers. The page of a
project shows each version that its file asks for and what puts it right: **Install** (安装), **Use**
(使用) an installed version that the name stands for, or **Install missing** (补齐缺失) for all that
installing puts right. **Add tool** (添加工具) pins an installed version of a plugin in the project,
**Remove from project** (从项目中移除), in the menu of a tool, takes it out again, and
the refresh button reads the file again. **Remove from list** (从列表移除) forgets a project that was
added; its files stay.

**Toolchain** lists the plugins that you have installed, with their current versions, and searches
them; **Update all** (全部更新) updates them, and **Add plugin** (添加插件) opens the plugin registry.
Search the registry, filter it with **All** (全部), **Official** (官方) or **Community** (社区), and tap
**Add** (添加) on a plugin; each card has a **Homepage** (主页) button, which opens the homepage in
the browser. **Add from source** (从来源添加) adds a plugin from a source URL (*Source URL*, 来源地址),
with an optional alias. Under **Upload & add** (上传并添加) in the same dialog, **Choose a file**
(选择文件) opens the file picker of the phone: choose a `.zip` archive or a `.lua` script of up to
32 MiB, and the app sends it to the PC, which adds the plugin from it, with the alias that you typed.
Any other file is refused at once.

Open a plugin to see its page. **Add version** (添加版本) downloads one, **Link one on this
computer…** (链接本机已有…) takes an SDK that is already on the PC under vfox-plus, and **Install by
name…** (按名称安装…) installs a version that the list of downloads does not show. A plugin that can
look for the SDKs of the PC lists those that it finds under **Found on this computer** (本机发现),
each with **Link** (链接), and those that other tools installed besides. The tab **Versions** (版本) lists the installed versions, with the tags
**Global** (全局), the project that uses one, **Linked** (链接) or the version that one copies; each
offers **Use globally** (设为全局), **Reinstall** (重装), **Name alias** (命名别名) and **Uninstall**
(卸载). The tab **Options** (选项), which appears when the plugin has options, holds **Plugin
variables** (插件变量), each with **Change** (更改), **Version files** (版本文件), **Aliases** (别名),
each with **Remove alias** (删除别名), **Notes** (须知) and **Documentation** (文档). Downloading a
version searches those that can be installed, filtered by the chips above the list, with
**Install** (安装) or **Install and use** (安装并使用).

The list of the tasks shows the changes that the PC runs as tasks, with their states. Tap a task to
open its output, then use **Cancel** (取消), **Retry** (重试), **Full log** (完整日志) or **Copy log**
(复制日志). **Clear finished** (清除已完成) forgets the finished tasks. When a task that was queued or
running finishes, a message says so, with **View** (查看): not a success while you see the list of the
tasks, nor a failure that the bar says. The message of a failure stays until you close it.

| The page of a plugin | Adding a plugin | The tasks |
| --- | --- | --- |
| ![The page of nodejs, with its installed versions](https://iili.io/oCYa7TX.png) | ![The dialog that adds a plugin from a source or a file](https://iili.io/oCCkmLG.png) | ![The list of the tasks](https://iili.io/oCYaYjn.png) |

**Settings** has these sections, from the top:

- **This phone** (这台手机): *Connected to* (已连接到) the address of the PC, with
  **Pair a new link** (配对新链接) and **Disconnect** (断开连接).
- **Connections** (连接): the **Other devices** (其他设备) switch. Turning it on asks
  *Allow other devices?* (允许其他设备？) with **Allow** (允许). Turning it off asks
  *Stop other devices?* (停止其他设备的访问？) with **Stop** (停止), and this phone loses its
  connection too. Then come **Port** (端口), **Pair a phone** (配对手机) with **Show code**
  (显示二维码), which shows the QR code of a pairing link for another device,
  **Lightweight mode** (轻量模式), and **Quit vfox+** (退出 vfox+). Quitting asks for a
  confirmation with **Quit** (退出); it ends vfox-plus on the PC, disconnects every device,
  and cancels the tasks that run.
- **Application** (应用): **vfox executable** (vfox 可执行文件), **Application language**
  (应用语言), which the PC keeps, and **Interface language** (界面语言), which changes only
  the screens of this phone. Both offer *system* (跟随系统), *English* and *简体中文*. Then
  come **Environment variables** (环境变量), one `KEY=value` per line, saved with **Save**
  (保存).
- **vfox config** (vfox 配置): the settings of vfox on the PC. Open the **Actions** (操作)
  menu of one and choose **Edit** (修改) to change it, or **Reset** (重置) to remove it.

The app follows the dark theme of the phone, and its text size and motion follow the
system's settings.

| The pairing page in the dark theme | The overview in the dark theme |
| --- | --- |
| ![The pairing page of the phone app in the dark theme](https://iili.io/oBPsjov.png) | ![The overview of the phone app in the dark theme](https://iili.io/oCYaxEv.png) |

## When the phone cannot reach the PC

If the phone loses the PC, the app keeps trying. When the PC stays out of reach for a few
seconds, a strip at the top says *The computer did not answer. Check the network,
and that vfox+ runs on the computer.* and offers **Retry** (重试).

If the session has ended, the pairing page shows *This phone must pair again* (需要重新配对).
That happens after vfox-plus on the PC restarts, after *Other devices* is turned off, and
when the session of 24 hours expires. Copy the new link on the PC, then on the pairing page
tap **Paste** (粘贴) and **Connect** (连接).

If the certificate of the PC has changed, the app refuses to connect and shows *The
computer's certificate changed* (电脑的证书已经改变). Before you pair again, compare the
fingerprint in the settings of the PC, as in step 5.

## What differs from the desktop application

- **The camera** takes a photo of the code. It does not scan the code live.
- **Projects** are added on the computer, but for the folders of its development containers, and the
  phone cannot copy an install path.
- **Terminals** are activated on the computer: the phone copies what activates them.
- **SSH hosts** are added, edited and removed on the PC; the phone connects to them. If OpenSSH
  needs a password or verification code, the prompt appears on the PC; the answer is not sent to
  the phone.
- **The certificate, the public address and the public tunnel** are set on the PC only.
- **Disconnect** forgets the PC on this phone only. The PC keeps the session until it
  expires, after 24 hours; the PC does not revoke it.
