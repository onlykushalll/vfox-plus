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

// The dialogs of a plugin: the installation by name, the link of an SDK that is
// on the computer already, detected or in a folder, the naming of an alias, the
// choice of what a search lists, and a variable of the plugin.

import { html, nothing } from "lit-html";
import { live } from "lit-html/directives/live.js";
import { repeat } from "lit-html/directives/repeat.js";
import { api, confirmDlg, messageOf, showError, snack, type Detected, type RunRequest, type Variable } from "./api";
import { txt } from "./dom";
import { getLang, t, tf } from "./i18n";
import { openSheet } from "./overlay";
import { needsConfirmation } from "./plugin-profile";
import { update } from "./render";
import { navigate } from "./router";
import { detect, installedSdk, readVersions, type DetailState } from "./sdk-data";
import { state } from "./state";
import { runTask } from "./tasks";
import { chip, icon, spinner, stateBlock, tag } from "./ui";
import { versionTask } from "./version-model";

/** A name that vfox takes as a version, or as the alias of one: no spaces and no @, and no dash in front. */
export function validSpec(value: string): boolean {
  return !!value && !value.startsWith("-") && !/[\s@]/.test(value);
}

// A switch in a sheet, like the ones of the options: its label, and a button that has the role of a switch.
function switchRow(id: string, label: string, on: boolean, toggle: () => void) {
  return html`<div class="row switchrow">
    <span>${label}</span>
    <button type="button" class="switch" role="switch" id=${id} aria-checked=${on} aria-label=${label} @click=${toggle}></button>
  </div>`;
}

const input = (event: Event) => (event.target as HTMLInputElement).value;

export function openInstallByName(detail: DetailState, initial = ""): void {
  let value = initial;
  let problem = "";
  let use = false;
  openSheet({
    title: () => tf("installNameTitle", { name: detail.name }),
    icon: "terminal",
    body: (close) => {
      const profile = detail.profile;
      const guide = profile && (profile.guide.en || profile.guide.zh) ? txt(profile.guide, getLang()) : "";
      const shorthand = profile?.shorthands.find((x) => x.name === value.trim());
      const type = (text: string) => {
        value = text;
        problem = "";
        update();
      };
      const submit = (event: Event) => {
        event.preventDefault();
        const name = value.trim();
        problem = !name ? t("nameRequired") : !validSpec(name) ? t("nameInvalid") : "";
        if (problem) {
          update();
          return;
        }
        close();
        void queueAndShow({ operation: "install", sdk: detail.name, version: name, use });
      };
      return html`<form @submit=${submit} novalidate>
        <div class="field">
          <label for="nameIn">${t("versionName")}</label>
          <input id="nameIn" class="mono" data-autofocus autocomplete="off" autocapitalize="off" spellcheck="false" .value=${live(value)}
            aria-describedby="nameHelp" @input=${(event: Event) => type(input(event))}>
          <div class=${problem ? "t-label bad" : "muted t-label"} id="nameHelp">${problem || guide}</div>
        </div>
        ${profile?.shorthands.length
          ? html`<div class="muted t-label chiplabel">${t("namesToTry")}</div>
              <div class="row chips" id="nameChips">${repeat(
                profile.shorthands,
                (x) => x.name,
                (x) => chip({ label: x.name, pressed: x.name === value.trim(), name: x.name, onClick: () => type(x.name) }),
              )}</div>
              <div class="t-body" id="nameMeaning">${shorthand ? txt(shorthand.meaning, getLang()) : ""}</div>`
          : nothing}
        ${switchRow("nameUse", t("installUseAfter"), use, () => {
          use = !use;
          update();
        })}
        <div class="actions">
          <button type="button" class="btn text" id="nameCancel" @click=${close}>${t("cancel")}</button>
          <button type="submit" class="btn primary" id="nameOk">${icon("download", "sm")}<span>${t("install")}</span></button>
        </div>
      </form>`;
    },
  });
}

// Queues the task of a dialog and shows the list of the tasks, once the application took it.
async function queueAndShow(request: RunRequest): Promise<void> {
  if (await runTask(request)) navigate({ page: "tasks" });
}

// Why a name of a version, or of its alias, is refused; nothing for one that vfox takes.
const nameProblem = (value: string) => (!value ? t("nameRequired") : !validSpec(value) ? t("nameInvalid") : "");

