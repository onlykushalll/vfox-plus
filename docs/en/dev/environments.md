# Environments

> [简体中文](../../zh-CN/dev/environments.md)

vfox keeps its plugins, SDK versions and configuration on the machine that it runs on, and a
developer may have several such machines in one computer: the computer itself, the distributions of
the Windows Subsystem for Linux (WSL) and development containers. vfox-plus calls each of them an
**environment** and manages vfox in each on its own. [`mygo/core/env`](../../../mygo/core/env) finds
the environments and runs vfox in them, `state.Workspace` holds the state of each, and every
interface shows one environment at a time, besides the tasks of all.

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
    accTitle: How the application runs vfox in each environment
    accDescr: The application runs vfox of the computer as a child process. It reaches into a distribution of WSL through wsl.exe and into a development container through docker exec, and runs vfox there through a shell wrapper.
    app(["<b>vfox-plus</b><br/>state.Workspace"])
    local(["<b>vfox</b><br/>of the computer"])
    subgraph wsl["<b>Distribution of WSL</b>"]
        direction LR
        w1(["sh wrapper"]) --> w2(["vfox"])
    end
    subgraph box["<b>Development container</b>"]
        direction LR
        c1(["sh wrapper"]) --> c2(["vfox"])
    end
    app -->|"child process"| local
    app -->|"wsl.exe --exec"| w1
    app -->|"docker exec"| c1

    classDef own fill:#FFE9D0,stroke:#F28C1B,color:#3B2200,stroke-width:1.5px
    classDef tool fill:#D9F2EA,stroke:#13836B,color:#06332A,stroke-width:1.5px
    class app own
    class local,w1,w2,c1,c2 tool
    style wsl fill:#F4F2FF,stroke:#B9B3F5,stroke-width:1.5px,rx:16,ry:16
    style box fill:#F4F2FF,stroke:#B9B3F5,stroke-width:1.5px,rx:16,ry:16
    linkStyle default stroke-width:2px
```

## Kinds and IDs

| Environment | ID | Name | Listed |
| --- | --- | --- | --- |
| The computer | `local` | *This computer* | always, first |
| A distribution of WSL | `wsl:<distribution>` | the distribution | on Windows, when the user has one |
| A development container | `container:<hash>` | the folder of its project | when a Docker has one |

The hash of a container is the first 12 hexadecimal digits of the SHA-256 of the distribution whose
Docker runs it (nothing for the Docker of the computer), the folder of its project and its
configuration file (the labels `devcontainer.local_folder` and `devcontainer.config_file`). A
project therefore keeps its settings and its tasks when its container is built again, which the ID of
the container (`env.Info.Instance`) tells.

## Discovery

`env.Discover` lists the environments and changes none: it starts no distribution and no container,
installs nothing and writes nothing. It runs when the application starts, when a person asks for it
(*Refresh*; the dialog of the environments of the desktop and of the web interface also looks again
as it opens) and before and after a person starts an environment. It takes at most 30 seconds. What
cannot be listed is logged and the rest is listed all the same, so that an engine that fails does not
hide the others. The end-to-end build lists the computer only (`environments_e2e.go`), so that its
scenarios do not depend on the machine that runs them.

### Windows Subsystem for Linux

Only on Windows, and only when the user has a distribution registered (a subkey of
`HKEY_CURRENT_USER\Software\Microsoft\Windows\CurrentVersion\Lxss`): without one, `wsl.exe` offers to
install WSL. The application runs `%SystemRoot%\System32\wsl.exe`, not whatever `PATH` finds first,
with `WSL_UTF8=1`, and also reads the UTF-16LE that older versions write.

- `wsl.exe --list --quiet` lists the distributions, and `--list --running --quiet` those that run.
  Those that tools keep for themselves (`docker-desktop`, `docker-desktop-data`, `rancher-desktop`,
  `rancher-desktop-data`) are left out.
- Looking into a distribution first asks again whether it runs, and refuses with
  `env.ErrNotRunning` when it does not: a command in a stopped distribution would start it. So do the
  commands that follow, which ask again where the distribution was not seen to run for 5 seconds,
  and those that reach the containers of its Docker; the state of vfox then becomes `stopped`.
- Starting one runs `wsl.exe --distribution <name> --exec true`.
- WSL stops a distribution by itself once nothing has run in it for a while (15 seconds by default,
  the `instanceIdleTimeout` of `.wslconfig`), and the next command in it starts it again. A
  distribution that a person started in vfox-plus therefore stays started until the application ends:
  it counts as running, its commands start it again, and the application starts it again when it
  connects to it.
- A path of Windows is translated into one of the distribution: `\\wsl.localhost\<name>\…` and
  `\\wsl$\<name>\…` into `/…`, and a path of a drive with `wslpath`.
- A vfox on a drive that the distribution mounts (`/mnt/<letter>/…`), such as the vfox of Windows on
  the `PATH` that WSL appends, is not the distribution's and is not used.

### Development containers

These are the containers that the tools of development containers (VS Code, the dev container CLI
and others) label with `devcontainer.local_folder`, of the `docker` of the computer and of each
running distribution, which may have an engine of its own. A distribution that does not run is not
started to look.

- Of the contexts of `docker context ls`, only those whose engine is on the machine (`unix://` and
  `npipe://`) are looked at, each endpoint once: another, such as one over SSH, could ask for a
  password or reach a machine that the person does not develop on. When `docker` cannot list its
  contexts, its default one is used. A machine without `docker` has no containers.
