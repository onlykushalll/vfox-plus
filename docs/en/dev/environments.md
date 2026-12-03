# Environments

> [简体中文](../../zh-CN/dev/environments.md)

vfox keeps its plugins, SDK versions and configuration on the machine that it runs on, and a
developer may have several such machines: the computer itself, the distributions of the Windows
Subsystem for Linux (WSL) and the development containers on it, and machines that it reaches over
SSH. vfox-plus calls each of them an **environment** and manages vfox in each on its own.
[`mygo/core/env`](../../../mygo/core/env) finds the environments and runs vfox in them,
`state.Workspace` holds the state of each, and every interface shows one environment at a time,
besides the tasks of all.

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
    accDescr: The application runs vfox of the computer as a child process. It reaches into a distribution of WSL through wsl.exe, into a development container through docker exec and into a host through ssh, and runs vfox there through a shell wrapper.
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
    subgraph host["<b>SSH host</b>"]
        direction LR
        h1(["sh wrapper"]) --> h2(["vfox"])
    end
    app -->|"child process"| local
    app -->|"wsl.exe --exec"| w1
    app -->|"docker exec"| c1
    app -->|"ssh"| h1

    classDef own fill:#FFE9D0,stroke:#F28C1B,color:#3B2200,stroke-width:1.5px
    classDef tool fill:#D9F2EA,stroke:#13836B,color:#06332A,stroke-width:1.5px
    class app own
    class local,w1,w2,c1,c2,h1,h2 tool
    style wsl fill:#F4F2FF,stroke:#B9B3F5,stroke-width:1.5px,rx:16,ry:16
    style box fill:#F4F2FF,stroke:#B9B3F5,stroke-width:1.5px,rx:16,ry:16
    style host fill:#F4F2FF,stroke:#B9B3F5,stroke-width:1.5px,rx:16,ry:16
    linkStyle default stroke-width:2px
```

## Kinds and IDs

| Environment | ID | Name | Listed |
| --- | --- | --- | --- |
| The computer | `local` | *This computer* | always, first |
| A distribution of WSL | `wsl:<distribution>` | the distribution | on Windows, when the user has one |
| A development container | `container:<hash>` | the folder of its project | when a Docker has one |
| An [SSH host](#ssh-hosts) | `ssh:<random>` | what the person calls it | once the person added it, after those that discovery finds |

The hash of a container is the first 12 hexadecimal digits of the SHA-256 of the distribution whose
Docker runs it (nothing for the Docker of the computer), the folder of its project and its
configuration file (the labels `devcontainer.local_folder` and `devcontainer.config_file`). A
project therefore keeps its settings and its tasks when its container is built again, which the ID of
the container (`env.Info.Instance`) tells.

## Discovery

`env.Discover` lists the distributions of WSL and the development containers and changes none: it
starts no distribution and no container, installs nothing and writes nothing. It runs when the
application starts, when a person asks for it (*Refresh*; the dialog of the environments of the
desktop and of the web interface also looks again as it opens) and before and after a person starts a
distribution or a container. It takes at most 30 seconds. What cannot be listed is logged and the
rest is listed all the same, so that an engine that fails does not hide the others. The end-to-end
build lists the computer only and plays the SSH hosts of its settings without ssh
(`environments_e2e.go`), so that its scenarios do not depend on the machine that runs them.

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

## SSH hosts

A person adds machines that the computer reaches over SSH, in the settings of the desktop
application ([`sshHosts`](architecture.md#settings)): a destination — a name of `~/.ssh/config`, a
host or `user@host` —, a name (by default the host of the destination), and optionally a port and an
identity file. Linux and macOS hosts are supported; Windows and other systems are not. Only the
computer adds, edits and removes them: the [web interface and the phone app](remote-protocol.md#environments)
list them and connect to them. The dialog that adds one suggests the names of the `Host` lines of
`~/.ssh/config` and the files that it includes, without the patterns and negations
(`env.SSHConfigAliases`); the configuration of the system is not read.

Discovery does not look for them, and nothing connects to one before the person asks to
(*Connect*): until then, the host is `stopped`. A host stays connected until the application ends,
also after it is renamed, or until it refuses to sign the application in again (see
[Sharing a connection](#sharing-a-connection)). Removing it, or changing its destination, port or identity file, forgets
the connection (`env.ErrForgotten`); removing it forgets its settings too.

### Connecting

The application runs the OpenSSH client of the computer — on Windows
`%SystemRoot%\System32\OpenSSH\ssh.exe` where it is installed, else `ssh.exe` of `PATH` —, with:

```text
ssh -T -x -a -o BatchMode=no -o ConnectTimeout=10 -o ServerAliveInterval=15
    -o ServerAliveCountMax=3 -o StrictHostKeyChecking=yes -o LogLevel=INFO
    -o RemoteCommand=none -o ClearAllForwardings=yes -o PermitLocalCommand=no
    [-p <port>] [-i <file> -o IdentitiesOnly=yes] -- <destination> <command>
