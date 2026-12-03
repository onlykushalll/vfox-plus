# User interface specification

> [简体中文](../../zh-CN/dev/ui-spec.md)

This document describes what vfox-plus shows and does.
Visual details — colours, shapes, type and motion — are in
[the design system](design-system.md); texts are in
[`shared/i18n`](../../../shared/i18n) and referred to here by their keys, such as
`navOverview`. Icons are referred to by their names in
[`shared/icons.json`](../../../shared/icons.json), such as `toolchain`.

## Window and navigation

The application has four top-level destinations:

| Destination | Label key      | Icon        | Purpose                                                                          |
| ----------- | -------------- | ----------- | -------------------------------------------------------------------------------- |
| Overview    | `navOverview`  | `overview`  | What runs, what needs attention and what is in use.                              |
| Projects    | `navProjects`  | `projects`  | The folders whose `.vfox.toml` names versions, and what they miss.               |
| Toolchain   | `navToolchain` | `toolchain` | The installed plugins and their versions, and the plugin registry.               |
| Settings    | `navSettings`  | `settings`  | Appearance, language, other devices, vfox executable, vfox configuration, about. |

The [tasks](#tasks) have no destination: the [task dock](#task-dock) and the overview open
their list.

The layout follows the Material 3 window size classes of the window width:

- **Compact** (< 600 dp): a navigation bar at the bottom.
- **Medium and wider** (≥ 600 dp): the navigation rail at the start. Its menu
  button toggles between the collapsed rail (labels below icons) and the
  expanded rail (labels next to icons); the choice is remembered
  (`railExpanded`).

Pages sit on rounded panes, 16 dp from the window edges. Switching destinations
fades through where the interface draws transitions (the web interface), and switches
at once on the desktop and in the phone app (see [the design system](design-system.md#motion)).
The selected destination's icon is filled;
the others are outlined.

The minimum window size is 360 × 480 dp. The default size is 1280 × 820 dp.

## Common states

Every view that loads data has four states:

- **Loading**: the loading indicator, centred, with a short text when the wait
  can be long (`availableLoading`).
- **Error**: the error icon on a soft-burst shape, a title saying what failed
  (`sdksLoadError`, …), vfox's error message and a retry button
  (`actionRetry`).
- **Empty**: an icon on an expressive shape, a title, an explanation and the
  action that resolves it (for example `sdksEmptyTitle` with `navAddPlugin`).
- **Content**. While reloading, the previous content stays visible.

Long-running operations never block the interface: they become [tasks](#tasks).

While the web interface does not receive the events of the application, a chip at
the top says that it reconnects (`reconnecting`); it goes away when they arrive
again. The chip is the only sign of the connection: while it is there, what the
pages show may be old.

## Environments

vfox runs on the computer and in its [environments](environments.md). The pages show one of them,
the computer at first; Overview, Projects, Toolchain and Settings are of that one, and the tasks of
all. The
interfaces offer the choice of another one on a computer with more than one environment, and while
they show another one than the computer:

- On a window with a navigation rail, the desktop and the web interface have a **switcher** under
  the menu button of the rail: the icon of the kind (`envLocal`, `envWsl`, `envContainer`, `envSsh`)
  with a mark of its health, the name (*This computer* for the computer, `environmentLocal`) and a few
  words on its state: the version of a vfox that works, `environmentShortOutdated`,
  `environmentShortNoVfox`, `environmentShortBroken`, `environmentStopped`, `environmentStarting` or
  `environmentChecking`, and of an [SSH host](#ssh-hosts) `environmentNotConnected`,
  `environmentConnecting` or why it cannot be reached. Its tooltip is `environmentSwitch`.
- On a narrow window and in the phone app, a **strip** above the pages names the environment, with
  its state, or what it is where vfox works or is only read (`environmentKindWsl`,
  `environmentKindContainer` or `environmentKindSsh`, with the image, the distribution or the
  destination), and a button that switches.
- Both open the **dialog** of the environments (`environmentTitle`): a list of them with their kind,
  name, what they are and their state with its mark, a check mark on the one that is shown, and
  `environmentStart` on each that does not run, or `environmentConnect` (`envConnect`) on an SSH host
  that is not connected; choosing one shows its pages. It says while the computer looks for them
  (`environmentDiscovering`) and has *Refresh*, and on the desktop `sshAdd`. The desktop and the web
  interface look again as they open it. The web interface remembers the choice in the browser.
- Where the environment that the web interface or the phone app shows is listed no longer once the
  computer has looked, such as a container or an SSH host that was removed, they show the computer
  instead, and a snack bar says so (`envGone`). What was open over the pages closes. The desktop keeps
  it, with its tasks, but shows the computer once the person removes the SSH host that it shows.

An environment other than the computer whose vfox cannot run shows a status in place of its
Overview, Projects and Toolchain; Settings and the list of the tasks stay reachable:

- stopped: `environmentStoppedTitle` / `environmentStoppedBody` with `environmentStart`. Nothing
  starts an environment but this button and the one in the dialog, nor connects to an
  [SSH host](#ssh-hosts) but its *Connect* buttons;
- no vfox: `environmentNoVfoxTitle` / `environmentNoVfoxBody`, `installVfox` (the
  [installer](#installing-vfox)), to try again and, on the desktop, to the settings;
- a vfox that does not work, or an environment that cannot be reached: `environmentBrokenTitle`, the
  reason, `installVfox` where it was reached, to try again and, on the desktop, to the settings;
- while vfox is checked: the loading indicator with `environmentChecking`.

A vfox older than 1.1.0, on the computer too, is **read only**: the pages show what it lists, a
banner above them says so (`environmentReadOnlyTitle`, `environmentReadOnly`) with
`installVfoxUpdate` (the [installer](#installing-vfox)) and `environmentUpgrade`, which opens the
installation guide, and a change says why it is refused instead of becoming a task. Its overview has no health findings.

In another environment than the computer, a field that takes a directory takes a path inside it
(`environmentPathInside`). The desktop's browse button is there when the environment sees the files of
the computer (the drives that a distribution mounts, the mounts of a container), translates the
chosen path, and says `environmentPathHidden` when the environment does not see it.

### SSH hosts

The desktop application adds, edits and removes the [SSH hosts](environments.md#ssh-hosts); the web
interface and the phone app list them and connect to them.

- The settings of the desktop have a section **SSH hosts** (`sshTitle`) under **Other devices**: a
  segmented list of the hosts, each with an avatar of the initials of its name, its name, its
  destination with its port, and a menu (`sshMore`) with `sshEdit` and `sshRemove`, followed by
  `sshAdd`, which says what a host may be (`sshAddHelp`) while there is none.
- The dialog that adds a host (`sshAdd`) or edits one (`sshEditTitle`) takes the destination
  (`sshDestination`, hint `user@host`), under it chips of the names of `~/.ssh/config`
  (`sshDestinationSuggestions`) that hold what is typed, at most 8; the name (`sshName`, the host of
  the destination while empty); the port (`sshPort`, 22 by default); and the identity file
  (`sshIdentityFile`), with a browse button. A field says what is wrong with it
  (`sshDestinationInvalid`, `sshNameInvalid`, `sshPortInvalid`, `sshIdentityInvalid`). After one is
  added, a snack bar says so (`sshAdded`), with an action that shows it and connects to it.
- Removing a host asks first (`sshRemoveTitle`, `sshRemoveBody`).
- When OpenSSH requests a password, key passphrase or keyboard-interactive answer, the desktop shows
  a masked native dialog (`sshAuthTitle`, `sshAuthResponse`, `sshAuthContinue`) with the prompt and
  a note that the answer is not saved (`sshAuthNotStored`). A question of yes or no, such as whether
  to add a key to the agent, shows the question with `sshAuthNo` and `sshAuthYes`; a notice, such as
  to touch a security key, shows it with a note that the dialog closes once ssh goes on
  (`sshAuthWaiting`) and *Cancel*. These dialogs also appear when the connection was started by the
  web interface or phone app; they open the window if lightweight mode had closed it, closing the
  window cancels them, and the answer stays on the computer.
- In place of the pages about vfox, a host that is not connected shows `environmentNotConnectedTitle`
  / `environmentNotConnectedBody` with `environmentConnect`, and while the web interface or the phone
  app connects it, `sshConnectingBody`, which says that a password or a code is entered on the
  computer; one that cannot be connected to, or
  reached once connected, shows `sshFailureTitle` and what to do (`sshFailureAuthentication`,
  `sshFailureUnknownHostKey`, `sshFailureChangedHostKey`, `sshFailureUnreachable`,
  `sshFailureUnsupported`, `sshFailureNoClient` or `sshFailureFailed`), the command that connects to
  it in a terminal, with a copy button, where it helps (not for a host that is unreachable or
  unsupported, or without ssh), `sshDetails`, which shows what ssh said, and `environmentConnect`, or
  a button to try again while it is connected. On the desktop both have `sshEdit`. The web interface
  and the phone app say the same in their words, with the keys and the terminal of the computer.
- A connection that fails where no such page says why, such as of another host than the one shown or
  from the settings, is told in a snack bar (`environmentConnectFailed`, with the failure in a few
  words, `sshShort…`).

## vfox unavailable

While vfox is being located, every page except Settings shows the loading
indicator with `vfoxCheckingTitle`. If no executable is found it shows
`vfoxMissingTitle` / `vfoxMissingBody` with four actions: `installVfox` (the
[installer](#installing-vfox)), choose the executable (`vfoxLocate`), retry and open
the installation guide (<https://vfox.dev/guides/quick-start.html>). If the executable
does not report a version it shows `vfoxBrokenTitle` / `vfoxBrokenBody` with the same
actions. Settings stay reachable in every case. This is the computer's vfox; the others
say [their own state](#environments), and an older vfox than 1.1.0 is read only.

The web interface, which cannot choose a file of the computer, shows this in place of its pages
but Settings and the list of the tasks, with the same four actions, `vfoxLocate` opening the
settings at the path of vfox; a broken vfox shows `vfoxBrokenTitle` and the error. Its retry has
the computer [look for the environments again](remote-protocol.md#environments), which checks
vfox again. For a computer with an older vfox+, which installs no vfox, its pages stay as they
are, and the refresh button of the overview has the computer check vfox again.

The phone app shows the computer's page in place of the overview, the projects and the
toolchain (the tasks stay), with `installVfox`, `retry`, which has the computer look for the
environments again, and the installation guide. It asks for the health and for what a plugin
finds only of a vfox that is ready, and for aliases only of one that runs; where vfox does
not run, `doctorCheck` and the refresh button of the overview ask for its health once, which
has the computer check it again.

### Installing vfox

`installVfox`, or `installVfoxUpdate` where vfox is too old, opens a dialog
(`installVfoxTitle` / `installVfoxUpdateTitle`) about
[installing the latest release](vfox-cli-contract.md#installing-vfox):

- `installVfoxLooking` with a loading indicator while the release is looked for;
- then what is installed where (`installVfoxPlan`, with `installVfoxReplaces` and
  `installVfoxInsteadOf` where they apply), `installVfoxOrTerminal` with the commands of the
  package managers, each with its name (`installVfoxUnsigned`) and a copy button,
  `installVfoxRelease`, and the actions `actionCancel` and `installVfoxConfirm`;
- `installVfoxDownloading` with the wavy progress and the percentage, then `installVfoxWriting`
  with an indeterminate one; `actionClose` leaves it running;
- at the end `installVfoxDone` and, on the computer, `installVfoxActivate` and
  `installVfoxTerminals`, which opens the overview's [terminals](#terminals);
- a failure in the colour of errors, with the commands and `actionRetry`.

The web interface offers the installer once the computer says that it installs vfox
(`HEAD /api/vfox/installer`, which an older vfox+ answers with 404), for another environment than
the computer where it runs and was reached. Its `installVfoxActivate` names the terminals of the
computer, where it is not run, and it has no `installVfoxInsteadOf`, as it is told of no chosen
executable. Its dialog, a sheet at the bottom of a narrow window, keeps its actions in view while
the commands scroll.

The phone app offers the installer as the web interface does, where vfox is missing, or broken
on the computer or in an environment that was reached, with `installVfoxUpdate` under the strip
of an outdated vfox. Its dialog reads the installer anew each time it opens, has the computer
look again, once, after a failure without a plan or after an install that vfox did not outlive,
and leaves an install running when closed. It shows `installVfoxInsteadOf` from the computer's
settings, opens `installVfoxRelease` in the phone's browser, names the computer's terminals in
`installVfoxActivate`, and `installVfoxTerminals` shows the overview scrolled to them.

## Overview

- Header: `navOverview`, `homeSubtitle` (`vfox <version>`) with the executable path, and
  a refresh button that lists the plugins and asks about the projects again.
- `overviewActivity`, while an installation is queued or runs, or has ended since the
  application started, or other tasks are queued or run: the
  [picture](design-system.md#pictures) of the installations of every environment in the
  mode that the person chose at the header (`activityConveyor`, `activityOrbit`,
  `activityLoom`, `activityLocks` or `activityRhythm`; `activityView` names the choice),
  which opens the [list of the tasks](#tasks), with the stages of the installation that it
  shows as a row of chips under it (resolve, download with its percentage, verify, unpack
  and installed, with those that are over, the current one and the one that failed or was
  cancelled marked), and, as rows of the [list of the tasks](#tasks) and in its order, the
  tasks that run and the first two that wait, then `tasksMoreQueued` for the others that
  wait, which opens the list (a single one more is listed instead), with `tasksAll` at the
  header. Without an installation there is no picture and no
  choice of one.
- `overviewAttention`:
  - an item for each [project](#projects) that misses versions: `overviewMissing`, the
    missing versions (`golang 1.27.0, nodejs 22`; of more than four, the first three and how
    many more, `+17`) and, when installing puts some of them right, `overviewInstall`.
    Tapping it opens the project;
  - when there are [SDKs of the system](#sdks-of-the-system) that vfox could link,
    `systemOverview` with their number and `systemView`, which opens their page;
  - the health of vfox and of the installed SDKs, from `vfox doctor --json` (see
    [the CLI contract](vfox-cli-contract.md#health-aliases-and-linked-versions)). vfox is
    asked by itself the first time, again when a task finishes, by the button of the header
    and, on the desktop, when the window gets the focus again and the report is older than a
    minute. There is an item for each of the five worst findings that vfox is not told to ignore
    (errors, then warnings, then notices, each in the order of vfox, which is by plugin and
    version): the avatar of its plugin (the
    icon `health` for one about no plugin), what it is in a few words in the language of the
    application (`findingTitle…`, with `<plugin>@<version>`; the message of vfox for a check
    that the application does not know), its severity (`findingSeverityError`,
    `findingSeverityWarning`, `findingSeverityNotice`) and, at its end, what the application
    can do about it, when it can (see [findings](#findings)). A press shows its details.
    With more than five, the button `findingsShowAll` under them lists them all, and
    `findingsShowFewer` the first five again; with five or fewer, `doctorProblems` counts them. What vfox finds about the process that asked, that
    its shell is not activated, is not among them (the [terminals](#terminals) below show where
    vfox is activated). A failure to ask shows its message with `doctorCheck`;
  - with nothing else to report, one item, `doctorNoProblems`, with `doctorCheck`.

  A vfox that is [read only](#environments) has no health check: the group is then there
  only when a project misses versions.
- `overviewInUse`: what is in use, as the [map](design-system.md#pictures) of the
  environment or as lists, which the header chooses between (`viewMap` and `viewList`,
  kept as the setting `overviewList`; the web interface keeps its choice in the browser, the phone app on the phone). A press on the map opens what a node stands for: a
  project, the toolchain for the global versions, a plugin for a version or a plugin, and
  for what is missing the first project that misses it. A [crowded map](design-system.md#pictures) merges the versions into their plugins. The lists hold the plugins that
  have a version in use, with their avatar and version, which open them in the toolchain
  (`homeActiveEmpty` without any), and then each project that has a `.vfox.toml`, with its
  [tile](#projects) and the versions of its tools, the missing ones first, each with a `✕`
  (of more than four tools, the first three and how many more), which opens it. Where there is
  nothing to draw, the lists are shown without the choice.
- The [terminals](#terminals) of the machine (`shellsTitle`).
- `overviewRecent`, while nothing is queued or running: the three latest finished tasks,
  with `tasksAll`.

The page has no counts of what the lists hold and no shortcut to a page that the
navigation reaches.

### Terminals

The shells of the environment, as the application
[finds them](vfox-cli-contract.md#finding-shells), the default one first, in a segmented
list with a refresh button at its header: looking happens when the overview first shows
them, again after the vfox in use or the distributions of WSL change, and, on the desktop,
when the window gets the focus and the list is older than a minute. A shell shows an avatar
of its name, its name and version (`shellCommandPrompt` for cmd, `<distribution> (WSL)`),
and whether vfox is activated: `shellStateActive`, `shellStateInactive`,
`shellStateNotNeeded`, `shellStateUnknown`, `shellStateNotRunning` or `shellStateWsl`; the
default shell is tagged `shellDefault`, and one that something keeps from reading its
activation `shellNeedsStep`.

- At its end, a filled mark (`current`) where vfox is activated, or `shellActivate` where
  the application can activate it, then a button that opens it (`shellDetails`).
- An open shell shows its program, the file that activates vfox (`shellActivatedIn`) or the
  instruction and command of its [activation](vfox-cli-contract.md#activating-a-shell)
  with a copy button (`homeShellBody` for a line of a startup file, `homeShellOnce` for
  Nushell, `homeShellScript` and `homeShellGetScript` for Clink), and its notes
  (`shellNote…`), each with its command to copy.
- `shellActivate` asks first (`shellActivateTitle`, naming the file in `shellActivateFile`
  or the command that runs once in `shellActivateOnce`), then
  [writes the activation](vfox-cli-contract.md#activating-on-request) and says whether
  new windows use the versions (`shellActivated`), whether something still keeps them from
  it (`shellActivatedBlocked`, with the shell open), or why it failed
  (`shellActivateFailed`).
- A distribution of WSL opens its [environment](#environments), whose overview lists its
  own shells.

After the shells, which `shellsNone` stands in for where there are none, come those that vfox
works with and that the environment lacks (see
[shells that are not installed](vfox-cli-contract.md#shells-that-are-not-installed)), in a
segmented list of their own, folded at first: one item, an icon of a download on the
9-sided cookie, `shellsMore` and their names. A press opens them under it, as the chevron
turns on the fast spatial spring and the list grows on the default spatial spring, and a
press folds them away. Each shows an avatar of its name, its name, and under it what to
know of it (`shellOfferGitBash` for Git Bash,
`shellOfferClink` for Clink, and its notes: `shellNoteMinimumVersion`,
`shellNoteCommunityPackage` or `shellNoteMicrosoftRepository`), at its end `shellDownload`,
which opens its official page, and below it each command that installs it, with a copy
button. Nothing of it is shown where the environment lacks none.

The web interface and the phone app list the same shells with the same words, without
`shellActivate`: they copy the commands, and `shellDownload` opens the page on the device
that shows them (the web interface only an `http` or `https` address). A computer whose
vfox+ says nothing of the shells that are not installed gets none of them. The phone app
shows a card with the activations of the [inventory](remote-protocol.md#inventory) for a
computer whose vfox+ does not list shells.

### Findings

What the application can do about a finding, the same in every interface
([`vfox.DoctorFinding.Action`](vfox-cli-contract.md#health-aliases-and-linked-versions)):
`versionReinstall` for an installed version that changed or lost its commands, `doctorAdopt`
for one without a record, `findingUnlink` for a link whose folder is gone, `overviewInstall`
for an installation that did not finish, `systemAddPlugin` for versions whose plugin is
missing, `findingUnsetAlias` for an alias that names nothing, and nothing for the rest, a
linked SDK that changed among them. What removes something asks first: reinstalling
(`findingReinstallTitle`, `findingReinstallBody`: vfox removes the old copy first, so a
download that fails leaves no version), unlinking (`findingUnlinkTitle`) and removing an
alias (`findingUnsetAliasTitle`).

The details of a finding, a dialog titled `<plugin>@<version>` with the icon `health`, show
vfox's message, for a version that changed `findingChanges` (each fact, such as the commit
of a Flutter checkout, as it was and is: `findingChange`), and `findingHints` with the hints
and the commands that vfox suggests, each with a copy button; the button of what the
application can do stands beside `actionClose`.

## SDKs of the system

The SDKs that the environment has besides those that vfox installed, by SDK: what every added
plugin finds (`vfox link --detect`, which links nothing), what other tools installed where the
[profiles](profiles.md#installs) say they do, and the commands of the plugins that are not added
(see [the CLI contract](vfox-cli-contract.md#sdks-on-the-machine)). The page `systemTitle` /
`systemSubtitle`, which `systemView` on the overview and the icon `detect` of the toolchain open,
has a back button to the toolchain and a refresh button (a loading indicator while anything looks).
A few plugins look at once; the page says which do (`systemScanning…`), and fills as they end.

- Where the installs have two or more sources, filter chips narrow them to one:
  `systemAllSources`, then each source with its count, the most first; a source is called by its
  name (`nvm`, `SDKMAN!`, `apt`, …), and `sourceSystem`, `sourceManual`, `sourceInstaller` and
  `sourcePlugin` (what only the plugin found) in the language. With more than six sources, the first
  five show (and the chosen one), and `systemMoreSources` / `systemFewerSources` unfolds the rest.
- `systemFound`, with `systemSelectAll` / `systemSelectNone` over what is shown (what a filter hides
  stays selected); where an install in a shared folder shows, `systemSharedNote` says once why such
  folders are not linked.
- One group for each SDK with installs, headed by the plugin, with `systemNotAdded` where it is not
  added, and, as far as it applies, `systemAddAndLinkAll` (not added, two or more to link),
  `systemAddPlugin` (not added, none to link) or `systemLinkAll` (added, two or more to link). On a
  narrow page the header's button goes below its title. `systemLinkAll` asks first, as
  `systemLinkSelected` does; the other buttons act at once.
- Each install: its plugin and version (`systemUnknownVersion` where nothing says it), its folder,
  sources and the plugin's note. One that can be linked has `detectLink` (added), which queues
  `vfox link`, or `systemAddAndLink` (not added), which adds the plugin and then links (the snack bar
  says `systemAdding`); a press selects it (its avatar turns into a check mark). One in a folder that
  holds other programs, marked `systemSharedFolder`, is not linked: where the plugin is added,
  `systemInstallWithVfox` opens the plugin's versions to download, searching that version.
- While installs are selected, a floating toolbar at the foot of the page, above the task dock, has
  `systemSelectNone` and `systemLinkSelected`, which asks (`systemLinkTitle`, with the list, and
  `systemAddsPlugins` for the plugins it adds first) and links them. A name that vfox cannot take
  (an installed version, a linked one, an alias) opens the [link dialog](#choices-and-names) for a
  single link, with the reason (`linkProblem…`), the folder and another name, `<version>-<source>`;
  of several, the desktop takes the next such name by itself, the web interface says which were
  refused and why, and the phone app asks about each in turn.
- The phone app shows the groups up to 50 installs, then `showMore`, and the toolbar's
  `systemSelectNone` is the icon `close` where its words do not fit.
- `systemNothing` with `systemWhere` when there is nothing besides what vfox installed, with
  `navAddPlugin` when there is no plugin.
- `systemSuggestions`: each plugin that is not added whose commands are on the PATH and of which no
  install was found, with the commands (`systemSuggestion`) and `systemAddPlugin`.
- `systemFailed`: the plugins whose look failed, with the reason (`detectBrokenOnWindows` for what
  vfox 1.1.0 cannot run on Windows), `systemLinkFolder` and a retry; `systemUnsupported`: the
  plugins that cannot look, with `systemLinkFolder`.
- `systemSkipped`: what vfox leaves out, with why (`systemSkippedInstalled`, `systemSkippedLinked`,
  `systemSkippedAlias` or vfox's sentence).

A vfox that is read only is not asked. For a computer with an older vfox+, which lists nothing by
SDK, the web interface and the phone app show what its plugins find and the plugins to add.

## Projects

A project is a folder whose `.vfox.toml` names the versions that vfox puts in effect in it.
The projects of an environment are the folder of the project of a development container,
once the application connected to it, and then the folders that the person added, which
the settings keep for each [environment](environments.md). What a project asks for, and
what it misses, is what vfox says in its folder (see
[the CLI contract](vfox-cli-contract.md#projects)); it is asked when the project is first
shown and again when a task of the environment finishes.

A list-detail layout, side by side from 840 dp as the [toolchain](#toolchain) is, and one
pane at a time below, where the detail has a back button.

- **List**: the header `navProjects` with `projectsAdd`; an item for each project with its
  tile (the first letters of the first two words of its name on a rounded square, in one of
  the colour pairs of the avatars, which tells projects apart), its name, its path in one
  line and how it is: `projectsMissing` in the error
  colour, `projectsTools`, `projectsNoFile`, `projectsChecking` or the error. The project
  of a development container is tagged `projectsContainerTag`. Under the list,
  `projectsSuggestions`: the folders of the projects of the development containers that the
  computer made (for a distribution, those that its Docker made) and that are not listed,
  each with `projectsAddSuggestion`. A container has no suggestions.
- **Empty**: `projectsEmptyTitle` / `projectsEmptyBody` on a flower shape with
  `projectsAdd`, and the suggestions under it.
- **Detail**: its tile, the name, the path (selectable, monospaced), a refresh button
  and, for an added project, a menu with `projectsRemove` (the files stay). When
  installing puts something right, the filled button `projectsInstallMissing` queues
  `vfox install --yes <plugin>@<version>` for each such tool; vfox adds a missing plugin
  itself. Then a segmented list of the tools: avatar, `<plugin> <version>`, and
  `projectsUses`, `projectsNotInstalled`, `projectsPluginMissing` or
  `projectsCandidates` (installed versions that a version written in part, or an alias,
  names). At the end of an item: a check mark when all is well, the progress of a task
  that installs it, `projectsInstall`, or `projectsUse` for a candidate (a split button
  when there are several), which queues `vfox use --project <plugin>@<version>` in the
  folder. An item whose plugin is added opens it in the toolchain and, unless a task
  installs it, has a menu at its end with `projectsRemoveTool`, which queues
  `vfox unuse --project <plugin>` in the folder: vfox takes the tool out of the
  `.vfox.toml`. Under the list, `projectsAddTool` opens a dialog (`projectsAddToolTitle`) that picks an installed plugin
  and one of its versions and queues its use in the project.
  Without a `.vfox.toml`: `projectsNoFileTitle` / `projectsNoFileBody` with
  `projectsAddTool`. A folder that cannot be read: `projectsError`, the reason and a retry.
- **Add a project** (`projectsAddTitle`): the field `projectsPath`, which takes the full
  path of a folder of the environment (`projectsPathAbsolute`, `useProjectInvalid`), a
  browse button where the environment can show a chooser, and a filter chip for each
  suggestion. The web interface and the phone app add suggested folders only.

## Toolchain

A list-detail layout. When the page is at least 840 dp wide, the list (360 dp)
and the detail pane are side by side. The detail pane is never empty: until a
plugin is selected it shows the first plugin that has a version in use, or else the
first plugin (the page shows it without making it the selection), and it fades
through when the selection changes. With no plugin at all the list, which then has
`sdksEmptyTitle` and its action, takes the whole page. On narrower pages the list
and the detail replace each other along the horizontal shared axis, and the detail
has a back button.

### List

- Header `navToolchain` with a refresh button, *Update all plugins* (`pluginsUpdateAll`,
  a loading indicator while it runs), the icon button `systemTitle` (icon `detect`), which
  opens the [SDKs of the system](#sdks-of-the-system), and `navAddPlugin`, which opens the
  [plugin registry](#plugin-registry), and a search bar (`sdksSearchHint`) that filters
  by name.
- A segmented list of the installed plugins: avatar, name, current version
  (`sdksCurrent` or `sdksNoCurrent`) and number of installed versions
  (`sdksVersionCount`). The selected plugin is highlighted.
- Empty: `sdksEmptyTitle` / `sdksEmptyBody` with `navAddPlugin`.

### Detail

- Header: a 72 dp avatar, the name, a tag with the current version and one with
  the plugin version (`sdkPluginVersion`), and the plugin description. Actions:
  update the plugin (`sdkUpdatePlugin`; replaced by a loading indicator while it
  runs) and a menu with `actionOpenHomepage` and `sdkRemovePlugin`. On narrow
  panes the actions move to a row above the avatar.
- The main action, a filled split button `toolchainAddVersion`: pressing it shows the
  [versions to download](#versions-to-download), and its menu has `toolchainDownload`,
  `toolchainLinkExisting` ([link one](#linking-an-install)) and `availableInstallByName`
  (the [install by name dialog](#choices-and-names)).
- For a plugin that has a [profile](architecture.md#plugin-profiles), a connected button
  group switches between `sdkTabVersions` and `sdkTabOptions` (icon `options`). The tabs
  fade through.

**Versions** lists the installed versions, newest first, each with tags that say how it is
used: `versionGlobal` for the current one, `versionInProject` for each project that uses
it, `versionLinked` (the second line ends with the folder that it points at),
`versionCopyOf`, and `@<alias>` for each alias. A version that the health check finds wrong
is tagged, with the icon `warning`, `driftTag` for one that changed and its severity for the
others, and its menu starts with `findingDetails`, which shows the
[finding](#findings).

- The current version has a filled `current` icon and an emphasized label, and no other
  row has an icon; its menu offers
  `versionUseInProject`, `versionUnuse`, `versionCopyPath`, `versionReinstall`
  (`vfox install --reinstall`), `aliasSet` (the [alias dialog](#choices-and-names)) and
  `versionUninstall`.
- Other versions have a split button: `versionUse` makes the version the global
  default; its menu offers `versionUseGlobally` and `versionUseInProject`.
  Their overflow menu offers `versionCopyPath`, `versionReinstall`, `aliasSet` and
  `versionUninstall`.
- While a task runs for a version, its actions are replaced by a loading
  indicator.
- Empty: `sdkInstalledEmpty` with `sdkBrowseVersions`. For a plugin that can find installs
  that are on the machine, `detectTitle` comes first, as in [Linking an
  install](#linking-an-install).
- For a plugin with a profile, a version name is taken apart under its
  title: the distribution (`Temurin`, `OpenJDK`) and the flavours (`JavaFX`,
  `x64`, `OpenHarmony`) as a second line.

#### Versions to download

The view replaces the tabs, under a button that leads back to the versions (`sdkVersions`)
and the title `toolchainDownloadTitle`. It runs `vfox search` the first time it is opened.
The first row holds:

- the **search button** `availableChoiceButton` ("Distribution: Temurin"; the
  label of the choice is the profile's, the icon `registry`), which opens the
  [choices dialog](#choices-and-names) of what the search lists, when the
  profile has such a search (`java`); the choice becomes the argument of
  `vfox search` and is kept in the settings (`searches`) per plugin, so that it
  survives a restart and is the same in the web interface, and the list of the earlier
  choice goes away at once;
- `availableInstallByName`, which opens the [install by name dialog](#choices-and-names),
  for a version that the list does not show.

The row stays while the list loads or fails, so that another choice can be made, and
a version that the list does not have can be installed. Then:

- A filter field (`availableSearchHint`) matching versions and notes, a
  connected button group `availableFilterAll` / `availableFilterTagged`
  (versions with a note such as LTS) / `availableFilterInstalled`, and the
  number of listed versions (`availableCount`).
- **Filter chips**, one row per facet of the profile that at least one listed
  version has a value of, with the label of the facet in front (`Support`:
  LTS, JavaFX; `Channel`: stable, beta, dev, OpenHarmony; `Architecture`: x64,
  arm64), and `availableClearFilters` while a chip is on. A chip is a filter
  chip of Material 3 (see [the design system](design-system.md#components)):
  chips of one facet are alternatives, facets narrow each other and so do the
  filter field and the button group.
- A lazily built segmented list. Each version shows its note as a tag and the
  bundled tools (`npm 11.19.1`); for a search that lists several
  distributions, also a tag with the distribution. The trailing action is a split
  button: `versionInstall`, and in its menu `versionInstallUse` (`vfox install
  --use`: it makes the version the global default once it is installed); for an
  installed version, a disabled `versionInstalled`; while installing, a wavy
  progress indicator with `taskDownloading` and a cancel button.

#### Linking an install

An SDK that is already on the machine is linked instead of downloaded. For a plugin that
can find such installs (its files do not show that it cannot; see
[profiles](profiles.md#where-profiles-come-from)), vfox is asked for them without linking
any (`vfox link --detect <plugin>`, see
[the CLI contract](vfox-cli-contract.md#sdks-on-the-machine)): `detectLoading` while it looks, then
each install with its version, path and note and `detectLink`, which queues
`vfox link <plugin>@<version> <path>`; `detectNone` without any, and
`detectUnsupported` for a plugin that says that it cannot look.

- On the page of a plugin with no installed version, under `detectTitle`, with a refresh
  button and, when nothing is found, `detectChooseFolder`.
- Under `systemByOtherTools`, the installs of the plugin that other tools made and it does not
  find itself (see [the SDKs of the system](#sdks-of-the-system)), also for a plugin that cannot
  look; they link, or install their version with vfox, as there.
- In the dialog `linkExistingTitle` of `toolchainLinkExisting`, which ends with
  `detectChooseFolder`.

`detectChooseFolder`, and `toolchainLinkExisting` for a plugin that cannot find installs,
open the [link dialog](#choices-and-names).

**Options** is built from the profile of the plugin, in segmented lists. It holds
settings and what no control says; what a button or a dialog already says is not
said again (a name is explained in the install by name dialog, the shorthands
are its chips):

- `optionsVariables`: one item per environment variable the plugin reads (the
  GitHub mirror of Java and Flutter, the download mirror of Node.js, the
  storage mirror of Flutter, the C library of Node.js, tagged
  `optionsVariableAdvanced`), with the variable name, its value (with the name
  of the mirror, if it is one that was checked) or `optionsVariableUnset` (Default), and
  `optionsVariableChange`, which opens the [variable dialog](#choices-and-names).
  A variable that is on or off has a switch at the end of its item instead;
- `optionsLegacy`: the switch `configLegacyEnable` of the vfox configuration, with
  the version files that the plugin lets vfox read as tags under its title
  (`.sdkmanrc`; `.node-version` and `.nvmrc`), and, where the strategy matters
  (Node.js), `configLegacyStrategy`. A plugin that reads no version files has no such
  section, and one that is not affected by the strategy has no choice of it;
- `aliasTitle`: the aliases of the plugin (`vfox alias list <plugin>`), loaded when
  the tab opens, each with its target and `aliasUnset`, and `aliasSet`, which opens
  the [alias dialog](#choices-and-names), with a refresh button that asks again; a plugin
  without aliases has the button and nothing else;
- `optionsTips` (Notes), at most a few lines of the profile that no control says;
- `optionsDocs`: links that open the documentation of the plugin in the
  language of the application.

### Confirmations and dialogs

- Removing a plugin: `sdkRemoveTitle` / `sdkRemoveBody` (with the number of
  versions that will be deleted), destructive confirmation `sdkRemoveConfirm`.
- Uninstalling: `versionUninstallTitle` with `versionUninstallBody`, or
  `versionUninstallCurrentBody` for the current version.
- Reinstalling a version: `findingReinstallTitle` with `findingReinstallBody`, destructive
  confirmation `versionReinstall`. A linked version, which vfox does not own, is not
  offered it.
- Using in a project: `useProjectTitle` / `useProjectBody`, a directory field
  with a browse button; the directory must exist (`useProjectInvalid`).

Dialogs scale in on a spring.

#### Choices and names

- **Choices** (`searchChoose…`): a dialog titled with the label of the choice
  (`Distribution`), a filter field (`searchChooseHint`, matching the short name,
  the long name, the name and the maker, in both languages) and a list of the
  choices in the order of the profile, the popular ones first; each shows its
  name, its maker and its short name, a check mark where it is the current one
  and `searchChoiceDefault` where it is the one vfox lists without an argument.
  Choosing one closes the dialog and lists it.
- **Install by name** (`installName…`): a field `installNameField`, which takes
  what follows `<plugin>@` in `vfox install`, with the guide of the profile of the
  plugin under it (how a name is written), and, for
  a plugin with a profile, `installNameExamples`, one filter chip for each
  shorthand that fills the field, and the meaning of the shorthand that is
  typed. An empty name (`installNameRequired`) or one that has a space or a dash in
  front (`installNameInvalid`) is refused. A switch `installUseAfter`, off at first,
  adds `--use`. The confirmation queues `vfox install --yes [--use] <plugin>@<name>`
  and shows the list of the tasks.
- **Link** (`linkPath…`): the name that vfox lists the version under
  (`linkVersionField`, with the rules of a version name) and the directory that holds
  the SDK (`linkPathField`, with a browse button; it is required), and a switch
  `linkForce`, off at first, that points an already linked version somewhere else
  (`--force`). The confirmation queues `vfox link [--force] <plugin>@<version> <path>`
  and shows the list of the tasks.
- **Alias** (`aliasSet`): the alias (`aliasField`, with `aliasHint` in the empty field) and the version it
  names (`linkVersionField`, which starts with the version of the row that opened
  the dialog, or else the current one). Both follow the rules of a version name.
  The confirmation queues `vfox alias set <plugin> <alias> <version>`; `aliasUnset`
  queues `vfox alias unset <plugin> <alias>`.
- **Variable** (`variable…`): the help of the variable and its name; for an
  address, a monospaced field `variableAddress` (an address needs `http://` or
  `https://`, `variableInvalidAddress`), and for a text a monospaced field
  `variableValue` (one line, `variableInvalidText`); `variablePresets`, a chip for
  every value of the profile, and a chip `variableDefaultOption` that takes the
  variable away. The chips of a choice (`musl`, `glibc`) are its only values
  (`variableInvalidChoice`). The value goes to the extra environment of the
  settings, which the settings page shows too.
- **Confirm a value** (`variableConfirm…`): before a value that the application
  did not ship is set (from the plugin's own profile, the online directory or a
  file of the user), a dialog with the `warning` icon shows `KEY=value`
  (`variableConfirmBody`), with `variableConfirmAction` and Cancel. A value that
  the user types is theirs and asks nothing.

## Plugin registry

A page of the toolchain, which `navAddPlugin` opens; its back button, and choosing the
toolchain in the navigation, return to the installed plugins.

- Header: `pluginsTitle`; actions: refresh and `pluginsAddCustom`.
- A search bar (`pluginsSearchHint`, matching name and homepage) and a
  connected button group `pluginsFilterAll` / `pluginsFilterOfficial` /
  `pluginsFilterCommunity`.
- A responsive grid of cards: avatar, name, a `verified` icon for official
  plugins (tooltip `pluginsOfficial`), the repository path, a button that opens
  the homepage, and `pluginsAdd` — or `pluginsAdded` for installed plugins,
  which opens the plugin in the toolchain.
- `pluginsAddCustom` asks for a source (URL or path of a `.zip` archive or a
  `.lua` script, with a file chooser limited to these types, labelled
  `pluginsCustomFileType`) and an optional alias. vfox moves local `.lua` files
  away, so the application passes it a temporary copy (see
  [the CLI contract](vfox-cli-contract.md#known-quirks)).

## Task dock

A bar under the pages that says what runs and opens the [list of the tasks](#tasks), above
the navigation bar on a narrow window. It is on every page but the overview and the list,
which show the work themselves, while a task runs or waits, or while a task failed that
was not seen. Where the interface draws transitions, it collapses into and out of the page.

- While tasks run: the loading indicator, the title of the newest running task (with its
  environment on a computer with more than one), `taskDownloading` or `taskStatusRunning`
  (`taskStatusQueued` while it waits), then `tasksDockRunning` for the others that run and
  `tasksDockQueued` for those that wait, a wavy progress bar when the progress is known,
  and the buttons `actionCancel` and `taskView`.
- With nothing queued or running but a failure that was not seen: the error icon,
  `taskFailed`, vfox's message in at most two lines, `taskView` and `tasksDockDismiss`.
  A failure is seen once the list of the tasks was open, or once the dock was dismissed.

## Tasks

The list of the tasks of every [environment](#environments), which the dock, `tasksAll` of
the overview and the snack bars open. Its back button returns to the page that it was
opened from, whose destination stays selected in the navigation. A segmented list of what
runs, then what waits in the order that it starts in, then what ended, the newest first,
with `tasksClearFinished` in the header. Each task shows:

- a mark: the loading indicator (running), its place in line while it waits (each
  environment counts its own, from 1), `error` (failed), and else the avatar of the plugin
  that it was about, which tells the rows of many installations apart (`succeeded` or
  `cancel` for one about no plugin);
- its title (`taskInstall`, `taskUse`, …) and status text, which begins with the
  name of its environment on a computer with more than one; failed tasks show
  vfox's error message;
- for running installations, the wavy progress indicator;
- cancel (queued or running), retry (failed or cancelled) and a toggle that
  expands the output: the command line and the output in a monospaced, selectable
  block with a copy button. Only the newest 500 lines of a finished task are
  kept; older lines are counted, not shown (`taskDroppedLines`).

When a task finishes while another page is shown, a snack bar reports it
(`taskSucceeded`), naming its environment on a computer with more than one
(`taskInEnvironment`). Failures (`taskFailed` plus vfox's message) stay until
dismissed and offer `taskView`, which opens the list, except on a page whose dock says
them. Snack bars sit above the dock; in the web interface, one that says what the one shown says
takes its place, so that many tasks of one action do not stack the same message.

## Settings

Grouped in segmented lists:

- **Appearance**: theme (`themeSystem` / `themeLight` / `themeDark` as a
  connected button group), the animation (`settingsMotion`: `motionSystem` /
  `motionFull` / `motionReduced` as a connected button group; see
  [motion](design-system.md#motion)), `settingsSystemColor` (switch), eight colour swatches
  (choosing one turns the desktop colour off; the selected swatch morphs into a
  flower shape), and the language (`languageSystem` / `English` / `简体中文`;
  language names are always written in their own language).
- **Other devices**: a section whose first switch lets the Docker gateway, phones and other
  computers connect (`settingsRemote`, a switch that asks for a confirmation first, since it opens
  the computer to the network; its subtitle says why it cannot, `webRemoteFailed`, when the port is
  taken). The application shows no web interface on its own computer, so there is no switch for one.
  The lightweight mode (`settingsLightweight`, a switch that keeps the application running without
  its window for the other devices; needs other devices, which its subtitle says when they are off,
  `settingsNeedsOtherDevices`). While other devices are allowed, the list adds the port (`settingsWebPort`, a text field saved on Enter or when leaving the field,
  and refused when it is not a port from 1024 to 65535), the public address (`settingsWebPublicAddress`, a
  text field for the address at which a reverse proxy, a tunnel or the gateway publishes the application,
  which the pairing links and the code then carry), the public tunnel (`settingsPublish`, a switch that
  asks for a confirmation first: a Cloudflare quick tunnel), *Pair a phone* (`webPair`: the addresses of
  the computer, and a dialog with the QR code of a pairing link, the link, the choice among the
  addresses when there are several, and `webPairNew`) and the certificate (`webCertificate`: made by
  the application, or the files of the user, with the SHA-256 fingerprint in lines that can be
  selected). While the lightweight mode is on and other devices are allowed, *Quit vfox+* (`webQuit`,
  after a confirmation) ends the application, which closing the window no longer does. With no
  window, the application has an icon in the tray (`trayToolTip` says what it is) whose menu has
  *Open vfox+* (`trayOpen`) and *Quit vfox+* (`webQuit`, without a confirmation: there is no window
  to ask in). The icon is the fox of the application
  icon without its plate; see [the architecture](architecture.md#the-tray).
- **SSH hosts**, on the desktop: the [hosts](#ssh-hosts) that the person adds, edits and removes.
- **vfox**: the executable with its origin (`settingsExecutableDetected`,
  `settingsExecutableCustom` or `settingsExecutableMissing`) and version, a
  browse button and, for a custom executable, `settingsExecutableDetect`; the
  extra environment variables as `KEY=VALUE` lines with validation
  (`settingsEnvironmentInvalid`). They are those of the environment that is
  shown, whose name heads the section for another one than the computer
  (`environmentSettingsHeader`); there the path of vfox is typed in a dialog
  (`environmentExecutableChange`, `environmentExecutableTitle`). The vfox
  configuration below is that environment's too.
- **vfox configuration**: an editor for each key listed in
  [the CLI contract](vfox-cli-contract.md#configuration) — switches for booleans
  (among them `diagnostics.onUse`), a menu for `legacyVersionFile.strategy` and for
  `path.mode` (`pathModeLegacy`, `pathModeBaseline`, `pathModeAggressive`), text fields
  (saved on Enter or when leaving the field; clearing a field resets the key) for the
  rest, and `configOther` for keys the GUI does not know. A key that holds a list or a
  table, such as `path.preserve` or `diagnostics.ignore`, which `vfox config` cannot set,
  is shown as vfox prints it, with `configListReadOnly` and, when it is not empty,
  `actionReset`. `aliases` is not edited here: the aliases of a plugin are in its options.
- **About**: application name, version and license, links to the source code
  and the vfox documentation, and the open-source licenses of the dependencies,
  including the bundled Material Symbols icons (Apache-2.0, Google).

## Accessibility

- Every icon-only button has a tooltip, which also serves as its accessible
  name.
- Selected items, toggles and button groups expose their selected state.
- Headers are marked as headers.
- All motion stops or becomes instantaneous when the platform asks for reduced
  motion, unless the person chose full animation on the desktop (`motionFull`), and
  on the desktop when they chose reduced animation (see
  [the design system](design-system.md#motion)).
- Text follows the platform text scale; layouts wrap rather than clip.

## Phone app

The phone app ([`mygo/phone`](../../../mygo/phone)) shows the four destinations of the window with the
same names and icons, as a navigation bar at the bottom of the screen, as the compact layout above
describes, with the [task dock](#task-dock) above it.

The destinations show one [environment](#environments) of the computer at a time, with the strip and the
dialog above; a destination about a vfox that cannot run there says why, and the list of the tasks names the
environment of each task on a computer with more than one.

The app draws its bars itself, and none of the system's screens: the page of a destination heads itself
with its title under the status bar, and a page above the tabs has a bar with its title, a back button and
its actions. The system's back key and its predictive back gesture go back a page.

The pages above the tabs are the detail of an SDK, a task with its output, the full log of a task, and
the pairing page. A paired phone shows nothing above the tabs, except while it checks the saved computer
(*Connecting to the computer…*, with a progress indicator). When the computer does not answer, a bar above
the tabs says *The computer did not answer. Check the network, and that vfox+ runs on the computer.* and
offers *Retry*; the tabs stay on the screen. A connection that was working and breaks is given five seconds,
in which the phone tries again, before the bar says so, so that a break of a moment moves nothing.

The pairing page is shown when the phone has no computer, when it must pair again (*This phone must pair
again*), when the computer's certificate changed (*The computer's certificate changed*), and as a page above
the tabs for *Pair a new link*. It has a short explanation (*How to pair*) and a field for the pairing link,
which three buttons fill: *Paste*, *Photo* (the camera reads the code) and *Picture* (an image of the code).
*Connect* checks the computer and opens the dialog *Trust this computer?*. The dialog shows
*Checking the computer…* while the check runs, then the fingerprint of the certificate, with *Cancel* and
*Trust and pair*. A line in red warns when the fingerprint is not the one paired before. The phone pairs
only when the person chooses *Trust and pair*.

Settings holds the card *This phone* (the computer it is paired with, *Pair a new link* and *Disconnect*),
the connections of other devices (*Connections*: *Other devices*, with the port and the lightweight mode;
*Pair a phone*; and *Quit vfox+*, which quits the application on the computer), *Application* (*vfox
executable*, *Application language*, *Interface language* and *Environment variables*) and *vfox config*,
the configuration of vfox. The application language is the computer's, and the phone sets it there. The
interface language is a preference of the phone's own, which changes only its screens: it follows the
system's languages, or is one of English and Simplified Chinese.

The overview draws the same [pictures](design-system.md#pictures) as the desktop's, from the computer's
[scene](remote-protocol.md#scene): the installations in the mode that the phone chooses and keeps, with their
stages under it, and the map of what is in use or the lists, which the phone chooses between and keeps too. A
finger turns a picture sideways only, so that a swipe up or down on it scrolls the page. A computer with an
older vfox+ answers no scene, and the overview then has the rows of the tasks and the lists alone.

The overview lists the [findings](#findings), the [SDKs of the system](#sdks-of-the-system), whose page the
icon `detect` of the toolchain opens too, and the [terminals](#terminals) of the computer.

Its components, colours, shapes and springs are the desktop's; see [the design system](design-system.md#phone-app).
