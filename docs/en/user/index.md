# vfox-plus user guide

> [简体中文](../../zh-CN/user/index.md)

vfox-plus is a graphical front end for [vfox](https://vfox.dev), the
cross-platform version manager. It follows the
[Material 3 Expressive](https://m3.material.io/) design language, speaks
English and Simplified Chinese, and follows your desktop theme and accent
colour.

![vfox+ home page](https://iili.io/nmPt4s9.png)

| Installed versions of an SDK | Available versions, dark theme |
| --- | --- |
| ![Installed versions of nodejs](https://iili.io/nD3UCUQ.png) | ![Available versions of nodejs, dark theme](https://iili.io/nmsEYaR.png) |

| An installation in progress | Tasks, which can be followed and cancelled |
| --- | --- |
| ![Installing a version of nodejs](https://iili.io/nmserve.png) | ![Tasks](https://iili.io/nD3UuzF.png) |

| The plugin registry | Settings in Simplified Chinese |
| --- | --- |
| ![Plugins](https://iili.io/nmPmysS.png) | ![Settings](https://iili.io/oFDBHXV.png) |

| Home in a compact window | An SDK in a compact window |
| --- | --- |
| ![Home in a compact window](https://iili.io/nmsehps.png) | ![An SDK in a compact window](https://iili.io/nyiVOCB.png) |

| The distribution of Java to list | Temurin, with the chip for long-term support |
| --- | --- |
| ![The distributions of Java](https://iili.io/nmscPIe.png) | ![Temurin releases with long-term support](https://iili.io/nmsE73v.png) |

| Flutter, with its channels and architectures | The options of Node.js |
| --- | --- |
| ![Flutter versions of the stable channel](https://iili.io/nmiddRn.png) | ![The options of Node.js](https://iili.io/nmixiJf.png) |

| The web interface, on a phone | Java in the web interface |
| --- | --- |
| ![The home page of the web interface on a phone](https://iili.io/nmidc0B.png) | ![Temurin releases with long-term support in the web interface](https://iili.io/nmiuiE7.png) |

## What it does

- Manages vfox in every distribution of WSL and every development container
  besides the computer's, each on its own (see [Environments](using.md#environments)).
- Shows what is in use, what needs attention and the health of your installed SDKs, at a glance: a map
  of your projects, versions and plugins, and a conveyor on which an installation goes from stage to stage,
  on the desktop, in the browser and on the phone.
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

vfox-plus drives the vfox command line tool, which must be installed
separately (see the [vfox installation guide](https://vfox.dev/guides/quick-start.html)).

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
