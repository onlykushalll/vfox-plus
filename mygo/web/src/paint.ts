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

// What the pictures draw with on a 2D canvas, as the pictures of the desktop draw it with the painter of the toolkit
// (mygo/ui/picture): rounded shapes and shadows, soft solids and faces seen by a camera, text, icons and shapes.

import { hull, type Camera, type Point } from "./camera";
import { css, shade, type Color, type Palette } from "./color";
import type { Cubic } from "./shapes";

/** The corner of the pictures, extra large. */
export const CORNER = 28;

/** A rectangle of a picture. */
export interface Rect {
  x: number;
  y: number;
  w: number;
  h: number;
}

/** An icon of the sprite of the page: its outline, in the box of its view. */
export interface IconShape {
  path: Path2D;
  box: readonly [number, number, number, number];
}

/** What the pictures take from the page. */
export interface Resources {
  /** The outline of the avatar shape of an index. */
  outline(index: number): readonly Cubic[];
  /** The icon of a symbol of the sprite, null for one that it has not. */
  icon(name: string): IconShape | null;
  /** The font family of the page. */
  font: string;
  /** The family of the monospaced text of the page, such as the lines of vfox. */
  mono: string;
}

/**
 * A box of the world: its centre on the ground (x, z), its bottom y, its width, height and depth, with corners rounded by
 * `radius` at a scale of 60. `lean` shears the top along x, as what starts and stops leans; `open` leaves the top out.
 */
export interface Solid {
  x: number;
  y: number;
  z: number;
  w: number;
  h: number;
  d: number;
  color: Color;
  radius: number;
  lean?: number;
  open?: boolean;
}

/** The size of a line of text. */
export interface TextSize {
  w: number;
  h: number;
  ascent: number;
}

export class Painter {
  constructor(
    readonly ctx: CanvasRenderingContext2D,
    readonly cs: Palette,
    readonly res: Resources,
    /** The pixels of the canvas for each pixel of the picture. */
    readonly dpr: number,
  ) {}

  /** Begins the path of a rectangle with corners of `radius`, as far as they fit it. */
  rectPath(r: Rect, radius = 0): void {
    const ctx = this.ctx;
    const k = Math.max(0, Math.min(radius, r.w / 2, r.h / 2));
    ctx.beginPath();
    if (!k) {
      ctx.rect(r.x, r.y, r.w, r.h);
      return;
    }
    ctx.moveTo(r.x + k, r.y);
    ctx.arcTo(r.x + r.w, r.y, r.x + r.w, r.y + r.h, k);
    ctx.arcTo(r.x + r.w, r.y + r.h, r.x, r.y + r.h, k);
    ctx.arcTo(r.x, r.y + r.h, r.x, r.y, k);
    ctx.arcTo(r.x, r.y, r.x + r.w, r.y, k);
    ctx.closePath();
  }

  fill(r: Rect, color: Color, radius = 0): void {
    if (color.a <= 0 || r.w <= 0 || r.h <= 0) return;
    this.rectPath(r, radius);
    this.ctx.fillStyle = css(color);
    this.ctx.fill();
  }

  /** The outline of a rounded rectangle, `width` wide inside of its edge, in dashes where `dash` says. */
  stroke(r: Rect, color: Color, radius: number, width: number, dash: number[] = []): void {
    if (color.a <= 0 || r.w <= width || r.h <= width) return;
    const half = width / 2;
    this.rectPath({ x: r.x + half, y: r.y + half, w: r.w - width, h: r.h - width }, Math.max(0, radius - half));
    this.strokePath(color, width, dash);
  }

  /** Strokes the current path. */
  strokePath(color: Color, width: number, dash: number[] = [], dashOffset = 0): void {
    const ctx = this.ctx;
    ctx.save();
    ctx.strokeStyle = css(color);
    ctx.lineWidth = width;
    ctx.lineJoin = "round";
    ctx.setLineDash(dash);
    ctx.lineDashOffset = dashOffset;
    ctx.stroke();
    ctx.restore();
  }

  line(from: Point, to: Point, width: number, color: Color): void {
    this.ctx.beginPath();
    this.ctx.moveTo(from.x, from.y);
    this.ctx.lineTo(to.x, to.y);
    this.strokePath(color, width);
  }

  /** A straight line from `from` to `to`, `width` wide, with round ends; nothing where the two are one point. */
  bar(from: Point, to: Point, width: number, color: Color): void {
    this.bars([[from, to]], width, color);
  }

  /**
   * Straight lines of one width and colour, with round ends, as one path, which a canvas strokes at once; those of no
   * length are left out. The colour of lines that cross each other has to be opaque, as it shows where they meet once.
   */
  bars(lines: readonly (readonly [Point, Point])[], width: number, color: Color): void {
    const drawn = lines.filter(([from, to]) => from.x !== to.x || from.y !== to.y);
    if (color.a <= 0 || !drawn.length) return;
    const { ctx } = this;
    ctx.beginPath();
    for (const [from, to] of drawn) {
      ctx.moveTo(from.x, from.y);
      ctx.lineTo(to.x, to.y);
    }
    this.strokeRound(color, width);
  }

