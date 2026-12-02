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

// The environments that vfox runs in on the computer: the switcher of the rail and
// the strip of a narrow page, the sheet that chooses another one and starts one, or
// connects to an SSH host, and what the pages say of a vfox that is read only or
// cannot run there.

import { html, nothing, render } from "lit-html";
import { repeat } from "lit-html/directives/repeat.js";
import { api, dismissConfirm, messageOf, showError, snack, type Environment, type Environments, type SshFailure, type VfoxStatus } from "./api";
import { el } from "./dom";
import {
  environmentAbout,
  environmentHealth,
  environmentIcon,
  environmentName,
  environmentState,
  findEnvironment,
  sshCommandHelps,
  sshFailureText,
  sshShortFailure,
  type Health,
} from "./environment-text";
import { commandBox } from "./findings";
import { t, tf } from "./i18n";
import { computerBlock, installButton, installOffered } from "./installer";
import { closeMenu, closeSheet, openSheet } from "./overlay";
import { update } from "./render";
import { LOCAL } from "./scope";
import { forgetEnvironmentData, state } from "./state";
import { icon, spinner, stateBlock } from "./ui";

const STORED = "vfox-plus-env";

// The page shows another environment: the module that shows the pages is told.
let changed: () => void = () => {};
// The environments that the page asked the computer to start.
const starting = new Set<string>();

/** The environment that the page shows. */
export function chosenEnvironment(): Environment {
  return findEnvironment(state.environments, state.environment);
}

/** The vfox of the chosen environment: that of its inventory, or what the list says of it. */
export function chosenVfox(): VfoxStatus | undefined {
  return state.inventory?.vfox || chosenEnvironment().vfox;
}

function isStarting(e: Environment): boolean {
  return !!e.starting || starting.has(e.id);
}

/** Whether the choice of the environment has a place: for a computer with others, and while another one is shown. */
export function environmentsShown(): boolean {
  return (state.environments?.environments.length || 0) > 1 || state.environment !== LOCAL;
}

export function restoreEnvironment(): void {
  try {
    state.environment = localStorage.getItem(STORED) || LOCAL;
  } catch {
    state.environment = LOCAL;
  }
}

export async function loadEnvironments(): Promise<void> {
  let list: Environments;
  try {
    list = (await api("/api/environments")) as Environments;
  } catch {
    return;
  }
  state.environments = list;
  // An environment that the computer found no longer, once it has looked, leaves the computer.
  if (state.environment !== LOCAL && !list.discovering && !list.environments.some((e) => e.id === state.environment)) {
    snack(t("envGone"));
    selectEnvironment(LOCAL);
    return;
  }
  update();
}

export function selectEnvironment(id: string): void {
  if (id === state.environment) return;
  // What is over the pages is about the environment that they showed: it would change the next one.
  closeMenu();
  closeSheet();
  dismissConfirm();
  state.environment = id;
  try {
    localStorage.setItem(STORED, id);
  } catch {
    /* private mode */
  }
  forgetEnvironmentData();
  changed();
}

function healthMark(health: Health) {
  if (health === "warning" || health === "error") return html`<span class=${"health " + health}>${icon("warning", "sm")}</span>`;
  return health ? html`<span class=${"health " + health}></span>` : nothing;
}

function tile(e: Environment, health: Health) {
  return html`<span class="envtile">${icon(environmentIcon(e))}${healthMark(health)}</span>`;
}

function switcherContent(e: Environment, line: string, health: Health) {
  return html`${tile(e, health)}
    <span class="envtext"><b class="envname">${environmentName(e)}</b>${line ? html`<span class="envstate">${line}</span>` : nothing}</span>
    ${icon("unfold-more", "sm envmore")}`;
}

function bannerContent(e: Environment, vfox: VfoxStatus) {
  return html`${icon("warning")}
    <span class="grow"><b>${tf("envReadOnlyTitle", { version: vfox.version })}</b><br>${t("envReadOnly")}</span>
    ${installOffered(vfox, e) ? installButton(vfox) : nothing}
    <a class="btn text" target="_blank" rel="noopener noreferrer" href="https://vfox.dev/guides/quick-start.html">${icon("open-in-new", "sm")}${t("envUpgrade")}</a>`;
}

// The button that connects to an SSH host.
function connectButton(e: Environment) {
  const busy = isStarting(e);
  return html`<button type="button" class="btn primary" data-act data-start=${e.id} ?disabled=${busy} @click=${() => void startEnvironment(e.id)}>
    ${icon("cable", "sm")}${t(busy ? "envConnecting" : "envConnect")}</button>`;
}

