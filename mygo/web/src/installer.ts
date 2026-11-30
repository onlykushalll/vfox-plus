/*
 * Copyright 2026 Han Li and contributors
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *   http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

// Installing vfox where the environment that the page shows has none, or one that does not work or is too old
// (mygo/ui/install.go; docs/en/dev/ui-spec.md#installing-vfox): the button that the pages offer, what the page says of a
// computer without vfox, and the dialog that says what will be installed where, installs it once the person agrees, shows
// how far it is and lists the commands of the package managers for a terminal. The computer does the work, and says how
// it goes (docs/en/dev/remote-protocol.md#installing-vfox); one with an older vfox+ has no route for it, and the pages
// offer nothing then.

import { html, nothing } from "lit-html";
import { keyed } from "lit-html/directives/keyed.js";
import { repeat } from "lit-html/directives/repeat.js";
import { api, ApiError, messageOf, showError, type Environment, type Installer, type InstallPhase, type InstallPlan, type VfoxStatus } from "./api";
import { commandBox } from "./findings";
import { t, tf } from "./i18n";
import { webAddress } from "./links";
import { closeSheet, openSheet } from "./overlay";
import { update } from "./render";
import { navigate } from "./router";
import { LOCAL } from "./scope";
import { emptyRead, state } from "./state";
import { icon, spinner, stateBlock, wavy } from "./ui";

/** Where vfox says how to install it by hand. */
const GUIDE = "https://vfox.dev/guides/quick-start.html";

// The dialog that is open: whether the computer said nothing yet of what it does since it opened, and whether the
// computer is being asked to install.
interface Dialog {
  opening: boolean;
  posting: boolean;
}

let dialog: Dialog | null = null;
// Whether the page asked the computer whether it installs vfox, which it asks once until it connects to it again.
let asked = false;
// How many requests to install the computer accepted: a read that was asked before the last of them is older than it.
let accepted = 0;

/** Whether vfox is to be installed in an environment: it has none, one that does not work although the computer reached it, or one that is too old. */
export function wantsInstall(vfox: VfoxStatus | undefined, environment: Environment): boolean {
  if (environment.id !== LOCAL && !environment.running) return false;
  switch (vfox?.availability) {
    case "notFound":
    case "outdated":
      return true;
    case "broken":
      // The computer is reached, and another environment was once it said how its shells activate vfox.
      return environment.id === LOCAL || !!vfox.activations?.length;
    default:
      return false;
  }
}

/** Whether the pages offer to install vfox there: where that is wanted, on a computer that installs it. */
export function installOffered(vfox: VfoxStatus | undefined, environment: Environment): boolean {
  return state.installable === true && wantsInstall(vfox, environment);
}

// Asks the computer whether it installs vfox, which an older vfox+ answers with 404: HEAD, which a computer that
// installs it answers with 405, starts nothing. Any other answer, such as that of a computer that cannot be reached,
// keeps what was known, and the page asks again once it connects again.
async function askInstallable(): Promise<void> {
  asked = true;
  let status: number;
  try {
    status = (await fetch("/api/vfox/installer", { method: "HEAD", credentials: "same-origin" })).status;
  } catch {
    return;
  }
  if (status === 404) state.installable = false;
  else if (status === 405 || status < 300) state.installable = true;
  else return;
  // Such as a dialog that opened before the gateway was paired with another computer.
  if (!state.installable && dialog) closeSheet();
  update();
}

/** Asks what the pages need to offer the installer, and reads where installing stands while the dialog shows it, as the page is drawn. */
export function reconcileInstaller(vfox: VfoxStatus | undefined, environment: Environment): void {
  if (!asked && wantsInstall(vfox, environment)) void askInstallable();
  if (dialog && state.installer.stale && !state.installer.loading) void readInstaller();
}

/** Has the dialog read again where installing stands, which an "installer" event of the environment that is shown says went on. */
export function installerChanged(): void {
  state.installer.stale = true;
  if (dialog) update();
}