  /** An arc of the circle of `radius` around `center` from the angle `from` to `to`, `width` wide, with round ends. */
  arc(center: Point, radius: number, from: number, to: number, width: number, color: Color): void {
    if (color.a <= 0 || radius <= 0 || to <= from) return;
    this.ctx.beginPath();
    this.ctx.arc(center.x, center.y, radius, from, to);
    this.strokeRound(color, width);
  }

  private strokeRound(color: Color, width: number): void {
    const ctx = this.ctx;
    ctx.save();
    ctx.strokeStyle = css(color);
    ctx.lineWidth = width;
    ctx.lineCap = "round";
    ctx.lineJoin = "round";
    ctx.stroke();
    ctx.restore();
  }

  /** Draws what `draw` draws around `center` scaled by `k`; nothing at no size at all. */
  scaled(center: Point, k: number, draw: () => void): void {
    if (k <= 0) return;
    if (k === 1) {
      draw();
      return;
    }
    this.ctx.save();
    this.ctx.translate(center.x, center.y);
    this.ctx.scale(k, k);
    this.ctx.translate(-center.x, -center.y);
    draw();
    this.ctx.restore();
  }

  /** The shadow of a rounded rectangle, offset by (dx, dy) and blurred by `blur`. */
  shadow(r: Rect, radius: number, dx: number, dy: number, blur: number, color: Color): void {
    if (color.a <= 0 || r.w <= 0 || r.h <= 0) return;
    const ctx = this.ctx;
    // Of a shape far beside the picture only the shadow falls into it. Offsets and blur are in pixels of the canvas, which
    // a transform of what is drawn, such as the growth of a node, does not scale: they take it into account here.
    const away = 10000;
    const m = ctx.getTransform?.() ?? { a: this.dpr, b: 0, c: 0, d: this.dpr };
    ctx.save();
    ctx.shadowColor = css(color);
    ctx.shadowBlur = blur * Math.hypot(m.a, m.b);
    ctx.shadowOffsetX = m.a * (dx + away) + m.c * dy;
    ctx.shadowOffsetY = m.b * (dx + away) + m.d * dy;
    this.rectPath({ ...r, x: r.x - away }, radius);
    ctx.fillStyle = "#000";
    ctx.fill();
    ctx.restore();
  }

  /** Draws what `draw` draws within a rounded rectangle only. */
  clip(r: Rect, radius: number, draw: () => void): void {
    this.ctx.save();
    this.rectPath(r, radius);
    this.ctx.clip();
    draw();
    this.ctx.restore();
  }

  /** Begins the path of the polygon of `points` with its corners rounded by `radius`. */
  roundedPolygonPath(points: readonly Point[], radius: number): void {
    const ctx = this.ctx;
    const n = points.length;
    ctx.beginPath();
    for (let i = 0; i < n; i++) {
      const a = points[(i + n - 1) % n];
      const b = points[i];
      const c = points[(i + 1) % n];
      const t1 = Math.min(radius / Math.max(Math.hypot(a.x - b.x, a.y - b.y), 0.01), 0.45);
      const t2 = Math.min(radius / Math.max(Math.hypot(c.x - b.x, c.y - b.y), 0.01), 0.45);
      const x = b.x + (a.x - b.x) * t1;
      const y = b.y + (a.y - b.y) * t1;
      if (i === 0) ctx.moveTo(x, y);
      else ctx.lineTo(x, y);
      ctx.quadraticCurveTo(b.x, b.y, b.x + (c.x - b.x) * t2, b.y + (c.y - b.y) * t2);
    }
    ctx.closePath();
  }

  fillPolygon(color: Color, radius: number, ...points: Point[]): void {
    if (color.a <= 0 || points.length < 3) return;
    this.roundedPolygonPath(points, radius);
    this.ctx.fillStyle = css(color);
    this.ctx.fill();
  }

  /** A box of the world, softly: its outline, and then the faces that the viewer sees, each in a shade of its colour. */
  solid(camera: Camera, s: Solid): void {
    const xs = [s.x - s.w / 2, s.x + s.w / 2];
    const ys = [s.y, s.y + s.h];
    const zs = [s.z - s.d / 2, s.z + s.d / 2];
    const q = (i: number, j: number, k: number) => camera.at(xs[i] + (j === 1 ? (s.lean ?? 0) : 0), ys[j], zs[k]);
    const corners = [0, 1].flatMap((i) => [0, 1].flatMap((j) => [0, 1].map((k) => q(i, j, k))));
    const radius = (s.radius * camera.scale) / 60;
    this.fillPolygon(shade(s.color, 0.2), radius, ...hull(corners));
    const faces: [number, number, number, Point[], number][] = [
      [0, 0, -1, [q(0, 1, 0), q(1, 1, 0), q(1, 0, 0), q(0, 0, 0)], 0],
      [0, 0, 1, [q(1, 1, 1), q(0, 1, 1), q(0, 0, 1), q(1, 0, 1)], 0],
      [-1, 0, 0, [q(0, 1, 1), q(0, 1, 0), q(0, 0, 0), q(0, 0, 1)], 0.14],
      [1, 0, 0, [q(1, 1, 0), q(1, 1, 1), q(1, 0, 1), q(1, 0, 0)], 0.14],
      [0, 1, 0, [q(0, 1, 1), q(1, 1, 1), q(1, 1, 0), q(0, 1, 0)], -0.22],
    ];
    for (const [nx, ny, nz, points, k] of faces) {
      if ((ny === 1 && s.open) || !camera.sees(nx, ny, nz)) continue;
      this.fillPolygon(shade(s.color, k), radius * 0.7, ...points);
    }
  }

