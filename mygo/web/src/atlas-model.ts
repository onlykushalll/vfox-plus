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

// Where the map of an environment puts its nodes and rivers, how its water flows, and how the pointer and the keyboard
// move on it (mygo/ui/picture/atlas.go). The map is a landscape: the plugins are springs at the back, the versions that
// are used pools on the way, and the projects and the global versions islands at the front, joined by rivers that run
// from a plugin through a version of it to those who use that.

import { arrange, CROWD_RISE, CROWD_SIZE, CROWD_WHOLE, toolVersion, walk, type Arrangement } from "./atlas-crowd";
import { Bounds, Camera, NARROW, type Point, type Size } from "./camera";
import { shorten, stableHash } from "./dom";
import type { Channel, Ground } from "./river";
import { crowded, merged, type MapLink, type MapNode, type NodeKind, type SceneMap } from "./scene";
import { SPRINGS, type Motions } from "./spring";

/** The land is half as wide and half as deep as this, narrower in a narrow picture. */
export const LAND_HALF_W = 3.8;
export const LAND_NARROW_W = 2.75;
export const LAND_HALF_D = 2.75;
/**
 * The nodes stay within this share of the land across, and the rows of a band stand apart by this times their z; wander
 * moves each node a little off its band, so that the land does not look ruled.
 */
const NODE_SPREAD = 0.8;
const BAND_ROWS = 0.72;
const WANDER = 0.12;
/** How far back the band of each layer lies: the projects at the front, the versions, and the plugins at the back. */
export const BAND_Z = [-1.72, -0.05, 1.72] as const;
/** How far over the ground the nodes of a kind stand. */
const NODE_RISE: Record<NodeKind, number> = { global: 0.36, project: 0.34, version: 0.18, plugin: 0.42 };
/** The width of a node, and the room over and under the land. */
export const NODE_SIZE = 30;
const MARGIN = 16;

/** The map starts facing straight on. */
export const YAW = 0;
export const PITCH = 0.62;
/** How far the view turns each way from where it starts, and how low and high it is seen from. */
export const YAW_RANGE = 0.9;
export const PITCH_LOW = 0.36;
export const PITCH_HIGH = 1.08;
/** A narrow picture looks down more by this, as it is taller than wide. */
export const NARROW_PITCH = 0.14;

/** The size of a name, and the width of a character of it, before the text of the interface scales them. */
export const CAPTION = 11;
export const RUNE_WIDTH = 6.4;
const LABEL_RUNES = 16;
/** The room of a pill of a version beyond its text, and between two names. */
export const PILL_PADDING = 18;
/** How far a pill reaches above and below the line of its text: the pills of a crowded map, under the names of its
 * plugins, are lower. */
export const PILL_ABOVE = 4;
export const CROWD_PILL_ABOVE = 2;
const NAME_GAP = 2;

/** How long the water takes to flow in once the map appears, and how long it flows on afterwards, in milliseconds. */
export const ARRIVAL = 1400;
export const LINGERING = 6000;
/** How many frames a second the map draws while its water flows. */
export const FLOW_RATE = 24;

/** A camera that looks at the land of a map, `halfWidth` to each side, whose nodes `crowd` places where it is crowded. */
export class LandCamera extends Camera {
  constructor(
    yaw: number,
    pitch: number,
    scale: number,
    readonly halfWidth: number,
    readonly crowd: Arrangement | null = null,
  ) {
    super(yaw, pitch, scale);
  }

  /** Half the depth of the land. */
  get halfDepth(): number {
    return this.crowd?.halfD ?? LAND_HALF_D;
  }
}

/**
 * The map as a picture `width` pixels wide shows it: as it is, or where it is crowded, merged and arranged (see
 * atlas-crowd).
 */
