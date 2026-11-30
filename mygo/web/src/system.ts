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

// The SDKs of the computer that vfox does not manage yet (mygo/ui/system.go): the installs that other tools made, by
// SDK, which can be filtered by what installed them and linked one at a time or several at once, with the plugin added
// first where it is not; the plugins that could be added; what cannot be looked for or linked; and the toolbar of what
// is selected, at the bottom of the page. A computer with an older vfox+ says only what its plugins find, which is listed
// as it was.

import { html, nothing, render } from "lit-html";
import { repeat } from "lit-html/directives/repeat.js";
import {
  api,
  ApiError,
  confirmDlg,
  messageOf,
  showError,
  snack,
  type OutsideInstall,
  type OutsideSDK,
  type PluginDetection,
  type RunRequest,
  type Skipped,
  type Suggestion,
  type SystemSDKs,
} from "./api";
import { loadSystem, loadTasks, lookAgain, outdate } from "./data";
import { t, tf, tn } from "./i18n";
import {
  bySource,
  groupOffer,
  installKey,
  installLine,
  installOffer,
  linkable,
  linkName,
  linkRequests,
  otherName,
  shownSources,
  sourceCounts,
  sourceLabel,
  type SourceCount,
} from "./outside-model";
import { update } from "./render";
import { goUp, navigate } from "./router";
import { ensureDetail } from "./sdk-data";
import { openLinkManual } from "./sdk-dialogs";
import { state } from "./state";
import { addingPlugin, runTask } from "./tasks";
import { avatar, chip, groupHeader, icon, pageHeader, spinner, stateBlock, tag } from "./ui";
import { versionTask } from "./version-model";

/** An SDK that a plugin found and vfox can link. */
export interface Found {
  plugin: string;
  version: string;
  path: string;
  note?: string;
}

/** What the plugins find and vfox can link. */
export function foundOf(system: SystemSDKs | null): Found[] {
  return (system?.plugins ?? []).flatMap((p) => (p.found ?? []).map((found) => ({ plugin: p.plugin, ...found })));
}

const keyOf = (found: Found) => [found.plugin, found.version, found.path].join("\u0000");

// The SDKs that the plugins find that are selected, by their keys.
const selected = new Set<string>();

// The installs of other tools that are selected, and those whose link, and the plugins whose adding, the page asks for
// and no task shows yet: all by their keys (installKey), that of a plugin without a folder.
const picked = new Set<string>();
const sending = new Set<string>();

// The source whose installs the page shows, "" for all, and whether every source has its chip, in the environment
// where the person chose them.
let filter = { environment: "", source: "", all: false };

/** The plugin of an install, and whether it is added, which says how the install is linked. */
type Owner = Pick<OutsideSDK, "plugin" | "added">;

/** An install of other tools, with its plugin. */
interface Offer {
  sdk: Owner;
  install: OutsideInstall;
}

/** Whether vfox answers, so that its plugins look: the application looks for nothing otherwise. */
export function pluginsLook(): boolean {
  return state.inventory?.vfox.availability === "ready";
}

/** Reads what the page shows and has not read yet. */
export function reconcileSystem(): void {
  if (pluginsLook() && state.system.stale && !state.system.loading) void loadSystem();
}

const post = (request: RunRequest) => api("/api/tasks", { method: "POST", body: JSON.stringify(request) });

const pluginKey = (plugin: string) => installKey(state.environment, plugin, "");

/** Whether the computer adds a plugin: the page asks it to, or a task that adds it waits or runs. */
const adding = (plugin: string) => sending.has(pluginKey(plugin)) || addingPlugin(plugin);

/** Whether an install is on its way to be linked, after its plugin is added where it is not, which offers nothing meanwhile. */
function busy(sdk: Owner, install: OutsideInstall): boolean {
  if (sending.has(installKey(state.environment, sdk.plugin, install.path))) return true;
  if (!sdk.added && adding(sdk.plugin)) return true;
  // The link that runs, which may follow the adding before the computer says that the plugin is added.
  return !!install.name && !!versionTask(state.tasks, state.environment, sdk.plugin, install.name);
}

/**
 * Links an install of an added plugin as the version that the computer proposes, and asks for another name where it
 * refuses that one; `linked` is called once it took the link.
 */
