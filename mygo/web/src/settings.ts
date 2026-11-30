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

// The settings: how other devices connect, the application on the computer, and
// the configuration of vfox.

import { html, nothing } from "lit-html";
import { live } from "lit-html/directives/live.js";
import { repeat } from "lit-html/directives/repeat.js";
import { api, confirmDlg, copyText, messageOf, showError, snack, type ConfigEntry, type Pairing, type WebState } from "./api";
import { refreshAll } from "./data";
import { environmentName } from "./environment-text";
import { chosenEnvironment } from "./environments";
import { setLang, systemLang, t, type Lang } from "./i18n";
import { openMenu } from "./overlay";
import { update } from "./render";
import { LOCAL } from "./scope";
import { vfoxConfig } from "./sdk-options";
import { state } from "./state";
import { icon, pageHeader, spinner } from "./ui";

/** The settings of the application that the page edits, and the drafts of the fields that are typed into. */
interface Fields {
  vfoxExecutable: string;
  environment: string;
  language: string;
  /** The port as it is typed, until it is set. */
  port: string | null;
}

const fields: Fields = { vfoxExecutable: "", environment: "", language: "system", port: null };
// Whether the settings are to be read again, for a change of them or of the environment.
let stale = true;

/** Has the page read the settings again, once it shows them. */
export function settingsChanged(): void {
  stale = true;
}

/** Forgets the settings of an environment that is shown no longer. */
export function forgetSettings(): void {
  fields.vfoxExecutable = "";
  fields.environment = "";
  stale = true;
}

async function loadSettings(): Promise<void> {
  // The executable and the variables of another environment than the computer are its own.
  const environment = state.environment;
  try {
    const settings = (await api("/api/settings")) as { vfoxExecutable?: string; language?: string; extraEnvironment?: Record<string, string> };
    if (environment !== state.environment) return;
    // A field that is being typed into keeps what it has.
    const focused = document.activeElement?.id;
    if (focused !== "setVfox") fields.vfoxExecutable = settings.vfoxExecutable || "";
    fields.language = settings.language || "system";
    if (focused !== "setEnv") {
      fields.environment = Object.entries(settings.extraEnvironment || {})
        .map(([k, v]) => k + "=" + v)
        .join("\n");
    }
    update();
  } catch {
    /* the fields keep what they had */
  }
}

export function loadWeb(): void {
  api("/api/web")
    .then((web: WebState) => {
      state.web = web;
      update();
    })
    .catch(() => {
      /* the card keeps what it had */
    });
}

/** Reads what the page of the settings shows and is out of date. */
export function reconcileSettings(): void {
  if (!stale) return;
  stale = false;
  void loadSettings();
  loadWeb();
}

async function save(body: Record<string, unknown>): Promise<void> {
  try {
    await api("/api/settings", { method: "PUT", body: JSON.stringify(body) });
  } catch (error) {
    showError(messageOf(error));
  }
  stale = true;
  void refreshAll();
}

/** The lines `KEY=value` of the field of the variables. */
export function parseEnvironment(text: string): Record<string, string> {
  const variables: Record<string, string> = {};
  for (const line of text.split("\n")) {
    const i = line.indexOf("=");
    if (i > 0) variables[line.slice(0, i).trim()] = line.slice(i + 1);
  }
  return variables;
}

// ---- connections ----

interface WebRow {
  icon: string;
  title: string;
  control: unknown;
  help?: string;
}

function webRow(row: WebRow) {
  return html`<div class="rowitem">
    <span class="icon-tile">${icon(row.icon)}</span>
    <span class="grow"><span class="t-title-m">${row.title}</span>${row.help ? html`<span class="muted t-body">${row.help}</span>` : nothing}</span>
    ${row.control}
  </div>`;
}

const webSwitch = (id: string, on: boolean, title: string, toggle: () => void) =>
  html`<button type="button" class="switch" role="switch" id=${id} aria-checked=${on} aria-label=${title} @click=${toggle}></button>`;

export async function putWeb(change: Record<string, unknown>): Promise<void> {
  try {
    state.web = (await api("/api/web", { method: "PUT", body: JSON.stringify(change) })) as WebState;
  } catch (error) {
    showError(messageOf(error));
  }
  update();
}

async function toggleRemote(web: WebState): Promise<void> {
  if (!web.remote && !(await confirmDlg(t("webRemoteTitle"), t("webRemoteBody"), t("webRemoteOk"), false))) return;
  state.pairing = null;
  await putWeb({ remote: !web.remote });
}

async function quit(): Promise<void> {
  if (!(await confirmDlg(t("webQuitTitle"), t("webQuitBody"), t("webQuitBtn"), true))) return;
  try {
    await api("/api/quit", { method: "POST" });
    snack(t("webQuitting"));
  } catch (error) {
    showError(messageOf(error));
  }
}

