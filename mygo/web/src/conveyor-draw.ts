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

// The drawing of the conveyor of the installations, the same as the desktop's (mygo/ui/picture/conveyor.go).

import { clamp01, CONFETTI, elapsed, seeded, SHAKE, smooth } from "./activity-model";
import type { Painting } from "./activity-paint";
import type { Camera, Point } from "./camera";
import { alpha, avatarColors, BLACK, css, mix, shade, WHITE, type Color } from "./color";
import {
  BELT_Y,
  BIN_Z,
  binSlide,
  conveyorCamera,
  CUBE_DELAY,
  CUBE_EVERY,
  CUBE_FLIGHT,
  HEAD_Y,
  PARCEL,
  QUEUE_X,
  SHELF_X,
  STATION_X,
  type ConveyorFrame,
} from "./conveyor-model";
import { initial, initialScale, shorten } from "./dom";
import * as morphs from "./morphs";
import type { Painter } from "./paint";
import type { Parcel } from "./scene";
import { morphed, SHAPE, shapeOf, type Cubic } from "./shapes";

/** Draws the conveyor. */
export function drawConveyor(s: Painting<ConveyorFrame>): void {
  const scene = new ConveyorScene(s, conveyorCamera(s.f, s.size));
  scene.floor();
  scene.queue();
  scene.belt();
  scene.stations();
  scene.bin(false);
  scene.parcel();
  scene.bin(true);
  scene.scan();
  scene.cubes();
  scene.name();
  scene.badges();
  scene.confetti();
}

/** Draws the world of a conveyor. */
class ConveyorScene {
  private readonly p: Painter;
  private readonly f: ConveyorFrame;

  constructor(
    private readonly s: Painting<ConveyorFrame>,
    private readonly camera: Camera,
  ) {
    this.p = s.p;
    this.f = s.f;
  }

  private at(x: number, y: number, z: number): Point {
    return this.camera.at(x, y, z);
  }

  private box(x: number, y: number, z: number, w: number, h: number, d: number, color: Color, radius: number): void {
    this.p.solid(this.camera, { x, y, z, w, h, d, color, radius });
  }

  private chip(text: string, x: number, y: number, size: number, background: Color, foreground: Color): void {
    this.p.chip(text, x, y, size, background, foreground, 0, this.s.size.w);
  }

  floor(): void {
    const color = alpha(this.p.cs.outline, 0.16);
    for (let x = -6.5; x <= 6.5; x += 0.65) {
      for (let z = -2.2; z <= 1.6; z += 0.65) {
        const at = this.at(x, -0.62, z);
        this.p.fill({ x: at.x - 1.3, y: at.y - 0.8, w: 2.6, h: 1.6 }, color, 0.8);
      }
    }
  }

  belt(): void {
    const { cs } = this.p;
    for (const x of [-4.4, -2.2, 0, 2.2, 4.15]) {
      for (const z of [0.45, -0.45]) this.box(x, -0.62, z, 0.16, 0.72, 0.14, cs.outlineVariant, 5);
    }
    this.box(-0.08, 0.02, 0, 9.4, 0.17, 1.3, cs.surfaceContainerHighest, 10);
    // The segments of the belt move as far as the parcel.
    let offset = this.f.x % 0.33;
    if (offset < 0) offset += 0.33;
    const slat = mix(cs.surfaceContainerHigh, cs.surface, 0.35);
    for (let x = -4.75 + offset; x < 4.5; x += 0.33) {
      const a = x;
      const b = Math.min(x + 0.25, 4.55);
      this.p.fillPolygon(slat, 5, this.at(a, 0.2, 0.54), this.at(b, 0.2, 0.54), this.at(b, 0.2, -0.54), this.at(a, 0.2, -0.54));
      this.p.fillPolygon(alpha(cs.outline, 0.18), 2, this.at(a, 0.2, -0.46), this.at(b, 0.2, -0.46), this.at(b, 0.2, -0.52), this.at(a, 0.2, -0.52));
    }
    const rail = mix(cs.outlineVariant, cs.outline, 0.35);
    for (const z of [-0.65, 0.65]) this.box(-0.08, 0.12, z, 9.55, 0.1, 0.08, rail, 5);
  }

