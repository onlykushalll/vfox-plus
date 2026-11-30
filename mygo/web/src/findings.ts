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

// What `vfox doctor` finds wrong, with what can be done about each finding and what it says, such as how a version
// changed since vfox installed it (mygo/ui/findings.go).

import { html, nothing } from "lit-html";
import { repeat } from "lit-html/directives/repeat.js";
import { confirmDlg, copyText, type Finding, type RunRequest } from "./api";
import { t, tf, type Key } from "./i18n";
import { openSheet } from "./overlay";
import { state } from "./state";
import { runTask } from "./tasks";
import { avatar, groupHeader, icon } from "./ui";

// The findings of vfox that the page names in a few words of its own; the message of vfox is in their details.
const TITLES: Record<string, Key> = {
  "sdk.drift": "findingTitleDrift",
  "sdk.no-receipt": "findingTitleNoReceipt",
  "sdk.fingerprint-failed": "findingTitleFingerprint",
  "sdk.link-dangling": "findingTitleDangling",
  "sdk.payload-empty": "findingTitleEmpty",
  "sdk.envkeys-failed": "findingTitleEnvKeys",
  "sdk.install-interrupted": "findingTitleInterrupted",
  "sdk.plugin-missing": "findingTitlePluginMissing",
  "plugin.incompatible": "findingTitleIncompatible",
  "alias.dangling": "findingTitleAlias",
  "path.shadowed": "findingTitleShadowed",
  "path.unusable": "findingTitleUnusable",
};

/** What a finding is about: `<plugin>@<version>`, the plugin, or the name of the check where it is about none. */
export function findingSubject(finding: Finding): string {
  if (!finding.sdk) return finding.id;
  return finding.version ? finding.sdk + "@" + finding.version : finding.sdk;
}

/** What a finding is, in a few words in the language of the page. */
export function findingTitle(finding: Finding): string {
  const key = TITLES[finding.id];
  if (key && (finding.sdk || finding.id === "path.unusable")) return tf(key, { name: findingSubject(finding) });
  return finding.message || finding.id;
}

/** How bad a finding is, as vfox ranks it. */
export function severityText(severity: string): string {
  switch (severity) {
    case "error":
      return t("findingSeverityError");
    case "warn":
      return t("findingSeverityWarning");
    case "info":
      return t("findingSeverityNotice");
    default:
      return severity;
  }
}

/** The task that does what the application can do about a finding, if it can do anything. */
export function findingRequest(finding: Finding): RunRequest | null {
  const { sdk, version } = finding;
  switch (finding.action) {
    case "reinstall":
      return { operation: "install", sdk, version, reinstall: true };
    case "adopt":
      return { operation: "doctorAdopt", sdk, version };
    case "unlink":
      return { operation: "uninstall", sdk, version };
    case "install":
      return { operation: "install", sdk, version };
    case "addPlugin":
      return { operation: "add", source: sdk };
    case "unsetAlias":
      return { operation: "aliasUnset", sdk, alias: finding.alias ?? "" };
    default:
      return null;
  }
}

/** What a button says that does what can be done about a finding, and what it asks first where it removes something. */
export function findingAction(finding: Finding): { label: string; confirm?: { title: string; body: string } } | null {
  const name = findingSubject(finding);
  switch (finding.action) {
    case "reinstall":
      return { label: t("versionReinstall"), confirm: { title: tf("findingReinstallTitle", { name }), body: t("findingReinstallBody") } };
    case "unlink":
      return { label: t("findingUnlink"), confirm: { title: tf("findingUnlinkTitle", { name }), body: t("findingUnlinkBody") } };
    case "unsetAlias":
      return {
        label: t("findingUnsetAlias"),
        confirm: { title: tf("findingUnsetAliasTitle", { name: finding.alias ?? "" }), body: t("findingUnsetAliasBody") },
      };
    case "adopt":
      return { label: t("doctorAdopt") };
    case "install":
      return { label: t("fillMissing") };
    case "addPlugin":
      return { label: t("systemAddPlugin") };
    default:
      return null;
  }
}