function webRows(web: WebState) {
  const port = html`<input id="webPort" type="number" min="1024" max="65535" .value=${live(fields.port ?? String(web.port))} aria-label=${t("webPort")}
    @input=${(event: Event) => (fields.port = (event.target as HTMLInputElement).value)}
    @change=${(event: Event) => {
      fields.port = null;
      void putWeb({ port: parseInt((event.target as HTMLInputElement).value, 10) || 0 });
    }}>`;
  const pair = html`<button type="button" class="btn tonal" id="webPair" @click=${() => showPairing("")}>${t("pairShowCode")}</button>`;
  return html`${webRow({
      icon: "devices",
      title: t("webRemote"),
      control: webSwitch("webRemote", web.remote, t("webRemote"), () => toggleRemote(web)),
    })}
    ${web.remote
      ? html`${webRow({ icon: "tune", title: t("webPort"), control: port, help: t("webPortHelp") })}
          ${web.error
            ? html`<div class="rowitem"><span class="bad t-label">${t("webError").replace("{error}", () => web.error!)}</span></div>`
            : web.listening
              ? // The code is the pairing: the link and the fingerprint are for whoever wants to check them, and stay folded away.
                webRow({ icon: "hub", title: t("webPairBtn"), control: pair })
              : nothing}`
      : nothing}
    ${webRow({
      icon: "eco",
      title: t("webLight"),
      control: webSwitch("webLight", web.lightweight, t("webLight"), () => putWeb({ lightweight: !web.lightweight })),
      help: t("webLightHelp"),
    })}
    ${webRow({
      icon: "power",
      title: t("webQuit"),
      control: html`<button type="button" class="btn danger" id="webQuit" @click=${quit}>${t("webQuitBtn")}</button>`,
    })}`;
}

export async function showPairing(host: string): Promise<void> {
  try {
    const web = state.web;
    const pairing = (await api("/api/web/pairing", { method: "POST", body: JSON.stringify({ host }) })) as Pairing;
    pairing.host = host || (web && (web.publicAddress || web.addresses[0])) || "";
    state.pairing = pairing;
  } catch (error) {
    state.pairing = null;
    showError(messageOf(error));
  }
  update();
}

/** The code that pairs a phone, as an image: an SVG in a data address, which runs nothing. */
export function codeAddress(svg: string): string {
  return "data:image/svg+xml;charset=utf-8," + encodeURIComponent(svg);
}

