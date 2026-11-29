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

// The projects: the folders whose .vfox.toml names the versions that they use,
// with the details of one beside the list, or on a page of their own where there
// is no room for both.

import { html, nothing } from "lit-html";
import { repeat } from "lit-html/directives/repeat.js";
import type { InstalledSdk, Project, ProjectTool } from "./api";
import { loadProjects, reloadProjects } from "./data";
import { t, tf } from "./i18n";
import { twoPanes } from "./layout";
import { openMenu, openSheet } from "./overlay";
import { addProject, installing, installMissing, installTool, openProject, removeProject, removeTool, useInProject } from "./project-actions";
import {
  defaultProject,
  findProject,
  installableTools,
  isInstallable,
  isMissing,
  projectState,
  toolDetail,
  toolTask,
} from "./project-model";
import { update } from "./render";
import { goUp, navigate } from "./router";
import { state } from "./state";
import { growFrom } from "./transition";
import { avatar, groupHeader, icon, pageHeader, projectTile, spinner, stateBlock, tag } from "./ui";

/**
 * The folder of the project that the details show: the open one, or beside the list the one that they showed, else a
 * default.
 */
function shownProject(): string | null {
  const route = state.route.page === "projects" ? state.route.project : null;
  if (route !== null || !twoPanes()) {
    if (route !== null) state.shownProject = route;
    return route;
  }
  if (!findProject(state.projects, state.shownProject)) state.shownProject = defaultProject(state.projects)?.path ?? null;
  return state.shownProject;
}

/** Leaves a project that is not listed (any more). */
export function reconcileProjects(): void {
  if (state.route.page !== "projects" || state.route.project === null || !state.projects) return;
  if (!findProject(state.projects, state.route.project)) navigate({ page: "projects", project: null }, { replace: true });
}

const containerTag = (project: Project) => (project.source === "container" ? tag(t("devContainer")) : nothing);

function listRow(project: Project, selected: boolean) {
  const line = projectState(project);
  const container = project.source === "container" ? t("devContainer") : "";
  return html`<div class=${selected ? "item linkrow selected" : "item linkrow"} data-container data-project=${project.path}>
    <button type="button" class="rowopen" aria-current=${selected} aria-label=${[project.name, container, project.path, line.text].filter(Boolean).join(", ")}
      @click=${(event: Event) => openProject(project.path, event.currentTarget)}></button>
    ${projectTile(project.name)}
    <span class="grow">
      <span class="titleline"><b>${project.name}</b>${containerTag(project)}</span>
      <span class="muted t-label pathline" title=${project.path}>${project.path}</span>
      <span class=${line.error ? "t-label stateline bad" : "t-label stateline muted"} title=${line.text}>${line.text}</span>
    </span>
    ${icon("chevron-right", "sm muted chevron")}
  </div>`;
}

// The folders that the computer suggests: the projects of development containers.
function suggestionRow(path: string, add: () => void) {
  const name = path.replace(/[/\\]+$/, "").split(/[/\\]/).pop() || path;
  return html`<div class="item suggestion">
    ${projectTile(name)}
    <span class="grow"><code class="path">${path}</code></span>
    <button type="button" class="btn tonal" data-suggestion=${path} @click=${add}>${t("addSuggested")}</button>
  </div>`;
}

function suggestions(list: string[]) {
  if (!list.length) return nothing;
  return html`<section class="group">
    ${groupHeader(t("foundInContainers"), nothing, "h-suggestions")}
    <div class="list" id="suggestionList">${repeat(list, (path) => path, (path) => suggestionRow(path, () => void addProject(path)))}</div>
  </section>`;
}

function openAddProject(): void {
  openSheet({
    title: () => t("addProject"),
    icon: "create-new-folder",
    body: (close) => {
      const list = state.projects?.suggestions ?? [];
      return html`${list.length
          ? html`<div class="list choices" id="addProjectList">${repeat(list, (path) => path, (path) =>
              suggestionRow(path, () => {
                close();
                void addProject(path);
              }),
            )}</div>`
          : html`<p class="t-body muted">${t("addProjectHint")}</p>`}
        <div class="actions"><button type="button" class="btn text" data-autofocus @click=${close}>${t("close")}</button></div>`;
    },
  });
  void loadProjects();
}

const addButton = (id: string, kind: string) =>
  html`<button type="button" class=${"btn " + kind} id=${id} @click=${openAddProject}>${icon("create-new-folder", "sm")}<span>${t("addProject")}</span></button>`;

function list(shown: string | null) {
  const projects = state.projects;
  if (!projects) {
    if (!state.projectsError) return spinner();
    return stateBlock({
      error: true,
      icon: "error",
      title: t("failed"),
      body: state.projectsError,
      actions: html`<button type="button" class="btn" @click=${() => void reloadProjects()}>${t("retry")}</button>`,
    });
  }
  if (!projects.projects.length) {
    return html`${stateBlock({ icon: "folder-code", title: t("noProjects"), body: t("noProjectsBody"), actions: addButton("addFirstProject", "primary") })}
      ${suggestions(projects.suggestions)}`;
  }
  return html`<div class="list" id="projectList">${repeat(projects.projects, (p) => p.path, (p) => listRow(p, p.path === shown))}</div>
    ${suggestions(projects.suggestions)}`;
}

