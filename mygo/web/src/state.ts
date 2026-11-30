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

import type { DoctorReport, Environments, Installer, Inventory, Pairing, Projects, Shells, SystemSDKs, Task, TaskStatus, WebState } from "./api";
import type { Route } from "./route";
import type { Pipeline, Scene } from "./scene";
import { LOCAL } from "./scope";
import type { DetailState } from "./sdk-data";

/** What the doctor of vfox said of the environment last. */
export interface Doctor {
  report: DoctorReport | null;
  error: string;
  loading: boolean;
  /** Whether something changed since the report, which the page asks for again once it shows it. */
  stale: boolean;
}

export function emptyDoctor(): Doctor {
  return { report: null, error: "", loading: false, stale: true };
}

/** What a read of the shells or of the SDKs of the system answered last, as the doctor's. */
export interface Read<T> {
  value: T | null;
  error: string;
  loading: boolean;
  /** Whether something changed since, which the page asks for again once it shows it. */
  stale: boolean;
  /** Whether the next read has the application look again. */
  anew: boolean;
}

export function emptyRead<T>(): Read<T> {
  return { value: null, error: "", loading: false, stale: true, anew: false };
}

// The mutable session state of the single page. One object on purpose: every
// page reads the same inventory, tasks and projects, like the single page it is.
export const state = {
  route: { page: "overview" } as Route,
  /** The destination that the navigation marks, which the tasks keep from where they were opened. */
  destination: "overview" as "overview" | "projects" | "toolchain" | "settings",
  /** The ID of the environment whose vfox the page shows. */
  environment: LOCAL as string,
  environments: null as Environments | null,
  inventory: null as Inventory | null,
  tasks: [] as Task[],
  tasksLoaded: false,
  prevTasks: {} as Record<number, TaskStatus>,
  projects: null as Projects | null,
  projectsError: "",
  /** The folder of the project that the details showed last, which they keep while it is listed. */
  shownProject: null as string | null,
  /** The installations of the conveyor, those of every environment, as the scene said them last. */
  pipeline: null as Pipeline | null,
  /** What the pictures of the overview show of the environment, and whether it could not be read. */
  scene: null as Scene | null,
  sceneFailed: false,
  /** Whether something changed since the scene was read, which the overview asks for again once it shows. */
  sceneStale: true,
  doctor: emptyDoctor(),
  /** The shells of the environment, and the SDKs of its system that vfox does not manage yet. */
  shells: emptyRead<Shells>(),
  system: emptyRead<SystemSDKs>(),
  /** Installing vfox in the environment, which the dialog of the installer reads. */
  installer: emptyRead<Installer>(),
  /** Whether the computer installs vfox, which an older vfox+ does not; null until it says. */
  installable: null as boolean | null,
  /** The plugin whose details the toolchain shows. */
  detail: null as DetailState | null,
  web: null as WebState | null,
  pairing: null as Pairing | null,
  live: false,
  langMode: "system" as string,
};

/** What the pages showed of an environment, which another one starts anew. */
export function forgetEnvironmentData(): void {
  state.inventory = null;
  state.projects = null;
  state.projectsError = "";
  state.shownProject = null;
  state.scene = null;
  state.sceneFailed = false;
  state.sceneStale = true;
  state.doctor = emptyDoctor();
  state.shells = emptyRead();
  state.system = emptyRead();
  state.installer = emptyRead();
  state.detail = null;
}

// setLive notes whether the events of the application arrive; while they do not,
// the page says that it reconnects.
export function setLive(v: boolean): void {
  state.live = v;
  const offline = document.getElementById("offline");
  if (offline) offline.hidden = v;
}
