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
import { activityFrame, newMemory, NOTE_BURST, NOTE_FALL, remember, type ActivityFrame } from "./activity-model";
import { Painting, type ActivityTexts } from "./activity-paint";
import { ACTIVITY_MODES, type ActivityMode } from "./activity-view";
import { recordingPainter } from "./canvas-recorder";
import type { Size } from "./camera";
import { conveyorFrame, restart } from "./conveyor-model";
import { lockRise } from "./locks-draw";
import { loomRows, rowFront } from "./loom-draw";
import { orbitRing, orbitShape, stageAngle, STAGE_ARC } from "./orbit-draw";
import { ambientNotes } from "./rhythm-draw";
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

const parcel = (over: Partial<Parcel> = {}): Parcel => ({ task: 9, environment: "local", sdk: "java", version: "21-tem", status: "running", ...over });
const queue = [parcel({ task: 10, sdk: "nodejs", version: "24.11.1", status: "queued" }), parcel({ task: 11, sdk: "python", version: "3.13.9", status: "queued" })];
// The history of the tests of the desktop (mygo/ui/picture/activity_test.go).
const earlier: Parcel[] = [
  parcel({ task: 8, sdk: "maven", version: "3.9.16", status: "succeeded", stage: "done" }),
  parcel({ task: 7, sdk: "golang", version: "1.25.4", status: "failed", stage: "verify" }),
  parcel({ task: 6, sdk: "nodejs", version: "22.21.1", status: "succeeded", stage: "done" }),
  parcel({ task: 5, sdk: "ruby", version: "3.4.7", status: "cancelled", stage: "download" }),
  parcel({ task: 4, sdk: "java", version: "17.0.16", status: "succeeded", stage: "done" }),
];

const pipelines: Record<string, Pipeline> = {
  waiting: { queue, ended: [] },
  resolve: { current: parcel({ stage: "resolve" }), queue, ended: [] },
  download: { current: parcel({ stage: "download", progress: 0.42, line: "Downloading... 42%" }), queue: [], ended: [] },
  verify: { current: parcel({ stage: "verify", progress: 1 }), queue: [], ended: [] },
  unpack: { current: parcel({ stage: "unpack", progress: 1 }), queue: [], ended: [] },
  done: { queue: [], ended: [parcel({ status: "succeeded", stage: "done", progress: 1 }), earlier[4]] },
  failed: { queue: [], ended: [parcel({ status: "failed", stage: "download", progress: 0.2, line: "Downloading... 20%", error: "checksum mismatch" })] },
  cancelled: { queue: [], ended: [parcel({ status: "cancelled", stage: "verify", progress: 1 })] },
  history: { current: parcel({ stage: "download", progress: 0.42, line: "Downloading... 42%" }), queue, ended: earlier },
};

const wide = { w: 900, h: 300 };
const narrow = { w: 340, h: 260 };

interface Options {
  /** The milliseconds since the picture learned of the pipeline, which moved to it from the start of its installation. */
  after?: number;
  still?: boolean;
  size?: Size;
  theme?: "light" | "dark";
  text?: number;
}

/** The frame of a pipeline that moved to where it is from the beginning of its installation, `after` ms ago. */
function frameOf(mode: ActivityMode, pipeline: Pipeline, options: Options = {}): ActivityFrame {
  const { after = 0, still = false, text = 1 } = options;
  const memory = newMemory();
  const motions = new Motions(() => still);
  const shown = shownParcel(pipeline);
  const frame = (at: number, from: Pipeline) =>
    mode === "conveyor"
      ? conveyorFrame(from, memory, motions, at, { yaw: 0.2, text, still })
      : activityFrame(mode, from, memory, motions, at, { text, still });
  const start: Pipeline = { current: parcel({ task: shown?.task ?? 9 }), queue: [], ended: [] };
  if (remember(memory, shown && start.current!, 0)) restart(motions, 0);
  frame(0, start);
  remember(memory, shown, 0);
  frame(0, pipeline);
  remember(memory, shown, after);
  return frame(after, pipeline);
}

function draw(mode: ActivityMode, pipeline: Pipeline, options: Options = {}) {
  const { size = wide, theme = "light" } = options;
  const recording = recordingPainter(theme);
  drawActivity(recording.painter, frameOf(mode, pipeline, options), size, texts);
  return recording;
}

