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

// The view of the worlds of the pictures (mygo/ui/picture/camera.go): a camera without perspective that turns around the
// vertical and looks from above.

/** A point of a picture, in pixels. */
export interface Point {
  x: number;
  y: number;
}

/** The width and height of a picture, in pixels. */
export interface Size {
  w: number;
  h: number;
}

/** The width in pixels below which a picture is drawn for a narrow one. */
export const NARROW = 560;

/**
 * Looks at a world whose y points up and whose z points away, turned by `yaw` around the vertical and seen from above by
 * `pitch`: a unit of the world is `scale` pixels, and its origin is at (cx, cy) of the picture.
 */
export class Camera {
  cx = 0;
  cy = 0;
  private readonly sinY: number;
  private readonly cosY: number;
  /** The sine of the pitch, by which the depth of the ground shows. */
  readonly sinP: number;
  private readonly cosP: number;

  constructor(
    yaw: number,
    pitch: number,
    readonly scale: number,
  ) {
    this.sinY = Math.sin(yaw);
    this.cosY = Math.cos(yaw);
    this.sinP = Math.sin(pitch);
    this.cosP = Math.cos(pitch);
  }

  /** The point of the view of (x, y, z), in units of the world, and its depth: the farther, the greater. */
  raw(x: number, y: number, z: number): [number, number, number] {
    const x1 = x * this.cosY + z * this.sinY;
    const z1 = -x * this.sinY + z * this.cosY;
    return [x1, -(y * this.cosP + z1 * this.sinP), z1 * this.cosP - y * this.sinP];
  }

  /** The point of the picture of (x, y, z) of the world. */
  at(x: number, y: number, z: number): Point {
    const [u, v] = this.raw(x, y, z);
    return { x: this.cx + u * this.scale, y: this.cy + v * this.scale };
  }

  depth(x: number, y: number, z: number): number {
    return this.raw(x, y, z)[2];
  }

  /** Whether a face with the normal (nx, ny, nz) is turned to the viewer. */
  sees(nx: number, ny: number, nz: number): boolean {
    const z1 = -nx * this.sinY + nz * this.cosY;
    return z1 * this.cosP - ny * this.sinP < -1e-4;
  }
}

/** The bounds of points of a view. */
export class Bounds {
  minU = Infinity;
  maxU = -Infinity;
  minV = Infinity;
  maxV = -Infinity;

  include(u: number, v: number): void {
    this.minU = Math.min(this.minU, u);
    this.maxU = Math.max(this.maxU, u);
    this.minV = Math.min(this.minV, v);
    this.maxV = Math.max(this.maxV, v);
  }

  /** The bounds `t` of the way from these to `other`. */
  toward(other: Bounds, t: number): Bounds {
    const result = new Bounds();
    result.minU = this.minU + (other.minU - this.minU) * t;
    result.maxU = this.maxU + (other.maxU - this.maxU) * t;
    result.minV = this.minV + (other.minV - this.minV) * t;
    result.maxV = this.maxV + (other.maxV - this.maxV) * t;
    return result;
  }

  copy(): Bounds {
    return this.toward(this, 0);
  }
}

/** The convex hull of points, which is the outline of a solid. */
export function hull(points: readonly Point[]): Point[] {
  const sorted = [...points].sort((a, b) => a.x - b.x || a.y - b.y);
  const cross = (o: Point, a: Point, b: Point) => (a.x - o.x) * (b.y - o.y) - (a.y - o.y) * (b.x - o.x);
  const half = (list: Point[]) => {
    const h: Point[] = [];
    for (const q of list) {
      while (h.length > 1 && cross(h[h.length - 2], h[h.length - 1], q) <= 0) h.pop();
      h.push(q);
    }
    return h.slice(0, -1);
  };
  const lower = half(sorted);
  return [...lower, ...half([...sorted].reverse())];
}