// ---- the details ----

function openTool(tool: ProjectTool, event: Event): void {
  growFrom(event.currentTarget);
  navigate({ page: "toolchain", sdk: tool.sdk, download: false });
}

function trailing(project: Project, tool: ProjectTool) {
  const task = toolTask(state.tasks, state.environment, tool, project.path);
  if (task) {
    const percent = task.progress != null ? Math.round(task.progress * 100) + "%" : "";
    return html`<span class="busy">${percent ? html`<span class="t-label muted">${percent}</span>` : nothing}${spinner(tool.sdk + " " + tool.required, true)}</span>`;
  }
  if (!isMissing(tool)) {
    return html`<span class="fine" role="img" aria-label=${t("toolInEffect")}>${icon("check-circle")}</span>`;
  }
  if (isInstallable(tool)) {
    return html`<button type="button" class="btn tonal" data-install-tool=${tool.sdk} @click=${() => void installTool(tool)}>${t("install")}</button>`;
  }
  return useCandidate(project, tool.sdk, tool.candidates!);
}

// The use of the installed versions that the version of a tool stands for: the newest of them, and the others in the menu of
// a split button.
function useCandidate(project: Project, sdk: string, candidates: string[]) {
  const use = (version: string) => void useInProject(project.path, sdk, version);
  const newest = html`<button type="button" class="btn tonal" data-use-tool=${sdk} @click=${() => use(candidates[0])}>${tf("useVersion", { version: candidates[0] })}</button>`;
  if (candidates.length === 1) return newest;
  const open = (event: Event) =>
    openMenu(
      event.currentTarget as Element,
      candidates.map((version) => ({ icon: "check", label: tf("useVersion", { version }), onclick: () => use(version) })),
    );
  return html`<span class="split">${newest}<button type="button" class="btn tonal" data-use-more=${sdk} aria-haspopup="menu" aria-expanded="false" aria-label=${t("moreVersions") + ": " + sdk} title=${t("moreVersions")} @click=${open}>${icon("keyboard-arrow-down", "sm")}</button></span>`;
}

// The menu of a tool that vfox can take out of the project: one whose plugin is added, while no task works on it.
function toolMenu(project: Project, tool: ProjectTool) {
  if (!tool.plugin || toolTask(state.tasks, state.environment, tool, project.path)) return nothing;
  const open = (event: Event) =>
    openMenu(event.currentTarget as Element, [
      { id: "remove-tool", icon: "close", label: t("removeTool"), onclick: () => void removeTool(project.path, tool.sdk) },
    ]);
  const name = t("actions") + ": " + tool.sdk;
  return html`<button type="button" class="iconbtn" data-tool-menu=${tool.sdk} aria-haspopup="menu" aria-label=${name} title=${t("actions")} @click=${open}>${icon("more-vert")}</button>`;
}

function toolRow(project: Project, tool: ProjectTool) {
  return html`<div class=${tool.plugin ? "item linkrow" : "item"} data-container data-tool=${tool.sdk}>
    ${tool.plugin
      ? html`<button type="button" class="rowopen" aria-label=${tool.sdk + " " + tool.required + ", " + toolDetail(tool)} @click=${(event: Event) => openTool(tool, event)}></button>`
      : nothing}
    ${avatar(tool.sdk)}
    <span class="grow">
      <b><code>${tool.sdk}</code> ${tool.required}</b>
      <span class=${isMissing(tool) ? "t-label bad" : "t-label muted"}>${toolDetail(tool)}</span>
    </span>
    <span class="trail">${trailing(project, tool)}${toolMenu(project, tool)}</span>
  </div>`;
}

