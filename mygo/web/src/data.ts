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

// What the pages read from the application: the inventory, the projects and the
// doctor of the environment that is shown, and the tasks of every environment.
// The events of the application say what changed, and a burst of them reads each
// once more, not once for each.

import { api, messageOf, showError, type DoctorReport, type Inventory, type Projects, type Task } from "./api";
import { update } from "./render";
import type { Scene } from "./scene";
import { state } from "./state";
import { applyTheme, type Theme } from "./theme";

/**
 * Runs `load` once at a time for what `key` names, such as the environment that is shown: a call while it runs makes it
 * run once more when it is done, for what changed meanwhile, and a call for another key runs at once, without waiting
 * for a slow answer about the last one.
 */
export function coalesced(load: () => Promise<void>, key: () => string = () => ""): () => Promise<void> {
  const runs = new Map<string, { again: boolean; done: Promise<void> }>();
  return () => {
    const name = key();
    const running = runs.get(name);
    if (running) {
      running.again = true;
      return running.done;
    }
    const run = { again: false, done: Promise.resolve() };
    runs.set(name, run);
    run.done = (async () => {
      try {
        do {
          run.again = false;
          await load();
        } while (run.again && key() === name);
      } finally {
        runs.delete(name);
      }
    })();
    return run.done;
  };
}

// What the loads of the environment that is shown are named by.
const shownEnvironment = () => state.environment;

/** The inventory with an empty list in the place of the versions that a plugin without any has none of (null). */
export function normalizeInventory(inventory: Inventory): Inventory {
  for (const sdk of inventory.installed?.value ?? []) sdk.Versions ??= [];
  return inventory;
}

type Listener = () => void;

const inventoryListeners: Listener[] = [];
const taskListeners: ((tasks: Task[]) => void)[] = [];

/** Calls `listener` after each inventory that was read. */
export function onInventory(listener: Listener): void {
  inventoryListeners.push(listener);
}

/** Calls `listener` with each list of the tasks, before the page shows it. */
export function onTasks(listener: (tasks: Task[]) => void): void {
  taskListeners.push(listener);
}

async function readInventory(query = ""): Promise<void> {
  // An answer about another environment than the one that is shown by then is dropped.
  const environment = state.environment;
  try {
    const inventory = normalizeInventory((await api(`/api/inventory${query}`)) as Inventory);
    if (environment !== state.environment) return;
    state.inventory = inventory;
    inventoryListeners.forEach((listener) => listener());
    update();
  } catch (error) {
    if (environment === state.environment) showError(messageOf(error));
  }
}

export const loadInventory = coalesced(() => readInventory(), shownEnvironment);
/** Reads the installed plugins anew, as the application asks vfox again, such as after a change that it did not make. */
export const reloadInstalled = coalesced(() => readInventory("?refresh=installed"), shownEnvironment);
/** Reads the plugin registry anew, and the installed plugins with it. */
export const reloadRegistry = coalesced(() => readInventory("?refresh=registry"), shownEnvironment);

export const loadTasks = coalesced(async () => {
  try {
    const tasks = (await api("/api/tasks")) as Task[];
    taskListeners.forEach((listener) => listener(tasks));
    state.tasks = tasks;
    state.tasksLoaded = true;
    update();
  } catch (error) {
    showError(messageOf(error));
  }
});

async function readProjects(query = ""): Promise<void> {
  const environment = state.environment;
  try {
    const projects = (await api(`/api/projects${query}`)) as Projects;
    if (environment !== state.environment) return;
    state.projects = projects;
    state.projectsError = "";
  } catch (error) {
    if (environment !== state.environment) return;
    state.projectsError = messageOf(error);
  }
  update();
}

export const loadProjects = coalesced(() => readProjects(), shownEnvironment);
/** Reads the projects anew, with what their .vfox.toml files say now: they change by hand, too. */
export const reloadProjects = coalesced(() => readProjects("?refresh=true"), shownEnvironment);

export const loadDoctor = coalesced(async () => {
  const environment = state.environment;
  const doctor = state.doctor;
  doctor.loading = true;
  doctor.stale = false;
  update();
  try {
    const report = (await api("/api/doctor")) as DoctorReport;
    if (environment !== state.environment || doctor !== state.doctor) return;
    doctor.report = report;
    doctor.error = "";
  } catch (error) {
    if (environment !== state.environment || doctor !== state.doctor) return;
    doctor.report = null;
    doctor.error = messageOf(error);
  }
  doctor.loading = false;
  update();
}, shownEnvironment);

/** Reads what the pictures of the overview show of the environment; the one that was read stays where that fails. */
export const loadScene = coalesced(async () => {
  const environment = state.environment;
  try {
    const scene = (await api("/api/scene")) as Scene;
    if (environment !== state.environment) return;
    state.scene = scene;
    state.pipeline = scene.pipeline;
    state.sceneFailed = false;
  } catch {
    if (environment !== state.environment) return;
    state.sceneFailed = true;
  }
  update();
}, shownEnvironment);

/** Has the overview read the scene again, as soon as it shows it. */
export function sceneChanged(): void {
  state.sceneStale = true;
  update();
}

/** Reads the colours of the application, which the page takes on. */
export const loadTheme = coalesced(async () => {
  try {
    applyTheme((await api("/api/theme")) as Theme);
  } catch {
    /* the page keeps its colours */
  }
});

/** Reads everything that the pages show again; anew has the application read the projects again, too. */
export function refreshAll(anew = false): Promise<unknown> {
  state.doctor.stale = true;
  state.sceneStale = true;
  update();
  return Promise.all([anew ? reloadInstalled() : loadInventory(), loadTasks(), anew ? reloadProjects() : loadProjects()]);
}
