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
// the strip of a narrow page, the sheet that chooses another one and starts one,
// and what the pages say of a vfox that is read only or cannot run there.

import { api, showError, snack, type Environment, type Environments, type VfoxStatus } from "./api";
import { el, esc, icon } from "./dom";
import { environmentAbout, environmentHealth, environmentIcon, environmentName, environmentState, findEnvironment, type Health } from "./environment-text";
import { t } from "./i18n";
import { LOCAL } from "./scope";
import { state } from "./state";
import { openSheet, spinner, stateBlock } from "./ui";

const STORED = "vfox-plus-env";

// The page shows another environment: the module that renders the pages is told.
let changed: () => void = () => {};
// The list of the sheet, while it is open.
let picker: HTMLElement | null = null;
// The environments that the page asked the computer to start.
const starting = new Set<string>();

/** The environment that the page shows. */
export function chosenEnvironment(): Environment {
  return findEnvironment(state.environments, state.environment);
}

/** The vfox of the chosen environment: that of its inventory, or what the list says of it. */
function chosenVfox(): VfoxStatus | undefined {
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
  renderEnvironments();
}

export function selectEnvironment(id: string): void {
  if (id === state.environment) return;
  state.environment = id;
  try {
    localStorage.setItem(STORED, id);
  } catch {
    /* private mode */
  }
  state.inventory = null;
  state.detail = null;
  state.detailName = null;
  changed();
  renderEnvironments();
}

function healthMark(health: Health): string {
  if (health === "warning" || health === "error") return '<span class="health ' + health + '">' + icon("warning", "sm") + "</span>";
  return health ? '<span class="health ' + health + '"></span>' : "";
}

function tile(e: Environment, health: Health): string {
  return '<span class="envtile">' + icon(environmentIcon(e)) + healthMark(health) + "</span>";
}

function switcherContent(e: Environment, line: string, health: Health): string {
  return (
    tile(e, health) +
    '<span class="envtext"><b class="envname">' +
    esc(environmentName(e)) +
    "</b>" +
    (line ? '<span class="envstate">' + esc(line) + "</span>" : "") +
    "</span>" +
    icon("unfold-more", "sm envmore")
  );
}

/** Draws the switcher, the strip, what the pages say of the environment and the sheet that is open. */
export function renderEnvironments(): void {
  const e = chosenEnvironment();
  const vfox = chosenVfox();
  const shown = environmentsShown();
  const health = environmentHealth(e, vfox, isStarting(e));
  const line = environmentState(e, vfox, isStarting(e));
  // The switcher of the rail says how the environment is in a few words, and the banner more.
  const short: Record<string, string> = { outdated: t("envShortOutdated"), notFound: t("envShortNoVfox"), broken: t("envShortBroken") };
  const shortLine = (e.running || e.id === LOCAL) && vfox && short[vfox.availability] ? short[vfox.availability] : line;
  const switcher = el("envSwitch");
  switcher.hidden = !shown;
  switcher.innerHTML = switcherContent(e, shortLine, health);
  switcher.setAttribute("aria-label", [environmentName(e), shortLine].filter(Boolean).join(", "));
  const strip = el("envStrip");
  strip.hidden = !shown;
  // The pages say the version of a vfox that is ready, and the banner that it is read only: the strip then says what the
  // environment is instead.
  const plain = health === "good" || health === "warning";
  strip.innerHTML = switcherContent(e, plain ? environmentAbout(e) : line, plain ? "" : health);
  switcher.title = strip.title = t("envSwitch");
  renderBanner(e, vfox);
  renderBlock(e, vfox);
  drawPicker();
}

function renderBanner(e: Environment, vfox: VfoxStatus | undefined): void {
  const banner = el("envBanner");
  const outdated = vfox?.availability === "outdated" && (e.running || e.id === LOCAL);
  banner.hidden = !outdated;
  document.body.classList.toggle("env-readonly", outdated);
  if (!outdated || !vfox) return;
  banner.innerHTML =
    icon("warning") +
    '<span class="grow"><b>' +
    esc(t("envReadOnlyTitle").replace("{version}", () => vfox.version)) +
    "</b><br>" +
    esc(t("envReadOnly")) +
    '</span><a class="btn text" target="_blank" rel="noopener noreferrer" href="https://vfox.dev/guides/quick-start.html">' +
    icon("open-in-new", "sm") +
    esc(t("envUpgrade")) +
    "</a>";
}