export async function linkInstall(plugin: string, install: OutsideInstall, linked: () => void = () => {}): Promise<void> {
  const key = installKey(state.environment, plugin, install.path);
  if (sending.has(key)) return;
  sending.add(key);
  update();
  try {
    await post({ operation: "link", sdk: plugin, version: linkName(install), path: install.path });
    picked.delete(key);
    linked();
    snack(tn("systemLinkedOne", "systemLinked", 1));
    await loadTasks();
  } catch (error) {
    if (error instanceof ApiError && error.status === 400) {
      openLinkManual(plugin, { version: otherName(install), path: install.path, problem: error.message, stay: true });
    } else {
      showError(messageOf(error));
    }
  } finally {
    sending.delete(key);
    update();
  }
}

// Asks the computer to add a plugin and, once vfox has, to link the installs, which are then no longer selected.
async function postAddAndLink(plugin: string, installs: OutsideInstall[]): Promise<void> {
  const environment = state.environment;
  const links = linkRequests(installs);
  await post({ operation: "addAndLink", source: plugin, links });
  for (const link of links) picked.delete(installKey(environment, plugin, link.path));
}

/** Adds a plugin, which then links the installs, and says so. */
export async function addAndLink(plugin: string, installs: OutsideInstall[]): Promise<void> {
  if (adding(plugin)) return;
  const key = pluginKey(plugin);
  sending.add(key);
  update();
  try {
    await postAddAndLink(plugin, installs);
    snack(tf("systemAdding", { name: plugin }));
    await loadTasks();
  } catch (error) {
    showError(messageOf(error));
  } finally {
    sending.delete(key);
    update();
  }
}

// Adds a plugin on its own, whose detection the computer then asks.
async function addPlugin(plugin: string): Promise<void> {
  if (adding(plugin)) return;
  const key = pluginKey(plugin);
  sending.add(key);
  update();
  await runTask({ operation: "add", source: plugin });
  sending.delete(key);
  update();
}

/** Opens the versions of a plugin that vfox can download, searching for one. */
export function installWithVfox(plugin: string, version = ""): void {
  const detail = ensureDetail(plugin);
  detail.query = version;
  detail.facets = {};
  navigate({ page: "toolchain", sdk: plugin, download: true });
}

/**
 * Asks whether installs of other tools are to be linked, then links those of the added plugins one at a time, and adds
 * each other plugin, which links its installs.
 */
export async function linkSeveral(offers: Offer[]): Promise<void> {
  const environment = state.environment;
  const links = offers.filter(({ sdk }) => sdk.added);
  const additions = new Map<string, OutsideInstall[]>();
  for (const { sdk, install } of offers) {
    if (!sdk.added) additions.set(sdk.plugin, [...(additions.get(sdk.plugin) ?? []), install]);
  }
  const lines = offers.map(({ sdk, install }) => sdk.plugin + "@" + linkName(install) + " ← " + install.path);
  const adds = additions.size ? tf("systemAddsPlugins", { names: [...additions.keys()].join(t("listSeparator")) }) : "";
  const body = [t("systemLinkBody"), adds, lines.join("\n")].filter(Boolean).join("\n\n");
  if (!(await confirmDlg(tn("systemLinkTitleOne", "systemLinkTitle", offers.length), body, t("linkConfirm"), false))) return;
  // A request goes to the environment that is shown, so none is made once another one is.
  const here = () => environment === state.environment;
  if (!here()) return;
  const keys = [
    ...links.map(({ sdk, install }) => installKey(environment, sdk.plugin, install.path)),
    ...[...additions.keys()].map((plugin) => installKey(environment, plugin, "")),
  ];
  for (const key of keys) sending.add(key);
  update();
  const said: string[] = [];
  const failures: string[] = [];
  let queued = 0;
  for (const { sdk, install } of links) {
    if (!here()) break;
    try {
      await post({ operation: "link", sdk: sdk.plugin, version: linkName(install), path: install.path });
      queued++;
      picked.delete(installKey(environment, sdk.plugin, install.path));
    } catch (error) {
      failures.push(sdk.plugin + "@" + linkName(install) + ": " + messageOf(error));
    }
  }
  if (links.length) said.push(tn("systemLinkedOne", "systemLinked", queued));
  for (const [plugin, installs] of additions) {
    if (!here()) break;
    try {
      await postAddAndLink(plugin, installs);
      said.push(tf("systemAdding", { name: plugin }));
    } catch (error) {
      failures.push(plugin + ": " + messageOf(error));
    }
  }
  snack([...said, ...failures].join(" · "), undefined, undefined, failures.length > 0);
  await loadTasks();
  for (const key of keys) sending.delete(key);
  update();
}

