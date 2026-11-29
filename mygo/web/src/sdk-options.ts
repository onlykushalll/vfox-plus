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

// The options of a plugin that has a profile: its variables, the version files,
// its aliases, and what its profile says about it.

import { html, nothing } from "lit-html";
import { repeat } from "lit-html/directives/repeat.js";
import { api, messageOf, openExternal, showError, type Profile, type Variable } from "./api";
import { txt } from "./dom";
import { loadInventory } from "./data";
import { getLang, t } from "./i18n";
import { needsConfirmation } from "./plugin-profile";
import type { DetailState } from "./sdk-data";
import { confirmValue, openAliasSet, openVariable, setVariable } from "./sdk-dialogs";
import { state } from "./state";
import { runTask } from "./tasks";
import { groupHeader, icon, spinner, tag } from "./ui";

function configValue(key: string): string {
  return state.inventory?.config?.value?.find((x) => x.Key === key)?.Value ?? "";
}

/** Sets a key of the configuration of vfox, or takes it back to its default with null. */
export async function vfoxConfig(key: string, value: string | null): Promise<void> {
  try {
    if (value == null) await api("/api/config?key=" + encodeURIComponent(key), { method: "DELETE" });
    else await api("/api/config", { method: "PUT", body: JSON.stringify({ key, value }) });
  } catch (error) {
    showError(messageOf(error));
  }
  await loadInventory();
}

async function toggle(detail: DetailState, variable: Variable): Promise<void> {
  const next = variable.value === variable.on ? variable.off || "" : variable.on || "";
  try {
    if (needsConfirmation(variable, next) && !(await confirmValue(variable, next))) return;
    await setVariable(detail, variable, next);
  } catch (error) {
    showError(messageOf(error));
  }
}

function variableRow(detail: DetailState, variable: Variable) {
  const preset = (variable.presets || []).find((x) => x.value === variable.value);
  const value = variable.value ? (preset ? txt(preset.name, getLang()) + " · " : "") + variable.value : t("unset");
  const label = txt(variable.label, getLang());
  return html`<div class="item">
    <span class="grow">
      <span class="titleline"><b>${label}</b>${variable.advanced ? tag(t("advanced")) : nothing}</span>
      <code class="muted key">${variable.key}</code>
      <span class="muted t-label">${value}</span>
    </span>
    ${variable.kind === "toggle"
      ? html`<button type="button" class="switch" role="switch" data-toggle=${variable.key} aria-checked=${variable.value === variable.on}
          aria-label=${label} @click=${() => toggle(detail, variable)}></button>`
      : html`<button type="button" class="btn tonal" data-var=${variable.key} @click=${() => openVariable(detail, variable)}>${t("change")}</button>`}
  </div>`;
}

// The version files: the switch names them, and the choice of the version is there where the plugin has one.
function versionFiles(profile: Profile) {
  if (!profile.legacyFiles.length) return nothing;
  const enabled = configValue("legacyVersionFile.enable") === "true";
  const strategy = configValue("legacyVersionFile.strategy");
  const strategies: [string, string][] = [
    ["specified", t("strategySpecified")],
    ["installed", t("strategyInstalled")],
    ["available", t("strategyAvailable")],
  ];
  return html`${groupHeader(t("legacyTitle"), nothing, "legacyHead")}
    <div class="list">
      <div class="item">
        <span class="grow"><b>${t("legacyEnable")}</b><span class="tags">${profile.legacyFiles.map((file) => tag(file))}</span></span>
        <button type="button" class="switch" role="switch" id="legacySwitch" aria-checked=${enabled} aria-label=${t("legacyEnable")}
          @click=${() => vfoxConfig("legacyVersionFile.enable", enabled ? "false" : "true")}></button>
      </div>
      ${profile.legacyStrategy
        ? html`<div class="item">
            <div class="grow stack">
              <b id="legacyStrategyLabel">${t("legacyStrategy")}</b>
              <div class="seg" id="legacyStrategy" role="group" aria-labelledby="legacyStrategyLabel">${strategies.map(
                ([value, label]) => html`<button type="button" data-s=${value} aria-pressed=${strategy === value}
                  @click=${() => vfoxConfig("legacyVersionFile.strategy", value)}>${label}</button>`,
              )}</div>
            </div>
          </div>`
        : nothing}
    </div>`;
}

function aliases(detail: DetailState) {
  return html`${groupHeader(t("aliasTitle"), nothing, "aliasHead")}
    <div class="list" id="aliasList">
      ${!detail.aliasesRead
        ? html`<div class="item">${spinner(t("loading"), true)}</div>`
        : detail.aliasesError
          ? html`<div class="item"><span class="grow bad">${detail.aliasesError}</span></div>`
          : html`${repeat(
              detail.aliases,
              (a) => a.alias,
              (a) => html`<div class="item">
                <span class="grow"><code>${a.alias}</code><span class="muted t-label">${a.target}</span></span>
                <button type="button" class="btn text" data-unalias=${a.alias}
                  @click=${() => runTask({ operation: "aliasUnset", sdk: detail.name, alias: a.alias })}>${t("aliasUnset")}</button>
              </div>`,
            )}
            <div class="item"><span class="grow"></span>
              <button type="button" class="btn tonal" id="aliasAdd" @click=${() => openAliasSet(detail)}>${icon("add", "sm")}<span>${t("aliasSet")}</span></button>
            </div>`}
    </div>`;
}

export function optionsTab(detail: DetailState) {
  const profile = detail.profile;
  if (!profile) return nothing;
  return html`${profile.variables.length
      ? html`${groupHeader(t("pluginVariables"))}
          <div class="list">${repeat(profile.variables, (v) => v.key, (v) => variableRow(detail, v))}</div>`
      : nothing}
    ${versionFiles(profile)} ${aliases(detail)}
    ${profile.tips.length
      ? html`${groupHeader(t("tips"))}
          <div class="list">${profile.tips.map((tip) => html`<div class="item"><span class="grow">${txt(tip, getLang())}</span></div>`)}</div>`
      : nothing}
    ${profile.docs.length
      ? html`${groupHeader(t("docs"))}
          <div class="list">${profile.docs.map((doc) => {
            const url = txt(doc.url, getLang());
            return html`<button type="button" class="item" data-doc=${url} @click=${() => openExternal(url)}>
              <span class="grow">${txt(doc.title, getLang())}</span>${icon("open-in-new", "sm muted")}
            </button>`;
          })}</div>`
      : nothing}`;
}
