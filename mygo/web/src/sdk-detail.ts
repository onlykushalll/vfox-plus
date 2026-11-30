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

// The details of a plugin: what it is, the button that adds a version, and the
// tabs of the installed versions and the options.

import { html, nothing } from "lit-html";
import { keyed } from "lit-html/directives/keyed.js";
import { repeat } from "lit-html/directives/repeat.js";
import { confirmDlg, openExternal, type InstalledSdk } from "./api";
import { openFinding, severityText, versionFindings } from "./findings";
import { getLang, t, tf } from "./i18n";
import { openMenu } from "./overlay";
import { update } from "./render";
import { goUp, navigate } from "./router";
import { installedSdk, mayDetect, type DetailState, type Tab } from "./sdk-data";
import { openAliasSet, openInstallByName, openLinkManual } from "./sdk-dialogs";
import { downloadView } from "./sdk-download";
import { chooseFolderButton, detectedList, openLinkDetected, othersOf } from "./sdk-found";
import { optionsTab } from "./sdk-options";
import { state } from "./state";
import { runTask } from "./tasks";
import { avatar, groupHeader, icon, partsLine, spinner, stateBlock, tag, warningTag } from "./ui";
import { canReinstall, isGlobal, linkedTarget, versionTags, versionTask } from "./version-model";

/** Asks before a plugin is removed, with every version that it installed. */
export async function removePlugin(name: string): Promise<void> {
  if (await confirmDlg(t("remove"), name, t("remove"), true)) void runTask({ operation: "remove", sdk: name });
}

function download(detail: DetailState): void {
  navigate({ page: "toolchain", sdk: detail.name, download: true });
}

/** Links an install of the computer: what detection or other tools find, or a folder where there is neither. */
function linkLocal(detail: DetailState): void {
  if (detail.profileRead && !mayDetect(detail) && !othersOf(detail).length) openLinkManual(detail.name);
  else openLinkDetected(detail);
}

function header(detail: DetailState, sdk: InstalledSdk | undefined) {
  const info = detail.info;
  const updating = state.tasks.some(
    (task) =>
      (task.status === "queued" || task.status === "running") &&
      (task.environment || "local") === state.environment &&
      task.operation === "updatePlugin" &&
      task.sdk === detail.name,
  );
  const menu = (event: Event) => {
    const homepage = info?.Homepage;
    openMenu(event.currentTarget as Element, [
      ...(homepage ? [{ id: "homepage", icon: "open-in-new", label: t("homepageOpen"), onclick: () => openExternal(homepage) }] : []),
      { id: "remove", icon: "delete", label: t("remove"), danger: true, onclick: () => void removePlugin(detail.name) },
    ]);
  };
  return html`<div class="detailhead sdkhead">
    <button type="button" class="iconbtn back" id="detailBack" aria-label=${t("back")} title=${t("back")}
      @click=${() => goUp({ page: "toolchain", sdk: null, download: false })}>${icon("arrow-back")}</button>
    ${avatar(detail.name, true)}
    <div class="headtext">
      <h2 class="t-title-l"><code>${detail.name}</code></h2>
      <div class="headtags">
        ${sdk?.HasCurrent ? tag(sdk.Current, true) : nothing}
        ${info?.Version ? tag(tf("pluginVersionTag", { version: info.Version })) : nothing}
      </div>
      ${info?.Description ? html`<p class="t-body muted desc">${info.Description}</p>` : nothing}
    </div>
    <div class="headactions">
      ${updating
        ? spinner(t("updatePlugin"), true)
        : html`<button type="button" class="iconbtn" id="detailUpdate" aria-label=${t("updatePlugin")} title=${t("updatePlugin")}
            @click=${() => runTask({ operation: "update", sdk: detail.name })}>${icon("update")}</button>`}
      <button type="button" class="iconbtn" id="detailMenu" aria-haspopup="menu" aria-expanded="false" aria-label=${t("actions")} title=${t("actions")}
        @click=${menu}>${icon("more-vert")}</button>
    </div>
  </div>`;
}

function addVersion(detail: DetailState) {
  const menu = (event: Event) =>
    openMenu(event.currentTarget as Element, [
      { id: "download", icon: "download", label: t("downloadVersionMenu"), onclick: () => download(detail) },
      { id: "link", icon: "link", label: t("linkLocalMenu"), onclick: () => linkLocal(detail) },
      { id: "by-name", icon: "terminal", label: t("installByName"), onclick: () => openInstallByName(detail) },
    ]);
  return html`<div class="split primary" id="addVersion">
    <button type="button" class="btn primary" id="addVersionButton" @click=${() => download(detail)}>${icon("add", "sm")}<span>${t("addVersion")}</span></button>
    <button type="button" class="btn primary" id="addVersionMore" aria-haspopup="menu" aria-expanded="false" aria-label=${t("moreAddVersion")}
      title=${t("moreAddVersion")} @click=${menu}>${icon("keyboard-arrow-down", "sm")}</button>
  </div>`;
}

