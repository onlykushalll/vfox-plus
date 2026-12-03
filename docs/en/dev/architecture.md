# Architecture

> [简体中文](../../zh-CN/dev/architecture.md)

vfox-plus is a graphical front end for the [vfox](https://vfox.dev) command
line tool. It is built with [mygo](https://github.com/egoist/mygo), the
desktop application framework for Go, and its native user interface: no web
view, no HTML, no JavaScript. mygo draws the window itself, from elements that
are laid out with flexbox and painted with its own renderer, and opens it
through GTK 3 without a C compiler.

## Repository layout

```mermaid
---
config:
  theme: base
  themeVariables:
    fontFamily: "system-ui, -apple-system, 'Segoe UI', 'Noto Sans', 'Noto Sans CJK SC', 'PingFang SC', 'Microsoft YaHei', sans-serif"
    lineColor: "#7C79A8"
    primaryColor: "#FFE9D0"
    primaryBorderColor: "#F28C1B"
    primaryTextColor: "#3B2200"
    clusterBkg: "#F4F2FF"
    clusterBorder: "#B9B3F5"
    titleColor: "#1E1470"
    edgeLabelBackground: "#FFFFFF"
  flowchart:
    curve: basis
    wrappingWidth: 320
    subGraphTitleMargin:
      top: 10
      bottom: 8
---
flowchart TB
    accTitle: Repository layout
    accDescr: docs holds the documentation, shared the resources used by the application, mygo the application, the gateway of the Docker image and the phone app, and .github the CI workflows.
    subgraph docs["<b>docs/</b> · all documentation, by language, then by audience"]
        direction LR
        d1("<b>en/user/</b><br/>user guides: install, use,<br/>remote and Android") ~~~ d2("<b>en/dev/</b><br/>developer specification<br/>(this document lives here)") ~~~ d3("<b>zh-CN/user/</b><br/>Simplified Chinese<br/>user guides") ~~~ d4("<b>zh-CN/dev/</b><br/>Simplified Chinese<br/>developer specification")
    end
    subgraph shared["<b>shared/</b> · machine-readable resources used by the application"]
        direction LR
        s1("<b>i18n/</b><br/>translation catalogues<br/>(ARB: JSON with ICU messages)") ~~~ s2("<b>icons.json</b><br/>Material Symbols used<br/>by the user interface") ~~~ s3("<b>fixtures/</b><br/>captured vfox output and<br/>the expected parser results") ~~~ s4("<b>test-plugin/</b><br/>offline vfox plugin for end-to-end<br/>tests against the real vfox")
        s5("<b>packaging/linux/</b><br/>desktop entry, AppStream metadata<br/>and icon, for <code>vfxtool build-deb</code>") ~~~ s6("<b>packaging/windows/</b><br/>MSIX manifest, logos and bundle<br/>layout, for <code>vfxtool build-msix</code>") ~~~ s7("<b>tooling/</b><br/><code>vfxtool</code>, the Go tool that builds,<br/>tests and packages everything") ~~~ s8("<b>sandbox/</b><br/>shared parts of the<br/>Docker sandbox")
    end
    subgraph code["<b>Applications</b> and <b>automation</b>"]
        direction LR
        m("<b>mygo/</b><br/>the desktop application and its server<br/>for other devices (Go; it takes no arguments),<br/>and the gateway of the Docker image") ~~~ a("<b>mygo/phone/</b><br/>the phone app: a native application<br/>of mygo for Android") ~~~ g("<b>.github/</b><br/>CI and release workflows: repository<br/>checks, the build, the phone app,<br/>the memory report, the dev container,<br/>the sandbox and the release")
    end
    docs ~~~ shared ~~~ code

    classDef docs fill:#E4E0FF,stroke:#5A4BE8,color:#1E1470,stroke-width:1.5px,rx:12,ry:12
    classDef shared fill:#FFE9D0,stroke:#F28C1B,color:#3B2200,stroke-width:1.5px,rx:12,ry:12
    classDef app fill:#D9F2EA,stroke:#13836B,color:#06332A,stroke-width:1.5px,rx:12,ry:12
    classDef ci fill:#ECEBF3,stroke:#8E8BA8,color:#2B2840,stroke-width:1.5px,rx:12,ry:12
    class d1,d2,d3,d4 docs
    class s1,s2,s3,s4,s5,s6,s7,s8 shared
    class m,a app
    class g ci
    style docs fill:#F4F2FF,stroke:#B9B3F5,stroke-width:1.5px,rx:16,ry:16
    style shared fill:#F4F2FF,stroke:#B9B3F5,stroke-width:1.5px,rx:16,ry:16
    style code fill:#F4F2FF,stroke:#B9B3F5,stroke-width:1.5px,rx:16,ry:16
```

The application reads the shared resources from `shared/` and never copies
them, so that a translation or a fixture is changed in one place only.

## Layers

The application is organised in three layers. Dependencies only point
downwards.

```mermaid
---
config:
  theme: base
  themeVariables:
    fontFamily: "system-ui, -apple-system, 'Segoe UI', 'Noto Sans', 'Noto Sans CJK SC', 'PingFang SC', 'Microsoft YaHei', sans-serif"
    lineColor: "#7C79A8"
    primaryColor: "#FFE9D0"
    primaryBorderColor: "#F28C1B"
    primaryTextColor: "#3B2200"
    clusterBkg: "#F4F2FF"
    clusterBorder: "#B9B3F5"
    titleColor: "#1E1470"
    edgeLabelBackground: "#FFFFFF"
  flowchart:
    curve: basis
    wrappingWidth: 320
    subGraphTitleMargin:
      top: 10
      bottom: 8
---
flowchart TB
    accTitle: Layers of the application
    accDescr: UI depends on State, State depends on Core, and Core runs the vfox command line as child processes.
    subgraph UI["<b>UI</b> · mygo/ui"]
        direction LR
        ui1(["Pages"]) ~~~ ui2(["Components<br/>ui/kit"]) ~~~ ui3(["Theme<br/>ui/mcu · ui/shapes"]) ~~~ ui4(["Motion"]) ~~~ ui5(["Platform<br/>integration"])
    end
    subgraph State["<b>State</b> · mygo/state"]
        direction LR
        st1(["Settings"]) ~~~ st2(["vfox<br/>availability"]) ~~~ st3(["Installed<br/>SDKs"]) ~~~ st4(["Registry"]) ~~~ st5(["Configuration"]) ~~~ st6(["Task queue"]) ~~~ st7(["A model per<br/>environment"])
    end
    subgraph Core["<b>Core</b> · mygo/core · no UI framework"]
        direction LR
        co1(["Models"]) ~~~ co2(["Process runner"]) ~~~ co3(["vfox client and<br/>output parsers"]) ~~~ co4(["Settings store"]) ~~~ co5(["Environments<br/>core/env"])
    end
    UI --> State --> Core
    Core -->|"child processes"| vfox(["vfox CLI, in each<br/>environment"])

    classDef ui fill:#E4E0FF,stroke:#5A4BE8,color:#1E1470,stroke-width:1.5px
    classDef state fill:#FFE9D0,stroke:#F28C1B,color:#3B2200,stroke-width:1.5px
    classDef core fill:#D9F2EA,stroke:#13836B,color:#06332A,stroke-width:1.5px
    classDef ext fill:#17123F,stroke:#17123F,color:#FFFFFF,stroke-width:1.5px
    class ui1,ui2,ui3,ui4,ui5 ui
    class st1,st2,st3,st4,st5,st6,st7 state
    class co1,co2,co3,co4,co5 core
    class vfox ext
    style UI fill:#F4F2FF,stroke:#B9B3F5,stroke-width:1.5px,rx:16,ry:16
    style State fill:#F4F2FF,stroke:#B9B3F5,stroke-width:1.5px,rx:16,ry:16
    style Core fill:#F4F2FF,stroke:#B9B3F5,stroke-width:1.5px,rx:16,ry:16
    linkStyle default stroke-width:2px
```

**Core** is plain Go without a UI framework. It contains:

- the domain models (`InstalledSdk`, `PluginInfo`, `AvailablePlugin`,
  `AvailableVersion`, `ConfigEntry`, `UseScope`);
- a *process runner* interface with one implementation based on the platform's
  process API, and others that run processes in another environment; tests use a
  scripted fake;
- the [environments](environments.md) besides the computer (`core/env`):
  discovery, and running vfox and reading files inside them;
- the *vfox client*, which builds command lines, runs read-only queries and
  parses their output, and describes state-changing operations as *commands*
  (values) instead of running them;
- the *settings store*;
- the *translation catalogues* with their ICU messages (`core/i18n`);
- the *plugin profiles* (`core/profile`), see below;
- the SDKs that other tools installed (`core/installs`, which looks in the places
  that the profiles name, as `core/env` does in another environment; see
  [SDKs on the machine](vfox-cli-contract.md#sdks-on-the-machine));
- [installing vfox](vfox-cli-contract.md#installing-vfox) (`core/vfoxinstall`).

It is tested against `shared/fixtures`.

**State** turns core results into observable state for the UI. A `Workspace`
holds the settings, the task queue and a model of each
[environment](environments.md) (`EnvModel`: its vfox, installed SDKs, registry,
configuration and health), made when it is first asked for. The most important
piece is the *task queue*: every state-changing command (install, uninstall, use,
unuse, add, remove, update) is queued and executed **one at a time in each
environment**, because vfox does not lock its data directory. Each task streams
the output of its process, extracts the download progress, keeps a bounded log
and summarises failures. When a task finishes, the installed SDKs of its
environment are reloaded.

**UI** renders the state, following [the UI specification](ui-spec.md) and
[the design system](design-system.md). Desktop integration (browser, file
choosers, clipboard, accent colour) sits behind a small *platform services*
interface so that UI tests can replace it. The Material 3 Expressive
components live in `ui/kit`, built on mygo's elements and headless widgets;
the colour scheme (`ui/mcu`, a Go port of the Material colour utilities) and
the shapes (`ui/shapes`, a Go port of `androidx.graphics.shapes`) are plain Go
without a UI framework, like `core` and `state`.

In the sources the layers are `mygo/core`, `mygo/state` and `mygo/ui`
(`ui/kit`, `ui/mcu` and `ui/shapes` are part of the UI layer); `core` knows
nothing of the others, and `state` only knows `core`.

## Plugin profiles

vfox lists, installs, selects and removes versions the same way for every plugin,
but plugins offer more, and none of it shows in the output of vfox: `vfox search
java tem` lists one distribution of Java where `vfox search java` lists OpenJDK
only, `nodejs@24` installs the newest Node.js 24, and plugins read environment
variables that move their downloads to a mirror and version files such as
`.nvmrc`. Without knowing this, an interface can only offer what every plugin has
in common, which is how the web interface of the first version came to show the
OpenJDK list of Java and nothing else ([#43](https://github.com/version-fox/vfox-plus/issues/43)).

A *profile* writes it down as data, which the three interfaces share: the choices
of a search, the shorthands of an install, the variables, the version files, the
filters, how version names read, and a guide, tips and links in both languages.
[Plugin profiles](profiles.md) describes the format, its sources (the user, the
plugin's own `lib/vfox-plus.json`, the online directory, the application and
inference) and its security rules. In the code:

- `core/profile` reads, checks and merges the files, and is plain Go without a UI
  framework; `core/profile/builtin` holds the files that the application ships,
  which `vfxtool prepare` copies from `shared/profile/plugins` into the assets.
- `state.Workspace` makes the registry with the shipped files, the files of the user
  and the cache of the online directory (`profile.Catalog`), which it refreshes in
  the background; the end-to-end build leaves the directory out. Each
  `state.EnvModel` has it for the platform of its environment (`Profiles`).
- `state.SdkDetailController` looks the profile of a plugin up by the name that
  vfox knows it by, then by the name that `vfox info` reports (a plugin added
  with `vfox add --alias` keeps its profile), reads the files of the installed
  plugin (`Files`: its own profile, what its Lua reads and whether it can detect
  installs), and looks again when either arrives or the registry changes. A search
  that changes with it lists again. `EffectiveProfile` is what an interface
  shows, with the inferred parts and the filters of the listed versions.
- The controller carries the chosen search and the chosen facets. `SetSearch`
  forgets the earlier list and the facets (the list loads when somebody asks for
  it); `ChooseSearch` is the same for a choice of the user and also hands it to a
  `SearchMemory`, which `Workspace` implements with the `searches` setting, so that
  the choice survives the details and a restart and is the same in every
  interface. `EnvModel.SetPluginVariable` checks a value against its variable and
  stores it in the extra environment of the environment, which every vfox process
  there runs with; the interfaces ask first for a value that the application did
  not ship (`Variable.NeedsConfirmation`).

The texts of a profile are written in both languages next to the data, not in
the catalogues, because the web interface gets them over HTTP and the page does
not carry the catalogues.

## Talking to vfox

The GUI never reads or writes vfox's files directly; everything goes through the
command line, as described in [the CLI contract](vfox-cli-contract.md). This
keeps the GUI correct across vfox releases and lets vfox keep its invariants.
The contract also lists the quirks of the current vfox output that parsers must
cope with.

Read-only queries run concurrently and are cheap (about 10 ms each); only
`vfox search` and `vfox available` may touch the network. In the other
[environments](environments.md), the same commands run through `wsl.exe`,
`docker exec` or `ssh`.

On Windows the application is a program of the window subsystem
(`-H=windowsgui`), and starts every process with no console window
(`core.HideConsole`): otherwise a console would flash on the screen for each
`vfox`, `wsl.exe`, `docker.exe`, `ssh.exe` or `cloudflared` that it runs.

## Settings

Settings of the GUI itself are stored as JSON:

- on Linux, `$XDG_CONFIG_HOME/vfox-plus/settings.json` (by default
  `~/.config/vfox-plus/settings.json`);
- on Windows, `%APPDATA%/vfox-plus/settings.json`.

| Key                | Type            | Default      | Meaning                                                    |
| ------------------ | --------------- | ------------ | ---------------------------------------------------------- |
| `theme`            | string          | `"system"`   | `system`, `light` or `dark`.                               |
| `useSystemColor`   | boolean         | `true`       | Derive the colours from the desktop accent colour.         |
| `seedColor`        | integer (ARGB)  | `0xFFF28C1B` | Seed colour when the accent colour is not used.            |
| `motion`           | string          | `"system"`   | `system`, `full` or `reduced`: how much the window moves (see [motion](design-system.md#motion)). |
| `language`         | string          | `"system"`   | `system`, `english` or `simplifiedChinese`.                |
| `vfoxExecutable`   | string          | absent       | Path of vfox on the computer; absent means "detect".       |
| `extraEnvironment` | object          | `{}`         | Extra environment variables for vfox on the computer, e.g. mirrors. |
| `environments`     | object          | absent       | The `vfoxExecutable` and `extraEnvironment` of the other [environments](environments.md), by their ID: `{"wsl:Ubuntu": {"extraEnvironment": {}}}`. |
| `sshHosts`         | array           | absent       | The [SSH hosts](environments.md#ssh-hosts) that the person added, in that order: `[{"id": "ssh:0123456789ab", "name": "Build box", "destination": "ci@build.example.com", "port": 2222, "identityFile": "~/.ssh/build"}]`, where `port` and `identityFile` may be absent. An entry that is not valid is left out. |
| `railExpanded`     | boolean         | `false`      | Whether the navigation rail shows its labels.              |
| `overviewList`     | boolean         | `false`      | Whether the overview lists what is in use rather than drawing its [map](ui-spec.md#overview). |
| `lightweight`      | boolean         | `false`      | Closing the window leaves the application running without it, while other devices may connect. |
| `webRemote`        | boolean         | `false`      | Let other devices on the network connect, over HTTPS: the Docker gateway, phones and other computers. |
| `webInterface`, `remoteAccess` | boolean | absent | Retired: the application serves no web interface on its computer. Read only, so that they are dropped from the file, and never written. |
| `webPort`          | integer         | absent       | The port that other devices connect to, from 1024 to 65535; absent means 8369. |
| `webCertificate`, `webKey` | string  | absent       | The PEM files of the certificate and the private key that other devices get; absent means a certificate that the application makes for itself. |
| `webPublicAddress` | string          | absent       | The address at which something else publishes the server for other devices, such as `https://vfox.example.com`: a reverse proxy, a tunnel or the gateway. Pairing links and the code then carry it. |
| `searches`         | object          | `{}`         | What was chosen to list for a plugin, by its name: `{"java": "tem"}`. The default has no entry. |
| `updateMirror`     | string          | `""`         | Mirror prefix for GitHub, e.g. `https://gh-proxy.org/`. Empty means direct. Used for self-updates and plugin profiles. |

Unknown keys must be preserved or ignored, never rejected.

The vfox configuration (proxy, registry, storage directory, …) is **not** part
of these settings: it belongs to vfox and is edited through `vfox config`.

## Locating vfox

If no executable is configured, the GUI searches `PATH`, then the usual install
locations that a desktop launcher's `PATH` often lacks:

- on Linux: `/usr/local/bin`, `/usr/bin`, `~/.local/bin`, `~/bin`,
  `~/.linuxbrew/bin`, `/home/linuxbrew/.linuxbrew/bin` and `/snap/bin`, looking
  for `vfox`;
- on macOS, such as an [SSH host](environments.md#ssh-hosts): those of Linux and
  `/opt/homebrew/bin`;
- on Windows: `%ProgramFiles%/vfox`, `%LOCALAPPDATA%/Programs/vfox`,
  `%LOCALAPPDATA%/Microsoft/WindowsApps`, `~/scoop/shims` and `~/.vfox/bin`,
  looking for `vfox.exe` (`PATH` is split at `;`, and its entries may be quoted).
  Windows takes the names of variables in any case: it writes `PATH` as `Path`.

The user can also pick the executable. If vfox is missing or broken, the GUI explains how to install it
and keeps the settings reachable. [Other environments](environments.md#looking-inside) look for it
in the same places, with their own `PATH`.

## Self updates

`core/update` checks the GitHub releases of `version-fox/vfox-plus` and
downloads the asset for the platform: `GET
https://api.github.com/repos/version-fox/vfox-plus/releases/latest` gives the
newest tag and its assets, and the download goes to
`https://github.com/.../releases/download/...`, optionally prefixed with the
`updateMirror` setting such as `https://gh-proxy.org/` where github.com is
slow. The check itself is direct; the mirror applies to the download, which
falls back to direct when the mirror fails. Nothing installs itself: the
`.deb` is left for `dpkg` and the `.msixbundle` for the installer. The release
workflow publishes the names below, and `TestPlatformAssetPrefersDebAndFallsBackToTarball` locks the choice between a package and its fallback:

| Platform | Preferred | Fallback |
| --- | --- | --- |
| Linux amd64 | `vfox-plus_<version>_amd64.deb` | `vfox-plus-<version>-linux-x64.tar.gz` |
| Linux arm64 | `vfox-plus_<version>_arm64.deb` | `vfox-plus-<version>-linux-arm64.tar.gz` |
| Windows x64/arm64 | `vfox-plus_<version>_x64.msix` / `vfox-plus_<version>_arm64.msix` | `vfox-plus_<version>.msixbundle` |

The other assets of a release, the APK, the snap, the archive of the Windows executables and `vfxtool.exe`, are not offered: the check looks only at the names above.

The desktop checks once silently on startup and fills the settings page; the
update section there (`updateSection`) has the check button, the mirror field,
and the download button with the releases page next to it. An update that is
newer than `ui.Version` shows the download; otherwise the page says up to
date. The remote API carries the `updateMirror` setting (`GET` and
`PUT /api/settings`), and no interface of other devices checks for updates: the
update belongs to the machine the application runs on.

## Dependencies

Every runtime dependency must fall in Category A or B of the license
classification of the Apache Software Foundation
(see <https://www.apache.org/legal/resolved>): what the ASF allows in its
products may be used here — permissive licenses (for example Apache-2.0,
MIT, BSD, Unlicense) or weak-copyleft licenses (for example MPL-2.0,
EPL-2.0). Category X (strong copyleft such as GPL and AGPL) is excluded.
Category B dependencies ship under their own license and its conditions
(their notices stay intact and their source stays obtainable); the
application links them unmodified. mygo, the framework of the application, is under the MIT license, and
the Go modules it links are purego under the Apache License 2.0, the text
shaper `go-text/typesetting` under the Unlicense or a BSD license, and the
`golang.org/x` modules under BSD licenses, as is the Go standard library; the
TOML parser `BurntSushi/toml` (MIT), the one that vfox uses, reads the `.vfox.toml` of a project; the
QR encoder `skip2/go-qrcode` (MIT) encodes the pairing link of the settings as a
QR code for the phone app to scan, and the QR decoder `makiuchi-d/gozxing` (MIT, a Go port of ZXing) reads the QR code of a photo for the phone app to pair with; the
ports in `mygo/ui/mcu` and `mygo/ui/shapes` are of libraries under the Apache
License 2.0 and the MIT license, and their notices ship with the application
([`mygo/NOTICE.txt`](../../../mygo/NOTICE.txt)). The application does not link GTK 3,
GLib, Pango and Cairo, which are under the LGPL: mygo loads them from the system
when it starts, and the package depends on them as declared in
`vfxtool runtask` (`shared/tooling/internal/runtask`). The tray icon on Linux needs no library
of the system: the application speaks the protocol of the panels over the session bus with
`godbus/dbus` (BSD-2-Clause) (see [The tray](#the-tray)). The public tunnel runs `cloudflared`
(Apache-2.0), which the application downloads only when the person turns the tunnel on (see
[Remote front ends](#remote-front-ends)). The tests of the SSH hosts in
`mygo` additionally use `golang.org/x/crypto` (an SSH server, BSD-3-Clause), which the application
never builds. The application
ships no strong-copyleft (Category X) code; weak-copyleft (Category B)
dependencies, if any, ship under their own license terms. The build tooling
in `shared/tooling` (`vfxtool`, never shipped in the application) additionally
uses `go-github` (the GitHub API for the memory report),
`nfpm` (Debian packaging as a library), `go-licenses` (license classification for
the license collector), `go-getter` (resumable downloads with a checksum, for the
package prefetch and the npm package of the icons), `chromedp` (starts Chrome and speaks the DevTools Protocol for the
measurement of the web heap and the screenshots of the web interface, MIT),
`golang.org/x/image` (the vector rasterizer that draws the
Windows logos, BSD-3-Clause), `golang.org/x/tools` (the parser of the coverage
profiles, BSD-3-Clause) and `golang.org/x/sys` (the Windows calls of
`vfxtool sign-msix`: the token for the elevation, the certificate store;
BSD-3-Clause) and `godbus/dbus` (the session bus, for the stand-in for the host of the tray icons that
the end-to-end tests use, and for what they ask of GNOME Shell; BSD-2-Clause), all Category A. The icons are Material Symbols Rounded by Google (Apache-2.0),
which `vfxtool prepare` cuts out of the npm package `@iconify-json/material-symbols` that
`shared/icons.json` pins: the package is downloaded and checked at build time, never linked,
and only the SVGs of the symbols in use are embedded. The Windows `.msix` and `.msixbundle` need no
additional runtime dependency: the Go executable is self-contained and the
package carries its own logos.
Prefer the platform and the official libraries of a technology over third-party
packages, and document why each dependency is needed next to its declaration.

## Memory

Low memory use is a goal of the project. The application:

- keeps lists lazy (the version list of Node.js alone has close to 900
  entries);
- keeps the newest 500 lines of each finished task in memory (2000 while it
  streams) and forgets finished tasks past 50; a failed task keeps its full
  log on disk, pruned to the newest 20 files;
- ships only the icons it uses (63 symbols, outlined and filled, about 70 KB of SVG, parsed when first drawn);
- stops animations that are not visible, and draws no transitions on the desktop,
  whose layers stay allocated (see [the design system](design-system.md#motion));
- frees what drawing grew the Go heap by two seconds after the last frame;
- avoids caching data that vfox can produce again cheaply;
- without its window, tells the system that it does not want the pages of its files for now
  (the resident set falls by 11 MB), and the Go scheduler uses at most four processors, which
  keep caches of memory of their own (see [the memory page](memory.md#the-lightweight-mode)).

[The memory page](memory.md) records what the application uses.

## Remote front ends

The application is a desktop application and has no command line: it takes no arguments, and
what else it does is a matter of its settings. One of them is whether other devices may connect.
The package `mygo/pair` holds the server for them, and a `Host` runs it as the settings say; the
window and the pages of the paired devices both write those settings. The application shows no
web interface on the computer it runs on: the Docker gateway serves the interface to browsers, and the
phone app is a native client of the same API, with screens of its own.

```mermaid
---
config:
  theme: base
  themeVariables:
    fontFamily: "system-ui, -apple-system, 'Segoe UI', 'Noto Sans', 'Noto Sans CJK SC', 'PingFang SC', 'Microsoft YaHei', sans-serif"
    lineColor: "#7C79A8"
    primaryColor: "#FFE9D0"
    primaryBorderColor: "#F28C1B"
    primaryTextColor: "#3B2200"
    clusterBkg: "#F4F2FF"
    clusterBorder: "#B9B3F5"
    titleColor: "#1E1470"
    edgeLabelBackground: "#FFFFFF"
  flowchart:
    curve: basis
    wrappingWidth: 320
    subGraphTitleMargin:
      top: 10
      bottom: 8
---
flowchart TB
    accTitle: How the settings decide whether other devices connect
    accDescr: The settings webRemote, webPort and the certificate are read by the Host. With webRemote on, it runs a server over HTTPS for the Docker gateway, phones and other computers. The window makes the pairing links, and the paired pages change the settings.
    set(["<b>Settings</b><br/>webRemote · webPort<br/>webCertificate · lightweight"]) --> host("<b>pair.Host</b><br/>follows the settings,<br/>starts and stops at once")
    rem("<b>Remote server</b><br/>0.0.0.0, the port of the settings,<br/>HTTPS only,<br/>sessions of 24 hours")
    host -->|webRemote| rem
    rem --> b2(["<b>The gateway, phones<br/>and other computers</b>"])
    win(["<b>The window</b><br/>Pair a phone"]) -->|"RemoteLink"| host
    web(["<b>Paired pages</b><br/>Other devices · Lightweight mode · Quit"]) -->|"PUT /api/web · POST /api/quit"| set

    classDef cfg fill:#E4E0FF,stroke:#5A4BE8,color:#1E1470,stroke-width:1.5px
    classDef own fill:#FFE9D0,stroke:#F28C1B,color:#3B2200,stroke-width:1.5px,rx:12,ry:12
    classDef client fill:#17123F,stroke:#17123F,color:#FFFFFF,stroke-width:1.5px
    class set,win,web cfg
    class host,rem own
    class b2 client
    linkStyle default stroke-width:2px
```

- **Other devices** (`webRemote`) start a server on `0.0.0.0` and the port of the settings, which
  speaks HTTPS only, and which `pair.NewServer` refuses to start without a certificate. The
  certificate is the one of `webCertificate` and `webKey`, or one that the application makes for
  itself next to the settings (`EnsureServerCert`), whose fingerprint the settings show for
  comparison. *Pair a phone* mints a link for it (`Host.RemoteLink`), with an address of the computer
  that the user chooses in it, and draws it as a QR code (`pair.QRMatrix`). Turning it off closes
  the server and every connection it holds, the server-sent events of the paired pages included,
  and with it the sessions. A port that is taken, or a certificate that does not load, is what the
  settings report: `Status.RemoteError`.
- **A public address** lets a device outside the network of the computer connect. The setting
  `webPublicAddress` names where a reverse proxy, a tunnel or the gateway of the person publishes
  the server. The switch *Public tunnel* of the settings publishes it through a Cloudflare quick
  tunnel instead (`pair.Tunnel`), after a confirmation: the application runs `cloudflared` (the one
  that `VFOX_PLUS_CLOUDFLARED` names, one beside the application or on `PATH`, or a pinned release
  that it downloads once and checks by its SHA-256, `pair/cloudflared.go`), takes the random
  `trycloudflare.com` address that it prints, and ends it with the server. Pairing links and the
  code carry the public address.
- **Settings are applied at once.** `Host` listens to the settings and applies the difference
  (`Host.Apply`); it notifies its own listeners, which the window redraws on and the paired pages
  learn of by a `web` event.
- **The paired pages** can change how other devices connect, and quit the application
  (`PUT /api/web`, `POST /api/quit`, same-origin and paired only).
- **The end-to-end build** (the `e2e` tag) also starts a loopback server (`LocalLink`), when `VFOX_PLUS_E2E_LINK`
  names the file for its link. That link pairs the gateway that the tools picture and measure the interface through. The builds that are released have none
  (`mygo/pair/loopback_e2e.go` and `loopback_off.go`).

### The window and the lightweight mode

One application runs per user. `RequestSingleInstanceLock` of mygo makes a second one forward
its start to the first and end, and the first opens its window (`App.showWindow`) or, if it
has one, brings it to the front. The end-to-end builds, which tests start whatever else runs,
skip the lock.

```mermaid
---
config:
  theme: base
  themeVariables:
    fontFamily: "system-ui, -apple-system, 'Segoe UI', 'Noto Sans', 'Noto Sans CJK SC', 'PingFang SC', 'Microsoft YaHei', sans-serif"
    lineColor: "#7C79A8"
    primaryColor: "#FFE9D0"
    primaryBorderColor: "#F28C1B"
    primaryTextColor: "#3B2200"
    clusterBkg: "#F4F2FF"
    clusterBorder: "#B9B3F5"
    titleColor: "#1E1470"
    edgeLabelBackground: "#FFFFFF"
  flowchart:
    curve: basis
    wrappingWidth: 320
    subGraphTitleMargin:
      top: 10
      bottom: 8
---
stateDiagram-v2
    accTitle: The window and the lightweight mode
    accDescr: The application starts with its window. When the window is closed it quits, unless the lightweight mode is on and other devices may connect, in which case it keeps running without a window, releasing what the window held and putting an icon in the tray. Choosing Open in the menu of the icon, or starting the application again, opens the window again; quitting from the menu of the icon, from the settings, from a paired page or by a signal ends it.
    direction LR
    [*] --> window: start
    window --> quit: window closed,<br/>lightweight off<br/>or no other devices
    window --> background: window closed,<br/>lightweight on and<br/>other devices allowed
    background --> window: tray icon ·<br/>started again
    background --> quit: Quit · signal
    window --> quit: Quit
    quit --> [*]

    classDef busy fill:#FFE9D0,stroke:#F28C1B,color:#3B2200,stroke-width:1.5px
    classDef stop fill:#ECEBF3,stroke:#8E8BA8,color:#2B2840,stroke-width:1.5px
    class window busy
    class background busy
    class quit stop
```

Closing the last window (`OnWindowAllClosed`) quits the application, unless
`Settings.Lightweight` is on and `Host.Status().Remote`. Then `App.releaseWindow` lets go of
everything that the window held (the widgets, the page, the lists, the listeners on the tasks,
the work that was meant for the window), puts the icon in the tray (see [The tray](#the-tray)), and
returns the memory of Go to the system, and two seconds later, if the window is still closed, tells the
system that it does not want the pages of its files (`App.scheduleTrim`, see
[Memory](memory.md#what-the-application-does-about-the-pages-of-files)); a window opened later starts from a clean state. Tasks,
the server for other devices and its sessions go on, since they are not the window's. The toolkit of mygo (GTK 3 and its libraries) stays loaded, which is
why the lightweight mode saves a few MB and not the most of the memory (see
[Memory](memory.md#the-lightweight-mode)).

State-changing commands stay serialized even when two models do run side
by side (for example the applications of two users on one vfox data directory, or the
end-to-end tests): every task holds a cross-process lock (`tasks.lock` next to the settings,
`core.ProcessLock`) while its vfox process runs, in addition to the in-process queue.

### The tray

While the application runs without its window, an icon in the tray stands for it. It is supported on
the two desktops that the application is tested on: Windows 11, where it is in the notification area,
and GNOME, where the AppIndicator extension of the shell shows it in the panel (Ubuntu enables the
extension). Others are not supported: KDE Plasma and the desktops whose tray is of the old kind (XEmbed)
are for the user to leave for GNOME, or to do without the icon, as the application then runs without
it. The code does not refuse them (on Linux the icon is made wherever a StatusNotifierWatcher is on the
session bus, and on macOS it is in the menu bar), and nothing of it is tested or promised.
Its menu has *Open vfox+* and *Quit vfox+*. It is the way back to the window, and the way to end the
application, that a process without a window would otherwise lack. The code is `mygo/ui/tray.go`, with
the icon of Linux in `mygo/ui/tray_linux.go` and the icon of mygo in `mygo/ui/tray_other.go`.

- **When.** `App.releaseWindow` makes the icon (`showTray`) as it lets go of the window, and
  `App.openWindow` removes it (`hideTray`), so the application has no icon while it has a
  window, and the state in which the memory matters most holds nothing for it.
- **The identity.** On Linux the icon is an item of the StatusNotifierItem protocol, which the code puts
  on the session bus itself, with the godbus library, and not through a library of the desktop. The item
  has the ID of the application, by which a desktop keeps the settings it has for the icon. Each
  appearance is a new item under a name of its own on the bus, `org.freedesktop.StatusNotifierItem-PID-N`,
  with a counter. Opening the window gives the name up, so the desktop takes the icon out of its panel and
  forgets the item; closing the window again makes the next item, under the next name. On Windows and on
  macOS the ID keeps the place that the user gave the icon, which mygo 0.9.1 honours.
  This is the protocol's way, and it is the one that GNOME Shell handles. The library that the application
  loaded before (libayatana-appindicator3) kept one item for the life of the application. GNOME Shell kept
  the indicator it had for an item that registered again under the same ID, hidden, so the icon stayed out
  of the panel after its first appearance, and each appearance left a hidden indicator behind (about 1.6 MB
  of the shell's memory each time). `vfxtool e2e-run tray-gnome` checks both.
- **A seam, like the window.** `desktop.newTray` takes `trayOptions` (the PNG, the tool tip, the
  entries as label and click, and what activation does) and returns a `trayIcon` (`Update`,
  `Destroy`). `newNativeTray` puts the item on the bus on Linux, and calls `mygo.NewTray` on Windows and
  macOS. The tests replace it with a recorder (`fakeTray`) that clicks the entries.
- **The menu is the way back.** On Linux the item is a menu (`ItemIsMenu`), so a click on the icon shows
  it, and the panel needs no activation for that. The item also takes `Activate`, which brings the window
  back, for a desktop that calls it on a click instead of showing the menu.
- **The icon waits for a host.** The icon is shown by the host of the icons on the session bus, the
  StatusNotifierWatcher. Without a session bus there is no icon. With a session bus, but nothing that owns
  `org.kde.StatusNotifierWatcher`, the icon is made all the same and waits, holding no connection to the bus:
  it keeps its text and its menu. It asks the bus whether the watcher has an owner (`waitForHost`) five seconds
  after it starts to wait, and then at longer intervals, doubling up to once a minute, each time over a connection
  that it gives up at once. The check is `NameHasOwner`, which starts no service.
  When the watcher has an owner, the icon connects and is shown, and from then on it is taken again each time
  that the watcher starts over, as a shell does when it restarts with none of the icons it had (`watchOwners`).
- **A missing tray is not an error.** No session bus, or a registration that fails: one line in the log ("no icon
  in the tray: ..."), and the application goes on without it. Starting it again is still the way back.
- **Removal.** The icon is removed by a goroutine after the choice that asked for the window returns, because
  the libraries of the desktop do not expect the owner of a menu item to disappear in the handler of the item
  (`hideTray`), and at once when the application ends (`OnWillQuit` → `removeTray`), because Windows shows the
  icon of a program that is gone until the pointer passes over it. On Linux, giving the name up takes the icon
  away in the same way.
- **Language.** The labels are in the language of the settings, which another device can
  change while there is no window to draw it: a listener on the settings (`refreshTray`) writes
  the menu again when the language changed.
- **The picture.** `tray.png`, 32 by 32 pixels, is the fox of the application icon without its
  plate (orange shows on a light panel and on a dark one). The repository holds no picture, so
  `vfxtool prepare` draws it with `appicon.RenderFox`, `mygo/assets` embeds it, and it is
  ignored by git like the other collected assets. On Linux the item carries its pixels (the
  protocol's `IconPixmap`, alpha first), so the desktop finds no file for the picture.
- **Packaging.** Nothing is linked for the icon, and the package names no library for it: the application
  speaks the protocol over the session bus, and the panel of the desktop draws the icon.

What the icon costs in memory is in [Memory](memory.md#the-tray-icon). It is tested at four levels:

- **The logic** by the unit tests of `ui`, which replace the tray with a recorder (`fakeTray`) that
  chooses the entries, and by the tests of the item of Linux itself (its picture, its menu, its name on the bus).
- **The protocol** by a stand-in for the host of the tray icons, which a CI runner needs because it
  has no panel: package `trayhost` of the tooling owns `org.kde.StatusNotifierWatcher` on the session
  bus, reads the item and its dbusmenu as the AppIndicator extension of GNOME does, and chooses entries
  (godbus, BSD-2-Clause, is its one dependency). `vfxtool e2e-run tray`, a step of the `build` job,
  closes the window and checks the icon, its ID, its tool tip, its picture (the pixels that the item carries:
  a 32 by 32 fox, with no plate) and its menu, chooses *Open vfox+* (the window comes back and the item
  leaves the bus), checks that the application opens no link (a stand-in for the browser of the user, registered as the
  handler of the links, records none), and quits from the menu (the application ends with
  the code 0, and its item leaves the bus). The host also leaves the bus and comes up again, as a shell does when it restarts: the icon takes
  its place with the new host. Then the application runs where no host has come up yet, and a host that comes up
  after the window has closed takes the icon (`tray-late`).
- **The shell** by a real GNOME Shell. `vfxtool gnome-session` runs a command inside Ubuntu's GNOME Shell 50
  without a screen (mutter serves Wayland without a GPU) with the AppIndicator extension enabled, in the container
  of `shared/sandbox/gnome.Dockerfile`, and `vfxtool e2e-run tray-gnome`, which the `tray-gnome` job runs, is the
  scenario against it: the application closes its window, and the shell puts an indicator for it in its panel,
  makes the menu of it (what it makes is read with `org.gnome.Shell.Eval`, which the shell serves in unsafe mode),
  chooses *Open vfox+* and *Quit vfox+* as the user does, by having the extension send
  the event of the click, and the application does what they say. The shell hides the icon when the window comes
  back. Each time the window closes, the panel shows the one icon of the application, and the indicator of the
  appearance before is gone. The shell drops the icon when the application ends, and is still up after it all.
- **Windows** by the `run-windows` job, which runs `vfxtool e2e-run fake`, `vfxtool e2e-run python`, `vfxtool e2e-run plugins` and `vfxtool e2e-run tray` on Windows
  Server 2025 (x64) and Windows 11 on ARM with the end-to-end build for Windows, on the desktop of the runner
  (`explorer.exe` runs there, with its taskbar). The window comes back and the application ends as the control
  file of the end-to-end build asks, since a click on an icon of the taskbar is not for a program to make. The
  place of the icon is asked of the desktop by the application (`Tray.Bounds` of mygo, which is
  `Shell_NotifyIconGetRect`), and the application writes the answer to its log, for each icon that it makes:
  on Windows Server 2025 the icon gets a place in the notification area, both times that it is made.
  Whether a desktop can say where an icon is is found out by a plain icon that the scenario adds itself, with
  `Shell_NotifyIconW` and the structures that every program uses (`tray_windows_probe.go`), and the application's
  icon is judged against it. On the runner for Windows 11 on ARM the shell takes no icon of any program (the
  call refuses even the plain one, with `explorer.exe` and its taskbar on the same desktop, session and user as
  the test), so there the place of the icon is not checked: the scenario says so in a note and checks what it
  can, the window and the application. The first line of the scenario says which Windows it runs on.

The control file is `VFOX_PLUS_E2E_CONTROL` of the end-to-end build: the tool writes `close`, `show` or `quit`
into it, and the application does what the user does with the close button and with the two entries of the
menu, and removes it. The automation plugin of mygo has no way to close a window, and Windows has no signal to
send for it.

### The servers and the phone app

The server for other devices (package `mygo/pair`) serves one-time links and expiring
sessions. A paired device gets the API of the server: installed SDKs with
install/use/uninstall, the plugin registry with add/update/remove, tasks with live
progress and logs over server-sent events, and the settings. The server serves no
page: the interface is the gateway's (see below). The HTTP surface that the interface
uses is specified in [the remote protocol](remote-protocol.md).

The phone app (`mygo/phone`) is a native client of the same API, and it has no page of
its own. It is a mygo application for Android, whose screens are built from the components
of `ui/kit` in the theme of the desktop application (seed colour `#F28C1B`). It pairs with a
computer through the pairing link of the computer's settings, after the person has compared
the certificate fingerprint on both screens, and then drives the vfox-plus instance on that
computer. The [remote protocol](remote-protocol.md#the-phone-app) specifies how it pairs,
keeps its session and makes its calls. Its packages are `remote` (the client of the API),
`pairing` (the link and the fingerprint), `store` (the saved computer and its session),
`app` (the connection and the data that the screens show), `screens` (the interface) and `i18n` (its
texts, in English and Simplified Chinese).

The web interface follows the [design system](design-system.md) (seed colour, shapes, motion)
with inlined assets, the favicon among them, because the gateway serves a single
embedded page with no external requests. The gateway serves a web app manifest at
`/manifest.webmanifest`, which lets Chromium browsers install the page as an application
with the same icon.

### The gateway

The Docker image (`mygo/Dockerfile`) is a second client of the remote server, next to the phone app,
and not an instance of the application. Its program is `mygo/cmd/vfox-plus-gateway`, which takes no
arguments, and its package is `mygo/gateway`. It uses `mygo/pair` for the certificates and their
fingerprints and nothing of the window, the toolkit or vfox, so it builds without cgo into one static
binary of about 10 MB, and the image is that binary on `scratch` with the certificates of the
authorities and a home directory for the user 10001. A person who wants to reach the interface of a
vfox-plus through an address of their choice (a container host, say) pairs the gateway with it.

```mermaid
---
config:
  theme: base
  themeVariables:
    fontFamily: "system-ui, -apple-system, 'Segoe UI', 'Noto Sans', 'Noto Sans CJK SC', 'PingFang SC', 'Microsoft YaHei', sans-serif"
    lineColor: "#7C79A8"
    primaryColor: "#FFE9D0"
    primaryBorderColor: "#F28C1B"
    primaryTextColor: "#3B2200"
    clusterBkg: "#F4F2FF"
    clusterBorder: "#B9B3F5"
    titleColor: "#1E1470"
    edgeLabelBackground: "#FFFFFF"
  flowchart:
    curve: basis
    wrappingWidth: 320
    subGraphTitleMargin:
      top: 10
      bottom: 8
---
flowchart LR
    accTitle: The two pairings of the gateway
    accDescr: A browser pairs with the gateway over HTTPS with the certificate of the gateway, and holds the cookie vfox-plus-gateway. The gateway pairs with the remote server of an instance over HTTPS, with the certificate that a person compared as the only root, and holds the cookie vfox-plus-session. The gateway serves pages of its own and the page of the interface, and forwards the API of the instance.
    b(["<b>Browser</b>"]) -->|"HTTPS, the certificate of the gateway<br/>cookie <code>vfox-plus-gateway</code>"| g("<b>gateway</b><br/>its pages and the interface,<br/>and a reverse proxy")
    g -->|"HTTPS, the certificate that<br/>a person compared is the root<br/>cookie <code>vfox-plus-session</code>"| r("<b>Remote server</b><br/>of an instance")

    classDef own fill:#FFE9D0,stroke:#F28C1B,color:#3B2200,stroke-width:1.5px,rx:12,ry:12
    classDef client fill:#17123F,stroke:#17123F,color:#FFFFFF,stroke-width:1.5px
    class g,r own
    class b client
    linkStyle default stroke-width:2px
```

- **Two pairings, as the protocol has them.** A browser pairs with the gateway with a one-time link
  (`/auth/connect/<token>`, five minutes, printed when the gateway starts) and holds a session of its
  own. Its cookie is `vfox-plus-gateway` and not `vfox-plus-session`: cookies belong to a host and
  not to a port, so the cookie of a gateway and that of an instance on the same host would be one. The
  gateway pairs with an instance as the phone app does: a person pastes a pairing link of the instance
  on the page of the gateway, the gateway looks at the certificate (`certificateOf`), and the session
  cookie it gets is the gateway's. A certificate that the roots of the system vouch for is trusted;
  the one that the application makes for itself is shown as a fingerprint to compare with the settings
  of the application, and trusted, and pinned, only when the person says that they are the same. No
  connection ever skips the verification of a certificate (`InsecureSkipVerify` is not used): the one
  that is looked at is learned from the error of a connection that is verified and fails, which has the
  certificate that was presented, and the one that is pinned is kept (in the state of the gateway) and is
  the only root of the connections to that instance, so that it is verified as any certificate is, its
  dates and its use included, for a name that it has (the application names the addresses of its computer
  in it, and the gateway may reach the computer by another). The certificate that was shown is the one
  that is trusted: it is looked at again when the person agrees, and a different one is refused. A
  certificate that changes later is not served with the session of the gateway, and is asked about again
  with a warning. Plain HTTP is for loopback addresses only, and only the end-to-end build serves it, for the tools. The address
  in the pasted link is checked for its form (`hostPattern`, `checkAddress`): a host name or an IP address
  and a port from 1 to 65535, which the numbers that a resolver reads as addresses of forms of their own
  (`127.1`, `2130706433`, `0x7f.1`) are not, nor are characters that a host name has no use for. That is
  all that is said of the address. Which hosts a person may name is not restricted, since the instance may
  be anywhere, and the people who are paired with the gateway are trusted with that (the user guide says
  so); a list of the targets that the person who runs the gateway authorizes would restrict it, and the
  gateway has none.
- **What the gateway serves, and what is the instance's.** The page `/`, `/auth/connect/`, `/api/token`,
  the forms under `/gateway/`, the page of the interface at `/app` and its manifest at `/manifest.webmanifest`
  are the gateway's (see [the remote protocol](remote-protocol.md#the-gateway)). The instance serves no page.
  The routes of `/api/*` are the instance's, forwarded by `httputil.ReverseProxy` with the session of the
  gateway. The page calls them, and it is built from the same sources as the gateway, so a gateway and an
  instance of different versions may disagree about the routes. The events are flushed as they come. The proxy takes out of the request what is the browser's
  and the gateway's and not the instance's (the cookies, `Origin`, `Referer`, `Authorization`,
  `Forwarded`, `X-Forwarded-*`, `X-Real-Ip` and `Sec-Fetch-*`: the instance refuses a change whose origin
  names another host, and the gateway has checked the origin against its own, with
  `http.CrossOriginProtection`, before it forwards), and the `Set-Cookie` of the answers.
- **Staying paired.** A session of an instance lasts 24 hours and ends with the instance. `keepPaired`
  renews it when the gateway starts and every six hours, with `GET /api/token` (a paired device may mint
  a link for a second one) and the pairing with that link; an instance that cannot be reached is tried
  again after five minutes and the session is kept, since the instance may be back before it ends; a `401`
  of the instance marks the session as ended (`invalidate`), and the page of the gateway asks for a new
  link. A request finishes with the instance and the session it began with, even if the gateway is paired
  again meanwhile.
- **What it remembers.** `gateway.json` (mode `0600`: it holds the session at the instance, and the
  certificate of the instance that a person compared) and the
  certificate of the gateway, `serve-cert.pem` and `serve-key.pem` made by `pair.EnsureServerCert`, or
  `cert.pem` and `key.pem` that a person puts there, in `vfox-plus-gateway` of the configuration
  directory of the user (a volume in the image). The sessions of the browsers are not remembered: a
  gateway that starts again prints a new link.
- **Stopping.** The events of the page never end, so a browser with the interface open would keep
  `docker stop` waiting for the whole grace period: the gateway lets the requests that are on their way
  finish for one second, and ends with the code 0.
- **What CodeQL says of it.** The pairing of the gateway makes a request to an address that a person typed,
  which `go/request-forgery` reports. It is not removed by a check on the value (the gateway is for that),
  and the check of its form above is what the query takes as validation: it accepts any match of a regular
  expression, whatever the expression says. It does not make the gateway safe from a person who is paired
  with it, and nobody should read it so.
- **Tests.** The package tests run the gateway against the real servers of `mygo/pair`, in plain HTTP and
  in HTTPS with the certificate that the application makes. `vfxtool gateway-check` runs the image, or the
  program, against the application itself (see [the implementation guide](implementation-mygo.md)).
