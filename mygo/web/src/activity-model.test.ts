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
import {
  activityFrame,
  addNote,
  elapsed,
  fillFront,
  moves,
  newMemory,
  NOTE_BURST,
  NOTE_FALL,
  remember,
  seeded,
  smooth,
  STAGES,
  type ActivityMemory,
  type Note,
} from "./activity-model";
import { ACTIVITY_MODES, type ActivityMode } from "./activity-view";
import { shownParcel, type Parcel, type Pipeline } from "./scene";
import { Motions } from "./spring";

const parcel = (over: Partial<Parcel> = {}): Parcel => ({ task: 2, environment: "local", sdk: "java", version: "21-tem", status: "running", ...over });
const current = (over: Partial<Parcel> = {}): Pipeline => ({ current: parcel(over), queue: [], ended: [] });
const ended = (over: Partial<Parcel>): Pipeline => ({ queue: [], ended: [parcel(over)] });

/** The frame of a mode of a pipeline that has just appeared, at `now`. */
function frame(pipeline: Pipeline, now = 0, options: { mode?: ActivityMode; still?: boolean; memory?: ActivityMemory } = {}) {
  const { mode = "orbit", still = false, memory = newMemory() } = options;
  remember(memory, shownParcel(pipeline), now);
  return activityFrame(mode, pipeline, memory, new Motions(() => still), now, { text: 1, still });
}

describe("what a picture remembers", () => {
  it("is that the motion of what happened before it appeared is over", () => {
    const memory = newMemory();
    remember(memory, parcel({ status: "succeeded", stage: "done" }), 1000);
    expect(memory).toMatchObject({ since: null, ended: null, station: 4, seen: true, notes: [] });
  });

  it("is when the parcel reached a station, and when its task ended", () => {
    const memory = newMemory();
    remember(memory, parcel(), 0);
    remember(memory, parcel({ stage: "download" }), 100);
    expect(memory).toMatchObject({ station: 1, since: 100, ended: null });
    remember(memory, parcel({ stage: "download", progress: 0.5 }), 200);
    expect(memory.since).toBe(100);
    remember(memory, parcel({ status: "failed", stage: "download" }), 300);
    expect(memory).toMatchObject({ status: "failed", ended: 300 });
  });

  it("starts anew with another installation, which moves from now", () => {
    const memory = newMemory();
    remember(memory, parcel({ status: "succeeded" }), 0);
    expect(remember(memory, parcel({ task: 3 }), 500)).toBe(true);
    expect(memory).toMatchObject({ task: 3, since: 500, ended: null, station: 0 });
    // One that appears already over ends from the moment that the picture learns of it.
    expect(remember(memory, parcel({ task: 4, status: "failed", stage: "verify" }), 900)).toBe(true);
    expect(memory).toMatchObject({ task: 4, since: 900, status: "failed" });
    expect(remember(memory, parcel({ task: 4, status: "failed", stage: "verify" }), 950)).toBe(false);
  });

  it("is a note for each line that vfox says, and for each step of the download, while it works", () => {
    const memory = newMemory();
    const at = (now: number, over: Partial<Parcel>) => remember(memory, parcel({ stage: "download", ...over }), now);
    at(0, { line: "Resolving", progress: 0 });
    // The parcel that appears has said what it said: no note for it.
    expect(memory.notes).toEqual([]);
    at(500, { line: "Downloading", progress: 0.1 });
    expect(memory.notes).toEqual([{ lane: 1, born: 500 }]);
    // What comes in one go is one note, and what does not change is none.
    at(520, { line: "Downloading", progress: 0.2 });
    at(900, { line: "Downloading", progress: 0.2 });
    expect(memory.notes).toHaveLength(1);
    at(1200, { line: "Downloading", progress: 0.3 });
    expect(memory.notes).toHaveLength(2);
    // The notes that are over are dropped.
    at(5000, { line: "Verifying", progress: 1 });
    expect(memory.notes).toEqual([{ lane: 1, born: 5000 }]);
    // An installation that has ended says nothing more.
    remember(memory, parcel({ status: "succeeded", line: "Install success!", progress: 1 }), 6000);
    expect(memory.notes).toHaveLength(1);
  });

  it("keeps the latest eight notes", () => {
    const notes = Array.from({ length: 20 }, (_, i) => i * 200).reduce((kept: Note[], born) => addNote(kept, { lane: 0, born: born / 20 + 0 }), []);
    expect(notes.length).toBeLessThanOrEqual(8);
    const spread = Array.from({ length: 20 }, (_, i) => i * 160).reduce((kept: Note[], born) => addNote(kept, { lane: 0, born: born / 10 + born }), []);
    expect(spread).toHaveLength(Math.min(8, spread.length));
    expect(addNote([{ lane: 0, born: 0 }], { lane: 1, born: NOTE_FALL + NOTE_BURST })).toEqual([{ lane: 1, born: NOTE_FALL + NOTE_BURST }]);
  });
});

