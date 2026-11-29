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

// The shapes that the pictures draw, as lists of curves of the unit square: those of the avatars, which the page has as the
// clip paths of its avatars (index.html), and the signs of the stations, which morph (morphs.ts).

import { stableHash } from "./dom";
import type { MorphData } from "./morphs";

/** A curve: [x0, y0, x1, y1, x2, y2, x3, y3]. */
export type Cubic = readonly number[];

/** The shapes of the library of Material 3 that the pictures draw besides the avatars', by their index among those. */
export const SHAPE = { cookie9: 0, clover4: 1, sunny: 2, softBurst: 3 } as const;

/** How many shapes the avatars have. */
export const AVATAR_SHAPES = 12;

/** The index of the shape of the avatar of a name, as the class of the avatar of the page names it. */
export function shapeOf(name: string): number {
  return stableHash(name) % AVATAR_SHAPES;
}

/** The curves of an outline written as the absolute M, C and Z commands of a path, as the clip paths of the page are. */
export function parseOutline(path: string): Cubic[] {
  const cubics: Cubic[] = [];
  let x = 0;
  let y = 0;
  for (const [, command, rest] of path.matchAll(/([MCZ])([^MCZ]*)/g)) {
    const numbers = rest.trim().split(/[\s,]+/).filter(Boolean).map(Number);
    if (command === "M") {
      [x, y] = numbers;
    } else if (command === "C") {
      for (let i = 0; i + 6 <= numbers.length; i += 6) {
        const [x1, y1, x2, y2, x3, y3] = numbers.slice(i, i + 6);
        cubics.push([x, y, x1, y1, x2, y2, x3, y3]);
        x = x3;
        y = y3;
      }
    }
  }
  return cubics;
}

/** The outline of a morph at `progress`, from 0 (its start) to 1 (its end), as shapes.Morph.AsCubics draws it. */
export function morphed(morph: MorphData, progress: number): Cubic[] {
  return morph.start.map((start, i) => start.map((from, j) => (1 - progress) * from + progress * morph.end[i][j]));
}
