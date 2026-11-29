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
import { binSlide, conveyorCamera, conveyorFrame, moves, newMemory, QUEUE_X, remember, restart, SHELF_X, STATION_X, type ConveyorMemory } from "./conveyor-model";
import type { Parcel, Pipeline } from "./scene";
import { Motions } from "./spring";

const parcel = (over: Partial<Parcel> = {}): Parcel => ({ task: 2, environment: "local", sdk: "java", version: "21-tem", status: "running", ...over });
const current = (over: Partial<Parcel> = {}): Pipeline => ({ current: parcel(over), queue: [], ended: [] });
const ended = (over: Partial<Parcel>): Pipeline => ({ queue: [], ended: [parcel(over)] });

/** The frame of a pipeline that has just appeared, at `now`. */
function frame(pipeline: Pipeline, now = 0, still = false, memory: ConveyorMemory = newMemory()) {
  remember(memory, pipeline.current ?? pipeline.ended[0] ?? null, now);
  return conveyorFrame(pipeline, memory, new Motions(() => still), now, { yaw: 0, text: 1, still });
}

describe("what the conveyor remembers", () => {
  it("is that the motion of what happened before it appeared is over", () => {
    const memory = newMemory();
    remember(memory, parcel({ status: "succeeded", stage: "done" }), 1000);
    expect(memory).toMatchObject({ since: null, ended: null, station: 4, seen: true });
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
    remember(memory, parcel({ task: 3 }), 500);
    expect(memory).toMatchObject({ task: 3, since: 500, ended: null, station: 0 });
    // One that appears already over ends from the moment that the picture learns of it.
    remember(memory, parcel({ task: 4, status: "failed", stage: "verify" }), 900);
    expect(memory).toMatchObject({ task: 4, since: 900, status: "failed" });
  });
});

describe("another parcel", () => {
  it("starts at the queue, closed and empty, rather than where the one before it ended", () => {
    const motions = new Motions();
    const memory = newMemory();
    const options = { yaw: 0, text: 1, still: false };
    const before = ended({ status: "succeeded", stage: "done" });
    expect(remember(memory, before.ended[0], 0)).toBe(false);
    conveyorFrame(before, memory, motions, 0, options);
    const next = current({ task: 3, stage: "download", progress: 0.2 });
    expect(remember(memory, next.current!, 1000)).toBe(true);
    restart(motions, 1000);
    const first = conveyorFrame(next, memory, motions, 1000, options);
    expect([first.x, first.lid, first.gone, first.fill]).toEqual([QUEUE_X, 0, 0, 0]);
    expect(conveyorFrame(next, memory, motions, 1100, options).x).toBeGreaterThan(QUEUE_X);
    expect(remember(memory, next.current!, 1100)).toBe(false);
  });
});

describe("the frame of the conveyor", () => {
  it("puts the parcel at its station, filled as far as it downloaded", () => {
    const f = frame(current({ stage: "download", progress: 0.42 }));
    expect(f.x).toBeCloseTo(STATION_X[1]);
    expect(f.fill).toBeCloseTo(0.42);
    expect(f.on).toEqual([0, 1, 0, 0]);
    expect(f.over).toEqual([1, 0, 0, 0]);
    expect(f.lid).toBe(0);
  });

  it("opens it while it unpacks, and lands it on the shelf once installed", () => {
    const unpacking = frame(current({ stage: "unpack" }));
    expect([unpacking.fill, unpacking.lid, unpacking.gone]).toEqual([1, 1, 0]);
    const done = frame(ended({ status: "succeeded", stage: "done" }));
    expect([done.x, done.gone, done.tile]).toEqual([STATION_X[3], 1, 1]);
    expect(done.over).toEqual([1, 1, 1, 1]);
    expect(done.on).toEqual([0, 0, 0, 0]);
  });

  it("marks where it failed, where it stays with what it had downloaded", () => {
    const f = frame(ended({ status: "failed", stage: "download", progress: 0.2 }));
    expect(f.x).toBeCloseTo(STATION_X[1]);
    expect(f.fill).toBeCloseTo(0.2);
    expect(f.bad).toEqual([0, 1, 0, 0]);
    expect([f.errored, f.lid, f.gone]).toEqual([1, 0, 0]);
  });

  it("waits at the start without a parcel", () => {
    const f = frame({ queue: [parcel({ status: "queued" })], ended: [] });
    expect([f.x, f.fill, f.parcel]).toEqual([QUEUE_X, 0, null]);
  });
});