  /** The gantries of the stations and the shelf, the farthest first. */
  stations(): void {
    const items = [
      { depth: this.camera.depth(SHELF_X, 0.5, 0.1), draw: () => this.shelf() },
      ...STATION_X.map((x, i) => ({ depth: this.camera.depth(x, 1, 0.5), draw: () => this.gantry(i) })),
    ];
    for (const item of items.sort((a, b) => b.depth - a.depth)) item.draw();
  }

  private gantry(k: number): void {
    const { cs } = this.p;
    const x = STATION_X[k];
    const on = this.f.on[k];
    const tone = mix(mix(mix(cs.outlineVariant, cs.primary, on), cs.tertiary, this.f.over[k] * 0.55), cs.error, this.f.bad[k]);
    const frame = mix(cs.surfaceContainerHighest, tone, 0.3);
    this.box(x + 0.72, 0.05, 0.86, 0.17, HEAD_Y + 0.12, 0.17, frame, 7);
    this.box(x + 0.36, HEAD_Y + 0.04, 0.86, 0.88, 0.13, 0.13, frame, 6);
    this.box(x, HEAD_Y + 0.04, 0.43, 0.13, 0.13, 0.99, frame, 6);
    this.box(x + 0.72, 0.05, 0.86, 0.3, 0.1, 0.3, mix(cs.surfaceContainerHighest, tone, 0.5), 8);
    if (on <= 0.05) return;
    // The light over the station that works, which fades from the top down.
    const points = [
      this.at(x, HEAD_Y - 0.3, 0),
      this.at(x + 0.9, BELT_Y, 0.55),
      this.at(x + 0.9, BELT_Y, -0.55),
      this.at(x - 0.9, BELT_Y, -0.55),
      this.at(x - 0.9, BELT_Y, 0.55),
    ];
    const ys = points.map((point) => point.y);
    const light = cs.primaryFixedDim;
    const gradient = this.p.ctx.createLinearGradient(0, Math.min(...ys), 0, Math.max(...ys));
    gradient.addColorStop(0, css(alpha(light, 0.34 * Math.min(on, 1))));
    gradient.addColorStop(1, css(alpha(light, 0)));
    this.p.roundedPolygonPath(points, 3);
    this.p.ctx.fillStyle = gradient;
    this.p.ctx.fill();
  }

