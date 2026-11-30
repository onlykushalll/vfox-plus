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

import { beforeEach, describe, expect, it, vi } from "vitest";
import { snack, type Task, type TaskStatus } from "./api";
import { dockSays } from "./dock";
import { t } from "./i18n";
import { state } from "./state";
import { atWork, orderTasks, waitingPlaces, watchTasks } from "./tasks";

vi.mock("./api", async (original) => ({ ...(await original<typeof import("./api")>()), snack: vi.fn() }));
vi.mock("./dock", () => ({ dockSays: vi.fn(() => false) }));

const task = (status: TaskStatus, errorMessage = ""): Task =>
  ({ id: 1, operation: "install", sdk: "java", version: "21", status, errorMessage, environment: "local" }) as Task;

/** What the snack bars say as a running task ends as `ended`, on `page`. */
function says(ended: Task, page: "overview" | "tasks" = "overview") {
  vi.mocked(snack).mockReset();
  state.route = { page };
  state.prevTasks = { 1: "running" };
  watchTasks([ended]);
  return vi.mocked(snack).mock.calls.map(([message, , , stays]) => [message, !!stays]);
}

describe("how a task ended", () => {
  beforeEach(() => vi.mocked(dockSays).mockReturnValue(false));

  it("says a success, which goes by itself, unless the list of the tasks shows it", () => {
    expect(says(task("succeeded"))).toEqual([[t("taskSucceeded"), false]]);
    expect(says(task("succeeded"), "tasks")).toEqual([]);
  });

  it("says nothing of what the person cancelled", () => {
    expect(says(task("cancelled"))).toEqual([]);
  });

  it("says a failure, with vfox's words, until it is dismissed, unless the dock says it", () => {
    const [[message, stays]] = says(task("failed", "no such version"), "tasks");
    expect(message).toContain("java@21");
    expect(message).toContain("\nno such version");
    expect(stays).toBe(true);
    vi.mocked(dockSays).mockReturnValue(true);
    expect(says(task("failed", "no such version"))).toEqual([]);
  });
});

describe("the order of the tasks", () => {
  const queued = (id: number, environment = "local") => ({ ...task("queued"), id, environment }) as Task;
  // The newest first, as the application lists them.
  const newest = [queued(8), { ...task("running"), id: 7 }, { ...task("failed"), id: 6 }, queued(5, "wsl:Ubuntu"), queued(4), { ...task("succeeded"), id: 3 }, queued(1)];

  it("is that of what runs, then of what waits in the order that it starts in, then of what ended", () => {
    expect(orderTasks(newest).map((t) => t.id)).toEqual([7, 1, 4, 5, 8, 6, 3]);
    expect(waitingPlaces(orderTasks(newest))).toEqual(new Map([[1, 1], [4, 2], [5, 1], [8, 3]]));
  });

  it("names the first that wait on the overview, and counts the rest", () => {
    expect(atWork(newest).listed.map((t) => t.id)).toEqual([7, 1, 4]);
    expect(atWork(newest).more).toBe(2);
    // One more is listed rather than counted.
    expect(atWork(newest.slice(1))).toMatchObject({ more: 0 });
    expect(atWork(newest.slice(1)).listed).toHaveLength(4);
  });
});