const addPluginButton = (plugin: string, look = "tonal") =>
  html`<button type="button" class=${"btn " + look} data-add=${plugin} @click=${() => void addPlugin(plugin)}>${icon("add", "sm")}<span>${t("systemAddPlugin")}</span></button>`;

const waiting = (label: string) => html`<span class="busy">${spinner(label, true)}</span>`;

/**
 * What can be done with an install of another tool: link it, after adding its plugin where it is not added, or, for one
 * whose folder holds other programs too, install the version with vfox instead where the plugin is added; the group of
 * one that is not offers to add it. An install on its way shows that it is.
 */
export function installAction(sdk: Owner, install: OutsideInstall, linked?: () => void) {
  const offer = installOffer(sdk.added, install);
  if (offer === "none") return nothing;
  if (busy(sdk, install)) return waiting(sdk.plugin + " " + (install.version || install.path));
  const name = sdk.plugin + "@" + (install.name || install.path);
  switch (offer) {
    case "link":
      return html`<button type="button" class="btn tonal" data-link=${name} @click=${() => void linkInstall(sdk.plugin, install, linked)}>
        ${icon("link", "sm")}<span>${t("link")}</span></button>`;
    case "addAndLink":
      return html`<button type="button" class="btn tonal" data-add-link=${name} @click=${() => void addAndLink(sdk.plugin, [install])}>
        ${icon("add", "sm")}<span>${t("systemAddAndLink")}</span></button>`;
    case "installWithVfox":
      return html`<button type="button" class="btn tonal" data-install-vfox=${name} @click=${() => installWithVfox(sdk.plugin, install.version)}>
        ${icon("download", "sm")}<span>${t("systemInstallWithVfox")}</span></button>`;
  }
}

function toggleIn(set: Set<string>, key: string): void {
  if (!set.delete(key)) set.add(key);
  update();
}

const selectMark = () => html`<span class="selectmark">${icon("check-circle")}</span>`;

// An install of another tool, which a press selects where vfox may link it.
function installRow(sdk: OutsideSDK, install: OutsideInstall) {
  const title = install.version || t("systemUnknownVersion");
  const key = installKey(state.environment, sdk.plugin, install.path);
  const selectable = linkable(install) && !busy(sdk, install);
  const chosen = selectable && picked.has(key);
  const line = installLine(install);
  return html`<div class=${"item linkrow found" + (chosen ? " selected" : "")} data-found=${sdk.plugin + "@" + (install.name || install.path)}>
    ${selectable
      ? html`<button type="button" class="rowopen" aria-pressed=${chosen} aria-label=${tf("systemSelect", { name: sdk.plugin + " " + title }) + ", " + line}
          @click=${() => toggleIn(picked, key)}></button>`
      : nothing}
    ${chosen ? selectMark() : avatar(sdk.plugin)}
    <span class="grow"><b>${title}</b><span class="muted t-label path">${line}</span></span>
    ${installAction(sdk, install)}
  </div>`;
}

// What the header of the installs of an SDK that are shown offers; while its plugin is added, it shows that it is.
function groupAction(sdk: OutsideSDK) {
  if (!sdk.added && adding(sdk.plugin)) return waiting(sdk.plugin);
  const free = sdk.installs.filter((install) => linkable(install) && !busy(sdk, install));
  switch (groupOffer(sdk.added, sdk.installs, free)) {
    case "addPlugin":
      return addPluginButton(sdk.plugin, "text");
    case "linkAll":
      return html`<button type="button" class="btn text" data-link-all=${sdk.plugin} @click=${() => void linkSeveral(free.map((install) => ({ sdk, install })))}>
        ${icon("link", "sm")}<span>${t("systemLinkAll")}</span></button>`;
    case "addAndLinkAll":
      return html`<button type="button" class="btn text" data-add-link-all=${sdk.plugin} @click=${() => void addAndLink(sdk.plugin, free)}>
        ${icon("add", "sm")}<span>${t("systemAddAndLinkAll")}</span></button>`;
    case "none":
      return nothing;
  }
}

