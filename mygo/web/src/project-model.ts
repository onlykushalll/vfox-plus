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

// What the pages say of the projects: the versions that their .vfox.toml asks
// for, which of them vfox puts in effect, and what puts the others right.

import type { Project, ProjectTool, Projects, Task } from "./api";
import { t, tf, tn } from "./i18n";
import { LOCAL } from "./scope";

/** Whether vfox cannot put a version in effect. */
export function isMissing(tool: ProjectTool): boolean {
  return !tool.current;
}

/** Whether installing the required version puts the tool right: it is missing, and no installed version stands for it. */
export function isInstallable(tool: ProjectTool): boolean {
  return isMissing(tool) && !tool.candidates?.length;
}

export function missingTools(project: Project): ProjectTool[] {
  return project.tools.filter(isMissing);
}

export function installableTools(project: Project): ProjectTool[] {
  return project.tools.filter(isInstallable);
}

/** The state of a project in the list of projects. */
export interface ProjectState {
  text: string;
  /** Whether it is something to put right, which the error colour marks. */
  error: boolean;
}

export function projectState(project: Project): ProjectState {
  if (project.error) return { text: project.error, error: true };
  if (project.loading && !project.tools.length) return { text: t("loading"), error: false };
  if (!project.file) return { text: t("noProjectFile"), error: false };
  const missing = missingTools(project).length;
  if (missing) return { text: tf("nMissing", { n: missing }), error: true };
  return { text: tn("oneTool", "nTools", project.tools.length), error: false };
}

/** The projects that something is missing in. */
export function projectsWithMissing(projects: Projects | null): Project[] {
  return (projects?.projects ?? []).filter((p) => !p.error && missingTools(p).length > 0);
}

/** The title of a project that misses versions, in "Needs attention". */
export function missingTitle(project: Project): string {
  return tn("missingOne", "missingMany", missingTools(project).length, { name: project.name });
}

/** The versions that a project misses, as `nodejs 22, golang 1.27.0`. */
export function missingList(project: Project): string {
  return missingTools(project)
    .map((tool) => tool.sdk + " " + tool.required)
    .join(t("listSeparator"));
}

/** A tool as the "In use" list says it: the version in effect, or the one that is required and missing. */
export function toolInUse(tool: ProjectTool): { text: string; missing: boolean } {
  return { text: tool.sdk + " " + (tool.current || tool.required), missing: isMissing(tool) };
}

/** The projects that have a .vfox.toml, which "In use" lists. */
export function projectsWithFile(projects: Projects | null): Project[] {
  return (projects?.projects ?? []).filter((p) => p.file && !p.error);
}

/** The second line of a tool in the details of a project. */
export function toolDetail(tool: ProjectTool): string {
  if (!isMissing(tool)) return tf("toolUses", { version: tool.current || "" });
  if (tool.candidates?.length) return tf("toolCandidates", { versions: tool.candidates.join(t("listSeparator")) });
  return t(tool.plugin ? "toolNotInstalled" : "toolPluginNotAdded");
}

const ACTIVE = new Set(["queued", "running"]);

/**
 * The task of a tool of the project in `path`, if one is queued or runs in the
 * environment: the installation of the required version, the use of one of the
 * candidates in the project, or the removal of the tool from it.
 */
export function toolTask(tasks: Task[], environment: string, tool: ProjectTool, path: string): Task | undefined {
  return tasks.find(
    (task) =>
      ACTIVE.has(task.status) &&
      (task.environment || LOCAL) === environment &&
      task.sdk === tool.sdk &&
      (((task.operation === "install" || task.operation === "installUse") && task.version === tool.required) ||
        (task.operation === "use" && task.path === path && !!tool.candidates?.includes(task.version)) ||
        (task.operation === "unuse" && task.path === path)),
  );
}

/** The names of the projects that use a version of a plugin. */
export function projectsUsing(projects: Projects | null, sdk: string, version: string): string[] {
  return (projects?.projects ?? [])
    .filter((p) => p.tools.some((tool) => tool.sdk === sdk && tool.current === version))
    .map((p) => p.name);
}

/** The project of a folder. */
export function findProject(projects: Projects | null, path: string | null): Project | undefined {
  return path === null ? undefined : projects?.projects.find((p) => p.path === path);
}

/** The project that the details show beside the list when none was chosen: the first that misses a version, else the first. */
export function defaultProject(projects: Projects | null): Project | undefined {
  const list = projects?.projects ?? [];
  return list.find((p) => !p.error && missingTools(p).length > 0) ?? list[0];
}
