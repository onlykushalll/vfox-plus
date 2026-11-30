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

// What a row of the installed versions of a plugin says besides its name.

import type { InstalledSdk, Projects, Task } from "./api";
import { aliasesOf, type VersionAlias } from "./dom";
import { t, tf } from "./i18n";
import { projectsUsing } from "./project-model";
import { LOCAL } from "./scope";

export interface VersionTag {
  /** What the tag says: that the version is the global one, that a project uses it, how it came, or an alias. */
  kind: "global" | "project" | "linked" | "copy" | "alias";
  label: string;
}

/** Whether a version is the one in use globally. */
export function isGlobal(sdk: InstalledSdk, version: string): boolean {
  return sdk.HasCurrent && sdk.Current === version;
}

/** The directory that a linked version points to, if it is one. */
export function linkedTarget(sdk: InstalledSdk, version: string): string {
  return sdk.Marks?.[version]?.LinkedTo ?? "";
}

/** Whether vfox can replace a version with a fresh copy: not one that links to a directory, which is not vfox's. */
export function canReinstall(sdk: InstalledSdk, version: string): boolean {
  return linkedTarget(sdk, version) === "";
}

/** The tags of an installed version: Global, the projects that use it, Linked, Copy of, and its aliases. */
export function versionTags(sdk: InstalledSdk, version: string, projects: Projects | null, aliases: VersionAlias[]): VersionTag[] {
  const tags: VersionTag[] = [];
  const marks = sdk.Marks?.[version];
  if (isGlobal(sdk, version)) tags.push({ kind: "global", label: t("global") });
  for (const name of projectsUsing(projects, sdk.Name, version)) tags.push({ kind: "project", label: tf("inProject", { project: name }) });
  if (marks?.LinkedTo) tags.push({ kind: "linked", label: t("linked") });
  if (marks?.CopyOf) tags.push({ kind: "copy", label: tf("copyOf", { version: marks.CopyOf }) });
  // vfox lists an alias on the version that it names, and `vfox alias list` too: each is said once.
  const names = new Set([...(marks?.Aliases ?? []), ...aliasesOf(aliases, sdk.Name, version)]);
  for (const alias of names) tags.push({ kind: "alias", label: "@" + alias });
  return tags;
}

const ACTIVE = new Set(["queued", "running"]);

/** The task that is queued or runs on a version of a plugin of an environment, if one is. */
export function versionTask(tasks: Task[], environment: string, sdk: string, version: string): Task | undefined {
  return tasks.find(
    (task) => ACTIVE.has(task.status) && (task.environment || LOCAL) === environment && task.sdk === sdk && task.version === version,
  );
}