// The command that connects to a host in a terminal of the computer, where it helps, and what ssh said.
function sshDetails(failure: SshFailure) {
  return html`${sshCommandHelps(failure.reason) && failure.command ? commandBox(failure.command) : nothing}
  ${failure.message ? html`<details class="sshsaid"><summary>${t("sshDetails")}</summary><pre>${failure.message}</pre></details>` : nothing}`;
}

// What the pages say of an SSH host that is not connected or cannot be reached; null for one whose vfox fails, which is
// said as of the others.
function sshBlock(e: Environment, availability: string) {
  const name = environmentName(e);
  const stopped = availability === "stopped" && !e.running;
  // While it connects, the computer may ask there for a password or a code.
  if (stopped && isStarting(e)) {
    return stateBlock({ icon: "dns", title: tf("envNotConnectedTitle", { name }), body: t("sshConnectingBody"), actions: connectButton(e) });
  }
  if (stopped && !e.failure) {
    return stateBlock({ icon: "dns", title: tf("envNotConnectedTitle", { name }), body: t("envNotConnectedBody"), actions: connectButton(e) });
  }
  if (!e.failure || (!stopped && availability !== "broken")) return null;
  const retry = html`<button type="button" class="btn primary" data-act @click=${() => void discover()}>${t("retry")}</button>`;
  return stateBlock({
    error: true,
    icon: "error",
    title: tf("sshFailureTitle", { name }),
    body: sshFailureText(e.failure.reason),
    extra: sshDetails(e.failure),
    actions: e.running ? retry : connectButton(e),
  });
}

// In place of the pages about vfox, why it cannot run in another environment than the computer.
function blockContent(e: Environment, vfox: VfoxStatus | undefined, availability: string) {
  const ssh = e.kind === "ssh" ? sshBlock(e, availability) : null;
  if (ssh) return ssh;
  const name = environmentName(e);
  const action = (label: string, run: () => void, disabled = false) =>
    html`<button type="button" class="btn primary" data-act ?disabled=${disabled} @click=${run}>${label}</button>`;
  if (availability === "stopped") {
    const busy = isStarting(e);
    return stateBlock({
      icon: environmentIcon(e),
      title: tf("envStoppedTitle", { name }),
      body: t("envStoppedBody"),
      actions: action(t(busy ? "envStarting" : "envStart"), () => void startEnvironment(e.id), busy),
    });
  }
  if (availability === "checking") return html`${spinner()}<p class="muted centered">${t("envChecking")}</p>`;
  const missing = availability === "notFound";
  const retry = () => void discover();
  return stateBlock({
    error: !missing,
    icon: missing ? "search-off" : "error",
    title: tf(missing ? "envNoVfoxTitle" : "envBrokenTitle", { name }),
    body: missing ? t("envNoVfoxBody") : vfox?.error || "",
    // Where vfox can be installed there, that comes first.
    actions: installOffered(vfox, e)
      ? html`${installButton(vfox!)}<button type="button" class="btn tonal" data-act @click=${retry}>${t("retry")}</button>`
      : action(t("retry"), retry),
  });
}

/** Draws the switcher, the strip and what the pages say of the environment. */
export function renderEnvironments(): void {
  const e = chosenEnvironment();
  const vfox = chosenVfox();
  const shown = environmentsShown();
  const health = environmentHealth(e, vfox, isStarting(e));
  const line = environmentState(e, vfox, isStarting(e));
  // The switcher of the rail says how the environment is in a few words, and the banner more.
  const short: Record<string, string> = { outdated: t("envShortOutdated"), notFound: t("envShortNoVfox"), broken: t("envShortBroken") };
  const shortLine = (e.running || e.id === LOCAL) && !e.failure && vfox && short[vfox.availability] ? short[vfox.availability] : line;
  const switcher = el("envSwitch");
  switcher.hidden = !shown;
  switcher.setAttribute("aria-label", [environmentName(e), shortLine].filter(Boolean).join(", "));
  render(switcherContent(e, shortLine, health), switcher);
  const strip = el("envStrip");
  strip.hidden = !shown;
  // The pages say the version of a vfox that is ready, and the banner that it is read only: the strip then says what the
  // environment is instead.
  const plain = health === "good" || health === "warning";
  render(switcherContent(e, plain ? environmentAbout(e) : line, plain ? "" : health), strip);
  switcher.title = strip.title = t("envSwitch");

  const banner = el("envBanner");
  const outdated = vfox?.availability === "outdated" && (e.running || e.id === LOCAL);
  banner.hidden = !outdated;
  document.body.classList.toggle("env-readonly", outdated);
  render(outdated ? bannerContent(e, vfox!) : nothing, banner);

  const block = el("envBlock");
  const availability = vfox?.availability || (e.running ? "" : "stopped");
  const blocked = e.id !== LOCAL && ["stopped", "notFound", "broken", "checking"].includes(availability);
  // The computer says that it lacks vfox, or has one that does not work, in place of its pages, where it installs it.
  const computer = e.id === LOCAL && availability !== "outdated" && installOffered(vfox, e);
  document.body.classList.toggle("env-blocked", blocked || computer);
  block.hidden = !blocked && !computer;
  render(blocked ? blockContent(e, vfox, availability) : computer ? computerBlock(vfox!, () => void discover()) : nothing, block);
}

