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

// The locks (mygo/ui/picture/locks.go), which speak the language of the map's rivers: the installation is a boat that
// goes through four locks, one for each stage, whose water rises as the stage goes on, in the download as far as it has
// come. Each gate lowers as its stage is over, and the boat ends in the reservoir of the versions. Where it failed, it
// sinks.

import { clamp01, elapsed, smooth, type ActivityFrame } from "./activity-model";
import type { Painting } from "./activity-paint";
import { alpha, mix } from "./color";
import { shorten } from "./dom";
import type { Rect } from "./paint";
import { STATION } from "./scene";

/** The stages that have a lock: all but the last. */
const LOCKS = STATION.done;
/** How wide a gate is. */
const GATE = 8;
/** How long the boat of a failure sinks, in milliseconds. */
const SINK = 900;
/** The room of a line of text. */
const LABEL_ROOM = 18;

/**
 * How high the water of the lock of stage j stands, from 0 to 1: full once the stage is over, and while it goes on as far
 * as it has come, which the download says; the others rise as time goes on.
 */
export function lockRise(f: ActivityFrame, j: number): number {
  const current = Math.max(f.on[j], f.bad[j]);
  let rise = 0;
  if (current > 0) {
    if (j === STATION.download) rise = f.fill;
    else if (f.still || f.since === null) rise = 0.5;
    else {
      // The water of a failed stage stays as high as it was when it failed.
      const until = f.failed && f.ended !== null ? f.ended : f.now;
      rise = 1 - Math.exp(-Math.max((until - f.since) / 1000, 0) / 2.5);
    }
  }
  return Math.max(Math.min(f.over[j], 1), rise * Math.min(current, 1));
}

/** The room of the locks of a picture: where they stand, and the reservoir beside them. */
interface Canal {
  /** Where the first lock begins, and how wide each is. */
  left: number;
  width: number;
  /** The floor of the locks, and how high their water stands at most. */
  floor: number;
  highest: number;
  reservoir: Rect;
}

/** How high over the floor the water of lock j stands. */
const level = (f: ActivityFrame, canal: Canal, j: number) => 10 + lockRise(f, j) * canal.highest * 0.78;

/** Draws the locks. */
export function drawLocks(s: Painting): void {
  const { f, p, size } = s;
  const { cs } = p;
  const reservoir = Math.min(Math.max(size.w * 0.15, 64), 112);
  const left = 16;
  const width = (size.w - 16 - reservoir - 26) / LOCKS;
  // Where there is room, the stages have their names under their icons.
  const named = width >= 88 * f.text;
  const top = (LABEL_ROOM + 16) * f.text;
  const bottom = 32 + (named ? LABEL_ROOM * f.text : 0);
  const floor = size.h - bottom;
  const highest = floor - top - 42;
  const beside = left + LOCKS * width + 14;
  const canal: Canal = { left, width, floor, highest, reservoir: { x: beside, y: floor - highest * 0.9, w: size.w - 12 - beside, h: highest * 0.9 + 6 } };
  water(s, canal);
  gates(s, canal);
  p.fill(canal.reservoir, mix(cs.surfaceContainerLow, cs.tertiary, 0.2), 16);
  versions(s, canal.reservoir);
  // The stages under their locks.
  for (let j = 0; j < LOCKS; j++) {
    const x = left + (j + 0.5) * width;
    const color = s.stageAccent(j);
    p.icon(s.stageIcon(j), x, floor + 19, 16, color);
    if (named) s.text(s.texts.stages[j], x, floor + 30 + (LABEL_ROOM * f.text) / 2, 11, 500, color, 0.5);
  }
  const head = top / 2 + 2;
  const end = s.queued(size.w - 12, head);
  if (f.parcel) {
    boat(s, canal);
    s.text(s.parcelName() + " · " + s.stageName(), size.w / 2, head, 12, 700, cs.onSurface, 0.5, end);
  }
  s.burst({ x: canal.reservoir.x + canal.reservoir.w / 2, y: canal.reservoir.y + 8 }, 80);
}

// The water of the locks, behind the gates.
function water(s: Painting, canal: Canal): void {
  const { f, p } = s;
  const { cs } = p;
  const ground = cs.surfaceContainerLow;
  for (let j = 0; j < LOCKS; j++) {
    const x = canal.left + j * canal.width;
    let color = mix(ground, cs.primary, 0.16);
    if (f.bad[j] > 0.5) color = mix(ground, cs.error, 0.3);
    else if (f.on[j] > 0.5) color = mix(ground, cs.primary, 0.45);
    else if (f.over[j] > 0.5) color = mix(ground, cs.tertiary, 0.32);
    const amplitude = f.still ? 0 : f.on[j] > 0.5 ? 2.6 : 1;
    const area = { x: x + GATE / 2, y: canal.floor - canal.highest - 14, w: canal.width - GATE, h: canal.highest + 14 };
    s.liquid(area, area.h - level(f, canal, j), amplitude, color);
  }
}