/** The dialog that picks an installed version of a plugin, which the project uses then. */
function openAddTool(project: Project): void {
  let plugin = "";
  let version = "";
  const choices = (): InstalledSdk[] => (state.inventory?.installed.value ?? []).filter((sdk) => sdk.Versions?.length);
  // The plugin that the project does not use yet comes first, and the version in use globally.
  const pick = (name: string) => {
    plugin = name;
    const sdk = choices().find((s) => s.Name === name);
    version = (sdk?.HasCurrent ? sdk.Current : sdk?.Versions[0]) ?? "";
  };
  openSheet({
    title: () => t("addTool"),
    icon: "add",
    body: (close) => {
      const sdks = choices();
      if (!sdks.some((s) => s.Name === plugin)) {
        const fresh = sdks.find((s) => !project.tools.some((tool) => tool.sdk === s.Name)) ?? sdks[0];
        if (fresh) pick(fresh.Name);
      }
      const sdk = sdks.find((s) => s.Name === plugin);
      if (!sdk) {
        return html`<p class="t-body muted">${t("noVersions")}</p>
          <div class="actions"><button type="button" class="btn text" data-autofocus @click=${close}>${t("close")}</button></div>`;
      }
      if (!sdk.Versions.includes(version)) pick(plugin);
      const submit = (event: Event) => {
        event.preventDefault();
        close();
        void useInProject(project.path, plugin, version);
      };
      return html`<form @submit=${submit}>
        <div class="field"><label for="toolPlugin">${t("plugin")}</label>
          <select id="toolPlugin" data-autofocus @change=${(event: Event) => {
            pick((event.target as HTMLSelectElement).value);
            update();
          }}>
            ${repeat(sdks, (s) => s.Name, (s) => html`<option value=${s.Name} .selected=${s.Name === plugin}>${s.Name}</option>`)}
          </select>
        </div>
        <div class="field"><label for="toolVersion">${t("version")}</label>
          <select id="toolVersion" @change=${(event: Event) => {
            version = (event.target as HTMLSelectElement).value;
          }}>
            ${repeat(sdk.Versions, (v) => v, (v) => html`<option value=${v} .selected=${v === version}>${v}</option>`)}
          </select>
        </div>
        <div class="actions">
          <button type="button" class="btn text" @click=${close}>${t("cancel")}</button>
          <button type="submit" class="btn primary" id="toolOk">${t("useInProject")}</button>
        </div>
      </form>`;
    },
  });
}

const addToolButton = (project: Project) =>
  html`<button type="button" class="btn tonal" id="addTool" @click=${() => openAddTool(project)}>${icon("add", "sm")}<span>${t("addTool")}</span></button>`;

function body(project: Project) {
  if (project.error) {
    return stateBlock({
      error: true,
      icon: "error",
      title: t("failed"),
      body: project.error,
      actions: project.source === "added"
        ? html`<button type="button" class="btn danger" id="removeFailed" @click=${() => void removeProject(project.path)}>${t("removeFromList")}</button>`
        : undefined,
    });
  }
  if (project.loading && !project.file && !project.tools.length) return spinner();
  if (!project.file) return stateBlock({ icon: "folder-code", title: t("noProjectFileYet"), actions: addToolButton(project) });
  const installable = installableTools(project);
  return html`${installable.length
      ? installing(project)
        ? html`<div class="installing">${spinner(project.name, true)}<span class="t-body muted">${t("running")}</span></div>`
        : html`<button type="button" class="btn primary" id="installMissing" @click=${() => void installMissing(project.path)}>
            ${icon("download", "sm")}<span>${tf("installMissing", { n: installable.length })}</span></button>`
      : nothing}
    ${project.tools.length
      ? html`<div class="list" id="toolList">${repeat(project.tools, (tool) => tool.sdk, (tool) => toolRow(project, tool))}</div>`
      : nothing}
    <div class="row">${addToolButton(project)}</div>`;
}

function detail(path: string | null) {
  if (path === null) return nothing;
  const project = findProject(state.projects, path);
  if (!project) return state.projects ? nothing : spinner();
  const menu = (event: Event) =>
    openMenu(event.currentTarget as Element, [
      { id: "remove", icon: "close", label: t("removeFromList"), danger: true, onclick: () => void removeProject(project.path) },
    ]);
  return html`<div class="detail" id="projectDetail" data-path=${project.path}>
    <div class="detailhead">
      <button type="button" class="iconbtn back" id="projectBack" aria-label=${t("back")} title=${t("back")}
        @click=${() => goUp({ page: "projects", project: null })}>${icon("arrow-back")}</button>
      ${projectTile(project.name, true)}
      <div class="headtext">
        <h2 class="t-title-l">${project.name}</h2>
        ${project.source === "container" ? html`<div class="headtags">${containerTag(project)}</div>` : nothing}
        <code class="path">${project.path}</code>
      </div>
      <div class="headactions">
        <button type="button" class="iconbtn" id="projectRefresh" aria-label=${t("refresh")} title=${t("refresh")} @click=${() => void reloadProjects()}>${icon("refresh")}</button>
        ${project.source === "added"
          ? html`<button type="button" class="iconbtn" id="projectMenu" aria-haspopup="menu" aria-label=${t("actions")} title=${t("actions")} @click=${menu}>${icon("more-vert")}</button>`
          : nothing}
      </div>
    </div>
    ${body(project)}
  </div>`;
}

export function projectsPage() {
  const shown = shownProject();
  const open = state.route.page === "projects" && state.route.project !== null;
  const empty = !!state.projects && !state.projects.projects.length;
  return html`<div class=${"listdetail" + (open ? " detail-open" : "") + (empty ? " none" : "")} id="projectsGrid">
    <div class="listhead">${pageHeader({ title: t("projects"), actions: empty ? undefined : addButton("addProject", "tonal") })}</div>
    <div class="pane-list">${list(shown)}</div>
    <div class="pane-detail">${detail(shown)}</div>
  </div>`;
}