  private shelf(): void {
    const { cs } = this.p;
    const f = this.f;
    for (const z of [-0.62, 0.62]) this.box(SHELF_X + z, -0.62, 0.42, 0.13, 2.0, 0.13, cs.outlineVariant, 5);
    for (const y of [0.12, 0.57, 1.0]) this.box(SHELF_X, y - 0.07, 0, 1.38, 0.07, 0.95, cs.surfaceContainerHighest, 5);
    // The versions installed before, the newest on top, below the one that lands.
    const before = f.pipeline.ended.filter((parcel) => parcel.status === "succeeded" && (!f.done || parcel.task !== f.parcel?.task));
    [0.57, 0.12].forEach((y, i) => {
      if (i >= before.length) return;
      this.box(SHELF_X, y, -0.05, 1.0, 0.28, 0.66, mix(cs.surfaceContainerHighest, cs.outlineVariant, 0.35), 7);
      // A little below the middle, where the shelf above does not hide it.
      const at = this.at(SHELF_X, y + 0.11, -0.38);
      const size = Math.min(Math.max(this.camera.scale * 0.17, 8), 11) * f.text;
      const room = this.at(SHELF_X + 0.5, y + 0.11, -0.38).x - this.at(SHELF_X - 0.5, y + 0.11, -0.38).x;
      this.p.label(this.fitted(before[i].version, size, 700, room), at.x, at.y, size, 700, cs.onSurfaceVariant);
    });
    const t = f.tile;
    if (t > 0.001 && f.done && f.parcel) {
      const w = 0.9 + 0.14 * t;
      const h = 0.44 * Math.min(Math.max(t * 1.4, 0.4), 1.15);
      this.box(SHELF_X, 1.0, -0.05, w, h, 0.68, cs.primaryFixedDim, 10);
      const at = this.at(SHELF_X, 1.0 + h / 2, -0.39);
      const letters = Math.min(Math.max(this.camera.scale * 0.19, 9), 12) * f.text;
      const room = this.at(SHELF_X + w / 2, 1.0 + h / 2, -0.39).x - this.at(SHELF_X - w / 2, 1.0 + h / 2, -0.39).x;
      this.p.label(this.fitted(f.parcel.version, letters, 800, room), at.x, at.y, letters, 800, cs.onPrimaryFixed);
      const badge = this.at(SHELF_X + 0.55, 1.0 + h + 0.06, -0.4);
      const size = Math.min(Math.max(this.camera.scale * 0.4, 16), 26) * t;
      this.p.shape(this.p.res.outline(SHAPE.sunny), badge.x, badge.y, size, 0, cs.tertiary);
      this.p.icon("#i-check-fill", badge.x, badge.y, size * 0.7, cs.onTertiary);
    }
    const at = this.at(SHELF_X, 2.0, 0);
    this.chip(this.s.texts.shelf, at.x, at.y - 8, 11 * f.text, cs.surfaceContainer, cs.onSurfaceVariant);
  }

  // The text cut so that it is at most `room` wide, such as a long version on a shelf.
  private fitted(text: string, size: number, weight: number, room: number): string {
    let shown = text;
    for (let runes = Array.from(text).length; runes > 4 && this.p.measure(shown, size, weight).w > room - 4; runes--) {
      shown = shorten(text, runes - 1);
    }
    return shown;
  }

  /** The tray of the installations that wait, with a parcel for each of the first two. */
  queue(): void {
    const { cs } = this.p;
    const waiting = this.f.pipeline.queue;
    this.box(QUEUE_X, -0.62, 0, 1.35, 0.8, 1.1, cs.surfaceContainer, 12);
    waiting.slice(0, 2).forEach((parcel, i) => {
      const y = 0.19 + i * 0.62;
      const { background, foreground } = avatarColors(cs, parcel.sdk);
      const h = PARCEL.h * 0.58;
      const d = PARCEL.d * 0.58;
      this.box(QUEUE_X, y, 0, PARCEL.w * 0.58, h, d, mix(background, cs.surfaceContainerHighest, 0.45), 9);
      const at = this.at(QUEUE_X, y + h / 2, -d / 2);
      const size = this.camera.scale * 0.36;
      this.p.shape(this.p.res.outline(shapeOf(parcel.sdk)), at.x, at.y, size, 0, background);
      this.p.label(initial(parcel.sdk), at.x, at.y, size * (initialScale(parcel.sdk) + 0.03), 800, foreground);
    });
    if (!waiting.length) return;
    const at = this.at(QUEUE_X, 0.6 + 0.62 * Math.min(waiting.length, 2), 0);
    this.chip(this.s.texts.queued(waiting.length), at.x, at.y, 11 * this.f.text, cs.surfaceContainer, cs.onSurfaceVariant);
  }

