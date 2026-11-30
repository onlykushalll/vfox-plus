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

import type { VersionAlias } from "./dom";
import { t } from "./i18n";
import { webAddress } from "./links";
import { scopedPath } from "./scope";
import { state } from "./state";

// Typed shapes of the JSON the application serves. Only the fields the page
// reads are listed; the server may send more.
export interface InstalledSdk {
  Name: string;
  Versions: string[];
  HasCurrent: boolean;
  Current: string;
  /** What vfox says of versions besides their names, by name; left out when there is nothing. */
  Marks?: Record<string, VersionMarks>;
}

/** What `vfox list` says of an installed version besides its name. */
export interface VersionMarks {
  /** The directory that a linked version points to. */
  LinkedTo?: string;
  /** The version that a copy under another name holds. */
  CopyOf?: string;
  /** The aliases that stand for the version. */
  Aliases?: string[];
}

/** A version that a project asks for, and how vfox answers it (see the API of projects). */
export interface ProjectTool {
  sdk: string;
  required: string;
  /** The version that vfox puts in effect in the project, left out when it cannot. */
  current?: string;
  /** Whether the plugin is added. */
  plugin: boolean;
  /** Installed versions that could stand for a required version that vfox cannot use. */
  candidates?: string[];
}

export interface Project {
  path: string;
  name: string;
  /** "container" for the project of a development container. */
  source: "added" | "container";
  loading: boolean;
  error?: string;
  /** Whether it has a .vfox.toml. */
  file: boolean;
  tools: ProjectTool[];
  /** How many tools vfox cannot put in effect. */
  missing: number;
}

export interface Projects {
  projects: Project[];
  /** Folders that the computer suggests to add. */
  suggestions: string[];
}

/** An SDK on the computer that a plugin found and vfox can link. */
export interface Detected {
  version: string;
  path: string;
  note?: string;
}

export interface Finding {
  id: string;
  severity: string;
  sdk: string;
  version: string;
  message: string;
  /** Facts that the check found: for sdk.drift each fact that changed, as `<was> -> <now>`. */
  detail?: Record<string, string>;
  hints?: string[] | null;
  fix?: string[] | null;
  /** What the application can do: none, reinstall, adopt, unlink, install, addPlugin or unsetAlias. */
  action: string;
  /** The alias that unsetAlias removes. */
  alias?: string;
  /** Whether the person told vfox to ignore it (diagnostics.ignore). */
  ignored?: boolean;
}

/** What is known of the SDKs of one added plugin besides those that vfox installed (see the API of the system). */
export interface PluginDetection {
  plugin: string;
  /** pending, running, done, unsupported or failed. */
  state: string;
  found: Detected[];
  skipped: Skipped[];
  error?: string;
  /** brokenOnWindows where vfox 1.1.0 cannot run the plugin there. */
  reason?: string;
}

/** An SDK that a plugin found and vfox leaves out, and why: installed, linked, alias or other. */
export interface Skipped {
  version: string;
  reason: string;
  path?: string;
  existing?: string;
  message: string;
}

/** A command on the PATH, and where it is. */
export interface Command {
  name: string;
  path: string;
}

/** A plugin that is not added although commands of its SDK are on the PATH. */
export interface Suggestion {
  plugin: string;
  commands: Command[];
}

/**
 * What installed an SDK, such as nvm. Its name is the same in every language; the page names those without one in its own
 * words: system, manual, installer and vfox (found by the plugin alone).
 */
export interface InstallSource {
  id: string;
  name?: string;
}

/** An install of an SDK besides those of vfox. */
export interface OutsideInstall {
  /** Left out where nothing says it. */
  version?: string;
  /** The version name that linking it proposes, left out for a shared one. */
  name?: string;
  path: string;
  sources: InstallSource[];
  /** What the plugin says of it. */
  note?: string;
  /** Whether its folder holds other programs besides the SDK, such as /usr, so that it is not to be linked. */
  shared?: boolean;
}

/** An SDK of which the computer has installs besides those of vfox, or commands on its PATH. */
export interface OutsideSDK {
  /** The name of the added plugin, or the one that the task addAndLink adds. */
  plugin: string;
  added: boolean;
  installs: OutsideInstall[];
  /** The commands of the SDK on the PATH, of a plugin that is not added. */
  commands: Command[];
}

/** The SDKs of the system that vfox does not manage yet: GET /api/system. */
export interface SystemSDKs {
  vfox: VfoxStatus;
  scanning: boolean;
  error?: string;
  plugins: PluginDetection[];
  suggestions: Suggestion[];
  /** By SDK, what the plugins and the places of the profiles find, and the commands; a computer with an older vfox+ leaves it out. */
  outside?: OutsideSDK[];
}

