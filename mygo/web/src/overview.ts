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

// The overview: what goes on, what needs attention, the versions in use, how a
// terminal comes to use them, and what was done last.

import { html, nothing } from "lit-html";
import { repeat } from "lit-html/directives/repeat.js";
import { copyText, type Activation, type Finding, type InstalledSdk, type Project } from "./api";
import { loadDoctor, loadScene, refreshAll } from "./data";
import { t } from "./i18n";
import { webAddress } from "./links";
import { chosenView, conveyorCard, mapCard, viewChoice } from "./pictures";
import { installing, installMissing, openProject } from "./project-actions";
import { installableTools, missingList, missingTitle, projectsWithFile, projectsWithMissing, toolInUse } from "./project-model";
import { update } from "./render";
import { navigate } from "./router";
import { isEmptyPipeline } from "./scene";
import { LOCAL } from "./scope";
import { activationText, chosenActivation } from "./shell";
import { state } from "./state";
import { isActive, runTask, taskList } from "./tasks";
import { growFrom } from "./transition";
import { avatar, groupHeader, icon, pageHeader, projectTile, spinner } from "./ui";

/** How many findings of the doctor the overview shows, and how many finished tasks. */
const SHOWN_FINDINGS = 5;
const RECENT = 3;

// Whether the doctor can be asked: a vfox that is too old has no `doctor --json`,
// and one of another environment that cannot run says why in place of the page.
function doctorAvailable(): boolean {
  const availability = state.inventory?.vfox.availability;
  return !!availability && availability !== "outdated" && (state.environment === LOCAL || availability === "ready");
}

/** Asks what the overview shows and has not asked for yet. */
export function reconcileOverview(): void {
  if (doctorAvailable() && state.doctor.stale && !state.doctor.loading) void loadDoctor();
  if (state.sceneStale) {
    state.sceneStale = false;
    void loadScene();
  }
}

function checkHealth(): void {
  state.doctor.stale = true;
  void loadDoctor();
}

const allTasksButton = () =>
  html`<button type="button" class="btn text" data-all-tasks @click=${() => navigate({ page: "tasks" })}>${t("allTasks")}</button>`;

// What installs, on the conveyor, and the tasks that run and wait; none without either.
function activity() {
  const active = state.tasks.filter(isActive);
  const pipeline = state.pipeline && !isEmptyPipeline(state.pipeline) ? state.pipeline : null;
  if (!pipeline && !active.length) return nothing;
  return html`<section class="group">
    ${groupHeader(t("activity"), allTasksButton(), "h-activity")}
    ${pipeline ? conveyorCard(pipeline) : nothing}
    ${active.length ? taskList(active, "activityList") : nothing}
  </section>`;
}

function missingRow(project: Project) {
  const installable = installableTools(project).length > 0;
  return html`<div class="item linkrow" data-container data-project=${project.path}>
    <button type="button" class="rowopen" aria-label=${missingTitle(project)} @click=${(event: Event) => openProject(project.path, event.currentTarget)}></button>
    ${projectTile(project.name)}
    <span class="grow"><b>${missingTitle(project)}</b><span class="muted t-label">${missingList(project)}</span></span>
    ${!installable
      ? icon("chevron-right", "sm muted")
      : installing(project)
        ? spinner(missingTitle(project), true)
        : html`<button type="button" class="btn tonal" data-fill @click=${() => installMissing(project.path)}>${t("fillMissing")}</button>`}
  </div>`;
}

function findingRow(finding: Finding) {
  const subject = [finding.sdk, finding.version].filter(Boolean).join("@");
  return html`<div class="item finding">
    <span class="grow"><b>${finding.message || finding.id}</b><span class="muted t-label">${[subject, finding.severity].filter(Boolean).join(" · ")}</span></span>
    ${finding.id === "sdk.no-receipt"
      ? html`<button type="button" class="btn tonal" data-adopt-sdk=${finding.sdk} @click=${() => runTask({ operation: "doctorAdopt", sdk: finding.sdk, version: finding.version })}>${t("doctorAdopt")}</button>`
      : finding.id === "sdk.drift"
        ? html`<button type="button" class="btn tonal" data-reinstall-sdk=${finding.sdk} @click=${() => runTask({ operation: "install", sdk: finding.sdk, version: finding.version, reinstall: true })}>${t("versionReinstall")}</button>`
        : nothing}
  </div>`;
}

const checkButton = () => html`<button type="button" class="btn tonal" id="doctorCheck" ?disabled=${state.doctor.loading} @click=${checkHealth}>${t("doctorCheck")}</button>`;

// What the doctor adds to the list: its findings, or its answer that there are none, or why it has none yet.
function doctorRows(nothingElse: boolean) {
  const doctor = state.doctor;
  if (!doctorAvailable()) return [];
  if (doctor.error) {
    return [
      html`<div class="item"><span class="lead">${icon("error", "bad")}</span><span class="grow bad">${doctor.error}</span>${checkButton()}</div>`,
    ];
  }
  if (!doctor.report) return [html`<div class="item"><span class="grow muted">${t("loading")}</span>${spinner(t("loading"), true)}</div>`];
  const findings = doctor.report.findings ?? [];
  if (findings.length) return findings.slice(0, SHOWN_FINDINGS).map(findingRow);
  if (!nothingElse) return [];
  return [
    html`<div class="item"><span class="lead">${icon("verified")}</span><span class="grow">${t("doctorNoProblems")}</span>${checkButton()}</div>`,
  ];
}

function attention() {
  const projects = projectsWithMissing(state.projects);
  const rows = doctorRows(!projects.length);
  if (!projects.length && !rows.length) return nothing;
  return html`<section class="group">
    ${groupHeader(t("needsAttention"), nothing, "h-attention")}
    <div class="list grouped" id="attentionList">${repeat(projects, (p) => p.path, (p) => missingRow(p))}${rows}</div>
  </section>`;
}