describe("what moves with the time", () => {
  it("is what runs", () => {
    expect(moves(frame(current()))).toBe(true);
    expect(moves(frame(ended({ status: "cancelled" })))).toBe(false);
  });

  it("is a failure for as long as its parcel goes to the bin, and confetti as long as it falls", () => {
    for (const [status, lasts] of [["failed", 1600], ["succeeded", 1500]] as const) {
      const memory = newMemory();
      remember(memory, parcel(), 0);
      const at = (now: number) => frame(ended({ status }), now, false, memory);
      expect(moves(at(1000)), status).toBe(true);
      expect(moves(at(1000 + lasts - 1)), status).toBe(true);
      expect(moves(at(1000 + lasts)), status).toBe(false);
    }
    // A picture that appears after the end shows it as it ended.
    expect(moves(frame(ended({ status: "failed" })))).toBe(false);
  });

  it("slides the parcel of a failure into the bin after a moment, at once while nothing moves", () => {
    const memory = newMemory();
    remember(memory, parcel(), 0);
    const failed = ended({ status: "failed", stage: "download" });
    expect(binSlide(frame(failed, 0, false, memory))).toBe(0);
    expect(binSlide(frame(failed, 1250, false, memory))).toBeCloseTo(0.5);
    expect(binSlide(frame(failed, 5000, false, memory))).toBe(1);
    expect(binSlide(frame(failed, 0, true))).toBe(1);
    expect(binSlide(frame(current()))).toBe(0);
  });
});

describe("the camera of the conveyor", () => {
  const wide = { w: 900, h: 300 };
  const narrow = { w: 358, h: 260 };

  it("fits the whole belt into a wide picture", () => {
    const camera = conveyorCamera(frame(current()), wide);
    for (const x of [QUEUE_X - 0.7, SHELF_X + 0.75]) {
      const at = camera.at(x, 0.25, 0);
      expect(at.x).toBeGreaterThan(0);
      expect(at.x).toBeLessThan(wide.w);
    }
    // The heads of the stations have room over them for their signs and names.
    expect(camera.at(STATION_X[0], 2.04, 0).y).toBeGreaterThan(40);
  });

  it("shows the part of a narrow picture where the parcel is", () => {
    for (const [stage, x] of [["download", STATION_X[1]], ["unpack", STATION_X[3]]] as const) {
      const camera = conveyorCamera(frame(current({ stage })), narrow);
      expect(camera.at(x, 0.75, -0.25).x).toBeCloseTo(narrow.w / 2, 0);
      // As large as the height or the part of the belt allows.
      expect(camera.scale).toBeLessThanOrEqual(narrow.w / 6.1);
      expect(camera.scale).toBeGreaterThan(30);
    }
    const done = conveyorCamera(frame(ended({ status: "succeeded" })), narrow);
    expect(done.at(SHELF_X - 1.4, 0.75, -0.25).x).toBeCloseTo(narrow.w / 2, 0);
  });

  it("keeps its size while it is turned", () => {
    const rest = conveyorCamera(frame(current()), wide);
    const turned = conveyorCamera({ ...frame(current()), yaw: 0.6 }, wide);
    expect(turned.scale).toBe(rest.scale);
    expect(turned.at(0, 0, 0)).toEqual(rest.at(0, 0, 0));
    expect(turned.at(3, 0, 1).x).not.toBeCloseTo(rest.at(3, 0, 1).x);
  });

  it("makes room for the bin as it is shown", () => {
    const hidden = conveyorCamera(frame(ended({ status: "failed" })), wide);
    const plain = conveyorCamera(frame(current()), wide);
    expect(hidden.scale).toBeLessThan(plain.scale);
  });
});