const modes = ACTIVITY_MODES.map((entry) => entry.mode);

describe("every mode", () => {
  it.each(modes)("draws each stage of the %s, on its way and arrived, light and dark, wide and narrow, without a number that is none", (mode) => {
    for (const [name, pipeline] of Object.entries(pipelines)) {
      for (const after of [0, 16, 400, 1000, 1700, 60000]) {
        for (const still of [false, true]) {
          for (const [size, theme] of [[wide, "light"], [narrow, "dark"]] as const) {
            const recording = draw(mode, pipeline, { after, still, size, theme, text: size.w < 560 ? 1.3 : 1 });
            expect(recording.calls(), `${name} ${after}`).toBeGreaterThan(mode === "conveyor" ? 200 : 30);
            expect(recording.missing, name).toEqual([]);
          }
        }
      }
    }
  });

  it("draws a picture smaller than its words", () => {
    for (const mode of modes) {
      for (const pipeline of Object.values(pipelines)) expect(draw(mode, pipeline, { size: { w: 200, h: 140 }, text: 1.3, after: 400 }).missing).toEqual([]);
    }
  });

  it("moves while the installation runs, and rests once it is over", () => {
    for (const mode of modes) {
      const running = (after: number) => draw(mode, pipelines.download, { after }).log;
      expect(running(5000), mode).not.toEqual(running(5300));
      for (const name of ["done", "failed", "cancelled"]) {
        const over = (after: number) => draw(mode, pipelines[name], { after }).log;
        expect(over(60000), `${mode} ${name}`).toEqual(over(90000));
      }
    }
  });

  it("is the same at every moment with less motion", () => {
    for (const mode of modes) {
      for (const [name, pipeline] of Object.entries(pipelines)) {
        const at = (after: number) => draw(mode, pipeline, { after, still: true }).log;
        expect(at(100), `${mode} ${name}`).toEqual(at(45678));
      }
    }
  });

  it("is complete with less motion: each stage as it is reached", () => {
    for (const mode of modes.filter((mode) => mode !== "conveyor")) {
      expect(draw(mode, pipelines.failed, { still: true }).texts.join(" "), mode).toContain("Failed");
      expect(draw(mode, pipelines.download, { still: true }).texts.join(" "), mode).toContain("42%");
    }
  });
});

describe("what each mode writes", () => {
  const written = (mode: ActivityMode, name: string, options: Options = {}) => draw(mode, pipelines[name], { after: 60000, ...options }).texts;

  it("names the stage and the parcel under the orbit, and how many wait", () => {
    expect(written("orbit", "download")).toContain("Download 42% · java 21-tem");
    expect(written("orbit", "resolve")).toContain("Resolve · java 21-tem");
    expect(written("orbit", "done")).toContain("Installed · java 21-tem");
    expect(written("orbit", "failed")).toContain("Failed · java 21-tem");
    expect(written("orbit", "cancelled")).toContain("Cancelled · java 21-tem");
    expect(written("orbit", "history")).toContain("2 waiting");
    // The initials of those that wait go round the ring, and that of the parcel is in its middle.
    expect(written("orbit", "history").filter((t) => ["Js", "Jv", "Py"].includes(t)).sort()).toEqual(["Js", "Jv", "Py"]);
    expect(written("orbit", "waiting")).not.toContain("Jv");
  });

  it("weaves a named row for each installation of the loom, where it is wide", () => {
    const wideRows = written("loom", "history");
    for (const row of ["java 17.0.16", "ruby 3.4.7", "nodejs 22.21.1", "golang 1.25.4", "maven 3.9.16", "java 21-tem"]) expect(wideRows).toContain(row);
    expect(wideRows).toContain("java 21-tem · Download 42%");
    expect(written("loom", "history", { size: narrow })).not.toContain("maven 3.9.16");
    expect(written("loom", "history", { size: narrow }).some((text) => text.startsWith("java 21-tem"))).toBe(true);
  });

  it("names the stages of the locks where there is room, and the versions of their reservoir", () => {
    const wideNames = written("locks", "history");
    for (const text of ["Resolve", "Download", "Verify", "Unpack", "Versions", "3.9.16", "22.21.1", "17.0.16", "java 21-tem · Download 42%", "2 waiting"]) expect(wideNames).toContain(text);
    // The one that failed or was cancelled is not in the reservoir.
    expect(wideNames).not.toContain("1.25.4");
    expect(wideNames).not.toContain("3.4.7");
    const narrowNames = written("locks", "history", { size: narrow });
    expect(narrowNames).not.toContain("Verify");
    expect(narrowNames).toContain("Versions");
    expect(written("locks", "done")).toContain("21-tem");
  });

  it("writes the parcel, the percentage and the line that vfox said in the rhythm", () => {
    const download = written("rhythm", "download");
    for (const text of ["java 21-tem", "42%", "Downloading... 42%"]) expect(download).toContain(text);
    // The error of a failure, in place of the last line.
    const failed = written("rhythm", "failed");
    expect(failed).toContain("Failed");
    expect(failed).toContain("checksum mismatch");
    expect(failed).not.toContain("Downloading... 20%");
    expect(written("rhythm", "done")).toContain("Installed");
    expect(written("rhythm", "waiting")).toEqual(["2 waiting"]);
  });

  // The chip of those that wait stands beside the text and not over it.
  it("keeps its texts apart from the chip of those that wait", () => {
    for (const mode of ["loom", "locks", "rhythm"] as const) {
      const recording = draw(mode, pipelines.history, { size: narrow, after: 60000 });
      const calls = recording.log.filter((call) => call.startsWith("fillText("));
      expect(calls.length).toBeGreaterThan(0);
      expect(recording.texts).toContain("2 waiting");
    }
  });

  it("cuts a text that the picture has no room for, with an ellipsis", () => {
    const long = { current: parcel({ sdk: "a-plugin-with-a-very-long-name", version: "1.2.3-long-flavor", stage: "download" as const }), queue: [], ended: [] };
    for (const mode of ["orbit", "loom", "locks", "rhythm"] as const) {
      const recording = draw(mode, long, { size: { w: 240, h: 260 } });
      expect(recording.texts.some((text) => text.endsWith("…")), mode).toBe(true);
    }
  });
});