/** Something about a shell that a person should know. */
export interface ShellNote {
  kind: string;
  file?: string;
  command?: string;
  value?: string;
}

/** A shell of the computer, or on Windows a distribution of WSL (mygo/core/shells). */
export interface Shell {
  id: string;
  family: string;
  name: string;
  path?: string;
  version?: string;
  default?: boolean;
  vfoxShell?: string;
  /** What command is for, as in Activation; empty for a distribution of WSL. */
  kind?: "startup" | "once" | "script";
  file?: string;
  command?: string;
  url?: string;
  /** active, inactive, notNeeded, unknown or notRunning. */
  state: string;
  activatedIn?: string;
  notes?: ShellNote[];
  /** The ID of the environment of a distribution of WSL. */
  environment?: string;
}

/** A shell that vfox works with and that the environment lacks, with where to get it (mygo/core/shells, Offer). */
export interface ShellOffer {
  /** bash, zsh, fish, pwsh, nushell, gitBash or clink. */
  id: string;
  name: string;
  /** Its official page, to download it from. */
  url: string;
  /** What installs it with a package manager of the system. */
  commands?: string[];
  notes?: ShellNote[];
}

/** The shells of an environment: GET /api/shells. */
export interface Shells {
  vfox: VfoxStatus;
  loading: boolean;
  loaded: boolean;
  error?: string;
  shells: Shell[];
  /** The shells that the environment lacks; an older application says nothing of them. */
  available?: ShellOffer[];
}

export interface DoctorReport {
  ok: boolean;
  findings: Finding[];
}

export interface RegistryEntry {
  Name: string;
  Homepage: string;
  Official: boolean;
}

export interface ConfigEntry {
  Key: string;
  Value: string;
  /** A list or a table, which `vfox config` cannot set: it can only be reset. */
  List?: boolean;
}

export interface Section<T> {
  value: T[] | null;
  loading?: boolean;
  error?: string;
}

/** How a shell comes to use the versions that vfox selects (vfox.Activation). */
export interface Activation {
  shell: string;
  name: string;
  /** A line for `file`, a command to run once, or the command that shows where the script at `url` goes. */
  kind: "startup" | "once" | "script";
  file?: string;
  command: string;
  url?: string;
}

/** The vfox of an environment: its availability is unknown, checking, ready, outdated, notFound, broken or stopped. */
export interface VfoxStatus {
  version: string;
  availability: string;
  error?: string;
  activations?: Activation[];
}

/** A place that vfox runs in: the computer, a distribution of WSL or a development container. */
export interface Environment {
  id: string;
  kind: string;
  name: string;
  detail?: string;
  project?: string;
  running: boolean;
  starting?: boolean;
  vfox?: VfoxStatus;
  /** Why the computer cannot reach an SSH host. */
  failure?: SshFailure;
}

/** Why the computer cannot reach an SSH host. */
export interface SshFailure {
  /** authentication, unknownHostKey, changedHostKey, unreachable, unsupported, noClient or failed. */
  reason: string;
  /** Connects to the host in a terminal of the computer. */
  command?: string;
  /** What ssh said. */
  message?: string;
}

export interface Environments {
  environments: Environment[];
  discovering: boolean;
}

/** Where installing vfox in an environment stands: idle, planning, planned, downloading, writing, done or failed. */
export type InstallPhase = "idle" | "planning" | "planned" | "downloading" | "writing" | "done" | "failed";

/** A command that installs vfox with a package manager, in a terminal; unsigned where the repository that it adds signs nothing. */
export interface PackageCommand {
  manager: string;
  script: string;
  unsigned?: boolean;
}

/** The release of vfox that an install would put into an environment. */
export interface InstallPlan {
  version: string;
  /** Its page on GitHub. */
  page: string;
  /** Where vfox goes, and whether a file is there already. */
  path: string;
  replaces?: boolean;
  commands: PackageCommand[];
}

/** Installing vfox in an environment: GET /api/vfox/installer. */
export interface Installer {
  vfox: VfoxStatus;
  phase: InstallPhase;
  /** What would be installed, once known. */
  plan?: InstallPlan;
  /** The part of the release downloaded, from 0 to 1, left out where it is not known. */
  progress?: number;
  /** Why looking for the release or installing it failed, in English. */
  error?: string;
}

export interface Inventory {
  vfox: VfoxStatus;
  installed: Section<InstalledSdk>;
  registry: Section<RegistryEntry>;
  config: Section<ConfigEntry>;
}