export function layOut(map: SceneMap, width: number, text: number): { map: SceneMap; crowd: Arrangement | null } {
  const narrow = width < NARROW;
  if (!crowded(map, narrow)) return { map, crowd: null };
  const shown = merged(map);
  const runes = shown.nodes
    .filter((node) => node.kind === "plugin")
    .map((node) => Math.min(Array.from(toolVersion(node, LABEL_RUNES, shorten)).length, CROWD_WHOLE));
  const versions = Math.max(0, ...runes) * RUNE_WIDTH + PILL_PADDING + NAME_GAP;
  const measures = { half: narrow ? LAND_NARROW_W : LAND_HALF_W, pitch: PITCH + (narrow ? NARROW_PITCH : 0), margin: MARGIN, versions };
  return { map: shown, crowd: arrange(shown, width, narrow, text, measures) };
}

/** Where a node stands on the ground of a land `halfWidth` to each side, or where a crowded map puts it. */
export function foot(node: MapNode, halfWidth: number, crowd: Arrangement | null = null): Ground {
  const placed = crowd?.feet.get(node.id);
  if (placed) return { ...placed };
  const off = (((stableHash(node.id) % 21) - 10) / 10) * WANDER;
  return { x: node.x * halfWidth * NODE_SPREAD, z: BAND_Z[node.layer] + node.z * BAND_ROWS + off };
}

/**
 * The camera that fits the map into a picture of `size`, turned by `yaw` from where it starts and seen from `pitch`: as
 * large as it fits as it starts, and smaller where it is turned so that more of it would not show. A narrow picture has a
 * narrower land and looks down more.
 */
export function atlasCamera(size: Size, yaw: number, pitch: number, crowd: Arrangement | null = null): LandCamera {
  const narrow = size.w < NARROW;
  const half = narrow ? LAND_NARROW_W : LAND_HALF_W;
  const tilt = narrow ? NARROW_PITCH : 0;
  // The scale that fits the map seen from a yaw and a pitch, and its middle.
  const fit = (yaw: number, pitch: number) => {
    const camera = new Camera(yaw, pitch, 1);
    const bounds = new Bounds();
    const take = (x: number, y: number, z: number) => {
      const [u, v] = camera.raw(x, y, z);
      bounds.include(u, v);
    };
    const depth = crowd?.halfD ?? LAND_HALF_D;
    for (const x of [-half, half]) {
      // The sides of the land of a crowded map, which is deep, are straight and would be cut where they passed the
      // picture, unlike its corners.
      const side = crowd ? 1 : 0.96;
      for (const z of [-depth, depth]) take(x * side, 0, z * 0.96);
      // The springs stand over the back of the land.
      if (crowd) take(x * NODE_SPREAD, 0.55, crowd.back + 0.2);
      else take(x * NODE_SPREAD, 0.85, BAND_Z[2] + BAND_ROWS);
    }
    const width = size.w - 16;
    const height = size.h - 2 * MARGIN;
    const scale = Math.max(1, Math.min(width / (bounds.maxU - bounds.minU), height / (bounds.maxV - bounds.minV)));
    return { scale, u: (bounds.minU + bounds.maxU) / 2, v: (bounds.minV + bounds.maxV) / 2 };
  };
  const rest = fit(YAW, PITCH + tilt).scale;
  const turned = fit(YAW + yaw, pitch + tilt);
  const scale = Math.min(rest, turned.scale);
  const camera = new LandCamera(YAW + yaw, pitch + tilt, scale, half, crowd);
  camera.cx = size.w / 2 - turned.u * scale;
  camera.cy = size.h / 2 - turned.v * scale;
  return camera;
}

/** Where a node shows, in the picture. */
export function place(camera: LandCamera, node: MapNode): Point {
  const at = foot(node, camera.halfWidth, camera.crowd);
  const rise = camera.crowd && node.kind === "plugin" ? CROWD_RISE : NODE_RISE[node.kind];
  return camera.at(at.x, rise, at.z);
}

