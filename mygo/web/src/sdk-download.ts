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

// The versions of a plugin that can be downloaded: the choice of what is listed,
// a search, the filter chips of the profile and the list.

import { html, nothing } from "lit-html";
import { live } from "lit-html/directives/live.js";
import { repeat } from "lit-html/directives/repeat.js";
import type { VersionEntry } from "./api";
import { txt } from "./dom";
import { getLang, t, tf, tn } from "./i18n";
import { openMenu } from "./overlay";
import { goUp } from "./router";
import { installedSdk, PAGE, readVersions, searchChoice, type DetailState } from "./sdk-data";
import { openChooser } from "./sdk-dialogs";
import { state } from "./state";
import { runTask } from "./tasks";
import { update } from "./render";
import { chip, icon, pageHeader, spinner, stateBlock, tag } from "./ui";
import { facetGroups, filterVersions } from "./search-model";
import { versionTask } from "./version-model";

function chips(detail: DetailState) {
  const groups = facetGroups(detail.profile?.facets ?? [], detail.versions ?? []);
  const options = groups.flatMap((group) => group.values.map((value) => ({ group: group.id, value })));
  return html`<div class="row chips" id="vChips">${repeat(
    options,
    (option) => option.group + ":" + option.value,
    ({ group, value }) =>
      chip({
        label: value,
        value,
        pressed: !!detail.facets[group]?.[value],
        onClick: () => {
          const chosen = (detail.facets[group] ??= {});
          if (chosen[value]) delete chosen[value];
          else chosen[value] = true;
          detail.limit = PAGE;
          update();
        },
      }),
  )}</div>`;
}

function row(detail: DetailState, version: VersionEntry, installed: boolean, source: string) {
  const task = versionTask(state.tasks, state.environment, detail.name, version.Version);
  const additions = (version.Additions || []).map((a) => (a.Version ? a.Name + " " + a.Version : a.Name)).join(", ");
  const percent = task?.progress != null ? Math.round(task.progress * 100) + "%" : "";
  const install = (use: boolean) => runTask({ operation: "install", sdk: detail.name, version: version.Version, ...(use ? { use } : {}) });
  return html`<div class="item vrow">
    <span class="grow">
      <span class="titleline">
        <code>${version.Version}</code>
        ${source ? tag(source) : nothing}
        ${version.HasNote ? tag(version.Note) : nothing}
        ${installed ? html`<span class="tag installed" role="img" aria-label=${t("installed")} title=${t("installed")}>✓</span>` : nothing}
      </span>
      ${additions ? html`<span class="muted t-label">${additions}</span>` : nothing}
    </span>
    ${task
      ? html`<span class="busy">${percent ? html`<span class="t-label muted">${percent}</span>` : nothing}${spinner(version.Version, true)}</span>`
      : installed
        ? nothing
        : html`<span class="split">
            <button type="button" class="btn tonal" data-install=${version.Version} @click=${() => install(false)}>${t("install")}</button>
            <button type="button" class="btn tonal" data-install-more=${version.Version} aria-haspopup="menu" aria-expanded="false" aria-label=${t("actions")} title=${t("actions")}
              @click=${(event: Event) => openMenu(event.currentTarget as Element, [{ icon: "check", label: t("installUse"), onclick: () => void install(true) }])}>
              ${icon("keyboard-arrow-down", "sm")}
            </button>
          </span>`}
  </div>`;
}

function list(detail: DetailState) {
  const rows = filterVersions(detail.versions ?? [], detail.facets, detail.query);
  const choice = searchChoice(detail);
  const showSource = !!choice?.everything;
  const installed = new Set(installedSdk(detail.name)?.Versions ?? []);
  const shown = rows.slice(0, detail.limit);
  return html`<div class="filterline">${chips(detail)}<span class="muted t-label" id="vCount" role="status">${tn("oneVersion", "nVersions", rows.length)}</span></div>
    ${rows.length
      ? html`<div id="vList" class="list">${repeat(
          shown,
          // A plugin may list one version more than once: each entry of the answer is a row of its own.
          (version) => version,
          (version) => row(detail, version, installed.has(version.Version), showSource && version.parts?.source ? txt(version.parts.source.name, getLang()) : ""),
        )}</div>
        ${rows.length > shown.length
          ? html`<button type="button" class="btn showmore" id="showMore" @click=${() => {
              detail.limit += 400;
              update();
            }}>${tf("showMore", { n: rows.length - shown.length })}</button>`
          : nothing}`
      : html`<div id="vList">${stateBlock({ icon: "search-off", title: t("noMatch") })}</div>`}`;
}

function body(detail: DetailState) {
  if (detail.versionsError) {
    return stateBlock({
      error: true,
      icon: "error",
      title: t("failed"),
      body: detail.versionsError,
      actions: html`<button type="button" class="btn" @click=${() => void readVersions(detail)}>${t("retry")}</button>`,
    });
  }
  if (detail.versions === null) return html`${spinner()}<p class="muted t-body centered">${t("fetching")}</p>`;
  return html`<div class="search">
      ${icon("search", "sm muted")}
      <input id="vSearch" type="search" aria-label=${t("search")} placeholder=${t("search")} .value=${live(detail.query)}
        @input=${(event: Event) => {
          detail.query = (event.target as HTMLInputElement).value;
          detail.limit = PAGE;
          update();
        }}>
    </div>
    ${list(detail)}`;
}

/** The page of the versions to download, which leads back to the details of the plugin. */
export function downloadView(detail: DetailState) {
  const search = detail.profile?.search;
  const choice = searchChoice(detail);
  return html`<div class="download">
    ${pageHeader({
      title: t("downloadVersion"),
      subtitle: detail.name,
      back: () => goUp({ page: "toolchain", sdk: detail.name, download: false }),
      backId: "downloadBack",
    })}
    ${search
      ? html`<div class="row actions">
          <button type="button" class="btn tonal" id="chooseBtn" aria-haspopup="dialog" @click=${() => openChooser(detail)}>
            ${icon("hub", "sm")}<span>${choice ? txt(choice.name, getLang()) : detail.search}</span>${icon("keyboard-arrow-down", "sm")}
          </button>
        </div>`
      : nothing}
    ${body(detail)}
  </div>`;
}
