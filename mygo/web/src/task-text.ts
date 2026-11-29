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

// What the page says of a task.

import type { Task } from "./api";
import { t, type Key } from "./i18n";

// The operations whose message has their own name, and those on plugins, which the
// tasks name in full and the messages by the request that starts them.
const OPERATIONS: Record<string, Key> = {
  install: "install",
  installUse: "installUse",
  uninstall: "uninstall",
  // The use of a version is of the global scope, or of a project.
  use: "taskUse",
  unuse: "unuse",
  addPlugin: "add",
  removePlugin: "remove",
  updatePlugin: "update",
  updateAllPlugins: "updateAll",
  link: "link",
  linkDetect: "linkDetect",
  doctorAdopt: "doctorAdopt",
};

/** "install nodejs@24.11.0" -> "Install nodejs@24.11.0" */
export function taskTitle(task: Pick<Task, "operation" | "sdk" | "version" | "alias">): string {
  const op = task.operation || "";
  const subject = task.sdk ? task.sdk + (task.version ? "@" + task.version : "") : "";
  if (op === "aliasSet" || op === "aliasUnset") {
    return t(op === "aliasSet" ? "taskAliasSet" : "taskAliasUnset")
      .replace("{alias}", () => task.alias || "")
      .replace("{subject}", () => subject);
  }
  const label = OPERATIONS[op] ? t(OPERATIONS[op]) : op;
  return (label.charAt(0).toUpperCase() + label.slice(1) + (subject ? " " + subject : "")).trim();
}

const STATUSES: Record<string, Key> = {
  queued: "statusQueued",
  running: "statusRunning",
  succeeded: "statusDone",
  failed: "statusFailed",
  cancelled: "statusCancelled",
};

/** The status as the page says it, not as the API names it. */
export function statusLabel(status: string): string {
  return STATUSES[status] ? t(STATUSES[status]) : status;
}
