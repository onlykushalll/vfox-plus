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

// How the overview pictures the installations on their way, which the person chooses and the browser keeps
// (docs/en/dev/ui-spec.md#overview): a conveyor, an orbit, a loom, locks or a rhythm.

import type { Key } from "./i18n";
import { update } from "./render";

/** The modes of the picture of the installations, with their icons and names, in the order that the choice offers them. */
export const ACTIVITY_MODES = [
  { mode: "conveyor", icon: "conveyor-belt", label: "activityConveyor" },
  { mode: "orbit", icon: "orbit", label: "activityOrbit" },
  { mode: "loom", icon: "table-rows", label: "activityLoom" },
  { mode: "locks", icon: "water", label: "activityLocks" },
  { mode: "rhythm", icon: "graphic-eq", label: "activityRhythm" },
] as const satisfies readonly { mode: string; icon: string; label: Key }[];

export type ActivityMode = (typeof ACTIVITY_MODES)[number]["mode"];

/** The mode of that name, or the conveyor where there is none. */
export function parseMode(name: unknown): ActivityMode {
  return ACTIVITY_MODES.find((entry) => entry.mode === name)?.mode ?? "conveyor";
}

const STORED = "vfox-plus-activity-view";

// The choice while no storage keeps it, as in private modes.
let chosen: ActivityMode | null = null;

/** The mode that the person chose last, or the conveyor when they chose none. */
export function chosenMode(): ActivityMode {
  if (chosen) return chosen;
  try {
    return parseMode(localStorage.getItem(STORED));
  } catch {
    return "conveyor";
  }
}

/** Keeps the mode that the person chose, and draws the page with it. */
export function chooseMode(mode: ActivityMode): void {
  chosen = mode;
  try {
    localStorage.setItem(STORED, mode);
  } catch {
    /* private mode */
  }
  update();
}