// The gates: the wall at the start of the first lock, and after each lock one that lowers as its stage is over.
function gates(s: Painting, canal: Canal): void {
  const { f, p } = s;
  const { cs } = p;
  const { left, width, floor, highest } = canal;
  const wall = mix(cs.outlineVariant, cs.outline, 0.45);
  p.bar({ x: left, y: floor - highest * 0.45 }, { x: left, y: floor }, GATE - 2, wall);
  for (let j = 0; j < LOCKS; j++) {
    const x = left + (j + 1) * width;
    const open = clamp01(f.over[j]);
    const height = (highest + 14) * (1 - open) + 12 * open;
    let color = mix(wall, cs.tertiary, open);
    if (f.failed && j === Math.min(f.station, LOCKS - 1)) color = mix(wall, cs.error, f.bad[j]);
    p.fill({ x: x - GATE / 2, y: floor - height, w: GATE, h: height + 2 }, color, GATE / 2);
    p.fill({ x: x - GATE, y: floor - height - 3, w: GATE * 2, h: 7 }, color, 3.5);
  }
  p.fill({ x: left - 8, y: floor, w: LOCKS * width + 16, h: 6 }, cs.outlineVariant, 3);
}

// The versions that are installed, in the reservoir, the newest on top.
function versions(s: Painting, box: Rect): void {
  const { f, p, texts } = s;
  const { cs } = p;
  const landed = f.pipeline.ended.filter((parcel) => parcel.status === "succeeded" && !(f.done && parcel.task === f.parcel?.task));
  if (f.done && f.parcel && f.over[STATION.done] > 0.3) landed.unshift(f.parcel);
  const height = 22 * f.text;
  const shown = landed.slice(0, Math.max(Math.trunc((box.h - 10) / (height + 4)), 0));
  shown.forEach((parcel, i) => {
    const y = box.y + box.h - 8 - (shown.length - i) * (height + 4) + 4;
    const pill = { x: box.x + 6, y, w: box.w - 12, h: height };
    const latest = f.done && parcel.task === f.parcel?.task;
    p.fill(pill, latest ? cs.tertiary : cs.tertiaryContainer, height / 2);
    p.clip(pill, height / 2, () => {
      const version = shorten(parcel.version, Math.max(Math.trunc((box.w - 16) / (6.4 * f.text)), 4));
      p.label(version, pill.x + pill.w / 2, pill.y + pill.h / 2, 10.5 * f.text, 700, latest ? cs.onTertiary : cs.onTertiaryContainer);
    });
  });
  if (texts.shelf) s.text(texts.shelf, box.x + box.w / 2, box.y - 10 * f.text, 11, 600, cs.onSurfaceVariant, 0.5);
}

// The boat of the installation on the water where it has got to, and in the reservoir once it succeeded; where it failed,
// it sinks.
function boat(s: Painting, canal: Canal): void {
  const { f, p } = s;
  const { cs } = p;
  const { left, width, floor, reservoir } = canal;
  const at = Math.min(Math.max(f.at, 0), LOCKS);
  // Within its lock, it goes on as the stage does.
  const j = Math.min(Math.trunc(at), LOCKS - 1);
  const along = f.done ? 0.5 : 0.28 + 0.44 * lockRise(f, j);
  let x = left + (Math.min(at, LOCKS - 1) + along) * width;
  const surface = (lock: number) => floor - level(f, canal, lock);
  let y = surface(j);
  const next = Math.ceil(at);
  // Between two locks, as it passes the gate.
  if (next !== j && next < LOCKS) y = surface(j) * (1 - (at - j)) + surface(next) * (at - j);
  y -= 8;
  let opacity = 1;
  if (f.done) {
    // Into the reservoir.
    const t = clamp01(f.over[STATION.done]);
    x = x * (1 - t) + (reservoir.x + reservoir.w / 2) * t;
    y = y * (1 - t) + (reservoir.y + 14) * t;
    opacity = clamp01(1 - (t - 0.6) * 2.5);
    if (opacity < 0.02) return;
  }
  if (f.failed) y += (floor - 14 - y) * (f.still ? 1 : smooth(elapsed(f.now, f.ended) / SINK));
  const sway = f.failed ? 0.45 : Math.sin(s.spin * 2.2) * 0.2;
  p.fill({ x: x - 22, y, w: 44, h: 15 }, alpha(mix(cs.onPrimaryContainer, cs.error, f.errored), opacity), 7.5);
  s.avatar(f.parcel!.sdk, { x, y: y - 9 }, 24, sway, opacity);
}
