# Contributing to vfox-plus

> [简体中文](../../zh-CN/dev/contributing.md)

Thank you for helping! This repository holds the vfox-plus application (see
the [user guide](../user/index.md)); most of what follows applies to all of its parts.

## Ground rules

- A commit names the people who wrote and reviewed it. Do not add
  `Co-authored-by` trailers for AI agents or tools; the repository workflow
  rejects them.
- Code comments, commit messages and pull requests are written in
  **English**. User-visible texts go through the translation catalogues in
  [`shared/i18n`](../../../shared/i18n) and are available in English and Simplified
  Chinese.
- Documentation is written in **English with a Simplified Chinese translation**:
  every Markdown document has a Chinese counterpart (see
  [Documentation languages](#documentation-languages)).
- Every source file starts with the Apache-2.0 license header used in this
  repository. Check with
  `docker run --rm -v "$PWD:/github/workspace" apache/skywalking-eyes:0.9.0 header check`
  and add missing headers with `header fix`.
- Runtime dependencies must be licensed under terms compatible with the Apache
  License 2.0.
- Behaviour shared by the layers — the vfox CLI contract, screens,
  design tokens, translations, icons, settings — is specified in this `dev/`
  directory and in [`shared/`](../../../shared/). Change the specification together with the code.
- Files use UTF-8, LF line endings and a final newline (see
  [`.editorconfig`](../../../.editorconfig) and [`.gitattributes`](../../../.gitattributes)).
- Binary files are not committed. Upload screenshots and other images to an
  image host and link them (see [Screenshots](#screenshots)); generate binary
  build inputs, such as the logos of the Windows package, at build time.
  CI rejects binary files.

## Workflow

To set up a machine (Ubuntu 26.04, on its own or in WSL2), or to work in the dev
container, see [Development environment](environment.md).

1. Open an issue or comment on an existing one before large changes.
2. Create a branch from `main` and keep pull requests focused.
3. Run the checks; they are the same as in CI and listed in the
   [mygo README](implementation-mygo.md#everyday-commands):

   ```sh
   cd mygo
   golangci-lint fmt --diff
   golangci-lint run && golangci-lint run --build-tags e2e
   CGO_ENABLED=1 go test -race -coverprofile=coverage.out ./... && vfxtool coverage coverage.out 85
   go test ./ui -run TestTheScreensAreWithinTheBudgets
   ```

   To run every check, the end-to-end tests and the packaging without installing
   anything but Docker, and without any risk for the vfox installation on your
   machine, use the sandbox, `vfxtool sandbox all` (see
   [shared/sandbox](sandbox.md)).

4. Describe what changed and how you tested it in the pull request. Include
   screenshots for visual changes, in light and dark themes.

## The phone app

The phone app is [`mygo/phone`](../../../mygo/phone), built for Android by the mygo CLI
([Packaging the phone app](packaging-android.md)). On a machine that has the tools that
[`mygo/phone/versions.env`](../../../mygo/phone/versions.env) pins, or in the
[dev container](environment.md#the-dev-container), which has them, build it from the root of
the repository:

```sh
vfxtool prepare --root mygo
vfxtool appicon mygo/phone/resources
cd mygo/phone && mygo build -platform android/amd64
```

`vfxtool prepare` collects the translations, the icons and the licenses that the `mygo` module compiles in
and the phone app imports, and `vfxtool appicon` writes the icons of the app; git ignores both (the dev
container runs both when it is created). The APK and the AAB land in
`mygo/phone/dist/android/`, signed with the debug key of the machine. To look at the screens on
Linux without an emulator, `go run ./phone` from `mygo/` opens the app in a window of a phone's
size. To pair it with the desktop application on an emulator, see
[Run the app](environment.md#run-the-app).

Neither is needed to check a change: [`phone.yml`](../../../.github/workflows/phone.yml) builds the
app for every change of `mygo/` and `shared/`, drives it on an emulator against the fake vfox and keeps
the APK, the pictures, the logs and the memory as artifacts of the run, so the Android build and
emulator, which take a lot of a computer, can stay in CI.

## Continuous integration

| Workflow | Runs on | Checks |
| --- | --- | --- |
| [`repository.yml`](../../../.github/workflows/repository.yml) | every change | License headers (SkyWalking Eyes), workflows (actionlint), vfxtool (`gofmt`, `go vet`, `go test`), documentation languages and links (`vfxtool docs-check`), Markdown (markdownlint), shared JSON, no committed binary files, and the [workflow that plugin repositories call](profiles.md) on a plugin of the repository |
| [`memory.yml`](../../../.github/workflows/memory.yml) | the end of the `mygo` or `phone` workflow, on pull requests | One comment on the pull request with the memory of the application, and the difference from `main` (see [Memory in pull requests](memory.md#memory-in-pull-requests)) |
| [`mygo.yml`](../../../.github/workflows/mygo.yml) | `mygo/`, `shared/` | Formatting and lint (golangci-lint, with and without the end-to-end build tag), unit tests with the race detector and the coverage gates, the licenses of the Go modules, end-to-end scenarios that drive the built application against captured output and against the real vfox, the real vfox in [development containers, in a distribution of WSL and on hosts over SSH](environments.md#tests), the [activation of each shell](vfox-cli-contract.md#activating-a-shell) and the [health check](vfox-cli-contract.md#health-aliases-and-linked-versions) with the real vfox on Linux, macOS and Windows, the Docker image of the gateway built and run against the application, the memory measurement, the census of the screens of the desktop on Linux, on Windows (Server 2025 and 2022, and 11 on ARM) and on macOS (26 and 15, and 15 on Intel), release build with a smoke test, `.deb` and `.tar.gz` for amd64 validated with lintian and installed into a clean Ubuntu container, the classic snap packed from that `.deb` on core26 and started, and the arm64 `.deb` and `.tar.gz` validated with lintian and by the machine type of their program, as no arm64 machine installs them, unsigned `.msix` and `.msixbundle` for Windows 11 (x64 and arm64) validated with `vfxtool validate-msix` on Linux, and validated plus installed/uninstalled on Windows Server 2025 (x64) and Windows 11 on ARM (arm64) |
| [`sandboxes.yml`](../../../.github/workflows/sandboxes.yml) | `mygo/sandbox/`, `mygo/versions.env`, `shared/sandbox/`, `shared/tooling/` | Builds the Docker sandbox and runs its parts in it (`vfxtool sandbox check`, `e2e` and `package`, and the four groups of the census), each in a job of its own |
| [`phone.yml`](../../../.github/workflows/phone.yml) | `mygo/`, `shared/` | Builds the APK and the AAB of the [phone app](#the-phone-app) for the x86_64 emulator, signed with the debug key, and drives it on an emulator against the fake vfox: it pairs the app with the desktop application through the deep link, visits its four tabs and measures it cold (the median of five starts) and paired (see [The phone app](memory.md#the-phone-app)), then takes pictures of it in a run of their own, and in a run started by hand those of its guide, against a machine with every official plugin ([Screenshots](#screenshots)). A job on a Windows runner rehearses the signing of the APK of the release ([Signing status](packaging-android.md#signing-status)) |
| [`devcontainer.yml`](../../../.github/workflows/devcontainer.yml) | `.devcontainer/`, `mygo/versions.env`, `mygo/phone/versions.env` | Builds the [dev container](environment.md#the-dev-container), starts it the way an editor does and uses it: the tools against the pinned versions, lint, the end-to-end scenarios in the virtual display, the build of the phone app, and the checks that use Docker |
| [`release.yml`](../../../.github/workflows/release.yml) | by hand, from `main`, or a `v*` tag | Sets the version and commits it to `main`, tags `v<version>`, packages and publishes the GitHub release that the self-update check reads, with the phone app's APK and the Linux arm64 packages |

Dependabot keeps the Go modules and the GitHub Actions up to date; actions are
pinned to commit SHAs.

The workflows install their Ubuntu packages with
[`install-linux-packages`](../../../.github/actions/install-linux-packages/action.yml), which
keeps the downloaded archives in a cache (one for each list of packages and each
week) and downloads what the cache lacks eight files at a time, continuing what was cut
and trying the next mirror when one is slow, in 15 minutes at most. The Ubuntu mirror of
the runners is slow for some of them at times: on 2026-10-23 a job got 40 KB/s for a
connection while others downloaded 90 MB in seconds. apt does not check an archive that is in the
directory, so the action checks every archive by its hash. A run that cannot finish
saves what it downloaded, so that the next one gets further.

A pull request that rebuilds the application gets a comment with its memory and
the difference from `main`, which the next commit replaces instead of adding
another one. A change that is more than the noise between CI runs is in bold; read
[Memory in pull requests](memory.md#memory-in-pull-requests) before you trust a small
one.

## Release

A release is one manual run of the Release workflow:

1. Actions, Release, Run workflow. Keep the branch `main`: the job refuses any
   other branch. Type the version without the `v`, for example `1.0.0`.
2. The job checks the request before it changes anything. The version must have
   the form `major.minor.patch`, be newer than the newest tag, and have no tag
   yet. The last `mygo` run on `main` must have passed: the release vets and
   smoke-tests the build, but runs no tests.
3. The build job sets the version in `mygo/VERSION`, in the `Version` constant of
   `mygo/ui/app.go`, in the `version` of `mygo/phone/mygo.json`, and in the `<releases>` list of the
   [metainfo](../../../shared/packaging/linux/dev.vfox.VfoxPlus.metainfo.xml), and
   commits that in the name of the person who started the run. It builds the
   packages that [`mygo.yml`](#continuous-integration) builds, for amd64 and for
   arm64, the Windows `.msix` packages with the publisher of their certificate, the
   APK of the phone app, which the next step signs, and the classic snap from `snap/snapcraft.yaml`. It pushes
   nothing.
4. The `sign-windows` job, which waits for the approval, signs the Windows packages
   with Artifact Signing and installs the bundle to check it ([Signing the
   release](packaging-windows.md#signing-the-release)). It signs the APK with the
   release key too ([Signing status](packaging-android.md#signing-status)).
5. The publish job attests the Linux packages and checks the files of the release.
   Only then does it push the commit
   to `main`, tag `v<version>`, and publish the GitHub release with
   `--generate-notes`. The release holds the `.deb` and the `.tar.gz` of Linux for
   amd64 and for arm64, the APK, the snap (amd64), and the signed `.msix` of each
   architecture with the signed `.msixbundle`. The self-update check reads the
   `.deb` or the `.tar.gz` of the platform, and the `.msix` or the `.msixbundle`;
   the rest is for manual use.

The APK is signed with the release key, the same one for every release (see [Signing status](packaging-android.md#signing-status)): a release installs over the one before it, and the job refuses to run without the key. The secrets of the release and the signing identity are in the `release` environment. A run waits there once, for an approval from a member of `@version-fox/vfox-maintainers` or `@version-fox/vfox-committers`, before `sign-windows` signs the Windows packages and the APK: the publishing follows without a second approval. An administrator may start it without the approval.

Set `dry-run` to build, sign and install everything without pushing, tagging or
publishing. Start a release that way first when its signing or its secrets change. The signing
of the APK is rehearsed before that, on every change, by the `signing` job of
[`phone.yml`](../../../.github/workflows/phone.yml), with the script of the release and a key
that the job makes: what a dry run adds is what only the release has, its secrets, the steps of
Azure and the approval ([Signing status](packaging-android.md#signing-status)).

The version commit starts no CI run on `main`, because GitHub starts no workflow
for a push made with a workflow's own token. So no test runs on that commit: the
last `mygo` run before it is the one that counts, which is why the job checks it.

Pushing a `v*` tag runs the same jobs without setting the version: the commit of
the tag must say the version already, or the job refuses it.

If a run fails before the push, nothing has changed on GitHub: fix the cause and
run it again. If it fails after the push, the version commit may already be on
`main`. The next run finds the files saying the version, and does not commit
again. Delete what the failed run left behind: the tag, with `git push origin
--delete v<version>`, and the release if one was published, with `gh release
delete v<version>`. Then run again.

## Documentation languages

Every Markdown document lives under `docs/`, first by language, then by
audience, with English canonical and Simplified Chinese translated in the same
pull request. The Chinese translation follows the English section by section,
keeping code blocks, command lines, file paths and the glossary of
[i18n.md](i18n.md) unchanged.

| English (canonical) | Simplified Chinese |
| --- | --- |
| `docs/en/user/*.md` | `docs/zh-CN/user/*.md` (same base name) |
| `docs/en/dev/*.md` | `docs/zh-CN/dev/*.md` (same base name) |

User guides (`user/`) are for people who run vfox-plus: installing, using the
desktop application, the browser and the phone app. They never mention
building from source, the repository layout, the vfox CLI contract or any
other developer topic. Developer specification (`dev/`) is for contributors:
architecture, contracts, UI and design specifications, packaging and tooling.

The repository root and the source directories keep only thin entry points
(`README.md`, `mygo/README.md`, `shared/*/README.md`) that link into `docs/`;
the substance lives in `docs/`.

Each document links to its counterpart at the top (`[简体中文](…)` in English,
`[English](…)` in Chinese) and `vfxtool docs-check` verifies the mapping; the
repository workflow fails when a document has no counterpart. Future documents
follow the same table: add both files together.

## Markdown

CI checks every document with [markdownlint](https://github.com/DavidAnson/markdownlint),
configured in [`.markdownlint.yaml`](../../../.markdownlint.yaml). Run the check
before you push, with the image that CI uses (pinned by its digest):

```sh
docker run --rm --volume "$PWD:/workdir" \
  ghcr.io/igorshubovych/markdownlint-cli:v0.50.0@sha256:db7dcb73cd3163cc45854b60fc21eefe1ebe7fa52aad758706010b64a4778900 \
  --ignore-path .gitignore "**/*.md"
```

Two habits matter most:

- **Write a URL in angle brackets**, `<https://vfox.dev/>`, or as the target of a
  link, `[vfox](https://vfox.dev/)`. GitHub turns a bare URL into a link up to
  the next space, so the `)` after it, and in Chinese text the full-width `）`, `，`
  and `。`, become part of the address and the preview shows a wrong URL.
- **Close every link with `]`**: `[text](target)`. A `[text(target)` is no link and
  shows as it is; `vfxtool docs-check` fails on it.

A `|` ends the cell of a table even inside code; write `\|` there.

## Common changes

### Texts

Add or change messages in [`shared/i18n/app_en.arb`](../../../shared/i18n/app_en.arb)
with a `description` (and placeholder metadata), then translate them in
[`app_zh.arb`](../../../shared/i18n/app_zh.arb). See [docs/i18n.md](i18n.md),
including the glossary.

### Icons

Add the Material Symbol to [`shared/icons.json`](../../../shared/icons.json) under a
name that describes its meaning, with the name of the symbol as at
<https://fonts.google.com/icons> (`history`, `folder_open`). Nothing else is to be
added: `vfxtool prepare` cuts the SVGs out of the pinned npm package when it builds,
and fails, naming the icons, for a symbol that the package does not have.

The phone app takes its symbols from the same package, through the same embedded icons, so nothing is
added for it. Its launcher icon is drawn by `vfxtool appicon mygo/phone/resources`: the files
`icon.png` and `icon-foreground.png`, which [`mygo/phone/mygo.json`](../../../mygo/phone/mygo.json)
names (see [Application icon](design-system.md#application-icon)).

To move to a newer version of the package, change `version` and `sha512` in the
`source` of that file. The registry says the checksum in base64; the file wants it
in hexadecimal:

```sh
version=1.2.98
curl -fsS "https://registry.npmjs.org/@iconify-json%2fmaterial-symbols/$version" |
  grep -o '"integrity":"sha512-[^"]*"' | cut -d- -f2 | tr -d '"' | base64 -d | od -An -v -tx1 | tr -d ' \n'
```

### Web interface

The web interface is TypeScript built with Vite, in [`mygo/web`](../../../mygo/web).
Its build bundles the page into the single `mygo/gateway/webapp.html` that the gateway
embeds: edit the sources, run `npm run build` there, and commit the page
with them. `npm test` runs the unit tests of the page; `npm run dev` serves it
with hot reload against a running application (see
[Node and the web interface](environment.md#node-and-the-web-interface)).
The Go tests in `mygo/gateway` still guard the contract of the built page: the
design tokens and the springs, which fail when the theme moves without them,
and the favicon placeholders. Copy of the page lives in its i18n catalogs
(`mygo/web/src/i18n-*`), typed per language, not in `shared/i18n`.

### vfox output

When vfox changes, recapture the fixtures with
`vfxtool capture` and follow
[`shared/fixtures/README.md`](fixtures.md). Document the change in
[docs/vfox-cli-contract.md](vfox-cli-contract.md).

### Diagrams

Draw a diagram in [Mermaid](https://mermaid.js.org/), in a fenced `mermaid`
block that GitHub renders; do not draw it as text art and do not commit an
image. The diagrams of the [architecture](architecture.md),
the [fixtures](fixtures.md) and the [remote protocol](remote-protocol.md#tasks)
set the style: copy the front matter of one of them, which carries the theme, so
that every diagram looks alike in the light and the dark theme of GitHub, and give
it an `accTitle` and an `accDescr` for screen readers.

Colours stand for roles: indigo (`#E4E0FF`) the user interface and waiting,
orange (`#FFE9D0`) state, resources and running, teal (`#D9F2EA`) the core and
success, red (`#FFDAD6`) failure, grey (`#ECEBF3`) automation and what was
cancelled, ink (`#17123F`) what lives outside the application. Break long labels
yourself with `<br/>` (`wrappingWidth` only sets the widest line), write the angle
brackets of a placeholder as `#lt;version#gt;`, and give a subgraph a row of nodes
by chaining them with `~~~`. Look at the result with Mermaid 11 and 12 (the
[live editor](https://mermaid.live) or `mmdc`) before you commit: GitHub shows an
error instead of a diagram that it cannot parse.

### Screenshots

The images of the documentation are not committed: they are hosted on
[freeimage.host](https://freeimage.host), a free image host that needs no
account, and linked.

**The desktop application.** `vfxtool sandbox screenshots` renders the pictures
into `dist/sandbox/mygo/screenshots/`, reproducibly: with the title bar of an
Ubuntu 26.04 GNOME session on X11, drawn by Metacity with the Yaru theme, over the default wallpaper of
Ubuntu instead of the black of a bare X server. It starts the end-to-end build
thirteen times against the fake vfox, drives it to every page through the automation plugin
of mygo, and captures the screen with ImageMagick when the page has settled.

The pictures show a machine that has every official plugin of vfox, with several versions of
each (`VFOX_PLUS_FAKE_INVENTORY=official`, see [the fake vfox](fixtures.md#the-fake-vfox)), and
five projects: `polyglot-monorepo`, whose `.vfox.toml` asks for all twenty plugins and misses four
versions, and `payments-api`, `mobile-app`, `ml-research` and `legacy-services`, which use a few
that are installed. Its lists are long, so the window of these pictures is 1280 by 1120 dp, taller
than the 1280 by 820 dp that the application opens in, on a screen of 1280 by 1160, except in the
run of the registry and the settings and in the compact ones. A picture is as wide as the screen,
and as high as its window with 20 px above and below it. The machine has the SDKs that other
tools installed too (`VFOX_PLUS_E2E_MACHINE=1`), which the application lists by SDK.

| Run | What it shows |
| --- | --- |
| the toolchain | the toolchain and the versions of Node.js that can be downloaded, the overview with the labels of the navigation, and the versions of Java and of Node.js in the dark theme: `toolchain`, `download`, `dark-expanded`, `dark-toolchain`, `dark-download` |
| the registry and the settings, in the window that the application opens in | `plugins`, `dialog`, `settings`, and the settings in Simplified Chinese, `zh-settings` |
| `VFOX_PLUS_FAKE_DELAY=20` | an installation in progress, `installing`, the conveyor of the overview with others waiting behind it, `conveyor`, and the list of the tasks, `tasks` |
| the projects | the projects, and the overview scrolled to the map of what is in use, in both themes and languages: `projects`, `overview`, `dark-overview`, `zh-overview`, `zh-projects` |
| `VFOX_PLUS_E2E_SHELLS=windows` | the overview with all the findings of the doctor, `system-overview`; what a version that changed says, `finding-drift`; the SDKs of the computer that vfox does not manage, `system`; the shells of Windows, Windows PowerShell opened, `terminals`; and those that the computer lacks, opened, `terminals-more` |
| `VFOX_PLUS_E2E_ENVIRONMENTS` | two distributions of WSL and a development container beside the computer, and an SSH host of the settings: the overview of one distribution, `environment`, and the list of them all, `environments` |
| a computer without vfox, whose releases the pictures serve | the page that says so and offers to install it, `vfox-missing`, and what installing it would do, in English and in Simplified Chinese: `install-vfox`, `zh-install-vfox` |
| the profiles | what vfox-plus offers for the plugins that it knows, Java, Flutter and Node.js: `java-installed`, `java-available`, `java-choose`, `java-temurin`, `java-install-name`, `java-all`, `flutter-available`, `options`, `options-mirror`, `zh-options`, `zh-java-available`, `options-aliases`, `alias-set`, `link-manual` |
| Python | the options of Python and the filter of the GraalPy builds: `python-options`, `python-install-method` and `python-graalpy-community`, and in the dark theme `dark-python-options` |
| `VFOX_PLUS_E2E_WINDOW=480x960` | the compact layout, where the window is narrower than 600 dp: the overview scrolled to what is in use and the page of a plugin, `compact-overview`, `compact-detail` |
| the same, with Java | the distributions of Java in the compact layout: `compact-java` |
| `VFOX_PLUS_E2E_ADDRESSES=192.168.1.20`, on the default machine of the fake vfox | the settings of other devices, as a person goes through them: the section while other devices are not allowed, the question that asks before they may connect, the settings that come with them, and the code that pairs a phone: `web-interface`, `web-allow`, `web-remote`, `web-pair` |
| the same, with the language chosen first | the same four in Simplified Chinese: `zh-web-interface`, `zh-web-allow`, `zh-web-remote`, `zh-web-pair` |

The end-to-end build can be told the addresses of the computer with `VFOX_PLUS_E2E_ADDRESSES`, a list
separated by commas, instead of reading them from the network interfaces. The pictures show `192.168.1.20`,
an address of the kind that a home network has, the same at every run and the address of no machine, and
a sandbox that has no network, and so no address of its own, still has one to pair a phone with. It can be
told environments that are not there, too: `VFOX_PLUS_E2E_ENVIRONMENTS`, a JSON array (see
[`mygo/environments_e2e.go`](../../../mygo/environments_e2e.go)), makes each of them run the fake vfox on
this computer, as it does the SSH hosts of its settings; one of the kind `ssh` can say why it cannot be
connected to (`Failure`). So that no picture depends on the programs of the machine, it finds no command on the PATH
for the plugins that could be added or the package managers that installing vfox names, but those that
`VFOX_PLUS_E2E_COMMANDS` lists, such as `python3=/usr/bin/python3,go=/usr/local/go/bin/go`
([`mygo/commands_e2e.go`](../../../mygo/commands_e2e.go)); and it plays the shells of the system that
`VFOX_PLUS_E2E_SHELLS` names (`linux`, `windows` or `darwin`; that of the machine without it) rather than those that
the machine has ([`mygo/commands_shells_e2e.go`](../../../mygo/commands_shells_e2e.go)); it looks for no SDKs
of other tools, but for those of the fake machine of its operating system
([`mygo/internal/fakemachine`](../../../mygo/internal/fakemachine/fakemachine.go)) where `VFOX_PLUS_E2E_MACHINE` is
set ([`mygo/installs_e2e.go`](../../../mygo/installs_e2e.go)); and installing vfox reads releases from the address of
`VFOX_PLUS_E2E_VFOX_RELEASES`, and from nowhere without it
([`mygo/releases_e2e.go`](../../../mygo/releases_e2e.go)). The machine of every official plugin has SDKs of its
own, which the plugins find, and `vfox doctor` has findings about it. The fake vfox and the folders of the projects
of the pictures are in `vfox-plus-demo` in the temporary directory, so that the pictures show the same paths at
every run; the command refuses to start while that folder is there already.

To take another picture, add a `c.shot(s, "name")` to the function of the run in
`shared/tooling/internal/screenshots/screenshots.go` (`toolchainPages`, `settingsPages`, `installing`,
`projects`, `findings`, `installingVfox`, `environments`, `profiles`, `pythonPages`, `compactPages`, `compactProfiles` or
`webInterface`). The steps before it click and wait the way a
person with a screen reader does, through the names that the user sees (the label
of a button, the key that a component gave it), so a renamed button fails the
scenario instead of taking a wrong picture. A list that builds only the rows near what it shows, as the list of
the plugins does, is turned with the wheel until the row shows (`choose`).

The README and the [user guide](../user/index.md) link `overview` (`zh-overview` in Simplified
Chinese), `projects` (`zh-projects`), `dark-overview`, `environments`, `conveyor`, `toolchain`,
`dark-download`, `installing`, `tasks`, `plugins`, `settings` (`zh-settings`), `compact-overview`,
`compact-detail`, `java-choose`, `java-temurin`, `flutter-available` and `options`; the web interface in a
browser, `web-wide-overview`, and on a phone, `webapp-en`, `web-phone-project` and
`web-phone-java-temurin` (`webapp-zh`, `web-phone-zh-project` and `web-phone-zh-java-temurin` in
Simplified Chinese; see below); and the Android app, `android-overview`, `android-projects` and
`android-sdk`. The [usage guide](../user/using.md) links `environments`, `projects` (`zh-projects`),
`system`, `java-install-name`, `options-mirror` and `install-vfox`, and `zh-java-available`, `zh-options` and
`zh-install-vfox` in Simplified Chinese.
The [guide to other devices](../user/remote.md) links `web-allow`, `web-remote` and `web-pair` (with the
prefix `zh-` in Simplified Chinese), and the web interface on a phone: `web-connections-pair` and
`web-connections` (`web-zh-connections-pair` and `web-zh-connections` in Simplified Chinese). The
[guide to the Android app](../user/android.md) links the eleven pictures of the app, and the
[guide to the gateway](../user/gateway.md) the pictures of the gateway (see below). The other pictures are
there to look at when the interface changes; nothing links them.

**The web interface.** Render it with the end-to-end build of the application, in a virtual
display, and headless Chrome, in a language pinned for the picture. `vfxtool webheap` takes the screenshot of the page
that `--tab` opens (`overview`, `projects`, `toolchain`, `registry`, `tasks`, `settings`) or of a scene
that `--scene` plays: `home`, `map` (the overview scrolled to what is in use, which a window as high as a phone's
shows under what needs attention), `project`, `connections`, `connections-pair`, `flutter-chips`, `java-available`,
`java-choose`, `java-temurin`, `java-install-name`, `options`, `options-mirror`, `options-aliases`,
`options-legacy`, `settings-languages`, `alias-set`, `link-manual`, `python-options`, `python-available`, and,
on a machine with SDKs of its own, such as that of every official plugin, `system` (the SDKs of the computer),
`finding` (what a version that changed says), `terminals` (Windows PowerShell opened when the computer has it,
and else its first shell) and `terminals-more` (the shells that the computer lacks, opened) (see
`shared/tooling/internal/webheap/scenes.go`, whose test checks
the elements that the scenes click against `mygo/gateway/webapp.html`). A scene ends by waiting for the page to fit its
window, so a layout that overflows fails the shot instead of making a picture. Every picture gets
an application and a home of its own, because choosing a distribution is kept in the settings of
the application, and a scene that chooses one would change every picture after it. The application
allows other devices, which the connections and the code that pairs a phone need
(`{"webRemote":true}`); it is
told the addresses of the documentation (see above); and the end-to-end build writes a pairing link
to the file that `VFOX_PLUS_E2E_LINK` names, because it has no command line to print it on. The pictures are of the pages that the gateway serves,
so `shoot` starts the gateway as well: it pairs with the application by that link, as a person does on the
page of the gateway (`--application`). The pictures are taken on the machine of every official plugin, with its
five projects, which `vfxtool demo-projects` makes, which is why the inventory of the fake vfox is a variable
of the call; the connections, which need no projects, are taken without them:

```sh
go -C shared/tooling build -o /tmp/vfxtool ./cmd/vfxtool
/tmp/vfxtool prepare --root mygo && /tmp/vfxtool build --e2e --root mygo /tmp/vfox-plus-e2e
go -C mygo build -o /tmp/vfox-plus-gateway ./cmd/vfox-plus-gateway

# The fake vfox, and the folders of the projects of the pictures, whose paths the pictures show, with the settings
# that list them.
demo=/tmp/vfox-plus-demo
/tmp/vfxtool demo-projects $demo /tmp/demo-settings.json
mkdir -p $demo/bin && cp /tmp/vfxtool $demo/bin/vfox

# shoot NAME LANGUAGE WIDTH,HEIGHT [options of webheap]
# INVENTORY=official shoot ... plays the machine of every official plugin with the SDKs of other tools,
# NOPROJECTS=1 one without projects, SHELLS=windows one with the shells of Windows.
shoot() {
  name=$1 lang=$2 window=$3; shift 3
  home=/tmp/shot-home
  rm -rf $home && mkdir -p $home/run $home/.config/vfox-plus && chmod 700 $home/run
  # The settings of demo-projects, {"projects":[...]}, after the others.
  projects=$(cat /tmp/demo-settings.json)
  projects=",${projects#\{}"
  [ -n "${NOPROJECTS:-}" ] && projects='}'
  echo '{"webRemote":true,"vfoxExecutable":"'$demo'/bin/vfox"'"$projects" > $home/.config/vfox-plus/settings.json
  (
    export HOME=$home XDG_CONFIG_HOME=$home/.config XDG_RUNTIME_DIR=$home/run PATH=$demo/bin:$PATH NO_COLOR=1 \
      VFOX_PLUS_FIXTURES=$PWD/shared/fixtures/vfox-1.1.0 VFOX_PLUS_E2E_LINK=$home/link.txt \
      VFOX_PLUS_E2E_ADDRESSES=192.168.1.20
    [ -n "${INVENTORY:-}" ] && export VFOX_PLUS_FAKE_INVENTORY=$INVENTORY
    [ "${INVENTORY:-}" = official ] && export VFOX_PLUS_E2E_MACHINE=1
    [ -n "${SHELLS:-}" ] && export VFOX_PLUS_E2E_SHELLS=$SHELLS
    exec setsid xvfb-run -a dbus-run-session -- /tmp/vfox-plus-e2e >$home/app.log 2>&1
  ) &
  app=$!
  for i in $(seq 1 30); do
    LINK="$(grep -o 'http://127\.0\.0\.1:[0-9]*/auth/connect/[0-9a-f]*' $home/link.txt 2>/dev/null | head -1)"
    [ -n "$LINK" ] && break
    sleep 1
  done
  # The gateway serves the page: it runs with a home of its own, and prints the link that pairs a browser with it.
  gw=/tmp/shot-gateway
  rm -rf $gw && mkdir -p $gw/config
  (export HOME=$gw XDG_CONFIG_HOME=$gw/config; exec /tmp/vfox-plus-gateway >$gw/log 2>&1) &
  gateway=$!
  for i in $(seq 1 30); do
    PAIR="$(grep -o 'https://localhost:8080/auth/connect/[A-Za-z0-9_-]*' $gw/log 2>/dev/null | head -1)"
    [ -n "$PAIR" ] && break
    sleep 1
  done
  /tmp/vfxtool webheap --server https://localhost:8080 --pairing "$PAIR" --application "$LINK" \
    --output /tmp/shot.txt --screenshot "$name.png" \
    --lang "$lang" --window "$window" --idle 0 --chrome "$(which google-chrome)" "$@"
  kill $gateway; wait $gateway 2>/dev/null
  kill -- -$app
}
INVENTORY=official shoot webapp-en en 412,915 --scene map
INVENTORY=official shoot webapp-zh zh 412,915 --scene map
INVENTORY=official shoot web-phone-java-temurin en 412,915 --scene java-temurin
INVENTORY=official shoot web-phone-zh-java-temurin zh 412,915 --scene java-temurin
INVENTORY=official shoot web-phone-project en 412,915 --scene project
INVENTORY=official shoot web-phone-zh-project zh 412,915 --scene project
INVENTORY=official shoot web-wide-overview en 1280,1150 --scene home
NOPROJECTS=1 shoot web-connections en 412,915 --scene connections
NOPROJECTS=1 shoot web-connections-pair en 412,915 --scene connections-pair
NOPROJECTS=1 shoot web-zh-connections zh 412,915 --scene connections
NOPROJECTS=1 shoot web-zh-connections-pair zh 412,915 --scene connections-pair
INVENTORY=official shoot web-python-options en 412,915 --scene python-options
INVENTORY=official shoot web-python-available en 412,915 --scene python-available
INVENTORY=official shoot web-zh-python-options zh 412,915 --scene python-options
INVENTORY=official shoot web-zh-python-available zh 412,915 --scene python-available
# Pictures to look at, which no guide links.
INVENTORY=official shoot web-system en 1280,800 --scene system
INVENTORY=official shoot web-finding en 1280,800 --scene finding
INVENTORY=official SHELLS=windows shoot web-terminals en 1280,800 --scene terminals
rm -rf $demo /tmp/shot-home /tmp/shot-gateway /tmp/shot.txt /tmp/demo-settings.json
```

(The fake vfox, a copy of `vfxtool` that replays the fixtures, is first on the `PATH` and is the one that the
settings name, so that the pages have content and show the same paths at every run, and
`INVENTORY=official` makes it the machine of every official plugin, with the SDKs of other tools;
`setsid` makes the application the leader of a group of processes of its own, which `kill -- -$app`
ends together with the virtual display;
`--lang` pins the interface language; `--window 412,915` shoots the phone portrait
and defaults to the 1280 by 800 desktop window, which `web-wide-overview` makes higher, to show the map
under what needs attention; `--idle 0` skips
the twenty seconds on the open page that the local heap diagnosis waits (the
heap numbers stay local, out of the CI report); `--dark`
takes the picture in the dark theme; `--chrome` takes any Chrome that speaks CDP, and
the tool looks for one in `$CHROME_BIN` and on `PATH` when it is left out.) Look at the
size of the picture before you upload it (`file webapp-en.png`): not every
Chrome keeps a window that small. Chrome for Testing 156 answered
`--window 412,915` with a picture of 500 by 715, and `chrome-headless-shell` of
the same version gives exactly 412 by 915, so pass that one with `--chrome` when
the size is wrong.

The scene `install-vfox` is of a computer without vfox, whose settings name a `vfoxExecutable` that is
not there: it opens the dialog that installs vfox.

**The gateway.** `vfxtool gateway-shots` takes the pictures of its pages: it does what
`vfxtool gateway-check` does (see [the implementation guide](implementation-mygo.md)), with a headless
Chrome in the place of the person, and keeps what the Chrome shows at each step. It writes
`gateway-intro` (a browser that is not paired), `gateway-home` (paired with the gateway, and the gateway
paired with nothing), `gateway-link` (the link of the application pasted), `gateway-trust` (the
fingerprint to compare), `gateway-app` and `gateway-zh-app` (the interface of the application through the
gateway, in English and in Simplified Chinese) and `gateway-paired`, each as high as its page. The pages
of the gateway are in both languages at once, so one picture serves both guides. The pictures show
the address of the application, which the gateway really connects to, so the computer has to have it:
`unshare -rn` runs a command in a network namespace of its own, in which you are root, that has nothing
but a loopback interface, and the address goes to that interface, without touching your network. The
command stops before it starts anything, and says so, when the computer lacks the address.

```sh
go -C mygo build -o /tmp/vfox-plus-gateway ./cmd/vfox-plus-gateway
unshare -rn sh -c 'ip link set lo up && ip addr add 192.168.1.20/32 dev lo &&
  xvfb-run -a -s "-screen 0 1280x800x24" dbus-run-session -- \
  /tmp/vfxtool gateway-shots --binary /tmp/vfox-plus-gateway --output /tmp/gateway-shots /tmp/vfox-plus-e2e'
```

(The build of the application is the one above, run from the root of the repository, which the
command needs for the fixtures of the fake vfox; `--chrome` names the Chrome as it does for `webheap`.)

**Android.** The pictures of the [guide to the phone app](../user/android.md) come from a run of the
`emulator` job of [`phone.yml`](../../../.github/workflows/phone.yml) that is started by hand (*Run
workflow* on its page, or `gh workflow run phone.yml --ref BRANCH`); on pull requests and pushes the job takes
the same pictures of a small machine, which tries the same steps. It drives the app twice, each time installed
anew and against a computer of its own: the end-to-end build of the desktop application against the fake vfox,
which [`shared/scripts/phone-desktop.sh`](../../../shared/scripts/phone-desktop.sh) starts as the pictures of
the desktop are taken, with a home of its own, a copy of `vfxtool` named `vfox` first on the `PATH`,
`VFOX_PLUS_FIXTURES`, `VFOX_PLUS_FAKE_INVENTORY` and the projects of that machine, which `vfxtool
demo-projects` makes and lists in the settings of that home. `VFOX_PLUS_E2E_ADDRESSES=10.0.2.2` is the address
at which the emulator reaches the runner. The first run measures the memory of the app (see [The phone
app](memory.md#the-phone-app)) against `profiles`, a machine that has Node.js, Java and Flutter installed, with
two projects, so that the memory is measured against the same computer whatever the pictures show. The second
one takes the pictures: on a pull request or a push, on the same emulator against `profiles` again; in a run
started by hand, against `official`, the machine of every official plugin and its five projects, which the
pictures of the desktop show, so that the tabs show what a person has, on an emulator of its own. The emulator
of the memory run draws with SwiftShader (`-gpu swiftshader_indirect`), as in the runs of `main` that the
report compares it with. That of the guide's pictures is started with `-gpu lavapipe`, under which OpenGL ES,
which the app uses, is drawn by ANGLE on SwiftShader's Vulkan, and Vulkan by Mesa's lavapipe: with
SwiftShader's own OpenGL ES renderer the process of the emulator ended, or froze, while the map of the 20
plugins was on screen. The pictures of a pull request or a push, whose map is of the small machine, are taken
by [`shared/scripts/phone-pictures.sh`](../../../shared/scripts/phone-pictures.sh) on the emulator of the
memory run. Where an emulator breaks under either of the two runs
([`shared/scripts/phone-broken.sh`](../../../shared/scripts/phone-broken.sh)), it runs once more on a new one: while
the overview with its map was scrolled, the process of the emulator has ended, and System UI has stopped answering
for minutes; on one that was starved of the processor after its boot, Android has restarted, with every app, as
its `system_server` ended; and one whose mobile network never came up, while its WiFi came and went, was left without
a network to reach the computer by. The emulator of the guide's pictures runs
AOSP's system image (`default`), which has none of Google's apps to compete with
that slower drawing after the first boot, with navigation by gestures. The drawing is still slow enough that
such a run can fail where the system says that processes do not answer: start it again. The guide's pictures are
taken also after a memory run that failed. When an emulator fails,
the job prints what the core dumps and the kernel of the runner say of it. Each run runs
`vfxtool measure-apk`, the second one with `--pictures DIR`. With `--loopback-link-file` and `--link-host`, the
tool first pairs with the computer over its loopback server, allows other devices, and then asks it for a new
pairing link for `10.0.2.2` each time it opens one. With `--mobile-network` the device keeps to its mobile network
from the paired session on: the WiFi that the emulator plays drops every few seconds on some emulators, and each
switch between the two networks breaks the connections of the app. The commands that switch the networks are given
again where they fail, as one did while the system started the telephony process of an emulator again; where the
device cannot be switched, or does not reach the computer so, the WiFi stays. It installs the APK, starts the app
cold, and pairs it through the deep link `vfoxplus://pair?link=…`: it taps *Trust and pair*, visits the four tabs,
and keeps a screenshot and a dump of the accessibility tree of each. Once the pairing succeeds, the app writes the
line `vfoxplus: paired host=… fingerprint=…` to its log, and `measure-apk` waits for that line. The first
screen is the artifact `screenshot-android`. The screenshots and dumps of the tabs of the first run, those of
the second one (in `shots-of-the-pictures`), the logs of the desktop application, the log of the app and the
memory after pairing are the artifact `phone-e2e-android`.

The pictures are taken on the way, the dark ones in the dark theme of the system, which the tool gives
back when it ends. Those of the pairing and of the three tabs below come before the tool reads the memory of the
paired session, the others after it. There are eleven:

| Picture | What it shows |
| --- | --- |
| `android-pairing`, `android-dark-pairing` | the pairing page, in the light theme and in the dark one |
| `android-trust` | the question *Trust this computer?*, with the fingerprint, before its button is tapped |
| `android-projects`, `android-toolchain`, `android-settings` | three of the tabs |
| `android-dark-overview` | the overview, in the dark theme, at its top, with what needs attention |
| `android-overview` | the overview, scrolled to what is in use: the map of the projects, their versions and the plugins |
| `android-sdk` | the page of an SDK (`nodejs`), which the key BACK closes |
| `android-add-plugin` | the dialog that adds a plugin, with the source and the upload of a file |
| `android-tasks` | the list of the tasks: the update of the plugin of the page of the SDK, and the installations that the button of a project that misses versions starts |

What makes the pictures alike is the tool's work, because the app and the system draw what they show seconds after they are
asked, and an emulator is slow. After each change of theme it looks at the screen under the status bar until the screen has changed
and has then stayed as it is for four looks in a row, not for a time that a slower emulator would overrun. A page
that is longer than the screen is swiped until what the picture needs is at its place on the screen: the
title of what is in use at the head of the overview, the row of `nodejs` in the toolchain, and the button that
installs, which two reads in a row must find in the same place: a page that a swipe took past its end springs
back. A screen that is as it was before a swipe is read again for ten seconds before another swipe is made: a busy app shows
what was there before for a while, and a second swipe on its word would take the page past what it looks for. A tab is
waited for until its page shows, and tapped again where it does not. A swipe is the press, a move past the slop, a move
to its end, the moves of a finger that rests there and the release, each a motion event of its own
(`input motionevent`): `input swipe` waits for the app to take each event, and on a busy emulator the press alone has taken
longer than the whole swipe, which then had no move, so that the app opened what lay where it ended; and a busy app,
which takes the events of a swipe at once, throws a page whose finger did not rest far past the end. A swipe that takes
it out of the screen, as one that flings the page on a slow emulator does, is made back, and where the way back flings
the page to its end, two swipes that leave the screen as it is turn the search the other way, and so do four swipes one
way that never show it, twice as many the next time: the dumps of a busy app leave elements out, so that two of the end
of a page need not be alike. A dump of the screen without any label, as that of an app too busy to say what it shows, is
read again. It closes the soft keyboard that an emulator without a hardware keyboard shows over the dialog that adds a
plugin: the key of Android that goes back closes the keyboard and keeps the dialog. It takes a picture again, up to
three times, while the app shows the strip that says that the computer did not answer, which a change of theme on a slow
emulator can make it show when the connection stays broken for a few seconds. A check of the health that failed so says
the same in its place on the overview, and stays: the tool checks it again before the picture. A tap that is lost, as
one on a slow emulator of CI was, is made again: the button that installs is tapped again where no installation shows
for 90 seconds, which a busy computer and app have taken more than ten of, on the overview shown anew, as a tap that
missed it can have opened another page, and the plugin is updated once more when the list of the tasks has no update. A
tap that opens a page or a dialog is made again only while two looks at the screen, both ten seconds or more after it,
still show what was tapped: a slow emulator can show the screen of before a tap, and a second tap on its word would land
on what the first one opened. The key BACK that leaves a page above the tabs is pressed again on the same terms, while
the screen still shows such a page, which has the button that goes back and no bar of the tabs: a dialog of the system
that comes over the app takes the key, and the page stays. The tool leaves a page for the overview only where the screen
shows one, too: a dump of an app that draws anew can lack the bar of the tabs, and the key would then close the app from
the page of a tab. And when the system covers the screen with the dialog of a process that does not answer (*System UI
isn't responding*, which a loaded machine makes it show), it taps *Wait* as a person does, wherever it is looking at the
screen, and with that of another app that crashed, as Google's did on a starved emulator (*Google keeps stopping*), it
taps the button that ends that app. Where such dialogs come one after another, a swipe waits for them to go, for six
minutes at most, and a picture that shows one is taken again.

The artifact `phone-pictures` has each of them twice: in `raw/` as it came, 1080 by 2400, with the status bar of
the emulator, and in `framed/`. `vfxtool frame-phone --top 118 NAME.png OUT.png` makes the framed one. It cuts off the
status bar, which is 118 px high on this emulator: it shows the real time, and what the system draws there is not the
same from one run to the next (the demo mode of Android, which would fix it, throws an exception in System UI at every
`enter` and `exit` on the image of CI, and leaves some of what listens to it out of the demo mode, at random: two icons
of the wifi in one run and one in the next). What the guide shows is the app. Then it gives the picture the rounded corners
of a phone display (a radius of 96 px, transparent outside) and a grey border of 5 px (`#7A7A84`) over the edge, as the
cream screens of the light theme have no edge against the white page of GitHub. The pictures are in English, which both
guides use. CI uploads nothing to the image host: download the artifact from the run of the pull request
(`gh run download RUN -n phone-pictures`), upload the pictures of `framed/` as below, and replace the links in the two guides to the app, the READMEs
and the start pages of the user guides.

To take them on an emulator of your own ([An emulator of your own](environment.md#an-emulator-of-your-own):
API 36, 1080 by 2400 at 420 dpi), do what the second run does. Put `vfxtool` and the end-to-end build in a
directory, as `vfxtool` and `vfox-plus-e2e`, and from the root of the repository run
`RUNNER_TEMP=DIRECTORY shared/scripts/phone-desktop.sh official` (on Linux, with `xvfb-run` and
`dbus-run-session`; it stops any end-to-end build that runs, and makes `/tmp/vfox-plus-demo` and the home of the
computer anew). Then run `vfxtool measure-apk` on the APK that CI makes (its artifact
`vfox-plus-android-amd64`), with the options of [The phone app](memory.md#the-phone-app), `--pictures DIR`, and
`--loopback-link-file DIRECTORY/phone-e2e/official/loopback-link.txt --link-host 10.0.2.2`.
The loopback link of the end-to-end build works once, and for five minutes from the start of the application, so
start the application again just before every run, and uninstall the app first (`adb uninstall
dev.vfox.vfoxplus`) when one that another key signed is on the emulator. The controls that
the tool taps are in the accessibility tree (`adb exec-out uiautomator dump /dev/tty`), found by their
labels in English and in Simplified Chinese: when the app changes a label, the tool changes with it
([Notes for maintainers](packaging-android.md#notes-for-maintainers)).

**Uploading.** Upload a new image with

```sh
curl -s -F key=6d207e02198a847aa98d0a2a901485a5 -F action=upload -F format=json \
  -F source=@dist/sandbox/mygo/screenshots/overview.png https://freeimage.host/api/1/upload |
  jq -r '.image.url'
```

which prints its URL (the key is the public one that freeimage.host gives to
everyone on its [API page](https://freeimage.host/api)), and replace the link in
the documentation. If curl stops with error 56, the connection broke: run it again.
Every upload gets a new URL, so cached copies of an old image never show. The
uploader of an anonymous image cannot delete it; upload nothing that must not
stay public.

### Auditing the interface

`vfxtool webheap` can take the census of the page that it shoots: `-audit census.json`
next to a `-screenshot` writes, in JSON, what a person reads and what could not be read:
the words, the sentences of eight words or more and the small lines under a title, the
texts under the contrast of WCAG AA, the rows of a list that have two buttons with words
on them, the lists in which three rows start with the same icon, the sizes off the type
scale, the controls under 24 px, the titles and the texts of controls that an ellipsis cuts
short, the controls and the texts that a row holds beyond its padding, and whether the page is wider than
its window (the expression is `shared/tooling/internal/webheap/audit.js`). The budgets that a screen is
held to are in [the design system](design-system.md#budgets).

To audit the whole interface, shoot every tab (`-tab`) and every scene (`-scene`) as
described above, in the two colour schemes (`-dark`), on a phone (`-window 412,915`) and
in a wide window (`-window 1280,800`), each with its own `-audit` file, and read the files
together: the totals show where the words are, and a screen over a budget shows where to
look. Look at the pictures too, side by side on one sheet: the census has no number for a
layout that is bad in a way that nobody has measured yet.

The desktop application has the census in its tests (`mygo/ui/census_test.go`,
`mygo/ui/kit/census.go`). It draws each screen without a window, in the windows that
[the design system](design-system.md#budgets) names, and reads from the nodes that every
text, icon and control registered where it is, how a text is set (size, weight, colour)
and, for a text of a single line, the width that it wants, and from the picture of the
window what a text stands on. That gives it what the web census has not: an icon that the
table of the icons lacks, and where a text is drawn over another, or beyond its control, which the picture does not say
in numbers. A screen that has a dialog or a menu open is the dialog or the menu. A page that is taller than the windows is drawn in a window as tall as it is (the settings, the options
of a plugin, the lists of the plugins and of the distributions of Java: `censusWindow.heightFor`), so that what is below the fold
counts as well, and the census is over a budget when a page is still taller than its window (`Census.Taller`; a page that has a
list with more rows than any window shows, the versions of Node.js, is counted by the rows that it shows). Six of the windows
have the text scale of the system at 130, 150 and 200 %, and three show the Chinese text (a scene goes to its screen in
English, and the language is changed there). Fourteen windows make 1504 screens. The scenes that end in a dialog or a menu (`modal`) are drawn in three windows more, the
shortest that the application opens in: the scene goes to its screen in a window as tall as it needs, the window is made
shorter (`censusWindow.shrunk`), and a menu that the scene opens (`open`) is opened from a button that it has scrolled to, as a
person does. The lists that scroll (`toEnd`) are drawn at their end as well, and so is the content of a dialog in a window that is
shorter than it, and to the middle of what it scrolled. That is 1633 screens, 196 ends and 123 middles, which take
about five minutes: every frame of every screen is drawn by a software
renderer, and three times slower under the race detector, which the census does not need, so
the unit tests skip it there and CI and the sandbox take it in a step of its own. A new scene
costs fourteen drawings and a new window 108, so weigh them; they are not worth a thread
more, as the renderer uses the cores already. The addresses that a computer has are told to
the web interface by the test (`pair.HostOptions.Addresses`), an IPv4 and an IPv6 one of the
ranges that are kept for documentation, so that the screen of the pairing is the same on every machine.

```sh
cd mygo
go test ./ui -run TestTheScreensAreWithinTheBudgets
```

fails with the budgets that a screen is over, each with the texts, rows or controls that
make it so. `VFOX_PLUS_CENSUS=dir` writes the census of every screen to `dir`, one JSON
file for each and `summary.txt` with a row for each, and the picture of each screen that is over a
budget (`census.<screen>.<window>.png`), to look at what the numbers are about; `VFOX_PLUS_SNAPSHOTS=dir`
writes the picture of every screen too. A new screen is a new entry of `censusScenes`. The scenes named
`official-*` show the [machine with every official plugin](fixtures.md#a-machine-with-every-official-plugin),
with five projects and a long line of installations: a screen that holds with a plugin or two and not with
twenty of them breaks their budgets.

Five more tests take the scenes in other windows, and in other text. `TestTheScreensAreWithinTheBudgetsInTheFontsThatTheSystemChooses` draws
them in the font that the system gives for `sans-serif` and `monospace` (its log says which one that is),
in three windows, about 20 s; `TestTheScreensAreWithinTheBudgetsInTheWidestFontsThatTheSystemHas` draws them in the same
three windows in the three widest of the families that systems and desktops set their interface in (Verdana, DejaVu Sans,
Geneva, Inter and the like, as the text engine measures them), and in Chinese in the widest of them, about a minute and a half;
`TestTheScreensAreWithinTheBudgetsInATextThatIsWider` makes every text wider by letter spacing (`kit.Tracking`), by two fifths at every
size of text, in ten windows, 390 screens in about a minute and a half; and
`TestTheScreensAreWithinTheBudgetsAtEverySizeOfText` takes the sizes of text that the census does not, 115, 130, 150 and 175 %,
in four widths, in English and in Chinese, 1248 screens in about seven minutes. These three run only when asked, with
`VFOX_PLUS_CENSUS_SWEEP=1 go test ./ui -run 'TestTheScreensAreWithinTheBudgets(AtEverySizeOfText|InTheWidestFonts|InATextThatIsWider)'`.
`TestTheScreensAreWithinTheBudgetsMeasureWhatTheyDraw` is quick and always runs: it asks the text engine for the width of the labels of
the navigation bar and draws them in a box of that width, which the census relies on to say that a label is cut.

CI asks for them. The job `census` of `mygo.yml` is four jobs on each machine, and five on Intel — the screens (the census and the fonts of the system, and on Intel the wider text in a job of its own), the widest fonts, and the sweep in two jobs, the windows of 1280 dp and the others — run at once, so that a run of the census takes as long as the longest of them and not as long as their sum. It takes them on Windows Server 2025 and Windows Server 2022 (x64), Windows 11 on ARM (arm64), macOS 26 and macOS 15 (arm64) and macOS 15 on Intel, each in the text engine and the fonts of its own platform (DirectWrite and Core Text, where Linux has Pango): the newest and the oldest Windows and macOS that GitHub has, and the other architecture of each. On Linux the fonts that the desktops set their text in are installed beside the ones of the application; the census of Linux in the fonts of the runner is a step of the job `build`, next to the end-to-end scenarios. The census does not wait for `build`; it runs the tests of the kit on each platform, too; it prints the version of the system that it runs on; a group that runs no screen fails; and it keeps the pictures as an artifact: the pictures of the screens that are over a budget when a run fails, and the pictures of every screen when the workflow is run by hand (`workflow_dispatch`). The sandbox takes the same four groups of the census, each in a job of its own, in the fonts of its container. Ask for them yourself after a change of a layout, to know before the push.