/** In place of the pages about vfox, why it cannot run in another environment than the computer. */
function renderBlock(e: Environment, vfox: VfoxStatus | undefined): void {
  const block = el("envBlock");
  const availability = vfox?.availability || (e.running ? "" : "stopped");
  const blocked = e.id !== LOCAL && ["stopped", "notFound", "broken", "checking"].includes(availability);
  document.querySelector("main")?.classList.toggle("env-blocked", blocked);
  document.body.classList.toggle("env-blocked", blocked);
  block.hidden = !blocked;
  if (!blocked) {
    block.innerHTML = "";
    return;
  }
  const name = () => environmentName(e);
  let html: string;
  if (availability === "stopped") {
    html = stateBlock(
      "empty",
      environmentIcon(e),
      t("envStoppedTitle").replace("{name}", name),
      esc(t("envStoppedBody")),
      t(isStarting(e) ? "envStarting" : "envStart"),
    );
  } else if (availability === "checking") {
    html = spinner() + '<p class="muted envchecking">' + esc(t("envChecking")) + "</p>";
  } else {
    const missing = availability === "notFound";
    html = stateBlock(
      missing ? "empty" : "err",
      missing ? "search-off" : "error",
      t(missing ? "envNoVfoxTitle" : "envBrokenTitle").replace("{name}", name),
      esc(missing ? t("envNoVfoxBody") : vfox?.error || ""),
      t("retry"),
    );
  }
  block.innerHTML = html;
  const action = block.querySelector("[data-act]") as HTMLButtonElement | null;
  if (action) {
    action.disabled = availability === "stopped" && isStarting(e);
    action.onclick = () => (availability === "stopped" ? startEnvironment(e.id) : discover());
  }
}

/** Has the computer look for the environments again, which checks vfox again where it did not work. */
export async function discover(): Promise<void> {
  try {
    state.environments = (await api("/api/environments/refresh", { method: "POST" })) as Environments;
  } catch (e) {
    showError(e instanceof Error ? e.message : String(e));
  }
  renderEnvironments();
}

export async function startEnvironment(id: string): Promise<void> {
  if (starting.has(id)) return;
  starting.add(id);
  renderEnvironments();
  try {
    state.environments = (await api("/api/environments/" + encodeURIComponent(id) + "/start", { method: "POST" })) as Environments;
    if (id === state.environment) {
      state.inventory = null;
      changed();
    }
  } catch (e) {
    showError(e instanceof Error ? e.message : String(e));
  } finally {
    starting.delete(id);
    renderEnvironments();
  }
}

function choice(e: Environment): string {
  const chosen = e.id === state.environment;
  const busy = isStarting(e);
  const line = environmentState(e, e.vfox, busy);
  const health = environmentHealth(e, e.vfox, busy);
  const about = environmentAbout(e);
  let end = chosen ? icon("check", "chosen") : "";
  if (!e.running && e.id !== LOCAL) {
    end =
      '<button class="btn primary" data-start="' +
      esc(e.id) +
      '"' +
      (busy ? " disabled" : "") +
      ">" +
      icon("play-arrow", "sm") +
      esc(t(busy ? "envStarting" : "envStart")) +
      "</button>";
  }
  return (
    '<div class="item envitem' +
    (chosen ? " chosen" : "") +
    '"><button class="envpick" data-env="' +
    esc(e.id) +
    '" aria-current="' +
    chosen +
    '">' +
    tile(e, health) +
    '<span class="envtext"><b class="envname">' +
    esc(environmentName(e)) +
    "</b>" +
    (about ? '<span class="envabout">' + esc(about) + "</span>" : "") +
    (line ? '<span class="envstate ' + health + '">' + esc(line) + "</span>" : "") +
    "</span></button>" +
    end +
    "</div>"
  );
}

function drawPicker(): void {
  if (!picker || !picker.isConnected || !document.getElementById("sheet")?.classList.contains("open")) {
    picker = null;
    return;
  }
  const list = state.environments;
  picker.innerHTML =
    (list?.discovering ? '<div class="row envdiscovering">' + spinner() + "<span>" + esc(t("envDiscovering")) + "</span></div>" : "") +
    '<div class="list grouped envlist">' +
    (list?.environments || []).map(choice).join("") +
    "</div>";
  picker.querySelectorAll("[data-env]").forEach(
    (b) =>
      ((b as HTMLButtonElement).onclick = () => {
        document.getElementById("sheet")?.classList.remove("open");
        picker = null;
        selectEnvironment((b as HTMLButtonElement).dataset.env || LOCAL);
      }),
  );
  picker.querySelectorAll("[data-start]").forEach(
    (b) => ((b as HTMLButtonElement).onclick = () => startEnvironment((b as HTMLButtonElement).dataset.start || "")),
  );
}

/** The sheet that chooses the environment, which looks for them again. */
export function openEnvironmentPicker(): void {
  openSheet(t("envTitle"), "unfold-more", (box, close) => {
    box.innerHTML =
      '<div id="envChoices"></div><div class="actions"><button class="btn text" id="envRefresh">' +
      icon("refresh", "sm") +
      esc(t("refresh")) +
      '</button><button class="btn text" id="envClose">' +
      esc(t("close")) +
      "</button></div>";
    picker = el("envChoices");
    el("envRefresh").onclick = () => discover();
    el("envClose").onclick = () => {
      picker = null;
      close();
    };
    drawPicker();
    discover();
  });
}

export function initEnvironments(onChange: () => void): void {
  changed = onChange;
  el("envSwitch").onclick = () => openEnvironmentPicker();
  el("envStrip").onclick = () => openEnvironmentPicker();
}
