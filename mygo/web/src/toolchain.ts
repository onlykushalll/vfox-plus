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

// The toolchain: the installed plugins, with the details of one beside the list,
// or on a page of their own where there is no room for both.

import { html, nothing } from "lit-html";
import { live } from "lit-html/directives/live.js";
import { repeat } from "lit-html/directives/repeat.js";
import type { InstalledSdk } from "./api";
import { refreshAll, reloadInstalled } from "./data";
import { t, tn } from "./i18n";
import { twoPanes } from "./layout";
import { update } from "./render";
import { navigate } from "./router";
import { detect, ensureDetail, installedSdk, mayDetect, readDetail, readVersions } from "./sdk-data";
import { detailView } from "./sdk-detail";
import { state } from "./state";
import { reconcileSystem } from "./system";
import { runTask } from "./tasks";
import { growFrom } from "./transition";
import { avatar, icon, pageHeader, sectionStatus, stateBlock, tag } from "./ui";

let query = "";

const installedList = (): InstalledSdk[] => state.inventory?.installed.value ?? [];

/** The plugins that the search leaves. */
const matching = () => installedList().filter((sdk) => !query || sdk.Name.toLowerCase().includes(query.toLowerCase()));

/** The plugin that the details show: the open one, or beside the list the one that they showed, else the one in use. */
function shownSdk(): string | null {
  const route = state.route.page === "toolchain" ? state.route.sdk : null;
  if (route !== null || !twoPanes()) return route;
  // It is a default and not a place that the person went to, so the address stays what it is (#/toolchain).
  if (state.detail && installedSdk(state.detail.name)) return state.detail.name;
  const list = installedList();
  return (list.find((sdk) => sdk.HasCurrent) ?? list[0])?.Name ?? null;
}

/** Whether the inventory, once it has its list, says that a plugin is not installed (any more). */
function isGone(name: string): boolean {
  const section = state.inventory?.installed;
  return !!section?.value && !section.loading && !section.error && !installedSdk(name);
}

/** Reads what the details show, and leaves the plugin that is not installed (any more). */
export function reconcileToolchain(): void {
  if (state.route.page !== "toolchain") return;
  const route = state.route;
  if (route.sdk && isGone(route.sdk)) {
    queueMicrotask(() => navigate({ page: "toolchain", sdk: null, download: false }, { replace: true, back: true }));
    return;
  }
  const name = shownSdk();
  if (!name) return;
  const detail = ensureDetail(name);
  if (route.download) {
    if (detail.profileRead && detail.versions === null && !detail.versionsError && !detail.versionsLoading) void readVersions(detail);
    return;
  }
  // The installs of other tools, which the page and the dialog that links one offer besides what the plugin detects.
  reconcileSystem();
  if (detail.tab === "versions" && mayDetect(detail) && detail.detection.status === "idle") {
    // A plugin with no version of its own offers what it finds on the computer.
    const sdk = installedSdk(name);
    if (sdk && !sdk.Versions.length) void detect(detail);
  }
}

function openSdk(name: string, event: Event): void {
  growFrom(event.currentTarget);
  navigate({ page: "toolchain", sdk: name, download: false });
}

function row(sdk: InstalledSdk, shown: string | null) {
  // The version in use goes under the count, not beside the name: the list is narrow, and the
  // names of Java and Flutter versions (21.0.12.1+1-tem, 3.47.7-x64) are long.
  return html`<button type="button" class="item" data-container data-sdk=${sdk.Name} aria-current=${shown === sdk.Name} @click=${(event: Event) => openSdk(sdk.Name, event)}>
    ${avatar(sdk.Name)}
    <span class="grow">
      <b><code>${sdk.Name}</code></b>
      <span class="muted t-label">${tn("oneVersion", "nVersions", sdk.Versions?.length ?? 0)}</span>
      ${sdk.HasCurrent ? html`<span class="tags">${tag(sdk.Current, true)}</span>` : nothing}
    </span>
    ${icon("chevron-right", "sm muted chevron")}
  </button>`;
}

function list(shown: string | null) {
  const section = state.inventory?.installed;
  const status = sectionStatus(section, () => void reloadInstalled());
  if (status) return status;
  if (!installedList().length) {
    return stateBlock({
      icon: "inventory-2",
      title: t("noSdks"),
      actions: html`<button type="button" class="btn primary" id="addFirstPlugin" @click=${() => navigate({ page: "registry" })}>${icon("add", "sm")}<span>${t("add")}</span></button>`,
    });
  }
  const rows = matching();
  return html`<div class="search">
      ${icon("search", "sm muted")}
      <input id="sdkSearch" type="search" aria-label=${t("searchSdks")} placeholder=${t("searchSdks")} .value=${live(query)}
        @input=${(event: Event) => {
          query = (event.target as HTMLInputElement).value;
          update();
        }}>
    </div>
    ${rows.length
      ? html`<div class="list" id="sdkList">${repeat(rows, (sdk) => sdk.Name, (sdk) => row(sdk, shown))}</div>`
      : html`<div id="sdkList">${stateBlock({ icon: "search-off", title: t("noSdkMatch") })}</div>`}`;
}

function refresh(): void {
  void refreshAll(true);
  if (state.detail) void readDetail(state.detail);
}

export function toolchainPage() {
  const shown = shownSdk();
  const open = state.route.page === "toolchain" && state.route.sdk !== null;
  const empty = !!state.inventory?.installed.value && !installedList().length && !state.inventory.installed.loading;
  const actions = html`<button type="button" class="iconbtn" id="sdkRefresh" aria-label=${t("refresh")} title=${t("refresh")} @click=${refresh}>${icon("refresh")}</button>
    <button type="button" class="btn text" id="updateAllBtn" @click=${() => runTask({ operation: "update" })}>${icon("update", "sm")}<span>${t("updateAll")}</span></button>
    <button type="button" class="iconbtn" id="openSystem" aria-label=${t("systemTitle")} title=${t("systemTitle")} @click=${() => navigate({ page: "system" })}>${icon("travel-explore")}</button>
    <button type="button" class="btn tonal" id="openRegistry" @click=${() => navigate({ page: "registry" })}>${icon("add", "sm")}<span>${t("add")}</span></button>`;
  return html`<div class=${"listdetail" + (open ? " detail-open" : "") + (empty ? " none" : "")} id="toolchainGrid">
    <div class="listhead">${pageHeader({ title: t("toolchain"), actions })}</div>
    <div class="pane-list">${list(shown)}</div>
    <div class="pane-detail"><div id="sdkDetail">${shown && !empty && !isGone(shown) ? detailView(ensureDetail(shown)) : nothing}</div></div>
  </div>`;
}
