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

// What the modes of the picture of the installations draw with (mygo/ui/picture/activity.go): the colours and names of
// the stages and of what became of the installation, texts held within the picture, the chip of those that wait, and the
// liquid, the ring and the confetti that more than one mode draws.

import { clamp01, CONFETTI, elapsed, seeded, type ActivityFrame } from "./activity-model";
import type { Point, Size } from "./camera";
import { alpha, avatarColors, css, mix, type Color } from "./color";
import { initial, initialScale, shorten } from "./dom";
import type { Painter, Rect } from "./paint";
import { STATION } from "./scene";
import { SHAPE, shapeOf } from "./shapes";

/** What the pictures of the installations write, in the language of the page. */
export interface ActivityTexts {
  /** The names of the stages: resolve, download, verify, unpack and installed. */
  stages: readonly string[];
  failed: string;
  cancelled: string;
  /** The name of where the versions that are installed are. */
  shelf: string;
  percent: (percent: number) => string;
  queued: (count: number) => string;
}

/** The icons of the stages, whose shape says what the stage does. */
const STAGE_ICONS = ["#i-search-fill", "#i-download-fill", "#i-verified-fill", "#i-unarchive-fill", "#i-task-alt"];

/** One painting of a picture of the installations. */
export class Painting<F extends ActivityFrame = ActivityFrame> {
  /** The seconds that what turns or waves has gone on, 0 while nothing does. */
  readonly spin: number;

  constructor(
    readonly p: Painter,
    readonly f: F,
    readonly size: Size,
    readonly texts: ActivityTexts,
  ) {
    this.spin = !f.still && f.running ? (f.now % 100000) / 1000 : 0;
  }

  /** The name of the stage that the parcel is at, with how far its download has come, or what became of it. */
  stageName(): string {
    const f = this.f;
    if (f.failed) return this.texts.failed;
    if (f.cancelled) return this.texts.cancelled;
    if (f.done) return this.texts.stages[STATION.done];
    if (!f.running) return this.texts.stages[STATION.resolve];
    let name = this.texts.stages[Math.min(f.station, STATION.done)];
    if (f.station === STATION.download && f.parcel?.progress !== undefined) name += " " + this.texts.percent(Math.round(f.fill * 100));
    return name;
  }

  /** What the parcel holds: the plugin and the version. */
  parcelName(): string {
    return this.f.parcel ? `${this.f.parcel.sdk} ${this.f.parcel.version}` : "";
  }

  /** The colours of the parcel by what became of it. */
  stateColors(): { background: Color; foreground: Color } {
    const { cs } = this.p;
    const f = this.f;
    if (f.failed) return { background: cs.errorContainer, foreground: cs.onErrorContainer };
    if (f.done) return { background: cs.tertiaryContainer, foreground: cs.onTertiaryContainer };
    if (f.cancelled) return { background: cs.surfaceContainerHighest, foreground: cs.onSurfaceVariant };
    return { background: cs.primaryContainer, foreground: cs.onPrimaryContainer };
  }

  /** The colours of the sign of stage i, as the stations of the conveyor have them. */
  stageColors(i: number): { background: Color; foreground: Color } {
    const { cs } = this.p;
    const [on, over, bad] = [this.f.on[i], this.f.over[i], this.f.bad[i]];
    return {
      background: mix(mix(mix(cs.surfaceContainerHighest, cs.primary, on), cs.tertiaryContainer, over), cs.errorContainer, bad),
      foreground: mix(mix(mix(cs.onSurfaceVariant, cs.onPrimary, on), cs.onTertiaryContainer, over), cs.onErrorContainer, bad),
    };
  }

  /** The colour of the sign of stage i where it is only an icon or a name: primary while it runs, tertiary once over. */
  stageAccent(i: number): Color {
    const { cs } = this.p;
    if (this.f.bad[i] > 0.5) return cs.error;
    if (this.f.on[i] > 0.5) return cs.primary;
    if (this.f.over[i] > 0.5) return cs.tertiary;
    return cs.onSurfaceVariant;
  }

  /** The icon of the sign of stage i: that of the stage, a check once it is over and an error where it failed. */
  stageIcon(i: number): string {
    if (this.f.bad[i] > 0.5) return "#i-error-fill";
    if (this.f.over[i] > 0.5) return "#i-check-fill";
    return STAGE_ICONS[i];
  }

  /**
   * A line of text at the height y of its middle: its x is where `align` (0 left, 0.5 middle, 1 end) puts it, held within
   * the picture and left of `end`, where what is beside it begins. A text that is too long is cut with an ellipsis.
   */
  text(text: string, x: number, y: number, size: number, weight: number, color: Color, align: number, end = this.size.w, family?: string): void {
    const points = size * this.f.text;
    const room = end - 16;
    let shown = text;
    let measured = this.p.measure(shown, points, weight, family);
    while (measured.w > room && Array.from(shown).length > 4) {
      shown = shorten(text, Array.from(shown).length - 2);
      measured = this.p.measure(shown, points, weight, family);
    }
    const left = Math.min(Math.max(x - measured.w * align, 8), end - measured.w - 8);
    this.p.text(shown, left, y - measured.h / 2, points, weight, color, family);
  }

