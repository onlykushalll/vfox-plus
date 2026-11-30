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

// The shape of the rivers of the map of an environment and of its land (mygo/ui/picture/river.go): the course of each
// river on the ground of the world, and what a camera sees of it.

import type { Camera, Point } from "./camera";

/** How many places along its way a river is measured at, besides its source. */
export const RIVER_STEPS = 22;
/** How far over the ground a river lies. */
export const RIVER_RISE = 0.01;

/** A point of the ground of the world. */
export interface Ground {
  x: number;
  z: number;
}

/**
 * The course of a river on the ground, from its source to its mouth, a cubic Bezier curve, with its width at both ends in
 * units of the world.
 */
export interface Channel {
  course: readonly [Ground, Ground, Ground, Ground];
  from: number;
  to: number;
  /** Makes the banks and the current of a river its own. */
  seed: number;
}

/** The point of the course at t, from 0 at the source to 1 at the mouth. */
export function coursePoint(channel: Channel, t: number): Ground {
  const u = 1 - t;
  const [a, b, c, d] = [u * u * u, 3 * u * u * t, 3 * u * t * t, t * t * t];
  const p = channel.course;
  return { x: a * p[0].x + b * p[1].x + c * p[2].x + d * p[3].x, z: a * p[0].z + b * p[1].z + c * p[2].z + d * p[3].z };
}

/** A place along a river as a camera sees it: its middle, the normal of its course and half of its width there. */
export interface Place {
  at: Point;
  normal: Point;
  half: number;
}

/** A river as a camera sees it: its middle at each step, the normal of its course on the screen and half of its width. */
export class Water {
  constructor(
    readonly steps: readonly Place[],
    /** How long the middle of the river is on the screen, in pixels. */
    readonly length: number,
  ) {}

  /** The river at t, between the steps that it is sampled at. */
  span(t: number): Place {
    const s = Math.min(Math.max(t, 0), 1) * RIVER_STEPS;
    const i = Math.min(Math.floor(s), RIVER_STEPS - 1);
    const f = s - i;
    const lerp = (a: Point, b: Point): Point => ({ x: a.x + (b.x - a.x) * f, y: a.y + (b.y - a.y) * f });
    const [a, b] = [this.steps[i], this.steps[i + 1]];
    return { at: lerp(a.at, b.at), normal: lerp(a.normal, b.normal), half: a.half + (b.half - a.half) * f };
  }
}

/** A river as `camera` sees it: its width at a place is how far its banks stand apart across it there on the screen. */
export function see(channel: Channel, camera: Camera): Water {
  const steps: Place[] = [];
  let length = 0;
  for (let i = 0; i <= RIVER_STEPS; i++) {
    const t = i / RIVER_STEPS;
    const at = coursePoint(channel, t);
    // The direction of the course, from a little before to a little after.
    const a = coursePoint(channel, Math.max(0, t - 0.01));
    const b = coursePoint(channel, Math.min(1, t + 0.01));
    const dx = b.x - a.x;
    const dz = b.z - a.z;
    const run = Math.max(Math.hypot(dx, dz), 1e-6);
    const half = ((channel.from + (channel.to - channel.from) * t) / 2) * (1 + 0.1 * Math.sin(t * 17 + channel.seed) + 0.06 * Math.sin(t * 41 + channel.seed * 2.7));
    const middle = camera.at(at.x, RIVER_RISE, at.z);
    const bank = camera.at(at.x - (dz / run) * half, RIVER_RISE, at.z + (dx / run) * half);
    const ahead = camera.at(at.x + (dx / run) * 0.1, RIVER_RISE, at.z + (dz / run) * 0.1);
    const tx = ahead.x - middle.x;
    const ty = ahead.y - middle.y;
    const across = Math.max(Math.hypot(tx, ty), 1e-6);
    let nx = -ty / across;
    let ny = tx / across;
    let wide = (bank.x - middle.x) * nx + (bank.y - middle.y) * ny;
    if (wide < 0) [nx, ny, wide] = [-nx, -ny, -wide];
    steps.push({ at: middle, normal: { x: nx, y: ny }, half: wide });
    if (i > 0) length += Math.hypot(middle.x - steps[i - 1].at.x, middle.y - steps[i - 1].at.y);
  }
  return new Water(steps, length);
}

/**
 * The outline of the land of the map or of a contour on it: a rectangle on the ground of half width w and half depth d
 * around (0, z), whose corners are ellipses of the radii rx and rz.
 */
export function shore(camera: Camera, z: number, w: number, d: number, rx: number, rz: number): Point[] {
  const arc = 12;
  const corners = [
    [w - rx, d - rz],
    [rx - w, d - rz],
    [rx - w, rz - d],
    [w - rx, rz - d],
  ];
  return corners.flatMap(([cx, cz], i) =>
    Array.from({ length: arc + 1 }, (_, k) => {
      const angle = ((i + k / arc) * Math.PI) / 2;
      return camera.at(cx + rx * Math.cos(angle), 0, z + cz + rz * Math.sin(angle));
    }),
  );
}
