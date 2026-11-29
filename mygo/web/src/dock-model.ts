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

// What the task dock shows (docs/en/dev/design-system.md#task-dock): the task
// that runs while tasks are queued or running, and else the newest failure that
// the person has not seen.

import type { Task } from "./api";
import type { Page } from "./route";
import { LOCAL } from "./scope";

export interface DockModel {
  kind: "active" | "failed";
  task: Task;
  /** How many more tasks wait. */
  queued: number;
}

/** The dock is on every page but the overview, which lists the tasks that go on, and the list of the tasks. */
export function dockPage(page: Page): boolean {
  return page !== "overview" && page !== "tasks";
}

/**
 * What the dock shows, or nothing. The tasks are newest first. While tasks go
 * on, it shows the one that runs in the environment of the page, else the one
 * that has run longest, else the next that waits.
 */
export function dockModel(tasks: Task[], environment: string, seen: (task: Task) => boolean): DockModel | null {
  const running = tasks.filter((task) => task.status === "running");
  const waiting = tasks.filter((task) => task.status === "queued");
  if (running.length || waiting.length) {
    const here = running.find((task) => (task.environment || LOCAL) === environment);
    const task = here ?? running[running.length - 1] ?? waiting[waiting.length - 1];
    return { kind: "active", task, queued: waiting.filter((other) => other !== task).length };
  }
  const failure = tasks.find((task) => task.status === "failed" && !seen(task));
  return failure ? { kind: "failed", task: failure, queued: 0 } : null;
}

/** A task as the memory of the seen failures names it: its ID, which the application counts anew when it starts, and when it was made. */
export function taskKey(task: Pick<Task, "id" | "createdAt">): string {
  return task.id + "@" + (task.createdAt ?? "");
}

/** Where the seen failures are kept: localStorage, or nothing in private modes. */
export type Memory = Pick<Storage, "getItem" | "setItem">;

const STORED = "vfox-plus-seen-failures";
// The queue of the application keeps fifty finished tasks of each environment.
const KEPT = 200;

/** The failures that the person has seen: since they opened the list of tasks, or dismissed the dock. */
export class SeenFailures {
  private keys: string[];

  constructor(private memory: Memory | null) {
    let stored: unknown;
    try {
      stored = JSON.parse(memory?.getItem(STORED) || "[]");
    } catch {
      stored = [];
    }
    this.keys = Array.isArray(stored) ? stored.filter((key): key is string => typeof key === "string") : [];
  }

  has = (task: Pick<Task, "id" | "createdAt">): boolean => this.keys.includes(taskKey(task));

  /** Marks every failure of the tasks as seen; whether one was new. */
  see(tasks: Task[]): boolean {
    const found = tasks.filter((task) => task.status === "failed" && !this.has(task)).map(taskKey);
    if (!found.length) return false;
    this.keys = [...this.keys, ...found].slice(-KEPT);
    try {
      this.memory?.setItem(STORED, JSON.stringify(this.keys));
    } catch {
      /* a memory that is full or refused */
    }
    return true;
  }
}
