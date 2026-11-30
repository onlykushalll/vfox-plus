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

import { describe, expect, it } from "vitest";
import { exampleMap } from "./atlas-example";
import { atlasCamera, PITCH, streams } from "./atlas-model";
import { recordingPainter } from "./canvas-recorder";
import { Camera } from "./camera";
import { coursePoint, RIVER_STEPS, see, shore, type Channel } from "./river";
import { banks, cracks, current, pool, ribbon, riverHues, toward, wavefront } from "./river-draw";
import { mix } from "./color";

const camera = atlasCamera({ w: 1000, h: 380 }, 0, PITCH);
const map = exampleMap();
const rivers = streams({ map, camera, lit: "", lineage: new Set(), looks: new Map(), reveal: 1 });
const channel = (from: string, to: string) => rivers.find((s) => s.link.from === from && s.link.to === to)!.channel;

/** A river that runs straight to the right at the middle of a picture, as wide as `half` at each side. */
function straight(): Channel {
  return { course: [{ x: -2, z: 0 }, { x: -1, z: 0 }, { x: 1, z: 0 }, { x: 2, z: 0 }], from: 0.4, to: 0.4, seed: 0 };
}

describe("the course of a river", () => {
  it("is a curve from its source to its mouth", () => {
    const river = straight();
    expect(coursePoint(river, 0)).toEqual({ x: -2, z: 0 });
    expect(coursePoint(river, 1)).toEqual({ x: 2, z: 0 });
    expect(coursePoint(river, 0.5).x).toBeCloseTo(0);
  });

  // What mygo/ui/picture/river.go sees of two rivers of the same map in a picture of 1000 by 380.
  it("shows as the desktop shows it", () => {
    const water = see(channel("global", "version:java@21.0.9+10-tem"), camera);
    expect(water.length).toBeCloseTo(123.7, 0);
    const [first, middle, last] = [0, RIVER_STEPS / 2, RIVER_STEPS].map((i) => water.steps[i]);
    expect([first.at.x, first.at.y]).toEqual([expect.closeTo(393.34, 1), expect.closeTo(244.57, 1)]);
    expect([middle.normal.x, middle.normal.y]).toEqual([expect.closeTo(0.346, 2), expect.closeTo(0.938, 2)]);
    expect([first.half, middle.half, last.half]).toEqual([expect.closeTo(7.686, 1), expect.closeTo(4.665, 1), expect.closeTo(5.217, 1)]);
    const spring = see(channel("version:java@25.0.1", "plugin:java"), camera);
    expect(spring.length).toBeCloseTo(70.86, 0);
    expect(spring.steps[0].half).toBeCloseTo(17.232, 1);
  });

  it("is between its steps where it is sampled, and ends at its ends", () => {
    const water = see(straight(), camera);
    expect(water.span(0)).toEqual(water.steps[0]);
    expect(water.span(1)).toEqual(water.steps[RIVER_STEPS]);
    expect(water.span(-1)).toEqual(water.steps[0]);
    expect(water.span(2)).toEqual(water.steps[RIVER_STEPS]);
    const between = water.span(0.5 / RIVER_STEPS);
    expect(between.at.x).toBeCloseTo((water.steps[0].at.x + water.steps[1].at.x) / 2);
    expect(between.half).toBeCloseTo((water.steps[0].half + water.steps[1].half) / 2);
  });

  it("is as long as its middle on the screen, and as wide as its banks stand apart", () => {
    const water = see(straight(), new Camera(0, PITCH, 100));
    expect(water.length).toBeCloseTo(400, 0);
    // Straight across the view, a half width on the ground shows narrower by the pitch, as the ground is seen from above.
    for (const place of water.steps) {
      expect(Math.abs(place.normal.y)).toBeCloseTo(1);
      expect(place.half).toBeGreaterThan(0.2 * 100 * Math.sin(PITCH) * 0.8);
      expect(place.half).toBeLessThan(0.2 * 100 * Math.sin(PITCH) * 1.2);
    }
  });
});

