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

// The water of the map of an environment, the same as the desktop's (mygo/ui/picture/river.go): a river is a band that
// follows its course, with a rim a little wider under its water and a current of short strokes that drift downstream; a
// missing version is a dry bed with cracks, and one that installs fills its bed behind a wave. All colours are opaque, so
// that water merges where rivers meet.

import type { Camera, Point } from "./camera";
import { accentColor, css, mix, type Color, type Palette } from "./color";
import type { Painter } from "./paint";
import { RIVER_RISE, RIVER_STEPS, type Place, type Water } from "./river";

/** How many strokes of the current a river has, how many pieces each is drawn with, and how long it is, of the river. */
const STROKES = 4;
const PIECES = 3;
const STROKE_LENGTH = 0.09;

/** The part of x after its point, from 0 to 1. */
const frac = (x: number) => x - Math.floor(x);

/** The place `off` pixels across the course from the middle of the river at a place. */
const across = (place: Place, off: number): Point => ({ x: place.at.x + place.normal.x * off, y: place.at.y + place.normal.y * off });

// Continues the path smoothly through the points, from the one that it is at, the first of them.
function curve(ctx: CanvasRenderingContext2D, points: readonly Point[]): void {
  for (let i = 1; i + 1 < points.length; i++) {
    ctx.quadraticCurveTo(points[i].x, points[i].y, (points[i].x + points[i + 1].x) / 2, (points[i].y + points[i + 1].y) / 2);
  }
  const last = points[points.length - 1];
  ctx.lineTo(last.x, last.y);
}

/** Draws a river that rests in a crowded map as far as `front`: one stroke of one colour, as wide as its middle. */
export function strand(p: Painter, water: Water, front: number, color: Color): void {
  if (front <= 0) return;
  const end = Math.min(front, 1);
  const steps = RIVER_STEPS / 2;
  const { ctx } = p;
  ctx.beginPath();
  let half = 0;
  for (let i = 0; i <= steps; i++) {
    const place = water.span(Math.min(i / steps, end));
    half += place.half;
    if (i) ctx.lineTo(place.at.x, place.at.y);
    else ctx.moveTo(place.at.x, place.at.y);
    if (i / steps >= end) break;
  }
  ctx.strokeStyle = css(color);
  ctx.lineWidth = (2 * half) / (Math.min(Math.ceil(end * steps), steps) + 1);
  ctx.lineCap = "round";
  ctx.lineJoin = "round";
  ctx.stroke();
}

/**
 * Draws the water from its source as far as `front`, `grow` pixels wider than the river on each side, in the colour that
 * `paint` answers along the way, with round ends. Nothing where the water has not left its source.
 */
export function ribbon(p: Painter, water: Water, front: number, grow: number, paint: (t: number) => Color): void {
  if (front <= 0) return;
  const end = Math.min(front, 1);
  const places: Place[] = [];
  for (let i = 0; i / RIVER_STEPS < end; i++) places.push(water.span(i / RIVER_STEPS));
  places.push(water.span(end));
  const first = places[0];
  const last = places[places.length - 1];
  const { ctx } = p;
  const left = places.map((place) => across(place, place.half + grow));
  const right = places.map((place) => across(place, -(place.half + grow))).reverse();
  if (first.at.x === last.at.x && first.at.y === last.at.y) {
    ctx.fillStyle = css(paint(end));
  } else {
    const gradient = ctx.createLinearGradient(first.at.x, first.at.y, last.at.x, last.at.y);
    gradient.addColorStop(0, css(paint(0)));
    gradient.addColorStop(1, css(paint(end)));
    ctx.fillStyle = gradient;
  }
  ctx.beginPath();
  ctx.moveTo(left[0].x, left[0].y);
  curve(ctx, left);
  ctx.lineTo(right[0].x, right[0].y);
  curve(ctx, right);
  ctx.closePath();
  ctx.fill();
  // The ends of the water are round: a disc at its source and one at its front.
  for (const place of [first, last]) {
    ctx.beginPath();
    ctx.arc(place.at.x, place.at.y, Math.max(place.half + grow, 0), 0, Math.PI * 2);
    ctx.fill();
  }
}

/**
 * Draws the strokes of the current as far as `front`, `flow` seconds into it: each in a lane of its own, with a wave
 * across it as that of the wavy progress indicator of Material 3 Expressive.
 */