// The installs of one SDK, under the name of its plugin.
function sdkGroup(sdk: OutsideSDK) {
  return html`<section class="sdkgroup" data-sdk-group=${sdk.plugin}>
    <div class="grouphead">
      <div class="groupname"><h3>${sdk.plugin}</h3>${sdk.added ? nothing : tag(t("systemNotAdded"))}</div>
      ${groupAction(sdk)}
    </div>
    <div class="list grouped">${repeat(sdk.installs, (install) => install.path, (install) => installRow(sdk, install))}</div>
  </section>`;
}

// The button of the list of what can be linked that selects all of it that is shown, or clears it where all of it is
// selected already; none where nothing shown can be linked.
function selectAll(set: Set<string>, keys: string[]) {
  if (!keys.length) return nothing;
  const all = keys.every((key) => set.has(key));
  const toggle = () => {
    for (const key of keys) {
      if (all) set.delete(key);
      else set.add(key);
    }
    update();
  };
  return html`<button type="button" class="btn text" id="systemSelectAll" @click=${toggle}>
    ${t(all ? "systemSelectNone" : "systemSelectAll")}</button>`;
}

// The installs of other tools, by SDK, with the button that selects all of those that vfox may link, and what shared
// folders are, where one is shown.
function readyList(sdks: OutsideSDK[]) {
  const keys = sdks.flatMap((sdk) =>
    sdk.installs.filter((install) => linkable(install) && !busy(sdk, install)).map((install) => installKey(state.environment, sdk.plugin, install.path)),
  );
  const shared = sdks.some((sdk) => sdk.installs.some((install) => !linkable(install)));
  return html`<section class="group">
    ${groupHeader(t("systemFound"), selectAll(picked, keys), "h-found")}
    ${shared ? html`<p class="t-body muted note" id="systemSharedNote">${t("systemSharedNote")}</p>` : nothing}
    <div id="foundList">${repeat(sdks, (sdk) => sdk.plugin, sdkGroup)}</div>
  </section>`;
}

// The chips that filter the installs by what installed them, with how many of each, where there are several sources;
// many of them are folded behind a button, which shows them all and folds them again.
function sourceChips(counts: SourceCount[], chosen: string, all: boolean) {
  if (counts.length < 2) return nothing;
  const set = (change: { source?: string; all?: boolean }) => {
    filter = { environment: state.environment, source: chosen, all, ...change };
    update();
  };
  const { shown, more, foldable } = shownSources(counts, chosen, all);
  return html`<div class="row chips" id="sourceChips">
    ${chip({ label: t("systemAllSources"), pressed: !chosen, value: "", onClick: () => set({ source: "" }) })}
    ${repeat(
      shown,
      (c) => c.source.id,
      (c) =>
        chip({
          label: sourceLabel(c.source),
          count: c.count,
          value: c.source.id,
          pressed: chosen === c.source.id,
          onClick: () => set({ source: chosen === c.source.id ? "" : c.source.id }),
        }),
    )}
    ${foldable
      ? html`<button type="button" class="btn text" id="sourceMore" aria-expanded=${all} @click=${() => set({ all: !all })}>
          ${all ? t("systemFewerSources") : tf("systemMoreSources", { count: more })}</button>`
      : nothing}
  </div>`;
}

/** Links a found SDK as the version that its plugin names, and asks for another name where that one cannot be linked. */
async function link(found: Found): Promise<void> {
  try {
    await post({ operation: "link", sdk: found.plugin, version: found.version, path: found.path });
  } catch (error) {
    if (error instanceof ApiError && error.status === 400) {
      openLinkManual(found.plugin, { version: found.version + "-system", path: found.path, problem: error.message, stay: true });
    } else {
      showError(messageOf(error));
    }
    return;
  }
  selected.delete(keyOf(found));
  snack(tn("systemLinkedOne", "systemLinked", 1));
  await loadTasks();
}

