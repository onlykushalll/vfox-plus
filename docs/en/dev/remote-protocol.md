# Remote protocol

> [简体中文](../../zh-CN/dev/remote-protocol.md)

This document specifies the HTTP surface of the server for other devices
(`mygo/pair`, run by the application when its settings say so): the contract that the Docker
gateway (`mygo/gateway`) and the phone app (`mygo/phone`) program against. The server serves
the API only. The web interface is a single page that the gateway serves (see
[the web interface](#web-interface)). The implementation is `mygo/pair/pair.go` (`Server`),
`host.go` (`Host`), `web.go` and `webapi.go`.

## Concepts

- A **pairing link** is a one-time URL `/auth/connect/<token>`. Tokens work
  once and expire after 5 minutes. Opening one pairs the browser: the server
  answers `204 No Content` with `Set-Cookie: vfox-plus-session=<session>` (`Secure`,
  `HttpOnly`, `SameSite=Lax`) and no redirect, since it serves no page to go on to (see
  [the web interface](#web-interface)). The application makes the links:
  *Pair a phone* in its settings, for the devices of the network, which copy the link to the
  gateway or scan its code.
- A **session** cookie authenticates every route except `/auth/connect/*`. The sessions of the
  server for other devices expire after 24 hours. Expired sessions answer 401 and must pair again.
- State-changing routes additionally refuse the cross-origin requests of
  browsers, with the cross-origin protection of `net/http`: a request whose
  `Sec-Fetch-Site` is not `same-origin` (or `none`), or, without that header,
  whose `Origin` names another host than the one asked, answers 403. Requests with
  neither header (like curl) are allowed through with the session cookie.
- The **remote server** is the one server of the builds that are released (the end-to-end
  build also starts a loopback server for the tools), and it shares the application state with
  nothing else (see [the architecture](architecture.md#remote-front-ends)). It listens on
  `0.0.0.0` on the port of the setting `webPort` (8369 by default), over HTTPS only, while
  `webRemote` is on. Turning the setting off closes the server and every connection it holds;
  the sessions end with it. Pairing does not survive a restart of the application.
- The web interface can read and change how other devices connect and whether the
  application stays up without its window, and can quit the application (`/api/web`,
  `/api/quit`).

## Pairing

| Method and path | Auth | Meaning |
| --- | --- | --- |
| `GET /auth/connect/<token>` | token | Consume the token, set the session cookie, answer `204 No Content`. Invalid, reused or expired tokens answer 403. |
| `GET /api/token` | session | Mint another one-time pairing link for a second browser: `{url}` rendered with the caller's host. |

The pairing code of the settings is the pairing link of the remote server, with an
address of the computer on a network in it (`Host.RemoteLink`), as a QR code
(`mygo/pair.QRMatrix`; the page of the web interface gets it as an SVG from
`POST /api/web/pairing`), so that the phone app reads it from a photo or a picture instead of typing.
Other devices are off by default: the settings ask for a confirmation before they
open the computer to the network.

## Web interface

The server serves no page: the web interface is a single embedded page, with no
external requests and all assets inlined, and the gateway serves it at `GET /app`
(see [the gateway](#the-gateway)). It follows the [design system](design-system.md)
(seed colour, shapes, motion) with inlined SVG icons, takes the colours of the application
(the [theme](#theme)), and calls the routes of this document. This server answers `404` for `/`, `/app` and `/manifest.webmanifest`.

The web app manifest of the page is the gateway's too: `GET /manifest.webmanifest` on
the gateway (no session) serves `application/manifest+json`, `Cache-Control: no-cache`:
`name` and `short_name` `vfox+`, `id` and `start_url` `/app`, `scope` `/`, `display`
`standalone`, the colours of the page, and one icon, the favicon as an SVG data URI of
the size `any`. Chromium browsers offer to install the web interface as an application
with it. It needs no session because it names only the application and its start page,
and because a browser may process a manifest without the page that links it (the
specification mentions installing from a sync service), and so without the session cookie.

## Environments

vfox runs on the computer and in the [environments](environments.md) that it reaches: distributions
of WSL, development containers and the [SSH hosts](environments.md#ssh-hosts) that a person added in
the desktop application. These routes list SSH hosts and connect to them; only the desktop
application adds, edits and removes them. The routes about vfox below are those of the computer. Every
other environment has them under `/api/environments/<id>/`, with its ID URL-encoded.

| Method and path | Meaning |
| --- | --- |
| `GET /api/environments` | The environments, the computer first, then those that the last [discovery](environments.md#discovery) found, then the SSH hosts: `{environments, discovering}`. |
| `POST /api/environments/refresh` | Look for them again (same-origin) and answer the list; `504` when that takes more than two minutes. A vfox that did not work, of the computer too, is checked again, in the background. |
| `POST /api/environments/<id>/start` | Start an environment that does not run, or connect to an SSH host (same-origin), and answer the list once it runs. A failure answers `502` with `{"error": "…"}`; the computer and an unknown ID `404`. |
| `/api/environments/<id>/inventory`, `…/sdks/<name>/…`, `…/projects`, `…/projects/install`, `…/scene`, `…/system`, `…/shells`, `…/doctor`, `…/tasks`, `…/tasks/…`, `…/plugins`, `…/settings`, `…/config` | The route of that name below, of the environment. An unknown ID answers `404`. |

When `start` connects to an SSH host that asks for a password, passphrase or
keyboard-interactive response, yes or no, or to touch a security key, the desktop
shows a native prompt and the request waits for it (up to two minutes). If lightweight mode closed the window,
the desktop opens it to show the prompt. The answer is entered on the computer,
not sent in this HTTP request or saved. The same applies to the web interface and
phone app; cancelling the prompt makes the start fail. A connected host whose
[shared connection](environments.md#sharing-a-connection) was lost may ask again
when a request needs it, which waits for the answer likewise.

An environment is
`{id, kind, name, detail?, project?, running, starting?, vfox?, failure?}`, such as
`{"id": "wsl:Ubuntu", "kind": "wsl", "name": "Ubuntu", "running": true, "vfox": {…}}`: `kind` is
`local`, `wsl`, `container` or `ssh`; the computer has an empty `name`, which a client calls *This
computer*; `detail` is the image of a container, after the distribution whose Docker runs it, or the
destination of an SSH host, with its port; `project` is the folder of its project; `running` of an
SSH host says that it is connected, and `starting` that it is being connected to; and `vfox`, as in
the [inventory](#inventory), is there once something asked for the vfox of the environment.

`failure`, `{reason, command?, message?}`, is why the computer cannot reach an SSH host: why the
latest connection to it failed while it is not connected, or why vfox could not be checked there
since. `reason` is a [failure of SSH](environments.md#connecting) (`authentication`,
`unknownHostKey`, `changedHostKey`, `unreachable`, `unsupported`, `noClient` or `failed`; a client
takes one that it does not know as `failed`), `command` connects to the host in a terminal of the
computer, and `message` is what ssh, or the host, said. The `error` of a failed start of an SSH host
says the same in English, for a client that does not know `failure`.

The inventory of another environment connects to it first. One that cannot run vfox, because it does
not run, has no vfox or one that does not work, answers empty sections with `complete: true`, and
`vfox` says why. Where vfox is [outdated](environments.md#vfox-in-an-environment), on the computer
too, `POST …/tasks` and `POST …/plugins` answer `400` with the reason, and the other requests that
need what it lacks answer its error as any vfox failure (`502`).

## Inventory

`GET /api/inventory` (session) answers the installed SDKs, the
registry and the vfox configuration in one fetch. Each section carries its
own loading and error state, like the desktop interface. What was loaded is
kept; `?refresh=installed` and `?refresh=registry`, which the refresh buttons
of the interfaces ask for, one or both, load that section again before they
answer:

```json
{
  "vfox": {"availability": "unknown|checking|ready|outdated|notFound|broken|stopped", "version": "1.1.0", "error": "",
    "activations": [{"shell": "bash", "name": "Bash", "kind": "startup", "file": "~/.bashrc", "command": "eval \"$(vfox activate bash)\""}]},
  "installed": {"loading": false, "value": [{"Name": "nodejs", "Versions": ["24.11.1"], "Current": "24.11.1", "HasCurrent": true,
    "Marks": {"24.11.1": {"Aliases": ["lts"]}}}]},
  "registry": {"loading": false, "value": [{"Name": "nodejs", "Homepage": "https://…", "Official": true}]},
  "config": {"loading": false, "value": [{"Key": "proxy.enable", "Value": "false"}]},
  "complete": true
}
```

Field names follow the Go models (`core.InstalledSdk`, `core.AvailablePlugin`,
`core.ConfigEntry`). `Marks` says what `vfox list` says about a version besides its name, left out
where it says nothing: `LinkedTo`, the folder that a linked version points to, `CopyOf`, the version
that a copy holds, and `Aliases`. A configuration entry that holds a list or a table, such as
`diagnostics.ignore`, `path.preserve` or `aliases`, has `"List": true` (left out otherwise): vfox
cannot set it, so that a client offers to reset it only. `complete` reports whether all three sections finished
within the load timeout (2 minutes). A section that failed to load, such as the
registry while the machine is offline, is not tried again for 3 seconds, so that a
request within that time answers the same failure. `activations` are the ways to
[activate vfox](vfox-cli-contract.md#activating-a-shell) in the shells of the
computer that runs it, the shell of its user first (`vfox.Activation`): `kind`
is `startup` (the command goes into `file`), `once` (run it once) or `script`
(the command shows the directory that the script at `url` goes into).

## SDK detail

| Method and path | Meaning |
| --- | --- |
| `GET /api/sdks/<name>/info` | Plugin metadata (`core.PluginInfo`): `{Name, Version, Homepage, InstallPath, Description}`. Unknown plugins answer 404; vfox failures answer 502. |
| `GET /api/sdks/<name>/versions[?search=<value>]` | Installable versions (`core.AvailableVersion[]`): `{Version, Note, HasNote, Additions: [{Name, Version}], Installed}`. Without `search` the plugin lists the choice that the user made (what `PUT .../search` kept; the default of the plugin when none was made). `search` is the value of a choice of the plugin's [profile](#plugin-profiles) (for `java` the short name of a distribution, or `all`) and becomes the argument of `vfox search` for this request only; an unknown value, and any value for a plugin without such a choice, answer 400. For a plugin with a profile each version also has `parts` (the name taken apart: `{version, source: {value, name: {en, zh}}, flavors}`) and `facets` (`{<facet id>: [values]}`, left out when empty), so that the page needs no rules of its own. Searches may take seconds; timeouts answer 504. |
| `GET /api/sdks/<name>/profile` | The profile of the plugin, see below. Plugins without one answer 404. |
| `PUT /api/sdks/<name>/search` | Choose what the plugin lists: `{value}`, the value of a choice of its profile; the default of the plugin is a choice too, and an empty value means it. The application keeps the choice in the settings, so that it is what the plugin lists from now on, in every interface and after a restart. Answers `{value}`, the choice now. An unknown value and a body without a value answer 400, a plugin whose search takes no argument (and one without a profile) 404. |
| `GET /api/sdks/<name>/aliases` | Version aliases (`vfox.VersionAlias[]`): `{sdk, alias, target, display}`. Timeouts answer 504. |
| `GET /api/sdks/<name>/detect` | The installs of the machine that the plugin finds and vfox does not know yet, without linking any (see [the CLI contract](vfox-cli-contract.md#sdks-on-the-machine)): `[{version, path, note?}]`. A plugin that cannot look answers 404; vfox failures 502, with `{"error": "…"}`. It looks anew each time, and [the SDKs of the system](#sdks-of-the-system) keep what it finds. Linking one is the task `link` with its `version` and `path`. |
| `PUT /api/sdks/<name>/variables` | Set one environment variable that the profile lists: `{key, value}`, an empty value takes it away. A variable the plugin does not read, a value it does not take and a body without a key answer 400 with the reason, a plugin without a profile 404. The value joins the extra environment of the settings. A client shows a value that is among the variable's `unvetted` ones and asks before it sends it. |

### Plugin profiles

`GET /api/sdks/<name>/profile` answers what the application knows about the plugin
(see [plugin profiles](profiles.md); the profile is looked up and its parts are
inferred as [the architecture](architecture.md#plugin-profiles) says). Every
text comes in both languages, `{"en": …, "zh": …}` (`zh` is left out where it would repeat
`en`), so that the page chooses by its own language setting:

```json
{
  "plugin": "java",
  "search": {"label": {"en": "Distribution", "zh": "发行版"}, "default": "open", "current": "tem",
             "choices": [{"value": "tem", "name": {"en": "Temurin"}, "maker": {"en": "Eclipse Adoptium"}, "aliases": ["temurin"], "popular": true}]},
  "shorthands": [{"name": "21-tem", "meaning": {"en": "The newest Temurin 21", "zh": "最新的 Temurin 21"}}],
  "variables": [{"key": "VFOX_JAVA_GITHUB_MIRROR", "label": {"en": "GitHub mirror"}, "help": {"en": "…"},
                 "kind": "url", "presets": [{"value": "https://gh-proxy.org/", "name": {"en": "gh-proxy"}}], "example": "https://gh-proxy.org/", "value": ""}],
  "legacyFiles": [".sdkmanrc"], "legacyStrategy": false,
  "facets": [{"id": "support", "label": {"en": "Support"}, "values": ["LTS"]}],
  "guide": {"en": "…"}, "tips": [{"en": "…"}], "docs": [{"title": {"en": "Versions and names"}, "url": {"en": "https://…"}}],
  "capabilities": {"detect": true},
  "installed": {"21.0.12.1+1-tem": {"version": "21.0.12.1+1", "source": {"value": "tem", "name": {"en": "Temurin"}}, "flavors": []}}
}
```

`variables[].value` is what vfox runs with now, and `installed` takes the names of the
installed versions apart. `search.current` is the value of the choice that the plugin lists.
A variable's `kind` is `url`, `choice`, `toggle` (with `on` and `off`, where an empty `off`
takes the variable away) or `text`, and `unvetted` lists the values that come from a profile
that the application did not ship. `capabilities.detect` is false for a plugin that cannot
find installs on the machine, for which a client does not look for them (`detect`) and does not offer
`linkDetect`; a client takes a missing `capabilities` as true. A newer client ignores the `naming` that older applications send.

A plugin that was added under an alias (`vfox add --alias coffee java`) is named by the
alias in every path of `/api/sdks/<name>/…`, and has the profile of the plugin it was made
from: the server asks `vfox info` which plugin it is. The choice of its search is kept under
the alias.

## Tasks

Task life cycle:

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
    accTitle: Task life cycle
    accDescr: A task is queued, runs, and ends as succeeded, failed or cancelled; a queued task can also be cancelled.
    direction LR
    [*] --> queued: POST /api/tasks
    queued --> running: its turn
    queued --> cancelled: cancel
    running --> succeeded: exit code 0
    running --> failed: cannot start, or<br/>exit code ≠ 0
    running --> cancelled: cancel, the<br/>process is killed
    succeeded --> [*]
    failed --> [*]
    cancelled --> [*]

    classDef wait fill:#E4E0FF,stroke:#5A4BE8,color:#1E1470,stroke-width:1.5px
    classDef busy fill:#FFE9D0,stroke:#F28C1B,color:#3B2200,stroke-width:1.5px
    classDef good fill:#D9F2EA,stroke:#13836B,color:#06332A,stroke-width:1.5px
    classDef bad fill:#FFDAD6,stroke:#BA1A1A,color:#410002,stroke-width:1.5px
    classDef stop fill:#ECEBF3,stroke:#8E8BA8,color:#2B2840,stroke-width:1.5px
    class queued wait
    class running busy
    class succeeded good
    class failed bad
    class cancelled stop
```

One state-changing command runs at a time in each environment; the rest queue,
and different environments run side by side. The queue is per process, and every
task additionally holds a cross-process file lock of its environment next to the
settings (`tasks.lock` for the computer, `tasks-<hash>.lock` for another) while
its vfox process runs, so the applications of two users on one vfox data directory
still serialize mutations.

| Method and path | Meaning |
| --- | --- |
| `GET /api/tasks` | List the tasks of the environment, newest first, with the newest 50 log lines each. An installation has `stage`, as in the [scene](#scene). `?environment=all`, on the route of the computer, lists those of every environment. |
| `POST /api/tasks` | Start a task in the environment: `{operation, sdk?, version?, scope?, source?, alias?, path?, force?, yes?, use?, reinstall?}`. Answers 201 with the task. |
| `GET /api/tasks/<id>` | One task with the newest 500 log lines. The route of the computer, as the three below it, takes a task of any environment; that of another environment only its own. |
| `GET /api/tasks/<id>/log` | The retained full log of a failed task as plain text (404 when none was kept). |
| `POST /api/tasks/<id>/cancel` | Cancel a queued or running task. |
| `POST /api/tasks/<id>/retry` | Run a finished task again. |
| `DELETE /api/tasks/finished` | Forget the finished tasks of the environment, with `?environment=all` on the route of the computer those of every environment: `{cleared: true}`. |

A task names its `environment` by ID (`local` for the computer). It carries `hasFullLog` when its complete output was kept on disk. The
queue spills every running task to per-task files under the OS user cache
(`vfox-plus/tasks`), capped per file and pruned to the newest 20; only
failed tasks keep theirs, successful and cancelled ones delete theirs, and a
forgotten finished task deletes its file with it. A task looks like this:

```json
{"id": 3, "environment": "local", "operation": "install", "sdk": "nodejs", "version": "24.11.1",
 "commandLine": "vfox install --yes nodejs@24.11.1", "status": "running",
 "progress": 0.42, "createdAt": "…", "startedAt": "…",
 "log": ["…"], "droppedLines": 0}
```

A task that works in the folder of a project, such as a use or an unuse in the project scope, has
`path`, that folder. A task of `aliasSet` or `aliasUnset` also has `alias`, the alias that it names, which the
title of the task says.

Operations: `install` (sdk + version, optional `use` to switch after installing and `reinstall` for a fresh copy), `uninstall` (sdk + version), `use`
(sdk + version, the `global` scope, or the `project` scope with the `path` of a [listed project](#projects)), `unuse`
(sdk, the `global` scope, which is also the scope of a request that names none, or the `project` scope with the `path`
of a listed project; a request cannot name another directory of the machine that runs vfox), `add` (the name of a
plugin of the registry, or a remote URL, as `source`, + optional `alias`; local paths are rejected), `remove` (sdk),
`update` (sdk, or empty for `--all`), `link` (sdk + version + `path`, optional `force`),
`linkDetect` (sdk, optional `yes`), `aliasSet` (sdk + alias + version),
`aliasUnset` (sdk + alias), `doctorAdopt` (optional sdk + version), `addAndLink` (the name of a plugin of the registry
as `source`, and `links`, up to 100 of `{version, path}`: it adds the plugin and, once vfox has, links each folder as
the version, or as the next of `<version>-system`, `<version>-system-2`, … that vfox can take; the answer is the task
that adds, and the links are tasks of their own. Asked again while the plugin is added, it answers the same task,
and the folders of every request are linked). Unknown operations and missing fields answer 400.

The application checks the name of a `link` first, which blocks while vfox answers: a name that vfox does not take
(`latest`, or other characters than letters, digits, `.`, `_`, `+` and `-`), one that an alias of the plugin has
(vfox 1.1.0 would link it and break the alias), one of an installed version, and one of a linked version without
`force` answer 400 with the reason, in English. `linkDetect` with `yes` links all that is found without that check:
a client links the finds one by one with `link`.

## SDKs of the system

`GET /api/system` (session) answers what the environment has besides the versions that vfox installed: what each
added plugin finds (`vfox link --detect`, which links nothing) and the plugins that could be added, because
commands of their SDKs are on the PATH of the environment (`mygo/state/system.go`). It waits for vfox to be checked as the other routes do, but not for the looks, which may take long: it
starts, in the background, those that are needed and answers what is known now. The [events](#events) say `system`
when more is known, and the client reads the answer again. `?refresh=true` looks for everything again, such as when
the person asks to: a client sends it once, and reads without it afterwards.

```json
{"vfox": {"availability": "ready", "version": "1.1.0", "activations": []}, "scanning": true,
 "plugins": [
  {"plugin": "java", "state": "done", "checkedAt": "2026-11-30T09:00:00Z",
   "found": [{"version": "21.0.4-ms", "path": "/opt/jdk-21", "note": "Microsoft JDK (LTS)"}],
   "skipped": [{"version": "17.0.12", "reason": "linked", "path": "/opt/jdk-17", "existing": "17-system",
                "message": "17.0.12: /opt/jdk-17 is already linked as 17-system"}]},
  {"plugin": "golang", "state": "failed", "reason": "brokenOnWindows", "error": "…", "checkedAt": "…",
   "found": [], "skipped": []},
  {"plugin": "mvn2", "state": "unsupported", "found": [], "skipped": [], "checkedAt": "…"},
  {"plugin": "nodejs", "state": "running", "found": [], "skipped": []}],
 "suggestions": [{"plugin": "python", "commands": [{"name": "python3", "path": "/usr/bin/python3"}]}],
 "outside": [
  {"plugin": "golang", "added": false, "commands": [], "installs": [
    {"version": "1.23.4", "name": "1.23.4", "path": "/usr/local/go", "sources": [{"id": "golang-org", "name": "go.dev"}]}]},
  {"plugin": "nodejs", "added": true, "commands": [], "installs": [
    {"version": "18.20.4", "name": "18.20.4", "path": "/home/u/.nvm/versions/node/v18.20.4",
     "sources": [{"id": "nvm", "name": "nvm"}], "note": "installed by nvm"},
    {"version": "18.19.1", "path": "/usr", "sources": [{"id": "apt", "name": "apt"}], "shared": true}]},
  {"plugin": "python", "added": false, "installs": [], "commands": [{"name": "python3", "path": "/usr/bin/python3"}]}]}
```

- `vfox` is as in the [inventory](#inventory). Nothing is looked for unless `availability` is `ready` (an
  [outdated](environments.md#vfox-in-an-environment) vfox is never asked, and an environment that is stopped is not
  started), and `plugins` and `suggestions` are then empty.
- `scanning` is true while looks run or wait. A few plugins look at once.
- `error` says why the added plugins are not known, such as a failure of `vfox list`.
- `plugins` are the added plugins, in the order of the inventory. A `state` is `pending` (waiting), `running`,
  `done`, `unsupported` (the plugin cannot look: its SDKs are linked by hand) or `failed`. While a plugin looks
  again, `found`, `skipped`, `error` and `reason` are those of the look before. `reason` is `brokenOnWindows` where
  vfox 1.1.0 cannot run the detection of the plugin on Windows (java and golang): a client says so and offers to
  link the folder by hand.
- `found` are the installs that vfox can link, `skipped` those that vfox leaves out, with `reason` `installed` (a
  version of that name is installed), `linked` (its folder is linked as `existing`, with its `path`), `alias` (an
  alias of the name names `existing`) or `other`, and `message`, which is vfox's sentence.
- `suggestions` are plugins that are not added although commands that their [profile](profiles.md) names are on
  the PATH, with each command and where it is; a plugin that was added under an alias counts as added once its
  files were read. Adding one is the task `add` with the name as `source`. They are found by looking at the files of
  the PATH, in one script run in another environment.
- `outside` puts together, by SDK and in the order of their names, the installs that vfox does not know and could
  link: those that the plugins find (`found`) and those where the [profiles](profiles.md#installs) say other tools
  install them (see [SDKs on the machine](vfox-cli-contract.md#sdks-on-the-machine)), and the commands of the plugins
  that are not added. `plugin` is the name that an added plugin has, or the one that `addAndLink` takes where `added`
  is false. An install has `version` (left out where nothing says it), `path`, `sources` (each with an `id` and the
  `name` that is the same in every language, but for `system`, `manual`, `installer` and `vfox` (the plugin alone),
  which a client names in its language), `note` and either `name`, the version name that linking it proposes, or
  `shared`: its folder holds other programs besides the SDK, which a client does not offer to link. A computer with
  an older vfox+ leaves `outside` out; a client then shows `found` and `suggestions`.

The application keeps what it found until something changes it: a task that changes versions or plugins marks the
plugins that it touched as out of date, and the next request looks with them again; a change of the vfox executable,
of its configuration or of the settings of the environment forgets everything.

## Shells

`GET /api/shells` (session) answers the shells of the environment, whether vfox is activated in each and those that
it lacks, as the application finds them (see [finding shells](vfox-cli-contract.md#finding-shells),
[shells that are not installed](vfox-cli-contract.md#shells-that-are-not-installed) and
[activation state](vfox-cli-contract.md#activation-state)). The route only reads: the application alone activates
vfox in a shell, on its own machine, once the person agrees, so another device shows how to activate one and copies
the command. As the [SDKs of the system](#sdks-of-the-system), it does not wait for the look: it starts one when
nothing is known, and answers what is known now; the [events](#events) say `shells` when that changes.
`?refresh=true` looks again.

```json
{"vfox": {"availability": "ready", "version": "1.1.0", "activations": []}, "loading": false, "loaded": true,
 "shells": [
  {"id": "pwsh:c:\\program files\\powershell\\7\\pwsh.exe", "family": "pwsh", "name": "PowerShell 7",
   "path": "C:\\Program Files\\PowerShell\\7\\pwsh.exe", "version": "7.5.4", "default": true, "vfoxShell": "pwsh",
   "kind": "startup", "file": "C:\\Users\\u\\Documents\\PowerShell\\Microsoft.PowerShell_profile.ps1",
   "command": "Invoke-Expression \"$(vfox activate pwsh)\"", "state": "active",
   "activatedIn": "C:\\Users\\u\\Documents\\PowerShell\\Microsoft.PowerShell_profile.ps1"},
  {"id": "wsl:Ubuntu", "family": "wsl", "name": "Ubuntu", "state": "unknown", "environment": "wsl:Ubuntu"}],
 "available": [
  {"id": "clink", "name": "Clink", "url": "https://chrisant996.github.io/clink/",
   "commands": ["winget install --id chrisant996.Clink -e"],
   "notes": [{"kind": "minimumVersion", "value": "1.3.10"}]}]}
```

- `vfox` is as in the [inventory](#inventory). The shells of another environment than the computer are looked for
  only while its vfox answers; the computer's are looked for whatever its vfox.
- `loading` is true while a look runs, and `loaded` once one found the shells; `error` says why the latest look failed,
  while `shells` and `available` keep what was found before.
- `available` lists what vfox works with and the environment lacks, a list of its own so that a client that knows
  nothing of it shows nothing new; an older application answers none. An item is `{id, name, url, commands?, notes?}`:
  `id` is `bash`, `zsh`, `fish`, `pwsh`, `nushell`, `gitBash` or `clink` (Windows only, for a Command Prompt without
  Clink), `url` its official page, which a client opens on its own device (only as an `http` or `https` address),
  and `commands` what installs it with the package manager of the environment, none where only the page says how. Its
  notes are of the kinds `minimumVersion` (vfox works with `value` or newer), `communityPackage` (the package may be
  older) and `microsoftRepository` (the packages are in the repository of Microsoft, which the page adds).
- A shell is `{id, family, name, path?, version?, default?, vfoxShell?, kind?, file?, command?, url?, state,
  activatedIn?, notes?, environment?}`: `family` is `pwsh`, `windowsPowerShell`, `cmd`, `gitBash`, `bash`,
  `zsh`, `fish`, `nushell` or `wsl`; `state` is one of the [activation states](vfox-cli-contract.md#activation-state);
  `kind`, `file`, `command` and `url` say how to activate it, as an activation of the [inventory](#inventory) does;
  `activatedIn` is the file that activates vfox, also where the shell does not read it; a distribution of WSL names its
  `environment`.
- A note is `{kind, file?, command?, value?}`, with `kind` `executionPolicy`, `loginFile`, `mintty`, `globalOnly`,
  `clinkNotStarted`, `scriptMissing`, `unreadable` or `zdotdir`; the client says it in its language. The kinds
  `executionPolicy`, `loginFile`, `clinkNotStarted` and `scriptMissing` keep an activation from taking effect.

## Installing vfox

`GET /api/vfox/installer` (session) answers where [installing vfox](vfox-cli-contract.md#installing-vfox) in the
environment stands, after having started, in the background, to look for the latest release where nothing is planned;
`?refresh=true` looks again, and alone looks past a failure, which every other `GET` answers, so that a client that
reads again after each event is told of it. `POST /api/vfox/installer` (session, same origin) with
`{"version": "1.1.0"}` installs the release that was planned, which must be that version (409 otherwise), and answers
202. Neither waits: the [events](#events) say `installer` as it goes. A computer with an older vfox+ answers 404,
which `HEAD`, answered 405 otherwise, tells without starting anything.

```json
{"vfox": {"availability": "notFound", "activations": [], "error": "…"}, "phase": "planned",
 "plan": {"version": "1.1.0", "page": "https://github.com/version-fox/vfox/releases/tag/v1.1.0",
          "path": "/home/u/.local/bin/vfox",
          "commands": [{"manager": "apt", "script": "echo … | sudo tee /etc/apt/sources.list.d/versionfox.list\n…",
                        "unsigned": true}]}}
```

- `phase` is `idle`, `planning`, `planned`, `downloading` (with `progress`, from 0 to 1, where the size is known),
  `writing`, `done` or `failed`; `error` says why it failed, in English. A `done` install made the environment use the
  vfox at `plan.path`, as its settings say when needed.
- `plan.replaces` is true where a file is at `plan.path` already; `plan.commands` install vfox with the package managers
  that the environment has, `unsigned` where the repository that they add signs nothing.
- An environment that is stopped is not started: planning there fails.

## Health

`GET /api/doctor[?sdk=<name>[&version=<version>]]` (session) answers the health of vfox and of the installed SDKs,
as `vfox doctor --json` says, without the findings about the process that asked (see
[the CLI contract](vfox-cli-contract.md#health-aliases-and-linked-versions)). Timeouts answer 504, an outdated
vfox 502.

```json
{"ok": false, "findings": [{"id": "sdk.drift", "severity": "warn", "sdk": "flutter", "version": "3.47.7-x64",
  "message": "flutter@3.47.7-x64 has changed since vfox installed it (head: 9e4f1c0a6b7d… -> 7c1a2f9d0e8b…).",
  "detail": {"head": "9e4f1c0a6b7d8e2f3a4b5c6d7e8f9a0b1c2d3e4f -> 7c1a2f9d0e8b4a6c5d3e2f1a0b9c8d7e6f5a4b3c"},
  "hints": ["…"], "fix": ["vfox install --reinstall flutter@3.47.7-x64"], "ignored": false,
  "action": "reinstall"}]}
```

A finding is `{id, severity, sdk, version, message, detail?, hints, fix, ignored, action, alias?}`; `severity` is
`info`, `warn` or `error`, `detail` holds facts of the check, such as each changed fact of `sdk.drift` as
`<was> -> <now>`, and `action` is what the application can do about it, the same in every interface
(`vfox.DoctorFinding.Action`), run as a task:

| `action` | Finding | Task |
| --- | --- | --- |
| `reinstall` | an installed version that changed (`sdk.drift`) or has no command (`sdk.payload-empty`) | `install` with `reinstall`. vfox removes the old copy first, so a download that fails leaves no version: say so before. |
| `adopt` | `sdk.no-receipt` | `doctorAdopt` |
| `unlink` | `sdk.link-dangling` | `uninstall`, which removes the link only |
| `install` | `sdk.install-interrupted` | `install` |
| `addPlugin` | `sdk.plugin-missing` | `add` with the name as `source` |
| `unsetAlias` | `alias.dangling` | `aliasUnset` with `alias` |
| `none` | the others, among them a linked SDK that changed, which vfox does not own and does not replace, `plugin.incompatible` (vfox is upgraded the way it was installed) and `path.shadowed` | the hints say what the person can do |

## Plugins

`POST /api/plugins` (session, same-origin) adds a plugin from a JSON body
`{source, alias?}` (remote URLs only) or from a `multipart/form-data` upload
(`file` plus optional `alias`, at most 33 MiB). vfox gets a copy of an upload in
a new directory, of its user only, of its temporary directory in the environment,
which the task finalizer deletes. Answers 201 with the task.

## Projects

The projects of an environment (see [the interface](ui-spec.md#projects)): folders whose `.vfox.toml` names the
versions that vfox puts in effect in them. A request names a project only to pick one that the application holds,
whose own path it then uses; no request names a folder of the machine for the application to open.

| Method and path | Meaning |
| --- | --- |
| `GET /api/projects` | The projects with what vfox says of each, and the folders that the computer suggests, see below. It waits for vfox up to the load timeout; a project still being asked about, or one that waits for vfox to be probed, has `loading`. With `?refresh=true`, vfox is asked again about every project, as their `.vfox.toml` files change by hand, too. |
| `POST /api/projects` | Add a suggested folder (or a listed one), `{path}` (same-origin). Another folder answers 400. Answers the list. |
| `DELETE /api/projects?path=<path>` | Forget an added project, whose files stay (same-origin). 404 for a project that is not listed. Answers the list. |
| `POST /api/projects/install` | Queue `vfox install` for each version of a listed project that only installing puts right, `{path}` (same-origin): 201 with the tasks. 404 for a project that is not listed, 400 where vfox is outdated. |

```json
{"projects": [{"path": "/work/app", "name": "app", "source": "added", "loading": false, "file": true,
  "tools": [{"sdk": "maven", "required": "3.9.16", "current": "3.9.16", "plugin": true},
            {"sdk": "nodejs", "required": "22", "plugin": true, "candidates": ["22.21.0"]}], "missing": 1}],
 "suggestions": ["/home/me/other"]}
```

`source` is `added`, or `container` for the project of a development container, which cannot be forgotten.
`error` says why a project cannot be read. `file` says whether it has a `.vfox.toml`. A tool is missing without
`current`, the version that vfox puts in effect in the folder; it can be installed when it is missing and has no
`candidates`, installed versions that the written version names in part or by an alias. `plugin` says whether the
plugin is added; installing adds it.

## Scene

`GET /api/scene` (session) answers what the pictures of the [overview](ui-spec.md#overview) show of an
environment, which the web interface and the phone app draw from this answer, as the desktop draws its own
(`mygo/core/scene`, which `mygo/state/scene` lays out). It waits for vfox as the projects do.

```json
{"pipeline": {"current": {"task": 4, "environment": "local", "sdk": "java", "version": "21-tem", "status": "running",
   "stage": "download", "progress": 0.42, "line": "Preinstalling java@21-tem..."},
  "queue": [], "ended": []},
 "map": {"nodes": [{"id": "global", "layer": 0, "kind": "global", "state": "ready", "x": 0, "z": 0},
   {"id": "version:java@21-tem", "layer": 1, "kind": "version", "label": "21-tem", "sdk": "java", "state": "installing", "x": 0, "z": 0},
   {"id": "plugin:java", "layer": 2, "kind": "plugin", "label": "java", "sdk": "java", "versions": 2, "state": "ready", "x": 0, "z": 0}],
  "links": [{"from": "version:java@21-tem", "to": "plugin:java", "state": "installing"}]}}
```

- `pipeline` is the conveyor of the installations of every environment: `current`, the one that runs (left
  out without one), `queue`, those that wait, the oldest first (installations that run beside the current one
  are among them), and `ended`, the three latest that ended, the newest first. `stage` is what vfox said it
  reached: `resolve`, `download`, `verify`, `unpack` or `done`, left out before it said any.
- `map` is the environment in three planes: `layer` 0 holds the global versions (`kind` `global`, which a
  client names) and the projects, 1 the versions that they use, miss or that are installed now, and 2 the
  plugins. A `state` is `ready`, `missing` or `installing`. `x` and `z`, from -1 to 1, place a node on its
  plane, in an order that crosses few links; the nodes come plane by plane, in that order.

## Theme

`GET /api/theme` (session) answers the colour scheme of the application, which the web interface takes
on over the defaults of its style sheet:

```json
{"seed": "#f28c1b",
 "light": {"primary": "#88521c", "on-primary": "#ffffff", "surface-container-low": "#fff1e8"},
 "dark": {"primary": "#ffb779", "on-primary": "#4c2700", "surface-container-low": "#221a14"}}
```

`seed` is the colour that the scheme is generated from: the accent colour of the desktop while the
settings follow it and the application has learned it from its window, which it keeps while it runs
without one, and otherwise the colour chosen in the settings. `light` and `dark` hold every colour
role of the scheme (the example shows three), by the names of the tokens of `mygo/ui/mcu`
(`surface-container-low`), as `#rrggbb`. The scheme is the application's and not an environment's,
so the route has no `/api/environments/<id>/` form. The [events](#events) say `web` when the seed
changes. Methods other than `GET` answer `405`.

## Settings and vfox configuration

| Method and path | Meaning |
| --- | --- |
| `GET /api/settings` | The editable GUI settings: `{vfoxExecutable, extraEnvironment, language, updateMirror}`; `vfoxExecutable` and `extraEnvironment` are those of the environment of the route. The mirror prefixes GitHub downloads of releases and plugin profiles, e.g. `https://gh-proxy.org/`. |
| `PUT /api/settings` | Update them (`language` is `system`, `english` or `simplifiedChinese`). Unknown languages answer 400. |
| `GET /api/web` | How other devices connect, and whether the application stays up without its window: `{remote, port, lightweight, listening, addresses[], publicAddress, tunnel, fingerprint, selfSigned, error}`. `remote`, `port` and `lightweight` are the settings `webRemote`, `webPort` and `lightweight`; the rest says what the remote server made of them: whether it is `listening`, the `addresses` of the computer on its networks (IPv4 first), the `publicAddress` at which something else publishes the server (the setting `webPublicAddress`, or the address of the Cloudflare quick tunnel while the application publishes it through one, in which case `tunnel` is true; empty when there is none), the SHA-256 `fingerprint` of its certificate and whether the application made it (`selfSigned`), and `error` when other devices are allowed and cannot connect (the port is taken, the certificate does not load). |
| `PUT /api/web` | Change any of `{remote, port, lightweight}` (same-origin). A `port` outside 1024 to 65535 answers 400. The answer is the new `GET /api/web`, which may still show the servers as they were: they follow the settings at once, and the page learns of it by the `web` event. |
| `POST /api/web/pairing` | Make a pairing link for a device on the network (same-origin): the body may name the `host`, one of the `addresses` or the `publicAddress`, and answers `{url, svg}`, the link and its QR code as an SVG. 409 when other devices cannot connect or the address is none of the computer's. |
| `POST /api/quit` | Quit the application (same-origin): answers 202 `{quitting: true}` and quits shortly after. Cancels the tasks that run. |
| `PUT /api/config` | Set one vfox key: `{key, value}`. vfox failures answer 502 with its message. |
| `DELETE /api/config?key=<key>` | Reset one vfox key to its default. |

## Events

`GET /api/events` (session) is a server-sent-events stream. Messages are
`event: <kind>` with a JSON payload, `{}` but for `inventory`, `vfox`, `projects`, `system`, `shells` and `installer`
of another environment than the computer, which name it: `{"environment": "<id>"}`. The
client refetches what changed. Kinds: `hello` (after connecting), `task`,
`inventory`, `vfox`, `projects` (the projects of an environment, or what vfox says of one, changed),
`system` (what is known of the [SDKs of the system](#sdks-of-the-system) changed, which happens as each plugin
ends its look, and when something puts what was found out of date), `shells` (what is known of the
[shells](#shells) changed), `installer` ([installing vfox](#installing-vfox) went on), `environments` (the list of environments, or
whether they are being looked for, changed) and `web` (the connections of other devices, or the seed of the
[theme](#theme), changed). A
`: ping` heartbeat comment every 25 seconds keeps proxies from closing idle
connections.

## TLS

The remote server always speaks HTTPS, and `NewServer` refuses to listen beyond loopback
without a certificate. Without `webCertificate` and `webKey` in the settings, the
application generates a self-signed pair next to the settings the first time
that other devices are allowed (`mygo/pair/tlscert.go`) and the settings show its SHA-256
fingerprint. Clients — the browser and the phone app — must show that fingerprint for
comparison before trusting the certificate. Bringing your own certificate avoids the warning.
The session cookie is always `Secure`: loopback origins are trustworthy, so
browsers send it back over plain HTTP there, which only the end-to-end build serves, for the tools.

## The phone app

`mygo/phone` is a native client of this API, for Android. It has no page and no web view: its
screens are mygo's own, and it reads and changes the computer through the routes of this document.
It keeps one computer.

- **Pairing.** The person gives the phone the pairing link that the computer shows under
  *Settings → Other devices → Pair a phone → Show code*: by pasting it, by reading its QR code
  with the camera (*Photo*) or from a picture of it (*Picture*), or by opening the deep link
  `vfoxplus://pair?link=…`. A deep link only fills in the link and starts the check; the phone
  pairs when the person chooses *Trust and pair*. A link is `https://host[:port]/auth/connect/<token>`,
  and a bare `host[:port]/auth/connect/<token>` is read as https. A query, a fragment, user
  information or another path is refused before any request is made.
- **Fingerprint.** Before it trusts the computer, the phone looks at its certificate. No connection
  of the phone skips the verification of a certificate (`InsecureSkipVerify` is not used): the phone
  connects over TLS and verifies the certificate as any is verified, with the roots of the system. The
  certificate that the computer makes for itself fails that, and the error of a connection that is
  verified and fails has the certificate that was presented, which the phone shows by its SHA-256
  fingerprint in the form that the computer shows: 32 pairs of upper-case hexadecimal digits
  separated by colons. The person compares it with the fingerprint under *Other devices* on the
  computer. *Trust and pair* then calls `GET /auth/connect/<token>` over a connection whose only
  root is that certificate: it is verified as any certificate is, its dates and its use included, for
  a name that it has, since the computer names its own addresses in it and the phone may reach it by
  another. The phone saves the host, the address, the fingerprint and that certificate, which is
  public, in the record of the computer, and every later connection has the same only root. A
  certificate that is another one is refused, and the pairing page says that the computer's
  certificate changed. A certificate that the roots of the system vouch for (a computer behind a
  public name) is trusted as it is and is not pinned, so that its renewal needs no pairing. The
  gateway trusts a certificate the same way (see [the gateway](#the-gateway)).
- **Session.** A successful pairing answers `204 No Content` with the session cookie
  `vfox-plus-session`. The phone keeps its value in a file of its private directory, with mode
  `0600`, apart from the saved address and fingerprint, which hold no secret. It sends the cookie
  with every call and with the event stream, and it does not follow redirects, so the cookie goes
  only to the address of the computer. *Disconnect* (in *Settings → This phone*) forgets the
  computer and the session on the phone. The API has no call that ends a session on the computer,
  so the phone does not ask the computer to end it.
- **Events.** While the app is in the foreground, the phone keeps `GET /api/events` open with the
  session and reads its `event:` lines. Each kind marks what it names as out of date: `hello`
  (everything, and the phone is paired), `task` (the tasks), `inventory` of the chosen environment
  (the inventory, the doctor, and the versions, profiles, aliases and plugin information of the
  SDKs), `vfox` (the environments, and of the chosen one the inventory and the doctor),
  `environments` (the environments), `installer` (where [installing vfox](#installing-vfox) stands in that
  environment, and the settings of the chosen one) and `web` (how other devices connect). The events carry no data
  but the environment: a resource is loaded again when the screen reads it next. The stream ends
  when the app goes to the background; when the app comes back, the phone connects again and loads
  everything anew. A broken stream is tried again after three seconds. An answer of `401` means that
  the computer no longer accepts the session, and the phone asks the person to pair again.
- **Environments.** The phone shows one environment at a time, the computer itself when the app
  starts and after a new pairing. It makes the calls about vfox on the routes of the chosen
  environment, lists the tasks of every environment, and refuses a change where vfox is outdated
  before it asks the computer.
- **Calls.** The phone reads `GET /api/inventory`, `GET /api/doctor`, the `info`, `versions`,
  `profile` and `aliases` routes of an SDK, `GET /api/tasks` with `GET /api/tasks/<id>` and its
  `/log`, `GET /api/environments`, `GET` and `HEAD /api/vfox/installer` (see
  [Installing vfox](#installing-vfox)), and `GET /api/settings` and `GET /api/web`. It changes the
  computer with the other routes of this document: `POST /api/vfox/installer` installs vfox; `POST /api/tasks` starts a task, such as an install, a use or an uninstall (see
  [Tasks](#tasks)); `POST /api/plugins` adds a plugin, from a source URL or from the file that the person chose with the picker of the system (a `.zip` or a `.lua` of at most 32 MiB, sent as the form that [Plugins](#plugins) describes, with its length declared); `PUT /api/sdks/<name>/search` and
  `PUT /api/sdks/<name>/variables` set an SDK's search and environment variables; `PUT` and
  `DELETE /api/config` set and reset a vfox key; `PUT /api/settings` and `PUT /api/web` change the
  settings and how other devices connect; `POST /api/web/pairing` makes a pairing link for another
  device, which the phone shows as text and as a QR code; and `POST /api/quit` quits the application
  on the computer, after the person confirms it. A call waits for its answer for at most 150 seconds,
  which is longer than the two minutes that the server waits for vfox before it answers `504`. The
  phone accepts an answer of up to 64 MiB, the size of the largest answer, a full task log.

## The gateway

`mygo/gateway` (the Docker image, see [the gateway](architecture.md#the-gateway)) serves the interface
of one instance to the browsers that are paired with it, over HTTPS on port 8080. It speaks this
protocol twice. To its browsers it is a server: the same one-time links (`/auth/connect/<token>`, five
minutes) and sessions (24 hours), with the cookie `vfox-plus-gateway`. To the remote server of an
instance it is a client, as the phone app is: a pairing link that a person pasted, the session cookie
`vfox-plus-session`, and the certificate trusted by the roots or by a fingerprint.

| Route | Answered by | Notes |
| --- | --- | --- |
| `GET /` | the gateway | The page that says how to pair, for a browser that is not paired; for one that is, the instance it is paired with and the forms below. |
| `GET /auth/connect/<token>` | the gateway | Pairs the browser: `303` to `/app` when the gateway is paired with an instance, to `/` when it is not. `403` for a link that is not valid, was used or expired. |
| `GET /api/token` | the gateway | A session of the gateway: `{"url": "https://<host of the request>/auth/connect/<token>"}`, a link for a second browser. |
| `POST /gateway/connect` | the gateway | A paired browser, from the page, with the form field `link`: a pairing link of an instance. `303` to `/app` when the gateway is paired with it; `200` with the fingerprint to compare when nobody vouches for its certificate and it is not the one that was trusted; `400` when it is not a pairing link (an address that is not a host name or an IP address, with a port from 1 to 65535 or none, is not one); `403` when the instance refused it; `502` when it cannot be reached. |
| `POST /gateway/trust` | the gateway | `link` and `fingerprint`, from the page that shows it: pairs with the certificate that has that fingerprint (`409` when the certificate at the address is not the one that was shown). |
| `POST /gateway/invite` | the gateway | A page with a link for another browser. |
| `POST /gateway/forget` | the gateway | Forgets the instance and the session at it; `303` to `/`. |
| `GET /app` | the gateway | The single page of the interface, for a browser that is paired with the gateway while the gateway holds a session at an instance: `200`, `Cache-Control: no-store`, and no request to the instance (the page makes its calls to `/api/*`). Any other browser is redirected to `/` (`302`). |
| `GET /manifest.webmanifest` | the gateway | The web app manifest of the page, to any browser, with no session. `GET` and `HEAD`; another method answers `405` with `Allow: GET, HEAD`. |
| `/api/*` | the instance | Forwarded with the session of the gateway. |

The forms of the gateway need a paired browser (`401`), the origin of the gateway (`403`) and at most 8 KiB
(`400`). A route of the instance, for a browser that is not paired with the gateway, is `401` with a message in
plain text; and so is every route when the gateway is paired with no instance or its session ended, but then the
answer says so in the form that the interface reads errors in, `{"error": "…"}`. When the instance cannot be reached the API answers `502` in the same
form, and the page of the interface is still served: it shows what its calls get.
Everything of the browser that identifies it (its cookies, `Origin`, `Referer`, the `Forwarded` headers)
stays with the gateway, and the `Set-Cookie` of the instance does not reach the browser.
