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
import { drawAtlas } from "./atlas-draw";
import { exampleMap } from "./atlas-example";
import {
  atlasCamera,
  atlasFrame,
  installingMoves,
  labelRunes,
  lineageOf,
  move,
  newAtlasState,
  nodeAt,
  PITCH,
  PITCH_HIGH,
  PITCH_LOW,
  place,
  selection,
  shorten,
  YAW,
  YAW_RANGE,
  type Direction,
} from "./atlas-model";
import { recordingPainter } from "./canvas-recorder";
import type { SceneMap } from "./scene";
import { Motions } from "./spring";

const map = exampleMap();
const sizes = [
  { w: 1000, h: 380 },
  { w: 760, h: 380 },
  { w: 358, h: 300 },
];
const view = (size: { w: number; h: number }, yaw = 0, pitch = PITCH) => ({ camera: atlasCamera(size, yaw, pitch), text: 1, global: "Global" });

describe("the view of the map", () => {
  it("fits every node into the picture, however it is turned", () => {
    for (const size of sizes) {
      for (const yaw of [-YAW_RANGE, 0, YAW_RANGE]) {
        for (const pitch of [PITCH_LOW, PITCH, PITCH_HIGH]) {
          const camera = atlasCamera(size, yaw, pitch);
          for (const node of map.nodes) {
            const at = place(camera, node);
            expect(at.x >= 0 && at.x <= size.w && at.y >= 0 && at.y <= size.h, `${size.w} ${yaw} ${pitch} ${node.id} ${at.x},${at.y}`).toBe(true);
          }
        }
      }
    }
  });

  it("never grows the map as it is turned", () => {
    for (const size of sizes) {
      const rest = atlasCamera(size, 0, PITCH).scale;
      for (const yaw of [-1, -0.5, 0.5, 1]) expect(atlasCamera(size, yaw, PITCH_LOW).scale).toBeLessThanOrEqual(rest);
      expect(atlasCamera(size, -YAW, PITCH).scale).toBeLessThanOrEqual(rest);
    }
  });
});

describe("the names of the nodes", () => {
  it("are cut where their neighbours stand close, with an ellipsis after a whole part", () => {
    expect(shorten("21.0.9+10-tem", 20)).toBe("21.0.9+10-tem");
    expect(shorten("21.0.9+10-tem", 8)).toBe("21.0.9…");
    expect(shorten("21.0.9+10-tem", 5)).toBe("21.0…");
    expect(shorten("工作台账服务端", 4)).toBe("工作台…");
    expect(shorten("ab", 1)).toBe("a…");
    const wide = labelRunes(map, atlasCamera(sizes[0], 0, PITCH), 1, "Global");
    const narrow = labelRunes(map, atlasCamera(sizes[2], 0, PITCH), 1.3, "Global");
    for (const node of map.nodes) {
      expect(wide.get(node.id)).toBeGreaterThanOrEqual(5);
      expect(wide.get(node.id)).toBeLessThanOrEqual(16);
      expect(narrow.get(node.id)!).toBeLessThanOrEqual(wide.get(node.id)!);
    }
  });
});

describe("the room of the names", () => {
  // Two versions side by side, whose pills share the room between their nodes.
  const pair = (left: string, right: string): SceneMap => ({
    nodes: [left, right].map((label, i) => ({ id: label, layer: 1, kind: "version", label, state: "ready", x: i ? 0.2 : -0.2, z: 0 })),
    links: [],
  });
  const runes = (map: SceneMap) => labelRunes(map, atlasCamera(sizes[1], 0, PITCH), 1, "Global");

  it("is shared between two names side by side, and a short one leaves more of it to the other", () => {
    const long = "21.0.9+10-temurin";
    const both = runes(pair(long, long.replace("21", "25")));
    const beside = runes(pair(long, "17"));
    expect(beside.get(long)!).toBeGreaterThan(both.get(long)!);
    expect(both.get(long)).toBe(both.get(long.replace("21", "25")));
  });
});