/** Asks whether the SDKs selected are to be linked, and links them one at a time. */
async function linkSelected(list: Found[]): Promise<void> {
  const lines = list.map((f) => f.plugin + "@" + f.version + " ← " + f.path);
  const title = tn("systemLinkTitleOne", "systemLinkTitle", list.length);
  if (!(await confirmDlg(title, t("systemLinkBody") + "\n\n" + lines.join("\n"), t("linkConfirm"), false))) return;
  let queued = 0;
  const failures: string[] = [];
  for (const found of list) {
    try {
      await post({ operation: "link", sdk: found.plugin, version: found.version, path: found.path });
      queued++;
      selected.delete(keyOf(found));
    } catch (error) {
      failures.push(found.plugin + "@" + found.version + ": " + messageOf(error));
    }
  }
  const said = [tn("systemLinkedOne", "systemLinked", queued), ...failures].join(" · ");
  snack(said, undefined, undefined, failures.length > 0);
  await loadTasks();
}

function foundRow(found: Found) {
  const title = found.plugin + " " + found.version;
  const chosen = selected.has(keyOf(found));
  const line = [found.path, found.note].filter(Boolean).join(" · ");
  return html`<div class=${"item linkrow found" + (chosen ? " selected" : "")} data-found=${found.plugin + "@" + found.version}>
    <button type="button" class="rowopen" aria-pressed=${chosen} aria-label=${tf("systemSelect", { name: title }) + ", " + line} @click=${() => toggleIn(selected, keyOf(found))}></button>
    ${chosen ? selectMark() : avatar(found.plugin)}
    <span class="grow"><b>${title}</b><span class="muted t-label path">${line}</span></span>
    <button type="button" class="btn tonal" data-link=${found.plugin} @click=${() => void link(found)}>${icon("link", "sm")}<span>${t("link")}</span></button>
  </div>`;
}

function foundList(list: Found[]) {
  return html`<section class="group">
    ${groupHeader(t("systemFound"), selectAll(selected, list.map(keyOf)), "h-found")}
    <div class="list grouped" id="foundList">${repeat(list, keyOf, foundRow)}</div>
  </section>`;
}

function suggestionList(suggestions: Suggestion[]) {
  if (!suggestions.length) return nothing;
  return html`<section class="group">
    ${groupHeader(t("systemSuggestions"))}
    <div class="list grouped" id="suggestionList">${repeat(
      suggestions,
      (s) => s.plugin,
      (s) => {
        const commands = s.commands.map((c) => c.name + " (" + c.path + ")").join(", ");
        return html`<div class="item suggestion">
          ${avatar(s.plugin)}
          <span class="grow"><b>${s.plugin}</b><span class="muted t-label path">${tf("systemSuggestion", { commands })}</span></span>
          ${adding(s.plugin) ? waiting(s.plugin) : addPluginButton(s.plugin)}
        </div>`;
      },
    )}</div>
  </section>`;
}

const linkFolder = (plugin: string) =>
  html`<button type="button" class="btn text" data-folder=${plugin} @click=${() => openLinkManual(plugin, { stay: true })}>${icon("folder", "sm")}<span>${t("systemLinkFolder")}</span></button>`;

// Looks again with one plugin, which the application keeps for the page.
async function retry(plugin: string): Promise<void> {
  try {
    await api("/api/sdks/" + encodeURIComponent(plugin) + "/detect");
  } catch (error) {
    showError(messageOf(error));
  }
  outdate("system");
}