function tabs(detail: DetailState, sdk: InstalledSdk | undefined) {
  const items: { tab: Tab; label: string; icon: string }[] = [
    { tab: "versions", label: tf("versionsTab", { n: sdk?.Versions.length ?? 0 }), icon: "deployed-code" },
  ];
  if (detail.profile) items.push({ tab: "options", label: t("optionsTab"), icon: "tune" });
  const choose = (tab: Tab) => {
    if (detail.tab === tab) return;
    detail.tab = tab;
    detail.tabChanged = true;
    update();
  };
  const shown: Tab = detail.tab === "options" && detail.profile ? "options" : "versions";
  return html`<div class="seg" id="detailTabs" role="tablist">${repeat(
    items,
    (item) => item.tab,
    (item) => html`<button type="button" role="tab" data-tab=${item.tab} aria-selected=${shown === item.tab} @click=${() => choose(item.tab)}>
      ${icon(item.icon, "sm")}<span>${item.label}</span></button>`,
  )}</div>`;
}

function versionRow(detail: DetailState, sdk: InstalledSdk, version: string) {
  const parts = detail.profile?.installed?.[version];
  const line = parts ? partsLine(parts, getLang()) : "";
  const target = linkedTarget(sdk, version);
  const current = isGlobal(sdk, version);
  const task = versionTask(state.tasks, state.environment, sdk.Name, version);
  const finding = versionFindings(sdk.Name, version)[0];
  const reinstall = async () => {
    // vfox removes the copy first: a download that fails leaves no version.
    const name = sdk.Name + "@" + version;
    if (await confirmDlg(tf("findingReinstallTitle", { name }), t("findingReinstallBody"), t("versionReinstall"), true)) {
      void runTask({ operation: "install", sdk: sdk.Name, version, reinstall: true });
    }
  };
  const menu = (event: Event) =>
    openMenu(event.currentTarget as Element, [
      ...(finding ? [{ icon: "health-and-safety", label: t("findingDetails"), onclick: () => openFinding(finding) }] : []),
      ...(canReinstall(sdk, version) ? [{ icon: "refresh", label: t("versionReinstall"), onclick: () => void reinstall() }] : []),
      { icon: "label", label: t("aliasSet"), onclick: () => openAliasSet(detail, version) },
      {
        icon: "delete",
        label: t("uninstall"),
        danger: true,
        onclick: async () => {
          if (await confirmDlg(t("uninstall"), version, t("uninstall"), true)) void runTask({ operation: "uninstall", sdk: sdk.Name, version });
        },
      },
    ]);
  return html`<div class="item version" data-version=${version}>
    <span class="grow">
      <span class="titleline">
        <code>${version}</code>
        ${versionTags(sdk, version, state.projects, detail.aliases).map((item) => tag(item.label, item.kind === "global"))}
        ${finding ? warningTag(finding.id === "sdk.drift" ? t("driftTag") : severityText(finding.severity)) : nothing}
      </span>
      ${line ? html`<span class="muted t-label">${line}</span>` : nothing}
      ${target ? html`<code class="path muted">${target}</code>` : nothing}
    </span>
    <span class="rowactions">
      ${task
        ? spinner(version, true)
        : current
          ? nothing
          : html`<button type="button" class="btn tonal" data-use=${version} @click=${() => runTask({ operation: "use", sdk: sdk.Name, version, scope: "global" })}>
              ${icon("check", "sm")}<span>${t("use")}</span></button>`}
      <button type="button" class="iconbtn sm" data-more-version=${version} aria-haspopup="menu" aria-expanded="false" aria-label=${t("actions")}
        title=${t("actions")} @click=${menu}>${icon("more-vert", "sm")}</button>
    </span>
  </div>`;
}

// The installs of the computer that a plugin finds, and those of other tools, which a plugin with no version offers to
// link.
function foundHere(detail: DetailState) {
  const looking = mayDetect(detail) && (detail.detection.status === "idle" || detail.detection.status === "loading");
  return html`<section class="group" id="foundHere">
    ${groupHeader(t("foundHere"), nothing, "h-found")}
    ${detectedList(detail, "detectedList")}
    ${looking ? nothing : html`<div class="row">${chooseFolderButton(detail, "foundChoose")}</div>`}
  </section>`;
}

function versionsTab(detail: DetailState, sdk: InstalledSdk | undefined) {
  if (!sdk && !state.inventory) return spinner();
  const versions = sdk?.Versions ?? [];
  if (!versions.length) {
    if (!detail.profileRead) return spinner();
    if (mayDetect(detail) || othersOf(detail).length) return foundHere(detail);
    return stateBlock({ icon: "download", title: t("noVersions") });
  }
  return html`<div class="list" id="versionList">${repeat(versions, (v) => v, (v) => versionRow(detail, sdk!, v))}</div>`;
}

/** The details of a plugin, or its versions to download. */
export function detailView(detail: DetailState) {
  if (state.route.page === "toolchain" && state.route.download) return downloadView(detail);
  const sdk = installedSdk(detail.name);
  const tab: Tab = detail.tab === "options" && detail.profile ? "options" : "versions";
  return html`<div class="detail" data-sdk-detail=${detail.name}>
    ${header(detail, sdk)} ${addVersion(detail)} ${tabs(detail, sdk)}
    <div id="detailBody">${keyed(
      tab,
      html`<div class=${detail.tabChanged ? "tabpane enter" : "tabpane"} role="tabpanel">${tab === "options" ? optionsTab(detail) : versionsTab(detail, sdk)}</div>`,
    )}</div>
  </div>`;
}