describe("the node under a point", () => {
  it("is every node somewhere, wide and narrow", () => {
    for (const size of sizes) {
      const found = new Set<string>();
      for (let y = 6; y < size.h; y += 6) {
        for (let x = 6; x < size.w; x += 6) found.add(nodeAt(map, view(size), x, y));
      }
      for (const node of map.nodes) expect(found.has(node.id), `${size.w}: ${node.id}`).toBe(true);
    }
  });

  it("is the node at its place, and its name under it", () => {
    const v = view(sizes[0]);
    for (const node of map.nodes) {
      const at = place(v.camera, node);
      expect(nodeAt(map, v, at.x, at.y), node.id).toBe(node.id);
    }
    const global = place(v.camera, map.nodes[1]);
    expect(nodeAt(map, v, global.x, global.y + 27)).toBe("global");
  });

  it("is none beside the map", () => {
    expect(nodeAt(map, view(sizes[0]), 996, 4)).toBe("");
    expect(nodeAt(map, view(sizes[0]), -50, -50)).toBe("");
    expect(nodeAt({ nodes: [], links: [] }, view(sizes[0]), 500, 190)).toBe("");
  });
});

describe("the lineage of a node", () => {
  it("is what it uses and what uses it", () => {
    expect([...lineageOf(map, "project:/home/me/storefront")].sort()).toEqual(
      ["plugin:nodejs", "plugin:python", "project:/home/me/storefront", "version:nodejs@22.21.1", "version:python@3.13.9"].sort(),
    );
    expect([...lineageOf(map, "plugin:java")].sort()).toEqual(
      ["global", "plugin:java", "project:/home/me/ledger-service", "version:java@21.0.9+10-tem", "version:java@25.0.1"].sort(),
    );
    expect([...lineageOf(map, "version:golang@1.25.4")].sort()).toEqual(
      ["global", "plugin:golang", "project:/home/me/ledger-service", "version:golang@1.25.4"].sort(),
    );
    expect(lineageOf(map, "").size).toBe(0);
  });
});

describe("the keyboard", () => {
  const walk = (from: string, ...directions: Direction[]) => directions.reduce((at, direction) => move(map, at, direction), from);

  it("starts on the first node, and stays where the map has it", () => {
    expect(selection(map, "")).toBe("project:/home/me/ledger-service");
    expect(selection(map, "global")).toBe("global");
    expect(selection(map, "version:gone@1")).toBe("project:/home/me/ledger-service");
    expect(selection({ nodes: [], links: [] }, "global")).toBe("");
  });

  it("goes along a plane, and not past its end", () => {
    expect(walk("project:/home/me/ledger-service", "right")).toBe("global");
    expect(walk("global", "right")).toBe("project:/home/me/storefront");
    expect(walk("project:/home/me/storefront", "right")).toBe("project:/home/me/storefront");
    expect(walk("project:/home/me/ledger-service", "left")).toBe("project:/home/me/ledger-service");
    // Along a plane of two rows, to the nearest node on that side.
    expect(walk("version:java@21.0.9+10-tem", "right")).toBe("version:ruby@3.4.7");
  });

  it("walks every node of a plane with rows, from one side to the other", () => {
    // Two rows, whose nodes stand in a zigzag, and two nodes at the same place from the left.
    const xs = [-0.95, -0.68, -0.4, -0.13, 0.14, 0.14, 0.68, 0.95];
    const rows: SceneMap = {
      nodes: xs.map((x, i) => ({ id: "plugin:" + i, layer: 2, kind: "plugin", label: "p" + i, sdk: "p" + i, state: "ready", x, z: i % 2 ? 0.6 : -0.6 })),
      links: [],
    };
    const walked = ["plugin:0"];
    for (let i = 1; i < xs.length; i++) walked.push(move(rows, walked[i - 1], "right"));
    expect(walked).toEqual(rows.nodes.map((node) => node.id));
    expect(move(rows, "plugin:7", "left")).toBe("plugin:6");
    expect(move(rows, "plugin:0", "left")).toBe("plugin:0");
  });

  it("goes down to the nearest node of the next plane, and up again", () => {
    expect(walk("global", "down")).toBe("version:ruby@3.4.7");
    expect(walk("global", "down", "down")).toBe("plugin:nodejs");
    expect(walk("global", "down", "down", "down")).toBe("plugin:nodejs");
    expect(walk("plugin:golang", "up")).toBe("version:golang@1.25.4");
    expect(walk("plugin:golang", "up", "up", "up")).toBe("project:/home/me/ledger-service");
    // Two steps down from the node that the keyboard starts on is a plugin.
    expect(walk(selection(map, ""), "down", "down")).toMatch(/^plugin:/);
  });

  it("goes past a plane that has no node", () => {
    const bare = { nodes: map.nodes.filter((node) => node.layer !== 1), links: [] };
    expect(move(bare, "global", "down")).toBe("plugin:nodejs");
    expect(move(bare, "gone", "down")).toBe("gone");
  });
});