export type TaskStatus = "queued" | "running" | "succeeded" | "failed" | "cancelled";

export interface Task {
  id: number;
  /** The ID of the environment of the task. */
  environment?: string;
  status: TaskStatus;
  operation: string;
  sdk: string;
  version: string;
  alias?: string;
  /** The folder of the project that the task works in. */
  path?: string;
  progress: number | null;
  errorMessage: string;
  commandLine: string;
  droppedLines: number;
  hasFullLog: boolean;
  log: string[];
  createdAt?: string;
}

export interface WebState {
  remote: boolean;
  port: number;
  error: string;
  listening: boolean;
  addresses: string[];
  publicAddress: string;
  fingerprint: string;
  lightweight: boolean;
}

export interface Pairing {
  url: string;
  svg: string;
  host: string;
}

export interface Localizable {
  en: string;
  zh: string;
}

export interface SearchChoiceOption {
  value: string;
  name: Localizable;
  maker: Localizable;
  aliases?: string[];
  everything?: boolean;
}

export interface SearchChoice {
  label: Localizable;
  value: string;
  current: string;
  default: string;
  choices: SearchChoiceOption[];
  everything?: boolean;
}

export interface Facet {
  id: string;
  label: { en: string; zh: string };
  values: string[];
}

export interface VersionEntry {
  Version: string;
  Note: string;
  HasNote: boolean;
  Additions: { Name: string; Version: string }[];
  facets: Record<string, string[]>;
  parts?: { source?: { name: { en: string; zh: string } } };
}

// An environment variable that a plugin reads: an address ("url"), one of the
// presets ("choice"), a switch ("toggle", on and off, an empty off taking it
// away) or any line of text ("text"). The unvetted values come from a profile
// that the application did not ship: they are asked about before they are set.
export interface Variable {
  key: string;
  label: { en: string; zh: string };
  help: { en: string; zh: string };
  value: string;
  kind: string;
  on?: string;
  off?: string;
  example?: string;
  advanced?: boolean;
  presets: { value: string; name: { en: string; zh: string } }[];
  unvetted?: string[];
}

export interface Profile {
  search: SearchChoice | null;
  facets: { id: string; label: Localizable; values: string[] }[];
  variables: Variable[];
  legacyFiles: string[];
  legacyStrategy: boolean;
  shorthands: { name: string; meaning: { en: string; zh: string } }[];
  guide: { en: string; zh: string };
  tips: { en: string; zh: string }[];
  docs: { url: string; title: { en: string; zh: string } }[];
  installed: Record<string, { source?: { name: { en: string; zh: string } }; flavors?: string[] } | undefined> | null;
  // What the plugin can do; an older application does not say.
  capabilities?: { detect: boolean };
}

export interface PluginInfo {
  /** The version of the plugin itself. */
  Version?: string;
  Description: string;
  Homepage: string;
  InstallPath: string;
}

/** A folder to link as a version, which the computer names otherwise where vfox cannot take the name. */
export interface LinkedInstall {
  version: string;
  path: string;
}

export type RunRequest = Record<string, string | boolean | LinkedInstall[]>;

export type { VersionAlias };

/** A call that the application refused, with the status of the answer. */
export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
  ) {
    super(message);
  }
}

/** The message of the body of an answer that is an error: its field "error", as the application writes them, else all of it. */
export function errorText(body: string): string {
  try {
    const answer = JSON.parse(body) as { error?: unknown } | null;
    if (typeof answer?.error === "string") return answer.error;
  } catch {
    /* plain text */
  }
  return body.trim();
}

/** What went wrong, as the page says it. */
export function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
}

export async function api(path: string, opts?: RequestInit): Promise<any> {
  const init: RequestInit = {
    ...(opts || {}),
    headers: { "Content-Type": "application/json", ...((opts && opts.headers) || {}) },
    credentials: "same-origin",
  };
  const r = await fetch(scopedPath(path, (init.method || "GET").toUpperCase(), state.environment), init);
  if (r.status === 401) {
    location.href = "/";
    throw new ApiError(t("needSession"), r.status);
  }
  if (!r.ok) {
    throw new ApiError(errorText(await r.text()) || t("failed"), r.status);
  }
  if (r.status === 204) return null;
  return r.json();
}

// The error toast of the page.
export function showError(msg: string): void {
  const e = document.getElementById("error");
  if (!e) return;
  e.textContent = msg;
  e.style.display = "block";
  window.clearTimeout((showError as unknown as { t?: number }).t);
  (showError as unknown as { t?: number }).t = window.setTimeout(() => {
    e.style.display = "none";
  }, 4000);
}