function withoutLook(plugins: PluginDetection[]) {
  const failed = plugins.filter((p) => p.state === "failed");
  const unsupported = plugins.filter((p) => p.state === "unsupported");
  return html`${failed.length
      ? html`<section class="group">
          ${groupHeader(t("systemFailed"))}
          <div class="list grouped" id="failedList">${repeat(
            failed,
            (p) => p.plugin,
            (p) => html`<div class="item suggestion failed">
              ${avatar(p.plugin)}
              <span class="grow"><b>${p.plugin}</b><span class="muted t-label path">${p.reason === "brokenOnWindows" ? t("detectBrokenOnWindows") : p.error}</span></span>
              <span class="rowactions">
                ${p.reason === "brokenOnWindows"
                  ? nothing
                  : html`<button type="button" class="iconbtn sm" data-retry=${p.plugin} aria-label=${t("retry")} title=${t("retry")}
                      @click=${() => void retry(p.plugin)}>${icon("refresh", "sm")}</button>`}
                ${linkFolder(p.plugin)}
              </span>
            </div>`,
          )}</div>
        </section>`
      : nothing}
    ${unsupported.length
      ? html`<section class="group">
          ${groupHeader(t("systemUnsupported"))}
          <div class="list grouped" id="unsupportedList">${repeat(
            unsupported,
            (p) => p.plugin,
            (p) => html`<div class="item suggestion">
              ${avatar(p.plugin)}
              <span class="grow"><b>${p.plugin}</b><span class="muted t-label">${t("systemCannotLook")}</span></span>
              ${linkFolder(p.plugin)}
            </div>`,
          )}</div>
        </section>`
      : nothing}`;
}

/** Why vfox leaves an SDK out. */
export function skippedReason(skipped: Skipped): string {
  switch (skipped.reason) {
    case "installed":
      return tf("systemSkippedInstalled", { version: skipped.existing ?? "" });
    case "linked":
      return tf("systemSkippedLinked", { version: skipped.existing ?? "" });
    case "alias":
      return tf("systemSkippedAlias", { version: skipped.version });
    default:
      return skipped.message;
  }
}

function skippedList(plugins: PluginDetection[]) {
  const skipped = plugins.flatMap((p) => (p.skipped ?? []).map((s) => ({ plugin: p.plugin, ...s })));
  if (!skipped.length) return nothing;
  return html`<section class="group">
    ${groupHeader(t("systemSkipped"))}
    <div class="list grouped" id="skippedList">${repeat(
      skipped,
      (s) => s.plugin + "@" + s.version + (s.path ?? ""),
      (s) => html`<div class="item">
        ${avatar(s.plugin)}
        <span class="grow"><b>${s.plugin + " " + s.version}</b><span class="muted t-label path">${[skippedReason(s), s.path].filter(Boolean).join(" · ")}</span></span>
      </div>`,
    )}</div>
  </section>`;
}

// The plugins that look, which the page names while they are few.
const lookingPlugins = (system: SystemSDKs) => system.plugins.filter((p) => p.state === "running" || p.state === "pending").map((p) => p.plugin);

function lookingLine(looking: string[]) {
  if (!looking.length) return nothing;
  return html`<p class="t-body muted" id="systemLooking" role="status">${looking.length <= 4 ? tf("systemScanningPlugins", { names: looking.join(", ") }) : t("systemScanning")}</p>`;
}

// The button of a page that has nothing without plugins: it opens the registry of those that can be added.
const registryButton = () => html`<button type="button" class="btn primary" @click=${() => navigate({ page: "registry" })}>${icon("add", "sm")}<span>${t("add")}</span></button>`;

// The installs of other tools by SDK, the plugins that could be added, and what cannot be looked for or linked.
function outsideBody(system: SystemSDKs, outside: OutsideSDK[]) {
  const installed = outside.filter((sdk) => sdk.installs.length);
  const suggestions = outside.filter((sdk) => !sdk.installs.length && sdk.commands.length);
  const looking = lookingPlugins(system);
  let empty: unknown = nothing;
  if (!installed.length && !suggestions.length) {
    if (system.scanning) {
      empty = looking.length ? nothing : spinner(t("systemScanning"));
    } else if (!system.plugins.some((p) => p.state === "failed")) {
      empty = stateBlock({
        icon: "travel-explore",
        title: t("systemNothing"),
        body: t("systemWhere"),
        actions: system.plugins.length ? undefined : registryButton(),
      });
    }
  }
  const counts = sourceCounts(installed);
  const mine = filter.environment === state.environment;
  // A source that has no installs any more filters nothing.
  const source = mine && counts.length > 1 && counts.some((c) => c.source.id === filter.source) ? filter.source : "";
  return html`${lookingLine(looking)} ${empty} ${sourceChips(counts, source, mine && filter.all)}
    ${installed.length ? readyList(bySource(installed, source)) : nothing}
    ${suggestionList(suggestions)} ${withoutLook(system.plugins)} ${skippedList(system.plugins)}`;
}

