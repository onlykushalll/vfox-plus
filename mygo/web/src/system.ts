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

// The SDKs of the computer that vfox does not manage yet (mygo/ui/system.go): what the plugins find, which can be
// linked one at a time or several at once, the plugins that could be added, and what cannot be looked for or linked.

import { html, nothing } from "lit-html";
import { repeat } from "lit-html/directives/repeat.js";
import { api, ApiError, confirmDlg, messageOf, showError, snack, type PluginDetection, type Skipped, type Suggestion, type SystemSDKs } from "./api";
import { loadSystem, loadTasks, lookAgain, outdate } from "./data";
import { t, tf, tn } from "./i18n";
import { update } from "./render";
import { goUp, navigate } from "./router";
import { openLinkManual } from "./sdk-dialogs";
import { state } from "./state";
import { runTask } from "./tasks";
import { avatar, groupHeader, icon, pageHeader, spinner, stateBlock } from "./ui";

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

// The SDKs that are selected, by their keys.
const selected = new Set<string>();

/** Whether vfox answers, so that its plugins look: the application looks for nothing otherwise. */
export function pluginsLook(): boolean {
  return state.inventory?.vfox.availability === "ready";
}

/** Reads what the page shows and has not read yet. */
export function reconcileSystem(): void {
  if (pluginsLook() && state.system.stale && !state.system.loading) void loadSystem();
}

/** Links a found SDK as the version that its plugin names, and asks for another name where that one cannot be linked. */
async function link(found: Found): Promise<void> {
  try {
    await api("/api/tasks", { method: "POST", body: JSON.stringify({ operation: "link", sdk: found.plugin, version: found.version, path: found.path }) });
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
  const title = tf("systemLinkTitle", { n: list.length });
  if (!(await confirmDlg(title, t("systemLinkBody") + "\n\n" + lines.join("\n"), t("linkConfirm"), false))) return;
  let queued = 0;
  const failures: string[] = [];
  for (const found of list) {
    try {
      await api("/api/tasks", { method: "POST", body: JSON.stringify({ operation: "link", sdk: found.plugin, version: found.version, path: found.path }) });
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

function toggle(found: Found): void {
  const key = keyOf(found);
  if (!selected.delete(key)) selected.add(key);
  update();
}

function foundRow(found: Found) {
  const title = found.plugin + " " + found.version;
  const chosen = selected.has(keyOf(found));
  const line = [found.path, found.note].filter(Boolean).join(" · ");
  return html`<div class=${"item linkrow found" + (chosen ? " selected" : "")} data-found=${found.plugin + "@" + found.version}>
    <button type="button" class="rowopen" aria-pressed=${chosen} aria-label=${tf("systemSelect", { name: title }) + ", " + line} @click=${() => toggle(found)}></button>
    ${chosen ? html`<span class="selectmark">${icon("check-circle")}</span>` : avatar(found.plugin)}
    <span class="grow"><b>${title}</b><span class="muted t-label path">${line}</span></span>
    <button type="button" class="btn tonal" data-link=${found.plugin} @click=${() => void link(found)}>${icon("link", "sm")}<span>${t("link")}</span></button>
  </div>`;
}

function foundList(list: Found[]) {
  const all = list.every((f) => selected.has(keyOf(f)));
  const selectAll = html`<button type="button" class="btn text" id="systemSelectAll" @click=${() => {
    for (const f of list) {
      if (all) selected.delete(keyOf(f));
      else selected.add(keyOf(f));
    }
    update();
  }}>${t(all ? "systemSelectNone" : "systemSelectAll")}</button>`;
  return html`<section class="group">
    ${groupHeader(t("systemFound"), selectAll, "h-found")}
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
          <button type="button" class="btn tonal" data-add=${s.plugin} @click=${() => void runTask({ operation: "add", source: s.plugin })}>${icon("add", "sm")}<span>${t("systemAddPlugin")}</span></button>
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
            (p) => html`<div class="item suggestion">
              ${avatar(p.plugin)}
              <span class="grow"><b>${p.plugin}</b><span class="muted t-label path">${p.reason === "brokenOnWindows" ? t("detectBrokenOnWindows") : p.error}</span></span>
              ${p.reason === "brokenOnWindows"
                ? nothing
                : html`<button type="button" class="btn tonal" data-retry=${p.plugin} @click=${() => void retry(p.plugin)}>${t("refresh")}</button>`}
              ${linkFolder(p.plugin)}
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
  if (!system.plugins.length && !system.suggestions.length && !system.scanning) {
    return stateBlock({
      icon: "travel-explore",
      title: t("systemNoPlugins"),
      actions: html`<button type="button" class="btn primary" @click=${() => navigate({ page: "registry" })}>${icon("add", "sm")}<span>${t("add")}</span></button>`,
    });
  }
  const list = foundOf(system);
  const looking = system.plugins.filter((p) => p.state === "running" || p.state === "pending").map((p) => p.plugin);
  return html`${looking.length
      ? html`<p class="t-body muted" id="systemLooking" role="status">${looking.length <= 4 ? tf("systemScanningPlugins", { names: looking.join(", ") }) : t("systemScanning")}</p>`
      : nothing}
    ${list.length ? foundList(list) : !system.scanning && system.plugins.length ? html`<p class="t-body muted" id="systemNone">${t("systemNone")}</p>` : nothing}
    ${suggestionList(system.suggestions)} ${withoutLook(system.plugins)} ${skippedList(system.plugins)}`;
}

export function systemPage() {
  const list = foundOf(state.system.value);
  const chosen = list.filter((f) => selected.has(keyOf(f)));
  const looking = state.system.loading || !!state.system.value?.scanning;
  const actions = html`${looking
      ? spinner(t("systemScanning"), true)
      : html`<button type="button" class="iconbtn" id="systemRefresh" aria-label=${t("refresh")} title=${t("refresh")} @click=${() => lookAgain("system")}>${icon("refresh")}</button>`}
    ${chosen.length
      ? html`<button type="button" class="btn primary" id="linkSelected" @click=${() => void linkSelected(chosen)}>${icon("link", "sm")}<span>${tn("systemLinkSelectedOne", "systemLinkSelected", chosen.length)}</span></button>`
      : nothing}`;
  return html`${pageHeader({
    title: t("systemTitle"),
    subtitle: t("systemSubtitle"),
    back: () => goUp({ page: "toolchain", sdk: null, download: false }),
    backId: "systemBack",
    actions,
  })}${body()}`;
}
