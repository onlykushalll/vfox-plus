# vfox output fixtures

> [简体中文](../../zh-CN/dev/fixtures.md)

vfox prints human-oriented text, and the GUI has to parse it. This directory
holds that text, captured from real vfox runs, together with the results a
correct parser must produce. The parsers run against these files in the unit
tests, so they stay consistent with what vfox output means.

## Layout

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
    accTitle: The vfox output fixtures
    accDescr: vfxtool capture writes the fixtures from the installed vfox; vfxtool fake-vfox replays them and the parser unit tests read them.
    vfox(["The installed <b>vfox</b>"])
    subgraph fx["<b>fixtures/vfox-#lt;version#gt;/</b>"]
        direction LR
        cases("<b>cases.json</b><br/>commands, exit codes and<br/>expected results") ~~~ out("<b>#lt;case#gt;.stdout</b><br/>standard output<br/>of the command") ~~~ err("<b>#lt;case#gt;.stderr</b><br/>standard error<br/>of the command")
    end
    fake(["<b>vfxtool fake-vfox</b><br/>a stand-in for vfox"])
    tests(["The parser<br/>unit tests"])
    vfox -->|"<code>vfxtool capture</code>"| fx
    fx -->|"replayed by"| fake
    fx -->|"read by"| tests

    classDef real fill:#17123F,stroke:#17123F,color:#FFFFFF,stroke-width:1.5px
    classDef file fill:#FFE9D0,stroke:#F28C1B,color:#3B2200,stroke-width:1.5px,rx:12,ry:12
    classDef user fill:#E4E0FF,stroke:#5A4BE8,color:#1E1470,stroke-width:1.5px
    class vfox real
    class cases,out,err file
    class fake,tests user
    style fx fill:#F4F2FF,stroke:#B9B3F5,stroke-width:1.5px,rx:16,ry:16
    linkStyle default stroke-width:2px