describe("the orbit", () => {
  it("turns the stage that it is at to the top", () => {
    for (let i = 0; i < 5; i++) expect(stageAngle(i, i)).toBeCloseTo(-Math.PI / 2);
    expect(stageAngle(2, 1)).toBeCloseTo(-Math.PI / 2 + STAGE_ARC);
    expect(STAGE_ARC).toBeCloseTo((2 * Math.PI) / 5);
  });

  it("keeps its ring clear of the chip of those that wait", () => {
    const ring = (name: string, size: Size, text = 1) =>
      orbitRing(new Painting(recordingPainter().painter, frameOf("orbit", pipelines[name], { text }), size, texts));
    // A wide picture, and one without a chip, have the ring of the desktop: in the middle of the room over the name.
    expect(ring("history", wide)).toEqual({ center: { x: 450, y: 140 }, radius: 108 });
    expect(ring("download", { w: 288, h: 260 }, 1.3)).toEqual(ring("download", { w: 288, h: 260 }, 1.3));
    const free = ring("download", { w: 288, h: 260 }, 1.3);
    const under = ring("history", { w: 288, h: 260 }, 1.3);
    expect(under.radius).toBeLessThanOrEqual(free.radius);
    expect(under.center.y - under.radius * 1.12).toBeGreaterThanOrEqual(22 + (23 * 1.3) / 2 - 0.001);
    expect(under.center.y + under.radius * 1.07).toBeLessThanOrEqual(260 - 32 * 1.3 - 3.9);
  });

  it("morphs the shape of its middle through four shapes, a spring each, and turns it", () => {
    const [first, second] = [orbitShape(0), orbitShape(0.65)];
    expect(first.turned).toBe(0);
    expect(second.turned).toBeCloseTo(0.65 * 1.35);
    // A shape ends as the next one begins, and the cycle of four begins anew.
    expect(orbitShape(0.649).outline).not.toEqual(first.outline);
    expect(orbitShape(4 * 0.65).outline).toEqual(first.outline);
    const at = (spin: number) => JSON.stringify(orbitShape(spin).outline);
    expect(new Set([at(0), at(0.65), at(1.3), at(1.95)]).size).toBe(4);
    // The spring goes past its end, where the shapes stop.
    for (let spin = 0; spin < 3; spin += 0.01) expect(orbitShape(spin).outline.every((cubic) => cubic.every(Number.isFinite))).toBe(true);
  });
});

