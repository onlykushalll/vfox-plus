# 远端协议

> [English](../../en/dev/remote-protocol.md)

本文规定给其他设备用的服务器（`mygo/pair`，应用在设置要求时运行）的 HTTP 接口：Docker 网关（`mygo/gateway`）
与手机端应用（`mygo/phone`）都按它编程。这个服务器只提供 API；Web 界面是一个由网关提供的单页面
（见[Web 界面](#web-界面)）。实现在 `mygo/pair/pair.go`（`Server`）、`host.go`（`Host`）、`web.go` 与 `webapi.go`。

## 概念

- **配对链接**是一次性 URL `/auth/connect/<token>`。令牌一次性有效，5 分钟后过期。
  打开即配对：服务返回 `204 No Content` 和 `Set-Cookie: vfox-plus-session=<session>`（`Secure`、
  `HttpOnly`、`SameSite=Lax`），不再重定向，因为这个服务器并不提供可以前往的页面（见[Web 界面](#web-界面)）。
  链接由应用生成：设置里的*配对手机*给网络中的设备，设备把链接交给网关，或扫描它的二维码。
- **会话** cookie 认证除 `/auth/connect/*` 外的所有路由。会话 24 小时后过期。过期会话返回 401，需重新配对。
- 写操作路由另外拒绝浏览器的跨源请求，用 `net/http` 的跨源保护：`Sec-Fetch-Site`
  不是 `same-origin`（或 `none`），或没有该头时 `Origin` 的主机与所请求的主机不同，
  返回 403。两个头都不带（如 curl）的请求凭会话 cookie 直接放行。
- **远端服务器**是发布的构建里唯一的服务器（端到端构建还会为工具启动一个回环服务器），它的应用状态只与应用共享（见[架构](architecture.md#远端前端)）。它在 `webRemote`
  开启时监听 `0.0.0.0` 和设置 `webPort`（默认 8369）的端口，仅 HTTPS。关闭该设置会关掉服务器和它持有的所有连接；
  会话随之结束。重启应用后配对不保留。
- Web 界面可以读取并修改其他设备如何连接、应用在没有窗口时是否继续运行，也可以退出应用
  （`/api/web`、`/api/quit`）。

## 配对

| 方法与路径 | 认证 | 含义 |
| --- | --- | --- |
| `GET /auth/connect/<token>` | 令牌 | 消费令牌、种会话 cookie，应答 `204 No Content`（不重定向）。无效、已用或过期令牌返回 403。 |
| `GET /api/token` | 会话 | 为第二个浏览器增发一次性配对链接：`{url}`，按调用方 host 渲染。 |

设置里的配对二维码是远端服务器的配对链接，链接里带本机在某个网络上的地址（`Host.RemoteLink`），
画成二维码（`mygo/pair.QRMatrix`；Web 界面的页面通过 `POST /api/web/pairing` 拿到 SVG 形式），
供手机端应用从照片或图片中读取，免去输入。其他设备默认关闭：设置在把电脑开放给网络之前先要求确认。

## Web 界面

这个服务器不提供页面。Web 界面是一个单页面，无外部请求、资源全内联，由网关在 `GET /app` 提供
（见[网关](#网关)）。它遵循[设计系统](design-system.md)（种子色、形状、动效），图标为内联 SVG，
颜色取自应用的[配色](#配色)，并调用本文规定的路由。本服务器对 `/`、`/app` 与 `/manifest.webmanifest` 都返回 `404`。

页面的 Web 应用清单同样由网关提供：网关上的 `GET /manifest.webmanifest`（无需会话）给出
`application/manifest+json`，`Cache-Control: no-cache`：`name` 与 `short_name`
为 `vfox+`，`id` 与 `start_url` 为 `/app`，`scope` 为 `/`，`display` 为
`standalone`，颜色取自页面，图标只有一个：favicon，尺寸 `any` 的 SVG data URI。
Chromium 系浏览器据此提示把 Web 界面安装为应用。它无需会话，因为只写明应用名
与起始页，而且浏览器可能不借助链接它的页面就处理清单（规范提到了从同步服务安装），
那时没有会话 cookie。

## 运行环境

vfox 运行在电脑上，以及电脑能进入的[运行环境](environments.md)中：WSL 发行版、开发容器，以及用户在桌面应用中添加的 [SSH 主机](environments.md#ssh-主机)。这些路由列出并连接 SSH 主机；只有桌面应用能添加、编辑和移除它们。下文关于 vfox 的路由都是电脑本身的。每个其他运行环境在 `/api/environments/<id>/` 下有这些路由，ID 做 URL 编码。

| 方法与路径 | 含义 |
| --- | --- |
| `GET /api/environments` | 运行环境列表，电脑本身在前，其后是上一次[发现](environments.md#发现)找到的环境，最后是 SSH 主机：`{environments, discovering}`。 |
| `POST /api/environments/refresh` | 重新查找（需同源）并返回列表；超过两分钟返回 `504`。无法工作的 vfox（包括电脑本身的）会在后台重新检查。 |
| `POST /api/environments/<id>/start` | 启动未运行的环境，或连接 SSH 主机（需同源），运行后返回列表。失败返回 `502` 与 `{"error": "…"}`；电脑本身和未知 ID 返回 `404`。 |
| `/api/environments/<id>/inventory`、`…/sdks/<name>/…`、`…/projects`、`…/projects/install`、`…/scene`、`…/system`、`…/shells`、`…/doctor`、`…/tasks`、`…/tasks/…`、`…/plugins`、`…/settings`、`…/config` | 该环境中与下文同名路由相同的路由。未知 ID 返回 `404`。 |

`start` 连接需要密码、密钥口令、键盘交互式回答、是/否确认或触摸安全密钥的 SSH 主机时，桌面会显示原生提示，请求等待回答，最长两分钟。轻量模式下窗口已关闭时，桌面会重新打开窗口来显示提示。回答在电脑上输入，不放进此 HTTP 请求，也不会保存。网页和手机连接同样如此；取消提示会使启动失败。已连接的主机[共享连接](environments.md#共享连接)丢失后，某个请求需要它时可能再次询问，该请求同样等待回答。

一个运行环境为 `{id, kind, name, detail?, project?, running, starting?, vfox?, failure?}`，例如 `{"id": "wsl:Ubuntu", "kind": "wsl", "name": "Ubuntu", "running": true, "vfox": {…}}`：`kind` 为 `local`、`wsl`、`container` 或 `ssh`；电脑本身的 `name` 为空，客户端称之为*这台电脑*；`detail` 是容器的镜像（前面带运行它的 Docker 所在发行版），或 SSH 主机带端口的目标；`project` 是其项目文件夹；SSH 主机的 `running` 表示已连接，`starting` 表示正在连接；`vfox` 与[总览](#总览)中的相同，在有请求问过该环境的 vfox 后才出现。

`failure`（`{reason, command?, message?}`）说明电脑为何无法访问某个 SSH 主机：未连接时是最近一次连接失败的原因，连接后是此后无法检查 vfox 的原因。`reason` 是一种 [SSH 失败类型](environments.md#连接)（`authentication`、`unknownHostKey`、`changedHostKey`、`unreachable`、`unsupported`、`noClient` 或 `failed`；客户端把不认识的值当作 `failed`），`command` 在电脑的终端里连接该主机，`message` 是 ssh 或主机的原话。SSH 主机启动失败时返回的 `error` 用英文说明同样的内容，供不认识 `failure` 的客户端使用。

其他运行环境的清单会先连接该环境。无法运行 vfox 的环境（未运行、没有 vfox 或 vfox 无法工作）返回空的各节与 `complete: true`，原因在 `vfox` 中。vfox [过旧](environments.md#运行环境中的-vfox)时（电脑本身也一样），`POST …/tasks` 与 `POST …/plugins` 返回 `400` 与原因，其他需要旧版所缺功能的请求按 vfox 失败返回其错误（`502`）。

## 总览

`GET /api/inventory`（会话）一次返回已安装 SDK、插件仓库与 vfox
配置。每节自带加载与错误状态，与桌面界面一致。加载过的内容会保留；`?refresh=installed` 与 `?refresh=registry`（各界面的刷新按钮用它们，可以只带一个或两个都带）先重新加载那一节再回答：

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

字段名沿用 Go 模型（`core.InstalledSdk`、`core.AvailablePlugin`、
`core.ConfigEntry`）。`Marks` 是 `vfox list` 在版本名之外对版本的说明，没有可说的内容时省略：`LinkedTo` 是链接版本指向的文件夹，
`CopyOf` 是副本所拷贝的版本，`Aliases` 是别名。保存列表或表格的配置项（如 `diagnostics.ignore`、`path.preserve` 与
`aliases`）带 `"List": true`（否则省略）：vfox 无法设置它，客户端只提供重置。`complete` 表示三节是否都在加载超时（2 分钟）内完成。加载失败的一节（如电脑离线时的插件源）3 秒内不再重试，其间的请求得到同一个失败。`activations` 是运行 vfox 的那台电脑上
各 shell [激活 vfox](vfox-cli-contract.md#激活-shell) 的方法，该用户的 shell 排在最前（`vfox.Activation`）：`kind`
为 `startup`（命令写入 `file`）、`once`（运行一次）或 `script`（命令给出 `url` 处脚本应放入的目录）。

## SDK 详情

| 方法与路径 | 含义 |
| --- | --- |
| `GET /api/sdks/<name>/info` | 插件元数据（`core.PluginInfo`）：`{Name, Version, Homepage, InstallPath, Description}`。未知插件 404；vfox 失败 502。 |
| `GET /api/sdks/<name>/versions[?search=<value>]` | 可安装版本（`core.AvailableVersion[]`）：`{Version, Note, HasNote, Additions: [{Name, Version}], Installed}`。不带 `search` 时，插件列出用户所做的选择（`PUT .../search` 保存的；没做选择则是插件的默认值）。`search` 是插件[配置档案](#插件配置档案)里某个选择项的值（`java` 是发行版的简称，或 `all`），仅对这一次请求成为 `vfox search` 的参数；未知的值，以及没有此类选择的插件收到任何值，都回答 400。有档案的插件，每个版本还带 `parts`（拆开的名称：`{version, source: {value, name: {en, zh}}, flavors}`）与 `facets`（`{<维度 id>: [值]}`，为空时省略），这样页面不需要自己的规则。搜索可能耗时数秒；超时 504。 |
| `GET /api/sdks/<name>/profile` | 插件的配置档案，见下。没有档案的插件回答 404。 |
| `PUT /api/sdks/<name>/search` | 选择插件列出什么：`{value}`，档案里某个选择项的值；插件的默认值也是一个选择，空值即默认值。应用把选择保存在设置里，从此插件列出的就是它，各个界面一致，重启后仍在。回答 `{value}`，即现在的选择。未知的值与没有 value 的请求体回答 400，搜索不带参数的插件（以及没有档案的插件）回答 404。 |
| `GET /api/sdks/<name>/aliases` | 版本别名（`vfox.VersionAlias[]`）：`{sdk, alias, target, display}`。超时回答 504。 |
| `GET /api/sdks/<name>/detect` | 插件找到、vfox 还不知道的本机安装，不链接任何东西（见 [CLI 契约](vfox-cli-contract.md#机器上的-sdk)）：`[{version, path, note?}]`。不能查找的插件回答 404；vfox 失败 502 与 `{"error": "…"}`。每次都重新查找，[系统里的 SDK](#系统里的-sdk) 保留结果。链接其中一个是带其 `version` 与 `path` 的 `link` 任务。 |
| `PUT /api/sdks/<name>/variables` | 设置档案里列出的一个环境变量：`{key, value}`，值为空即取消。插件不读取的变量、它不接受的值与没有 key 的请求体回答 400 并附原因，没有档案的插件回答 404。值会加入设置里的额外环境。值在变量的 `unvetted` 列表里时，客户端先展示并询问，再发送。 |

### 插件配置档案

`GET /api/sdks/<name>/profile` 回答应用对该插件了解的内容（见[插件配置档案](profiles.md)；档案如何查找、哪些部分靠推断见[架构](architecture.md#插件配置档案)）。
每段文字都有两种语言，`{"en": …, "zh": …}`（`zh` 与 `en` 相同时省略），页面按自己的语言设置选择：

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

`variables[].value` 是 vfox 现在运行时用的值，`installed` 把已安装版本的名称拆开。`search.current` 是插件现在列出的选择项的值。
变量的 `kind` 是 `url`、`choice`、`toggle`（带 `on` 与 `off`，空的 `off` 表示取消变量）或 `text`；`unvetted` 列出来自应用未内置档案的值。
`capabilities.detect` 为 false 表示插件无法检测本机已装的版本，这时客户端不去查找（`detect`），也不提供 `linkDetect`；缺少 `capabilities` 时客户端按 true 处理。
旧版应用发送的 `naming`，新客户端会忽略。

用别名添加的插件（`vfox add --alias coffee java`）在 `/api/sdks/<name>/…` 的每个路径里都以别名称呼，并带有它所自出插件的档案：
服务器用 `vfox info` 问出它是哪个插件。它的搜索选择以别名为键保存。

## 任务

任务生命周期：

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
    accTitle: 任务生命周期
    accDescr: 任务先排队、再运行，最终为 succeeded、failed 或 cancelled；排队中的任务也可取消。
    direction LR
    [*] --> queued: POST /api/tasks
    queued --> running: 轮到它
    queued --> cancelled: 取消
    running --> succeeded: exit code 0
    running --> failed: 无法启动，或<br/>exit code ≠ 0
    running --> cancelled: 取消，<br/>进程被终止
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

每个运行环境同一时刻只跑一条变更命令，其余排队，不同环境之间并行。队列是进程内的，每条任务还在
vfox 进程运行时另持所在环境的跨进程文件锁（设置旁，电脑本身为 `tasks.lock`，其他环境为
`tasks-<哈希>.lock`），两个用户的应用共用一个 vfox 数据目录时变更依然串行。

| 方法与路径 | 含义 |
| --- | --- |
| `GET /api/tasks` | 列出该环境的任务，最新在前，每条带最新 50 行日志。安装任务带 `stage`，见 [场景](#场景)。电脑本身的路由加 `?environment=all` 列出所有环境的任务。 |
| `POST /api/tasks` | 在该环境启动任务：`{operation, sdk?, version?, scope?, source?, alias?, path?, force?, yes?, use?, reinstall?}`。201 返回该任务。 |
| `GET /api/tasks/<id>` | 单条任务，带最新 500 行日志。电脑本身的路由（连同下面三个）接受任意环境的任务，其他环境的路由只接受它自己的。 |
| `GET /api/tasks/<id>/log` | 失败任务保留的完整日志，纯文本（未保留返回 404）。 |
| `POST /api/tasks/<id>/cancel` | 取消排队或运行中的任务。 |
| `POST /api/tasks/<id>/retry` | 重跑已结束的任务。 |
| `DELETE /api/tasks/finished` | 清除该环境已结束的任务，电脑本身的路由加 `?environment=all` 清除所有环境的：`{cleared: true}`。 |

任务形如（`environment` 是所属环境的 ID，电脑本身为 `local`；完整输出保留在磁盘上时带 `hasFullLog`）。队列把每个运行中的任务
完整输出落盘到系统用户缓存（`vfox-plus/tasks`），单文件封顶、只保留最新
20 个；仅失败任务保留，成功与取消的删除，被遗忘的已结束任务连文件一起删：

```json
{"id": 3, "environment": "local", "operation": "install", "sdk": "nodejs", "version": "24.11.1",
 "commandLine": "vfox install --yes nodejs@24.11.1", "status": "running",
 "progress": 0.42, "createdAt": "…", "startedAt": "…",
 "log": ["…"], "droppedLines": 0}
```

在项目文件夹里干活的任务（如 `project` 作用域的 `use` 与 `unuse`）带有 `path`，即该文件夹。`aliasSet` 与 `aliasUnset` 任务还带有 `alias`，即它所指的别名，任务标题会说出它。

操作：`install`（sdk + version，可选 `use` 装后即用、`reinstall` 全新重装）、`uninstall`（sdk + version）、`use`
（sdk + version，`global` 作用域，或带某个[已列出项目](#项目) `path` 的 `project` 作用域）、
`unuse`（sdk，`global` 作用域（请求不写作用域时也是它），或带某个已列出项目 `path` 的 `project` 作用域——请求说不出跑 vfox 机器上的其他目录）、
`add`（`source` 为插件源里的插件名或远端 URL，+ 可选 `alias`；本地路径拒绝）、
`remove`（sdk）、`update`（sdk，空即 `--all`）、`link`（sdk + version + `path`，可选 `force`）、
`linkDetect`（sdk，可选 `yes`）、`aliasSet`（sdk + alias + version）、
`aliasUnset`（sdk + alias）、`doctorAdopt`（可选 sdk + version）、`addAndLink`（`source` 为插件源里的插件名，`links` 最多 100 个
`{version, path}`：先添加插件，vfox 添加成功后把每个目录链接为该版本，名称被占用时依次改用 `<版本>-system`、
`<版本>-system-2`……中 vfox 能接受的一个；回答的是添加插件的任务，链接是各自单独的任务。插件添加完成前再次请求，回答同一个
任务，各次请求的目录都会链接）。未知操作与缺字段回答 400。

应用先检查 `link` 的名称（vfox 回答期间会等待）：vfox 不接受的名称（`latest`，或字母、数字、`.`、`_`、`+`、`-` 以外的字符）、
插件别名占用的名称（vfox 1.1.0 会照样链接并让别名失效）、已安装版本的名称，以及不带 `force` 时链接版本的名称，回答 400
并用英文说明原因。带 `yes` 的 `linkDetect` 链接找到的全部，没有这项检查：客户端用 `link` 逐个链接发现的安装。

## 系统里的 SDK

`GET /api/system`（会话）回答环境里 vfox 安装的版本之外有什么：每个已添加插件找到的安装（`vfox link --detect`，不链接任何
东西），以及因为 SDK 的命令在环境 PATH 上而可以添加的插件（`mygo/state/system.go`）。它像其他路由一样等待 vfox 检查
完成，但不等查找（可能很久）：它在后台开始需要的查找，回答当前已知的内容。知道得更多时[事件](#事件)说 `system`，客户端
再读一次。`?refresh=true` 全部重新查找，用于用户要求时：客户端发一次，之后读取不带它。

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

- `vfox` 同[总览](#总览)。只有 `availability` 为 `ready` 时才查找（[过旧](environments.md#运行环境中的-vfox)的 vfox 从不
  被询问，停止的环境不会被启动），否则 `plugins` 与 `suggestions` 为空。
- `scanning` 表示还有查找在运行或排队。同时只有少数插件在查找。
- `error` 说明为什么不知道已添加的插件，例如 `vfox list` 失败。
- `plugins` 是已添加插件，按清单顺序。`state` 为 `pending`（排队）、`running`、`done`、`unsupported`（插件不能查找：它的
  SDK 手动链接）或 `failed`。插件重新查找时，`found`、`skipped`、`error` 与 `reason` 是上一次的结果。vfox 1.1.0 在
  Windows 上无法运行某插件（java 与 golang）的探测时，`reason` 为 `brokenOnWindows`：客户端说明情况并提供手动链接目录。
- `found` 是 vfox 可以链接的安装，`skipped` 是 vfox 略过的，`reason` 为 `installed`（同名版本已安装）、`linked`（目录已
  链接为 `existing`，带 `path`）、`alias`（同名别名指向 `existing`）或 `other`，`message` 是 vfox 的原话。
- `suggestions` 是尚未添加、但其[档案](profiles.md)列出的命令在 PATH 上的插件，带每个命令及位置；用别名添加的插件在读过
  它的文件后算作已添加。添加它是以名称为 `source` 的 `add` 任务。查找方式是查看 PATH 的文件，在其他环境里用一段脚本。
- `outside` 按 SDK（按名称排序）汇总 vfox 不认识、可以链接的安装：插件找到的（`found`）和[档案](profiles.md#安装位置)
  所列其他工具安装位置里的（见[机器上的 SDK](vfox-cli-contract.md#机器上的-sdk)），以及未添加插件的命令。`plugin`
  是已添加插件使用的名称；`added` 为 false 时是 `addAndLink` 接受的名称。每个安装有 `version`（读不出时省略）、`path`、
  `sources`（每项含 `id` 和各语言通用的 `name`；`system`、`manual`、`installer` 和 `vfox`（只有插件发现）没有 `name`，
  由客户端按界面语言显示）、`note`，以及二者之一：`name`（链接时建议的版本名）或 `shared`（该目录除 SDK 外还有其他
  程序，客户端不提供链接）。旧版 vfox+ 的电脑不返回 `outside`，客户端改用 `found` 与 `suggestions`。

应用保留查到的结果，直到有变化：改变版本或插件的任务把涉及的插件标为过期，下一次请求用它们重新查找；vfox 可执行文件、
其配置或环境设置变化时全部丢弃。

## 终端

`GET /api/shells`（会话）回答环境里的终端、各自是否激活了 vfox 以及缺少哪些，即应用找到的结果（见
[查找 Shell](vfox-cli-contract.md#查找-shell)、[未安装的 Shell](vfox-cli-contract.md#未安装的-shell) 与
[激活状态](vfox-cli-contract.md#激活状态)）。这条路由只读：只有应用能在它自己的
机器上、经用户同意后为终端激活 vfox，其他设备只展示激活方法并复制命令。与[系统里的 SDK](#系统里的-sdk)一样，它不等查找
完成：什么都不知道时开始查找，回答当前已知的内容；有变化时[事件](#事件)说 `shells`。`?refresh=true` 重新查找。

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

- `vfox` 同[总览](#总览)。电脑之外的环境只在它的 vfox 回答时查找终端；电脑上的终端不论 vfox 状态都查找。
- `loading` 表示正在查找，`loaded` 表示已经找到过；`error` 说明最近一次查找为什么失败，`shells` 与 `available` 仍保留之前的
  结果。
- `available` 列出 vfox 支持而该环境缺少的东西，单独一个列表，不认识它的客户端不会显示任何新内容；旧版应用不回答它。每项为
  `{id, name, url, commands?, notes?}`：`id` 是 `bash`、`zsh`、`fish`、`pwsh`、`nushell`、`gitBash` 或 `clink`（仅 Windows，
  命令提示符缺 Clink 时），`url` 是官方页面，由客户端在自己的设备上打开（只接受 `http` 或 `https` 地址），`commands` 是用
  该环境包管理器安装它的命令，只有页面说明方法时没有。`notes` 的 `kind` 是 `minimumVersion`（vfox 支持 `value` 及以上版本）、
  `communityPackage`（软件包可能较旧）与 `microsoftRepository`（软件包在微软的仓库里，页面说明如何添加）。
- 终端为 `{id, family, name, path?, version?, default?, vfoxShell?, kind?, file?, command?, url?, state, activatedIn?,
  notes?, environment?}`：`family` 是 `pwsh`、`windowsPowerShell`、`cmd`、`gitBash`、`bash`、`zsh`、`fish`、
  `nushell` 或 `wsl`；`state` 是[激活状态](vfox-cli-contract.md#激活状态)之一；`kind`、`file`、`command` 与 `url` 说明
  怎样激活，同[总览](#总览)里的激活方式；`activatedIn` 是激活 vfox 的文件（终端并不读它时也给出）；WSL 发行版带它的
  `environment`。
- 提示为 `{kind, file?, command?, value?}`，`kind` 是 `executionPolicy`、`loginFile`、`mintty`、`globalOnly`、
  `clinkNotStarted`、`scriptMissing`、`unreadable` 或 `zdotdir`，由客户端用自己的语言说明。其中 `executionPolicy`、
  `loginFile`、`clinkNotStarted` 与 `scriptMissing` 让激活无法生效。

## 安装 vfox

`GET /api/vfox/installer`（会话）回答环境里[安装 vfox](vfox-cli-contract.md#安装-vfox) 进行到哪里；尚无计划时先在后台开始
查找最新版本，`?refresh=true` 重新查找；只有它会越过失败重新查找，其他 `GET` 一直回答该失败，让每收到事件就重新读取的
客户端能得知它。`POST /api/vfox/installer`（会话、同源）带 `{"version": "1.1.0"}` 安装计划中的版本（版本号必须一致，否则
409），回答 202。两者都不等待：进展由[事件](#事件) `installer` 告知。旧版本 vfox+ 的电脑回答 404；`HEAD`（支持时回答
405）能在不启动任何操作的情况下得知这一点。

```json
{"vfox": {"availability": "notFound", "activations": [], "error": "…"}, "phase": "planned",
 "plan": {"version": "1.1.0", "page": "https://github.com/version-fox/vfox/releases/tag/v1.1.0",
          "path": "/home/u/.local/bin/vfox",
          "commands": [{"manager": "apt", "script": "echo … | sudo tee /etc/apt/sources.list.d/versionfox.list\n…",
                        "unsigned": true}]}}
```

- `phase` 为 `idle`、`planning`、`planned`、`downloading`（知道大小时带 0 到 1 的 `progress`）、`writing`、`done` 或
  `failed`；`error` 用英文说明失败原因。`done` 之后环境使用 `plan.path` 处的 vfox，需要时写进其设置。
- `plan.path` 已有文件时 `plan.replaces` 为 true；`plan.commands` 是用环境里现有包管理器安装 vfox 的命令，所添加的仓库
  不签名时带 `unsigned`。
- 停止的环境不会被启动：在那里制定计划会失败。

## 健康检查

`GET /api/doctor[?sdk=<name>[&version=<version>]]`（会话）回答 vfox 与已安装 SDK 的健康状况，即 `vfox doctor --json`
的结果，去掉关于发问进程的检查项（见 [CLI 契约](vfox-cli-contract.md#健康别名与链接版本)）。超时回答 504，过旧的
vfox 回答 502。

```json
{"ok": false, "findings": [{"id": "sdk.drift", "severity": "warn", "sdk": "flutter", "version": "3.47.7-x64",
  "message": "flutter@3.47.7-x64 has changed since vfox installed it (head: 9e4f1c0a6b7d… -> 7c1a2f9d0e8b…).",
  "detail": {"head": "9e4f1c0a6b7d8e2f3a4b5c6d7e8f9a0b1c2d3e4f -> 7c1a2f9d0e8b4a6c5d3e2f1a0b9c8d7e6f5a4b3c"},
  "hints": ["…"], "fix": ["vfox install --reinstall flutter@3.47.7-x64"], "ignored": false,
  "action": "reinstall"}]}
```

检查项为 `{id, severity, sdk, version, message, detail?, hints, fix, ignored, action, alias?}`；`severity` 为 `info`、
`warn` 或 `error`，`detail` 是检查看到的事实（如 `sdk.drift` 的每个变化事实 `<原值> -> <现值>`），`action` 是应用能为它
做什么，各界面一致（`vfox.DoctorFinding.Action`），以任务执行：

| `action` | 检查项 | 任务 |
| --- | --- | --- |
| `reinstall` | 已安装版本变了（`sdk.drift`）或没有命令（`sdk.payload-empty`） | 带 `reinstall` 的 `install`。vfox 先删掉旧副本，下载失败会让版本消失：执行前要说明。 |
| `adopt` | `sdk.no-receipt` | `doctorAdopt` |
| `unlink` | `sdk.link-dangling` | `uninstall`，只删链接 |
| `install` | `sdk.install-interrupted` | `install` |
| `addPlugin` | `sdk.plugin-missing` | 以名称为 `source` 的 `add` |
| `unsetAlias` | `alias.dangling` | 带 `alias` 的 `aliasUnset` |
| `none` | 其他，包括变化了的链接版本（vfox 不拥有它，不会替换）、`plugin.incompatible`（vfox 按安装方式升级）与 `path.shadowed` | `hints` 说明用户能做什么 |

## 插件

`POST /api/plugins`（会话，需同源）从 JSON 体 `{source, alias?}`（仅远端 URL）
或 `multipart/form-data` 上传（`file` 加可选 `alias`，至多 33 MiB）添加插件。
vfox 得到上传内容的一份副本，放在该环境中 vfox 临时目录下仅其用户可访问的新目录里，由任务终结器删除。201 返回该任务。

## 项目

一个运行环境的项目（见[界面规约](ui-spec.md#项目)）：`.vfox.toml` 指定了 vfox 在其中生效版本的文件夹。请求点名项目只是为了
从应用持有的项目里挑一个，应用使用自己持有的路径；任何请求都不能让应用打开本机上它指定的文件夹。

| 方法与路径 | 含义 |
| --- | --- |
| `GET /api/projects` | 各项目与 vfox 对每个项目的回答，以及电脑建议的文件夹，见下。最多等 vfox 到加载超时；仍在询问、或在等 vfox 探测完成的项目带 `loading`。带 `?refresh=true` 时重新向 vfox 询问每个项目，因为它们的 `.vfox.toml` 也会被手工修改。 |
| `POST /api/projects` | 添加建议的（或已列出的）文件夹 `{path}`（需同源）。其他文件夹回答 400。回答列表。 |
| `DELETE /api/projects?path=<path>` | 忘掉添加的项目，文件保留（需同源）。未列出的项目 404。回答列表。 |
| `POST /api/projects/install` | 为已列出项目中只有安装能补上的每个版本排队 `vfox install`，`{path}`（需同源）：201 返回任务。未列出的项目 404，vfox 过旧 400。 |

```json
{"projects": [{"path": "/work/app", "name": "app", "source": "added", "loading": false, "file": true,
  "tools": [{"sdk": "maven", "required": "3.9.16", "current": "3.9.16", "plugin": true},
            {"sdk": "nodejs", "required": "22", "plugin": true, "candidates": ["22.21.0"]}], "missing": 1}],
 "suggestions": ["/home/me/other"]}
```

`source` 为 `added`，开发容器的项目为 `container`（不能忘掉）。`error` 说明项目为何读不了。`file` 表示是否有
`.vfox.toml`。没有 `current`（vfox 在该文件夹里生效的版本）的工具即缺失；缺失且没有 `candidates`（写法只写了一部分或用别名
指到的已安装版本）时可以安装。`plugin` 表示插件是否已添加；安装会添加它。

## 场景

`GET /api/scene`（会话）回答[总览](ui-spec.md#总览)里的图对某运行环境展示的内容，Web 界面与手机端应用按这份回答绘制，与桌面自己画的
一样（`mygo/core/scene`，由 `mygo/state/scene` 布局）。
它像项目接口一样等待 vfox。

```json
{"pipeline": {"current": {"task": 4, "environment": "local", "sdk": "java", "version": "21-tem", "status": "running",
   "stage": "download", "progress": 0.42, "line": "Preinstalling java@21-tem..."},
  "queue": [], "ended": []},
 "map": {"nodes": [{"id": "global", "layer": 0, "kind": "global", "state": "ready", "x": 0, "z": 0},
   {"id": "version:java@21-tem", "layer": 1, "kind": "version", "label": "21-tem", "sdk": "java", "state": "installing", "x": 0, "z": 0},
   {"id": "plugin:java", "layer": 2, "kind": "plugin", "label": "java", "sdk": "java", "versions": 2, "state": "ready", "x": 0, "z": 0}],
  "links": [{"from": "version:java@21-tem", "to": "plugin:java", "state": "installing"}]}}
```

- `pipeline` 是所有运行环境安装任务的传送带：`current` 为正在运行的那个（没有时省略），`queue` 为等待中的，最早的在前
  （与 current 同时运行的其他安装也在其中），`ended` 为最近结束的三个，最新在前。`stage` 是 vfox 说它到达的阶段：
  `resolve`、`download`、`verify`、`unpack` 或 `done`，在 vfox 说出之前省略。
- `map` 把运行环境分成三层：`layer` 0 是全局版本（`kind` 为 `global`，由客户端命名）与项目，1 是它们使用、缺少或正在安装的
  版本，2 是插件。`state` 为 `ready`、`missing` 或 `installing`。`x` 与 `z`（-1 到 1）把节点放在它的平面上，顺序尽量少交叉；
  节点按层依次、按该顺序列出。

## 配色

`GET /api/theme`（会话）回答应用的配色方案，Web 界面用它覆盖样式表里的默认值：

```json
{"seed": "#f28c1b",
 "light": {"primary": "#88521c", "on-primary": "#ffffff", "surface-container-low": "#fff1e8"},
 "dark": {"primary": "#ffb779", "on-primary": "#4c2700", "surface-container-low": "#221a14"}}
```

`seed` 是生成方案的颜色：设置跟随桌面强调色且应用已从窗口得知它时为强调色（应用没有窗口运行时保留它），否则为设置中
所选颜色。`light` 与 `dark` 按 `mygo/ui/mcu` 的标记名（`surface-container-low`）列出方案的全部颜色角色（示例只列三个），
写作 `#rrggbb`。配色属于应用而非某个运行环境，所以该路由没有 `/api/environments/<id>/` 形式。种子色变化时[事件](#事件)
发出 `web`。`GET` 之外的方法回答 `405`。

## 设置与 vfox 配置

| 方法与路径 | 含义 |
| --- | --- |
| `GET /api/settings` | 可编辑的 GUI 设置：`{vfoxExecutable, extraEnvironment, language, updateMirror}`，其中 `vfoxExecutable` 与 `extraEnvironment` 是路由所在运行环境的。镜像给 GitHub 下载加前缀，如 `https://gh-proxy.org/`，用于自身更新与插件配置档案。 |
| `PUT /api/settings` | 更新它们（`language` 为 `system`、`english` 或 `simplifiedChinese`）。未知语言 400。 |
| `GET /api/web` | 其他设备如何连接，以及应用没有窗口时是否继续运行：`{remote, port, lightweight, listening, addresses[], publicAddress, tunnel, fingerprint, selfSigned, error}`。`remote`、`port` 与 `lightweight` 是设置 `webRemote`、`webPort` 与 `lightweight`；其余是远端服务器据此做成的样子：是否 `listening`、本机在各网络上的 `addresses`（IPv4 在前）、别的东西发布该服务器所用的 `publicAddress`（设置 `webPublicAddress`，或应用经 Cloudflare 快速隧道发布它时隧道的地址，此时 `tunnel` 为 true；没有则为空）、其证书的 SHA-256 `fingerprint` 以及是否由应用自己生成（`selfSigned`），以及允许其他设备却连不上时的 `error`（端口被占用、证书加载失败）。 |
| `PUT /api/web` | 修改 `{remote, port, lightweight}` 中的任意项（同源）。`port` 不在 1024 到 65535 内返回 400。应答是新的 `GET /api/web`，它可能还显示服务器原来的样子：服务器立即跟随设置，页面通过 `web` 事件得知。 |
| `POST /api/web/pairing` | 为网络中的设备生成配对链接（同源）：请求体可以指定 `host`，即 `addresses` 之一或 `publicAddress`；应答 `{url, svg}`，链接与 SVG 形式的二维码。其他设备连不上，或该地址不属于本机，返回 409。 |
| `POST /api/quit` | 退出应用（同源）：应答 202 `{quitting: true}`，随后很快退出。运行中的任务会被取消。 |
| `PUT /api/config` | 设置一个 vfox 键：`{key, value}`。vfox 失败 502 并带其消息。 |
| `DELETE /api/config?key=<key>` | 重置一个 vfox 键为默认。 |

## 事件

`GET /api/events`（会话）是 server-sent-events 流。消息为 `event: <kind>` 加 JSON 负载：除电脑之外运行环境的
`inventory`、`vfox`、`projects`、`system`、`shells` 与 `installer` 带 `{"environment": "<id>"}` 外，都是 `{}`。客户端按类型重拉变化的内容。类型：`hello`
（连接后）、`task`、`inventory`、`vfox`、`projects`（某运行环境的项目或 vfox 对其中一个的回答变了）、
`system`（对[系统里的 SDK](#系统里的-sdk) 的了解变了：每个插件查完时，以及有变化使结果过期时）、
`shells`（对[终端](#终端)的了解变了）、`installer`（[安装 vfox](#安装-vfox) 有进展）、
`environments`（运行环境列表或是否正在查找变了）、`web`（其他设备的连接或[配色](#配色)的种子色变了）。
每 25 秒 `: ping` 心跳注释，防止代理掐掉空闲连接。

## TLS

远端服务器一律 HTTPS，`NewServer` 没有证书就拒绝监听回环之外的地址。设置里没有 `webCertificate`
与 `webKey` 时，应用在第一次允许其他设备时在设置旁生成自签名证书对
（`mygo/pair/tlscert.go`），设置里显示它的 SHA-256 指纹。浏览器与手机端应用在
信任证书前必须展示该指纹供核对。自带证书可免去警告。会话 cookie 恒为
`Secure`：回环来源可信，浏览器在纯 HTTP 回环上也会送回它；只有端到端构建提供这种回环服务，供工具使用。

## 手机端应用

`mygo/phone` 是本协议的原生客户端，面向安卓。它没有页面，也没有网页视图：屏幕是 mygo 自己的，它通过本文档的路由读取和修改电脑。
它一次只保存一台电脑。

- **配对。** 人把电脑在 *设置 → 其他设备 → 配对手机 → 显示二维码* 中显示的配对链接交给手机：粘贴，或用相机读取二维码（*拍照*），
  或从二维码的图片读取（*相册*），或打开深链 `vfoxplus://pair?link=…`。深链只把链接填好并开始检查；只有人点击 *信任并配对*，
  手机才会配对。链接的形式是 `https://host[:port]/auth/connect/<token>`，省略 scheme 的 `host[:port]/auth/connect/<token>` 也按 https 处理。
  带查询、片段、用户信息或别的路径的链接，在发出任何请求之前就被拒绝。
- **指纹。** 信任电脑之前，手机先查看它的证书。手机的任何连接都不会跳过证书校验（不使用 `InsecureSkipVerify`）：手机经 TLS 连接，
  用系统的根证书像校验任何证书那样校验它。电脑为自己生成的证书通不过这一关，而校验失败的连接的错误里带着对方出示的证书，手机按它的
  SHA-256 指纹展示，形式与电脑显示的相同：32 组大写十六进制数字，以冒号分隔。人把它与电脑 *其他设备* 下的指纹对比。之后
  *信任并配对* 调用 `GET /auth/connect/<token>`，走的连接以这张证书为唯一的根：它像任何证书那样被校验，有效期与用途都查，
  校验时用的是它自己有的名称，因为电脑把自己的地址写进了证书，而手机可能用另一个地址访问电脑。手机把主机名、地址、指纹与这张证书
  （它是公开的）保存在电脑的记录里，之后每次连接的唯一根都是它。出示另一张证书时连接被拒绝，配对页会说明电脑的证书已经改变。
  系统根证书担保的证书（公网域名后的电脑）按原样信任，不固定，所以它续期时无需重新配对。网关以同样的方式信任证书（见[网关](#网关)）。
- **会话。** 配对成功时，接口以 `204 No Content` 应答，并设置会话 cookie `vfox-plus-session`。手机把它的值保存在应用私有目录的一个文件里，
  权限为 `0600`，与保存的地址和指纹分开（后两者不是机密）。每次调用与事件流都带上这个 cookie；手机不跟随重定向，所以 cookie 只发给电脑的地址。
  *设置 → 这台手机* 里的 *断开连接* 会在手机上忘掉电脑与会话。API 没有结束电脑上会话的调用，所以手机不要求电脑结束它。
- **事件。** 应用在前台时，手机带着会话保持 `GET /api/events` 打开，读取其中的 `event:` 行。每种类型把它所指的资源标记为过期：
  `hello`（全部，并且手机已配对）、`task`（任务）、所选运行环境的 `inventory`（清单、SDK 的版本、配置档案、别名与插件信息，
  以及健康检查）、`vfox`（运行环境列表，以及所选环境的清单与健康检查）、`environments`（运行环境列表）、`installer`
  （该环境[安装 vfox](#安装-vfox) 的进展，以及所选环境的设置）与 `web`（其他设备的连接方式）。
  事件除了运行环境外不带数据：屏幕下次读取时才重新加载资源。应用进入后台时流结束；回到前台时手机重新连接，并把一切重新加载。
  流断开后三秒重试一次。应答 `401` 表示电脑不再接受这个会话，手机会要求人重新配对。
- **运行环境。** 手机一次显示一个运行环境，应用启动时和重新配对后是电脑本身。关于 vfox 的调用走所选环境的路由，任务列出所有环境的；
  vfox 过旧时，手机在请求电脑之前就拒绝改动。
- **调用。** 手机读取 `GET /api/inventory`、`GET /api/doctor`、SDK 的 `info`、`versions`、`profile` 与 `aliases` 路由、
  `GET /api/tasks` 与 `GET /api/tasks/<id>` 及其 `/log`、`GET /api/environments`、`GET` 与 `HEAD /api/vfox/installer`
  （见[安装 vfox](#安装-vfox)），以及 `GET /api/settings` 与 `GET /api/web`。它用本文档的其他路由改变电脑：
  `POST /api/vfox/installer` 安装 vfox；`POST /api/tasks` 启动任务，如安装、使用或卸载（见[任务](#任务)）；`POST /api/plugins` 添加插件，来源是一个地址，或是人用系统选择器选的文件（至多 32 MiB 的 `.zip` 或 `.lua`，按[插件](#插件)所述的表单发送，并声明其长度）；`PUT /api/sdks/<name>/search` 与
  `PUT /api/sdks/<name>/variables` 设置 SDK 的搜索与环境变量；`PUT` 与 `DELETE /api/config` 设置与重置一个 vfox 键；
  `PUT /api/settings` 与 `PUT /api/web` 修改设置与其他设备的连接方式；`POST /api/web/pairing` 为另一台设备制作配对链接，
  手机以文字和二维码展示它；`POST /api/quit` 退出电脑上的应用，须经人确认。一次调用最多等待 150 秒，比服务器等 vfox 两分钟后应答 `504` 的时间更长。
  手机接受最多 64 MiB 的应答，即最大的应答：完整的任务日志。

## 网关

`mygo/gateway`（Docker 镜像，见[网关](architecture.md#网关)）把某个实例的界面，经 HTTPS 在 8080 端口提供给与它
配对的浏览器。它把本协议用了两次。对浏览器它是服务器：同样的一次性链接（`/auth/connect/<token>`，五分钟）
和会话（24 小时），cookie 是 `vfox-plus-gateway`。对某个实例的远端服务器它是客户端，和手机端应用一样：人粘贴
的配对链接、会话 cookie `vfox-plus-session`，以及由根证书或指纹信任的证书。

| 路由 | 由谁应答 | 说明 |
| --- | --- | --- |
| `GET /` | 网关 | 未配对的浏览器看到说明如何配对的页面；已配对的看到所配对的实例和下面的表单。 |
| `GET /auth/connect/<token>` | 网关 | 配对浏览器：网关已与某个实例配对时 `303` 到 `/app`，否则到 `/`。链接无效、已用或过期时 `403`。 |
| `GET /api/token` | 网关 | 网关的会话：`{"url": "https://<请求的主机>/auth/connect/<token>"}`，给第二个浏览器的链接。 |
| `POST /gateway/connect` | 网关 | 已配对的浏览器从页面提交，表单字段 `link` 是某个实例的配对链接。网关与它配对成功时 `303` 到 `/app`；没人担保它的证书、且不是以前信任过的那个时，`200` 并显示要核对的指纹；不是配对链接时 `400`（地址不是主机名或 IP 地址、加上 1 到 65535 的端口或不带端口，也不是）；实例拒绝时 `403`；连不上时 `502`。 |
| `POST /gateway/trust` | 网关 | `link` 和 `fingerprint`，来自显示指纹的页面：与指纹相符的证书配对（地址上的证书不是展示过的那个时 `409`）。 |
| `POST /gateway/invite` | 网关 | 一个带有给另一个浏览器的链接的页面。 |
| `POST /gateway/forget` | 网关 | 忘记实例及在它那里的会话；`303` 到 `/`。 |
| `GET /app` | 网关 | 界面的单页面，给与网关配对、且网关在某个实例上持有会话的浏览器：`200`、`Cache-Control: no-store`，不向实例发请求（页面自己调用 `/api/*`）。其他浏览器重定向到 `/`（`302`）。 |
| `GET /manifest.webmanifest` | 网关 | 页面的 Web 应用清单，给任何浏览器，无需会话。只接受 `GET` 与 `HEAD`，其他方法返回 `405` 与 `Allow: GET, HEAD`。 |
| `/api/*` | 实例 | 带着网关的会话转发。 |

网关的表单需要已配对的浏览器（`401`）、网关自己的来源（`403`），且不超过 8 KiB（`400`）。实例的路由，对没有与网关
配对的浏览器是 `401`，带一条纯文本消息；网关没有配对任何实例或会话已结束时，每个路由也是 `401`，但这时应答用界面
读取错误的形式说明，`{"error": "…"}`。连不上实例时，API 以同样的形式应答 `502`，界面的页面仍然提供，并显示它的调用得到的结果。
浏览器上能认出它的东西（cookie、`Origin`、`Referer`、`Forwarded` 头）都留在网关里，实例的 `Set-Cookie` 不会到达
浏览器。
