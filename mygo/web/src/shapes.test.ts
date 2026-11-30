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

import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { avatarClass } from "./dom";
import * as morphs from "./morphs";
import { AVATAR_SHAPES, morphed, parseOutline, shapeOf } from "./shapes";

const page = readFileSync(new URL("../index.html", import.meta.url), "utf8");

describe("the shapes of the pictures", () => {
  it("are read from the clip paths of the avatars of the page", () => {
    for (let i = 0; i < AVATAR_SHAPES; i++) {
      const path = new RegExp(`<clipPath id="av-shape-${i}"[^>]*><path d="([^"]+)"`).exec(page)?.[1] ?? "";
      const cubics = parseOutline(path);
      expect(cubics.length, `shape ${i}`).toBeGreaterThan(3);
      // The outline closes, and lies in the unit square.
      expect(cubics[cubics.length - 1].slice(6)).toEqual(cubics[0].slice(0, 2));
      for (const cubic of cubics) for (const v of cubic) expect(v >= -0.001 && v <= 1.001, `shape ${i}: ${v}`).toBe(true);
    }
  });

  it("of an avatar are those that its class clips it to", () => {
    for (const name of ["java", "nodejs", "golang", "python", "ruby"]) {
      expect(avatarClass(name).split(" ")[2]).toBe("av-" + shapeOf(name));
    }
  });

  it("morph from a circle to the sign of a station", () => {
    for (const morph of [morphs.running, morphs.over, morphs.failed]) {
      expect(morph.start.length).toBe(morph.end.length);
      expect(morphed(morph, 0)).toEqual(morph.start);
      expect(morphed(morph, 1)).toEqual(morph.end);
      for (const cubic of morphed(morph, 0.5)) expect(cubic.length).toBe(8);
      // A circle: every point at the same distance from the middle.
      for (const [x, y] of morph.start) expect(Math.hypot(x - 0.5, y - 0.5)).toBeCloseTo(0.5, 2);
    }
  });

  it("morph each into the next in the middle of the orbit, and the last into the first", () => {
    expect(morphs.orbit).toHaveLength(4);
    morphs.orbit.forEach((morph, i) => {
      expect(morph.start.length).toBe(morph.end.length);
      // Where a morph ends, the next begins, with another cut of the same outline into curves, in the box of the other.
      const next = morphs.orbit[(i + 1) % morphs.orbit.length];
      const extent = (cubics: readonly (readonly number[])[]) => [0, 1].map((axis) => Math.max(...cubics.map((c) => c[axis])) - Math.min(...cubics.map((c) => c[axis])));
      expect(extent(morph.end)[0]).toBeCloseTo(extent(next.start)[0], 1);
      expect(extent(morph.end)[1]).toBeCloseTo(extent(next.start)[1], 1);
      // Each shape fits the circle of the square, as on the desktop, whose corners may stand a little beyond it.
      for (const cubic of [...morph.start, ...morph.end]) for (const v of cubic) expect(v >= -0.02 && v <= 1.02, `shape ${i}: ${v}`).toBe(true);
    });
  });
});