/** Has the page ask again what the computer does, once it connects to it again: it may be another vfox+ by now. */
export function reconnectInstaller(): void {
  asked = false;
  installerChanged();
}

// Whether what the computer answered a dialog that opens is of another time: a release that could not be looked for
// before, or an install of a vfox that does not work any more.
function ofAnotherTime(installer: Installer): boolean {
  return (installer.phase === "failed" && !installer.plan) || (installer.phase === "done" && installer.vfox.availability !== "ready");
}

// Has the computer look for the latest release again, with the dialog saying that it looks.
function lookAgain(): void {
  const read = state.installer;
  read.value = null;
  read.error = "";
  read.anew = true;
  read.stale = true;
  update();
}

// Has the dialog read where installing stands once more, after the computer could not be asked.
function readAgain(): void {
  state.installer.error = "";
  state.installer.stale = true;
  update();
}

// Reads where installing stands, having the computer look again where that was asked. A read that fails keeps what was
// read before it, and one that a request to install has overtaken is read again.
async function readInstaller(): Promise<void> {
  const environment = state.environment;
  const read = state.installer;
  const open = dialog;
  const path = read.anew ? "/api/vfox/installer?refresh=true" : "/api/vfox/installer";
  const before = accepted;
  read.loading = true;
  read.stale = false;
  read.anew = false;
  let installer: Installer | null = null;
  let error = "";
  try {
    installer = (await api(path)) as Installer;
  } catch (failure) {
    error = messageOf(failure);
    // The computer may be another one by now, which has no route for it: the page asks it again.
    if (failure instanceof ApiError && failure.status === 404) asked = false;
  }
  // Another environment is shown by then, or the dialog opened again.
  if (environment !== state.environment || read !== state.installer) return;
  read.loading = false;
  // Asked before an install that was accepted meanwhile, or before the person had the computer look again.
  if (before !== accepted || read.anew) {
    read.stale = true;
  } else {
    read.error = error;
    if (installer) {
      read.value = installer;
      if (open?.opening) {
        open.opening = false;
        if (ofAnotherTime(installer)) lookAgain();
      }
    }
  }
  update();
}

// Asks the computer to install the release that it planned, which must be of version, and where it refuses does what
// `refused` says, which by default reads what it plans now.
async function install(open: Dialog, version: string, refused: () => void = readAgain): Promise<void> {
  const environment = state.environment;
  const read = state.installer;
  open.posting = true;
  update();
  let installer: Installer | null = null;
  try {
    installer = (await api("/api/vfox/installer", { method: "POST", body: JSON.stringify({ version }) })) as Installer;
    accepted++;
  } catch (error) {
    // 409: the computer plans another release by now, or none, which the dialog reads.
    if (!(error instanceof ApiError && error.status === 409)) showError(messageOf(error));
  }
  open.posting = false;
  // Another environment is shown by then, or the dialog opened again.
  if (environment !== state.environment || read !== state.installer) return;
  if (!installer) {
    refused();
    return;
  }
  read.value = installer;
  read.error = "";
  read.stale = true;
  update();
}

// Installs the release of the plan once more, and looks for the latest one where there is no plan, or the computer
// refuses that of the plan.
function retry(open: Dialog, installer: Installer): void {
  if (installer.plan) void install(open, installer.plan.version, lookAgain);
  else lookAgain();
}

// Brings an element of a page into view, with the focus, once that page is drawn, which takes a moment after the page
// changes.
function reveal(id: string, block: "start" | "center", tries = 100): void {
  const element = document.getElementById(id);
  if (!element?.getClientRects().length) {
    if (tries > 0) window.setTimeout(() => reveal(id, block, tries - 1), 50);
    return;
  }
  if (!element.matches("input")) element.tabIndex = -1;
  element.focus({ preventScroll: true });
  element.scrollIntoView({ block });
}

