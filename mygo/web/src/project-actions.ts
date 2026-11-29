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

// What the pages ask the application to do with the projects.

import { api, messageOf, showError, type Project, type Projects, type ProjectTool } from "./api";
import { loadProjects, loadTasks } from "./data";
import { installableTools, toolTask } from "./project-model";
import { update } from "./render";
import { navigate } from "./router";
import { state } from "./state";
import { runTask } from "./tasks";
import { growFrom } from "./transition";

/** Opens a project, growing from the element that was activated. */
export function openProject(path: string, from: EventTarget | null = null): void {
  growFrom(from);
  navigate({ page: "projects", project: path });
}

/** Queues the installation of every version of a project that only installing puts right. */
export async function installMissing(path: string): Promise<void> {
  try {
    await api("/api/projects/install", { method: "POST", body: JSON.stringify({ path }) });
  } catch (error) {
    showError(messageOf(error));
  }
  await loadTasks();
}

/** Whether every version that installing puts right is being installed. */
export function installing(project: Project): boolean {
  const tools = installableTools(project);
  return tools.length > 0 && tools.every((tool) => !!toolTask(state.tasks, state.environment, tool, project.path));
}

export function installTool(tool: ProjectTool): Promise<boolean> {
  return runTask({ operation: "install", sdk: tool.sdk, version: tool.required });
}

/** Queues the use of a version in a project. */
export function useInProject(path: string, sdk: string, version: string): Promise<boolean> {
  return runTask({ operation: "use", sdk, version, scope: "project", path });
}

/** Queues the removal of a tool from the .vfox.toml of a project. */
export function removeTool(path: string, sdk: string): Promise<boolean> {
  return runTask({ operation: "unuse", sdk, scope: "project", path });
}

/** Adds a folder that the computer suggests, and opens it. */
export async function addProject(path: string): Promise<boolean> {
  const environment = state.environment;
  try {
    const projects = (await api("/api/projects", { method: "POST", body: JSON.stringify({ path }) })) as Projects;
    if (environment !== state.environment) return false;
    state.projects = projects;
    update();
    openProject(path);
    return true;
  } catch (error) {
    showError(messageOf(error));
    await loadProjects();
    return false;
  }
}

/** Forgets a project that was added; its files stay. */
export async function removeProject(path: string): Promise<void> {
  const environment = state.environment;
  try {
    const projects = (await api("/api/projects?path=" + encodeURIComponent(path), { method: "DELETE" })) as Projects;
    if (environment !== state.environment) return;
    state.projects = projects;
    update();
    if (state.route.page === "projects" && state.route.project === path) navigate({ page: "projects", project: null }, { replace: true, back: true });
  } catch (error) {
    showError(messageOf(error));
    await loadProjects();
  }
}