export function current(p: Painter, water: Water, flow: number, front: number, seed: number, light: Color, deep: Color): void {
  for (let k = 0; k < STROKES; k++) {
    const speed = 0.17 + 0.035 * ((k * 7) % STROKES);
    const start = frac(seed * 0.37 + k / STROKES + flow * speed) * front;
    const lane = (frac(k * 0.618 + seed * 0.13) - 0.5) * 1.1;
    const pieces: [Point, Point][] = [];
    // A place of the stroke, `along` from 0 to 1.
    const at = (along: number) => {
      const t = start + STROKE_LENGTH * along;
      const place = water.span(t);
      const wave = Math.sin(t * 30 - flow * 6 + k) * 0.14;
      return { point: across(place, (lane + wave) * place.half), t };
    };
    let last = at(0);
    for (let s = 1; s <= PIECES; s++) {
      const next = at(s / PIECES);
      if (next.t <= front) pieces.push([last.point, next.point]);
      last = next;
    }
    p.bars(pieces, 1.6 + (k % 3) * 0.5, k % 3 === 0 ? deep : light);
  }
}

/**
 * Draws both banks of the river from `from` to `to` of it in dashes of `on` pixels with gaps of `off`, the first `start`
 * pixels along them, each dash `width` wide.
 */
export function banks(p: Painter, water: Water, from: number, to: number, start: number, on: number, off: number, width: number, color: Color): void {
  const period = on + off;
  const length = Math.max(water.length, 1);
  const first = (start % period) - period;
  const dashes: [Point, Point][] = [];
  for (const side of [1, -1]) {
    // The place of the bank s pixels along the river.
    const at = (s: number) => {
      const place = water.span(s / length);
      return across(place, place.half * side);
    };
    for (let k = 0; k < Math.floor(length / period) + 2; k++) {
      const s = first + k * period;
      const low = Math.max(s, from * length);
      const high = Math.min(s + on, to * length);
      if (high > low) dashes.push([at(low), at(high)]);
    }
  }
  p.bars(dashes, width, color);
}

/** The cracks of a dry bed. */
export function cracks(p: Painter, water: Water, color: Color): void {
  const lines: [Point, Point][] = [];
  for (let k = 1; k < 6; k++) {
    const place = water.span(k / 6);
    const along = { x: place.normal.y, y: -place.normal.x };
    const a = across(place, -place.half * 0.55);
    const m = { x: place.at.x + along.x * 3, y: place.at.y + along.y * 3 };
    const b = across(place, place.half * 0.6);
    lines.push([a, m], [m, b]);
  }
  p.bars(lines, 1, color);
}

/** The front of the water that fills a bed as an installation goes on: a wave across the river at `front`. */
export function wavefront(p: Painter, water: Water, front: number, flow: number, color: Color): void {
  const place = water.span(front);
  const along = { x: place.normal.y, y: -place.normal.x };
  const points = Array.from({ length: 9 }, (_, i) => {
    const s = i / 4 - 1;
    const push = Math.sin(s * 5 + flow * 8) * 2.4;
    const at = across(place, s * place.half);
    return { x: at.x + along.x * push, y: at.y + along.y * push };
  });
  p.bars(points.slice(1).map((next, i): [Point, Point] => [points[i], next]), 3, color);
}

/** An ellipse on the ground around (x, z), rx to each side and rz forwards and backwards, as `camera` sees it. */
export function pool(p: Painter, camera: Camera, x: number, z: number, rx: number, rz: number, color: Color): void {
  if (color.a <= 0 || rx <= 0 || rz <= 0) return;
  p.onFace(camera, [x - rx, RIVER_RISE, z + rz], [rx, 0, 0], [0, 0, -rz], () => p.fill({ x: 0, y: 0, w: 200, h: 200 }, color, 100));
}

/** The colours of the river of a plugin over the ground: its rim, its water, and the light and the deep strokes. */
export interface Hues {
  rim: Color;
  water: Color;
  light: Color;
  deep: Color;
}

/** The colours of the river of the plugin `sdk`, from the colours of its avatar. */
export function riverHues(cs: Palette, land: Color, sdk: string): Hues {
  const accent = accentColor(cs, sdk);
  const water = mix(land, accent, 0.36);
  return { rim: mix(land, accent, 0.62), water, light: mix(water, cs.surface, 0.7), deep: mix(water, accent, 0.55) };
}

/** The colours of a river faded toward the ground by t. */
export function toward(hues: Hues, land: Color, t: number): Hues {
  return { rim: mix(hues.rim, land, t), water: mix(hues.water, land, t), light: mix(hues.light, land, t), deep: mix(hues.deep, land, t) };
}