// The overview, at its terminals, where vfox is activated in the shells of the computer.
function showTerminals(close: () => void): void {
  close();
  navigate({ page: "overview" });
  reveal("h-shells", "start");
}

// The settings, at the path of vfox, where a person says where it is.
function locate(): void {
  navigate({ page: "settings" });
  reveal("setVfox", "center");
}

/** The button that opens the installer, which says that it updates a vfox that is too old. */
export function installButton(vfox: VfoxStatus) {
  const older = vfox.availability === "outdated";
  return html`<button type="button" class="btn primary" data-install @click=${() => openInstaller(older)}>
    ${icon("download", "sm")}<span>${t(older ? "installVfoxUpdate" : "installVfox")}</span>
  </button>`;
}

/**
 * In place of the pages about vfox on the computer: that it has none, or one that does not work, and what to do, `retry`
 * having the computer look again.
 */
export function computerBlock(vfox: VfoxStatus, retry: () => void) {
  const missing = vfox.availability === "notFound";
  return stateBlock({
    error: !missing,
    icon: missing ? "search-off" : "error",
    title: t(missing ? "vfoxMissingTitle" : "vfoxBrokenTitle"),
    body: missing ? t("vfoxMissingBody") : vfox.error || "",
    actions: html`${installButton(vfox)}
      <button type="button" class="btn tonal" data-locate @click=${locate}>${icon("folder", "sm")}<span>${t("vfoxLocate")}</span></button>
      <button type="button" class="btn outline" data-act @click=${retry}>${t("retry")}</button>
      <a class="btn text" data-guide href=${GUIDE} target="_blank" rel="noopener noreferrer">${icon("open-in-new", "sm")}<span>${t("vfoxInstallGuide")}</span></a>`,
  });
}

/** Opens the dialog that installs vfox in the environment that is shown, or that updates it where it is too old. */
export function openInstaller(older: boolean): void {
  // What was read before may be of another time: the dialog shows what the computer says now.
  state.installer = emptyRead();
  const open: Dialog = { opening: true, posting: false };
  openSheet({
    title: () => t(older ? "installVfoxUpdateTitle" : "installVfoxTitle"),
    icon: "download",
    onClose: () => {
      if (dialog === open) dialog = null;
    },
    body: (close) => installerView(open, close),
  });
  dialog = open;
  update();
}

// Where installing stands in the dialog: until the computer says, it looks; where it cannot be asked, there is only why.
type Step = InstallPhase | "unread";

function installerView(open: Dialog, close: () => void) {
  const read = state.installer;
  const installer = read.value;
  const step: Step = installer ? installer.phase : read.error ? "unread" : "planning";
  const waiting = step === "idle" || step === "planning" || step === "planned";
  return html`<div class="installer" data-phase=${step}>
    <div role="status">${keyed(step, html`<div class="installphase">${message(step, installer)}</div>`)}</div>
    ${keyed(step, html`<div class="installphase">${details(step, installer)}</div>`)}
    ${read.error ? html`<p class="t-body bad" role="alert">${read.error}</p>` : nothing}
    <div class="actions">
      <button type="button" class="btn text" id="installClose" data-autofocus @click=${close}>${t(waiting ? "cancel" : "close")}</button>
      ${action(open, step, installer, close)}
    </div>
  </div>`;
}

