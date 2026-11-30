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
import {
  appear,
  ARRIVAL,
  atlasCamera,
  atlasFrame,
  farthestFirst,
  foot,
  labelRunes,
  LAND_HALF_W,
  LAND_NARROW_W,
  lineageOf,
  LINGERING,
  move,
  NARROW_PITCH,
  newAtlasState,
  nodeAt,
  PITCH,
  PITCH_HIGH,
  PITCH_LOW,
  place,
  selection,
  streams,
  tick,
  YAW,
  YAW_RANGE,
  type AtlasState,
  type Direction,
} from "./atlas-model";
import type { Size } from "./camera";
import { shorten, stableHash } from "./dom";
import type { SceneMap } from "./scene";
import { Motions } from "./spring";

const map = exampleMap();
const sizes = [
  { w: 1000, h: 380 },
  { w: 760, h: 380 },
  { w: 358, h: 320 },
];
const view = (size: Size, yaw = 0, pitch = PITCH) => ({ camera: atlasCamera(size, yaw, pitch), text: 1, global: "Global" });
const node = (id: string) => map.nodes.find((node) => node.id === id)!;

describe("the view of the map", () => {
  // Where mygo/ui/picture/atlas.go puts the nodes of the same map, in a wide, a narrow and a turned picture.
  it("puts the nodes where the desktop does", () => {
    const at = (size: Size, yaw: number, pitch: number, id: string) => {
      const point = place(atlasCamera(size, yaw, pitch), node(id));
      return [point.x, point.y];
    };
    const desktop = (x: number, y: number) => [expect.closeTo(x, 1), expect.closeTo(y, 1)];
    expect(at({ w: 1000, h: 380 }, 0, PITCH, "global")).toEqual(desktop(296.747, 290.285));
    expect(at({ w: 1000, h: 380 }, 0, PITCH, "version:java@25.0.1")).toEqual(desktop(331.106, 178.966));
    expect(at({ w: 1000, h: 380 }, 0, PITCH, "plugin:ruby")).toEqual(desktop(790.362, 90.716));
    expect(at({ w: 358, h: 320 }, 0, PITCH, "global")).toEqual(desktop(79.25, 239.625));
    expect(at({ w: 358, h: 320 }, 0, PITCH, "plugin:golang")).toEqual(desktop(36.5, 79.02));
    expect(at({ w: 760, h: 380 }, 0.4, 0.5, "project:/home/me/storefront")).toEqual(desktop(483.648, 285.444));
    expect(at({ w: 760, h: 380 }, 0.4, 0.5, "plugin:golang")).toEqual(desktop(205.07, 73.097));
  });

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

  it("faces straight on, and in a narrow picture has a narrower land that it looks down on more", () => {
    const wide = atlasCamera({ w: 760, h: 380 }, 0, PITCH);
    const narrow = atlasCamera({ w: 358, h: 320 }, 0, PITCH);
    expect([wide.halfWidth, narrow.halfWidth]).toEqual([LAND_HALF_W, LAND_NARROW_W]);
    expect(wide.sinP).toBeCloseTo(Math.sin(PITCH));
    expect(narrow.sinP).toBeCloseTo(Math.sin(PITCH + NARROW_PITCH));
    // Straight on, the sides of the land are level: its left and right corners show at one height.
    expect(wide.at(-3, 0, 1).y).toBeCloseTo(wide.at(3, 0, 1).y);
  });

  it("lays the plugins at the back as springs, the versions on the way and the projects as islands at the front", () => {
    const camera = atlasCamera({ w: 1000, h: 380 }, 0, PITCH);
    for (const [back, front] of [["plugin:java", "version:java@21.0.9+10-tem"], ["version:java@21.0.9+10-tem", "global"]]) {
      expect(foot(node(back), 3.8).z).toBeGreaterThan(foot(node(front), 3.8).z);
      expect(place(camera, node(back)).y).toBeLessThan(place(camera, node(front)).y);
    }
    // A node stands a little off its band, by its name, so that the land does not look ruled.
    const off = (((stableHash("plugin:java") % 21) - 10) / 10) * 0.12;
    expect(foot(node("plugin:java"), 3.8)).toEqual({ x: -0.5 * 3.8 * 0.8, z: 1.72 + off });
  });

  it("draws the farthest nodes first, so that those in front cover them", () => {
    const camera = atlasCamera({ w: 1000, h: 380 }, 0, PITCH);
    const depths = farthestFirst(map, camera).map((node) => {
      const at = foot(node, camera.halfWidth);
      return camera.depth(at.x, 0, at.z);
    });
    expect(depths).toEqual([...depths].sort((a, b) => b - a));
    expect(farthestFirst(map, camera)[0].layer).toBe(2);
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
    const global = place(v.camera, node("global"));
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
    expect(selection(map, "")).toBe("global");
    expect(selection(map, "plugin:java")).toBe("plugin:java");
    expect(selection(map, "version:gone@1")).toBe("global");
    expect(selection({ nodes: [], links: [] }, "global")).toBe("");
  });

  it("goes along a band, and not past its end", () => {
    expect(walk("global", "right")).toBe("project:/home/me/ledger-service");
    expect(walk("global", "right", "right")).toBe("project:/home/me/storefront");
    expect(walk("project:/home/me/storefront", "right")).toBe("project:/home/me/storefront");
    expect(walk("global", "left")).toBe("global");
    // Along a band of two rows, to the nearest node on that side.
    expect(walk("version:java@21.0.9+10-tem", "right")).toBe("version:nodejs@24.11.1");
  });

  it("walks every node of a band with rows, from one side to the other", () => {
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

  it("goes up towards the springs, at the back, and down towards the front, to the nearest node of the next band", () => {
    expect(walk("global", "up")).toBe("version:java@25.0.1");
    expect(walk("global", "up", "up")).toBe("plugin:java");
    expect(walk("global", "up", "up", "up")).toBe("plugin:java");
    expect(walk("plugin:golang", "down")).toBe("version:golang@1.25.4");
    expect(walk("plugin:golang", "down", "down", "down")).toBe("global");
    // Two steps up from the node that the keyboard starts on is a spring.
    expect(walk(selection(map, ""), "up", "up")).toMatch(/^plugin:/);
  });

  it("goes past a band that has no node", () => {
    const bare = { nodes: map.nodes.filter((node) => node.layer !== 1), links: [] };
    expect(move(bare, "global", "up")).toBe("plugin:java");
    expect(move(bare, "gone", "up")).toBe("gone");
  });
});

describe("the water", () => {
  const options = { still: false, watched: false, installing: false };
  const born = (now = 0) => {
    const state = newAtlasState();
    tick(state, now, options);
    return state;
  };

  it("flows in as the map appears, goes on for a while, and then rests", () => {
    const state = born(1000);
    expect(tick(state, 1000, options)).toMatchObject({ reveal: 0, flowing: true });
    expect(tick(state, 1000 + ARRIVAL / 2, options).reveal).toBeCloseTo(0.5);
    expect(tick(state, 1000 + ARRIVAL, options)).toMatchObject({ reveal: 1, flowing: true });
    expect(tick(state, 1000 + ARRIVAL + LINGERING - 1, options).flowing).toBe(true);
    expect(tick(state, 1000 + ARRIVAL + LINGERING, options)).toMatchObject({ reveal: 1, flowing: false });
  });

  it("flows while the map is watched or something installs", () => {
    const later = ARRIVAL + LINGERING + 5000;
    expect(tick(born(), later, { ...options, watched: true }).flowing).toBe(true);
    expect(tick(born(), later, { ...options, installing: true }).flowing).toBe(true);
    expect(tick(born(), later, options).flowing).toBe(false);
  });

  it("moves on by the time that passed, a tenth of a second at most, and not while it rests", () => {
    const state = born();
    expect(tick(state, 40, options).flow).toBeCloseTo(0.04);
    expect(tick(state, 80, options).flow).toBeCloseTo(0.08);
    // A frame that comes late moves it on by a tenth of a second.
    expect(tick(state, 2000, options).flow).toBeCloseTo(0.18);
    const rested = tick(state, 20000, options);
    expect(rested.flowing).toBe(false);
    // It goes on where it was, without a jump for the time that it rested.
    const resumed = tick(state, 40000, { ...options, watched: true });
    expect(resumed.flow).toBeCloseTo(rested.flow);
    expect(tick(state, 40040, { ...options, watched: true }).flow).toBeCloseTo(rested.flow + 0.04);
  });

  it("stands still, filled in, while the system asks for less motion", () => {
    const state = newAtlasState();
    for (const [now, watched] of [[0, false], [40, true], [5000, true]] as const) {
      expect(tick(state, now, { still: true, watched, installing: true })).toEqual({ reveal: 1, flow: 0, flowing: false });
    }
  });

  it("brings the springs first, then the versions, and last those who use them, each with a little overshoot", () => {
    expect([appear(2, 0), appear(1, 0.2), appear(0, 0.45)]).toEqual([0, 0, 0]);
    expect(appear(2, 0.2)).toBeGreaterThan(0.5);
    expect(appear(1, 0.4)).toBeGreaterThan(0);
    expect(appear(0, 0.4)).toBe(0);
    for (const layer of [0, 1, 2]) expect(appear(layer, 1)).toBe(1);
    // The curve of the desktop passes its end and comes back.
    expect(appear(2, 0.22)).toBeCloseTo(1.065, 3);
    expect(appear(2, 0.3)).toBeCloseTo(1.05, 3);
    expect(Math.max(...Array.from({ length: 100 }, (_, i) => appear(0, 0.45 + (0.4 * i) / 100)))).toBeGreaterThan(1.05);
  });
});

describe("the frame of the map", () => {
  const at = (state: AtlasState = newAtlasState(), motions = new Motions(), now = 0, still = false) =>
    atlasFrame(map, state, motions, now, { size: sizes[0], yaw: state.yaw, pitch: state.pitch, text: 1, still });
  const keyed = (over: Partial<AtlasState>): AtlasState => ({ ...newAtlasState(), selected: "global", ...over });

  it("lights what the pointer is on, or else what the keyboard focus shows", () => {
    expect(at().lit).toBe("");
    expect(at(keyed({})).lit).toBe("");
    const focused = at(keyed({ focusVisible: true }));
    expect([focused.lit, focused.ring]).toEqual(["global", "global"]);
    const hovered = at(keyed({ focusVisible: true, hovered: "plugin:java" }));
    expect([hovered.lit, hovered.ring]).toEqual(["plugin:java", "global"]);
    expect(hovered.lineage.has("version:java@25.0.1")).toBe(true);
  });

  it("follows the arrows over the pointer until the pointer presses again", () => {
    const moved = at(keyed({ focused: true, byKeys: true, hovered: "plugin:java" }));
    expect([moved.lit, moved.ring]).toEqual(["global", "global"]);
    // Focus that the pointer gave shows no ring.
    const pressed = at(keyed({ focused: true, byKeys: false, hovered: "plugin:java" }));
    expect([pressed.lit, pressed.ring]).toEqual(["plugin:java", ""]);
    expect(at(keyed({ focused: false, byKeys: true })).ring).toBe("");
  });

  it("flows while the pointer is on it, wherever it points", () => {
    const state = keyed({ over: true });
    at(state, new Motions(), 0);
    expect(at(state, new Motions(), 20000).flowing).toBe(true);
    state.over = false;
    expect(at(state, new Motions(), 20040).flowing).toBe(true);
    expect(at({ ...state, born: 0 }, new Motions(), 40000).flowing).toBe(true);
  });

  it("rests with nothing to watch and nothing to install", () => {
    const quiet: SceneMap = { nodes: map.nodes.filter((node) => node.state !== "installing"), links: [] };
    const state = newAtlasState();
    const frame = (now: number) => atlasFrame(quiet, state, new Motions(), now, { size: sizes[0], yaw: 0, pitch: PITCH, text: 1, still: false });
    frame(0);
    expect(frame(10000).flowing).toBe(false);
    state.over = true;
    expect(frame(11000).flowing).toBe(true);
    state.over = false;
    expect(frame(11040).flowing).toBe(false);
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
});

describe("the rivers", () => {
  const frame = (reveal: number, lit = "") => {
    const camera = atlasCamera(sizes[0], 0, PITCH);
    const looks = new Map(map.nodes.map((node) => [node.id, { grow: 0, fade: lit && !lineageOf(map, lit).has(node.id) ? 1 : 0 }]));
    return streams({ map, camera, lit, lineage: lineageOf(map, lit), looks, reveal });
  };
  const of = (rivers: ReturnType<typeof frame>, from: string, to: string) => rivers.find((s) => s.link.from === from && s.link.to === to)!;

  it("run from the plugins through the versions to those who use them", () => {
    const rivers = frame(1);
    expect(rivers).toHaveLength(map.links.length);
    const fromSpring = of(rivers, "version:java@21.0.9+10-tem", "plugin:java");
    const toIsland = of(rivers, "global", "version:java@21.0.9+10-tem");
    expect(fromSpring.sdk).toBe("java");
    expect(toIsland.sdk).toBe("java");
    // The source is the node that a link names last, and the water runs towards the front.
    expect(fromSpring.channel.course[0].z).toBeGreaterThan(fromSpring.channel.course[3].z);
    // A river is wide where it leaves a spring, and narrower where it goes on.
    expect([fromSpring.channel.from, fromSpring.channel.to]).toEqual([0.34, 0.25]);
    expect(toIsland.channel.from).toBeLessThan(0.34);
    expect(toIsland.channel.to).toBe(0.12);
    // The more users a version has, the wider its river begins.
    const shared = of(rivers, "global", "version:golang@1.25.4").channel.from;
    expect(shared).toBeGreaterThan(of(rivers, "project:/home/me/storefront", "version:python@3.13.9").channel.from);
  });

  it("keep apart where they meet a node, and meander by their ends", () => {
    const rivers = frame(1);
    const into = rivers.filter((s) => s.link.from === "global").map((s) => s.channel.course[3].x);
    expect(new Set(into.map((x) => Math.round(x * 1000))).size).toBe(into.length);
    expect(of(rivers, "version:java@25.0.1", "plugin:java").channel.seed).toBeCloseTo((stableHash("version:java@25.0.1 plugin:java") % 1000) / 100);
    expect(frame(1)).toEqual(rivers);
  });

  it("flow in from the springs as the map appears", () => {
    for (const river of frame(0)) expect(river.front).toBe(0);
    const half = frame(0.5);
    expect(of(half, "version:golang@1.25.4", "plugin:golang").front).toBeCloseTo(0.833, 2);
    // Those who use a version get its water a little later.
    expect(of(half, "global", "version:golang@1.25.4").front).toBeCloseTo(0.25);
    for (const river of frame(1)) if (river.link.state !== "installing") expect(river.front).toBe(1);
  });

  it("bring the water of an installation as far as it has come, and on once it is there", () => {
    const installing = map.nodes.map((node) => (node.state === "installing" ? { ...node, progress: 0.6 } : node));
    const rivers = streams({ map: { ...map, nodes: installing }, camera: atlasCamera(sizes[0], 0, PITCH), lit: "", lineage: new Set(), looks: new Map(), reveal: 1 });
    expect(of(rivers, "version:java@25.0.1", "plugin:java").front).toBeCloseTo(0.6);
    expect(of(rivers, "project:/home/me/ledger-service", "version:java@25.0.1").front).toBe(0);
    // Without a word of how far it came, none of it has.
    const unknown = installing.map((node) => ({ ...node, progress: undefined }));
    const waiting = streams({ map: { ...map, nodes: unknown }, camera: atlasCamera(sizes[0], 0, PITCH), lit: "", lineage: new Set(), looks: new Map(), reveal: 1 });
    expect(of(waiting, "version:java@25.0.1", "plugin:java").front).toBe(0);
  });

  it("are drawn those of the lit node last, and the others fade", () => {
    const rivers = frame(1, "project:/home/me/storefront");
    const related = rivers.filter((s) => s.related).map((s) => s.link.from + " " + s.link.to);
    expect(related.sort()).toEqual(
      ["project:/home/me/storefront version:nodejs@22.21.1", "project:/home/me/storefront version:python@3.13.9", "version:nodejs@22.21.1 plugin:nodejs", "version:python@3.13.9 plugin:python"].sort(),
    );
    expect(rivers.slice(-4).every((s) => s.related)).toBe(true);
    expect(rivers[0].fade).toBe(1);
    expect(frame(1).every((s) => !s.related && s.fade === 0)).toBe(true);
  });
});
