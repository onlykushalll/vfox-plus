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

// The shells of the computer on the overview (mygo/ui/terminals.go): whether vfox is activated in each, how a person
// activates it there, and those that it lacks, with where to get them. The page activates none: only the application
// does, on its own machine.

import { html, nothing } from "lit-html";
import { repeat } from "lit-html/directives/repeat.js";
import type { Shell, ShellNote, ShellOffer } from "./api";
import { lookAgain } from "./data";
import { selectEnvironment } from "./environments";
import { commandBox } from "./findings";
import { t, tf, type Key } from "./i18n";
import { webAddress } from "./links";
import { update } from "./render";
import { activationText } from "./shell";
import { state } from "./state";
import { avatar, groupHeader, icon, spinner } from "./ui";

/** What a shell is called. */
export function shellName(shell: Shell): string {
  switch (shell.family) {
    case "cmd":
      return t("shellCommandPrompt");
    case "wsl":
      return shell.name + " (WSL)";
    default:
      return shell.name;
  }
}

/** Whether vfox is activated in a shell, in words. */
export function shellStateText(shell: Shell): string {
  if (shell.family === "wsl" && shell.state === "unknown") return t("shellStateWsl");
  const keys: Record<string, Key> = {
    active: "shellStateActive",
    inactive: "shellStateInactive",
    notNeeded: "shellStateNotNeeded",
    notRunning: "shellStateNotRunning",
  };
  return t(keys[shell.state] ?? "shellStateUnknown");
}

// The notes that keep the activation from taking effect (shells.Shell.Blocked).
const BLOCKING = new Set(["executionPolicy", "loginFile", "scriptMissing", "clinkNotStarted"]);

/** Whether something keeps the activation from taking effect, which a note says. */
export function blocked(shell: Shell): boolean {
  return (shell.notes ?? []).some((note) => BLOCKING.has(note.kind));
}

/** The line of a shell: whether vfox is activated, whether it is the default one, and whether a step is needed. */
export function shellLine(shell: Shell): string {
  const words = [shellStateText(shell)];
  if (shell.default) words.push(t("shellDefault"));
  if (blocked(shell)) words.push(t("shellNeedsStep"));
  return words.join(" · ");
}

/** What a note of a shell says. */
export function noteText(note: ShellNote): string {
  const keys: Record<string, Key> = {
    executionPolicy: "shellNoteExecutionPolicy",
    loginFile: "shellNoteLoginFile",
    mintty: "shellNoteMintty",
    globalOnly: "shellNoteGlobalOnly",
    clinkNotStarted: "shellNoteClinkNotStarted",
    scriptMissing: "shellNoteScriptMissing",
    unreadable: "shellNoteUnreadable",
    zdotdir: "shellNoteZdotdir",
    minimumVersion: "shellNoteMinimumVersion",
    communityPackage: "shellNoteCommunityPackage",
    microsoftRepository: "shellNoteMicrosoftRepository",
  };
  const key = keys[note.kind];
  return key ? tf(key, { value: note.value ?? "", file: note.file ?? "" }) : note.kind;
}

/** What a person should know of a shell that the computer lacks, before they get it. */
export function offerLine(offer: ShellOffer): string {
  const words: string[] = [];
  if (offer.id === "gitBash") words.push(t("shellOfferGitBash"));
  if (offer.id === "clink") words.push(t("shellOfferClink"));
  words.push(...(offer.notes ?? []).map(noteText));
  return words.join(" · ");
}

// The shell that is open, by its ID, and whether the shells that the computer lacks are shown.
let open = "";
let more = false;

function press(shell: Shell): void {
  if (shell.family === "wsl" && shell.environment) {
    selectEnvironment(shell.environment);
    return;
  }
  open = open === shell.id ? "" : shell.id;
  update();
}

function details(shell: Shell) {
  const activation = !!shell.command && shell.state !== "active" && !shell.activatedIn;
  const address = shell.kind === "script" && shell.url ? webAddress(shell.url) : null;
  return html`<div class="item shelldetail" data-shell-detail=${shell.id}>
    ${shell.path ? html`<code class="path">${shell.path}</code>` : nothing}
    ${shell.activatedIn ? html`<p class="t-body muted">${tf("shellActivatedIn", { file: shell.activatedIn })}</p>` : nothing}
    ${activation
      ? html`<p class="t-body muted">${activationText({
            shell: shell.vfoxShell ?? "",
            name: shellName(shell),
            kind: shell.kind ?? "startup",
            file: shell.file,
            command: shell.command!,
          })}</p>
          ${commandBox(shell.command!)}
          ${address
            ? html`<a class="btn text" data-script href=${address} target="_blank" rel="noopener noreferrer">${icon("open-in-new", "sm")}<span>${t("shellGetScript")}</span></a>`
            : nothing}`
      : nothing}
    ${repeat(
      shell.notes ?? [],
      (note) => note.kind,
      (note) => html`<p class="t-body muted">${noteText(note)}</p>${note.command ? commandBox(note.command) : nothing}`,
    )}
  </div>`;
}