  bin(front: boolean): void {
    if (binSlide(this.f) <= 0) return;
    const { cs } = this.p;
    const x = STATION_X[Math.min(this.f.station, 3)];
    const z = BIN_Z;
    const wall = mix(cs.errorContainer, cs.error, 0.18);
    if (!front) {
      this.box(x, -0.66, z, 1.95, 0.08, 1.25, mix(cs.errorContainer, cs.surfaceContainer, 0.35), 10);
      this.box(x, -0.62, z + 0.62, 1.95, 0.5, 0.1, wall, 7);
      this.box(x - 0.97, -0.62, z, 0.1, 0.5, 1.25, wall, 7);
      return;
    }
    this.box(x + 0.97, -0.62, z, 0.1, 0.4, 1.25, wall, 7);
    this.box(x, -0.62, z - 0.62, 1.95, 0.4, 0.1, wall, 7);
  }

  /**
   * The parcel with the version that installs: its download fills it, it opens while it unpacks, and it goes into the bin
   * where it failed.
   */
  parcel(): void {
    const f = this.f;
    const parcel = f.parcel;
    if (!parcel || f.gone > 0.98) return;
    const { cs } = this.p;
    const slide = binSlide(f);
    let x = f.x;
    if (f.failed && !f.still) {
      const shaken = elapsed(f.now, f.ended);
      if (shaken < SHAKE) x += Math.sin((shaken / 1000) * 48) * 0.07 * (1 - shaken / SHAKE);
    }
    const y = BELT_Y - 0.06 - 0.81 * slide;
    const z = BIN_Z * slide;
    const lean = f.failed || f.done ? 0 : Math.min(Math.max((STATION_X[Math.min(f.station, 3)] - f.x) * -0.06, -0.12), 0.12);
    const w = PARCEL.w;
    const h = PARCEL.h * (1 - 0.84 * f.gone);
    const d = PARCEL.d;
    const { background, foreground } = avatarColors(cs, parcel.sdk);
    const base = mix(cs.primaryFixedDim, cs.errorContainer, f.errored);
    const fill = f.fill;
    const full = fill > 0.995 ? 0.82 : 0;
    const empty = mix(cs.surfaceContainerHighest, cs.surfaceContainer, 0.4);
    let body = mix(empty, base, smooth(fill) * 0.18 + full + f.errored);
    if (f.gone > 0) body = alpha(body, 1 - f.gone);
    const open = f.lid > 0.01;
    this.p.solid(this.camera, { x, y, z, w, h, d, color: body, radius: 9, lean, open });
    const front = z - d / 2;
    const left = x - w / 2;
    const fw = w * 100;
    const fh = h * 100;
    this.p.onFace(this.camera, [left + lean, y + h, front], [1, 0, 0], [-lean / h, -1, 0], () => {
      this.p.clip({ x: 0, y: 0, w: fw, h: fh }, 8, () => {
        if (fill > 0.002 && fill < 0.996 && !f.failed) {
          const amplitude = f.still ? 0 : 3.4 * clamp01(fill * 6) * clamp01((1 - fill) * 6);
          this.s.liquid({ x: 0, y: 0, w: fw, h: fh }, fh * (1 - fill), amplitude, base);
        }
        // The ribs of a container.
        for (let u = 14; u < fw - 8; u += 13) {
          this.p.fill({ x: u, y: 6, w: 3, h: fh - 12 }, alpha(BLACK, 0.07));
          this.p.fill({ x: u + 3, y: 6, w: 2, h: fh - 12 }, alpha(WHITE, 0.18));
        }
      });
      if (fh < 60) return;
      // The label of the parcel, with the avatar of the plugin.
      const card = { x: fw / 2 - 34, y: fh / 2 - 32, w: 68, h: 64 };
      this.p.fill(card, alpha(cs.surface, 0.96), 12);
      const ax = card.x + card.w / 2;
      const ay = card.y + card.h / 2;
      this.p.shape(this.p.res.outline(shapeOf(parcel.sdk)), ax, ay, 48, 0, background);
      this.p.label(initial(parcel.sdk), ax, ay, 48 * (initialScale(parcel.sdk) + 0.08), 800, foreground);
    });
    if (!open) return;
    // The lid turns up on its hinge at the back.
    const angle = f.lid * 1.95;
    const back = z + d / 2;
    this.p.fillPolygon(
      shade(base, 0.45),
      6,
      this.at(left + 0.06, y + h - 0.02, back - 0.06),
      this.at(x + w / 2 - 0.06, y + h - 0.02, back - 0.06),
      this.at(x + w / 2 - 0.06, y + h - 0.02, front + 0.06),
      this.at(left + 0.06, y + h - 0.02, front + 0.06),
    );
    const ly = y + h + Math.sin(angle) * d;
    const lz = back - Math.cos(angle) * d;
    let color = shade(base, angle > 1.57 ? 0.24 : -0.2);
    if (f.gone > 0) color = alpha(color, 1 - f.gone);
    this.p.fillPolygon(color, 7, this.at(left, y + h, back), this.at(x + w / 2, y + h, back), this.at(x + w / 2, ly, lz), this.at(left, ly, lz));
  }

