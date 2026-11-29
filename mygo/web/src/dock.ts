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

// The task dock: a bar at the bottom of the pages that says what runs wherever
// the person is, and opens the list of the tasks. It collapses away when there is
// nothing to say.

import { html, nothing, render } from "lit-html";
import type { Task } from "./api";
import { dockModel, dockPage, SeenFailures, type DockModel, type Memory } from "./dock-model";
import { taskPlace } from "./environment-text";
import { t, tf } from "./i18n";
import { update } from "./render";
import { navigate } from "./router";
import { state } from "./state";
import { taskTitle } from "./task-text";
import { cancelTask } from "./tasks";
import { icon, spinner, wavy } from "./ui";

function memory(): Memory | null {
  try {
    return localStorage;
  } catch {
    return null; /* private mode */
  }
}

let seen: SeenFailures | null = null;

/** The failures that the person has seen. */
export function seenFailures(): SeenFailures {
  seen ??= new SeenFailures(memory());
  return seen;
}

function dismiss(): void {
  seenFailures().see(state.tasks);
  update();
}

function view(model: DockModel) {
  const { task } = model;
  const failed = model.kind === "failed";
  const title = failed
    ? tf("taskFailedTitle", { title: taskTitle(task) })
    : [taskTitle(task), taskPlace(state.environments, task.environment)].filter(Boolean).join(" · ");
  let detail: string;
  if (failed) {
    detail = task.errorMessage || "";
  } else {
    const status =
      task.status === "queued"
        ? t("statusQueued")
        : task.progress != null
          ? tf("downloading", { percent: Math.round(task.progress * 100) })
          : t("running");
    detail = [status, model.running ? tf("nRunning", { n: model.running }) : "", model.queued ? tf("nQueued", { n: model.queued }) : ""]
      .filter(Boolean)
      .join(" · ");
  }
  const open = () => navigate({ page: "tasks" });
  return html`<div class=${"dock " + model.kind} role="region" aria-label=${t("tasks")}>
    <button type="button" class="dockopen" aria-label=${detail ? title + ", " + detail : title} @click=${open}></button>
    <span class="docklead">${failed ? icon("error") : spinner(title, true)}</span>
    <span class="docktext">
      <b class="docktitle" aria-live="polite">${title}</b>
      ${detail ? html`<span class="dockdetail">${detail}</span>` : nothing}
    </span>
    <span class="dockactions">
      ${failed
        ? nothing
        : html`<button type="button" class="iconbtn sm dockcancel" aria-label=${t("cancel")} title=${t("cancel")} @click=${() => cancelTask(task.id)}>${icon("close", "sm")}</button>`}
      <button type="button" class="btn text dockview" @click=${open}>${t("view")}</button>
      ${failed
        ? html`<button type="button" class="iconbtn sm dockdismiss" aria-label=${t("dismiss")} title=${t("dismiss")} @click=${dismiss}>${icon("close", "sm")}</button>`
        : nothing}
    </span>
    ${!failed && task.status === "running" && task.progress != null ? wavy(task.progress, title) : nothing}
  </div>`;
}

/** Whether the dock of the page says that the task failed, among `tasks`: a snack bar would only say it again. */
export function dockSays(tasks: Task[], task: Task): boolean {
  if (!dockPage(state.route.page)) return false;
  const model = dockModel(tasks, seenFailures().has);
  return model?.kind === "failed" && model.task.id === task.id;
}

// What the dock showed last, which it keeps while it collapses.
let last: DockModel | null = null;

export function renderDock(): void {
  const dock = document.getElementById("dock");
  const content = document.getElementById("dockContent");
  if (!dock || !content) return;
  const model = dockPage(state.route.page) ? dockModel(state.tasks, seenFailures().has) : null;
  if (model) last = model;
  dock.classList.toggle("open", !!model);
  dock.inert = !model;
  render(last ? view(model ?? last) : nothing, content);
}