function row(shell: Shell) {
  const name = shellName(shell) + (shell.version ? " " + shell.version : "");
  const line = shellLine(shell);
  const wsl = shell.family === "wsl";
  const expanded = !wsl && open === shell.id;
  return html`<div class="item linkrow" data-shell=${shell.id}>
      <button type="button" class="rowopen" aria-label=${name + ", " + line} aria-expanded=${wsl ? nothing : expanded} @click=${() => press(shell)}></button>
      ${avatar(shell.name)}
      <span class="grow"><b>${name}</b><span class="muted t-label">${line}</span></span>
      <span class="shellmark">
        ${shell.state === "active" ? icon("check-circle", "good") : nothing}
        ${wsl ? icon("chevron-right", "sm muted") : icon("keyboard-arrow-down", "sm muted" + (expanded ? " turned" : ""))}
      </span>
    </div>
    ${expanded ? details(shell) : nothing}`;
}

// A shell that the computer lacks: the link to its official page, which opens on the device that shows the page, and the
// commands that install it, each with the button that copies it.
function offerRow(offer: ShellOffer) {
  const line = offerLine(offer);
  const address = webAddress(offer.url);
  const commands = offer.commands ?? [];
  return html`<div class="item offer" data-offer=${offer.id}>
    ${avatar(offer.name)}
    <span class="grow"><b>${offer.name}</b>${line ? html`<span class="muted t-label">${line}</span>` : nothing}</span>
    ${address
      ? html`<a class="btn tonal" data-download href=${address} target="_blank" rel="noopener noreferrer" aria-label=${tf("shellDownloadName", { shell: offer.name })}>${icon("open-in-new", "sm")}<span>${t("shellDownload")}</span></a>`
      : nothing}
    ${commands.length ? html`<div class="offercommands">${commands.map((command) => commandBox(command))}</div>` : nothing}
  </div>`;
}

// The shells that the computer lacks, folded away after those that it has until a person opens them.
function moreShells(offers: ShellOffer[]) {
  const names = offers.map((offer) => offer.name).join(", ");
  const toggle = () => {
    more = !more;
    update();
  };
  return html`<div class="moreshells">
    <div class="list">
      <button type="button" class="item morehead" id="moreShells" aria-expanded=${more} aria-controls="moreShellsList" @click=${toggle}>
        <span class="moretile av-0" aria-hidden="true">${icon("download")}</span>
        <span class="grow"><b>${t("shellsMore")}</b><span class="muted t-label">${names}</span></span>
        ${icon("keyboard-arrow-down", "sm muted" + (more ? " turned" : ""))}
      </button>
    </div>
    <div class=${more ? "fold open" : "fold"} id="moreShellsList">
      <div><div class="list offers">${repeat(offers, (offer) => offer.id, offerRow)}</div></div>
    </div>
  </div>`;
}

/** The shells of the environment, once the application looked for them, and those that it lacks. */
export function terminalsSection() {
  const read = state.shells;
  const shells = read.value;
  const list = shells?.shells ?? [];
  const offers = shells?.available ?? [];
  const failed = read.error || (shells && !shells.loading ? shells.error : "") || "";
  if (!list.length && !offers.length && !failed && !read.loading && !shells?.loading) return nothing;
  const looking = read.loading || !!shells?.loading;
  const action = looking
    ? spinner(t("shellsTitle"), true)
    : html`<button type="button" class="iconbtn" id="shellsRefresh" aria-label=${t("refresh")} title=${t("refresh")} @click=${() => lookAgain("shells")}>${icon("refresh")}</button>`;
  return html`<section class="group" id="terminals">
    ${groupHeader(t("shellsTitle"), action, "h-shells")}
    ${list.length
      ? html`<div class="list grouped" id="shellList" aria-labelledby="h-shells">${repeat(list, (s) => s.id, row)}</div>`
      : failed
        ? html`<p class="bad t-body">${failed}</p>`
        : shells?.loaded
          ? html`<p class="muted t-body">${t("shellsNone")}</p>`
          : html`<div class="list"><div class="item">${spinner(t("shellsTitle"), true)}</div></div>`}
    ${offers.length ? moreShells(offers) : nothing}
  </section>`;
}