```

## How the output was captured

`vfxtool capture` runs every command

- with `NO_COLOR=1`, without a terminal on stdin or stdout, which is how a GUI
  runs vfox (see [the CLI contract](vfox-cli-contract.md));
- with `HOME=/tmp/vfox-sb/home`, a throw-away sandbox, and without
  `VFOX_HOME`, so the real vfox installation is never touched and the captured
  paths are stable;
- from the working directory `/`.

Some versions are faked by creating their directories, so that the tree printed
by `vfox list` has several versions per plugin without downloading them.

Some captures contain carriage returns, escape sequences or the field separator
`0x1F`. So that every file stays plain text, `vfxtool capture` writes each control
character other than tab and line feed as `\x` followed by two lowercase
hexadecimal digits (a carriage return becomes `\x0d`), and each backslash as
`\\`. Decode a capture before passing it to a parser, by replacing both escapes
in a single pass from left to right; this gives back the exact bytes that vfox
printed.

## `cases.json`

| Field         | Meaning                                                                   |
| ------------- | ------------------------------------------------------------------------- |
| `name`        | Base name of the `.stdout` and `.stderr` files.                           |
| `command`     | Arguments passed to `vfox`.                                               |
| `environment` | Variables set in addition to the ones listed above, if any.               |
| `exitCode`    | Exit code of the command.                                                 |
| `expect`      | Expected parser results, keyed by parser. An empty object means the case is kept as a reference only. |

Expected results by parser:

| Key             | Input            | Expected value                                                             |
| --------------- | ---------------- | -------------------------------------------------------------------------- |
| `version`       | stdout           | The version number.                                                        |
| `current`       | stdout           | Plugin name to current version; `null` when no version is in effect.      |
| `list`          | stdout           | Plugin name to installed versions, in output order.                       |
| `search`        | stdout           | `count` of versions and selected `items` by index.                        |
| `available`     | stdout           | `count` of plugins and selected `items` by index.                         |
| `pluginInfo`    | stdout           | The fields of the `--format` template.                                    |
| `installPath`   | stdout           | The directory of a version, or `null` for `notfound`.                     |
| `config`        | stdout           | Every `key = value` entry, in output order.                               |
| `finalProgress` | stderr lines     | The last download progress (0–1) found, or `null` if there is none.       |
| `error`         | stdout + stderr  | The one-line error summary shown to users.                                |
| `doctor`        | stdout           | `ok`, `count` and `findings` of `vfox doctor --json`, each with its `detail` and the `action` of the application where it has them. |
| `detect`        | stdout           | `found` installs (`version`, `path`, `note`) and `skipped` ones (`version`, `reason`, `existing`, and `path` where vfox says it) of `vfox link --detect`. |
| `aliases`       | stdout           | Every alias as `sdk`, `alias` and `target`.                               |
| `versionDetail` | stdout           | `name`, `version`, `installed`, `origin`, `target` and `home` of `vfox info --json`. |

Parsers must skip lines they do not understand instead of failing, and the
error summary follows the rules in the
[CLI contract](vfox-cli-contract.md#errors).

## Plugins of the version-fox organisation

`vfxtool capture` adds vfox-java and vfox-flutter last, so that the outputs of the
other cases do not list them, and captures their searches: `search-java` (OpenJDK, the
list without an argument), `search-java-tem` (one distribution), `search-java-all`
(every distribution, 2,683 versions) and `search-flutter` (460 versions on Linux x64: the
channels as notes, the Dart SDK as the bundled tool, the architecture suffixes and the
OpenHarmony builds). They were captured with vfox-java 0.6.5, vfox-flutter 0.2.5 and
vfox-nodejs 0.5.4, and the profiles of `core/profile` are tested against them: every
version name of `search-java-all` carries a short name that the profile knows.

`doctor`, `doctor-json` (`vfox doctor [--json]` with nothing installed, in an
activated shell, as `__VFOX_SHELL` says), `alias-list` (no aliases) and
`info-json` (`vfox info --json nodejs`) cover the new read-only commands of vfox
1.1.0. `doctor-json-not-activated` is `vfox doctor --json` outside of an activated
shell, as the application runs it: it finds `path.not-activated` and exits with 1.
The fake vfox answers with it when `__VFOX_SHELL` is empty. `vfox list` keeps only
the version name when it carries `(linked → …)` and `[alias: …]` annotations.

Their versions are faked, like those of Node.js and Maven that `list` shows: the tool
creates a directory for each version, so that nothing is downloaded. `list-profiles` and
`current-profiles` are the `list` and the `current` of a machine that has Java (21.0.12.1+1-tem
in use, 25.0.4+9-librca-fx and 25.0.2+10) and Flutter (3.47.7-x64 in use, 3.44.9-x64) next to
Node.js and Maven, and `info-java` and `info-flutter` are what the two plugins say about
themselves. The fake vfox serves them for `list` and `current` when
`VFOX_PLUS_FAKE_INVENTORY=profiles` is set, as for the development container of the pictures and the
computer that the memory of the phone app is measured against; the searches and the plugin information it
always serves.

`vfxtool capture` adds vfox-python last as well, from the zip that `VFOX_PYTHON_PLUGIN` names: when
these were captured the registry listed 0.6.3, and the profile follows 0.6.4, which the zip is of.
`search-python` lists 999 versions on Linux x64, and the GraalPy builds carry the notes `GraalPy` and
`GraalPy Community`, which the filter of the profile tells apart. `info-python` is what the plugin says
of itself. `list-python` and `current-python` are the machine of the Python screens: the machine of the
profiles with Python 3.15.2 and 3.14.4 installed, of which 3.15.2 is in use. The fake vfox serves them
for `list` and `current` when `VFOX_PLUS_FAKE_INVENTORY=python` is set. `cases.json` lists what the
parsers must read from them.

`vfxtool capture -plugins` adds the eight plugins of the profiles that have no capture before: etcd, Erlang/OTP,
Deno, Groovy, Scala, Zig, clang and Elixir. It captures `search-<plugin>` and `info-<plugin>` for each, and
`list-plugins` and `current-plugins` of their machine: Erlang/OTP 29.1.2 in use, with clang 23.1.6 and etcd 3.7.4
installed. Each plugin is added from the zip that `VFOX_PLUGIN_ZIPS` names (`<dir>/vfox-<plugin>.zip`), which is the
release that its profile follows. The mode adds these captures to the fixtures that are there and leaves the others
as they are. The fake vfox serves the list and current of that machine when `VFOX_PLUS_FAKE_INVENTORY=plugins` is set,
which the end-to-end scenario `plugins` needs. `cases.json` holds their expected values. The captures of
the other official plugins are those of the [machine with every official plugin](#a-machine-with-every-official-plugin).

## A machine with SDKs of its own

The captures named `*-system` are of vfox 1.1.0 on a machine that has SDKs it did not install:
`list-system`, `current-system`, `doctor-json-system` and `doctor-json-system-not-activated` (a
Flutter that upgraded itself, a linked one that changed, a version without a receipt and a link to a
folder that is gone), and `detect-system-<plugin>` for java, flutter, golang, nodejs and maven, with
installs found and left out, and mvn2, whose plugin cannot look. `vfxtool capture` does not make
them: they were taken in a Linux user namespace with a throw-away home (`/home/u`), the SDKs below
`/opt` and small plugins written for it, whose hooks return the installs and the commit that vfox
compares. Every file is as vfox printed it, with the same escaping.

## A machine with every official plugin

The files named `*-official` are the machine of a person who uses every official plugin of vfox:
clang, CMake, Dart, Deno, .NET, Elixir, Erlang/OTP, etcd, Flutter, Go, Gradle, Groovy, Java,
Kotlin, Maven, Node.js, PHP, Python, Scala and Zig, 64 versions of them, with linked and aliased
ones among them: `list-official`, `current-official` (Zig has no version in use),
`alias-list-official` (`java@lts`, `nodejs@lts`, and `nodejs@old`, whose version is not installed),
`doctor-json-official[-not-activated]` (errors, warnings and notices about many of the plugins,
which vfox lists by plugin and version, so that an error of one of the last comes after the notices of
the first) and `detect-official-<plugin>` for java, golang and nodejs, whose finds leave out a version
that vfox has already. vfox did not print them: they are written in the format that vfox 1.1.0 prints, so
that every interface is held to a machine with many plugins and versions.

The searches and the plugin information of its plugins are captures of vfox 1.1.0, but for `search-gradle`:
vfox-gradle 0.1.3 finds no version since the releases page of gradle.org changed, so it is written from that
page in the format that vfox prints. `vfxtool capture -official` adds the captures that no other mode makes,
`search-<plugin>` and `info-<plugin>` for CMake, Dart, .NET, Go, Gradle, Kotlin and PHP, and `info-maven`
(the search of Maven is `search-maven-installed`), adding each plugin from the zip that `VFOX_PLUGIN_ZIPS`
names, or from the registry; it leaves the other captures as they are.

The tests of the application answer with these files (`testsupport.OfficialRunner`), and so does the fake
vfox. Every official plugin can look for the SDKs of the computer: both answer `link --detect` for flutter
and maven with the captures of the machine above, and for java, golang and nodejs with their own, and say
that the other plugins find nothing new. Both answer `alias list`, of every plugin or of one, `vfox info
<plugin>@<version>` with the folder of an installed version, and `vfox current` in a project with the versions
that the project asks for and that are installed.

## Updating for a new vfox release

1. Install the new vfox release and run `vfxtool capture`. It needs
   network access, takes about a minute and writes `vfox-<version>/`.
2. Copy `cases.json` from the previous version, then compare the new output
   with the old output (`diff -r`) and adjust the expected values. Keep the
   directory of the previous version when its output differs, so that the
   parsers are tested against both (vfox 1.0.13 moved errors from standard
   output to standard error).
3. Run the parser tests, for example `cd mygo && go test ./core/...`.
4. Document any change of the output format in
   [the CLI contract](vfox-cli-contract.md).

## The fake vfox

`vfxtool fake-vfox` behaves like vfox 1.1.0 towards a GUI: it
answers the read-only commands with the captures of `vfox-1.1.0/` (or of
`VFOX_PLUS_FIXTURES`), pretends to install versions with a progress bar on
standard error, and fails like vfox when `vfox use` runs without the hook
environment. `VFOX_PLUS_FAKE_INVENTORY` chooses what its machine has: `profiles`, `python`, `plugins`,
`system`, the [machine with SDKs of its own](#a-machine-with-sdks-of-its-own), whose
`link --detect` and `doctor --json` it replays, or `official`, the
[machine with every official plugin](#a-machine-with-every-official-plugin); without it,
`link --detect` finds nothing new. The end-to-end tools install it by copying the vfxtool binary
itself to a file named `vfox`: executed under that name, it answers vfox
commands instead of running a subcommand (see `cmd/vfxtool`). It also checks
what the CLI contract requires of the caller:
`NO_COLOR=1`, no `__VFOX_PID` of an activated shell and the working directory
`/` for commands that are not about a project. It keeps no state.
The end-to-end tests use it to try the application without touching a real vfox
installation, in end-to-end tests and in
`vfxtool measure`.
