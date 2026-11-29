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

import { describe, expect, it } from "vitest";
import type { Task, TaskStatus } from "./api";
import { dockModel, dockPage, SeenFailures, taskKey, type Memory } from "./dock-model";
import { LOCAL } from "./scope";

let next = 0;
const task = (status: TaskStatus, more: Partial<Task> = {}): Task => ({
  id: ++next,
  status,
  operation: "install",
  sdk: "nodejs",
  version: "24.11.1",
  progress: null,
  errorMessage: "",
  commandLine: "vfox install nodejs@24.11.1",
  droppedLines: 0,
  hasFullLog: false,
  log: [],
  createdAt: "2026-11-29T10:00:00Z",
  ...more,
});
const none = () => false;

function memory(initial: Record<string, string> = {}): Memory & { stored: Record<string, string> } {
  const stored = { ...initial };
  return { stored, getItem: (key) => stored[key] ?? null, setItem: (key, value) => void (stored[key] = value) };
}

describe("dockPage", () => {
  it("leaves out the overview and the list of the tasks, which show the tasks", () => {
    expect(dockPage("overview")).toBe(false);
    expect(dockPage("tasks")).toBe(false);
    for (const page of ["projects", "toolchain", "registry", "settings"] as const) expect(dockPage(page)).toBe(true);
  });
});

describe("dockModel", () => {
  // The tasks are newest first, as the application lists them.
  it("shows the task that runs in the environment of the page", () => {
    const box = task("running", { environment: "container:abc" });
    const own = task("running");
    const tasks = [box, own];
    expect(dockModel(tasks, LOCAL, none)?.task).toBe(own);
    expect(dockModel(tasks, "container:abc", none)?.task).toBe(box);
  });

  it("shows the task that has run longest when none runs there, and counts the ones that wait", () => {
    const waiting = task("queued");
    const newer = task("running", { environment: "wsl:Ubuntu" });
    const older = task("running", { environment: "container:abc" });
    const model = dockModel([waiting, newer, older], LOCAL, none);
    expect(model).toEqual({ kind: "active", task: older, queued: 1 });
  });

  it("shows the next task that waits when none runs, and does not count it twice", () => {
    const second = task("queued");
    const first = task("queued");
    expect(dockModel([second, first], LOCAL, none)).toEqual({ kind: "active", task: first, queued: 1 });
  });

  it("shows the newest failure that the person has not seen", () => {
    const newest = task("failed", { errorMessage: "no network" });
    const older = task("failed");
    expect(dockModel([task("succeeded"), newest, older], LOCAL, none)).toEqual({ kind: "failed", task: newest, queued: 0 });
    expect(dockModel([newest, older], LOCAL, (t) => t === newest)?.task).toBe(older);
    expect(dockModel([newest, older], LOCAL, () => true)).toBeNull();
  });

  it("shows tasks that go on rather than failures", () => {
    const running = task("running");
    expect(dockModel([task("failed"), running], LOCAL, none)?.task).toBe(running);
  });

  it("is away when there is nothing to say", () => {
    expect(dockModel([], LOCAL, none)).toBeNull();
    expect(dockModel([task("succeeded"), task("cancelled")], LOCAL, none)).toBeNull();
  });
});

describe("SeenFailures", () => {
  it("remembers the failures that were seen, in the memory of the browser", () => {
    const kept = memory();
    const failed = task("failed");
    const seen = new SeenFailures(kept);
    expect(seen.has(failed)).toBe(false);
    expect(seen.see([failed, task("running")])).toBe(true);
    expect(seen.has(failed)).toBe(true);
    expect(seen.see([failed])).toBe(false);
    expect(new SeenFailures(kept).has(failed)).toBe(true);
  });

  it("tells a task from an older one of the same number, which the application counts anew when it starts", () => {
    const before = task("failed", { id: 1, createdAt: "2026-11-28T09:00:00Z" });
    const after = task("failed", { id: 1, createdAt: "2026-11-29T09:00:00Z" });
    const seen = new SeenFailures(memory());
    seen.see([before]);
    expect(taskKey(before)).not.toBe(taskKey(after));
    expect(seen.has(after)).toBe(false);
  });

  it("keeps the newest ones", () => {
    const kept = memory();
    const seen = new SeenFailures(kept);
    const many = Array.from({ length: 300 }, () => task("failed"));
    seen.see(many);
    expect(seen.has(many[0])).toBe(false);
    expect(seen.has(many[299])).toBe(true);
    expect(JSON.parse(Object.values(kept.stored)[0])).toHaveLength(200);
  });

  it("works without a memory, and with one that is broken", () => {
    const refusing: Memory = {
      getItem: () => {
        throw new Error("refused");
      },
      setItem: () => {
        throw new Error("refused");
      },
    };
    for (const kept of [null, refusing, memory({ "vfox-plus-seen-failures": "{not json" }), memory({ "vfox-plus-seen-failures": '{"a":1}' })]) {
      const seen = new SeenFailures(kept);
      const failed = task("failed");
      expect(seen.see([failed])).toBe(true);
      expect(seen.has(failed)).toBe(true);
    }
  });
});