// The button beside Cancel or Close: Install what was planned, Retry what failed, and on the computer, once vfox is
// installed, Show terminals.
function action(open: Dialog, step: Step, installer: Installer | null, close: () => void) {
  // A button that goes on with installing goes away with its step: Close, which stays, takes the focus from it.
  const goOn = (run: () => void) => (event?: Event) => {
    (event?.currentTarget as HTMLElement | undefined)?.parentElement?.querySelector<HTMLElement>("#installClose")?.focus();
    run();
  };
  if (step === "planned" && installer?.plan) {
    const { version } = installer.plan;
    return html`<button type="button" class="btn primary" id="installConfirm" ?disabled=${open.posting} @click=${goOn(() => void install(open, version))}>${t("installVfoxConfirm")}</button>`;
  }
  if (step === "failed" && installer) {
    return html`<button type="button" class="btn primary" id="installRetry" ?disabled=${open.posting} @click=${goOn(() => retry(open, installer))}>${t("retry")}</button>`;
  }
  if (step === "unread") return html`<button type="button" class="btn primary" id="installRetry" @click=${goOn(readAgain)}>${t("retry")}</button>`;
  if (step === "done" && state.environment === LOCAL) {
    return html`<button type="button" class="btn primary" id="installTerminals" @click=${() => showTerminals(close)}>${t("installVfoxTerminals")}</button>`;
  }
  return nothing;
}

const versionAndPath = (plan: InstallPlan | undefined) => ({ version: plan?.version ?? "", path: plan?.path ?? "" });

// What the dialog says of a step, which a screen reader is told as the step comes: once, and not for each percent.
function message(step: Step, installer: Installer | null) {
  const plan = installer?.plan;
  switch (step) {
    case "planned":
      return plan ? html`<p class="t-body">${tf("installVfoxPlan", versionAndPath(plan))}</p>` : nothing;
    case "downloading": {
      const progress = installer?.progress;
      return html`<p class="t-body">${tf("installVfoxDownloading", versionAndPath(plan))}${progress === undefined
        ? nothing
        : html`<span aria-hidden="true"> ${Math.floor(progress * 100)}%</span>`}</p>`;
    }
    case "writing":
      return html`<p class="t-body">${tf("installVfoxWriting", versionAndPath(plan))}</p>`;
    case "done":
      return html`<p class="t-body">${tf("installVfoxDone", versionAndPath(plan))}</p>`;
    case "failed":
      return html`<p class="t-body bad">${installer?.error || t("failed")}</p>`;
    case "unread":
      return nothing;
    default:
      return html`<div class="installbusy">${spinner(t("installVfoxLooking"), true)}<p class="t-body muted">${t("installVfoxLooking")}</p></div>`;
  }
}

// What goes with it: how far it is, what the person does next, and the other ways to install vfox.
function details(step: Step, installer: Installer | null) {
  const plan = installer?.plan;
  switch (step) {
    case "planned":
      return plan ? html`${plan.replaces ? html`<p class="t-body muted">${t("installVfoxReplaces")}</p>` : nothing}${otherWays(plan)}` : nothing;
    case "downloading":
      return wavy(installer?.progress ?? null, tf("installVfoxDownloading", versionAndPath(plan)));
    case "writing":
      return wavy(null, tf("installVfoxWriting", versionAndPath(plan)));
    case "done":
      return state.environment === LOCAL ? html`<p class="t-body muted">${t("installVfoxActivate")}</p>` : nothing;
    case "failed":
      return plan ? otherWays(plan) : nothing;
    default:
      return nothing;
  }
}

// The commands of the package managers of the environment, for a terminal, and the page of the release.
function otherWays(plan: InstallPlan) {
  const page = webAddress(plan.page);
  return html`${plan.commands.length
      ? html`<h3 class="t-title-s">${t("installVfoxOrTerminal")}</h3>
          ${repeat(plan.commands, (command) => command.manager, (command) => html`<div data-manager=${command.manager}>
            <p class="t-body muted">${command.unsigned ? tf("installVfoxUnsigned", { manager: command.manager }) : command.manager}</p>
            ${commandBox(command.script)}
          </div>`)}`
      : nothing}
    ${page
      ? html`<a class="btn text" id="installRelease" href=${page} target="_blank" rel="noopener noreferrer">${icon("open-in-new", "sm")}<span>${t("installVfoxRelease")}</span></a>`
      : nothing}`;
}