/** The nodes, those farther from the viewer first. */
export function farthestFirst(map: SceneMap, camera: LandCamera): MapNode[] {
  const depth = (node: MapNode) => {
    const at = foot(node, camera.halfWidth, camera.crowd);
    return camera.depth(at.x, 0, at.z);
  };
  return [...map.nodes].sort((a, b) => depth(b) - depth(a));
}

/** The name of a node as the map writes it. */
export function nodeName(node: MapNode, global: string): string {
  return node.kind === "global" ? global : (node.label ?? "");
}

/**
 * How many characters of the name of each node fit between it and the next node of its band that stands beside it: under
 * a shape, or in the pill of a version. Two names beside one another share the room between them, and a short one leaves
 * more of it.
 */
export function labelRunes(map: SceneMap, camera: LandCamera, text: number, global: string): Map<string, number> {
  const places = map.nodes.map((node) => place(camera, node));
  const width = RUNE_WIDTH * text;
  // What the pill of a version is wider than its name; a plugin of a crowded map has one under its name.
  const tool = (node: MapNode) => !!camera.crowd && node.kind === "plugin";
  const padding = (node: MapNode) => (node.kind === "version" || tool(node) ? PILL_PADDING : 0);
  const long = (node: MapNode) => {
    const name = Array.from(nodeName(node, global)).length;
    return tool(node) ? Math.max(name, Array.from(toolVersion(node, LABEL_RUNES, shorten)).length) : name;
  };
  const widths = map.nodes.map((node) => long(node) * width + padding(node));
  return new Map(
    map.nodes.map((node, i) => {
      let room = LABEL_RUNES * width + padding(node);
      map.nodes.forEach((other, j) => {
        // Names on lines apart do not meet.
        if (i !== j && other.layer === node.layer && Math.abs(places[i].y - places[j].y) < NODE_SIZE * 0.6) {
          const apart = Math.abs(places[i].x - places[j].x);
          room = Math.min(room, Math.max(apart, 2 * apart - widths[j]) - NAME_GAP);
        }
      });
      return [node.id, Math.min(Math.max(Math.trunc((room - padding(node)) / width), 5), LABEL_RUNES)];
    }),
  );
}

/** What the map is seen from, for finding the node under a point. */
export interface AtlasView {
  camera: LandCamera;
  text: number;
  global: string;
}

/**
 * The node whose shape or name (x, y) of the picture is on, "" for none: the nearest to the point for its size, and the
 * one farther forward among those that are as near.
 */
export function nodeAt(map: SceneMap, view: AtlasView, x: number, y: number): string {
  const { camera, text, global } = view;
  const runes = labelRunes(map, camera, text, global);
  let found = "";
  let nearest = 1;
  // How far (x, y) is from the middle of an ellipse, 1 at its edge.
  const within = (at: Point, halfW: number, halfH: number) => ((x - at.x) / halfW) ** 2 + ((y - at.y) / halfH) ** 2;
  for (const node of map.nodes) {
    const at = place(camera, node);
    const half = (Array.from(shorten(nodeName(node, global), runes.get(node.id)!)).length * RUNE_WIDTH * text) / 2;
    let distance = within(at, NODE_SIZE * 0.75, NODE_SIZE * 0.75);
    if (camera.crowd && node.kind === "plugin") {
      // The name and the pill under the shape are as much the node.
      const pill = (Array.from(toolVersion(node, runes.get(node.id)!, shorten)).length * RUNE_WIDTH * text) / 2;
      const middle = (nameAt(at, text).y + pillAt(at, text).y) / 2;
      distance = Math.min(
        within(at, CROWD_SIZE * 0.7, CROWD_SIZE * 0.7),
        within({ x: at.x, y: middle }, Math.max(half, pill + 9, 18), 18 * text),
      );
    } else if (node.kind === "version") {
      distance = within(at, Math.max(half + 10, NODE_SIZE * 0.7), NODE_SIZE * 0.55);
    } else {
      distance = Math.min(distance, within({ x: at.x, y: at.y + NODE_SIZE * 0.62 + 8 * text }, Math.max(half, 18), 10 * text));
    }
    if (distance < nearest) {
      found = node.id;
      nearest = distance;
    }
  }
  return found;
}