// What the plugins find on a computer with an older vfox+, which says no more.
function pluginsBody(system: SystemSDKs) {
  if (!system.plugins.length && !system.suggestions.length && !system.scanning) {
    return stateBlock({ icon: "travel-explore", title: t("systemNoPlugins"), actions: registryButton() });
  }
  const list = foundOf(system);
  return html`${lookingLine(lookingPlugins(system))}
    ${list.length ? foundList(list) : !system.scanning && system.plugins.length ? html`<p class="t-body muted" id="systemNone">${t("systemNone")}</p>` : nothing}
    ${suggestionList(system.suggestions)} ${withoutLook(system.plugins)} ${skippedList(system.plugins)}`;
}

function body() {
  const read = state.system;
  const system = read.value;
  if (read.error && !system) {
    return stateBlock({
      error: true,
      icon: "error",
      title: t("failed"),
      body: read.error,
      actions: html`<button type="button" class="btn" @click=${() => lookAgain("system")}>${t("refresh")}</button>`,
    });
  }
  if (!pluginsLook() && !system) return state.inventory ? stateBlock({ icon: "travel-explore", title: t("systemNone") }) : spinner();
  if (!system) return spinner();
  if (system.error) return stateBlock({ error: true, icon: "error", title: system.error });
  return system.outside ? outsideBody(system, system.outside) : pluginsBody(system);
}

// What is selected and can be linked: installs of other tools, or SDKs that the plugins find on a computer with an
// older vfox+; those that a filter hides are selected still.
function selection(): { count: number; link: () => Promise<void>; clear: () => void } {
  const system = state.system.value;
  if (system?.outside) {
    const offers = system.outside.flatMap((sdk) =>
      sdk.installs
        .filter((install) => linkable(install) && !busy(sdk, install) && picked.has(installKey(state.environment, sdk.plugin, install.path)))
        .map((install) => ({ sdk, install })),
    );
    return { count: offers.length, link: () => linkSeveral(offers), clear: () => picked.clear() };
  }
  const found = foundOf(system).filter((f) => selected.has(keyOf(f)));
  return { count: found.length, link: () => linkSelected(found), clear: () => selected.clear() };
}

// The toolbar of what is selected: it links it, or selects nothing.
function toolbar({ count, link, clear }: ReturnType<typeof selection>) {
  return html`<div class="toolbar" role="group" aria-label=${t("actions")}>
    <button type="button" class="btn text" id="systemClear" @click=${() => {
      clear();
      update();
    }}>${t("systemSelectNone")}</button>
    <button type="button" class="btn primary" id="linkSelected" @click=${() => void link()}>
      ${icon("link", "sm")}<span>${tn("systemLinkSelectedOne", "systemLinkSelected", count)}</span></button>
  </div>`;
}

// What the toolbar showed last, which it keeps while it leaves.
let lastToolbar: unknown = nothing;

/** Draws the floating toolbar at the bottom of the page of the SDKs of the system, while something there is selected. */
export function renderSelectionBar(): void {
  const bar = document.getElementById("selectionBar");
  const content = document.getElementById("selectionContent");
  if (!bar || !content) return;
  const chosen = state.route.page === "system" ? selection() : null;
  const open = !!chosen?.count;
  if (open) lastToolbar = toolbar(chosen!);
  bar.classList.toggle("open", open);
  bar.inert = !open;
  render(lastToolbar, content);
}

export function systemPage() {
  const looking = state.system.loading || !!state.system.value?.scanning;
  const actions = looking
    ? spinner(t("systemScanning"), true)
    : html`<button type="button" class="iconbtn" id="systemRefresh" aria-label=${t("refresh")} title=${t("refresh")} @click=${() => lookAgain("system")}>${icon("refresh")}</button>`;
  return html`${pageHeader({
    title: t("systemTitle"),
    subtitle: t("systemSubtitle"),
    back: () => goUp({ page: "toolchain", sdk: null, download: false }),
    backId: "systemBack",
    actions,
  })}${body()}`;
}