describe("the frame of a picture of the installations", () => {
  it("has a spring for each of the five stages: the one that runs, those over and the one that failed", () => {
    const downloading = frame(current({ stage: "download", progress: 0.42 }));
    expect(STAGES).toBe(5);
    expect(downloading).toMatchObject({ mode: "orbit", station: 1, running: true, failed: false, done: false, cancelled: false });
    expect([downloading.on, downloading.over, downloading.bad]).toEqual([
      [0, 1, 0, 0, 0],
      [1, 0, 0, 0, 0],
      [0, 0, 0, 0, 0],
    ]);
    expect([downloading.fill, downloading.at]).toEqual([0.42, 1]);
    const done = frame(ended({ status: "succeeded", stage: "done" }));
    expect([done.over, done.at, done.fill]).toEqual([[1, 1, 1, 1, 1], 4, 1]);
    // A failure is marked at the stage that it reached, at the last of them for one that was installing.
    expect(frame(ended({ status: "failed", stage: "unpack", progress: 1 })).bad).toEqual([0, 0, 0, 1, 0]);
    expect(frame(ended({ status: "failed", stage: "done" })).bad).toEqual([0, 0, 0, 1, 0]);
    const cancelled = frame(ended({ status: "cancelled", stage: "verify", progress: 1 }));
    expect([cancelled.cancelled, cancelled.on, cancelled.bad]).toEqual([true, [0, 0, 0, 0, 0], [0, 0, 0, 0, 0]]);
  });

  it("is filled past the download, and as far as it came while it downloads or failed", () => {
    expect(frame(current()).fill).toBe(0);
    expect(frame(current({ stage: "download" })).fill).toBe(0);
    expect(frame(current({ stage: "verify" })).fill).toBe(1);
    expect(frame(ended({ status: "failed", stage: "verify", progress: 0.7 })).fill).toBe(0.7);
  });

  it("shows nothing of a parcel while only others wait", () => {
    const waiting = frame({ queue: [parcel({ status: "queued" })], ended: [] });
    expect(waiting).toMatchObject({ parcel: null, running: false, fill: 0, at: 0, over: [0, 0, 0, 0, 0] });
  });

  it("moves its springs from one stage to the next", () => {
    const motions = new Motions();
    const memory = newMemory();
    const at = (now: number, over: Partial<Parcel>) => {
      remember(memory, parcel(over), now);
      motions.begin();
      return activityFrame("orbit", current(over), memory, motions, now, { text: 1, still: false });
    };
    at(0, { stage: "download", progress: 0.5 });
    const next = at(16, { stage: "verify", progress: 1 });
    expect(motions.moving()).toBe(true);
    expect(next.at).toBe(1);
    const later = at(100, { stage: "verify", progress: 1 });
    expect(later.at).toBeGreaterThan(1);
    expect(later.at).toBeLessThan(2);
    expect(later.on[2]).toBeGreaterThan(0);
    expect(at(3000, { stage: "verify", progress: 1 }).at).toBe(2);
  });

  it("is how far the installation has come, with the download on its spring", () => {
    expect(fillFront(frame(current({ stage: "download", progress: 0.4 })))).toBeCloseTo(0.15 + 0.65 * 0.4);
    expect(fillFront(frame(current({ stage: "unpack" })))).toBe(0.93);
    expect(fillFront(frame({ queue: [], ended: [] }))).toBe(0);
    expect(fillFront({ ...frame(current({ stage: "download", progress: 0.9 })), fill: 0.2 })).toBeCloseTo(0.28);
  });
});

describe("what moves with the time", () => {
  it("is what runs, in every mode", () => {
    for (const { mode } of ACTIVITY_MODES) {
      expect(moves(frame(current(), 0, { mode })), mode).toBe(true);
      expect(moves(frame(ended({ status: "cancelled" }), 0, { mode })), mode).toBe(false);
      expect(moves(frame({ queue: [parcel({ status: "queued" })], ended: [] }, 0, { mode })), mode).toBe(false);
    }
  });

  it("is a failure for as long as its parcel moves, and a success as long as its confetti falls", () => {
    for (const [status, lasts] of [["failed", 1600], ["succeeded", 1500]] as const) {
      const memory = newMemory();
      remember(memory, parcel(), 0);
      const at = (now: number) => frame(ended({ status }), now, { memory });
      expect(moves(at(1000)), status).toBe(true);
      expect(moves(at(1000 + lasts - 1)), status).toBe(true);
      expect(moves(at(1000 + lasts)), status).toBe(false);
    }
    // A picture that appears after the end shows it as it ended.
    expect(moves(frame(ended({ status: "failed" })))).toBe(false);
  });

  it("is, in the rhythm alone, a note on its way after an installation was cancelled", () => {
    const memory = newMemory();
    remember(memory, parcel(), 0);
    remember(memory, parcel({ line: "Downloading" }), 100);
    const cancelled = ended({ status: "cancelled", stage: "download" });
    const at = (now: number, mode: ActivityMode) => frame(cancelled, now, { mode, memory });
    expect(moves(at(200, "rhythm"))).toBe(true);
    expect(moves(at(200, "loom"))).toBe(false);
    expect(moves(at(100 + NOTE_FALL + NOTE_BURST, "rhythm"))).toBe(false);
  });
});

describe("the helpers", () => {
  it("count the time since a moment, and an hour since what came before the picture", () => {
    expect(elapsed(500, 100)).toBe(400);
    expect(elapsed(500, null)).toBe(3600_000);
    expect([smooth(-1), smooth(0.5), smooth(2)]).toEqual([0, 0.5, 1]);
  });

  it("throw the same numbers for a task in every frame, as the desktop's generator does", () => {
    const first = seeded(4);
    const again = seeded(4);
    const numbers = Array.from({ length: 6 }, () => first());
    expect(Array.from({ length: 6 }, () => again())).toEqual(numbers);
    expect(numbers.every((n) => n >= 0 && n < 1)).toBe(true);
    // The first of mygo/ui/picture/activity.go for a task: ((4 * 7919 + 7) * 1103515245 + 12345) modulo 2^31, of 2^31.
    expect(numbers[0] * 2 ** 31).toBe(Number((BigInt(4 * 7919 + 7) * 1103515245n + 12345n) % 2147483648n));
  });
});