/** Where the name of a plugin of a crowded map at a place is, and where the pill of its version is, which starts where
 * the line of the name ends, so that no letter of the name is hidden. */
export const nameAt = (at: Point, text: number): Point => ({ x: at.x, y: at.y + CROWD_SIZE * 0.5 + 9 * text });
export const pillAt = (at: Point, text: number): Point => ({ x: at.x, y: nameAt(at, text).y + 20 * text });

/** The node with `id`, the nodes that it uses and those that use it. */
export function lineageOf(map: SceneMap, id: string): Set<string> {
  const lineage = new Set<string>();
  if (!id) return lineage;
  lineage.add(id);
  for (const down of [true, false]) {
    const reached = new Set([id]);
    // The links join bands that are next to each other, and there are three of them, so two steps reach all.
    for (let step = 0; step < 2; step++) {
      for (const link of map.links) {
        const [from, to] = down ? [link.from, link.to] : [link.to, link.from];
        if (reached.has(from)) {
          reached.add(to);
          lineage.add(to);
        }
      }
    }
  }
  return lineage;
}

/** The node that the keyboard is on: `selected` while the map has it, else the first one. */
export function selection(map: SceneMap, selected: string): string {
  return map.nodes.some((node) => node.id === selected) ? selected : (map.nodes[0]?.id ?? "");
}

export type Direction = "left" | "right" | "up" | "down";

/**
 * Moves from `selected`: left and right through the nodes of its band from one side to the other, whatever row they stand
 * in, and up (towards the springs, at the back) and down (towards the front) to the nearest node of the next band that
 * has one.
 */
export function move(map: SceneMap, selected: string, direction: Direction, crowd: Arrangement | null = null): string {
  if (crowd) return walk(map, crowd, selected, direction);
  const current = map.nodes.find((node) => node.id === selected);
  if (!current) return selected;
  if (direction === "left" || direction === "right") {
    const band = map.nodes.filter((node) => node.layer === current.layer).sort((a, b) => a.x - b.x || a.z - b.z);
    return band[band.indexOf(current) + (direction === "left" ? -1 : 1)]?.id ?? selected;
  }
  const nearest = (layer: number): string => {
    let best = "";
    let distance = Infinity;
    for (const node of map.nodes) {
      const away = Math.abs(node.x - current.x) + Math.abs(node.z - current.z) * 0.1;
      if (node.layer === layer && away < distance) {
        best = node.id;
        distance = away;
      }
    }
    return best;
  };
  const step = direction === "up" ? 1 : -1;
  for (let layer = current.layer + step; layer >= 0 && layer < BAND_Z.length; layer += step) {
    const found = nearest(layer);
    if (found) return found;
  }
  return selected;
}

/**
 * What a map remembers between frames: how it is turned, the nodes that the pointer and the keyboard are on, and how far
 * its water has flowed.
 */
export interface AtlasState {
  yaw: number;
  pitch: number;
  /** The node under the pointer, "" for none, and whether the pointer is on the map at all. */
  hovered: string;
  over: boolean;
  /** The node that the keyboard is on. */
  selected: string;
  /** Whether an arrow moved the selection since the pointer last pressed the map. */
  byKeys: boolean;
  /** Whether the map has the focus, and whether the keyboard focus shows. */
  focused: boolean;
  focusVisible: boolean;
  /** When the map was first drawn, in milliseconds; null before. */
  born: number | null;
  /** How far the water has flowed, in seconds, and when it last moved on, in milliseconds; null while it rests. */
  flow: number;
  flowed: number | null;
}

export function newAtlasState(): AtlasState {
  return { yaw: 0, pitch: PITCH, hovered: "", over: false, selected: "", byKeys: false, focused: false, focusVisible: false, born: null, flow: 0, flowed: null };
}