  /**
   * Draws in the coordinates of a face: its top left corner at `origin`, with `u` the vector of the world of its width and
   * `v` of its height, a unit of the world being 100 units.
   */
  onFace(camera: Camera, origin: [number, number, number], u: [number, number, number], v: [number, number, number], draw: () => void): void {
    const o = camera.at(...origin);
    const right = camera.at(origin[0] + u[0], origin[1] + u[1], origin[2] + u[2]);
    const down = camera.at(origin[0] + v[0], origin[1] + v[1], origin[2] + v[2]);
    const ux = (right.x - o.x) / 100;
    const uy = (right.y - o.y) / 100;
    const vx = (down.x - o.x) / 100;
    const vy = (down.y - o.y) / 100;
    // A face seen on edge shows nothing.
    const width = Math.hypot(ux, uy);
    if (width < 1e-6 || Math.abs((ux * vy - uy * vx) / width) < 1e-6) return;
    this.ctx.save();
    this.ctx.transform(ux, uy, vx, vy, o.x, o.y);
    draw();
    this.ctx.restore();
  }

  measure(text: string, size: number, weight: number, family: string = this.res.font): TextSize {
    this.ctx.font = `${weight} ${size}px ${family}`;
    const metrics = this.ctx.measureText(text);
    const ascent = metrics.fontBoundingBoxAscent ?? size * 0.95;
    const descent = metrics.fontBoundingBoxDescent ?? size * 0.35;
    return { w: metrics.width, h: ascent + descent, ascent };
  }

  /** A line of text with its top left corner at (x, y). */
  text(text: string, x: number, y: number, size: number, weight: number, color: Color, family?: string): void {
    const { ascent } = this.measure(text, size, weight, family);
    this.ctx.fillStyle = css(color);
    this.ctx.textBaseline = "alphabetic";
    this.ctx.textAlign = "left";
    this.ctx.fillText(text, x, y + ascent);
  }

  /** A line of text centred at (x, y). */
  label(text: string, x: number, y: number, size: number, weight: number, color: Color): void {
    const { w, h } = this.measure(text, size, weight);
    this.text(text, x - w / 2, y - h / 2, size, weight, color);
  }

  /**
   * A pill with a text centred at (x, y), held between `left` and `right`; none where x is not between them, as what it
   * names does not show.
   */
  chip(text: string, x: number, y: number, size: number, background: Color, foreground: Color, left: number, right: number): void {
    if (x < left || x > right) return;
    const { w, h } = this.measure(text, size, 600);
    const width = w + size * 1.6;
    const height = Math.max(h, size * 2.1);
    const at = Math.min(Math.max(x - width / 2, left + 4), right - width - 4);
    this.fill({ x: at, y: y - height / 2, w: width, h: height }, background, height / 2);
    this.text(text, at + (width - w) / 2, y - h / 2, size, 600, foreground);
  }

  /** An icon of the sprite of the page, centred at (x, y). */
  icon(name: string, x: number, y: number, size: number, color: Color): void {
    const icon = size > 0 && color.a > 0 ? this.res.icon(name) : null;
    if (!icon) return;
    const [minX, minY, width, height] = icon.box;
    const scale = size / Math.max(width, height);
    const ctx = this.ctx;
    ctx.save();
    ctx.translate(x - (width * scale) / 2, y - (height * scale) / 2);
    ctx.scale(scale, scale);
    ctx.translate(-minX, -minY);
    ctx.fillStyle = css(color);
    ctx.fill(icon.path);
    ctx.restore();
  }

  /** A shape of the unit square, centred at (x, y) with sides of `size`, turned by `rotation` radians. */
  shape(cubics: readonly Cubic[], x: number, y: number, size: number, rotation: number, color: Color): void {
    if (color.a <= 0 || size <= 0 || !cubics.length) return;
    const ctx = this.ctx;
    const sin = Math.sin(rotation);
    const cos = Math.cos(rotation);
    const at = (u: number, v: number): [number, number] => {
      const dx = (u - 0.5) * size;
      const dy = (v - 0.5) * size;
      return [x + dx * cos - dy * sin, y + dx * sin + dy * cos];
    };
    ctx.beginPath();
    ctx.moveTo(...at(cubics[0][0], cubics[0][1]));
    for (const c of cubics) ctx.bezierCurveTo(...at(c[2], c[3]), ...at(c[4], c[5]), ...at(c[6], c[7]));
    ctx.closePath();
    ctx.fillStyle = css(color);
    ctx.fill();
  }
}