// What says under a field why it is refused.
const refusal = (id: string, problem: string) => (problem ? html`<div class="t-label bad" id=${id}>${problem}</div>` : nothing);

/** What the dialog that links a directory starts with, why it opened, and whether the page stays once it links. */
export interface LinkStart {
  version?: string;
  path?: string;
  problem?: string;
  stay?: boolean;
}

/** The dialog that links a directory of the computer as a version of the plugin called name. */
export function openLinkManual(name: string, start: LinkStart = {}): void {
  let version = start.version ?? "";
  let folder = start.path ?? "";
  let force = false;
  let versionProblem = start.problem ?? "";
  let folderProblem = "";
  openSheet({
    title: () => tf("linkPathTitle", { name }),
    icon: "link",
    body: (close) => {
      const submit = (event: Event) => {
        event.preventDefault();
        versionProblem = nameProblem(version.trim());
        folderProblem = folder.trim() ? "" : t("nameRequired");
        if (versionProblem || folderProblem) {
          update();
          return;
        }
        close();
        const request = { operation: "link", sdk: name, version: version.trim(), path: folder.trim(), force };
        void (start.stay ? runTask(request) : queueAndShow(request));
      };
      return html`<form @submit=${submit} novalidate>
        <div class="field">
          <label for="linkVer">${t("linkVersionField")}</label>
          <input id="linkVer" class="mono" data-autofocus autocomplete="off" autocapitalize="off" spellcheck="false" placeholder="system"
            aria-describedby="linkVerProblem" .value=${live(version)} @input=${(event: Event) => {
              version = input(event);
              versionProblem = "";
              update();
            }}>
          ${refusal("linkVerProblem", versionProblem)}
        </div>
        <div class="field">
          <label for="linkPath">${t("linkPathField")}</label>
          <input id="linkPath" class="mono" autocomplete="off" autocapitalize="off" spellcheck="false" aria-describedby="linkPathHelp"
            .value=${live(folder)} @input=${(event: Event) => {
              folder = input(event);
              folderProblem = "";
              update();
            }}>
          <div class=${folderProblem ? "t-label bad" : "muted t-label"} id="linkPathHelp">${folderProblem || t("linkPathHelp")}</div>
        </div>
        ${switchRow("linkForce", t("linkForce"), force, () => {
          force = !force;
          update();
        })}
        <div class="actions">
          <button type="button" class="btn text" id="linkCancel" @click=${close}>${t("cancel")}</button>
          <button type="submit" class="btn primary" id="linkOk">${icon("link", "sm")}<span>${t("linkConfirm")}</span></button>
        </div>
      </form>`;
    },
  });
}

function detectedRow(detail: DetailState, found: Detected, linked: () => void) {
  const task = versionTask(state.tasks, state.environment, detail.name, found.version);
  const link = () => {
    void runTask({ operation: "link", sdk: detail.name, version: found.version, path: found.path });
    linked();
  };
  return html`<div class="item detected">
    <span class="grow">
      <code>${found.version}</code>
      <code class="path muted">${found.path}</code>
      ${found.note ? html`<span class="muted t-label">${found.note}</span>` : nothing}
    </span>
    ${task
      ? spinner(found.version, true)
      : html`<button type="button" class="btn tonal" data-link=${found.version} @click=${link}>${t("link")}</button>`}
  </div>`;
}

/** What detection found: the installs, each with the button that links it, that it looks, or that there are none. */
export function detectedList(detail: DetailState, id: string, linked: () => void = () => {}) {
  const detection = detail.detection;
  if (detection.status === "idle" || (detection.status === "loading" && !detection.found.length)) {
    return html`<div class="list"><div class="item detecting">${spinner(t("detecting"), true)}<span class="grow muted">${t("detecting")}</span></div></div>`;
  }
  if (detection.status === "error") return html`<p class="bad t-body">${detection.error}</p>`;
  if (detection.status === "unsupported") return html`<div class="list"><div class="item"><span class="grow muted">${t("systemCannotLook")}</span></div></div>`;
  if (!detection.found.length) return html`<div class="list"><div class="item"><span class="grow muted">${t("nothingFound")}</span></div></div>`;
  return html`<div class="list" id=${id}>${repeat(
    detection.found,
    (found) => found.version + "\n" + found.path,
    (found) => detectedRow(detail, found, linked),
  )}</div>`;
}

