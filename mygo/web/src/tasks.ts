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

// The tasks of vfox: their rows with the output, the list of all of them, and
// what the page asks the application to do.

import { html, nothing } from "lit-html";
import { repeat } from "lit-html/directives/repeat.js";
import { api, copyText, messageOf, showError, snack, type RunRequest, type Task } from "./api";
import { loadTasks } from "./data";
import { dockSays } from "./dock";
import { taskPlace } from "./environment-text";
import { t, tf, tn } from "./i18n";
import { update } from "./render";
import { goBack, navigate } from "./router";
import { state } from "./state";
import { statusLabel, taskTitle } from "./task-text";
import { avatar, icon, pageHeader, spinner, stateBlock, wavy } from "./ui";

export function isActive(task: Pick<Task, "status">): boolean {
  return task.status === "queued" || task.status === "running";
}

/** Whether a task of the environment that is shown adds the plugin of this name, and waits or runs. */
export function addingPlugin(name: string): boolean {
  return state.tasks.some((task) => isActive(task) && (task.environment || "local") === state.environment && task.operation === "addPlugin" && task.sdk === name);
}

const STATUS: Record<Task["status"], { icon: string }> = {
  queued: { icon: "hourglass-empty" },
  running: { icon: "schedule" },
  succeeded: { icon: "task-alt" },
  failed: { icon: "error" },
  cancelled: { icon: "close" },
};

function statusIcon(status: Task["status"]): string {
  return STATUS[status]?.icon ?? STATUS.queued.icon;
}

/** The output of a task whose row is open: the answer of the application, or why there is none. */
interface Output {
  task: Task | null;
  error: string;
  loading: boolean;
  again: boolean;
}

const outputs = new Map<number, Output>();

async function readOutput(id: number): Promise<void> {
  const output = outputs.get(id);
  if (!output) return;
  if (output.loading) {
    output.again = true;
    return;
  }
  output.loading = true;
  try {
    output.task = (await api("/api/tasks/" + id)) as Task;
    output.error = "";
  } catch (error) {
    output.error = messageOf(error);
  }
  output.loading = false;
  update();
  if (output.again) {
    output.again = false;
    await readOutput(id);
  }
}

/** Opens the output of a task, or closes it. */
export function toggleOutput(id: number): void {
  if (outputs.delete(id)) {
    update();
    return;
  }
  outputs.set(id, { task: null, error: "", loading: false, again: false });
  update();
  void readOutput(id);
}

/** Reads the output of the open rows again where the tasks changed, and forgets that of the tasks that are gone. */
export function refreshOutputs(tasks: Task[]): void {
  for (const [id, output] of outputs) {
    const task = tasks.find((other) => other.id === id);
    if (!task) outputs.delete(id);
    else if (isActive(task) || output.task?.status !== task.status) void readOutput(id);
  }
}

function outputView(task: Task, output: Output) {
  const detail = output.task;
  if (!detail) {
    return html`<div class="tasklog">${output.error ? html`<p class="bad">${output.error}</p>` : spinner(t("loading"), true)}</div>`;
  }
  const log = (detail.log ?? []).join("\n");
  return html`<div class="tasklog">
    <p class="muted"><code>${detail.commandLine}</code></p>
    ${detail.droppedLines ? html`<p class="muted">${tn("droppedOne", "droppedMany", detail.droppedLines)}</p>` : nothing}
    ${detail.hasFullLog
      ? html`<div class="row"><a class="btn text" download href=${"/api/tasks/" + task.id + "/log"}>${t("downloadLog")}</a></div>`
      : nothing}
    ${log ? html`<pre class="log" tabindex="0">${log}</pre>` : nothing}
    <div class="row">
      ${isActive(task) ? html`<button type="button" class="btn danger" data-cancel=${task.id} @click=${() => cancelTask(task.id)}>${t("cancel")}</button>` : nothing}
      ${task.status === "failed" || task.status === "cancelled"
        ? html`<button type="button" class="btn" data-retry=${task.id} @click=${() => retryTask(task.id)}>${t("retry")}</button>`
        : nothing}
      <span class="grow"></span>
      <button type="button" class="iconbtn sm" aria-label=${t("copy")} title=${t("copy")} @click=${() => copyText(log)}>${icon("content-copy", "sm")}</button>
    </div>
  </div>`;
}

/**
 * The tasks, listed the newest first, as the lists show them (core.OrderTasks of the application): those that run, then
 * those that wait, in the order that they start in, then those that ended, the newest first.
 */
export function orderTasks(tasks: Task[]): Task[] {
  const running = tasks.filter((task) => task.status === "running");
  const waiting = tasks.filter((task) => task.status === "queued").reverse();
  return [...running, ...waiting, ...tasks.filter((task) => !isActive(task))];
}

/** The places in line of the tasks that wait, from 1, by their IDs, in each environment on its own; of ordered tasks. */
export function waitingPlaces(ordered: Task[]): Map<number, number> {
  const next = new Map<string, number>();
  const places = new Map<number, number>();
  for (const task of ordered) {
    if (task.status !== "queued") continue;
    const line = task.environment ?? "";
    next.set(line, (next.get(line) ?? 0) + 1);
    places.set(task.id, next.get(line)!);
  }
  return places;
}

/** How many tasks that wait a list of the tasks at work names. */
const WAITING_LISTED = 2;