describe("the frame of the map", () => {
  const at = (state = newAtlasState(), motions = new Motions(), now = 0, still = false) =>
    atlasFrame(map, state, motions, now, { size: sizes[0], yaw: state.yaw, pitch: state.pitch, text: 1, still });

  it("lights what the pointer is on, or else what the keyboard focus shows", () => {
    expect(at().lit).toBe("");
    expect(at({ ...newAtlasState(), selected: "global" }).lit).toBe("");
    const focused = at({ ...newAtlasState(), selected: "global", focusVisible: true });
    expect([focused.lit, focused.ring]).toEqual(["global", "global"]);
    const hovered = at({ ...newAtlasState(), selected: "global", focusVisible: true, hovered: "plugin:java" });
    expect([hovered.lit, hovered.ring]).toEqual(["plugin:java", "global"]);
    expect(hovered.lineage.has("version:java@25.0.1")).toBe(true);
  });

  it("grows what is lit and fades what is not linked to it, on the springs", () => {
    const motions = new Motions();
    at(newAtlasState(), motions, 0);
    motions.begin();
    const state = { ...newAtlasState(), hovered: "plugin:java" };
    const starting = at(state, motions, 16);
    expect(starting.looks.get("plugin:java")).toEqual({ grow: 0, fade: 0 });
    expect(motions.moving()).toBe(true);
    const arrived = at(state, motions, 2000);
    expect(arrived.looks.get("plugin:java")).toEqual({ grow: 1, fade: 0 });
    expect(arrived.looks.get("plugin:ruby")).toEqual({ grow: 0, fade: 1 });
    expect(arrived.looks.get("version:java@25.0.1")).toEqual({ grow: 0, fade: 0 });
  });

  it("moves with the time only while a version installs", () => {
    expect(installingMoves({ map, still: false })).toBe(true);
    expect(installingMoves({ map, still: true })).toBe(false);
    expect(installingMoves({ map: { ...map, nodes: map.nodes.filter((node) => node.state !== "installing") }, still: false })).toBe(false);
  });
});

describe("the drawing of the map", () => {
  it("draws the planes, the names and the nodes without a number that is none", () => {
    for (const [i, size] of sizes.entries()) {
      for (const hovered of ["", "plugin:java", "global", "version:java@25.0.1", "version:ruby@3.4.7", "project:/home/me/ledger-service"]) {
        const recording = recordingPainter(i === 1 ? "dark" : "light");
        const state = { ...newAtlasState(), hovered, selected: "global", focusVisible: true };
        const frame = atlasFrame(map, state, new Motions(), 1234, { size, yaw: 0.4, pitch: 0.6, text: 1.3, still: i === 2 });
        drawAtlas(recording.painter, frame, size, { planes: ["Projects", "Versions", "Plugins"], global: "Global" });
        expect(recording.missing).toEqual([]);
        expect(recording.texts).toContain("Global");
        if (size.w >= 760) expect(recording.texts).toEqual(expect.arrayContaining(["Projects", "Versions", "Plugins"]));
        // What is pointed at has its whole name.
        if (hovered === "project:/home/me/ledger-service") expect(recording.texts).toContain("ledger-service");
      }
    }
  });
});
