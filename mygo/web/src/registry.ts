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

// The plugin registry, which the toolchain opens to add a plugin: a search, a
// filter, the cards of the plugins, and a plugin from a source of one's own.

import { html } from "lit-html";
import { live } from "lit-html/directives/live.js";
import { repeat } from "lit-html/directives/repeat.js";
import { api, messageOf, openExternal, showError, type RegistryEntry } from "./api";
import { loadInventory, loadTasks, reloadRegistry } from "./data";
import { t } from "./i18n";
import { openSheet } from "./overlay";
import { update } from "./render";
import { goUp, navigate } from "./router";
import { scopedPath } from "./scope";
import { installedSdk } from "./sdk-data";
import { state } from "./state";
import { isActive, runTask } from "./tasks";
import { avatar, icon, pageHeader, sectionStatus, spinner, stateBlock } from "./ui";

type Filter = "all" | "official" | "community";

let query = "";
let filter: Filter = "all";

/** The repository as its owner names it: github.com/version-fox/vfox-java, not a URL. */
export function shortSource(url: string): string {
  const m = /^https?:\/\/github\.com\/([^/?#]+)\/([^/?#]+)/i.exec(url || "");
  if (m) return m[1] + "/" + m[2].replace(/\.git$/i, "");
  return (url || "").replace(/^https?:\/\//i, "").replace(/\/$/, "");
}

/** The plugins of the registry that the filter and the search leave. */
export function matchingPlugins(plugins: RegistryEntry[], search: string, which: Filter): RegistryEntry[] {
  const q = search.toLowerCase();
  return plugins.filter((p) => {
    if (which === "official" && !p.Official) return false;
    if (which === "community" && p.Official) return false;
    return !q || p.Name.toLowerCase().includes(q) || (p.Homepage || "").toLowerCase().includes(q);
  });
}

// Whether a task adds the plugin of the environment that is shown.
const adding = (name: string) =>
  state.tasks.some((task) => isActive(task) && (task.environment || "local") === state.environment && task.operation === "addPlugin" && task.sdk === name);

function card(plugin: RegistryEntry) {
  const source = shortSource(plugin.Homepage);
  return html`<div class="pcard" data-plugin=${plugin.Name}>
    <div class="lead">
      ${avatar(plugin.Name)}
      <span class="names">
        <b class="nameline"><code>${plugin.Name}</code>${plugin.Official
          ? html`<span class="seal" role="img" aria-label=${t("official")} title=${t("official")}>${icon("verified", "sm")}</span>`
          : ""}</b>
        ${source ? html`<span class="muted source">${source}</span>` : ""}
      </span>
    </div>
    <div class="actions">
      ${plugin.Homepage
        ? html`<button type="button" class="iconbtn sm" data-home=${plugin.Homepage} aria-label=${t("homepage")} title=${t("homepage")}
            @click=${() => openExternal(plugin.Homepage)}>${icon("open-in-new", "sm")}</button>`
        : ""}
      <span class="grow"></span>
      ${installedSdk(plugin.Name)
        ? html`<button type="button" class="btn tonal" data-open=${plugin.Name}
            @click=${() => navigate({ page: "toolchain", sdk: plugin.Name, download: false })}>${t("added")}</button>`
        : adding(plugin.Name)
          ? spinner(plugin.Name, true)
          : html`<button type="button" class="btn tonal" data-addname=${plugin.Name} @click=${() => runTask({ operation: "add", source: plugin.Name })}>
              ${icon("add", "sm")}<span>${t("registryAdd")}</span></button>`}
    </div>
  </div>`;
}

async function send(request: () => Promise<unknown>): Promise<void> {
  try {
    await request();
  } catch (error) {
    showError(messageOf(error));
  }
  await Promise.all([loadTasks(), loadInventory()]);
}

/** The form of "Add from source", in a sheet: a URL of a repository or a file of this computer. */
function openAddFromSource(): void {
  let source = "";
  let alias = "";
  openSheet({
    title: () => t("addPluginTitle"),
    icon: "add",
    body: (close) => {
      const submit = (event: Event) => {
        event.preventDefault();
        if (!source.trim()) return;
        close();
        void send(() => api("/api/plugins", { method: "POST", body: JSON.stringify({ source: source.trim(), alias: alias.trim() }) }));
      };
      const upload = (event: Event) => {
        const file = (event.target as HTMLInputElement).files?.[0];
        if (!file) return;
        const form = new FormData();
        form.append("file", file);
        form.append("alias", alias.trim());
        close();
        void send(async () => {
          const response = await fetch(scopedPath("/api/plugins", "POST", state.environment), { method: "POST", body: form, credentials: "same-origin" });
          if (!response.ok) throw new Error(await response.text());
        });
      };
      return html`<form @submit=${submit}>
        <div class="field">
          <label for="addSource">${t("sourceUrl")}</label>
          <input id="addSource" data-autofocus placeholder="https://…" autocomplete="off" spellcheck="false" .value=${live(source)}
            @input=${(event: Event) => (source = (event.target as HTMLInputElement).value)}>
        </div>
        <div class="field">
          <label for="addAlias">${t("aliasLabel")}</label>
          <input id="addAlias" autocomplete="off" spellcheck="false" .value=${live(alias)}
            @input=${(event: Event) => (alias = (event.target as HTMLInputElement).value)}>
        </div>
        <div class="actions">
          <button type="button" class="btn text" id="addCancel" @click=${close}>${t("cancel")}</button>
          <button type="submit" class="btn primary" id="addBtn">${t("add")}</button>
        </div>
        <div class="field upload">
          <label for="addFile">${t("uploadAdd")}</label>
          <input type="file" id="addFile" accept=".zip,.lua" @change=${upload}>
        </div>
      </form>`;
    },
  });
}

function cards() {
  const section = state.inventory?.registry;
  const status = sectionStatus(section, () => void reloadRegistry());
  if (status) return status;
  const list = matchingPlugins(section!.value ?? [], query, filter);
  if (!list.length) return stateBlock({ icon: "search-off", title: t("noPlugins") });
  return html`<div class="grid-cards" id="pluginList">${repeat(list, (p) => p.Name, (p) => card(p))}</div>`;
}

export function registryPage() {
  const filters: [Filter, string][] = [
    ["all", t("all")],
    ["official", t("official")],
    ["community", t("community")],
  ];
  return html`${pageHeader({
    title: t("plugins"),
    back: () => goUp({ page: "toolchain", sdk: null, download: false }),
    backId: "registryBack",
    actions: html`<button type="button" class="iconbtn" id="regRefresh" aria-label=${t("refresh")} title=${t("refresh")} @click=${() => void Promise.all([reloadRegistry(), loadTasks()])}>
        ${icon("refresh")}</button>
      <button type="button" class="btn tonal" id="addPluginBtn" @click=${openAddFromSource}>${icon("add", "sm")}<span>${t("addFromSource")}</span></button>`,
  })}
  <div class="row searchrow">
    <div class="search grow">
      ${icon("search", "sm muted")}
      <input id="pluginSearch" type="search" aria-label=${t("searchPlugins")} placeholder=${t("searchPlugins")} .value=${live(query)}
        @input=${(event: Event) => {
          query = (event.target as HTMLInputElement).value;
          update();
        }}>
    </div>
    <div class="seg" id="pluginFilter" role="group" aria-label=${t("plugins")}>${filters.map(
      ([value, label]) => html`<button type="button" data-f=${value} aria-pressed=${filter === value}
        @click=${() => {
          filter = value;
          update();
        }}>${label}</button>`,
    )}</div>
  </div>
  ${cards()}`;
}