/**
 * What the overview lists of the tasks that run and wait (core.AtWork of the application): all that run and the first few
 * that wait, and how many more wait. One more task is listed rather than counted.
 */
export function atWork(tasks: Task[]): { listed: Task[]; more: number } {
  const ordered = orderTasks(tasks).filter(isActive);
  const waiting = ordered.filter((task) => task.status === "queued").length;
  let shown = Math.min(waiting, WAITING_LISTED);
  if (waiting - shown === 1) shown = waiting;
  return { listed: ordered.slice(0, ordered.length - waiting + shown), more: waiting - shown };
}

// What a row of a task starts with: its place in line while it waits, its status while it runs or where it failed, and
// else the avatar of the plugin that it was about, which tells the rows of many installations apart.
function leading(task: Task, place: number | undefined) {
  if (task.status === "queued" && place) return html`<span class="tstatus place" aria-hidden="true">${place}</span>`;
  if (task.sdk && task.status !== "running" && task.status !== "failed" && task.status !== "queued") return avatar(task.sdk);
  return html`<span class=${"tstatus " + task.status}>${icon(statusIcon(task.status))}</span>`;
}

/** A task as a row of a list, with its output when the row is open. */
export function taskRow(task: Task, place?: number) {
  const output = outputs.get(task.id);
  const percent = task.status === "running" && task.progress != null ? Math.round(task.progress * 100) + "%" : "";
  const line = [taskPlace(state.environments, task.environment), statusLabel(task.status), percent].filter(Boolean).join(" · ");
  return html`<button type="button" class="taskrow" data-open=${task.id} aria-expanded=${!!output} @click=${() => toggleOutput(task.id)}>
      ${leading(task, place)}
      <span class="grow">
        <b>${taskTitle(task)}</b>
        <span class="muted">${line}</span>
        ${task.status === "running" ? wavy(task.progress ?? null, taskTitle(task)) : nothing}
      </span>
      ${icon("keyboard-arrow-down", "sm muted turn")}
    </button>
    ${output ? outputView(task, output) : nothing}`;
}

/**
 * The list of the tasks, or of some of them, those that wait with their places in line, and at its end how many more are
 * queued than it lists, which leads to all of them; none for 0.
 */
export function taskList(tasks: Task[], id?: string, more = 0) {
  const places = waitingPlaces(orderTasks(state.tasks));
  const rest = more
    ? html`<button type="button" class="taskrow" data-more-queued @click=${() => navigate({ page: "tasks" })}>
        <span class="tstatus queued">${icon("hourglass-empty")}</span><span class="grow"><b>${tf("tasksMoreQueued", { n: more })}</b></span>${icon("chevron-right", "sm muted")}
      </button>`
    : nothing;
  return html`<div class="list grouped tasklist" id=${id ?? "taskList"}>${repeat(tasks, (task) => task.id, (task) => taskRow(task, places.get(task.id)))}${rest}</div>`;
}

/** The list of all tasks, which a back button leaves to where it was opened from. */
export function tasksPage() {
  const finished = state.tasks.some((task) => !isActive(task));
  return html`${pageHeader({
    title: t("tasks"),
    back: () => goBack({ page: "overview" }),
    actions: html`<button type="button" class="btn text" id="clearBtn" ?disabled=${!finished} @click=${clearFinished}>
      ${icon("check-circle", "sm")}<span>${t("clear")}</span>
    </button>`,
  })}
  ${!state.tasksLoaded ? spinner() : state.tasks.length ? taskList(orderTasks(state.tasks)) : stateBlock({ icon: "pending-actions", title: t("noTasks") })}`;
}

/** Queues a task; whether the application took it. The dock and the rows then show it. */
export async function runTask(request: RunRequest): Promise<boolean> {
  try {
    await api("/api/tasks", { method: "POST", body: JSON.stringify(request) });
  } catch (error) {
    showError(messageOf(error));
    return false;
  }
  await loadTasks();
  return true;
}

async function change(path: string, method: "POST" | "DELETE"): Promise<void> {
  try {
    await api(path, { method });
  } catch (error) {
    showError(messageOf(error));
  }
  await loadTasks();
}

export function cancelTask(id: number): Promise<void> {
  return change("/api/tasks/" + id + "/cancel", "POST");
}

export function retryTask(id: number): Promise<void> {
  return change("/api/tasks/" + id + "/retry", "POST");
}

export function clearFinished(): Promise<void> {
  return change("/api/tasks/finished", "DELETE");
}

/**
 * Says in a snack bar how the tasks that went on ended: a success, which goes by itself, unless the list of the tasks
 * shows it; a failure, which stays, unless the dock of the page says it. A cancellation, which the person asked for, is
 * not said.
 */
export function watchTasks(tasks: Task[]): void {
  for (const task of tasks) {
    const previous = state.prevTasks[task.id];
    if (!previous || !isActive({ status: previous }) || isActive(task) || task.status === "cancelled") continue;
    const failed = task.status === "failed";
    if (failed ? dockSays(tasks, task) : state.route.page === "tasks") continue;
    const place = taskPlace(state.environments, task.environment);
    const message = failed ? [tf("taskFailedTitle", { title: taskTitle(task) }), task.errorMessage].filter(Boolean).join("\n") : t("taskSucceeded");
    snack((place ? place + ": " : "") + message, t("view"), () => navigate({ page: "tasks" }), failed);
  }
  state.prevTasks = Object.fromEntries(tasks.map((task) => [task.id, task.status]));
}
