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

// Where the conveyor of the installations puts everything (mygo/ui/picture/conveyor.go): a parcel with the version that
// installs rides a belt from station to station as vfox says which stage it reached, fills with its download, is checked,
// opens and goes to the shelf, or into the bin of what failed.

import { activityFrame, BIN_DELAY, BIN_TIME, elapsed, smooth, type ActivityFrame, type ActivityMemory } from "./activity-model";
import { Bounds, Camera, NARROW, type Size } from "./camera";
import { STATION, type Pipeline } from "./scene";
import { SPRINGS, type Motions } from "./spring";

/** The places of the stations of the world of the conveyor, along x. */
export const STATION_X = [-3.3, -1.1, 1.15, 3.35] as const;
export const SHELF_X = 5.35;
export const QUEUE_X = -5.85;
export const BELT_Y = 0.25;
export const HEAD_Y = 2.04;
export const PARCEL = { w: 1.58, h: 0.94, d: 0.96 } as const;
export const BIN_Z = -1.32;
export const PITCH = 0.46;
export const YAW = -0.24;
/** The room over the heads of the stations for their signs and, as large as their text, for their names. */
const SIGN_ROOM = 50;
const SIGN_TEXT = 12;
/** The room under the belt for the name of the parcel. */
const NAME_ROOM = 14;
const NAME_TEXT = 12;
/** How far the view turns each way from where it starts, radians. */
export const YAW_RANGE = 0.6;
// The times of what the parcel unpacks, in milliseconds.
export const CUBE_DELAY = 350;
export const CUBE_EVERY = 200;
export const CUBE_FLIGHT = 520;

/** Puts another parcel at the queue, closed and empty, rather than where the one before it ended. */
export function restart(motions: Motions, now: number): void {
  motions.set("x", QUEUE_X, now);
  for (const key of ["fill", "lid", "gone", "errored", "tile", "at"]) motions.set(key, 0, now);
}

/** What one painting of the conveyor draws, with the positions of its parcel on their springs. */
export interface ConveyorFrame extends ActivityFrame {
  mode: "conveyor";
  x: number;
  lid: number;
  gone: number;
  tile: number;
  yaw: number;
}

/** The frame of the conveyor at `now`, with its springs on their way. */
export function conveyorFrame(
  pipeline: Pipeline,
  memory: ActivityMemory,
  motions: Motions,
  now: number,
  options: { yaw: number; text: number; still: boolean },
): ConveyorFrame {
  const frame = activityFrame("conveyor", pipeline, memory, motions, now, options);
  const { parcel, station, done, failed } = frame;
  const target = !parcel ? QUEUE_X : done ? STATION_X[3] : STATION_X[Math.min(station, 3)];
  const flag = (on: boolean) => (on ? 1 : 0);
  return {
    ...frame,
    x: motions.to("x", target, SPRINGS.slowSpatial, now),
    lid: motions.to("lid", flag(station >= STATION.unpack && !failed), SPRINGS.defaultSpatial, now),
    gone: motions.to("gone", flag(done), SPRINGS.defaultSpatial, now),
    tile: motions.to("tile", flag(done), SPRINGS.fastSpatial, now),
    yaw: options.yaw,
  };
}

/** How far the parcel of a failure has gone into the bin, from 0 to 1. */
export function binSlide(f: ConveyorFrame): number {
  if (!f.failed) return 0;
  if (f.still) return 1;
  return smooth((elapsed(f.now, f.ended) - BIN_DELAY) / BIN_TIME);
}

/**
 * The camera that fits the conveyor into a picture of `size`, as it is seen before it is turned, so that turning it keeps
 * its size: the whole of it, or in a narrow picture the part where the parcel is.
 */
export function conveyorCamera(f: ConveyorFrame, size: Size): Camera {
  const rest = new Camera(YAW, PITCH, 1);
  let bounds = new Bounds();
  const include = (x: number, y: number, z: number) => {
    const [u, v] = rest.raw(x, y, z);
    bounds.include(u, v);
  };
  // The belt, from the queue to the shelf.
  for (const x of [QUEUE_X - 0.7, SHELF_X + 0.75]) {
    for (const y of [-0.66, BELT_Y]) {
      for (const z of [-0.75, 0.95]) include(x, y, z);
    }
  }
  // The heads of the stations, the queue and the shelf with its name.
  for (const x of [STATION_X[0] - 0.4, STATION_X[3] + 0.8]) {
    include(x, HEAD_Y, 0);
    include(x, HEAD_Y + 0.17, 0.86);
  }
  include(QUEUE_X - 0.7, 1.4, 0);
  include(SHELF_X + 0.7, 2, 0.4);
  // The bin of what failed, in front of the belt, comes into view as it is shown.
  if (f.errored > 0) {
    const before = bounds.copy();
    const x = STATION_X[Math.min(f.station, 3)];
    include(x - 1.05, -0.66, BIN_Z - 0.65);
    include(x + 1.05, -0.66, BIN_Z - 0.65);
    bounds = before.toward(bounds, Math.min(f.errored, 1));
  }
  const { minU, maxU, minV, maxV } = bounds;
  const signs = SIGN_ROOM + SIGN_TEXT * f.text;
  const height = size.h - signs - NAME_ROOM - NAME_TEXT * f.text;
  const narrow = size.w < NARROW;
  const scale = Math.min(height / (maxV - minV), narrow ? size.w / 6.1 : (size.w - 16) / (maxU - minU));
  let middle = (minU + maxU) / 2;
  if (narrow) {
    const focus = f.done ? SHELF_X - 1.4 : Math.min(Math.max(f.x, -3.5), 3.8);
    [middle] = rest.raw(focus, 0.75, -0.25);
  }
  const camera = new Camera(YAW + f.yaw, PITCH, scale);
  camera.cx = size.w / 2 - middle * scale;
  camera.cy = signs + (height - (maxV - minV) * scale) / 2 - minV * scale;
  return camera;
}