/** How a node shows: how far it grew as the one that is pointed at, and faded as one that is not linked to it. */
export interface Look {
  grow: number;
  fade: number;
}

/**
 * How large a node of a layer shows as the water has flowed in by `reveal`, 1 once it has appeared: the springs first,
 * then the versions and last those who use them, each with a little overshoot.
 */
export function appear(layer: number, reveal: number): number {
  const delay = [0.45, 0.22, 0][layer] ?? 0;
  const t = Math.min(Math.max((reveal - delay) / 0.4, 0), 1);
  if (t >= 1) return 1;
  // Past the end and back, as the expressive springs of Material 3 go.
  const u = t - 1;
  return Math.max(0, 1 + u * u * (2.4 * u + 1.4));
}

/** How the water of a map moves in a frame: how far it has flowed in, how far since, and whether it goes on. */
export interface Water {
  /** From 0 as the map appears to 1. */
  reveal: number;
  /** The seconds that it has flowed. */
  flow: number;
  flowing: boolean;
}

/**
 * Moves the water of a map on to `now`: it flows in as the map appears and goes on for `lingering` ms, and afterwards only
 * while the map is watched (under the pointer or the keyboard) or something installs. It rests while nothing moves.
 */
export function tick(state: AtlasState, now: number, options: { still: boolean; watched: boolean; installing: boolean; lingering?: number }): Water {
  state.born ??= now;
  const age = now - state.born;
  let reveal = 1;
  let flowing = false;
  if (!options.still) {
    reveal = Math.min(Math.max(age / ARRIVAL, 0), 1);
    flowing = options.watched || options.installing || age < ARRIVAL + (options.lingering ?? LINGERING);
  }
  if (flowing) {
    // A frame that comes late, as after a pause, moves the water on by a tenth of a second at most.
    if (state.flowed !== null) state.flow += Math.min(Math.max((now - state.flowed) / 1000, 0), 0.1);
    state.flowed = now;
  } else {
    state.flowed = null;
  }
  return { reveal, flow: state.flow, flowing };
}

/** What one painting of the map draws. */
export interface AtlasFrame extends Water {
  map: SceneMap;
  camera: LandCamera;
  looks: Map<string, Look>;
  /** The node that is pointed at, or that the keyboard is on, and the nodes that it is linked to. */
  lit: string;
  lineage: Set<string>;
  /** The node that has the ring of the keyboard focus, "" for none. */
  ring: string;
  /** The scale of the text. */
  text: number;
  /** Nothing moves with the time. */
  still: boolean;
}

/** The frame of the map at `now`, seen as `state` turns it by the springs. */
export function atlasFrame(
  map: SceneMap,
  state: AtlasState,
  motions: Motions,
  now: number,
  options: { size: Size; yaw: number; pitch: number; text: number; still: boolean; crowd?: Arrangement | null },
): AtlasFrame {
  const keys = state.focusVisible || (state.focused && state.byKeys);
  const lit = keys && (!state.hovered || state.byKeys) ? state.selected : state.hovered;
  const lineage = lineageOf(map, lit);
  const looks = new Map(
    map.nodes.map((node) => [
      node.id,
      {
        grow: motions.to("grow " + node.id, node.id === lit ? 1 : 0, SPRINGS.fastSpatial, now),
        fade: motions.to("fade " + node.id, lit && !lineage.has(node.id) ? 1 : 0, SPRINGS.defaultEffects, now),
      },
    ]),
  );
  const installing = map.nodes.some((node) => node.state === "installing");
  // Only the rivers of what is lit have a current on a crowded map.
  const water = options.crowd
    ? { still: options.still, watched: !!lit, installing, lingering: 0 }
    : { still: options.still, watched: state.over || keys, installing };
  return {
    ...tick(state, now, water),
    map,
    camera: atlasCamera(options.size, options.yaw, options.pitch, options.crowd),
    looks,
    lit,
    lineage,
    ring: keys ? state.selected : "",
    text: options.text,
    still: options.still,
  };
}