function openSdk(name: string, from: EventTarget | null): void {
  growFrom(from);
  navigate({ page: "toolchain", sdk: name, download: false });
}

function globalRow(sdk: InstalledSdk) {
  return html`<button type="button" class="item" data-container data-sdk=${sdk.Name} @click=${(event: Event) => openSdk(sdk.Name, event.currentTarget)}>
    ${avatar(sdk.Name)}
    <span class="grow"><b>${sdk.Name}</b><span class="muted t-label">${sdk.Current}</span></span>
    ${icon("chevron-right", "sm muted")}
  </button>`;
}

function projectRow(project: Project) {
  return html`<button type="button" class="item" data-container data-project=${project.path} @click=${(event: Event) => openProject(project.path, event.currentTarget)}>
    ${projectTile(project.name)}
    <span class="grow">
      <b>${project.name}</b>
      <span class="muted t-label toolsline">${project.tools.map((tool, i) => {
        const used = toolInUse(tool);
        return html`${i ? " · " : ""}<span class=${used.missing ? "missingtool" : ""}>${used.text}${used.missing
          ? html` <span role="img" aria-label=${t("missingMark")}>✕</span>`
          : nothing}</span>`;
      })}</span>
    </span>
    ${icon("chevron-right", "sm muted")}
  </button>`;
}

function inUseList() {
  const inventory = state.inventory;
  const installed = inventory?.installed.value ?? [];
  const globals = installed.filter((sdk) => sdk.HasCurrent);
  const projects = projectsWithFile(state.projects);
  return html`<div class="list grouped" id="inUseList">
    ${!inventory
      ? spinner()
      : globals.length
        ? repeat(globals, (sdk) => sdk.Name, (sdk) => globalRow(sdk))
        : html`<div class="item"><span class="grow muted">${t("activeEmpty")}</span></div>`}
    ${repeat(projects, (p) => p.path, (p) => projectRow(p))}
  </div>`;
}

// What is in use, drawn as a map or listed. A map of nothing says less than the list, which says that nothing is in use.
function inUse() {
  const scene = state.scene;
  const drawable = !!scene && scene.map.links.length > 0;
  const view = drawable ? chosenView() : "list";
  // The map that the person chose comes with the scene, which is read first: no list shows in its place meanwhile.
  const waiting = !scene && !state.sceneFailed && chosenView() === "map";
  return html`<section class="group">
    ${groupHeader(t("inUse"), drawable ? viewChoice(view, "h-active") : nothing, "h-active")}
    ${waiting ? html`<div class="mapwait">${spinner()}</div>` : view === "map" && scene ? mapCard(scene.map) : inUseList()}
  </section>`;
}

// The shell that the person chose; empty is the first one, which is theirs.
let chosenShell = "";
let copied = false;

async function copyCommand(command: string): Promise<void> {
  await copyText(command);
  copied = true;
  update();
  window.setTimeout(() => {
    copied = false;
    update();
  }, 1200);
}

function shellCard() {
  const activations: Activation[] = state.inventory?.vfox.activations ?? [];
  const chosen = chosenActivation(activations, chosenShell);
  if (!chosen) return nothing;
  const address = chosen.kind === "script" && chosen.url ? webAddress(chosen.url) : null;
  return html`<section class="shellcard" id="shellCard">
    <div class="shellhead">${icon("terminal")}<h2 class="t-title-m" id="h-shell">${t("shellTitle")}</h2></div>
    <div class="seg" id="shellSeg" role="group" aria-labelledby="h-shell">${repeat(
      activations,
      (a) => a.shell,
      (a) => html`<button type="button" data-shell=${a.shell} aria-pressed=${a.shell === chosen.shell}
        @click=${() => {
          chosenShell = a.shell;
          update();
        }}>${a.name}</button>`,
    )}</div>
    <p class="t-body muted" id="shellBody">${activationText(chosen)}</p>
    <div class="shell">
      <code id="shellCmd">${chosen.command}</code>
      <button type="button" class="iconbtn sm" id="shellCopy" aria-label=${t("copy")} title=${t("copy")} @click=${() => copyCommand(chosen.command)}>
        ${copied ? icon("check", "sm") : icon("content-copy", "sm")}
      </button>
    </div>
    ${address
      ? html`<a class="btn text" id="shellScript" href=${address} target="_blank" rel="noopener noreferrer">${icon("open-in-new", "sm")}<span>${t("shellGetScript")}</span></a>`
      : nothing}
  </section>`;
}

function recent() {
  if (state.tasks.some(isActive)) return nothing;
  const finished = state.tasks.slice(0, RECENT);
  if (!finished.length) return nothing;
  return html`<section class="group">
    ${groupHeader(t("recentTasks"), allTasksButton(), "h-recent")}
    ${taskList(finished, "recentList")}
  </section>`;
}

// Whether the refresh button spins, for a moment after it was pressed.
let spinning = false;

function refresh(): void {
  spinning = true;
  window.setTimeout(() => {
    spinning = false;
    update();
  }, 650);
  void refreshAll(true);
}

export function overviewPage() {
  const inventory = state.inventory;
  const version = inventory?.vfox.version;
  const subtitle = !inventory ? t("loading") : version ? "vfox " + version : t("vfoxMissing");
  return html`${pageHeader({
    title: t("overview"),
    subtitle,
    actions: html`<button type="button" class="iconbtn" id="overviewRefresh" aria-label=${t("refresh")} title=${t("refresh")} @click=${refresh}>
      ${icon("refresh", spinning ? "spin" : "")}
    </button>`,
  })}
  ${activity()} ${attention()} ${inUse()} ${shellCard()} ${recent()}`;
}