/** The button that links a folder that is chosen, by its path. */
export const chooseFolderButton = (detail: DetailState, id: string) =>
  html`<button type="button" class="btn text" id=${id} @click=${() => openLinkManual(detail.name)}>${icon("folder", "sm")}<span>${t("chooseFolder")}</span></button>`;

/** The dialog that links an install of the computer: what detection finds, or a folder that is chosen. */
export function openLinkDetected(detail: DetailState): void {
  detail.linking = true;
  openSheet({
    title: () => t("linkLocalTitle"),
    icon: "travel-explore",
    onClose: () => (detail.linking = false),
    body: (close) => html`${detectedList(detail, "linkList", close)}
      <div class="actions">
        ${chooseFolderButton(detail, "linkChoose")}
        <button type="button" class="btn text" data-autofocus @click=${close}>${t("close")}</button>
      </div>`,
  });
  // It looks again each time that the dialog opens.
  void detect(detail);
}

export function openAliasSet(detail: DetailState, initialVersion = ""): void {
  const sdk = installedSdk(detail.name);
  let alias = "";
  let version = initialVersion || (sdk?.HasCurrent ? sdk.Current : (sdk?.Versions?.[0] ?? ""));
  let aliasProblem = "";
  let versionProblem = "";
  openSheet({
    title: () => t("aliasSet"),
    icon: "label",
    body: (close) => {
      const submit = (event: Event) => {
        event.preventDefault();
        aliasProblem = nameProblem(alias.trim());
        versionProblem = nameProblem(version.trim());
        if (aliasProblem || versionProblem) {
          update();
          return;
        }
        close();
        void runTask({ operation: "aliasSet", sdk: detail.name, alias: alias.trim(), version: version.trim() });
      };
      return html`<form @submit=${submit} novalidate>
        <div class="field">
          <label for="aliasIn">${t("aliasField")}</label>
          <input id="aliasIn" class="mono" data-autofocus autocomplete="off" autocapitalize="off" spellcheck="false" placeholder="lts"
            aria-describedby="aliasInProblem" .value=${live(alias)} @input=${(event: Event) => {
              alias = input(event);
              aliasProblem = "";
              update();
            }}>
          ${refusal("aliasInProblem", aliasProblem)}
        </div>
        <div class="field">
          <label for="aliasVer">${t("linkVersionField")}</label>
          <input id="aliasVer" class="mono" autocomplete="off" autocapitalize="off" spellcheck="false" placeholder="system"
            aria-describedby="aliasVerProblem" .value=${live(version)} @input=${(event: Event) => {
              version = input(event);
              versionProblem = "";
              update();
            }}>
          ${refusal("aliasVerProblem", versionProblem)}
        </div>
        <div class="actions">
          <button type="button" class="btn text" id="aliasCancel" @click=${close}>${t("cancel")}</button>
          <button type="submit" class="btn primary" id="aliasOk">${icon("add", "sm")}<span>${t("aliasSet")}</span></button>
        </div>
      </form>`;
    },
  });
}