/** Has the computer look for the environments again, which checks vfox again where it did not work. */
export async function discover(): Promise<void> {
  try {
    state.environments = (await api("/api/environments/refresh", { method: "POST" })) as Environments;
  } catch (error) {
    showError(messageOf(error));
  }
  update();
}

export async function startEnvironment(id: string): Promise<void> {
  if (starting.has(id)) return;
  starting.add(id);
  update();
  try {
    state.environments = (await api("/api/environments/" + encodeURIComponent(id) + "/start", { method: "POST" })) as Environments;
    if (id === state.environment) {
      forgetEnvironmentData();
      changed();
    }
  } catch (error) {
    if (findEnvironment(state.environments, id).kind === "ssh") await announceConnectFailure(id, messageOf(error));
    else showError(messageOf(error));
  } finally {
    starting.delete(id);
    update();
  }
}

// Reads why connecting to an SSH host failed, and says so where no page does: the page of the host explains it.
async function announceConnectFailure(id: string, message: string): Promise<void> {
  starting.delete(id);
  await loadEnvironments();
  const e = findEnvironment(state.environments, id);
  const page = document.body.dataset.page;
  if (id === state.environment && page !== "settings" && page !== "tasks" && e.failure) return;
  if (e.failure) snack(tf("envConnectFailed", { name: environmentName(e), reason: sshShortFailure(e.failure.reason) }));
  else showError(message);
}

function choice(e: Environment, close: () => void) {
  const chosen = e.id === state.environment;
  const busy = isStarting(e);
  const line = environmentState(e, e.vfox, busy);
  const health = environmentHealth(e, e.vfox, busy);
  const about = environmentAbout(e);
  const stopped = !e.running && e.id !== LOCAL;
  const ssh = e.kind === "ssh";
  return html`<div class=${chosen ? "item envitem chosen" : "item envitem"}>
    <button type="button" class="envpick" data-env=${e.id} aria-current=${chosen}
      @click=${() => {
        close();
        selectEnvironment(e.id);
      }}>
      ${tile(e, health)}
      <span class="envtext">
        <b class="envname">${environmentName(e)}</b>
        ${about ? html`<span class="envabout">${about}</span>` : nothing}
        ${line ? html`<span class=${"envstate " + health}>${line}</span>` : nothing}
      </span>
    </button>
    ${stopped
      ? ssh
        ? connectButton(e)
        : html`<button type="button" class="btn primary" data-start=${e.id} ?disabled=${busy} @click=${() => void startEnvironment(e.id)}>
            ${icon("play-arrow", "sm")}${t(busy ? "envStarting" : "envStart")}</button>`
      : chosen
        ? icon("check", "chosen")
        : nothing}
  </div>`;
}

/** The sheet that chooses the environment, which looks for them again. */
export function openEnvironmentPicker(): void {
  openSheet({
    title: () => t("envTitle"),
    icon: "unfold-more",
    body: (close) => {
      const list = state.environments;
      return html`${list?.discovering ? html`<div class="row envdiscovering">${spinner(t("envDiscovering"), true)}<span>${t("envDiscovering")}</span></div>` : nothing}
        <div class="list grouped envlist" id="envChoices">${repeat(list?.environments ?? [], (e) => e.id, (e) => choice(e, close))}</div>
        <div class="actions">
          <button type="button" class="btn text" id="envRefresh" @click=${() => void discover()}>${icon("refresh", "sm")}${t("refresh")}</button>
          <button type="button" class="btn text" id="envClose" data-autofocus @click=${close}>${t("close")}</button>
        </div>`;
    },
  });
  void discover();
}

export function initEnvironments(onChange: () => void): void {
  changed = onChange;
  el("envSwitch").onclick = () => openEnvironmentPicker();
  el("envStrip").onclick = () => openEnvironmentPicker();
}