// Opens an address of another site in a new tab. It is opened as a link that
// is clicked, with noopener and noreferrer, so that the other site gets no
// handle on this page.
export function openExternal(url: string): void {
  const address = webAddress(url);
  if (address === null) {
    snack(t("linkRefused"));
    return;
  }
  const a = document.createElement("a");
  a.href = address;
  a.target = "_blank";
  a.rel = "noopener noreferrer";
  document.body.appendChild(a);
  a.click();
  a.remove();
}

export async function copyText(s: string): Promise<void> {
  try {
    await navigator.clipboard.writeText(s);
    snack(t("copied"));
  } catch {
    showError(t("failed"));
  }
}

// The most snack bars that stay until they are dismissed; the oldest of more go.
const KEPT_SNACKS = 3;

// The snackbar of the page. One that stays does so until the person dismisses it, with a button of its own, or takes its
// action; the others go by themselves, and one that says what one of them that is shown says takes its place, so that the
// many tasks of one action, such as links, do not fill the window.
export function snack(msg: string, action?: string, onclick?: () => void, stays = false): void {
  const box = document.getElementById("snacks");
  if (!box) return;
  if (!stays) {
    for (const shown of box.querySelectorAll(".snack:not([data-stays])")) {
      if (shown.querySelector("span")?.textContent === msg) shown.remove();
    }
  }
  const d = document.createElement("div");
  d.className = "snack";
  d.setAttribute("role", "status");
  const text = document.createElement("span");
  text.textContent = msg;
  d.appendChild(text);
  if (action) {
    const b = document.createElement("button");
    b.type = "button";
    b.textContent = action;
    b.onclick = () => {
      dismiss();
      if (onclick) onclick();
    };
    d.appendChild(b);
  }
  let gone = false;
  const dismiss = () => {
    if (!gone) {
      gone = true;
      d.remove();
    }
  };
  if (stays) {
    d.dataset.stays = "";
    const close = document.createElement("button");
    close.type = "button";
    close.className = "snackclose";
    close.setAttribute("aria-label", t("dismiss"));
    close.textContent = "\u2715";
    close.onclick = dismiss;
    d.appendChild(close);
  }
  box.appendChild(d);
  if (stays) {
    const kept = box.querySelectorAll(".snack[data-stays]");
    for (let i = 0; i < kept.length - KEPT_SNACKS; i++) kept[i].remove();
  } else {
    window.setTimeout(dismiss, action ? 8000 : 4000);
  }
}

// Dismisses the confirm dialog that is open.
let dismissDialog: (() => void) | null = null;

/** Closes the confirm dialog, if one is open, as if it was dismissed. */
export function dismissConfirm(): void {
  dismissDialog?.();
}

// A confirm dialog; resolves false when it is dismissed. It takes the focus, on the button that changes nothing, and gives
// it back when it closes.
export function confirmDlg(title: string, body: string, okLabel: string, danger: boolean): Promise<boolean> {
  return new Promise((resolve) => {
    const scrim = document.getElementById("scrim");
    if (!scrim) return resolve(false);
    dismissConfirm();
    const before = document.activeElement as HTMLElement | null;
    (document.getElementById("dlgTitle") as HTMLElement).textContent = title;
    (document.getElementById("dlgBody") as HTMLElement).textContent = body;
    const ok = document.getElementById("dlgOk") as HTMLButtonElement;
    ok.textContent = okLabel;
    ok.className = "btn " + (danger ? "danger" : "primary");
    scrim.classList.add("open");
    const cancel = document.getElementById("dlgCancel") as HTMLButtonElement;
    const keys = (event: KeyboardEvent) => {
      if (event.key !== "Escape") return;
      event.preventDefault();
      done(false);
    };
    const done = (v: boolean) => {
      dismissDialog = null;
      document.removeEventListener("keydown", keys);
      scrim.classList.remove("open");
      ok.onclick = null;
      cancel.onclick = null;
      scrim.onclick = null;
      if (before?.isConnected) before.focus({ preventScroll: true });
      resolve(v);
    };
    dismissDialog = () => done(false);
    document.addEventListener("keydown", keys);
    ok.onclick = () => done(true);
    cancel.textContent = t("cancel");
    cancel.onclick = () => done(false);
    scrim.onclick = (ev) => {
      if (ev.target === scrim) done(false);
    };
    // Once the dialog is shown, which takes a moment.
    window.setTimeout(() => {
      if (dismissDialog && scrim.classList.contains("open")) cancel.focus({ preventScroll: true });
    }, 50);
  });
}
