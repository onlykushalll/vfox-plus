# vfox CLI 契约

> [English](../../en/dev/vfox-cli-contract.md)

本文规定 vfox-plus 如何驱动 vfox 命令行工具：跑哪些命令、什么环境、如何读取输出、
如何报告错误。描述 **vfox 1.1.0**；捕获输出在
[`shared/fixtures`](../../../shared/fixtures)，期望解析结果在 `cases.json`。

最低支持 vfox **1.1.0**：1.1.0 新增 link、doctor、alias、path.mode、install --use
命令与插件 Detect、Fingerprint 钩子，应用依赖它们。更早版本的 vfox
[只读](environments.md#运行环境中的-vfox)：应用列出它已有的内容，不用它做任何改动。

## 运行 vfox

### 进程

- 直接 spawn 可执行文件，传参数向量。永不经 shell，避免名称与版本被解释。电脑之外的运行环境中，
  命令经一个固定的 shell 脚本[原样传递参数](environments.md#运行命令)。
- 立即关闭标准输入。vfox 发现不在终端即永不提问；开着 stdin 会让意外提问挂起。
- 标准输出与标准错误按 UTF-8 读取，坏字节替换。
- 先校验用户输入再传递：插件名匹配 `^[A-Za-z0-9][A-Za-z0-9._+-]*$`，版本不得以 `-`
  开头，不得含空白或 `@`，配置键为点分隔标识符。防止 `--all` 之类插件名的选项注入。

### 环境

从 GUI 环境出发，再：

| 变量 | 动作 | 原因 |
| --- | --- | --- |
| `__VFOX_SHELL`、`__VFOX_PID`、`__VFOX_CURTMPPATH`、`__VFOX_INITIALIZED` | 删除 | 激活 shell 设置。GUI 若从此类终端启动，否则会作用于该终端会话域。 |
| 用户变量（`extraEnvironment` 设置） | 添加 | `VFOX_NODEJS_MIRROR` 等下载镜像在 shell profile，桌面启动器不读。 |
| `NO_COLOR` | 置 `1` | 关掉多数输出颜色（<https://no-color.org>）。 |
| `__VFOX_SHELL` | 仅 `vfox use` 与 `vfox uninstall` 置 `bash` | 见[选择版本](#选择版本)。 |

其余透传，含 `VFOX_HOME`：设置时 vfox 把插件、缓存与配置放在该共享目录而非
`~/.vfox`。

### 工作目录

vfox 从工作目录读*项目*配置（`.vfox.toml`，启用时还有 `.nvmrc` 等旧版文件），不看父目录。
与项目无关的命令一律在不可能含此类文件的目录跑：**文件系统根**（Unix `/`，
Windows 系统盘根如 `C:\`）。不用家目录：asdf 用户家目录常有 `~/.tool-versions`。

项目域命令在项目目录跑。

### 会话目录

每次 vfox 调用创建 `<home>/.vfox/tmp/<yyyymmdd>-<pid>`（Unix `~/.vfox/tmp`，
Windows `%USERPROFILE%/.vfox/tmp`），`<pid>` 为父进程 PID。GUI 直接 spawn vfox，
每天共享一目录；vfox 清理旧的。

## 输出约定

- 命令返回的错误 exit code 1 打印到**标准错误**。失败前打印的内容（如安装失败原因）留在标准输出。
- 用法错误（`cli.Exit`）打印到**标准错误**，exit code 1。
- 下载进度条打印到**标准错误**。忽略 `NO_COLOR`，含 ANSI 颜色码，用回车重绘：
  `\rDownloading...  42% [====>     ] (1.2 MB/s) [3s:4s]\r      \r`。
- 树与状态字符为 UTF-8（`├ └ │ ─ ┬ ✓ ✗ —`）。

解析器因此：

1. 去 ANSI 转义（CSI、OSC 与两字节转义），即使有 `NO_COLOR`；
2. 按 `\n` **与**孤立 `\r` 分行；
3. 跳过所有不认识的行，不失败。

### 错误

失败命令（exit code ≠ 0）展示消息由其输出计算：

1. 取标准输出与标准错误的有意义行（非空、非下载进度行）。
2. 取最后一行；若为通用尾 `failed to install …` 且前面还有行，取前面更具体的一行
   （`failed to download maven@3.9.16 file, err:unexpected EOF`）。1.0.13 起尾在标准错误，
   该行在标准输出。
3. 无行可取则报 exit code。

插件钩子抛出的错误会连同 Lua 堆栈一起打印：

```text
plugin [PreInstall] method error: ~/.vfox/plugin/java/hooks/pre_install.lua:42: No JDK found for 99-tem on linux/amd64. …
stack traceback:
	[G]: in function 'error'
	~/.vfox/plugin/java/hooks/pre_install.lua:42: in main chunk
	[G]: ?
```

所以第 1 条还会去掉 `stack traceback:` 行与其后以制表符缩进的行，并去掉 `plugin [<hook>] method error:` 里的文件名与行号：
留下的是插件说的那句话 `No JDK found for 99-tem …`，而不是 `[G]: ?`。这对按名称安装很重要，因为名称写错了要由插件来报告。
夹具：`install-plugin-error`。

可执行文件根本起不来报 vfox 缺失。

## 查询

只读查询并发跑。

### 版本

```console
$ vfox --version
vfox version 1.1.0
```

版本为首个 `\d+.\d+.\d+…` 词。夹具：`version`。

### 已安装 SDK：`vfox list` 与 `vfox current`

两命令都跑，按插件名合并结果。

```console
$ vfox list
All installed sdk versions
├─┬maven
│ ├──3.9.16
│ └──3.8.9
├──mvn2
└─┬nodejs
  ├──24.11.1
  └──22.21.0
```

匹配 `^([│ ]*)[├└]─[─┬](.+)$` 的行为项；首组长度除以 2 为深度。深度 0 为插件
（叶 `├──name` 为无版本插件），深度 1 为上个插件的版本。vfox 1.1.0 起版本带链接与别名的注记，
解析时去掉：`17-system (linked → /usr/lib/jvm/java-17) [alias: j17]` 解析为 `17-system`。顺序保留。
未装插件时 `vfox list` 失败 `you don't have any sdk installed yet` 而 `vfox current` 无输出；
这是空结果而非错误。夹具：`list`、`list-empty`。

```console
$ vfox current
maven -> 3.9.16
mvn2 -> N/A
nodejs -> 24.11.1
```

每行 `<名称> -> <版本>` 或 `<名称> -> N/A`。1.1.0 之后的 vfox 在要求的版本没有安装时说明原因，如
`ninja -> N/A (1.11.1 in project scope, not installed)`（[version-fox/vfox#850](https://github.com/version-fox/vfox/pull/850)），
这样的行同样没有版本。vfox 1.0.x 在版本前加 `v`，解析时去掉；vfox 1.1.0 原样打印存储的名称。
`vfox current <sdk>` 对单个插件打印 `-> <版本>`。`vfox current` 反映 global < session < project 作用域链，
故必须在 `/` 跑。夹具：`current`、`current-unset`、`current-empty`。

### 插件信息

```console
$ vfox info nodejs --format '{{.Name}}{{"\x1f"}}{{.Version}}{{"\x1f"}}{{.Homepage}}{{"\x1f"}}{{.InstallPath}}{{"\x1f"}}{{.Description}}'
```

Go 模板以 ASCII 分隔符 `0x1F` 分隔字段（字段中不可能出现）。描述为末字段，可含换行；
多余字段拼回描述。夹具：`info`、`info-unknown`。

`vfox info <名称>@<版本>` 打印某版本安装目录，未安装打印 `notfound`。夹具：
`info-version-path`、`info-version-not-installed`。

`vfox info --json <名称>[@<版本>]` 回答一个 JSON 对象，至少有 `name`、`version`、`installed`、
`origin`（`installed` 或 `linked`）、`target`（链接指向的目录，安装的版本为空）与 `home`（运行时目录，
例如 `JAVA_HOME`）。GUI 读 `origin` 与 `target` 区分链接版本。夹具：`info-json`。

### 可安装版本

```console
$ vfox search nodejs
Available versions:
 - 26.12.0 [npm 11.20.0]
 - 24.22.0 (LTS) [npm 11.19.1]
 - 3.9.16 (installed)
```

标准输出非终端时 vfox 打印 plain 列表而非交互选择。每项以 ` - ` 开头，形为
`<版本>[ (<备注>)][ [<工具> <版本>,…]][ (installed)]`，从右解析：`(installed)` 后缀、
方括号附加（逗号分隔，每项 `<工具> <版本>`，版本可空）、圆括号备注。
版本为首词。夹具：`search-maven`、`search-maven-installed`、`search-nodejs`、
`search-unknown`。

版本安装态以 `vfox list` 为准而非 `(installed)`，免得每次重搜。搜索可能耗时数秒，
插件走网络（除非 vfox 缓存，`cache.availableHookDuration`）。

#### 搜索参数

```console
$ vfox search java
$ vfox search java tem
$ vfox search java all
```

插件名后面的内容会作为 `ctx.args` 交给插件的 `Available` 钩子；多数插件忽略它，但 vfox-java 接受发行版的
简称或全称（`tem`、`temurin`）或 `all`，列出那个发行版，而不是不带参数时列出的 jdk.java.net 上的 OpenJDK
（Linux loong64 上是 `loongnix`、`lnxabi1` 与 `lnxabi2`）。vfox 按参数列表分别缓存答案。应用传一个参数，取自
插件[配置档案](architecture.md#插件配置档案)里的选择项，默认项不传参数。每个参数按插件名的方式检查：不能为空、
不能以 `-` 开头、不含空白与控制字符。`java all` 的列表有 2683 项，备注的形式有 `LTS`、`JavaFX` 与
`LTS, JavaFX`，版本名带发行版：`21.0.12.1+1-tem`、`25.0.4+9-librca-fx`。夹具：`search-java`、
`search-java-tem`、`search-java-all`、`search-flutter`（它的备注是通道，附带工具为 `[dart <版本>]`，最早的版本
是空的 `[dart ]`，分支的构建带 `(OpenHarmony)`）。

### 插件仓库

```console
$ vfox available
AVAILABLE PLUGINS

  bun                 ✗  https://github.com/arfaWong/vfox-bun
  nodejs              ✓  https://github.com/version-fox/vfox-nodejs

  Use 'vfox add <plugin>' to install
```

`^\s+(\S+)\s+([✓✗])\s+(\S+)\s*$`：名称、官方（✓）与主页。夹具：`available`。

### 配置

```console
$ vfox config --list
plugin.http.timeout = 0s
proxy.url =
proxy.enable = false
…
```

每行 `<键> = <值>`；值可空。未知键按文本展示编辑，GUI 跨 vfox 版本可用。
vfox 1.1.0 的键：

| 键 | 类型 | 说明 |
| --- | --- | --- |
| `proxy.enable` | `true` / `false` | |
| `proxy.url` | URL | |
| `registry.address` | URL | 空为官方仓库。 |
| `storage.sdkPath` | 目录 | 必须存在可写。 |
| `legacyVersionFile.enable` | `true` / `false` | `.nvmrc`、`.node-version`、`.sdkmanrc`、`gradle/wrapper/gradle-wrapper.properties` 等。 |
| `legacyVersionFile.strategy` | `specified` / `latest_installed` / `latest_available` | |
| `cache.availableHookDuration` | 时长（`12h`），`-1` 永久，`0` 关 | |
| `plugin.http.timeout` | 时长，`0s` 为默认（30 s） | |
| `plugin.http.downloadTimeout` | 时长，`0s` 为默认（30 min） | |
| `gitignore.enable` | `true` / `false` | 项目域加 `.vfox/` 到 `.gitignore`。 |
| `diagnostics.onUse` | `true` / `false` | `vfox use` 时警告被盖住与漂移的 SDK。 |
| `diagnostics.ignore` | 列表，如 `[]` | 不报告的检查 ID。 |
| `path.mode` | `legacy` / `baseline` / `aggressive` | 1.1.0 起默认 `baseline`。 |
| `path.preserve` | 目录列表 | `baseline` 与 `aggressive` 下保留在前的目录。 |
| `aliases` | 映射，如 `map[]` | 版本别名；经 `vfox alias` 编辑，勿手改。 |

`vfox config <键> <值>` 设值，`vfox config --unset <键>` 重置。
1.1.0 起只写被设置的键。非法值按 vfox 消息失败，如 `cache.availableHookDuration: time: invalid duration "notaduration"`（夹具
`config-set-invalid-duration`）。设 section、列表或表格为键会失败（`aliases holds a list or a table, which
cannot be set from the command line: edit …`），所以 `diagnostics.ignore`、`path.preserve` 与 `aliases`
只能重置：解析器把它们（以及任何打印成 `[…]` 或 `map[…]` 的值）标记为列表，界面不为它们提供输入框。删不存在的键成功且不重写文件。未知键**静默成功**（exit code 0），故只提供
`--list` 打印过的键。夹具：`config-list`、`config-set`、`config-get`。

### 健康、别名与链接版本

```console
$ vfox doctor --json
{"ok": true, "findings": []}
$ vfox alias list
java@j17 -> java@17.0.9-tem
```

`vfox doctor [--json] [<sdk>[@<版本>]]` 检查 vfox 与已安装的 SDK。
给人看的输出是 `No problems found.` 或 `Found … errors, … warnings and … notices.`，每个发现带 `fix:`；
`--json` 回答 `{"ok": bool, "findings": [{id, severity, sdk, version, message, detail, hints, fix, ignored}]}`
（`sdk`、`version`、`detail`、`hints`、`fix` 与 `ignored` 为空时省略），仅未忽略的 error 才以 1 退出，报告照样写在
标准输出。所以应用在退出码为 0 或 1 时都读取报告；其他退出码，或退出码 1 却没有报告，才算失败。`--adopt` 只补写
缺失的收据（收据出现前安装的版本），以后能查漂移。

vfox 1.1.0 的检查项、`detail` 里的事实，以及应用对每一项能做什么（`vfox.DoctorFinding.Action`，各界面一致）：

| ID | 级别 | `detail` | `fix` | 操作 |
| --- | --- | --- | --- | --- |
| `sdk.drift` | 安装的为 `warn`，链接的为 `info` | 每个变化的事实：`{"head": "<原值> -> <现值>"}`（插件读不出时现值为空） | `vfox install --reinstall <sdk>@<版本>`；链接版本没有，因为 vfox 不拥有它 | 重装；链接版本无操作 |
| `sdk.no-receipt` | `info` | | `vfox doctor --adopt <sdk>@<版本>` | 收编 |
| `sdk.fingerprint-failed` | `warn` | | | 无 |
| `sdk.link-dangling` | `error` | `{"target": "<目录>"}` | `vfox uninstall <sdk>@<版本>` | 取消链接 |
| `sdk.payload-empty` | `error`，目录在时为 `warn` | `{"directories": "…"}` | 缺命令的安装版本给 `vfox install --reinstall …`；其他情况没有 | 有该 `fix` 时重装；否则无 |
| `sdk.envkeys-failed` | `error` | | | 无 |
| `sdk.install-interrupted` | `warn` | | `vfox install <sdk>@<版本>` | 安装 |
| `sdk.plugin-missing` | `warn` | | `vfox add <sdk>` | 添加插件 |
| `plugin.incompatible` | `warn` | | `vfox upgrade` | 无：vfox 按其安装方式升级 |
| `alias.dangling` | `warn` | | `vfox alias unset <sdk> <别名>` | 删除别名 |
| `path.shadowed` | `warn`，有意保留在前时为 `info` | `directory`、`commands`、`winner`、`source` | | 无 |
| `path.unusable`（1.1.0 之后） | `error` 或 `warn` | `path` | | 无 |

只有带 `Fingerprint` 钩子的插件会漂移：vfox-flutter 记录检出的提交（`head`），`flutter upgrade` 会移动它；
vfox-gradle 记录启动器 jar（`launcher`）。vfox 重装前先删掉旧副本，所以下载失败的重装会让这个版本消失；界面在执行前
说明这一点。`diagnostics.ignore` 屏蔽某项，之后它是 `ignored`。

应用在总览展示时读取报告；读过之后，在任务结束、vfox 可执行文件或其配置变化、刷新时，以及窗口获得焦点或应用恢复时
发现报告超过期望的时效时重读。它从不向过旧的 vfox 要报告。

应用在未激活的 shell 里运行 vfox（见[环境](#环境)），所以 vfox 总会发现 `path.not-activated`：Linux、macOS 上是 `error` 且退出码为 1，Windows 上是 `warn`。它说的是发问的进程，而不是用户的终端（总览另有激活命令给用户看），所以应用去掉它，再按剩下的结果重新得出 `ok`。夹具：`doctor` 与 `doctor-json`（在已激活的 shell 里）、`doctor-json-not-activated`（应用运行时的情况）。CI 在 Linux、macOS 与 Windows 上用真实的 vfox 运行健康检查（[`activation_integration_test.go`](../../../mygo/core/vfox/activation_integration_test.go)）。

`vfox alias list [<sdk>]` 每行打印 `<sdk>@<别名> -> <sdk>@<版本>`，没有别名时打印 `No aliases defined. …`。
`vfox alias set <sdk> <alias> <version>` 命名已安装版本，`vfox alias unset <sdk> <alias>` 删除；别名可用在
版本可用的任何地方（`use`、`uninstall`、`info`），从不写入 `.vfox.toml`。夹具：`alias-list`。

`vfox list` 给链接版本（`17-system (linked → /opt/jdk)`）与别名（`[alias: j17]`）加注记，解析只取版本名。
`vfox info --json` 用 `origin` 与 `target` 区分链接与安装。

### 项目

项目是带 `.vfox.toml` 的文件夹，`[tools]` 写明每个插件的版本，值是字符串或带 `version` 的表：

```toml
[tools]
nodejs = "24.11.1"
java = { version = "21-tem" }
```

应用像 vfox 一样用 TOML 解析器读取该文件（至多 256 KiB），再在该文件夹里问 vfox 哪些版本生效：在那里运行 `vfox current`
会列出每个插件及其版本，文件里的版本无法使用时为 `N/A`：未安装，或只写了一部分（`21`）或写的是别名（vfox 1.1.0 在这里不解析它们）。
这样的工具即缺失。对它，应用提供写法只写一部分或用别名指到的已安装版本（`21` 指 `21.0.8`）供项目使用；没有时提供
`vfox install --yes <插件>@<版本>`，它会先添加缺少的插件。应用从不运行 `vfox install --all`。

### 机器上的 SDK

机器上已有的安装用不带 `--yes` 的 `vfox link --detect <sdk>` 列出，不链接任何东西；因为没有人能确认，它以 1 退出：

```console
$ vfox link --detect java
Skipping 17.0.12: /opt/jdk-17 is already linked as 17-system
Skipping 21.0.12.1+1-tem: a version of that name is already installed
Found:
  java@21.0.4-ms  /opt/jdk-21  (Microsoft JDK (LTS))
Use the -y flag to link what was found in non-interactive environments
```

最后一行写到标准错误，其他行写到标准输出。插件的 `Detect` 钩子找到安装；vfox 把它已经知道的略过，在 `Found:` 之前
每个写一行 `Skipping`：

| 行 | 原因 |
| --- | --- |
| `Skipping <名称>: a version of that name is already installed` | 已安装 |
| `Skipping <名称>: <路径> is already linked as <版本>` | 已链接 |
| `Skipping <名称>: an alias of that name already points to <版本>`（1.1.0 之后） | 别名 |

提供的每个安装是 `<sdk>@<名称>`（vfox 用小写写 SDK 名）、两个空格、路径（可以含空格和括号），可选地再跟两个空格和
括号里的说明。没有新发现时 vfox 说 `No new <sdk> installations found.` 并以 0 退出，之前可能有 `Skipping` 行。没有
`Detect` 钩子的插件会说 `<sdk>: the plugin cannot detect SDKs installed elsewhere` 并以 1 退出。插件返回的名称都是
vfox 接受的名称（`^[A-Za-z0-9][A-Za-z0-9._+-]*$`，且不是 `latest`）。version-fox 组织的插件中带这个钩子的有
vfox-clang、vfox-cmake、vfox-dart、vfox-deno、vfox-dotnet、vfox-elixir、vfox-erlang、vfox-etcd、vfox-flutter、
vfox-golang、vfox-gradle、vfox-groovy、vfox-java、vfox-kotlin、vfox-maven、vfox-nodejs、vfox-php、vfox-python、
vfox-scala 与 vfox-zig。夹具：`detect-system-*`。

在 Windows 上，vfox 1.1.0 给插件的 `io.popen` 句柄没有 `lines`，所以按行读取的 vfox-java 与 vfox-golang 探测会
失败：`plugin [Detect] method error: …: attempt to call a non-function object`，带回溯，写到标准错误，退出码 1
（[version-fox/vfox#751](https://github.com/version-fox/vfox/pull/751) 在 1.1.0 之后修复）。应用识别这个错误
（`vfox.ErrDetectBrokenOnWindows`），说明情况并让用户手动链接目录。

单个发现用 `vfox link <sdk>@<名称> <路径>` 链接，名称由用户决定，可以与找到的名称不同。vfox 拒绝已安装版本的名称，
链接版本的名称则要 `--force`；但 vfox 1.1.0 会链接插件别名占用的名称，别名随即失效（更新的 vfox 会拒绝）。所以应用先
对照 `vfox alias list <sdk>` 检查名称。`--yes` 链接找到的全部，1.1.0 上没有这项检查。

应用用每个可能带这个钩子的已添加插件查找（文件表明没有钩子的插件不运行），一次几个，结果保留到任务、vfox 或其配置
改变它为止。它还在环境的 PATH 上查找[配置档案](profiles.md#格式)列出的命令（`commands`），推荐尚未添加的插件：在本机上
查 PATH 各目录，在其他环境里用一段 shell 脚本查。它忽略 vfox 放进 PATH 的 `.vfox` 与 `.version-fox` 之下的文件、
Windows 上打开应用商店的 `Microsoft\WindowsApps` 别名、macOS 上没有任何 JDK 时的 `java` 与 `javac` 占位程序，以及
WSL 发行版里 Windows 盘上的程序。

插件只能找到自己认识的位置，而且要先添加。因此应用还会在档案为每个插件列出的位置（[安装位置](profiles.md#安装位置)）
查找，不运行任何程序，如 nvm、fnm、Volta、SDKMAN!、asdf、mise、pyenv、conda、Homebrew、apt、Scoop 以及 Windows
和 macOS 安装程序的目录（`mygo/core/installs`）：本机上直接读文件系统，其他环境里用一段 shell 脚本
（`env.FindInstalls`，每次查四十处），WSL 发行版里略过 Windows 盘。安装是含有规则里某个程序的目录；版本取自目录名、
目录里的文件或文件名，或 dpkg 的数据库。指向同一目录的多条路径（如 `update-alternatives` 的链接、SDKMAN! 的
`current`）算一个安装，vfox 管理的内容不列出。应用按 SDK 把这些安装与插件探测到的结果放在一起（插件给出的名称优先），
未添加的插件还列出 PATH 上的命令：

- 已有链接版本指向其目录的安装不再列出。
- 除 SDK 外还装着其他程序的目录（如 `/usr`、`/usr/local`、`/opt/homebrew`、主目录或 Windows 的 shim 目录）只显示、
  不提供链接，否则 vfox 会把整个目录的程序排到 PATH 最前面。
- 链接时建议一个没有已安装版本使用的名称：插件给的名称或版本号，其次 `<版本>-<来源>`，没有版本时为 `system`。
  名称照上文对照别名检查。
- 插件未添加时，应用先运行 `vfox add <名称>`，再链接。

CI 在 Linux、macOS 与 Windows 的 runner 上查找其他工具装的 SDK（runner 自带若干，如 JDK 与 Python，或 CMake、.NET 与
Node.js），漏掉其中任何一个就失败（见 [`machine_integration_test.go`](../../../mygo/core/installs/machine_integration_test.go)）。

### PATH 顺序

`path.mode` 决定什么留在 vfox 目录之前：`legacy` 保留一切（1.1.0 之前的行为），`baseline`（1.1.0 起默认）
只保留激活之后添加的，`aggressive` 只保留 `VIRTUAL_ENV`、`CONDA_PREFIX` 与 `path.preserve`。当 `node` 或
`java` 不是刚选的那个时，`vfox doctor` 报告 `path.shadowed`，插件的 `shadowHints` 解释是哪个别的管理器。

## 命令

改变状态的命令走任务队列，每个[运行环境](environments.md)一次一个，输出流式展示给用户。

| 操作 | 命令行 | 工作目录 | 说明 |
| --- | --- | --- | --- |
| 安装 | `vfox install --yes <名称>@<版本>` | `/` | 进度在标准错误。无版本失败（`install-without-version`）。版本可以是插件能解析的任何名称，见[插件能解析的名称](#插件能解析的名称)。 |
| 安装并使用 | `vfox install --yes --use <名称>@<版本>` | `/` | 同安装，然后像 `vfox use` 那样在会话域切换到它。切换需 `__VFOX_SHELL`；没有它则安装成功而切换失败。 |
| 重装 | `vfox install --yes --reinstall <名称>@<版本>` | `/` | 用全新副本替换已安装版本，用于漂移的 SDK（`flutter upgrade` 原地改了它）。拒绝链接版本。 |
| 卸载 | `vfox uninstall <名称>@<版本>` | `/` | 接受前导 `v`（`v24.11.1`）。卸载当前版本会让 vfox 切到另一已安装版本，并删除指向它的别名。切换需 `__VFOX_SHELL`，没有它则卸载后以状态 1 退出。 |
| 使用（全局） | `vfox use --global <名称>@<版本>` | `/` | 需 `__VFOX_SHELL`，见下。 |
| 使用（项目） | `vfox use --project <名称>@<版本>` | 项目目录 | 写 `.vfox.toml`，链接 `.vfox/sdks`，可改 `.gitignore`。 |
| 停止使用 | `vfox unuse --global <名称>` | `/` | |
| 从项目中移除 | `vfox unuse --project <名称>` | 项目目录 | 从 `.vfox.toml` 删除这个工具，并删除它在 `.vfox/sdks` 里的链接。 |
| 链接 | `vfox link <名称>@<版本> <路径>` | `/` | 把 `<路径>` 的 SDK（它的 `bin` 目录）作为 `<版本>` 使用；`--force` 让链接版本指向别处。卸载只删链接。vfox 1.1.0 不对照别名检查名称，见[机器上的 SDK](#机器上的-sdk)。 |
| 链接探测 | `vfox link --detect <名称> [--yes]` | `/` | 让插件的 `Detect` 钩子寻找[机器上的 SDK](#机器上的-sdk) 并链接；`-y` 不问就链接全部。 |
| 设置别名 | `vfox alias set <sdk> <alias> <version>` | `/` | 命名已安装版本，如 `java@j17`。 |
| 删除别名 | `vfox alias unset <sdk> <alias>` | `/` | 删除别名。 |
| 收编旧安装 | `vfox doctor --adopt [<sdk>[@<版本>]]` | `/` | 给收据出现前安装的版本补写缺失的收据，以后能查漂移。 |
| 添加插件 | `vfox add <名称>` | `/` | |
| 从来源添加 | `vfox add --source <URL或路径> [--alias <别名>] [<名称>]` | `/` | 名称默认插件自带名。本地 `.lua` 传拷贝，见[已知问题](#已知问题)。 |
| 移除插件 | `vfox remove --yes <名称>` | `/` | 连同全部已安装版本删除。无 `--yes` 失败（`remove-without-yes`）。 |
| 更新插件 | `vfox update <名称>` | `/` | 仓库缺它时退回插件的 `manifestUrl`。 |
| 更新全部 | `vfox update --all` | `/` | |

选项永远在位置参数前。

### 插件能解析的名称

`<版本>` 不只是搜索列表里的名称。插件的 `PreInstall` 钩子把收到的内容变成安装包，而 version-fox 组织的
插件能理解的不止列出的名称：vfox-nodejs 接受版本的开头（`24`、`24.21`）与 `latest`；vfox-flutter 接受通道
`stable` 与 `beta`（可带架构后缀），并以通道指向的版本命名安装；vfox-java 接受版本加发行版（`21-tem`、
`temurin-21`、`21.0.8-tem`、`21-zulu-fx`）或抢先体验版（`28.ea-open`）；vfox-gradle 接受 `latest`；vfox-golang 接受 `latest` 与 `1.27rc3` 这样的候选版；vfox-python 接受 `latest`、`3.13` 或 `3.13t` 这样的部分版本号，以及 `graalpy-24.2.0` 这样的完整 GraalPy 名称。vfox-maven 与 vfox-php 接受 `latest`；vfox-php 在 Linux 和 macOS 上还接受 `-zts` 名称，如 `8.5.12-zts`，在 Windows 上接受 `-nts` 名称。vfox-dart 接受 `stable`、`dev` 与 `beta` 通道，它们解析为该通道上最新的版本，而一个发布在多个通道上的版本会为每个通道各列一次；vfox-kotlin 接受 `latest`（它是最新的发行版）与完整的版本名；vfox-dotnet 接受通道或发行版（`8`、`8.0`、`8.0.34`），可带 `-runtime` 或 `-aspnetcore` 后缀，预览版要用完整版本如 `11.0.0-rc.3`；通道与 `latest` 选的是最新的稳定版，只有通道里没有稳定版时才选预览版；vfox-cmake 接受 `latest`（它是最新的正式版，候选版排在它所属的正式版之后）与完整的版本名，不接受 `3.31` 这样的版本线。vfox-erlang 接受列表中的名称：`29.1.2` 这样的发行版，设置了 `USE_PREBUILT_OTP` 时也接受 `OTP-29.1.2` 这样的名称；`latest` 是列表中最新的发行版。列表可以读取时，列表中没有的名称会在下载前被拒绝；读取失败时由下载决定。两类名称不做此检查：`master`、`maint` 与 `maint-<number>` 分支（它们通过分支地址获取，完整的源码安装未检查），以及 macOS 上设置了 `USE_PREBUILT_OTP` 时的 `master-latest`、`maint-latest` 与 `maint-<number>-latest`（见 #39）；其他以 `latest` 结尾的名称会被检查（见 #34）。预编译安装按 `29.1.2` 记录，`vfox exec` 不会把 `OTP-29.1.2` 映射到它。`USE_PREBUILT_OTP` 接受 14.04 至 26.04 共七个 Ubuntu 版本；选项页签提供 20.04、22.04 与 24.04。vfox-clang 接受 `latest`，即列表标为 latest 的版本。vfox-deno 接受 `latest` 与 `2`、`2.1` 这样的版本线，后者解析为该线上最新的发行版；插件在解压后为 Deno 设置可执行位，所以 0.36.0 可以运行，0.2.3 之前的插件安装的 0.36.0 需要重新安装。vfox-scala 接受 `latest`（列表中的第一个版本），LTS 版本 `3.9.0` 以其版本号安装。vfox-zig 接受 `latest`（最新的稳定版）、`nightly`（master 分支的开发版）以及 `mach-latest` 这样的 Mach 名称；vfox 1.1.0 的 exec 不接受这些名称，需要用版本名。vfox-groovy 接受 `latest`（最新的正式版）与完整的版本名，如 `4.0.33`，不接受 `4` 这样的部分版本号。vfox-etcd 接受完整的发行版名称，如 `3.7.3`，可以带 `v`，以及列表第一行的 `latest`，但不接受 `3.5` 这样的部分版本号。vfox-elixir 接受 `latest`（列表第一行，Linux 上是 `1.20-latest`；使用预编译构建时 `latest` 会在下载前停止）、`1.20.5` 这样的完整版本名，以及使用预编译构建时列表显示的 `1.20.5-otp-29` 这样的名称，它们带有所需的 Erlang/OTP 版本；没有 `-otp-N` 后缀的名称（如 `1.20.5`）不会列出，如果手动输入，安装会警告它可能无法用你的 Erlang/OTP 运行。所以应用会安装用户输入的任何名称，
按其他版本一样检查（不能为空、不能以 `-` 开头、不含空白、不含 `@`），并在之后从 `vfox list` 取已安装的名称，
因为通道不是已安装的名称。每个插件的[配置档案](architecture.md#插件配置档案)列出值得推荐的名称。

### 插件的环境

插件从 vfox 进程的环境里读环境变量，所以应用把设置里的额外环境传给每条 vfox 命令（见[环境](#环境)）：
`VFOX_JAVA_GITHUB_MIRROR` 与 `VFOX_FLUTTER_GITHUB_MIRROR`（加在 GitHub 地址前面的前缀，必须以 `http://` 或
`https://` 开头；vfox 会把其他值当成磁盘上的文件）、`VFOX_NODEJS_MIRROR`、`FLUTTER_STORAGE_BASE_URL` 与
`VFOX_NODEJS_LIBC`（`musl` 或 `glibc`）、`VFOX_GRADLE_MIRRORS`、`VFOX_GOLANG_MIRROR`（以 `/` 结尾）、`VFOX_PYTHON_MIRROR`、`VFOX_PYTHON_UV_BUILD_MIRROR`、`VFOX_PYTHON_USE_UV_BUILD`（`0` 或 `1`）、`VFOX_PYTHON_UV_LIBC`（`gnu` 或 `musl`）与 `VFOX_PYTHON_REGISTER_PY_LAUNCHER`（Windows 上设为 `0` 则关闭启动器注册）与 `VFOX_JAVA_JDKS_LINKS`（把 JDK 暴露给 Gradle 与 IDEA）。`PHP_WITH_PEAR`（PHP 7.4 及以后）、`PHP_WITH_MHASH`（PHP 8.4 及以后）与 `PHP_WITHOUT_PCRE_JIT`（取 `yes` 或 `no`）是 vfox-php 在 Linux 和 macOS 上的构建选项；PHP 7.4 之前默认构建 PEAR，用 `PHP_WITHOUT_PEAR` 关闭。插件的选项页签把这些开关写进同一个列表。`PHP_CONFIGURE_OPTIONS` 与 `MAKEFLAGS` 接受任意文本，所以选项页签不提供它们：在*设置 → 环境变量*里以 `KEY=VALUE` 的形式设置，应用会把这一列表传给每条 vfox 命令。vfox-dart、vfox-kotlin、vfox-dotnet、vfox-cmake、vfox-deno、vfox-scala 与 vfox-zig 不读取上述任何变量：它们的选项页签只有说明、可安装的名称与文档。vfox-groovy 读取 `VFOX_GROOVY_MIRROR`，选项页签提供 dlcdn.apache.org 这一个只保留当前发行版的 Apache 归档镜像。vfox-elixir 读取 `VFOX_ELIXIR_MIRROR`，Linux 上选项页签以 `hex` 值提供预编译构建。vfox-erlang 读取 `USE_PREBUILT_OTP`（Linux 上选项页签提供 `ubuntu-20.04`、`ubuntu-22.04` 与 `ubuntu-24.04`），`OTP_CONFIGURE_ARGS` 与 `MAKEFLAGS` 为自由文本，在*设置 → 环境变量*里设置。vfox-clang 读取 `Conda_Forge`（选项页签提供两个镜像），以及 `GITHUB_URL`（在*设置 → 环境变量*里设置，没有预设）。vfox-etcd 读取 `BUILD_WITH_FAILPOINT`，但选项页签不提供它，因为只有部分发行版能带 failpoint 构建；只有值 `yes` 会开启该构建，`1` 与 `YES` 会被拒绝，`no` 或留空则安装官方构建。vfox-cmake 的探测钩子读取 `CMAKE_HOME`，和 `PHP_CONFIGURE_OPTIONS` 一样在*设置 → 环境变量*里设置。vfox 按参数列表把搜索的答案缓存 `cache.availableHookDuration`，
与环境无关，所以更换镜像后，列表要等缓存过期才会反映出来。

### GUI 不跑的命令

| 命令 | 原因 |
| --- | --- |
| `vfox activate`、`vfox env` | Shell 集成：打印 shell 代码或会话环境。GUI 只展示[激活 shell](#激活-shell) 的方法；只有 Nushell（它的一次性命令自己写脚本）会在用户要求时[运行 `vfox activate`](#按需激活)。 |
| `vfox use --session`、`vfox exec`、`vfox cd` | 只在终端会话有意义。 |
| `vfox upgrade` | 替换 vfox 可执行文件，归包管理器或安装器管；vfox 按安装方式升级，或在用户要求时把最新版[安装](#安装-vfox)到用户目录。 |

### 安装 vfox

环境里没有 vfox、vfox 无法运行或低于 1.1.0 时，应用在用户要求时安装最新版本（`mygo/core/vfoxinstall`、
`mygo/state/installer.go`）：

1. 读取 `https://api.github.com/repos/version-fox/vfox/releases/latest`，版本须不低于 1.1.0，并按环境选取压缩包：
   `vfox_<版本>_linux_<架构>.tar.gz`（`x86_64`、`aarch64`、`armv7`、`i386`、`loong64`）、
   `…_macos_<架构>.tar.gz`（`x86_64`、`aarch64`）或 `…_windows_<架构>.zip`（`x86_64`、`aarch64`、`i386`）。
2. 说明将做什么：版本、放置 vfox 的用户程序目录（`~/.local/bin/vfox`、`%LOCALAPPDATA%\Programs\vfox\vfox.exe`，
   两处都在查找 vfox 的范围内），以及环境里现有包管理器的安装命令（`winget`、Scoop、Homebrew、apt、dnf 或 yum——它们的
   vfox 仓库不签名——和 AUR），供在终端里运行。包管理器按 shell 能找到它的地方算：WinGet 经由
   `Microsoft\WindowsApps` 里的应用执行别名找到，而查找 SDK 的命令时不算这些别名。
3. 用户确认后下载压缩包（设置了更新镜像时经由镜像），仅当其 SHA-256 与 GitHub 公布的一致才保留。取出程序写入目录
   （其他环境里经一段 shell 脚本的标准输入传送并核对大小），先写成新文件，能运行 `--version` 后才替换原有文件。不需要
   管理员权限。
4. 之后环境运行这个 vfox：清除设置里手选的可执行文件；若查找时会先找到别的 vfox，则在设置里选定它。

CI 在 Linux、macOS 与 Windows 的 runner 上，像在没有 vfox 的电脑上那样，把 GitHub 上的最新版本装进测试的家目录，
并核对安装方案列出了机器上的包管理器，其中包括 Windows Server 2025 的 WinGet
（见 [`installer_integration_test.go`](../../../mygo/state/installer_integration_test.go)）。

### 选择版本

Linux 与 macOS 上，`vfox use` 在激活 shell 外拒绝运行：

```console
$ vfox use --global maven@3.9.16
vfox requires hook support. Please ensure vfox is properly initialized with 'vfox activate'
```

vfox 只检查 `__VFOX_SHELL` 非空。`--global` 或 `--project` 下 `use` 只改对应
`.vfox.toml` 与 `~/.vfox/sdks` 或 `<项目>/.vfox/sdks` 符号链接——正是 GUI 所需——并打印
`Now using maven@3.9.16.`。GUI 因此给 `vfox use` 与 `vfox uninstall` 设 `__VFOX_SHELL=bash`
（只给它们）。卸载当前版本只有带它才会切换到另一已安装版本；没有它则 vfox 打印切换信息、以状态 1 退出，且没有当前版本。session 域无 shell 无意义，从不用。夹具：`use-global`、
`use-without-hook`。

*之后*打开的 shell 在激活 vfox 后生效；GUI 按用户的 shell 告知做法。

### 激活 Shell

`vfox activate <shell>` 认识 `bash`、`zsh`、`fish`、`pwsh`、`nushell` 与 `clink`。GUI 展示的就是
[快速开始](https://vfox.dev/guides/quick-start.html)里各自的做法（`core/vfox` 的 `Activations`）：

| Shell      | 放在哪里                     | 命令 |
| ---------- | ---------------------------- | ---- |
| Bash       | `~/.bashrc`                  | `eval "$(vfox activate bash)"` |
| Zsh        | `~/.zshrc`                   | `eval "$(vfox activate zsh)"` |
| fish       | `~/.config/fish/config.fish` | `vfox activate fish \| source` |
| PowerShell | `$PROFILE`                   | `Invoke-Expression "$(vfox activate pwsh)"` |
| Nushell    | 运行一次                     | `vfox activate nushell $nu.default-config-dir \| save --append $nu.config-path` |
| Clink      | 它的脚本目录                 | `clink info \| findstr scripts` 给出目录，把 [`clink_vfox.lua`](https://github.com/version-fox/vfox/blob/main/internal/shell/clink_vfox.lua) 放进去 |

列出哪些 shell 取决于运行 vfox 的系统：Windows 有 PowerShell、Bash（Git Bash）、Clink 与 Nushell；
macOS 与 Linux 有 Bash、Zsh、fish、Nushell 与 PowerShell。排在最前的是 `SHELL` 指出的那个（`nu` 即
Nushell），否则 Windows 为 PowerShell，macOS 为 Zsh，其他为 Bash。

CI 用真实的 vfox 在各个 shell 里执行对应的激活，并确认之后新开的 shell 能运行 SDK 的全局版本（激活之前不能）：
Linux 与 macOS 上是 Bash、Zsh、fish、Nushell 与 PowerShell，Windows 上是 PowerShell、Windows PowerShell、Git Bash
与 Nushell（见 [`activation_integration_test.go`](../../../mygo/core/vfox/activation_integration_test.go)）。Clink
的脚本不在其中。

### 查找 Shell

[`mygo/core/shells`](../../../mygo/core/shells) 像 Windows Terminal 查找 Windows 的 shell 那样查找一台机器上的
shell，判断每个是否已激活 vfox，在用户要求时在某一个里激活，并[列出](#未安装的-shell) vfox 支持而这台机器没有的 shell。
机器指本机（`shells.Local`）或应用已连接的[环境](environments.md)（`shells.Remote`）。查找 shell 不改任何东西，不运行交互式 shell，不加载 profile，不启动任何环境，
且有时间上限：总共 45 秒，其中每个 PowerShell 10 秒，其他程序 5 秒，其他环境的脚本 30 秒。

Windows 上：

| Shell | 在哪里找 | 问它什么 |
| ----- | -------- | -------- |
| PowerShell 6 及以上 | `%ProgramFiles%\PowerShell\*\pwsh.exe`（新版本在前，`-preview` 排在对应的正式版之后）；`PATH`；应用商店在 `%LOCALAPPDATA%\Microsoft\WindowsApps` 的别名，以及其下 `Microsoft.PowerShell_8wekyb3d8bbwe`、`Microsoft.PowerShell-LTS_8wekyb3d8bbwe` 与 `Microsoft.PowerShellPreview_8wekyb3d8bbwe` 文件夹里各软件包的别名；Scoop 的 shim（`SCOOP` 指向别处时也查 `%USERPROFILE%\scoop`）；`%USERPROFILE%\.dotnet\tools` 里的 .NET 工具；最后是 `%ProgramFiles(Arm)%\PowerShell` 与 `%ProgramFiles(x86)%\PowerShell` 里面向其他处理器的安装。`$PSHOME` 相同的程序算同一个安装；WindowsApps 本身的别名若没有应答，由各软件包的别名代替。 | 版本、`$PSHOME`、四个 profile 与执行策略 |
| Windows PowerShell | `%SystemRoot%\System32\WindowsPowerShell\v1.0\powershell.exe` | 同上 |
| 命令提示符 | `%SystemRoot%\System32\cmd.exe`。Clink：`Software\Microsoft\Command Processor` 的 `AutoRun` 值（先计算机后用户）、`PATH`、`%ProgramFiles(x86)%\clink`、`%ProgramFiles%\clink`、`%LOCALAPPDATA%\clink` 与 Scoop | `cmd /d /c ver`（不执行 `AutoRun`）与 `clink info` |
| Git Bash | 下列位置的 `bin\bash.exe`：`SOFTWARE\GitForWindows` 的 `InstallPath`（计算机与用户，含 `WOW6432Node` 下的）、`%ProgramFiles%\Git`、`%ProgramFiles(x86)%\Git`、`%LOCALAPPDATA%\Programs\Git`、Scoop 的 `apps\git\current`，以及 `cmd` 或 `bin` 文件夹在 `PATH` 上的便携版 Git。`C:\Windows\System32\bash.exe` 启动的是 WSL，从不当作 Bash。 | `bash --version` |
| Nushell | `PATH`、`%ProgramFiles%` 与 `%LOCALAPPDATA%\Programs` 下的 `nu`、WinGet、Cargo 与 Scoop | `nu --no-config-file`：版本与配置文件夹 |
| WSL 发行版 | 发现阶段得到的[环境](environments.md#wsl)，只列出不进入：运行中为*未知*，否则为*未运行*。它们的 shell 在各自环境里查找。 | 无 |

以上涵盖
[Windows Terminal 的配置文件生成器](https://github.com/microsoft/terminal/tree/main/src/cascadia/TerminalSettingsModel)
查找的所有位置：它内置 `System32` 里的 Windows PowerShell 与命令提示符，查找 Program Files（含 x86 与 Arm）、应用商店软件包
（正式版与预览版，没有 LTS）、.NET 工具与 Scoop shim 里的 PowerShell，以及 WSL 发行版（不含 Docker Desktop 与 Rancher Desktop
自用的）；它没有 Git Bash 的生成器。它的 Visual Studio 开发者 Shell 不列出：它们运行的就是列表中的命令提示符或 PowerShell，
用的是同样的启动文件。它的 SSH 主机与 Azure Cloud Shell 也不列出，它们不是这台机器上的 shell。

PowerShell 以 `-NoProfile -NonInteractive` 询问，并去掉启动应用的 PowerShell 会传下来的 `PSModulePath` 与
`PSExecutionPolicyPreference`；它用 base64 回答，任何代码页都能原样传回。以它自己的 `$PROFILE` 为准，因为 Windows
可能把用户的文档文件夹挪到别处（如 OneDrive）；没有按时回答的，则按 Windows 给出的文档文件夹查看。

Linux 与 macOS 上，shell 是登录 shell、`PATH`、常见文件夹（`/usr/local/bin`、`/opt/homebrew/bin`、Linuxbrew、
`~/.local/bin`、`~/.cargo/bin`、`/snap/bin`、`/usr/bin`、`/bin`）与 `/etc/shells` 指到的 `bash`、`zsh`、`fish`、
`nu` 与 `pwsh`，每个文件只列一次，不含 WSL 挂载的 Windows 盘（`/mnt/<盘符>`）。各自用 `--version` 报版本；本机上还会问
PowerShell 与 Nushell 它们的文件在哪。在其他环境里，一个 `sh` 脚本一次找出登录 shell、各 shell 及版本、启动文件、用户编号与
`os-release`，所以查看只需在那里执行一条命令，只有启动文件从别处读取的文件才需要额外命令。

默认 shell 排在最前：登录 shell（`SHELL`，否则密码数据库里的记录；在其他环境里后者优先）。Windows 上是 PowerShell 6 及以上，
否则 Windows PowerShell；由 Git Bash 启动的应用（看它的 `SHELL`）则是 Git Bash。

### 未安装的 Shell

查找 shell 时还会得出 vfox 支持而这台机器没有的 shell（`shells.Offers`），界面据此[提供](ui-spec.md#终端)每个 shell 的官方
页面（用户在显示它的设备上打开），以及系统包管理器的命令（用户复制到那台机器上运行）。应用不安装任何东西。

Windows 上不提供 Zsh 和 fish，命令都用 WinGet：

| 何时提供 | 官方页面 | 命令 |
| -------- | -------- | ---- |
| 没有 PowerShell 6 及以上时：PowerShell 7 | <https://learn.microsoft.com/powershell/scripting/install/install-powershell> | `winget install --id Microsoft.PowerShell --source winget` |
| 没有 Git Bash 时：Git for Windows | <https://gitforwindows.org/> | `winget install --id Git.Git -e --source winget` |
| 没有 Nushell 时：Nushell 0.106.0 或更高（vfox 1.1.0 的要求） | <https://www.nushell.sh/book/installation.html> | `winget install Nushell.Nushell` |
| 有命令提示符而没有 Clink 时：Clink 1.3.10 或更高（没有它，cmd 只能用全局版本） | <https://chrisant996.github.io/clink/> | `winget install --id chrisant996.Clink -e` |

Linux 与 macOS 上，缺少下列任何一个就提供它：

| 提供 | 官方页面 | macOS（Homebrew） | Linux |
| ---- | -------- | ----------------- | ----- |
| Bash | <https://www.gnu.org/software/bash/> | `brew install bash` | `apt`、`dnf` 或 `apk`：软件包 `bash` |
| Zsh | <https://zsh.sourceforge.io/> | `brew install zsh` | `apt`、`dnf` 或 `apk`：软件包 `zsh` |
| fish | <https://fishshell.com/> | `brew install fish` | `apt`、`apk`，以及仅 Fedora 的 `dnf`：软件包 `fish` |
| PowerShell | <https://learn.microsoft.com/powershell/scripting/install/install-powershell> | `brew install powershell` | Alpine：`apk add powershell`，来自社区仓库，版本可能较旧。其他发行版的软件包在微软的仓库里，所以给出该发行版的页面而不是命令：[Ubuntu](https://learn.microsoft.com/powershell/scripting/install/install-ubuntu)、[Debian](https://learn.microsoft.com/powershell/scripting/install/install-debian)、[RHEL 与 Fedora](https://learn.microsoft.com/powershell/scripting/install/install-rhel) |
| Nushell 0.106.0 或更高 | <https://www.nushell.sh/book/installation.html> | `brew install nushell` | 只给页面：Fedora（0.99.1）与 Alpine（0.104.1）自带的软件包太旧，页面给出 Nushell 自己的 apt、dnf 与 apk 仓库 |

Linux 的包管理器按 `/etc/os-release`（否则 `/usr/lib/os-release`）的 `ID` 与 `ID_LIKE` 判断：Alpine 用 `apk`，Debian、Ubuntu 及其
衍生版用 `apt`，Fedora、RHEL 及其衍生版从版本 8 起用 `dnf`（CentOS 7 与 Amazon Linux 2 用 yum，只给页面）；其他发行版以及读不到
`os-release` 的系统也只给页面。`apt` 与 `dnf` 的命令前加 `sudo`，除非这台机器的命令以 root 运行（多数容器如此）；`apk` 的命令
不加（Alpine 上以 root 运行）。

### 激活状态

| 状态 | 含义 |
| ---- | ---- |
| `active` | shell 的某个启动文件激活了 vfox。 |
| `inactive` | 没有任何文件激活，或有东西让它不生效（见附注）。 |
| `notNeeded` | 没装 Clink 的 cmd：全局版本经由用户的 `PATH`（`vfox use --global` 写入注册表）到达新窗口（项目与会话版本需要 Clink）。 |
| `unknown` | 无法判断：启动文件读不了、`ZDOTDIR` 推算不出，或条目是运行中的 WSL 发行版。 |
| `notRunning` | 未运行的 WSL 发行版。 |

`vfox doctor` 说的是发问的进程，无法得知终端是否激活 vfox，所以应用读启动文件（UTF-8，或带字节顺序标记的 UTF-16）。
某行激活某个 shell，是指命令里 `vfox`（带路径或不带、加引号或不加）后面接 `activate <shell>`；注释（含 PowerShell
的多行注释）不算。Nushell 是否激活，看 `config.nu` 或 `env.nu` 是否读取 `vfox.nu`（一次性命令把它写进配置文件夹），或该文件
是否在 `autoload` 文件夹里。Bash、Zsh 与 fish 的启动文件用 `source` 或 `.` 读取的家目录下的文件也会跟进，最多三层。

| Shell | 命令行写入 | 另外读取 |
| ----- | ---------- | -------- |
| Bash | `~/.bashrc` | `/etc/bash.bashrc`、`/etc/bashrc`；登录 shell 还读登录文件与 `/etc/profile` |
| Git Bash | `~/.bashrc`，家目录为 `HOME`，否则 `HOMEDRIVE` 与 `HOMEPATH`，否则 `USERPROFILE` | 登录文件、Git 的 `etc\bash.bashrc` 与 `etc\profile` |
| Zsh | `${ZDOTDIR:-~}/.zshrc`；`ZDOTDIR` 可能来自 `.zshenv` | `.zshenv`、`/etc/zshenv`、`/etc/zshrc` 与 `/etc/zsh/`；登录 shell 还读 `.zprofile` 与 `.zlogin` |
| fish | `${XDG_CONFIG_HOME:-~/.config}/fish/config.fish` | 用户与 `/etc/fish` 的 `conf.d/*.fish` |
| PowerShell | `$PROFILE`，Linux 与 macOS 上如 `~/.config/powershell/Microsoft.PowerShell_profile.ps1` | 另外三个 profile |
| Nushell | `%APPDATA%\nushell`、`~/.config/nushell`（macOS 上 `~/Library/Application Support/nushell`）或 `XDG_CONFIG_HOME` 下的 `config.nu` | `env.nu`、`autoload/vfox.nu` |
| Clink | `clink info` 给出的某个脚本目录里的 `clink_vfox.lua`（否则看配置目录、Clink 目录与 `CLINK_PATH`） | cmd 的 `AutoRun`，它要启动 Clink |

此外用户应当知道的事，以附注给出，由界面说明：

- **执行策略**：`Restricted` 或 `AllSigned` 下 PowerShell 不运行任何 profile。
  `Set-ExecutionPolicy -ExecutionPolicy RemoteSigned -Scope CurrentUser` 允许用户自己的 profile。
- **Bash 的登录文件**：Git Bash 与 macOS 的终端、WSL 发行版和 [SSH 主机](environments.md#ssh-主机)把 Bash 当作登录 shell 启动，读取 `~/.bash_profile`、
  `~/.bash_login`、`~/.profile` 中第一个存在的，只有该文件加载 `~/.bashrc` 时才会读它。三者都不存在时，Git for Windows
  会写一个加载它的 `~/.bash_profile`，macOS 不会。否则 `~/.bashrc` 里的命令到不了这些终端，要在登录文件里加
  `test -f ~/.bashrc && . ~/.bashrc`。WSL 与经 SSH 的 Linux 主机上没有登录文件时按会加载处理。
- **Git Bash**：vfox 1.1.0 把 Git Bash 的原生终端（mintty）当作非交互环境，在那里什么都不问，所以要写明版本
  （`vfox use nodejs@24.11.1`）；[1.1.0 之后已修复](https://github.com/version-fox/vfox/pull/763)。
- **Clink**：没有注入它的 `AutoRun` 时，新开的 cmd 窗口不会启动它（`clink autorun install`）。
- **Nushell**：`config.nu` 读取的 `vfox.nu` 缺失，Nushell 会因此报错。
- 读不了的启动文件，或推算不出的 `ZDOTDIR`。

### 按需激活

只有用户要求并确认后，激活才会改文件：

- Bash、Zsh、fish 与 PowerShell：在启动文件末尾追加一条说明谁添加的注释和命令行；文件及其文件夹缺失时创建，保留原内容、
  编码（Windows PowerShell 写出的 UTF-16）与换行符（Windows 上新建的 profile 用 CRLF）；shell 已激活 vfox 时什么都不做。
- Nushell：先 `mkdir $nu.default-config-dir`，并让 `config.nu` 以换行结束（否则 vfox 追加的注释会接在最后一行后面），
  再用 `nu --no-config-file` 运行一次性命令，vfox 所在目录排在 `PATH` 最前。`vfox.nu` 缺失时只重新写脚本，不动 `config.nu`。
- Clink：什么都不改，由用户把脚本复制进目录。
- WSL 发行版在其自身环境里激活。

CI 在 Linux、macOS 与 Windows 的 runner 上查找它们的 shell，并用真实的 vfox 与 Nushell 在启动文件位于测试家目录里的那些
shell 中激活，然后在 runner 用户自己的家目录里激活每个 shell（见
[`integration_test.go`](../../../mygo/core/shells/integration_test.go)）。单元测试用假的注册表、文件夹与
程序模拟 Windows，并用本机的 shell 运行其他环境的脚本。

### 下载进度

安装时按行（按 `\r` 分）读标准错误，匹配
`Downloading\.\.\.\s+(\d{1,3})%`。展示末值为确定进度，不记入可见日志。夹具：`install`。

安装的阶段由这些行得出：`Preinstalling …`（查找软件包）、进度条（下载）、`Verifying checksum …`、`Unpacking …` 与
`Install … success!`；版本走一遍，插件要求的每个附加文件再从 `Preinstalling` 走一遍。进度条写到标准错误，其他行写到
标准输出，两路分开读取，所以进度条的重绘可能晚于 vfox 随后说的话到达，第一次重绘也可能早于 `Preinstalling`：下载只接在查找
之后，下载之后也不会回到查找。

### 取消

运行中命令靠终止 vfox 取消（Unix `SIGTERM`，Windows kill）；任务按取消计，不论
exit code。中断的 `vfox install` 残留取决于版本：

- 信号结束 vfox。部分目录保留，旁有 `.v-<版本>.installing` 标记；
  `vfox list` 不显示该版本，下次安装同版本先清理。

另一 vfox 进程（如终端）正安装同版本时拒绝安装：
`cannot install <名称>@<版本>: installation is in progress or cannot be locked: …`。

## 已知问题

这些对 vfox 1.1.0 成立。

- `vfox add a b` 按插件报告失败但 exit 0。GUI 一次只加一个插件。
- 插件 pre-install hook 连不上网（如坏代理），`vfox install` 可能报
  `Install maven@ success!` 而版本为空。任务输出与 exit code 一起作为用户所见。
- `vfox config` 未知键静默成功。1.1.0 起只写被设置的键，把节、列表、表格当键、错误的布尔值与时长都以上述消息拒绝。
- 下载失败会写明 HTTP 状态（`unexpected HTTP status 403 Forbidden for <url>`），并隐去 URL 里的凭据
  （`user:xxxxx@host`、`?token=****`）。
- `vfox current` 原样打印存储的名称（没有前导 `v`）；`uninstall`、`info`、`doctor` 与 `use` 在不指代别的名称时
  接受习惯上的前导 `v`。
- `vfox add --source <路径>.lua` *搬走*文件：重命名到临时目录（`~/.vfox/tmp`，旧
  `~/.version-fox/tmp` 存在则彼处），用户文件消失；跨文件系统（如 tmpfs 的 `/tmp`）
  重命名失败。本地 `.zip` 与 URL 只读。GUI 把本地 `.lua` 拷贝到 vfox 临时目录下新目录
  再传拷贝；vfox 从不清理其名不以日期开头的目录。
- 输出分两流：`vfox --version` 走标准输出，进度与用法错误走标准错误，命令返回的错误
  走标准错误（见[输出约定](#输出约定)）。

## 对真实 vfox 测试

跑真实 vfox 的测试不得碰测试者本机 vfox 安装。`HOME` 指向全新空目录跑 vfox，不设
`VFOX_HOME`。[`shared/test-plugin`](../../../shared/test-plugin) 离线插件加本地 HTTP
服务器覆盖仓库、添加插件、搜索、带下载进度安装、使用、卸载、移除，全离线。

## 更新本契约

vfox 变化时，`vfxtool capture` 重抓输出，更新 `cases.json` 与本文，跑解析器测试。见
[`shared/fixtures/README.zh-CN.md`](../../../shared/fixtures/README.zh-CN.md)。
