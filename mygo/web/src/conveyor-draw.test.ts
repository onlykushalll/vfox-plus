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
import { drawActivity } from "./activity-draw";
import { newMemory, remember } from "./activity-model";
import type { ActivityTexts } from "./activity-paint";
import { recordingPainter } from "./canvas-recorder";
import { confettiPieces } from "./conveyor-draw";
import { conveyorFrame } from "./conveyor-model";
import { shownParcel, type Parcel, type Pipeline } from "./scene";
import { Motions } from "./spring";

const texts: ActivityTexts = {
  stages: ["Resolve", "Download", "Verify", "Unpack", "Installed"],
  failed: "Failed",
  cancelled: "Cancelled",
  shelf: "Versions",
  percent: (percent) => percent + "%",
  queued: (count) => count + " waiting",
};

const parcel = (over: Partial<Parcel> = {}): Parcel => ({ task: 2, environment: "local", sdk: "java", version: "21-tem", status: "running", ...over });
const waiting = [parcel({ task: 3, sdk: "nodejs", version: "24.11.1", status: "queued" }), parcel({ task: 4, sdk: "golang", status: "queued" }), parcel({ task: 5, sdk: "ruby", status: "queued" })];

const stages: [string, Pipeline][] = [
  ["queued", { queue: waiting, ended: [] }],
  ["resolve", { current: parcel(), queue: waiting, ended: [] }],
  ["download", { current: parcel({ stage: "download", progress: 0.42 }), queue: [], ended: [] }],
  ["verify", { current: parcel({ stage: "verify", progress: 1 }), queue: [], ended: [] }],
  ["unpack", { current: parcel({ stage: "unpack", progress: 1 }), queue: [], ended: [] }],
  ["done", { queue: [], ended: [parcel({ status: "succeeded", stage: "done" }), parcel({ task: 1, version: "17.0.16", status: "succeeded" })] }],
  ["failed", { queue: [], ended: [parcel({ status: "failed", stage: "download", progress: 0.2 })] }],
  ["cancelled", { queue: [], ended: [parcel({ status: "cancelled", stage: "verify" })] }],
];

/** Draws a pipeline that moved to where it is from the beginning of its installation, `after` milliseconds ago. */
function draw(pipeline: Pipeline, options: { after?: number; still?: boolean; size?: { w: number; h: number }; theme?: "light" | "dark" } = {}) {
  const { after = 0, still = false, size = { w: 900, h: 300 }, theme = "light" } = options;
  const memory = newMemory();
  const motions = new Motions(() => still);
  const parcelOf = shownParcel(pipeline);
  remember(memory, parcelOf && { ...parcelOf, status: "running", stage: undefined, progress: undefined }, 0);
  conveyorFrame({ queue: [], ended: [], current: parcel({ task: parcelOf?.task ?? 2 }) }, memory, motions, 0, { yaw: 0, text: 1, still });
  remember(memory, parcelOf, 0);
  conveyorFrame(pipeline, memory, motions, 0, { yaw: 0, text: 1, still });
  const frame = conveyorFrame(pipeline, memory, motions, after, { yaw: 0.2, text: 1.3, still });
  const recording = recordingPainter(theme);
  drawActivity(recording.painter, frame, size, texts);
  return recording;
}

describe("the drawing of the conveyor", () => {
  it("draws every stage, on its way and arrived, light and dark, wide and narrow, without a number that is none", () => {
    for (const [name, pipeline] of stages) {
      for (const after of [0, 16, 200, 400, 700, 1000, 1300, 1550, 1700, 3000, 60000]) {
        for (const still of [false, true]) {
          for (const [size, theme] of [[{ w: 900, h: 300 }, "light"], [{ w: 340, h: 260 }, "dark"]] as const) {
            const recording = draw(pipeline, { after, still, size, theme });
            expect(recording.calls(), name).toBeGreaterThan(200);
            expect(recording.missing, name).toEqual([]);
          }
        }
      }
    }
  });

  it("unpacks nothing of an installation that was cancelled", () => {
    const cancelled: Pipeline = { queue: [], ended: [parcel({ status: "cancelled", stage: "unpack", progress: 1 })] };
    expect(draw(cancelled, { after: 5000 }).calls()).toBe(draw(cancelled, { after: 5000, still: true }).calls());
  });

  it("names the stations, the shelf, the parcel and how many wait", () => {
    const resolving = draw(stages[1][1], { after: 3000 }).texts;
    for (const text of ["Resolve", "Download", "Verify", "Unpack", "Versions", "java 21-tem", "3 waiting"]) expect(resolving).toContain(text);
    // The initials of the parcels that wait, two of them.
    expect(resolving.filter((text) => text === "Js")).toHaveLength(1);
    expect(resolving.filter((text) => text === "Go")).toHaveLength(1);
    expect(resolving).not.toContain("R-ruby");
  });

  it("says how far the download has come, and where it failed", () => {
    expect(draw(stages[2][1], { after: 3000 }).texts).toContain("Download 42%");
    const failed = draw(stages[6][1], { after: 3000 }).texts;
    expect(failed).toContain("Failed");
    expect(failed).not.toContain("Download");
  });

  it("puts the versions installed before on the shelf, and the new one on top of them", () => {
    const done = draw(stages[5][1], { after: 60000 }).texts;
    expect(done).toContain("17.0.16");
    expect(done).toContain("21-tem");
    // The parcel is on the shelf: it has no name under it any more.
    expect(done).not.toContain("java 21-tem");
  });

  it("throws the same confetti for a task in every frame, as the desktop does", () => {
    expect(confettiPieces({ task: 4 })).toEqual(confettiPieces({ task: 4 }));
    const first = confettiPieces({ task: 4 });
    expect(first).toHaveLength(22);
    // The values of the desktop's generator (mygo/ui/picture/conveyor.go).
    expect(first[0]).toEqual({ angle: 4.7975820264341573, speed: 1.5580651105381549, rise: 2.8693340552039444, size: 0.17343343163840472 });
    expect(first[21].angle).toBeCloseTo(1.1667731707515936, 12);
    expect(confettiPieces({ task: 123456 })[21].speed).toBeCloseTo(1.8713007346726955, 12);
  });
});