  /** What the parcel holds, under it. */
  name(): void {
    const f = this.f;
    if (!f.parcel || f.gone > 0.5) return;
    const { cs } = this.p;
    const slide = binSlide(f);
    const at = this.at(f.x, -0.2 - 0.5 * slide, BIN_Z * slide - 0.72);
    const background = mix(cs.primaryContainer, cs.errorContainer, f.errored);
    const foreground = mix(cs.onPrimaryContainer, cs.onErrorContainer, f.errored);
    this.chip(`${f.parcel.sdk} ${f.parcel.version}`, at.x, at.y + 8 * f.text, 12 * f.text, alpha(background, 1 - 2 * f.gone), alpha(foreground, 1 - 2 * f.gone));
  }

  /** The beam that checks the parcel at the third station. */
  scan(): void {
    const f = this.f;
    if (!f.running || f.station !== 2 || f.still) return;
    // From when the parcel arrived, or from the start of the clock for one that was there when the picture appeared.
    const u = (((f.since === null ? f.now : f.now - f.since) / 1100) % 1 + 1) % 1;
    const x = STATION_X[2] - 0.85 + smooth(u) * 1.7;
    const points = [this.at(x, 1.5, -0.62), this.at(x, 1.5, 0.62), this.at(x, BELT_Y, 0.62), this.at(x, BELT_Y, -0.62)];
    const { cs } = this.p;
    this.p.fillPolygon(alpha(cs.primaryFixedDim, 0.3), 5, ...points);
    this.p.line(points[0], points[3], 2.5, cs.primary);
    this.p.line(points[3], points[2], 2.5, alpha(cs.primary, 0.5));
  }

  /** What the parcel unpacks, which flies to the shelf. */
  cubes(): void {
    const f = this.f;
    if (f.still || !f.parcel || !(f.running || f.done) || f.station < 3 || f.tile > 0.99) return;
    const { cs } = this.p;
    const colors = [cs.tertiaryContainer, cs.secondaryContainer, cs.primaryContainer, cs.primaryFixedDim];
    for (let k = 0; k < 4; k++) {
      const flight = f.done ? elapsed(f.now, f.ended) : elapsed(f.now, f.since) - CUBE_DELAY - k * CUBE_EVERY;
      if (flight < 0) continue;
      const u = clamp01(flight / CUBE_FLIGHT);
      const tx = SHELF_X - 0.24 + (k % 2) * 0.48;
      const ty = 1.05 + Math.floor(k / 2) * 0.22;
      const x = STATION_X[3] + (tx - STATION_X[3]) * smooth(u);
      const y = 1.1 + (ty - 1.1) * u + Math.sin(Math.PI * u) * 1.1;
      this.box(x, y, -0.05, 0.42, 0.2, 0.46, alpha(colors[k], 1 - f.tile), 7);
    }
  }

