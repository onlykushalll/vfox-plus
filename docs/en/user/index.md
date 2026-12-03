# vfox-plus user guide

> [简体中文](../../zh-CN/user/index.md)

vfox-plus is a graphical front end for [vfox](https://vfox.dev), the
cross-platform version manager. It follows the
[Material 3 Expressive](https://m3.material.io/) design language, speaks
English and Simplified Chinese, and follows your desktop theme and accent
colour.

![vfox+ overview: what needs attention, and the map of what is in use](https://iili.io/onCRM41.png)

| Projects, with what their `.vfox.toml` asks for | The overview in the dark theme |
| --- | --- |
| ![The projects, and the versions that one of them asks for](https://iili.io/oC55G4I.png) | ![The overview in the dark theme](https://iili.io/onCRNTv.png) |

| WSL distributions and development containers | The conveyor of the installations |
| --- | --- |
| ![The environments of vfox: the computer, distributions of WSL, a development container and an SSH host](https://iili.io/onC5n8g.png) | ![An installation on the conveyor, with another one waiting](https://iili.io/onC5TtR.png) |

| Installed versions of an SDK | Available versions, dark theme |
| --- | --- |
| ![Installed versions of nodejs](https://iili.io/oC55OQ4.png) | ![Available versions of nodejs, dark theme](https://iili.io/oC5RyX4.png) |

| An installation in progress | Tasks, which can be followed and cancelled |
| --- | --- |
| ![Installing a version of nodejs](https://iili.io/oC55K7e.png) | ![Tasks](https://iili.io/oC55hps.png) |

| The plugin registry | Settings |
| --- | --- |
| ![Plugins](https://iili.io/oC551Bp.png) | ![Settings](https://iili.io/oC55V2t.png) |

| The overview in a compact window | An SDK in a compact window |
| --- | --- |
| ![The overview in a compact window](https://iili.io/onCRLZl.png) | ![An SDK in a compact window](https://iili.io/oC5RLgt.png) |

| The distribution of Java to list | Temurin, with the chip for long-term support |
| --- | --- |
| ![The distributions of Java](https://iili.io/oC55qmb.png) | ![Temurin releases with long-term support](https://iili.io/oC55zBV.png) |

| Flutter, with its channels and architectures | The options of Node.js |
| --- | --- |
| ![Flutter versions of the stable channel](https://iili.io/oC55d1S.png) | ![The options of Node.js](https://iili.io/oC55chv.png) |

| The web interface in a browser |
| --- |
| ![The overview of the web interface in a wide window](https://iili.io/oC55QCQ.png) |

| The web interface, on a phone | A project in the web interface | Java in the web interface |
| --- | --- | --- |
| ![The overview of the web interface on a phone](https://iili.io/oC55ZGV.png) | ![A project in the web interface on a phone](https://iili.io/oC55ga9.png) | ![Temurin releases with long-term support in the web interface](https://iili.io/oBr2hZX.png) |

| The Android app | Its projects | A plugin |
| --- | --- | --- |
| ![The overview of the Android app](https://iili.io/onat1N2.png) | ![The projects in the Android app](https://iili.io/onato9R.png) | ![The page of a plugin in the Android app](https://iili.io/onatMo7.png) |

## What it does

- Manages vfox in every distribution of WSL, every development container and the
  SSH hosts that you add, besides the computer's, each on its own (see
  [Environments](using.md#environments)).
- Shows what is in use, what needs attention and the health of your installed SDKs, at a glance: a map
  of your projects, versions and plugins drawn as a watershed, and the installations on a conveyor, an
  orbit, a loom, canal locks or a rhythm, on the desktop, in the browser and on the phone.
- Finds the SDKs of the computer that vfox does not manage yet, those that version managers such as nvm,
  SDKMAN! or pyenv and package managers such as Homebrew, apt or Scoop installed among them, and links those
  that you choose, adding their plugins; tells when
  an SDK changed since vfox installed or linked it, such as after `flutter upgrade`, and lists the shells of
  the computer (PowerShell, Command Prompt, Git Bash, WSL distributions and more) with whether vfox is
  activated in each, activating it when you ask, and offers to download those that it lacks from their official
  pages.
- Knows your projects: the versions that their `.vfox.toml` asks for, which of them are
  missing, and installs them or uses an installed one.
- Installs, uninstalls and selects SDK versions, globally or for a project,
  with live download progress.
- Browses the vfox plugin registry, adds plugins (also from a URL or a file),
  updates and removes them.
- Runs every change as a task that can be followed, cancelled and retried.
- Edits the vfox configuration (proxy, registry, storage, legacy version
  files, caches, timeouts) and extra environment variables such as download
  mirrors.
- Offers what vfox-java, vfox-nodejs, vfox-flutter, vfox-gradle, vfox-golang, vfox-python,
  vfox-maven, vfox-php, vfox-dart, vfox-kotlin, vfox-dotnet and vfox-cmake
  provide beyond a plain list: the distribution of Java to list (31 of them),
  filter chips (LTS, JavaFX, channels, architectures, GraalPy, the TS and NTS builds of PHP on Windows,
  the distributions of .NET and the release candidates of CMake), installation by name and
  download mirrors, see
  [Java, Node.js, Flutter, Gradle, Go and Python](using.md#java-nodejs-flutter-gradle-go-and-python).
  vfox-erlang, vfox-clang, vfox-etcd, vfox-deno, vfox-groovy, vfox-scala, vfox-zig and
  vfox-elixir have their own sections: [Erlang and Clang](using.md#erlang-and-clang),
  [Elixir](using.md#elixir) and
  [etcd, Deno, Groovy, Scala and Zig](using.md#etcd-deno-groovy-scala-and-zig).
- Installs and uses a version in one step, links SDKs that are already on the
  machine, names aliases for versions and checks the health of vfox and the
  installed SDKs, which vfox 1.1.0 can do.
- Lets phones, the gateway and other computers on your network connect over HTTPS, if you
  allow it, and keeps running without its window for them, see
  [Other devices and the lightweight mode](remote.md).

vfox-plus drives the vfox command line tool, which it can
[install](using.md#when-vfox-is-missing) for you, or which you install as the
[vfox installation guide](https://vfox.dev/guides/quick-start.html) says.

## Guides

| Guide | Content |
| --- | --- |
| [Install](install.md) | Get vfox-plus on Linux, Windows 11 or Android. |
| [Use](using.md) | The desktop application: overview, projects, toolchain, tasks and settings. |
| [Other devices and the lightweight mode](remote.md) | Let the gateway, phones and other computers connect, and keep vfox-plus running without its window. |
| [The phone app](android.md) | Drive the vfox-plus on your PC from your phone. |
| [The gateway (Docker)](gateway.md) | Show the interface of a vfox-plus in the browsers that you pair with a container. |

## License

vfox-plus is licensed under the [Apache License 2.0](../../../LICENSE).
Material Symbols are licensed under the Apache License 2.0 by Google.