- `docker ps --all --filter label=devcontainer.local_folder` lists them and `docker inspect` describes
  them. Of the containers of one project, the running one is listed, or else the newest. A container
  that two engines list, as Docker Desktop and the distributions that it integrates with do, is
  listed once.
- A paused container counts as not running. Starting it runs `docker unpause`, and a stopped one
  `docker start`.
- Commands run as the tools of development containers run theirs: as the last `remoteUser` of the
  label `devcontainer.metadata`, or else its last `containerUser`, or else the user of the image;
  with the `remoteEnv` of the label, whose
  [variables](https://containers.dev/implementors/json_reference/#variables-in-devcontainerjson) are
  substituted and whose `null` values remove a variable; and in the folder where the project is
  mounted, or else in the home of the user.
- A path of the computer is translated through the mounts of the container, the deepest one that
  holds it, without regard to case on Windows; a path of a container of a distribution is first
  translated into one of the distribution. A path that no mount holds is not visible inside.

## Looking inside

`Environment.Connect` looks into a running environment, changing nothing, in at most 30 seconds:

1. A script prints the system and the machine (`uname`), the entry of the user in the password
   database and the environment of a process (`/proc/self/environ`). The system has to be Linux,
   macOS or FreeBSD. `HOME` and `SHELL` come from the password database when the environment lacks
   them.
2. vfox is looked for where [vfox is located](architecture.md#locating-vfox) on the computer, with
   the `PATH` of the environment. A person can set the path of vfox of each environment instead.

The result is an `env.Connection`: the platform, which chooses the parts of the
[plugin profiles](profiles.md); a process runner and the files of the environment; its variables;
vfox; the folder to work in; and how paths of the computer relate to its own.

## Running commands

A command runs without a command line that a shell would parse. The runner runs the program that
reaches into the environment (`wsl.exe --distribution <name> --exec`, or
`docker --context <context> exec --interactive --workdir / --user <user> <container>`) with

```text
sh -c '<wrapper>' vfox-plus <directory> <yes|no> <program> <argument>…
```

The wrapper, a script of one line that never changes:

1. writes `vfox-plus-process <pid>` to standard error, the process that it is going to become;
2. changes into the directory;
3. reads the changes of the environment from its input, a line `NAME=value` or `-NAME` each, up to an
   empty line, so that values such as tokens never appear on a command line, which other users of the
   machine can read, and need no quoting;
4. replaces itself with the program, which reads the rest of the input when there is one.

So the arguments reach vfox as they are. What comes before the line of the wrapper is of `wsl.exe` or
of `docker`, such as a warning, and is dropped. Without that line, the program that reaches in failed
before anything ran inside (`env.UnreachableError`, with what it said), and the exit codes 126 and 127
mean that the program could not be started (`core.ProcessStartError`). Cancelling a command sends it
`SIGTERM` inside the environment (`kill -TERM <pid>`), since neither `wsl.exe` nor `docker exec`
passes signals on ([moby#9098](https://github.com/moby/moby/issues/9098)), and ends the program that
reaches in too if the command still runs 10 seconds later.

## Files

Besides running vfox, the application asks whether a folder exists, reads the files of an installed
plugin (its own profile and its Lua) and copies in the plugin files that vfox is to add:
`core.Files`. In an environment, shell scripts do this, and their arguments are never part of them. A
folder is read as a tar archive in base64, of at most 32 MiB and 2000 files. A copy is written into a
new directory of vfox's temporary directory (`mktemp -d`, for the user only), which is the only thing
that is removed afterwards. A plugin file of the computer, at most 32 MiB, is copied in before vfox
adds it. To [activate a shell](vfox-cli-contract.md#activating-on-request) that a person asks for, the
application appends to a startup file, making it and its folders where they are missing, for the user
only. Its [shells are found](vfox-cli-contract.md#finding-shells) with a script, too.

## vfox in an environment

vfox runs by [the same contract](vfox-cli-contract.md) in every environment. The client of another
environment connects before the first process that it runs, and every check of vfox connects anew.
Besides `unknown` and `checking`, the state of vfox in an environment is one of:

| State | When | What the interfaces offer |
| --- | --- | --- |
| `ready` | vfox 1.1.0 or newer works | everything |
| `outdated` | vfox is older than 1.1.0, on the computer too | reading only: the client refuses every change, and the commands that the old vfox does not know, with `vfox.OutdatedError` |
| `stopped` | the environment does not run | *Start*, which only a person asks for |
| `notFound` | there is no vfox in the environment | to try again, and the path of vfox in the settings |
| `broken` | the environment cannot be reached, or vfox does not work | the reason, and to try again |

A new discovery connects anew to an environment that started, stopped or was made again, and checks
again vfox that did not work in a running one: looking again is how a person asks to check a vfox
that they installed or repaired.

## Settings and tasks

- The settings of the computer stay where they were (`vfoxExecutable`, `extraEnvironment`). Those of
  other environments are under `environments`, by ID, and an environment with nothing set has no
  entry. A variable that a plugin profile lists is set in the environment that is shown. The theme, the
  language, the update mirror and the choices of what the searches list are of the application.
- Tasks run one at a time in each environment, and side by side in different environments, since each
  has a data directory of its own. Across processes, each environment has a lock next to the
  settings: `tasks.lock` for the computer, `tasks-<hash>.lock` for another.
- A task names its environment, and the lists of tasks show those of all.

## Tests

The tests of `core/env` run on every system but Windows against stand-ins of `wsl.exe` and `docker`,
with the wrapper and the scripts run by real shells. Two integration tests run the real vfox in real
environments, where it adds a plugin, installs a version, uses it in a project of the computer and is
cancelled:

- with Docker, on Linux:
  `VFOX_PLUS_TEST_DOCKER_VFOX=<vfox 1.1.0 for Linux> go test -run TestDevelopmentContainersOfDocker -v ./core/env/`.
  It makes a container of each image of `VFOX_PLUS_TEST_DOCKER_IMAGES`, labelled
  `dev.vfox.vfox-plus.test`, and removes it.
- with WSL, on Windows:
  `VFOX_PLUS_TEST_WSL_DISTRIBUTION=<name> go test -run TestDistributionsOfWSL -v ./core/env/`, for a
  distribution made for the test, with vfox at `/usr/local/bin/vfox`, which the test terminates.

CI runs both ([`mygo.yml`](../../../.github/workflows/mygo.yml)): containers of Alpine and Debian on
Linux, and distributions imported from the root file system of Alpine on Windows Server 2025, where the
test of WSL runs a second time in the context of the installed [MSIX package](packaging-windows.md), as
the application runs on Windows.
