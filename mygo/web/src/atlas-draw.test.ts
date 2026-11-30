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
import { drawAtlas, type AtlasTexts } from "./atlas-draw";
import { exampleMap } from "./atlas-example";
import { atlasFrame, newAtlasState, PITCH, type AtlasState } from "./atlas-model";
import { recordingPainter } from "./canvas-recorder";
import type { Size } from "./camera";
import type { SceneMap } from "./scene";
import { Motions } from "./spring";

const texts: AtlasTexts = { bands: ["Projects", "Versions", "Plugins"], global: "Global" };
const wide = { w: 1000, h: 380 };
const sizes = [wide, { w: 760, h: 380 }, { w: 358, h: 320 }];

/** Draws the map `now` milliseconds after it appeared. */
function draw(options: { map?: SceneMap; state?: Partial<AtlasState>; now?: number; still?: boolean; size?: Size; theme?: "light" | "dark"; text?: number } = {}) {
  const { map = exampleMap(), now = 20000, still = false, size = wide, theme = "light", text = 1 } = options;
  const state = { ...newAtlasState(), born: 0, selected: "global", ...options.state };
  const frame = atlasFrame(map, state, new Motions(() => still), now, { size, yaw: state.yaw, pitch: state.pitch, text, still });
  const recording = recordingPainter(theme);
  drawAtlas(recording.painter, frame, size, texts);
  return recording;
}

describe("the drawing of the map", () => {
  it("draws the land, the rivers and the nodes as they appear, turn and flow, without a number that is none", () => {
    for (const [i, size] of sizes.entries()) {
      for (const hovered of ["", "plugin:java", "global", "version:java@25.0.1", "version:ruby@3.4.7", "project:/home/me/ledger-service"]) {
        for (const now of [0, 200, 600, 1000, 1400, 5000, 20000]) {
          const recording = draw({ size, theme: i === 1 ? "dark" : "light", now, still: i === 2 && now > 1000, text: 1.3, state: { hovered, over: !!hovered, yaw: 0.4, pitch: 0.6, focusVisible: i === 1 } });
          expect(recording.calls(), `${size.w} ${hovered} ${now}`).toBeGreaterThan(100);
          expect(recording.missing).toEqual([]);
        }
      }
    }
  });

  it("names the nodes, and the bands where there is room beside the land", () => {
    const recording = draw({ size: wide, state: { pitch: PITCH } });
    for (const name of ["Global", "storefront", "ledger-service", "golang", "java", "nodejs", "python", "ruby", "1.25.4", "3.4.7", "25.0.1"]) expect(recording.texts).toContain(name);
    for (const band of texts.bands) expect(recording.texts).toContain(band);
    expect(draw({ size: sizes[2] }).texts).not.toContain("Projects");
    // What is pointed at has its whole name, and it is drawn last, over everything.
    const small = draw({ size: { w: 358, h: 320 }, text: 1.3, state: { hovered: "project:/home/me/ledger-service", over: true } });
    expect(small.texts[small.texts.length - 1]).toBe("ledger-service");
  });

  it("draws nothing of the nodes before the water flows in", () => {
    const appearing = draw({ now: 0 });
    expect(appearing.texts).toEqual(texts.bands);
    // The springs come first, then the versions, and last those who use them.
    const springs = draw({ now: 100 }).texts;
    expect(springs).toContain("java");
    expect(springs).not.toContain("Global");
    expect(draw({ now: 500 }).texts).toContain("21.0.9+10-tem");
    expect(draw({ now: 1400 }).texts).toContain("Global");
  });

  it("is the same at every moment with less motion", () => {
    const state = { hovered: "", yaw: 0, pitch: PITCH };
    expect(draw({ still: true, now: 100, state }).log).toEqual(draw({ still: true, now: 90000, state }).log);
    expect(draw({ now: 20000, state: { ...state, flow: 3 } }).log).not.toEqual(draw({ now: 20000, state: { ...state, flow: 4 } }).log);
  });

  it("moves its water while it flows", () => {
    expect(draw({ state: { flow: 1 } }).log).not.toEqual(draw({ state: { flow: 1.5 } }).log);
  });

  // The water is drawn with filled shapes and strokes: a map has no clipped or dashed path of a mask.
  it("keeps the water of a version that installs as far as it has come, and draws the front of it", () => {
    const state = { flow: 2 };
    const waiting = (progress: number) => {
      const map = exampleMap();
      return { ...map, nodes: map.nodes.map((node) => (node.state === "installing" ? { ...node, progress } : node)) };
    };
    const calls = (progress: number) => draw({ map: waiting(progress), state }).log.join("\n");
    expect(calls(0.5)).not.toEqual(calls(0.9));
    expect(draw({ map: waiting(0), state }).calls()).toBeLessThan(draw({ map: waiting(0.5), state }).calls());
  });

  it("draws an empty map, and one with a node that no link names", () => {
    expect(draw({ map: { nodes: [], links: [] } }).missing).toEqual([]);
    const lonely: SceneMap = { nodes: [exampleMap().nodes[0]], links: [{ from: "global", to: "version:gone@1", state: "ready" }] };
    expect(draw({ map: lonely }).texts).toContain("Global");
  });
});