function pairBox() {
  const pairing = state.pairing;
  const web = state.web;
  if (!pairing || !web || !web.listening) return html`<div class="pairbox" id="pairBox" hidden></div>`;
  // The addresses a phone may reach, the public one first: the same link with
  // another address, and the same code.
  const choices: { value: string; label: string }[] = [];
  if (web.publicAddress) choices.push({ value: web.publicAddress, label: web.publicAddress.replace(/^https?:\/\//, "") });
  web.addresses.forEach((a) => choices.push({ value: a, label: a }));
  return html`<div class="pairbox" id="pairBox">
    <div class="qr"><img src=${codeAddress(pairing.svg)} alt=${t("pairScan")}></div>
    <div class="muted t-label">${t("pairScan")}</div>
    ${choices.length > 1
      ? html`<div class="seg" id="pairHosts" role="group" aria-label=${t("address")}>${repeat(
          choices,
          (c) => c.value,
          (c) => html`<button type="button" data-host=${c.value} aria-pressed=${c.value === pairing.host} @click=${() => showPairing(c.value)}>${c.label}</button>`,
        )}</div>`
      : nothing}
    <div class="row">
      <button type="button" class="btn text" id="pairCopy" @click=${() => copyText(pairing.url)}>${t("webCopyLink")}</button>
      <button type="button" class="btn text" id="pairClose" @click=${() => {
        state.pairing = null;
        update();
      }}>${t("close")}</button>
    </div>
    <details class="tech">
      <summary>${t("pairDetails")}</summary>
      <code>${pairing.url}</code>
      <p class="muted t-label">${t("webFingerprint")}</p>
      <code>${web.fingerprint}</code>
    </details>
  </div>`;
}

// ---- the application ----

export function setPageLang(mode: string): void {
  state.langMode = mode;
  setLang(mode === "system" ? systemLang() : (mode as Lang));
  try {
    localStorage.setItem("vfox-plus-lang", mode);
  } catch {
    /* private mode */
  }
}

function applicationLanguage(language: string): void {
  fields.language = language;
  update();
  void api("/api/settings", { method: "PUT", body: JSON.stringify({ language }) })
    .catch((error: unknown) => showError(messageOf(error)))
    .finally(() => {
      stale = true;
      update();
    });
}

function segment(id: string, label: string, choices: [string, string][], chosen: string, choose: (value: string) => void) {
  return html`<div class="seg" id=${id} role="group" aria-labelledby=${label}>${choices.map(
    ([value, text]) => html`<button type="button" data-l=${value} aria-pressed=${chosen === value} @click=${() => choose(value)}>${text}</button>`,
  )}</div>`;
}

// ---- the configuration of vfox ----

async function editConfig(entry: ConfigEntry): Promise<void> {
  const value = prompt(entry.Key, entry.Value);
  if (value != null) await vfoxConfig(entry.Key, value);
}

function configList() {
  const section = state.inventory?.config;
  if (!section || (section.loading && !section.value && !section.error)) return spinner();
  if (section.error && !section.value?.length) return html`<p class="bad">${section.error}</p>`;
  return repeat(
    section.value ?? [],
    (c) => c.Key,
    (c) => html`<div class="confrow" data-config=${c.Key}>
      <span class="grow"><code>${c.Key}</code><span class="muted">${c.Value || t("empty")}</span>${c.List
        ? html`<span class="muted">${t("configListReadOnly")}</span>`
        : nothing}</span>
      <button type="button" class="iconbtn sm" data-more=${c.Key} aria-haspopup="menu" aria-expanded="false" aria-label=${t("actions")} title=${t("actions")}
        @click=${(event: Event) =>
          openMenu(event.currentTarget as Element, [
            // vfox cannot set a list with `vfox config`: it is reset only.
            ...(c.List ? [] : [{ icon: "tune", label: t("edit"), onclick: () => void editConfig(c) }]),
            { icon: "history", label: t("reset"), danger: true, onclick: () => void vfoxConfig(c.Key, null) },
          ])}>${icon("more-vert", "sm")}</button>
    </div>`,
  );
}

export function settingsPage() {
  // The labels of the settings that are of the environment name it, when it is not the computer.
  const of = state.environment === LOCAL ? "" : " · " + environmentName(chosenEnvironment());
  return html`${pageHeader({ title: t("settings") })}
    <h2 class="sectionlabel" id="h-web">${t("webH")}</h2>
    <div class="pane" id="webCard">
      <div class="list" id="webList">${state.web ? webRows(state.web) : spinner()}</div>
      ${pairBox()}
    </div>
    <h2 class="sectionlabel" id="h-gui">${t("app")}</h2>
    <div class="pane">
      <div class="rowitem">
        <span class="icon-tile">${icon("terminal")}</span>
        <span class="grow">
          <label class="t-title-m" id="l-vfox" for="setVfox">${t("vfoxExecutable") + of}</label>
          <input id="setVfox" class="mono" size="30" .value=${live(fields.vfoxExecutable)} @input=${(event: Event) => (fields.vfoxExecutable = (event.target as HTMLInputElement).value)}>
        </span>
        <button type="button" id="saveVfox" class="btn tonal" @click=${() => save({ vfoxExecutable: fields.vfoxExecutable.trim() })}>${t("save")}</button>
      </div>
      <div class="rowitem">
        <span class="icon-tile">${icon("translate")}</span>
        <div class="grow stack">
          <span class="t-title-m" id="l-lang">${t("applicationLanguage")}</span>
          ${segment("langSeg", "l-lang", [["system", t("langSystem")], ["english", "English"], ["simplifiedChinese", "简体中文"]], fields.language, applicationLanguage)}
        </div>
      </div>
      <div class="rowitem">
        <span class="icon-tile">${icon("language")}</span>
        <div class="grow stack">
          <span class="t-title-m" id="l-pageLang">${t("pageLang")}</span>
          ${segment("pageLangSeg", "l-pageLang", [["system", t("langSystem")], ["en", "English"], ["zh", "简体中文"]], state.langMode, (value) => {
            setPageLang(value);
            update();
            void refreshAll();
          })}
        </div>
      </div>
      <div class="rowitem col">
        <span class="row"><span class="icon-tile">${icon("data-object")}</span><label class="t-title-m" id="l-env" for="setEnv">${t("extraEnv") + of}</label></span>
        <textarea id="setEnv" rows="3" placeholder="KEY=value" .value=${live(fields.environment)}
          @input=${(event: Event) => (fields.environment = (event.target as HTMLTextAreaElement).value)}></textarea>
        <div><button type="button" id="saveEnv" class="btn tonal" @click=${() => save({ extraEnvironment: parseEnvironment(fields.environment) })}>${t("save")}</button></div>
      </div>
    </div>
    <h2 class="sectionlabel" id="h-config">${t("config")}</h2>
    <div class="pane"><div class="list" id="configList">${configList()}</div></div>`;
}
