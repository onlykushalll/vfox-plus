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

// The orbit (mygo/ui/picture/orbit.go): the stages of an installation as the arcs of a ring that turns so that the one
// that runs is on top, the shape in its middle morphing as it works with the wavy ring of the download around it, and the
// installations that wait going round on an ellipse.

import { clamp01, elapsed, SHAKE, STAGES } from "./activity-model";
import type { Painting } from "./activity-paint";
import type { Point } from "./camera";
import { initial } from "./dom";
import * as morphs from "./morphs";
import { STATION } from "./scene";
import { morphed, SHAPE, type Cubic } from "./shapes";
import { step } from "./spring";

/** The angle that each stage has of the ring. */
export const STAGE_ARC = (2 * Math.PI) / STAGES;
/** How long the shape in the middle takes from one shape to the next, in milliseconds, and the spring that takes it there. */
const MORPH_TIME = 650;
const MORPH_SPRING = { damping: 0.6, stiffness: 200 };
/** How many installations that wait go round the ring. */
const ORBITING = 4;
/** The room under the ring for the name, besides that of a line of text. */
const LABEL_ROOM = 18;
/** Where the chip of the installations that wait is, from the right edge and the top. */
const CHIP_END = 12;
const CHIP_Y = 22;
/** How far from its middle the ring reaches up, down and, with its top arc, to the side, of its radius. */
const REACH = { up: 1.12, down: 1.07, side: 0.72 };

/**
 * The angle of the middle of the arc of stage i, as the ring has turned to the station `at`: the stage that it turned to is
 * on top.
 */
export function stageAngle(i: number, at: number): number {
  return -Math.PI / 2 + (i - at) * STAGE_ARC;
}

/** The shape in the middle of the orbit and how far it has turned, `spin` seconds into the work. */
export function orbitShape(spin: number): { outline: Cubic[]; turned: number } {
  const time = spin * 1000;
  const morph = morphs.orbit[Math.floor(time / MORPH_TIME) % morphs.orbit.length];
  // A spring for each morph, which goes past its end and back; the shapes stop at the end.
  const progress = clamp01(1 + step(MORPH_SPRING, -1, 0, (time % MORPH_TIME) / 1000)[0]);
  return { outline: morphed(morph, progress), turned: spin * 1.35 };
}

/**
 * Where the ring is, and how large: as large as fits under the chip of the installations that wait and over the name, and
 * lower where its top would run into the chip, as in a narrow picture with large text.
 */
export function orbitRing(s: Painting): { center: Point; radius: number } {
  const { f, size } = s;
  const bottom = (LABEL_ROOM + 14) * f.text;
  let radius = Math.max(Math.min((size.h - bottom - 28) / 2 - 6, size.w * 0.3, 108), 40);
  const center = { x: size.w / 2, y: (size.h - bottom) / 2 + 6 };
  const chip = s.queuedBox(size.w - CHIP_END, CHIP_Y);
  if (chip && chip.x < center.x + radius * REACH.side && center.y - radius * REACH.up < chip.y + chip.h) {
    const under = chip.y + chip.h;
    radius = Math.max(Math.min(radius, (size.h - bottom - 4 - under) / (REACH.up + REACH.down)), 40);
    center.y = under + radius * REACH.up;
  }
  return { center, radius };
}

/** Draws the orbit. */
export function drawOrbit(s: Painting): void {
  const { f, p, size } = s;
  const bottom = (LABEL_ROOM + 14) * f.text;
  const { center, radius } = orbitRing(s);
  satellites(s, center, radius, false);
  const width = radius * 0.16;
  for (let i = 0; i < STAGES; i++) {
    const middle = stageAngle(i, f.at);
    const wide = width * (1 + 0.55 * Math.max(clamp01(f.on[i]), clamp01(f.bad[i])));
    const half = STAGE_ARC / 2 - (wide / 2 + 3) / radius;
    p.arc(center, radius, middle - half, middle + half, wide, s.stageColors(i).background);
  }
  for (let i = 0; i < STAGES; i++) {
    const middle = stageAngle(i, f.at);
    const x = center.x + radius * Math.cos(middle);
    const y = center.y + radius * Math.sin(middle);
    p.icon(s.stageIcon(i), x, y, width * (0.8 + 0.25 * Math.max(f.on[i], f.bad[i])), s.stageColors(i).foreground);
  }
  if (f.parcel) {
    core(s, center, radius);
    const downloading = f.on[STATION.download];
    if (downloading > 0.05 && !f.failed) s.ring(center, radius * 0.57, f.fill, downloading);
  }
  satellites(s, center, radius, true);
  s.burst(center, radius * 1.25);
  s.queued(size.w - CHIP_END, CHIP_Y);
  if (f.parcel) s.text(s.stageName() + " · " + s.parcelName(), center.x, size.h - bottom / 2 - 4, 12, 600, p.cs.onSurface, 0.5);
}

// The shape in the middle of the orbit, which morphs and turns while the installation runs and takes the shape of what
// became of it afterwards, with the initial of the plugin.
function core(s: Painting, center: Point, radius: number): void {
  const { f, p } = s;
  const size = radius * 0.82;
  let x = center.x;
  if (f.failed && !f.still) {
    const shaken = elapsed(f.now, f.ended);
    if (shaken < SHAKE) x += Math.sin((shaken / 1000) * 48) * (1 - shaken / SHAKE) * 5;
  }
  const { background, foreground } = s.stateColors();
  const still = (shape: number) => ({ outline: p.res.outline(shape), turned: 0 });
  let shape: { outline: readonly Cubic[]; turned: number } = still(SHAPE.cookie9);
  if (f.failed) shape = still(SHAPE.softBurst);
  else if (f.done) shape = still(SHAPE.sunny);
  else if (f.running && !f.still) shape = orbitShape(s.spin);
  p.shape(shape.outline, x, center.y, size, shape.turned, background);
  p.label(initial(f.parcel!.sdk), x, center.y, size * 0.32, 800, foreground);
}

// The installations that wait on their way round the ring: those behind it before the ring is drawn, and those before it
// after. The nearer ones are larger.
function satellites(s: Painting, center: Point, radius: number, before: boolean): void {
  const waiting = s.f.pipeline.queue.slice(0, ORBITING);
  waiting.forEach((parcel, i) => {
    const angle = 0.6 + (i * 2 * Math.PI) / waiting.length + s.spin * 0.7;
    const sin = Math.sin(angle);
    if (sin >= 0 !== before) return;
    const rx = Math.max(Math.min(radius * 1.85, s.size.w / 2 - 28), radius + 20);
    const at = { x: center.x + Math.cos(angle) * rx, y: center.y + sin * radius * 0.42 };
    s.p.scaled(at, (20 + 4 * sin) / 24, () => s.avatar(parcel.sdk, at, 24 * s.f.text, 0, 1));
  });
}
