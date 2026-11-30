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

// The overview: what goes on, what needs attention, the versions in use, the shells
// of the computer, and what was done last.

import { html, nothing } from "lit-html";
import { repeat } from "lit-html/directives/repeat.js";
import type { InstalledSdk, Project } from "./api";
import { loadDoctor, loadScene, loadShells, loadSystem, refreshAll } from "./data";
import { attentionFindings, findingRow } from "./findings";
import { t, tf, tn } from "./i18n";
import { activityCard, activityHeader, chosenView, mapCard, viewChoice } from "./pictures";
import { unmanagedCount } from "./outside-model";
import { installing, installMissing, openProject } from "./project-actions";
import { installableTools, missingList, missingTitle, projectsWithFile, projectsWithMissing, summarize, toolInUse, toolsInOrder } from "./project-model";
import { update } from "./render";
import { navigate } from "./router";
import { isEmptyPipeline } from "./scene";
import { state } from "./state";
import { pluginsLook } from "./system";
import { atWork, isActive, taskList } from "./tasks";
import { terminalsSection } from "./terminals";
import { growFrom } from "./transition";
import { avatar, groupHeader, icon, pageHeader, projectTile, spinner } from "./ui";

/** How many findings of the doctor the overview shows before it is asked for all of them, and how many finished tasks. */
const SHOWN_FINDINGS = 5;
const RECENT = 3;

// Whether the overview shows every finding of the doctor.
let allFindings = false;

// Whether the doctor can be asked: a vfox that is too old has no `doctor --json`. Nor
// is one that cannot run asked: the computer looks for a vfox that it lacks again for
// each question, and tells of it, which would have the page ask again without end.
function doctorAvailable(): boolean {
  return state.inventory?.vfox.availability === "ready";
}

/** Asks what the overview shows and has not asked for yet. */
export function reconcileOverview(): void {
  if (doctorAvailable() && state.doctor.stale && !state.doctor.loading) void loadDoctor();
  if (state.sceneStale) {
    state.sceneStale = false;
    void loadScene();
  }
  if (pluginsLook() && state.system.stale && !state.system.loading) void loadSystem();
  if (state.inventory && state.shells.stale && !state.shells.loading) void loadShells();
}

function checkHealth(): void {
  state.doctor.stale = true;
  void loadDoctor();
}

const allTasksButton = () =>
  html`<button type="button" class="btn text" data-all-tasks @click=${() => navigate({ page: "tasks" })}>${t("allTasks")}</button>`;

// What installs, in its picture, and the tasks that run and wait; none without either.
function activity() {
  const { listed, more } = atWork(state.tasks);
  const pipeline = state.pipeline && !isEmptyPipeline(state.pipeline) ? state.pipeline : null;
  if (!pipeline && !listed.length) return nothing;
  return html`<section class="group">
    ${pipeline ? activityHeader(allTasksButton()) : groupHeader(t("activity"), allTasksButton(), "h-activity")}
    ${pipeline ? activityCard(pipeline) : nothing}
    ${listed.length ? taskList(listed, "activityList", more) : nothing}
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
  const findings = attentionFindings(doctor.report.findings ?? []);
  if (findings.length) return (allFindings ? findings : findings.slice(0, SHOWN_FINDINGS)).map(findingRow);
  if (!nothingElse) return [];
  return [
    html`<div class="item"><span class="lead">${icon("verified")}</span><span class="grow">${t("doctorNoProblems")}</span>${checkButton()}</div>`,
  ];
}

// How many SDKs of the system vfox does not manage yet, which opens their page; none without any.
function systemRow() {
  const found = pluginsLook() ? unmanagedCount(state.system.value) : 0;
  if (!found) return null;
  const title = tn("systemOverviewOne", "systemOverview", found);
  const show = () => navigate({ page: "system" });
  return html`<div class="item linkrow" data-system>
    <button type="button" class="rowopen" aria-label=${title} @click=${show}></button>
    <span class="lead">${icon("travel-explore")}</span>
    <span class="grow"><b>${title}</b></span>
    <button type="button" class="btn tonal" id="systemView" @click=${show}>${t("systemView")}</button>
  </div>`;
}

// The button under the findings that shows all of them, or the first ones only; none where those are all there are.
function findingsToggle() {
  const count = doctorAvailable() && !state.doctor.error ? attentionFindings(state.doctor.report?.findings ?? []).length : 0;
  if (count <= SHOWN_FINDINGS) return nothing;
  const toggle = () => {
    allFindings = !allFindings;
    update();
  };
  return html`<button type="button" class="btn text" id="findingsAll" aria-expanded=${allFindings} aria-controls="attentionList" @click=${toggle}>
    ${allFindings ? icon("keyboard-arrow-up", "sm") : icon("keyboard-arrow-down", "sm")}${allFindings ? t("findingsShowFewer") : tf("findingsShowAll", { n: count })}
  </button>`;
}

function attention() {
  const projects = projectsWithMissing(state.projects);
  const system = systemRow();
  const rows = doctorRows(!projects.length && !system);
  if (!projects.length && !system && !rows.length) return nothing;
  return html`<section class="group">
    ${groupHeader(t("needsAttention"), nothing, "h-attention")}
    <div class="list grouped" id="attentionList">${repeat(projects, (p) => p.path, (p) => missingRow(p))}${system ?? nothing}${rows}</div>
    ${findingsToggle()}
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
  const { named, more } = summarize(toolsInOrder(project.tools));
  return html`<button type="button" class="item" data-container data-project=${project.path} @click=${(event: Event) => openProject(project.path, event.currentTarget)}>
    ${projectTile(project.name)}
    <span class="grow">
      <b>${project.name}</b>
      <span class="muted t-label toolsline">${named.map((tool, i) => {
        const used = toolInUse(tool);
        return html`${i ? " · " : ""}<span class=${used.missing ? "missingtool" : ""}>${used.text}${used.missing
          ? html` <span role="img" aria-label=${t("missingMark")}>✕</span>`
          : nothing}</span>`;
      })}${more ? " +" + more : nothing}</span>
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
  // An older vfox+ looks again for a vfox that the computer lacks, or one that does not work, only when it is asked for
  // its health, which a press does once.
  const availability = state.inventory?.vfox.availability;
  if (availability === "notFound" || availability === "broken") void loadDoctor();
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
  ${activity()} ${attention()} ${inUse()} ${terminalsSection()} ${recent()}`;
}