describe("the land", () => {
  it("is a rounded rectangle on the ground", () => {
    const flat = new Camera(0, PITCH, 100);
    const outline = shore(flat, 0, 3.8, 2.75, 1, 1.2);
    expect(outline).toHaveLength(52);
    const xs = outline.map((p) => p.x);
    const ys = outline.map((p) => p.y);
    expect(Math.max(...xs)).toBeCloseTo(380);
    expect(Math.min(...xs)).toBeCloseTo(-380);
    expect(Math.max(...ys)).toBeCloseTo(flat.at(0, 0, -2.75).y);
    expect(Math.min(...ys)).toBeCloseTo(flat.at(0, 0, 2.75).y);
    // The corners are rounded: no point is in the corner of the rectangle.
    expect(outline.some((p) => Math.abs(p.x) > 375 && Math.abs(p.y - flat.at(0, 0, 2.75).y) < 5)).toBe(false);
  });
});

describe("the water", () => {
  const water = see(straight(), camera);
  const paint = () => recordingPainter().painter.cs.primary;
  const draw = (front: number) => {
    const recording = recordingPainter();
    ribbon(recording.painter, water, front, 1, paint);
    return recording;
  };

  it("flows from the source as far as it has come, and shows nothing before it leaves", () => {
    expect(draw(0).calls()).toBe(0);
    expect(draw(-1).calls()).toBe(0);
    // The ribbon and a round end at each side.
    expect(draw(1).log.filter((call) => call.startsWith("arc("))).toHaveLength(2);
    expect(draw(0.01).calls()).toBeGreaterThan(0);
    expect(draw(0.5).log.filter((call) => call.startsWith("quadraticCurveTo(")).length).toBeLessThan(draw(1).log.filter((call) => call.startsWith("quadraticCurveTo(")).length);
    // A front beyond the mouth is at the mouth.
    expect(draw(2).log).toEqual(draw(1).log);
  });

  it("draws the banks in dashes that move, and only between their ends", () => {
    const dashes = (from: number, to: number, start: number) => {
      const recording = recordingPainter();
      banks(recording.painter, water, from, to, start, 5, 4, 1, recording.painter.cs.error);
      return recording.log.filter((call) => call.startsWith("lineTo(")).length;
    };
    expect(dashes(0, 1, 0)).toBeGreaterThan(40);
    expect(dashes(0.5, 1, 0)).toBeLessThan(dashes(0, 1, 0));
    expect(dashes(0.5, 0.5, 0)).toBe(0);
    expect(dashes(0, 1, 3)).toBeGreaterThan(40);
  });

  it("has a current that stays behind its front, cracks in a dry bed and a wave at the front of an installation", () => {
    const recording = recordingPainter();
    const { painter } = recording;
    current(painter, water, 1.5, 0, 3, painter.cs.surface, painter.cs.primary);
    expect(recording.calls()).toBe(0);
    current(painter, water, 1.5, 1, 3, painter.cs.surface, painter.cs.primary);
    expect(recording.calls()).toBeGreaterThan(20);
    cracks(painter, water, painter.cs.error);
    wavefront(painter, water, 0.5, 1, painter.cs.tertiary);
    pool(painter, camera, 0, 0, 0.5, 0.3, painter.cs.primary);
    pool(painter, camera, 0, 0, 0, 0.3, painter.cs.primary);
    expect(recording.missing).toEqual([]);
  });

  it("takes the colours of its plugin, which fade toward the ground", () => {
    const { cs } = recordingPainter().painter;
    const land = mix(cs.surfaceContainerLow, cs.primaryContainer, 0.24);
    const hues = riverHues(cs, land, "java");
    expect(hues).toEqual(riverHues(cs, land, "java"));
    expect(hues.rim).not.toEqual(hues.water);
    expect(toward(hues, land, 0)).toEqual(hues);
    expect(toward(hues, land, 1)).toEqual({ rim: land, water: land, light: land, deep: land });
    // The three colour pairs of the avatars give three hues: java is of the primary, nodejs of another.
    expect(riverHues(cs, land, "maven").rim).toEqual(mix(land, cs.secondary, 0.62));
  });
});