/** Does what can be done about a finding, after asking where it removes something. */
export async function fixFinding(finding: Finding): Promise<void> {
  const action = findingAction(finding);
  const request = findingRequest(finding);
  if (!action || !request) return;
  if (action.confirm && !(await confirmDlg(action.confirm.title, action.confirm.body, action.label, true))) return;
  await runTask(request);
}

/** The facts of a sdk.drift finding that are no longer what vfox recorded, by name. */
export function changesOf(finding: Finding): { fact: string; was: string; now: string }[] {
  if (finding.id !== "sdk.drift") return [];
  const changes = [];
  for (const fact of Object.keys(finding.detail ?? {}).sort()) {
    const text = finding.detail![fact];
    const at = text.indexOf(" -> ");
    if (at >= 0) changes.push({ fact, was: text.slice(0, at), now: text.slice(at + 4) });
  }
  return changes;
}

// A severity of vfox by how bad it is, the worst first (vfox.SeverityRank of the application).
const RANKS = new Map([["error", 0], ["warn", 1], ["info", 2]]);
const rank = (finding: Finding) => RANKS.get(finding.severity) ?? RANKS.size;

/**
 * The findings that ask for attention (vfox.DoctorReport.Attention): those that are not ignored, the worst first, and
 * those of one severity in the order of vfox, which is by plugin and version.
 */
export function attentionFindings(findings: Finding[]): Finding[] {
  return findings.filter((finding) => !finding.ignored).sort((a, b) => rank(a) - rank(b));
}

/** The findings that the report of the doctor, once it is read, has about a version. */
export function versionFindings(sdk: string, version: string): Finding[] {
  return (state.doctor.report?.findings ?? []).filter((f) => f.sdk === sdk && f.version === version && !f.ignored);
}

/** The sheet of a finding: its message, what changed, and what vfox suggests, with what the application can do. */
export function openFinding(finding: Finding): void {
  openSheet({
    title: () => findingSubject(finding),
    icon: "health-and-safety",
    body: (close) => {
      const action = findingAction(finding);
      const changes = changesOf(finding);
      const hints = finding.hints ?? [];
      const fix = finding.fix ?? [];
      return html`<p class="t-body">${finding.message || finding.id}</p>
        ${changes.length
          ? html`${groupHeader(t("findingChanges"))}
              <ul class="changes">${repeat(changes, (c) => c.fact, (c) => html`<li><code>${tf("findingChange", c)}</code></li>`)}</ul>`
          : nothing}
        ${hints.length || fix.length
          ? html`${groupHeader(t("findingHints"))}
              ${repeat(hints, (hint) => hint, (hint) => html`<p class="t-body muted">${hint}</p>`)}
              ${repeat(fix, (command) => command, (command) => commandBox(command))}`
          : nothing}
        <div class="actions">
          <button type="button" class="btn text" data-autofocus @click=${close}>${t("close")}</button>
          ${action
            ? html`<button type="button" class="btn primary" id="findingFix" @click=${() => {
                close();
                void fixFinding(finding);
              }}>${action.label}</button>`
            : nothing}
        </div>`;
    },
  });
}

/** A command in the monospaced font, with the button that copies it. */
export function commandBox(command: string) {
  return html`<div class="cmdbox">
    <code>${command}</code>
    <button type="button" class="iconbtn sm" aria-label=${t("copy")} title=${t("copy")} @click=${() => copyText(command)}>${icon("content-copy", "sm")}</button>
  </div>`;
}

/** A finding as a row of the overview: what it is and how bad, with what puts it right. A press shows its details. */
export function findingRow(finding: Finding) {
  const title = findingTitle(finding);
  const severity = severityText(finding.severity);
  const action = findingAction(finding);
  return html`<div class="item linkrow finding" data-finding=${finding.id}>
    <button type="button" class="rowopen" aria-label=${title + ", " + severity} @click=${() => openFinding(finding)}></button>
    ${finding.sdk ? avatar(finding.sdk) : html`<span class="lead">${icon("health-and-safety")}</span>`}
    <span class="grow"><b>${title}</b><span class="muted t-label">${severity}</span></span>
    ${action
      ? html`<button type="button" class="btn tonal" data-fix=${finding.sdk} @click=${() => void fixFinding(finding)}>${action.label}</button>`
      : nothing}
  </div>`;
}