/** A river of the map as it is drawn: from the node that a link names last, its source, to the one that it names first. */
export interface Stream {
  link: MapLink;
  channel: Channel;
  /** The plugin whose river it is. */
  sdk: string;
  /** How far the water has come. */
  front: number;
  /** Whether it joins nodes of the lineage of the lit one, and else how far it faded, as its nodes did. */
  related: boolean;
  fade: number;
  /** A river of a crowded map that rests: pale, with no rim or current, until what it joins is pointed at. */
  quiet: boolean;
}

/**
 * The rivers of the links of a frame, those of the lineage of the lit node last, which are drawn over the others. The water
 * flows in from the springs as the map appears; that of an installation comes into its version from the plugin, as far as
 * it has come, and goes on to those who use it once it is there.
 */
export function streams(frame: Pick<AtlasFrame, "map" | "camera" | "lit" | "lineage" | "looks" | "reveal">): Stream[] {
  const { map, camera, lit, lineage, looks, reveal } = frame;
  const nodes = new Map(map.nodes.map((node) => [node.id, node]));
  // The rivers that run into each node and out of it, by their numbers among the links.
  const into = new Map<string, number[]>();
  const out = new Map<string, number[]>();
  map.links.forEach((link, i) => {
    into.set(link.from, [...(into.get(link.from) ?? []), i]);
    out.set(link.to, [...(out.get(link.to) ?? []), i]);
  });
  // Keeps the rivers of a node apart where they meet it.
  const spread = (list: number[], i: number, step: number) => ((list.indexOf(i) - (list.length - 1) / 2) * step) / Math.max(1, list.length / 3);
  const result: Stream[] = [];
  map.links.forEach((link, i) => {
    const mouth = nodes.get(link.from);
    const source = nodes.get(link.to);
    if (!mouth || !source) return;
    const version = source.kind === "version" ? source : mouth;
    const crowd = camera.crowd;
    const from = foot(source, camera.halfWidth, crowd);
    const to = foot(mouth, camera.halfWidth, crowd);
    from.x += spread(out.get(link.to)!, i, 0.14);
    from.z -= 0.08;
    to.x += spread(into.get(link.from)!, i, 0.18);
    to.z += 0.1;
    const seed = (stableHash(link.from + " " + link.to) % 1000) / 100;
    const meander = (crowd ? 0.12 : 0.24) * Math.sin(seed * 2.3);
    const users = Math.min(out.get(link.to)!.length, 4);
    // Many rivers are narrow, so that the ground shows between them.
    const [wide, narrow] = crowd ? [0.07 + 0.015 * users, 0.07] : mouth.kind === "version" ? [0.34, 0.25] : [0.13 + 0.035 * users, 0.12];
    const channel: Channel = {
      course: [from, { x: from.x + meander, z: from.z + (to.z - from.z) * 0.5 }, { x: to.x - meander, z: from.z + (to.z - from.z) * 0.55 }, to],
      from: wide,
      to: narrow,
      seed,
    };
    const start = crowd || mouth.kind === "version" ? 0 : 0.35;
    let front = Math.min(Math.max((reveal - start) / 0.6, 0), 1);
    // On a crowded map the rivers of an installation come from its plugin.
    const installed = crowd ? source : mouth.kind === "version" ? mouth : null;
    if (link.state === "installing") front = Math.min(front, installed?.progress ?? 0);
    const related = !!lit && lineage.has(link.from) && lineage.has(link.to);
    const fade = lit ? Math.max(looks.get(link.from)!.fade, looks.get(link.to)!.fade) : 0;
    const quiet = !!crowd && !related && link.state === "ready";
    result.push({ link, channel, sdk: version.sdk ?? "", front, related, fade, quiet });
  });
  return result.sort((a, b) => Number(a.related) - Number(b.related));
}