```

`ConnectTimeout` also covers the first exchange with the host. Through a jump host or a proxy
command (`ProxyJump` or `ProxyCommand`, as `ssh -G` says), that waits until the person has signed in
to the one on the way, so such a host gets 120 seconds instead.

- Authentication uses the keys, agent and configuration of OpenSSH. `BatchMode=no` and
  `SSH_ASKPASS_REQUIRE=force` let the per-process askpass helper put the questions of ssh to the
  application: passwords, key passphrases and keyboard-interactive challenges (including one-time
  codes) in a masked native prompt; questions of yes or no (`SSH_ASKPASS_PROMPT=confirm`, as with
  `AddKeysToAgent ask`) with **Yes** and **No**; and notices (`none`, as to touch a security key),
  which show until ssh ends the helper, as it does once the key was touched. The `ssh` of Windows
  keeps that hint for the questions that follow, so that only a question that ends as one of yes or
  no does, with a question mark, and that is not the server's counts as one. The helper reaches the
  application over a loopback listener with a short-lived random token; the answer is transient and
  never enters settings, logs, command arguments or the environment. The desktop shows the prompt
  even when a connection was requested from the web interface or phone app, which say meanwhile that
  it is answered on the computer; the remote request waits for that answer. Connecting, and each
  short look into a host (its files and commands), gets up to two minutes, including time for the
  person to respond.
- A password prompt that nobody answers, closed or left for 90 seconds from when it shows, ends the
  `ssh` that asked, and the prompts of the host that wait for their turn are refused without asking:
  `ssh` would else send an empty answer and ask twice more. Wherever the helper gets no answer, it
  ends the `ssh` that asked itself, which through a jump host is the jump host's own `ssh`; so no
  empty answer is sent where the application gives up a connection or quits. On Windows the
  application also ends the `ssh` that it started with every process that this one started: a child
  there goes on after its parent, and the `ssh` of Git has a process of its own between itself and
  the helper. A question of yes or no
  that is declined or left is answered "no"; a notice that is left goes away while ssh goes on, and
  one that the person cancels ends the sign-in. In the lightweight mode, closing the window cancels
  the prompt it shows, and the next one opens the window again.
- OpenSSH older than 8.4 knows no `SSH_ASKPASS_REQUIRE`, and asks the helper only where it has a
  display and no terminal to ask in. Elsewhere than Windows the `ssh` that may ask therefore starts in
  a session of its own, without the terminal that the application may have been started from, and
  the application sets `DISPLAY` where its environment has none. On Windows, a sign-in that fails
  with such an `ssh` says its version.
- It never trusts a host that it does not know: a key that is unknown or changed is refused, and the
  person is told to connect once in a terminal and check its fingerprint, with the command to do so.
  The `ssh` of a jump host gets none of these options and asks where its configuration leaves
  `StrictHostKeyChecking` at `ask`; the application declines that question without showing it. A jump
  host whose configuration says `accept-new` or `no` follows it, as in a terminal. The application
  never turns host-key checking off.
- The destination cannot be taken for an option or run anything: it holds only letters, digits and
  the marks of a user and a host, it does not start with `-`, and it follows `--`. A port is in
  1–65535, and an identity file holds no `%` or `${`, which ssh would replace.
- What the configuration of ssh would do besides running the command (forwarding ports, a command of
  its own, a terminal) is turned off; the rest of it applies, such as `ProxyJump`.
- At most 8 commands of a host connect at once, below the 10 unauthenticated connections after which
  a server drops more (`MaxStartups`); a command that runs for long holds its place only until it has
  connected, unless the host [shares a connection](#sharing-a-connection).

The command is `sh -c 'eval "$(printf %b "$@")"' vfox-plus '…'`, which the login shell of the user —
sh, Bash, Zsh, fish, csh or tcsh — passes on as it is: the script is in single-quoted words of at
most 512 characters, with quotes, backslashes, `!`, line breaks and everything but printable ASCII
written as octal escapes. The script writes the line `vfox-plus-output` to standard output, after
whatever the startup files of the login shell printed, and becomes the [wrapper](#running-commands).

A host that cannot be connected to says why, with the command that connects to it in a terminal of
the computer and what ssh said (`env.SSHError`):

| Failure | When | What the person is told |
| --- | --- | --- |
| `authentication` | the host refused the password, second factor or key, or its prompt was not answered | to check the answer, or configure a key or agent |
| `unknownHostKey` | the key of the host is not known yet | to connect once in a terminal to check and accept it |
| `changedHostKey` | the key changed, or was revoked | to verify it, as someone may be in the way |
| `unreachable` | there is no connection, or it broke | to check the address, the network and the SSH server |
| `unsupported` | the host runs neither Linux nor macOS | which systems are supported |
| `noClient` | the computer has no ssh | to install the OpenSSH client |
| `failed` | ssh failed otherwise | what ssh said |

A server of Windows runs the command with `cmd` or PowerShell, which know no `sh`; a command that
fails there is followed by `cmd /c ver`, which says that it is Windows.

### Sharing a connection

On Linux and macOS the commands of a connected host share one connection, as OpenSSH shares one with
`ControlMaster`, so that a host that asks for a password or a code is asked once, not before every
command. The application holds it with an `ssh` of its own
(`-o ControlMaster=yes -o ControlPersist=no -o ControlPath=<socket>`) that runs `cat` on the host
with its input held open: it ends when the application ends, however it ends, so no signed-in
connection outlives it. Every command uses it with `-o ControlMaster=no`. The socket is in a new
directory for the user only, in `XDG_RUNTIME_DIR` where its path stays short enough for a socket,
else in `/tmp`; the directory goes with the connection.

- Before it opens one, the application asks `ssh -G` for the configuration of the host: one with a
  `ControlPath` of its own is shared as the configuration says, and the application leaves it so.
- One command opens it, and those that need it meanwhile wait, so the person is asked once. A
  connection that was lost, as where the network broke (`ServerAliveInterval` notices it), is opened
  anew for the next command. Where the host then refuses to sign in, or its prompt is not answered,
  the host is no longer connected, and nothing asks again until the person connects.
- Over a shared connection each command holds its place until it ends: a server opens at most 10
  sessions on a connection (`MaxSessions`), one of which runs `cat`. Where a server allows fewer, a
  command beyond them connects on its own, and asks anew.
- A command whose connection ends under it fails as `unreachable`.
- The `ssh` of Windows shares no connection: each command signs in on its own, so a host that asks
  for a password or a code asks for each, one after another; a key or an agent avoids that.
- As the application quits, nobody answers a prompt any more. The tasks that run are ended over the
  shared connections before those close; where ending a command needs a new sign-in (Windows, or a
  host that the configuration shares without a connection at hand), the command goes on on the
  host.

## Looking inside

`Environment.Connect` looks into a running environment, changing nothing: at most 30 seconds for the
computer, WSL and containers, and up to two minutes for SSH so a person can answer an authentication
prompt:

1. A script prints the system and the machine (`uname`), the entry of the user in the password
   database and the environment of a process (`/proc/self/environ`, or, where there is none, as on
   macOS, the variables that `awk` sees). The system has to be Linux, macOS or FreeBSD, and Linux or
   macOS over SSH. `HOME` and `SHELL` come from the password database when the environment lacks
   them.
2. vfox is looked for where [vfox is located](architecture.md#locating-vfox) on the computer, with
   the `PATH` of the environment. A person can set the path of vfox of each environment instead.

The result is an `env.Connection`: the platform, which chooses the parts of the
[plugin profiles](profiles.md); a process runner and the files of the environment; its variables;
vfox; the folder to work in; and how paths of the computer relate to its own.

## Running commands

A command runs without a command line that a shell would parse. The runner runs the program that
reaches into the environment (`wsl.exe --distribution <name> --exec`,
`docker --context <context> exec --interactive --workdir / --user <user> <container>`, or
[ssh](#connecting), which sends the same command to the login shell) with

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

So the arguments reach vfox as they are. What comes before the line of the wrapper is of `wsl.exe`,
`docker` or ssh, such as a warning, and is dropped. Without that line, the program that reaches in
failed before anything ran inside (`env.UnreachableError`, with what it said), and the exit codes
126 and 127 mean that the program could not be started (`core.ProcessStartError`). Cancelling a
command sends it `SIGTERM` inside the environment (`kill -TERM <pid>`, over ssh with another
command), since neither `wsl.exe`, `docker exec` nor ssh passes signals on
([moby#9098](https://github.com/moby/moby/issues/9098)), and ends the program that reaches in too if
the command still runs 10 seconds later.

## Files

Besides running vfox, the application asks whether a folder exists, reads the files of an installed
plugin (its own profile and its Lua) and copies in the plugin files that vfox is to add:
`core.Files`. In an environment, shell scripts do this, and their arguments are never part of them. A
folder is read as a tar archive in base64, of at most 32 MiB and 2000 files, without the files in
which macOS keeps attributes (`COPYFILE_DISABLE=1`). A copy is written into a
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
| `stopped` | the environment does not run, or an SSH host is not connected | *Start*, or *Connect*, which only a person asks for |
| `notFound` | there is no vfox in the environment | to try again, and the path of vfox in the settings |
| `broken` | the environment cannot be reached, or vfox does not work | the reason, and to try again |

A new discovery connects anew to an environment that started, stopped or was made again, and checks
again vfox that did not work in a running one: looking again is how a person asks to check a vfox
that they installed or repaired. Connecting to an SSH host needs no discovery: it checks vfox once
the host answers.

An SSH host suggests no folders of projects, and its shells start as login shells.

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

The tests of `core/env` run on every system but Windows against stand-ins of `wsl.exe`, `docker`
and `ssh`, with the wrapper and the scripts run by real shells, and the command of ssh by the login
shells that the machine has among sh, Bash, Zsh, fish, tcsh, csh and BusyBox. The OpenSSH client of
the machine, on Windows too, signs in to SSH servers that the tests run on 127.0.0.1
(`ssh_server_test.go`): with a password, with a password and a code, through a jump host (an unknown
key of it, a slow answer, a closed prompt and quitting), with an `ssh` that asks one command after
another, with a key that ssh asks to add to the agent before a password and, but on Windows, with a
key that it adds there; the askpass helper is tested without ssh as well. Three
integration tests run the real vfox in real environments, where it adds a plugin, installs a version,
uses it in a project of the computer and is cancelled:

- with Docker, on Linux:
  `VFOX_PLUS_TEST_DOCKER_VFOX=<vfox 1.1.0 for Linux> go test -run TestDevelopmentContainersOfDocker -v ./core/env/`.
  It makes a container of each image of `VFOX_PLUS_TEST_DOCKER_IMAGES`, labelled
  `dev.vfox.vfox-plus.test`, and removes it.
- with WSL, on Windows:
  `VFOX_PLUS_TEST_WSL_DISTRIBUTION=<name> go test -run TestDistributionsOfWSL -v ./core/env/`, for a
  distribution made for the test, with vfox at `/usr/local/bin/vfox`, which the test terminates.
- with an OpenSSH server on this machine, on Linux and macOS:
  `VFOX_PLUS_TEST_SSH_HOSTS=<user@127.0.0.1,…> VFOX_PLUS_TEST_SSH_PORT=<port> VFOX_PLUS_TEST_SSH_KEY=<key>
  VFOX_PLUS_TEST_SSH_KNOWN_HOSTS=<file> go test -run TestSSHHosts -v ./core/env/`, for hosts made for
  the test, with vfox on their `PATH`; optional `VFOX_PLUS_TEST_SSH_PASSWORD_HOST` and
  `VFOX_PLUS_TEST_SSH_MFA_HOST` add password-only and public-key-plus-password hosts, with
  `VFOX_PLUS_TEST_SSH_PASSWORD` set for the test, which must be asked once for the connection that
  their commands share, and once where the prompt is refused. The test reads no configuration of ssh but its own,
  and also checks how an unknown and a changed host key, refused authentication and a closed port are
  told apart.

CI runs all three ([`mygo.yml`](../../../.github/workflows/mygo.yml)): containers of Alpine and Debian
on Linux; distributions imported from the root file system of Alpine on Windows Server 2025, where the
test of WSL runs a second time in the context of the installed [MSIX package](packaging-windows.md), as
the application runs on Windows; and, on Linux, an SSH server of its own on localhost, with a user for
each of Bash, fish and tcsh as its login shell, whose startup files print before every command, plus
users that require a password and a key followed by a password. On macOS, an SSH server of its own
signs in the user of the runner. The tests of `core/env`, with the sign-ins to the servers of the
tests, run on Linux, macOS and Windows (x64 and ARM), on Windows with the OpenSSH client of Windows
and with that of Git (`VFOX_PLUS_TEST_SSH_CLIENT=ssh.exe` in Git Bash). On Linux they also run with the
OpenSSH 8.2 of Ubuntu 20.04, in a container with a terminal (`script`).
