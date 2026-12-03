# vfox CLI contract

> [简体中文](../../zh-CN/dev/vfox-cli-contract.md)

This document specifies how vfox-plus drives the vfox command
line tool: which commands it runs, in which environment, how it reads their
output and how it reports errors. It describes **vfox 1.1.0**; the captured
outputs are in [`shared/fixtures`](../../../shared/fixtures), together with the
expected parser results in `cases.json`.

The minimum supported vfox version is **1.1.0**: 1.1.0 adds the link,
doctor, alias, path.mode, install --use commands and the plugin Detect and
Fingerprint hooks the application relies on. An earlier vfox is
[read only](environments.md#vfox-in-an-environment): the application lists what
it has and changes nothing with it.

## Running vfox

### Process

- Spawn the executable directly, with an argument vector. Never go through a
  shell, so that names and versions cannot be interpreted by it.
  In another environment than the computer, the command goes through a fixed shell script that
  passes the arguments on [as they are](environments.md#running-commands).
- Close standard input immediately. vfox detects that it does not run in a
  terminal and then never prompts; an open stdin would make an unexpected
  prompt hang.
- Read standard output and standard error as UTF-8, replacing malformed bytes.
- Validate user-provided values before passing them: plugin names match
  `^[A-Za-z0-9][A-Za-z0-9._+-]*$`, versions must not start with `-` and must not
  contain whitespace or `@`, configuration keys are dot-separated identifiers.
  This prevents option injection such as a plugin called `--all`.

### Environment

Start from the environment of the GUI, then:

| Variable                                                  | Action      | Why                                                                                                                                  |
| --------------------------------------------------------- | ----------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| `__VFOX_SHELL`, `__VFOX_PID`, `__VFOX_CURTMPPATH`, `__VFOX_INITIALIZED` | remove      | Set by an activated shell. A GUI started from such a terminal would otherwise act on that terminal's session scope.                   |
| user-defined variables (`extraEnvironment` setting)      | add         | Download mirrors such as `VFOX_NODEJS_MIRROR` live in shell profiles, which desktop launchers do not read.                           |
| `NO_COLOR`                                                | set to `1`  | Disables colours in most output (<https://no-color.org>).                                                                             |
| `__VFOX_SHELL`                                            | set to `bash`, for `vfox use` and `vfox uninstall` | See [Selecting a version](#selecting-a-version).                                                                  |

Everything else passes through, including `VFOX_HOME`: when it is set, vfox
keeps plugins, caches and its configuration in that shared directory rather than
in `~/.vfox`.

### Working directory

vfox reads the *project* configuration (`.vfox.toml`, and legacy files such as
`.nvmrc` when enabled) from its working directory, without looking at parent
directories. Run every command that is not about a project in a directory that
cannot contain such files: **the filesystem root** (`/` on Unix, the system
drive root such as `C:\` on Windows). Do not use the home
directory: users of asdf often have a `~/.tool-versions`.

Commands for a project scope run in the project directory.

### Session directories

Every vfox invocation creates `<home>/.vfox/tmp/<yyyymmdd>-<pid>` (`~/.vfox/tmp`
on Unix, `%USERPROFILE%/.vfox/tmp` on Windows), where `<pid>` is
the PID of its parent process. Because the GUI spawns vfox directly, all
invocations share one directory per day; vfox removes stale ones itself.

## Output conventions

- Errors returned by a command are printed with exit code 1 to **standard
  error**. What a command prints before it fails, such as the reason why an
  installation failed, stays on standard output.
- Usage errors (`cli.Exit`) are printed to **standard error**, with exit code 1.
- The download progress bar is printed to **standard error**. It ignores
  `NO_COLOR`, contains ANSI colour codes and redraws itself with carriage
  returns: `\rDownloading...  42% [====>     ] (1.2 MB/s) [3s:4s]\r      \r`.
- Tree and status characters are UTF-8 (`├ └ │ ─ ┬ ✓ ✗ —`).

Parsers therefore:

1. strip ANSI escape sequences (CSI, OSC and two-byte escapes) even with
   `NO_COLOR`;
2. split lines on `\n` **and** on a lone `\r`;
3. skip every line they do not recognise instead of failing.

### Errors

The message shown to the user for a failed command (exit code ≠ 0) is computed
from its output:

1. Take the meaningful lines of standard output followed by those of standard
   error: non-blank and not a download progress line.
2. Use the last line, unless it is the generic trailer `failed to install …`
   and there is a line before it, which is then more specific
   (`failed to download maven@3.9.16 file, err:unexpected EOF`). Since vfox
   1.0.13 the trailer is on standard error and that line on standard output.
3. If no line is left, report the exit code.

An error that a hook of a plugin raises is printed with a Lua traceback:

```text
plugin [PreInstall] method error: ~/.vfox/plugin/java/hooks/pre_install.lua:42: No JDK found for 99-tem on linux/amd64. …
stack traceback:
	[G]: in function 'error'
	~/.vfox/plugin/java/hooks/pre_install.lua:42: in main chunk
	[G]: ?
```

so that rule 1 also leaves out the `stack traceback:` line and the tab-indented lines
after it, and the file and the line number of `plugin [<hook>] method error:` are
dropped: what remains is the sentence of the plugin, `No JDK found for 99-tem …`,
instead of `[G]: ?`. This matters for installing by name, where a typo is the
plugin's to report. Fixture: `install-plugin-error`.

If the executable cannot be started at all, report vfox as missing.

## Queries

Queries are read-only and may run concurrently.

### Version

```console
$ vfox --version
vfox version 1.1.0
```

The version is the first `\d+.\d+.\d+…` token. Fixture: `version`.

### Installed SDKs: `vfox list` and `vfox current`

Both commands are run; their results are merged by plugin name.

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

Lines matching `^([│ ]*)[├└]─[─┬](.+)$` are items; the length of the first
group divided by two is the depth. Depth 0 is a plugin (a leaf `├──name` is a
plugin without versions), depth 1 a version of the last plugin. Since vfox
1.1.0 a version carries its link and alias annotations, which are left out:
`17-system (linked → /usr/lib/jvm/java-17) [alias: j17]` parses as
`17-system`. Order is preserved. When no plugin is installed, `vfox list` fails with
`you don't have any sdk installed yet` while `vfox current` prints nothing; this
is an empty result, not an error. Fixtures: `list`, `list-empty`.

```console
$ vfox current
maven -> 3.9.16
mvn2 -> N/A
nodejs -> 24.11.1
```

Each line is `<name> -> <version>` or `<name> -> N/A`. A vfox after 1.1.0 adds
why where a version is asked for and not installed, as in
`ninja -> N/A (1.11.1 in project scope, not installed)`
([version-fox/vfox#850](https://github.com/version-fox/vfox/pull/850)); that line
has no version either. vfox 1.0.x prefixes the version with a `v`, which is
stripped again; vfox 1.1.0 prints the stored name verbatim. `vfox current <sdk>`
prints `-> <version>` for one plugin.
`vfox current` reflects the scope chain global < session < project, which is
why it must run in `/`. Fixtures: `current`, `current-unset`, `current-empty`.

### Plugin information

```console
$ vfox info nodejs --format '{{.Name}}{{"\x1f"}}{{.Version}}{{"\x1f"}}{{.Homepage}}{{"\x1f"}}{{.InstallPath}}{{"\x1f"}}{{.Description}}'
```

The Go template separates the fields with the ASCII unit separator `0x1F`, which
cannot occur in them. The description is the last field and may contain line
breaks; join any further fields back into it. Fixtures: `info`, `info-unknown`.

`vfox info <name>@<version>` prints the installation directory of a version, or
`notfound`. Fixtures: `info-version-path`, `info-version-not-installed`.

`vfox info --json <name>[@<version>]` answers a JSON object with at least
`name`, `version`, `installed`, `origin` (`installed` or `linked`), `target`
(the linked directory, empty for installs) and `home` (the runtime directory,
for example `JAVA_HOME`). The GUI reads `origin` and `target` to tell linked
versions apart. Fixture: `info-json`.

### Installable versions

```console
$ vfox search nodejs
Available versions:
 - 26.12.0 [npm 11.20.0]
 - 24.22.0 (LTS) [npm 11.19.1]
 - 3.9.16 (installed)
```

Because standard output is not a terminal, vfox prints the plain list instead of
the interactive picker. Each entry starts with ` - ` and has the form
`<version>[ (<note>)][ [<tool> <version>,…]][ (installed)]`, parsed from the
right: the `(installed)` suffix, then the bracketed additions (comma-separated,
each `<tool> <version>`, the version may be empty), then a parenthesised note.
The version is the first token. Fixtures: `search-maven`,
`search-maven-installed`, `search-nodejs`, `search-unknown`.

The installed state of a version should be taken from `vfox list` rather than
from `(installed)`, so that it stays current without searching again. A search
may take seconds, because plugins fetch the list from the network unless vfox
has it cached (`cache.availableHookDuration`).

#### Search arguments

```console
$ vfox search java
$ vfox search java tem
$ vfox search java all
```

Whatever follows the plugin name is handed to the plugin's `Available` hook as
`ctx.args`; most plugins ignore it, but vfox-java takes the short or the long name
of a distribution (`tem`, `temurin`), or `all`, and lists that distribution
instead of OpenJDK from jdk.java.net, which is what it lists without an argument
(on Linux for loong64 `loongnix`, `lnxabi1` and `lnxabi2`). vfox caches the answer
once per list of arguments. The application passes one argument, taken from the
choices of the [profile](architecture.md#plugin-profiles) of the plugin, and none for the
default. Each argument is checked like a plugin name is: not empty, not starting
with `-`, without whitespace or control characters. The list of `java all` has 2,683
entries, the notes have the forms `LTS`, `JavaFX` and `LTS, JavaFX`, and the
version names carry the distribution: `21.0.12.1+1-tem`, `25.0.4+9-librca-fx`.
Fixtures: `search-java`, `search-java-tem`, `search-java-all`, `search-flutter`
(whose notes are channels, with `[dart <version>]` as the bundled tool, an empty
`[dart ]` for the oldest releases, and `(OpenHarmony)` for the builds of the fork).

### Plugin registry

```console
$ vfox available
AVAILABLE PLUGINS

  bun                 ✗  https://github.com/arfaWong/vfox-bun
  nodejs              ✓  https://github.com/version-fox/vfox-nodejs

  Use 'vfox add <plugin>' to install
```

Entries match `^\s+(\S+)\s+([✓✗])\s+(\S+)\s*$`: name, official (✓) and
homepage. Fixture: `available`.

### Configuration

```console
$ vfox config --list
plugin.http.timeout = 0s
proxy.url =
proxy.enable = false
…
```

Each line is `<key> = <value>`; the value may be empty. Unknown keys must be
shown and editable as text, so that the GUI keeps working when vfox adds
settings. The keys of vfox 1.1.0:

| Key                           | Type                                  | Notes                                             |
| ----------------------------- | ------------------------------------- | ------------------------------------------------- |
| `proxy.enable`                | `true` / `false`                      |                                                   |
| `proxy.url`                   | URL                                   |                                                   |
| `registry.address`            | URL                                   | Empty means the official registry.               |
| `storage.sdkPath`             | directory                             | Must exist and be writable.                      |
| `legacyVersionFile.enable`    | `true` / `false`                      | `.nvmrc`, `.node-version`, `.sdkmanrc`, `gradle/wrapper/gradle-wrapper.properties`, … |
| `legacyVersionFile.strategy`  | `specified` / `latest_installed` / `latest_available` |                                  |
| `cache.availableHookDuration` | duration (`12h`), `-1` forever, `0` off |                                                |
| `plugin.http.timeout`         | duration, `0s` = default (30 s)       |                                                   |
| `plugin.http.downloadTimeout` | duration, `0s` = default (30 min)     |                                                   |
| `gitignore.enable`            | `true` / `false`                      | Adds `.vfox/` to `.gitignore` for project scopes. |
| `diagnostics.onUse`           | `true` / `false`                      | Warn about shadowed and drifted SDKs on `vfox use`. |
| `diagnostics.ignore`          | list, for example `[]`                | Finding IDs not to report.                        |
| `path.mode`                   | `legacy` / `baseline` / `aggressive`  | `baseline` is the default since 1.1.0; see [PATH order](#path-order). |
| `path.preserve`               | list of directories                   | Directories that stay in front with `baseline` and `aggressive`. |
| `aliases`                     | map, for example `map[]`              | Version aliases; edited through `vfox alias`, not by hand. |

`vfox config <key> <value>` sets a value and `vfox config --unset <key>` resets
it. Since 1.1.0 vfox writes only the key it sets, keeping comments and the
other keys untouched. Invalid values fail with vfox's message, for example
`cache.availableHookDuration: time: invalid duration "notaduration"` (fixture
`config-set-invalid-duration`). Setting a section, a list or a table as a key
fails (`aliases holds a list or a table, which cannot be set from the command
line: edit …`), so that `diagnostics.ignore`, `path.preserve` and `aliases` can
only be reset: the parser marks them as lists (as every value printed as `[…]`
or `map[…]`), and an interface offers no field for them. Unsetting a missing key
succeeds without rewriting the file. An unknown key is **silently accepted**
(exit code 0), so only offer keys that `--list` printed. Fixtures:
`config-list`, `config-set`, `config-get`.

### Health, aliases and linked versions

```console
$ vfox doctor --json
{"ok": true, "findings": []}
$ vfox alias list
java@j17 -> java@17.0.9-tem
```

`vfox doctor [--json] [<sdk>[@<version>]]` checks vfox and the installed SDKs.
The human output says `No problems found.` or `Found … errors, … warnings and …
notices.` with a `fix:` per finding; `--json` answers
`{"ok": bool, "findings": [{id, severity, sdk, version, message, detail, hints,
fix, ignored}]}` (`sdk`, `version`, `detail`, `hints`, `fix` and `ignored` are
left out when empty) and exits 1 only on unignored errors, with the report on
standard output all the same. The application therefore reads the report whether
vfox exits with 0 or 1; another exit code, or 1 without a report, is a failure.
`--adopt` only writes the receipts that are missing (of versions from before
vfox kept receipts), so that drift can be detected later.

The findings of vfox 1.1.0, with the facts of `detail`, and what the
application can do about each (`vfox.DoctorFinding.Action`, the same in every
interface):

| ID | Severity | `detail` | `fix` | Action |
| --- | --- | --- | --- | --- |
| `sdk.drift` | `warn` installed, `info` linked | each changed fact: `{"head": "<was> -> <now>"}` (`<now>` empty where the plugin cannot read it) | `vfox install --reinstall <sdk>@<version>`; none for a linked one, which vfox does not own | reinstall; none for a linked one |
| `sdk.no-receipt` | `info` | | `vfox doctor --adopt <sdk>@<version>` | adopt |
| `sdk.fingerprint-failed` | `warn` | | | none |
| `sdk.link-dangling` | `error` | `{"target": "<folder>"}` | `vfox uninstall <sdk>@<version>` | unlink |
| `sdk.payload-empty` | `error`, or `warn` where the folders are there | `{"directories": "…"}` | `vfox install --reinstall …` for an installed one that has none of its commands; none otherwise | reinstall with that fix; none |
| `sdk.envkeys-failed` | `error` | | | none |
| `sdk.install-interrupted` | `warn` | | `vfox install <sdk>@<version>` | install |
| `sdk.plugin-missing` | `warn` | | `vfox add <sdk>` | add the plugin |
| `plugin.incompatible` | `warn` | | `vfox upgrade` | none: vfox is upgraded the way it was installed |
| `alias.dangling` | `warn` | | `vfox alias unset <sdk> <alias>` | remove the alias |
| `path.shadowed` | `warn`, or `info` where kept in front on purpose | `directory`, `commands`, `winner`, `source` | | none |
| `path.unusable` (after 1.1.0) | `error` or `warn` | `path` | | none |

Only the plugins with a `Fingerprint` hook can drift: vfox-flutter records the
commit of the checkout (`head`), which `flutter upgrade` moves, and
vfox-gradle the launcher jar (`launcher`). vfox removes the old copy before it
reinstalls a version, so a reinstall whose download fails leaves no version; the
interfaces say so before. `diagnostics.ignore` silences a finding, which is then
`ignored`.

The application asks for the report when the overview shows it, and again, if it
did, after a task, a change of the vfox executable or of its configuration, on a
refresh, and when a window that gets the focus or a resumed application finds it
older than it wants. It never asks a vfox that is too old.

The application runs vfox outside of an activated shell (see
[Environment](#environment)), so vfox always finds `path.not-activated`: an
`error` with exit code 1 on Linux and macOS, a `warn` on Windows. It describes
the process that asks, not the terminals of the person, to whom the overview
shows the activation line. The application leaves it out and works `ok` out
again from the findings that are left. Fixtures: `doctor` and `doctor-json` (in
an activated shell), `doctor-json-not-activated` (as the application runs it).
CI runs the check with the real vfox on Linux, macOS and Windows
([`activation_integration_test.go`](../../../mygo/core/vfox/activation_integration_test.go)).

`vfox alias list [<sdk>]` prints `<sdk>@<alias> -> <sdk>@<version>` per line,
or `No aliases defined. …` when there are none. `vfox alias set <sdk> <alias>
<version>` names an installed version and `vfox alias unset <sdk> <alias>`
removes it; aliases work wherever a version does (`use`, `uninstall`, `info`)
and are never written to `.vfox.toml`. Fixture: `alias-list`.

`vfox list` marks linked versions (`17-system (linked → /opt/jdk)`) and their
aliases (`[alias: j17]`); the parser keeps only the version name.
`vfox info --json` tells them apart with `origin` and `target`.

### Projects

A project is a folder with a `.vfox.toml`, whose `[tools]` names the version of each plugin, as a
string or as a table with a `version`:

```toml
[tools]
nodejs = "24.11.1"
java = { version = "21-tem" }
```

The application reads the file, at most 256 KiB, with a TOML parser as vfox does, and then asks vfox
what is in effect there: `vfox current`, run in the folder, prints each plugin with its version, or
`N/A` where the version of the file cannot be used: it is not installed, or it is written in part
(`21`) or as an alias, which vfox 1.1.0 does not resolve there. Such a tool is missing. For it the
application offers the installed versions that the written version names in part or by an alias (`21`
names `21.0.8`), to use in the project; without any, `vfox install --yes <plugin>@<version>`, which
adds a missing plugin first. It never runs `vfox install --all`.

### SDKs on the machine

What is already on the machine is listed, without linking anything, by `vfox link --detect <sdk>`
without `--yes`, which exits with 1 since nobody can confirm it:

```console
$ vfox link --detect java
Skipping 17.0.12: /opt/jdk-17 is already linked as 17-system
Skipping 21.0.12.1+1-tem: a version of that name is already installed
Found:
  java@21.0.4-ms  /opt/jdk-21  (Microsoft JDK (LTS))
Use the -y flag to link what was found in non-interactive environments
```

The last line goes to standard error, the others to standard output. The `Detect` hooks of the plugins
find the installs; vfox leaves out, with a `Skipping` line before `Found:`, those that it knows:

| Line | Reason |
| --- | --- |
| `Skipping <name>: a version of that name is already installed` | installed |
| `Skipping <name>: <path> is already linked as <version>` | linked |
| `Skipping <name>: an alias of that name already points to <version>` (after 1.1.0) | alias |

Each install that is offered is `<sdk>@<name>` (vfox writes the name of the SDK in lower case), two
spaces, the path, which may hold spaces and parentheses, and optionally two spaces and a note in
parentheses. Without anything new vfox says `No new <sdk> installations found.` and exits with 0; with
`Skipping` lines before it, too. A plugin without the `Detect` hook says
`<sdk>: the plugin cannot detect SDKs installed elsewhere` and exits with 1. The names that a plugin
returns are names that vfox takes (`^[A-Za-z0-9][A-Za-z0-9._+-]*$`, not `latest`). The plugins of the
version-fox organisation that have the hook are vfox-clang, vfox-cmake, vfox-dart, vfox-deno,
vfox-dotnet, vfox-elixir, vfox-erlang, vfox-etcd, vfox-flutter, vfox-golang, vfox-gradle, vfox-groovy,
vfox-java, vfox-kotlin, vfox-maven, vfox-nodejs, vfox-php, vfox-python, vfox-scala and vfox-zig.
Fixtures: `detect-system-*`.

On Windows, vfox 1.1.0 gives plugins an `io.popen` handle without `lines`, so the detection of
vfox-java and vfox-golang, which read lines, fails: `plugin [Detect] method error: …: attempt to call a
non-function object` with a traceback, on standard error, exit 1
([version-fox/vfox#751](https://github.com/version-fox/vfox/pull/751) fixes it after 1.1.0). The
application recognises it (`vfox.ErrDetectBrokenOnWindows`) and says to link the folder by hand.

One find is linked with `vfox link <sdk>@<name> <path>`, with the name the person chooses, which may
differ from the one that was found. vfox refuses a name of an installed version, and a linked one
without `--force`, but vfox 1.1.0 links a name that an alias of the plugin has, and the alias no longer
works (a later vfox refuses it). The application therefore checks the name against `vfox alias list
<sdk>` first. `--yes` links everything that was found, without that check on 1.1.0.

The application looks with every plugin that is added and may have the hook (a plugin whose files show
none is not run), a few at once, and keeps what it found until a task, vfox or its configuration change
it. It also looks for the commands that the [profiles](profiles.md#the-format) name (`commands`) on
the PATH of the environment, to suggest the plugins that are not added: on the computer in the folders
of PATH, in another environment with one shell script. It leaves out the files below `.vfox` and
`.version-fox`, which vfox puts on PATH, on Windows the aliases of `Microsoft\WindowsApps`, which open
the Store, on macOS the `java` and `javac` stand-ins without any JDK, and in a distribution of WSL the
programs of the Windows drives.

The plugins find only what they know of, and only once they are added. So the application also looks,
without running anything, in the places that the profiles name for each plugin
([installs](profiles.md#installs)), such as those of nvm, fnm, Volta, SDKMAN!, asdf, mise, pyenv,
conda, Homebrew, apt, Scoop and the installers of Windows and macOS (`mygo/core/installs`): on the
computer with the file system, in another environment with one shell script (`env.FindInstalls`, one
run for forty places), whose drives of Windows in a distribution of WSL it leaves out. An install is
a folder that holds a program of its rule; its version is read from its name, from a file or file
names in it, or from the database of dpkg. What leads to the same folder, such as a link of
`update-alternatives` or `current` of SDKMAN!, is one install, and what vfox manages is left out.
By SDK, the application shows these installs together with what the plugins detect (a plugin's name
for an install comes first) and, for a plugin that is not added, its commands on the PATH:

- An install whose folder a linked version names already is left out.
- A folder that holds other programs besides the SDK, such as `/usr`, `/usr/local`,
  `/opt/homebrew`, the home folder or a shim folder of Windows, is shown but not offered to be
  linked, since vfox would put all of its programs first on the PATH.
- Linking proposes a name that no installed version has: the name of the plugin, or the version, then
  `<version>-<source>`, and `system` without a version. The name is checked against the aliases as
  above.
- For a plugin that is not added, the application adds it with `vfox add <name>` and then links.

CI looks for the SDKs that other tools installed on its runners on Linux, macOS and Windows, which
come with several, such as their JDKs and Python or CMake, .NET and Node.js, and fails when it misses
one of those (see [`machine_integration_test.go`](../../../mygo/core/installs/machine_integration_test.go)).

### PATH order

`path.mode` decides what stays in front of the vfox directories: `legacy` keeps
everything (the behaviour before 1.1.0), `baseline` (the default since 1.1.0)
keeps only what was added after activation, and `aggressive` keeps only
`VIRTUAL_ENV`, `CONDA_PREFIX` and `path.preserve`. When `node` or `java` is not
the one just selected, `vfox doctor` reports `path.shadowed` with the plugin
`shadowHints` explaining the other manager.

## Commands

State-changing commands run through the task queue, one at a time in each
[environment](environments.md), with their output streamed to the user.

| Operation        | Command line                                         | Working directory | Notes |
| ---------------- | ---------------------------------------------------- | ----------------- | ----- |
| Install          | `vfox install --yes <name>@<version>`                | `/`               | Progress on standard error. Without a version vfox fails (`install-without-version`). The version may be any name the plugin resolves, see [Names that the plugin resolves](#names-that-the-plugin-resolves). |
| Install and use  | `vfox install --yes --use <name>@<version>`          | `/`               | Like Install, then switches to it in the session scope like `vfox use`. Needs `__VFOX_SHELL` for the switch; without one the install succeeds and the switch fails. |
| Reinstall        | `vfox install --yes --reinstall <name>@<version>`    | `/`               | Replaces an installed version with a fresh copy, for drifted SDKs (`flutter upgrade` moved it in place). Refuses linked versions. |
| Uninstall        | `vfox uninstall <name>@<version>`                    | `/`               | Accepts a leading `v` (`v24.11.1`). Uninstalling the current version makes vfox switch to another installed one, removing aliases that point at it. The switch needs `__VFOX_SHELL`; without it vfox exits with status 1 after the uninstall. |
| Use (global)     | `vfox use --global <name>@<version>`                 | `/`               | Needs `__VFOX_SHELL`, see below. Aliases work as versions (`java@j17`). Prints shadow and drift warnings (disable with `diagnostics.onUse false`). |
| Use (project)    | `vfox use --project <name>@<version>`                | project directory | Writes `.vfox.toml`, links `.vfox/sdks`, may edit `.gitignore`. |
| Stop using       | `vfox unuse --global <name>`                         | `/`               | |
| Remove from project | `vfox unuse --project <name>`                     | project directory | Takes the tool out of `.vfox.toml`, and its link out of `.vfox/sdks`. |
| Link             | `vfox link <name>@<version> <path>`                  | `/`               | Uses the SDK at `path` (its `bin` directory) as `version`; `--force` repoints a linked version. Uninstalling removes the link only. vfox 1.1.0 does not check the name against the aliases, see [SDKs on the machine](#sdks-on-the-machine). |
| Link detect      | `vfox link --detect <name> [--yes]`                  | `/`               | Lets the `Detect` hook of the plugin find [SDKs on the machine](#sdks-on-the-machine) and links them; `-y` links everything without asking. |
| Alias set        | `vfox alias set <sdk> <alias> <version>`             | `/`               | Names an installed version, for example `java@j17`. |
| Alias unset      | `vfox alias unset <sdk> <alias>`                     | `/`               | Removes the alias. |
| Doctor adopt     | `vfox doctor --adopt [<sdk>[@<version>]]`            | `/`               | Writes the missing receipts of versions installed before vfox kept them, so that drift can be detected later. |
| Add plugin       | `vfox add <name>`                                    | `/`               | |
| Add from source  | `vfox add --source <url-or-path> [--alias <alias>] [<name>]` | `/`       | The name defaults to the plugin's own. Pass a copy of a local `.lua` file, see [the quirks](#known-quirks). |
| Remove plugin    | `vfox remove --yes <name>`                           | `/`               | Also deletes every installed version. Without `--yes` it fails (`remove-without-yes`). |
| Update plugin    | `vfox update <name>`                                 | `/`               | Falls back to the plugin `manifestUrl` when the registry misses it. |
| Update all       | `vfox update --all`                                  | `/`               | |

Options always precede the positional arguments.

### Names that the plugin resolves

`<version>` is not only a name from the list of a search. The plugin's `PreInstall`
hook turns what it gets into a package, and the plugins of the version-fox
organisation understand more than a listed name: vfox-nodejs takes the start of a
release (`24`, `24.21`) and `latest`; vfox-flutter takes the channels `stable` and
`beta`, with an architecture suffix, and installs the release a channel points to
under the name of that release; vfox-java takes a version and a distribution
(`21-tem`, `temurin-21`, `21.0.8-tem`, `21-zulu-fx`) or an early-access build
(`28.ea-open`); vfox-gradle takes `latest` besides the listed releases;
vfox-golang takes `latest` and release candidates such as `1.27rc3`; vfox-python takes `latest`, a partial release such as `3.13` or `3.13t`, and the full name of a GraalPy release such as `graalpy-24.2.0`. vfox-maven and vfox-php take `latest` besides the listed releases;
vfox-php takes `-zts` names on Linux and macOS, such as `8.5.12-zts`, and `-nts` names on
Windows. vfox-dart takes the channels `stable`, `dev` and `beta`, which resolve to the newest version on that channel, and lists a version once for every channel it is published on, every one of those rows installing the same name; vfox-kotlin takes `latest`, which is the newest release, and the whole name of a release; vfox-dotnet takes a channel or a release (`8`, `8.0`, `8.0.34`) with an optional `-runtime` or `-aspnetcore` suffix, and an exact version for a preview such as `11.0.0-rc.3`; a channel and `latest` take the newest stable release, and a preview only when the channel has none; vfox-cmake takes `latest`, which is the newest release (a candidate is listed below its release), and the whole name of a release, never a line such as `3.31`. vfox-erlang takes the names of its list: a release such as `29.1.2`, and with `USE_PREBUILT_OTP` the same release numbers, with `OTP-29.1.2` also accepted; `latest` is the newest release in the list. A name that the list does not show is refused before the download, when the list can be read; if it cannot, the download decides. Two kinds are not checked: the branch names `master`, `maint` and `maint-<number>`, which are fetched from their branch addresses (a full source install of them was not checked), and, on macOS with `USE_PREBUILT_OTP` set, the names `master-latest`, `maint-latest` and `maint-<number>-latest` (vfox-erlang #39). Other names that end in `latest` are checked (#34). A prebuilt install is recorded as `29.1.2`, and `vfox exec` does not map `OTP-29.1.2` to it. `USE_PREBUILT_OTP` accepts seven Ubuntu releases, 14.04 to 26.04, and the Options tab offers 20.04, 22.04 and 24.04. vfox-clang takes `latest`, the version its list marks as latest. vfox-deno takes `latest` and a line such as `2` or `2.1`, which resolves to the newest release of that line; the plugin sets the execute bit after it unpacks an archive, so release 0.36.0 runs, and a 0.36.0 installed by a plugin before 0.2.3 must be reinstalled. vfox-scala takes `latest`, the first version of its list, and the LTS release 3.9.0 by its number. vfox-zig takes `latest`, the newest stable release, `nightly`, the development build of its master branch, and Mach names such as `mach-latest`; in vfox 1.1.0, `vfox exec` takes the version name instead of these names. vfox-groovy takes `latest`, which is the newest release, and full release names such as `4.0.33`, but no partial name such as `4`. vfox-etcd takes full release names such as `3.7.3`, with or without a `v`, and `latest`, the first line of its list, but no partial name such as `3.5`. vfox-elixir takes `latest`, the first line of its list (`1.20-latest` on Linux; with pre-built builds `latest` stops before the download), the full names of releases such as `1.20.5`, and, with pre-built builds, the names its list shows, such as `1.20.5-otp-29`, which carry the Erlang/OTP they need; a name without the `-otp-N` suffix, such as `1.20.5`, is not listed, and if it is typed the install warns that the build may not run with your Erlang/OTP. The
application therefore installs whatever name the user types,
checked like any other version (not empty, not starting with `-`, no whitespace, no
`@`), and takes the installed names from `vfox list` afterwards, since a channel
is not an installed name. The [profile](architecture.md#plugin-profiles) of each
plugin lists the names worth suggesting.

### Environment of the plugins

The plugins read environment variables from the environment of the vfox process,
which is why the application passes the extra environment of its settings to every
vfox command (see [Environment](#environment)): `VFOX_JAVA_GITHUB_MIRROR` and
`VFOX_FLUTTER_GITHUB_MIRROR` (a prefix that goes in front of a GitHub address, so it
has to start with `http://` or `https://`; vfox takes anything else for a file on
disk), `VFOX_NODEJS_MIRROR`, `FLUTTER_STORAGE_BASE_URL` and `VFOX_NODEJS_LIBC`
(`musl` or `glibc`), `VFOX_GRADLE_MIRRORS`, `VFOX_GOLANG_MIRROR` (with a trailing
`/`), `VFOX_PYTHON_MIRROR` and `VFOX_PYTHON_UV_BUILD_MIRROR` (the python.org and uv-build mirrors), `VFOX_PYTHON_USE_UV_BUILD` (`0` or `1`), `VFOX_PYTHON_UV_LIBC` (`gnu` or `musl`), `VFOX_PYTHON_REGISTER_PY_LAUNCHER` (`0` turns the Windows launcher registration off) and `VFOX_JAVA_JDKS_LINKS` (exposes JDKs to Gradle and IDEA). `PHP_WITH_PEAR` (PHP 7.4 and later),
`PHP_WITH_MHASH` (PHP 8.4 and later) and `PHP_WITHOUT_PCRE_JIT` (`yes` or `no`) are the build
options of vfox-php on Linux and macOS. Before PHP 7.4, PEAR is built by default and
`PHP_WITHOUT_PEAR` turns it off. The Options tab of the plugin writes these switches to that
same list. `PHP_CONFIGURE_OPTIONS` and `MAKEFLAGS` take
free text, so the Options tab does not offer them: they are set in Settings, under
Environment variables, as `KEY=VALUE`, and the application passes that list to every vfox
command. vfox-dart, vfox-kotlin, vfox-dotnet, vfox-cmake, vfox-deno, vfox-scala and vfox-zig read none of these variables: their Options tab carries the guide, the names to install and the documentation only. vfox-groovy reads `VFOX_GROOVY_MIRROR`, which its Options tab offers with one mirror of the Apache archive, dlcdn.apache.org, that keeps only the current releases. vfox-elixir reads `VFOX_ELIXIR_MIRROR`, which its Options tab offers on Linux with the `hex` value for pre-built builds. vfox-erlang reads `USE_PREBUILT_OTP` (on Linux, its
Options tab offers `ubuntu-20.04`, `ubuntu-22.04` and `ubuntu-24.04`), while
`OTP_CONFIGURE_ARGS` and `MAKEFLAGS` take free text and are set in Settings. vfox-clang
reads `Conda_Forge`, which its Options tab offers with two mirrors, and `GITHUB_URL`, which
is set in Settings and has no preset. vfox-etcd reads `BUILD_WITH_FAILPOINT`, which its Options tab does not offer, because only some releases build with failpoints; only the value `yes` turns the build on, `1` and `YES` are refused, and `no` or an empty value installs the official build. The Detect
hook of vfox-cmake reads `CMAKE_HOME`, which is set in Settings, under Environment variables,
like `PHP_CONFIGURE_OPTIONS`. vfox keeps the
answer of a search per list of arguments for
`cache.availableHookDuration`, whatever the environment says, so a changed mirror
shows in the list after the cache expires.

### Commands a GUI does not run

| Command                                      | Why |
| -------------------------------------------- | --- |
| `vfox activate`, `vfox env`                  | Shell integration: they print shell code or a session environment. The GUI shows how to [activate a shell](#activating-a-shell) instead; only for Nushell, whose once command writes its own script, does it [run `vfox activate`](#activating-on-request), when a person asks for it. |
| `vfox use --session`, `vfox exec`, `vfox cd` | Only meaningful inside a terminal session. |
| `vfox upgrade`                               | Replaces the vfox executable, which a package manager or an installer usually owns; vfox is upgraded the way it was installed, or the latest release is [installed](#installing-vfox) into the folder of the user when a person asks for it. |

### Installing vfox

For an environment without vfox, with one that does not work or with one older than 1.1.0, the application installs
the latest release when the person asks (`mygo/core/vfoxinstall`, `mygo/state/installer.go`):

1. It reads `https://api.github.com/repos/version-fox/vfox/releases/latest`, whose version must be 1.1.0 or newer, and
   takes the archive for the environment: `vfox_<version>_linux_<arch>.tar.gz` (`x86_64`, `aarch64`, `armv7`, `i386`,
   `loong64`), `…_macos_<arch>.tar.gz` (`x86_64`, `aarch64`) or `…_windows_<arch>.zip` (`x86_64`, `aarch64`, `i386`).
2. It shows what it would do: the version, the folder of the user's programs that vfox goes to (`~/.local/bin/vfox`,
   `%LOCALAPPDATA%\Programs\vfox\vfox.exe`, both searched for vfox), and the commands of the package managers that the
   environment has instead (`winget`, Scoop, Homebrew, apt, dnf or yum, whose repositories of vfox sign nothing, and
   the AUR), for a terminal. A package manager counts wherever a shell finds it: WinGet through its app execution alias
   in `Microsoft\WindowsApps`, which the commands of SDKs leave out.
3. Once asked, it downloads the archive, through the update mirror of the settings where set, and keeps it only when its
   SHA-256 is the one that GitHub publishes for it. It takes the program out of it and writes it into the folder (in
   another environment through the standard input of one shell script, which checks its size), first as a new file that
   replaces the one there once it runs `--version`. It needs no administrator.
4. The environment then runs that vfox: a chosen executable in its settings is cleared, and it is chosen where another
   vfox would be found before it.

CI installs the latest release from GitHub into a home of the test, as on a computer without vfox, on runners of Linux,
macOS and Windows, and checks that the plan names the package managers that they have, WinGet of Windows Server 2025
among them (see [`installer_integration_test.go`](../../../mygo/state/installer_integration_test.go)).

### Selecting a version

On Linux and macOS, `vfox use` refuses to run outside an activated shell:

```console
$ vfox use --global maven@3.9.16
vfox requires hook support. Please ensure vfox is properly initialized with 'vfox activate'
```

vfox only checks that `__VFOX_SHELL` is non-empty. With `--global` or
`--project`, `use` then updates the corresponding `.vfox.toml` and the symlinks
in `~/.vfox/sdks` or `<project>/.vfox/sdks` — exactly what a GUI needs — and
prints `Now using maven@3.9.16.` The GUI therefore sets `__VFOX_SHELL=bash` for
`vfox use` and for `vfox uninstall` (and only for them). Uninstalling the current
version switches to another installed one only with it: without it, vfox prints
the switch, exits with status 1 and leaves no current version. It never uses the
session scope, which has no meaning without a shell. Fixtures: `use-global`, `use-without-hook`.

Shells started *afterwards* pick up the global versions once vfox is activated
in them; the GUI tells the user how, for their shell.

### Activating a shell

`vfox activate <shell>` knows `bash`, `zsh`, `fish`, `pwsh`, `nushell` and
`clink`. What the [quick start](https://vfox.dev/guides/quick-start.html) says
for each is what the GUI shows (`core/vfox`, `Activations`):

| Shell      | Where it goes                | Command |
| ---------- | ---------------------------- | ------- |
| Bash       | `~/.bashrc`                  | `eval "$(vfox activate bash)"` |
| Zsh        | `~/.zshrc`                   | `eval "$(vfox activate zsh)"` |
| fish       | `~/.config/fish/config.fish` | `vfox activate fish \| source` |
| PowerShell | `$PROFILE`                   | `Invoke-Expression "$(vfox activate pwsh)"` |
| Nushell    | run once                     | `vfox activate nushell $nu.default-config-dir \| save --append $nu.config-path` |
| Clink      | its scripts directory        | `clink info \| findstr scripts` shows the directory, which [`clink_vfox.lua`](https://github.com/version-fox/vfox/blob/main/internal/shell/clink_vfox.lua) goes into |

The shells offered depend on the system of the machine that runs vfox: Windows
has PowerShell, Bash (Git Bash), Clink and Nushell; macOS and Linux have Bash, Zsh,
fish, Nushell and PowerShell. The first is the one that `SHELL` names (`nu` is
Nushell), or PowerShell on Windows, Zsh on macOS and Bash elsewhere.

CI carries each activation out in its shell with the real vfox, and checks that a
new shell then runs the global version of an SDK, which it did not before: Bash,
Zsh, fish, Nushell and PowerShell on Linux and macOS, and PowerShell, Windows
PowerShell, Git Bash and Nushell on Windows (see
[`activation_integration_test.go`](../../../mygo/core/vfox/activation_integration_test.go)).
Clink's script is not run.

### Finding shells

[`mygo/core/shells`](../../../mygo/core/shells) finds the shells of a machine, as
Windows Terminal finds those of Windows, tells whether vfox is activated in each,
activates it in one when a person asks for it, and [offers](#shells-that-are-not-installed)
those that vfox works with and that the machine lacks. The machine is the computer
(`shells.Local`) or an [environment](environments.md) that the application is
connected to (`shells.Remote`). Finding shells changes nothing, runs no
interactive shell, loads no profile and starts no environment, and it is bounded
in time: 45 seconds in all, of which a PowerShell has 10, another program 5 and
the script of another environment 30.

On Windows:

| Shell | Where it is found | What it is asked |
| ----- | ----------------- | ---------------- |
| PowerShell 6 and newer | `%ProgramFiles%\PowerShell\*\pwsh.exe`, the newest first and a `-preview` after its release; `PATH`; the alias of the Store in `%LOCALAPPDATA%\Microsoft\WindowsApps`, and in its folders `Microsoft.PowerShell_8wekyb3d8bbwe`, `Microsoft.PowerShell-LTS_8wekyb3d8bbwe` and `Microsoft.PowerShellPreview_8wekyb3d8bbwe` those of each package; the shims of Scoop (of `%USERPROFILE%\scoop` too where `SCOOP` names another folder); the tools of .NET in `%USERPROFILE%\.dotnet\tools`; and last the installations for another processor in `%ProgramFiles(Arm)%\PowerShell` and `%ProgramFiles(x86)%\PowerShell`. Programs that name the same `$PSHOME` are one installation, and the alias of WindowsApps that answers nothing is left to those of the packages. | Version, `$PSHOME`, its four profiles and the execution policy |
| Windows PowerShell | `%SystemRoot%\System32\WindowsPowerShell\v1.0\powershell.exe` | The same |
| Command Prompt | `%SystemRoot%\System32\cmd.exe`. Clink: the `AutoRun` values of `Software\Microsoft\Command Processor` (machine, then user), `PATH`, `%ProgramFiles(x86)%\clink`, `%ProgramFiles%\clink`, `%LOCALAPPDATA%\clink` and Scoop | `cmd /d /c ver` (without `AutoRun`) and `clink info` |
| Git Bash | `bin\bash.exe` of the `InstallPath` of `SOFTWARE\GitForWindows` (machine and user, also under `WOW6432Node`), `%ProgramFiles%\Git`, `%ProgramFiles(x86)%\Git`, `%LOCALAPPDATA%\Programs\Git`, Scoop's `apps\git\current`, and a portable Git whose `cmd` or `bin` folder is on `PATH`. `C:\Windows\System32\bash.exe` starts WSL and is never taken for Bash. | `bash --version` |
| Nushell | `PATH`, `nu` in `%ProgramFiles%` and `%LOCALAPPDATA%\Programs`, WinGet, Cargo and Scoop | `nu --no-config-file`: version and configuration folder |
| Distributions of WSL | The [environments](environments.md#windows-subsystem-for-linux) that discovery found, listed without looking into them: *unknown* while one runs, *not running* otherwise. Their shells are found in them. | Nothing |

This covers every place that the
[profile generators of Windows Terminal](https://github.com/microsoft/terminal/tree/main/src/cascadia/TerminalSettingsModel)
look in: it has Windows PowerShell and Command Prompt of `System32` built in,
finds PowerShell in Program Files (also those of x86 and Arm), in the packages of
the Store (the stable one and the preview, not that of the LTS), among the tools of
.NET and the shims of Scoop, and the distributions of WSL, without those that
Docker Desktop and Rancher Desktop keep for themselves; it has no generator for
Git Bash. Its developer shells of Visual Studio are not listed: each runs the
Command Prompt or the PowerShell of the list, with its startup files. Neither are
its SSH hosts nor Azure Cloud Shell, which are no shells of the machine.

A PowerShell is asked with `-NoProfile -NonInteractive`, without the
`PSModulePath` and `PSExecutionPolicyPreference` that a PowerShell that started
the application would pass on, and answers in base64, which any code page passes
on. Its own `$PROFILE` is what counts, since Windows may have moved the documents
of the user, such as to OneDrive; one that does not answer in time is looked at in
the documents folder that Windows names.

On Linux and macOS, the shells are `bash`, `zsh`, `fish`, `nu` and `pwsh` that the
login shell, `PATH`, the usual folders (`/usr/local/bin`, `/opt/homebrew/bin`,
Linuxbrew, `~/.local/bin`, `~/.cargo/bin`, `/snap/bin`, `/usr/bin`, `/bin`) and
`/etc/shells` name, each file once, without the drives of Windows that WSL mounts
(`/mnt/<letter>`). Each says its version with `--version`; on the computer,
PowerShell and Nushell are asked for their files too. In another environment, one
`sh` script finds the login shell, the shells with their versions, the startup
files, the number of the user and `os-release`, so that looking costs one command
there, and further ones only for files that the startup files read from elsewhere.

The default shell, listed first, is the login shell (`SHELL`, or else the entry of
the password database; in another environment the latter comes first). On Windows
it is PowerShell 6 or newer, or else Windows PowerShell, and Git Bash for an
application that Git Bash started (its `SHELL`).

### Shells that are not installed

Finding shells also says which shells that vfox works with the machine lacks
(`shells.Offers`), so that the interfaces can [offer](ui-spec.md#terminals) each
with its official page, which a person opens on the device that shows it, and with
the command of the package manager of the system, which they copy and run there.
The application installs none.

On Windows, there is no Zsh and no fish to offer, and every command is one of
WinGet:

| Offered where there is | Official page | Command |
| ---------------------- | ------------- | ------- |
| no PowerShell 6 or newer: PowerShell 7 | <https://learn.microsoft.com/powershell/scripting/install/install-powershell> | `winget install --id Microsoft.PowerShell --source winget` |
| no Git Bash: Git for Windows | <https://gitforwindows.org/> | `winget install --id Git.Git -e --source winget` |
| no Nushell: Nushell 0.106.0 or newer, which vfox 1.1.0 needs | <https://www.nushell.sh/book/installation.html> | `winget install Nushell.Nushell` |
| a Command Prompt without Clink: Clink 1.3.10 or newer, without which only the global versions reach cmd | <https://chrisant996.github.io/clink/> | `winget install --id chrisant996.Clink -e` |

On Linux and macOS, each of these is offered where it is missing:

| Offered | Official page | macOS (Homebrew) | Linux |
| ------- | ------------- | ---------------- | ----- |
| Bash | <https://www.gnu.org/software/bash/> | `brew install bash` | `apt`, `dnf` or `apk`: package `bash` |
| Zsh | <https://zsh.sourceforge.io/> | `brew install zsh` | `apt`, `dnf` or `apk`: package `zsh` |
| fish | <https://fishshell.com/> | `brew install fish` | `apt`, `apk`, and `dnf` on Fedora only: package `fish` |
| PowerShell | <https://learn.microsoft.com/powershell/scripting/install/install-powershell> | `brew install powershell` | Alpine: `apk add powershell`, from its community repository, which may be older. Elsewhere the packages are in the repository of Microsoft, so the page is that of the distribution instead of a command: [Ubuntu](https://learn.microsoft.com/powershell/scripting/install/install-ubuntu), [Debian](https://learn.microsoft.com/powershell/scripting/install/install-debian), [RHEL and Fedora](https://learn.microsoft.com/powershell/scripting/install/install-rhel) |
| Nushell 0.106.0 or newer | <https://www.nushell.sh/book/installation.html> | `brew install nushell` | The page only: the packages of Fedora (0.99.1) and Alpine (0.104.1) are too old, and the page names the apt, dnf and apk repositories of Nushell |

The package manager of a Linux is told by `ID` and `ID_LIKE` of
`/etc/os-release` (or else `/usr/lib/os-release`): `apk` for Alpine, `apt` for
Debian, Ubuntu and those like them, and `dnf` for Fedora, RHEL and those like
them, from version 8 on (CentOS 7 and Amazon Linux 2 have yum, and are offered
the page only), as are other distributions and a system whose `os-release` cannot
be read. The commands of `apt` and `dnf` start with `sudo` unless the commands of
the machine run as root, as in most containers; those of `apk`, which Alpine runs
as root, do not.

### Activation state

| State | Meaning |
| ----- | ------- |
| `active` | A startup file of the shell activates vfox. |
| `inactive` | None does, or something keeps it from taking effect, which a note says. |
| `notNeeded` | cmd without Clink: the global versions reach new windows through the `PATH` of the user, which `vfox use --global` writes in the registry (project and session versions need Clink). |
| `unknown` | It cannot be told: a startup file cannot be read, `ZDOTDIR` cannot be worked out, or the entry is a running distribution of WSL. |
| `notRunning` | A distribution of WSL that does not run. |

`vfox doctor` cannot tell whether terminals activate vfox, since it describes the
process that asks, so the application reads the startup files, in UTF-8 or in
UTF-16 with a byte order mark. A line activates a shell when a command names
`vfox`, with a path or without, quoted or not, followed by `activate <shell>`;
comments, those of several lines of PowerShell too, count for nothing. Nushell is
activated when `config.nu` or `env.nu` reads `vfox.nu`, which the once command
writes into the configuration folder, or when that file is in its `autoload`
folder. For Bash, Zsh and fish, the files that a startup file reads from the home
folder with `source` or `.` are followed too, three deep.

| Shell | The line goes into | Also read |
| ----- | ------------------ | --------- |
| Bash | `~/.bashrc` | `/etc/bash.bashrc`, `/etc/bashrc`; for login shells the login file and `/etc/profile` |
| Git Bash | `~/.bashrc`, in `HOME`, or else `HOMEDRIVE` and `HOMEPATH`, or else `USERPROFILE` | The login file, `etc\bash.bashrc` and `etc\profile` of Git |
| Zsh | `${ZDOTDIR:-~}/.zshrc`; `ZDOTDIR` may come from `.zshenv` | `.zshenv`, `/etc/zshenv`, `/etc/zshrc` and `/etc/zsh/`; for login shells `.zprofile` and `.zlogin` |
| fish | `${XDG_CONFIG_HOME:-~/.config}/fish/config.fish` | `conf.d/*.fish` of the user and of `/etc/fish` |
| PowerShell | `$PROFILE`, such as `~/.config/powershell/Microsoft.PowerShell_profile.ps1` on Linux and macOS | The three other profiles |
| Nushell | `config.nu` in `%APPDATA%\nushell`, `~/.config/nushell`, or `~/Library/Application Support/nushell` on macOS, or in `XDG_CONFIG_HOME` | `env.nu`, `autoload/vfox.nu` |
| Clink | `clink_vfox.lua` in a scripts folder that `clink info` names (else the profile folder, the folder of Clink and `CLINK_PATH`) | The `AutoRun` of cmd, which has to start Clink |

What a person should know besides, as notes that the interfaces say:

- **Execution policy**: under `Restricted` or `AllSigned`, PowerShell runs no
  profile. `Set-ExecutionPolicy -ExecutionPolicy RemoteSigned -Scope CurrentUser`
  allows the profile of the user.
- **Login file of Bash**: terminals of Git Bash and of macOS, the distributions of
  WSL and [SSH hosts](environments.md#ssh-hosts) start Bash as a login shell, which
  reads the first of `~/.bash_profile`, `~/.bash_login` and `~/.profile`, and
  `~/.bashrc` only when that file loads it. Git for Windows writes a `~/.bash_profile` that does so when
  none of the three exists; macOS does not. Otherwise the line in `~/.bashrc` does
  not reach those terminals until the login file has
  `test -f ~/.bashrc && . ~/.bashrc`. In WSL and on a Linux host over SSH, without a
  login file the shell counts as loading it.
- **Git Bash**: vfox 1.1.0 takes the native terminal of Git Bash (mintty) to be
  non-interactive and asks nothing there, so a version has to be named
  (`vfox use nodejs@24.11.1`); it is
  [fixed after 1.1.0](https://github.com/version-fox/vfox/pull/763).
- **Clink**: without an `AutoRun` that injects it, new windows of cmd do not start
  it (`clink autorun install`).
- **Nushell**: `config.nu` reads a `vfox.nu` that is missing, which Nushell fails
  on.
- A startup file that cannot be read, or a `ZDOTDIR` that cannot be worked out.

### Activating on request

Activation changes files only when a person asks for it and confirms it:

- For Bash, Zsh, fish and PowerShell, the application appends a comment that says
  who added it and the line to the startup file, makes the file and its folders
  where they are missing, keeps what the file holds, its encoding (UTF-16 as
  Windows PowerShell writes it) and its line endings (CRLF for a new profile on
  Windows), and does nothing where the shell activates vfox already.
- For Nushell, it runs `nu --no-config-file` with the once command, after
  `mkdir $nu.default-config-dir` and after ending `config.nu` with a new line (the
  comment that vfox appends would otherwise join the last line), with the folder of
  vfox first on `PATH`. A `vfox.nu` that is missing is written again without
  touching `config.nu`.
- For Clink, it changes nothing: the person copies the script into the folder.
- A distribution of WSL is activated in it, as its own environment.

CI finds the shells of its runners on Linux, macOS and Windows, and activates vfox
in those whose startup files are in a home folder of the test, with the real vfox
and Nushell, and then in every shell in the home of the runner's user (see
[`integration_test.go`](../../../mygo/core/shells/integration_test.go)). The unit
tests fake the registry, the folders and the programs of Windows, and run the
script of other environments with the shells of the machine.

### Download progress

While installing, read standard error line by line (splitting on `\r`) and match
`Downloading\.\.\.\s+(\d{1,3})%`. Show the last value as determinate progress,
and do not add these lines to the visible log. Fixture: `install`.

The stages of an installation come from its lines: `Preinstalling …` (looking the
package up), the progress bar (downloading), `Verifying checksum …`, `Unpacking
…` and `Install … success!`, once for the version and again, from
`Preinstalling`, for each further file that its plugin asks for. The progress bar
goes to standard error and the other lines to standard output, which are read
apart, so a redraw of the bar can arrive after what vfox said next, and the first
of it before `Preinstalling`: the download follows the look-up only, and no
look-up follows a download.

### Cancelling

A running command is cancelled by terminating vfox (`SIGTERM` on Unix, kill on
Windows); the task then counts as cancelled whatever the exit code. What an
interrupted `vfox install` leaves behind depends on the version:

- the signal ends vfox. The partial directory stays, next to a
  `.v-<version>.installing` marker; `vfox list` does not show that version, and
  the next `vfox install` of it removes the leftovers first.

vfox also refuses to install a version while another vfox
process, for example in a terminal, installs it:
`cannot install <name>@<version>: installation is in progress or cannot be locked: …`.

## Known quirks

These hold for vfox 1.1.0.

- `vfox add a b` reports per-plugin failures but exits with 0. The GUI adds one
  plugin per command.
- If a plugin's pre-install hook cannot reach the network (for example through a
  broken proxy), `vfox install` may report `Install maven@ success!` with an
  empty version. Treat the task output, not only the exit code, as what the
  user sees.
- `vfox config` with an unknown key succeeds without doing anything. Since 1.1.0
  it writes only the key it sets and rejects sections, lists and tables as
  keys, bad booleans and bad durations with the messages above.
- Download failures now name the HTTP status (`unexpected HTTP status 403
  Forbidden for <url>`) and redact URL credentials (`user:xxxxx@host`,
  `?token=****`).
- `vfox current` prints the stored name verbatim (no leading `v`);
  `uninstall`, `info`, `doctor` and `use` accept a conventional leading `v`
  when it names nothing else.
- `vfox add --source <path>.lua` *moves* the file: it renames it into a new
  directory in its temporary directory (`~/.vfox/tmp`, or `~/.version-fox/tmp`
  when that legacy directory exists). The file disappears from where the user
  keeps it, and the rename fails when the file is on another filesystem, such as
  a `/tmp` on tmpfs. Local `.zip` archives and URLs are only read. The GUI
  copies a local `.lua` file into a new directory in vfox's temporary directory
  and passes the copy; vfox never cleans up directories there whose names do not
  start with a date.
- Output is split over both streams: `vfox --version` goes to standard output,
  progress, usage errors and the errors that commands return to standard error
  (see [Output conventions](#output-conventions)).

## Testing against the real vfox

Tests that run the real vfox must not touch the vfox installation of whoever
runs them. Run vfox with `HOME` set to a new, empty directory and without
`VFOX_HOME`. The offline plugin in [`shared/test-plugin`](../../../shared/test-plugin)
together with a local HTTP server covers the registry, adding plugins,
searching, installing with download progress, using, uninstalling and removing,
without network access.

## Updating this contract

When vfox changes, capture its output again with
`vfxtool capture`, update
`cases.json` and this document, and run the parser tests. See [`shared/fixtures/README.md`](../../../shared/fixtures/README.md).