  /** The chip that says how many installations wait, which ends at x; null where none waits. */
  queuedBox(x: number, y: number): Rect | null {
    const count = this.f.pipeline.queue.length;
    if (!count) return null;
    const { w, h } = this.p.measure(this.texts.queued(count), 11 * this.f.text, 600);
    const width = w + 18 * this.f.text;
    const height = Math.max(h, 23 * this.f.text);
    return { x: x - width, y: y - height / 2, w: width, h: height };
  }

  /** Draws how many installations wait, in a chip that ends at x. Returns where it begins, and the right edge without it. */
  queued(x: number, y: number): number {
    const box = this.queuedBox(x, y);
    if (!box) return this.size.w;
    const text = this.texts.queued(this.f.pipeline.queue.length);
    const size = 11 * this.f.text;
    const { w, h } = this.p.measure(text, size, 600);
    this.p.fill(box, this.p.cs.surfaceContainerHigh, box.h / 2);
    this.p.text(text, box.x + (box.w - w) / 2, y - h / 2, size, 600, this.p.cs.onSurfaceVariant);
    return box.x;
  }

  /** The shape of a plugin with its initial, `size` pixels wide at `at`, turned and as opaque as `opacity`. */
  avatar(sdk: string, at: Point, size: number, turned: number, opacity: number): void {
    if (size < 1 || opacity < 0.02) return;
    const { background, foreground } = avatarColors(this.p.cs, sdk);
    this.p.shape(this.p.res.outline(shapeOf(sdk)), at.x, at.y, size, turned, alpha(background, opacity));
    this.p.label(initial(sdk), at.x, at.y, size * (initialScale(sdk) + 0.03), 800, alpha(foreground, opacity));
  }

  /** The seconds since the parcel reached its stage, and a long time where it did before the picture was drawn. */
  sinceStage(): number {
    return elapsed(this.f.now, this.f.since) / 1000;
  }

  /** Shapes that fly from `at` as an installation succeeds, as confetti does, as far as `reach`. */
  burst(at: Point, reach: number): void {
    const f = this.f;
    const since = elapsed(f.now, f.ended);
    if (f.still || !f.done || !f.parcel || since >= CONFETTI) return;
    const { cs } = this.p;
    const t = since / 1000;
    const colors = [cs.primary, cs.primaryFixedDim, cs.tertiary, cs.secondary, cs.tertiaryContainer];
    const outlines = [SHAPE.cookie9, SHAPE.clover4, SHAPE.sunny].map((shape) => this.p.res.outline(shape));
    const random = seeded(f.parcel.task);
    for (let i = 0; i < 18; i++) {
      const angle = random() * Math.PI * 2;
      const speed = 0.5 + random() * 0.7;
      const distance = reach * speed * (1 - (1 - Math.min(t / 0.9, 1)) ** 3);
      const x = at.x + Math.cos(angle) * distance;
      const y = at.y + Math.sin(angle) * distance + reach * 0.35 * t * t;
      const size = 6 + random() * 7;
      this.p.shape(outlines[i % outlines.length], x, y, size, t * 5 + angle, alpha(colors[i % colors.length], clamp01((1.5 - t) * 1.6)));
    }
  }

  /** Fills a rectangle below `level` from its top, with a wave of the amplitude along its surface. */
  liquid(r: Rect, level: number, amplitude: number, color: Color): void {
    const { ctx } = this.p;
    const surface = (u: number) => r.y + level + Math.sin(u * 0.09 + this.spin * 6) * amplitude;
    ctx.beginPath();
    ctx.moveTo(r.x, r.y + r.h);
    for (let u = 0; u < r.w + 3; u += 3) ctx.lineTo(r.x + Math.min(u, r.w), surface(Math.min(u, r.w)));
    ctx.lineTo(r.x + r.w, r.y + r.h);
    ctx.closePath();
    ctx.fillStyle = css(color);
    ctx.fill();
  }

  /** The wavy ring of the download around `at`, as far round as `progress`. */
  ring(at: Point, radius: number, progress: number, opacity: number): void {
    const { ctx } = this.p;
    const steps = Math.max(2, Math.trunc(120 * progress));
    const wave = this.f.still ? 0 : 1.9 * clamp01(progress * 8) * clamp01((1 - progress) * 8);
    ctx.beginPath();
    for (let i = 0; i <= steps; i++) {
      const angle = -Math.PI / 2 + (i / steps) * progress * Math.PI * 2;
      const r = radius + Math.sin(angle * 13 - this.spin * 9) * wave;
      const x = at.x + r * Math.cos(angle);
      const y = at.y + r * Math.sin(angle);
      if (i === 0) ctx.moveTo(x, y);
      else ctx.lineTo(x, y);
    }
    this.p.strokePath(alpha(this.p.cs.primary, Math.min(opacity, 1)), 3.5);
  }
}
