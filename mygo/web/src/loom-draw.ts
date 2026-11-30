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

// The loom (mygo/ui/picture/loom.go): each installation weaves a row across the warp, the one that runs with its shuttle
// as far as it has come. The rows of those that ended keep what became of them: whole where it succeeded, broken where it
// failed, short where it was cancelled.

import { clamp01, fillFront } from "./activity-model";
import type { Painting } from "./activity-paint";
import { NARROW, type Point } from "./camera";
import { accentColor, alpha, BLACK, mix, type Color, type Palette } from "./color";
import { shorten } from "./dom";
import { front, STATION, type Parcel, type Pipeline } from "./scene";
import { SHAPE, shapeOf } from "./shapes";

/** How far the threads of the warp stand apart, and how many of them a broken row misses. */
const WARP = 13;
const BREAK = 4;
/** The height of a woven row, and the room of the names of the rows beside the warp, where the picture is wide. */
const ROW = 22;
const NAME_COLUMN = 124;
/** The room over and under the rows, besides that of a line of text. */
const LABEL_ROOM = 18;

/** The rows of the loom, the oldest first: those of the installations that ended, and the one that is shown last. */
export function loomRows(pipeline: Pipeline, shown: Parcel | null): Parcel[] {
  if (!shown) return [];
  return [...pipeline.ended.filter((parcel) => parcel.task !== shown.task).reverse(), shown];
}

/** The colour of the threads of a parcel: that of its plugin, or of what became of it. */
function rowColor(cs: Palette, parcel: Parcel): Color {
  if (parcel.status === "failed") return cs.error;
  if (parcel.status === "cancelled") return cs.outline;
  return accentColor(cs, parcel.sdk);
}

/** Draws the loom. */
export function drawLoom(s: Painting): void {
  const { f, p, size } = s;
  const { cs } = p;
  const top = 16 * f.text;
  const bottom = (LABEL_ROOM + 20) * f.text;
  const named = size.w >= NARROW;
  const left = 16 + (named ? NAME_COLUMN * f.text : 0);
  const columns = Math.max(Math.trunc((size.w - left - 16) / WARP), 8);
  const x = left + (size.w - left - 16 - columns * WARP) / 2;
  const room = size.h - top - bottom;
  const rows = loomRows(f.pipeline, f.parcel).slice(-Math.max(Math.trunc(room / ROW), 1));
  const thread = alpha(cs.outline, 0.3);
  for (let c = 0; c <= columns; c++) p.fill({ x: x + c * WARP - 0.5, y: top - 6, w: 1, h: room + 12 }, thread, 0.5);
  // The rows in the middle of the warp.
  const start = top + (room - rows.length * ROW) / 2;
  rows.forEach((parcel, i) => {
    const y = start + i * ROW;
    const shown = i === rows.length - 1 && !!f.parcel;
    weave(s, parcel, shown, { x, y }, columns);
    if (named) s.text(shorten(`${parcel.sdk} ${parcel.version}`, 20), x - 10, y + ROW / 2, 10.5, shown ? 700 : 500, shown ? cs.onSurface : cs.onSurfaceVariant, 1);
  });
  const foot = size.h - bottom / 2 - 2;
  const end = s.queued(size.w - 12, foot);
  if (f.parcel) s.text(s.parcelName() + " · " + s.stageName(), size.w / 2, foot, 12, 600, cs.onSurface, 0.5, end);
}

/** How far the row of a parcel is woven, from 0 to 1: the shown one as far as it has come, the others as they ended. */
export function rowFront(s: Painting, parcel: Parcel, shown: boolean): number {
  const woven = front(parcel);
  if (!shown) return woven;
  // The last threads go in as the installation ends.
  if (s.f.done) return Math.max(fillFront(s.f), woven * clamp01(s.f.over[STATION.done]));
  return s.f.running ? fillFront(s.f) : woven;
}

// Weaves the row of a parcel at `at`: the shown one as far as it has come with its shuttle, the others as they ended.
function weave(s: Painting, parcel: Parcel, shown: boolean, at: Point, columns: number): void {
  const { f, p } = s;
  const { cs } = p;
  const reach = rowFront(s, parcel, shown);
  let woven = Math.round(reach * columns);
  const accent = rowColor(cs, parcel);
  const ground = cs.surfaceContainerLow;
  const failed = parcel.status === "failed";
  let gap = -1;
  if (failed) woven = gap = Math.min(Math.max(woven, 2), columns - BREAK - 1);
  const inner = Math.min(ROW - 6, WARP - 3);
  for (let c = 0; c < columns; c++) {
    // Threads alternate over and under: a higher and a stronger one in turn.
    const over = (c + parcel.task) % 2 === 0;
    let color = mix(ground, accent, over ? 0.95 : 0.62);
    if (c >= woven) {
      // The threads past the break hang loose.
      if (!(failed && c >= gap + BREAK)) continue;
      color = mix(ground, cs.error, 0.14);
    }
    p.fill({ x: at.x + c * WARP + 0.5, y: at.y + (ROW - inner) / 2 - 0.75 + (over ? 1.5 : 0), w: WARP - 1, h: inner }, color, inner / 2);
  }
  const middle = at.y + ROW / 2;
  if (failed) {
    const x = at.x + (gap + BREAK / 2) * WARP;
    p.shape(p.res.outline(SHAPE.softBurst), x, middle, ROW * 1.05, 0, cs.error);
    p.icon("#i-error-fill", x, middle, ROW * 0.62, cs.onError);
  }
  if (shown && f.running) shuttle(s, { x: at.x + Math.min(reach * columns, columns) * WARP + 12, y: middle });
  if (shown && f.done) s.burst({ x: at.x + columns * WARP, y: middle }, 70);
}

// The shuttle of the loom at `at`, which bobs as it weaves.
function shuttle(s: Painting, at: Point): void {
  const { f, p } = s;
  const { cs } = p;
  const y = at.y + Math.sin(s.spin * 9) * 2;
  const w = Math.max(ROW * 1.9, 30);
  const h = Math.max(ROW, 15);
  const box = { x: at.x - w / 2, y: y - h / 2, w, h };
  p.shadow(box, h / 2, 0, 2, 6, alpha(BLACK, 0.2));
  p.fill(box, cs.onPrimaryContainer, h / 2);
  p.shape(p.res.outline(shapeOf(f.parcel!.sdk)), at.x, y, h * 0.74, s.spin * 3, cs.primaryContainer);
}