/** The dialog of the choices of what a search lists, such as the distributions of Java. */
export function openChooser(detail: DetailState): void {
  const search = detail.profile?.search;
  if (!search) return;
  let query = "";
  openSheet({
    title: () => txt(search.label, getLang()),
    icon: "hub",
    body: (close) => {
      const current = detail.search || search.default;
      const q = query.trim().toLowerCase();
      const matches = search.choices.filter(
        (c) => !q || [c.value, ...(c.aliases || []), c.name.en, c.name.zh, c.maker.en, c.maker.zh].some((x) => (x || "").toLowerCase().includes(q)),
      );
      const choose = async (value: string) => {
        close();
        try {
          const answer = (await api("/api/sdks/" + encodeURIComponent(detail.name) + "/search", {
            method: "PUT",
            body: JSON.stringify({ value }),
          })) as { value: string };
          search.current = answer.value;
        } catch (error) {
          showError(messageOf(error));
          return;
        }
        if (state.detail !== detail) return;
        detail.search = search.current === search.default ? "" : search.current;
        void readVersions(detail);
      };
      return html`<div class="search">
          ${icon("search", "sm muted")}
          <input id="chQuery" data-autofocus aria-label=${t("chooseHint")} placeholder=${t("chooseHint")} .value=${live(query)}
            @input=${(event: Event) => {
              query = input(event);
              update();
            }}>
        </div>
        ${matches.length
          ? html`<div class="list choices" id="chList">${repeat(
              matches,
              (c) => c.value,
              (c) => html`<button type="button" class="item" data-v=${c.value} aria-current=${c.value === current} @click=${() => choose(c.value)}>
                <span class="lead">${c.value === current ? icon("check") : nothing}</span>
                <span class="grow"><b>${txt(c.name, getLang())}</b><span class="muted t-label">${[txt(c.maker, getLang()), c.value].filter(Boolean).join(" · ")}</span></span>
                ${c.value === search.default ? tag(t("default")) : nothing}
              </button>`,
            )}</div>`
          : stateBlock({ icon: "search-off", title: t("chooseEmpty") })}
        <div class="actions"><button type="button" class="btn text" id="chClose" @click=${close}>${t("close")}</button></div>`;
    },
  });
}

/** Sets a variable of the plugin, or takes it away with an empty value, and shows the options with it. */
export async function setVariable(detail: DetailState, variable: Variable, value: string): Promise<void> {
  const answer = (await api("/api/sdks/" + encodeURIComponent(detail.name) + "/variables", {
    method: "PUT",
    body: JSON.stringify({ key: variable.key, value: value.trim() }),
  })) as { value: string };
  variable.value = answer.value || "";
  snack(t("saved"));
  update();
}

/** Asks before a value from a profile that the application did not ship is set. */
export function confirmValue(variable: Variable, value: string): Promise<boolean> {
  const body = tf("variableConfirmBody", { key: variable.key, value: value.trim() });
  return confirmDlg(t("variableConfirmTitle"), body, t("variableConfirmAction"), false);
}

export function openVariable(detail: DetailState, variable: Variable): void {
  const typed = variable.kind === "url" || variable.kind === "text";
  let value = variable.value || "";
  let problem = "";
  openSheet({
    title: () => txt(variable.label, getLang()),
    icon: "tune",
    body: (close) => {
      const choose = (next: string) => {
        value = next;
        problem = "";
        update();
      };
      const submit = async (event: Event) => {
        event.preventDefault();
        const chosen = value.trim();
        // The question takes the place of the sheet.
        if (needsConfirmation(variable, chosen)) {
          close();
          try {
            if (await confirmValue(variable, chosen)) await setVariable(detail, variable, chosen);
          } catch (error) {
            showError(messageOf(error));
          }
          return;
        }
        try {
          await setVariable(detail, variable, chosen);
          close();
        } catch (error) {
          problem = messageOf(error);
          update();
        }
      };
      return html`<form @submit=${submit} novalidate>
        <p class="muted t-body">${txt(variable.help, getLang())}</p>
        <p class="muted t-label"><code>${variable.key}</code></p>
        ${typed
          ? html`<div class="field">
              <label for="varIn">${t(variable.kind === "url" ? "address" : "variableValue")}</label>
              <input id="varIn" class="mono" data-autofocus autocomplete="off" autocapitalize="off" spellcheck="false"
                placeholder=${variable.example || ""} aria-describedby="varHelp" .value=${live(value)}
                @input=${(event: Event) => choose(input(event))}>
            </div>`
          : nothing}
        <div class="t-label bad" id="varHelp" role="status">${problem}</div>
        <div class="muted t-label chiplabel">${t("quickPicks")}</div>
        <div class="row chips" id="varChips">
          ${chip({ label: t("defaultOption"), pressed: value.trim() === "", data: "", onClick: () => choose("") })}
          ${repeat(
            variable.presets,
            (x) => x.value,
            (x) => chip({ label: txt(x.name, getLang()), pressed: value.trim() === x.value, data: x.value, onClick: () => choose(x.value) }),
          )}
        </div>
        <div class="actions">
          <button type="button" class="btn text" id="varCancel" @click=${close}>${t("cancel")}</button>
          <button type="submit" class="btn primary" id="varOk">${t("save")}</button>
        </div>
      </form>`;
    },
  });
}