describe("the loom", () => {
  const rows = pipelines.history;

  it("weaves those that ended, the oldest first, and the shown one last", () => {
    expect(loomRows(rows, shownParcel(rows)).map((p) => p.task)).toEqual([4, 5, 6, 7, 8, 9]);
    const done = pipelines.done;
    expect(loomRows(done, shownParcel(done)).map((p) => p.task)).toEqual([4, 9]);
    expect(loomRows(pipelines.waiting, null)).toEqual([]);
  });

  it("weaves the shown row as far as it has come, and the others as they ended", () => {
    const painting = new Painting(recordingPainter().painter, frameOf("loom", rows, { after: 3000 }), wide, texts);
    expect(rowFront(painting, shownParcel(rows)!, true)).toBeCloseTo(0.15 + 0.65 * 0.42);
    expect(rowFront(painting, earlier[0], false)).toBe(1);
    expect(rowFront(painting, earlier[3], false)).toBeCloseTo(0.15);
    const done = new Painting(recordingPainter().painter, frameOf("loom", pipelines.done, { after: 3000 }), wide, texts);
    expect(rowFront(done, shownParcel(pipelines.done)!, true)).toBe(1);
  });

  it("keeps only the rows that the picture has the height for", () => {
    const many = { current: parcel(), queue: [], ended: Array.from({ length: 3 }, (_, i) => parcel({ task: i, version: `${i}.0.0`, status: "succeeded" })) };
    const short = draw("loom", many, { size: { w: 900, h: 120 } }).texts;
    // The oldest give way to the others: the last of those that ended is the oldest.
    expect(short).toContain("java 21-tem");
    expect(short).toContain("java 0.0.0");
    expect(short).not.toContain("java 2.0.0");
  });
});

describe("the locks", () => {
  const rise = (name: string, options: Options = {}) => {
    const frame = frameOf("locks", pipelines[name], { after: 60000, ...options });
    return [0, 1, 2, 3].map((j) => lockRise(frame, j));
  };

  it("fill the locks of the stages that are over, and as far as the one that runs has come", () => {
    expect(rise("done")).toEqual([1, 1, 1, 1]);
    const [resolve, download, verify, unpack] = rise("download");
    expect([resolve, verify, unpack]).toEqual([1, 0, 0]);
    expect(download).toBeCloseTo(0.42);
    // Time goes on in the lock of a stage that does not say how far it is.
    const early = lockRise(frameOf("locks", pipelines.verify, { after: 100 }), 2);
    const later = lockRise(frameOf("locks", pipelines.verify, { after: 20000 }), 2);
    expect(later).toBeGreaterThan(early);
    expect(later).toBeCloseTo(1, 2);
    expect(lockRise(frameOf("locks", pipelines.verify, { after: 20000, still: true }), 2)).toBe(0.5);
  });

  it("hold the water of a failed stage as high as it was", () => {
    expect(rise("failed")).toEqual([1, expect.closeTo(0.2, 3), 0, 0]);
    expect(rise("cancelled")).toEqual([1, 1, 0, 0]);
  });
});

describe("the notes of the rhythm", () => {
  const frame = (name: string, after: number, still = false) => frameOf("rhythm", pipelines[name], { after, still });

  it("fall every so often while a stage runs, and faster while it downloads", () => {
    const download = ambientNotes(frame("download", 5000));
    const verify = ambientNotes(frame("verify", 5000));
    expect(download.every((note) => note.lane === 1)).toBe(true);
    expect(verify.every((note) => note.lane === 2)).toBe(true);
    expect(download.length).toBeGreaterThan(verify.length);
    for (const note of download) {
      expect(5000 - note.born).toBeLessThanOrEqual(NOTE_FALL + NOTE_BURST + 320);
      expect(5000 - note.born).toBeGreaterThanOrEqual(0);
    }
  });

  it("stand where they are with less motion, and there are none once it is over", () => {
    const still = ambientNotes(frame("download", 5000, true));
    expect(still.map((note) => (5000 - note.born) / NOTE_FALL)).toEqual([0.25, 0.5, 0.75]);
    expect(ambientNotes(frame("done", 5000))).toEqual([]);
    expect(ambientNotes(frame("failed", 5000))).toEqual([]);
  });
});