  /**
   * The signs of the stations: a circle that turns into a cookie while its stage runs, a sun once it is over and a soft
   * burst where it failed, with the name of the stage over it.
   */
  badges(): void {
    const f = this.f;
    const { cs } = this.p;
    for (let i = 0; i < 4; i++) {
      const on = f.on[i];
      const over = f.over[i];
      const bad = f.bad[i];
      const at = this.at(STATION_X[i], HEAD_Y, -0.04);
      const size = Math.min(Math.max(this.camera.scale * 0.76, 28), 50) * (1 + 0.12 * on + 0.08 * bad);
      if (at.x < size * 0.2 || at.x > this.s.size.w - size * 0.2) continue;
      let outline: Cubic[];
      let rotation = 0;
      if (bad > 0.01) outline = morphed(morphs.failed, clamp01(bad));
      else if (over > 0.01) outline = morphed(morphs.over, clamp01(over));
      else {
        outline = morphed(morphs.running, clamp01(on));
        rotation = on * this.s.spin * 0.9;
      }
      const { background, foreground } = this.s.stageColors(i);
      this.p.shadow({ x: at.x - size * 0.45, y: at.y - size * 0.45, w: size * 0.9, h: size * 0.9 }, size * 0.45, 0, 3, 8, alpha(BLACK, 0.18));
      this.p.shape(outline, at.x, at.y, size, rotation, background);
      this.p.icon(this.s.stageIcon(i), at.x, at.y, size * 0.56, foreground);
      if (i === 1 && on > 0.05 && !f.failed) this.s.ring(at, size * 0.72, f.fill, on);
      let text = this.s.texts.stages[i];
      if (bad > 0.5) text = this.s.texts.failed;
      else if (i === 1 && on > 0.5 && f.parcel?.progress !== undefined) text += " " + this.s.texts.percent(Math.round(f.fill * 100));
      this.chip(
        text,
        at.x,
        at.y - size * 0.72 - 12 * f.text - 6 * on,
        11 * f.text,
        mix(mix(mix(cs.surfaceContainer, cs.primaryContainer, on), cs.tertiaryContainer, over), cs.errorContainer, bad),
        mix(mix(mix(cs.onSurfaceVariant, cs.onPrimaryContainer, on), cs.onTertiaryContainer, over), cs.onErrorContainer, bad),
      );
    }
  }

  /** The confetti that bursts over the shelf when a version lands. */
  confetti(): void {
    const f = this.f;
    const since = elapsed(f.now, f.ended);
    if (f.still || !f.done || !f.parcel || since >= CONFETTI) return;
    const t = since / 1000;
    const { cs } = this.p;
    const colors = [cs.primary, cs.primaryFixedDim, cs.tertiary, cs.secondary, cs.tertiaryContainer];
    const outlines = [SHAPE.cookie9, SHAPE.clover4, SHAPE.sunny].map((shape) => this.p.res.outline(shape));
    for (const [i, piece] of confettiPieces(f.parcel).entries()) {
      const { angle, speed, rise, size } = piece;
      const x = SHELF_X + Math.cos(angle) * speed * 0.7 * t;
      const y = 1.35 + rise * t - 2.1 * t * t;
      const z = -0.1 + Math.sin(angle) * speed * 0.5 * t;
      const at = this.at(x, y, z);
      const color = alpha(colors[i % colors.length], clamp01((1.5 - t) * 1.6));
      this.p.shape(outlines[i % outlines.length], at.x, at.y, size * this.camera.scale, t * 5 + angle, color);
    }
  }
}

/** The pieces of the confetti of a task, the same in every frame (see seeded). */
export function confettiPieces(parcel: Pick<Parcel, "task">): { angle: number; speed: number; rise: number; size: number }[] {
  const random = seeded(parcel.task);
  return Array.from({ length: 22 }, () => ({ angle: random() * Math.PI * 2, speed: 0.8 + random() * 1.8, rise: 1.2 + random() * 1.9, size: 0.12 + random() * 0.1 }));
}
