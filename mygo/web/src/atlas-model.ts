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

// Where the map of an environment puts its nodes, and how the pointer and the keyboard move on it
// (mygo/ui/picture/atlas.go): three planes, one over another, with the projects, the versions that they use and the
// plugins.

import { Bounds, Camera, type Point, type Size } from "./camera";
import type { MapNode, SceneMap } from "./scene";
import { SPRINGS, type Motions } from "./spring";

export const PLANE_HALF_W = 3.6;
export const PLANE_HALF_D = 1.2;
/** The radius of the corners of a plane. */
export const PLANE_CORNER = 0.45;
export const PLANE_GAP = 1.35;
// The nodes stay within these distances of the middle of their plane.
const SPREAD_X = 3.1;
const SPREAD_Z = 0.85;
/** How far over its plane a node stands. */
const RISE = 0.24;
/** The width of a node, and the room over and under the planes. */
export const NODE_SIZE = 30;
const MARGIN = 22;

export const YAW = -0.3;
export const PITCH = 0.46;
/** How far the view turns each way from where it starts, and how low and high it is seen from. */
export const YAW_RANGE = 1.0;
export const PITCH_LOW = 0.22;
export const PITCH_HIGH = 0.95;
/** The size of a name, and the width of a character of it, before the text of the interface scales them. */
export const CAPTION = 11;
const RUNE_WIDTH = 6.4;
const LABEL_RUNES = 16;
/** The room of a pill of a version beyond its text, and between two names. */
export const PILL_PADDING = 18;
const NAME_GAP = 2;

/** The height of a plane. */
export function planeY(layer: number): number {
  return PLANE_GAP * (1 - layer);
}

/**
 * The camera that fits the map into a picture of `size`, turned by `yaw` from where it starts and seen from `pitch`: as
 * large as it fits as it starts, and smaller where it is turned so that more of it would not show.
 */
export function atlasCamera(size: Size, yaw: number, pitch: number): Camera {
  // The scale that fits the map seen from a yaw and a pitch, and its middle.
  const fit = (yaw: number, pitch: number) => {
    const camera = new Camera(yaw, pitch, 1);
    const bounds = new Bounds();
    for (const x of [-PLANE_HALF_W, PLANE_HALF_W]) {
      for (const y of [-PLANE_GAP, PLANE_GAP + RISE]) {
        for (const z of [-PLANE_HALF_D, PLANE_HALF_D]) {
          const [u, v] = camera.raw(x, y, z);
          bounds.include(u, v);
        }
      }
    }
    // Room for the nodes over the top plane and the names under the bottom one.
    const width = size.w - 24;
    const height = size.h - 2 * MARGIN;
    const scale = Math.max(1, Math.min(width / (bounds.maxU - bounds.minU), height / (bounds.maxV - bounds.minV)));
    return { scale, u: (bounds.minU + bounds.maxU) / 2, v: (bounds.minV + bounds.maxV) / 2 };
  };
  const rest = fit(YAW, PITCH).scale;
  const turned = fit(YAW + yaw, pitch);
  const scale = Math.min(rest, turned.scale);
  const camera = new Camera(YAW + yaw, pitch, scale);
  camera.cx = size.w / 2 - turned.u * scale;
  camera.cy = size.h / 2 - turned.v * scale;
  return camera;
}

/** Where a node stands, in the picture. */
export function place(camera: Camera, node: MapNode): Point {
  return camera.at(node.x * SPREAD_X, planeY(node.layer) + RISE, node.z * SPREAD_Z);
}

/** The nodes of the plane of a layer, those farther from the viewer first. */
export function farthestFirst(map: SceneMap, camera: Camera, layer: number): MapNode[] {
  const depth = (node: MapNode) => camera.depth(node.x * SPREAD_X, planeY(node.layer) + RISE, node.z * SPREAD_Z);
  return map.nodes.filter((node) => node.layer === layer).sort((a, b) => depth(b) - depth(a));
}

/** The name of a node as the map writes it. */
export function nodeName(node: MapNode, global: string): string {
  return node.kind === "global" ? global : (node.label ?? "");
}

/** `text` cut to `runes` characters, with an ellipsis. */
export function shorten(text: string, runes: number): string {
  const characters = Array.from(text);
  if (characters.length <= runes) return text;
  return characters.slice(0, Math.max(runes - 1, 1)).join("").replace(/[-+._ ]+$/, "") + "…";
}

/**
 * How many characters of the name of each node fit between it and the next node of its plane that stands beside it: under
 * a shape, or in the pill of a version. Two names beside one another share the room between them, and a short one leaves
 * more of it.
 */
export function labelRunes(map: SceneMap, camera: Camera, text: number, global: string): Map<string, number> {
  const places = map.nodes.map((node) => place(camera, node));
  const width = RUNE_WIDTH * text;
  // What the pill of a version is wider than its name.
  const padding = (node: MapNode) => (node.kind === "version" ? PILL_PADDING : 0);
  const widths = map.nodes.map((node) => Array.from(nodeName(node, global)).length * width + padding(node));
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
  camera: Camera;
  text: number;
  global: string;
}

/**
 * The node whose shape or name (x, y) of the picture is on, "" for none: the nearest to the point for its size, and the
 * one of the upper plane among those that are as near.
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
    if (node.kind === "version") {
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

/** The node with `id`, the nodes that it uses and those that use it. */
export function lineageOf(map: SceneMap, id: string): Set<string> {
  const lineage = new Set<string>();
  if (!id) return lineage;
  lineage.add(id);
  for (const down of [true, false]) {
    const reached = new Set([id]);
    // The links join planes that are next to each other, and there are three of them, so two steps reach all.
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
 * Moves from `selected`: left and right through the nodes of its plane from one side to the other, whatever row they stand
 * in, and up and down to the nearest node of the next plane that has one.
 */
export function move(map: SceneMap, selected: string, direction: Direction): string {
  const current = map.nodes.find((node) => node.id === selected);
  if (!current) return selected;
  if (direction === "left" || direction === "right") {
    const plane = map.nodes.filter((node) => node.layer === current.layer).sort((a, b) => a.x - b.x || a.z - b.z);
    return plane[plane.indexOf(current) + (direction === "left" ? -1 : 1)]?.id ?? selected;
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
  const step = direction === "up" ? -1 : 1;
  for (let layer = current.layer + step; layer >= 0 && layer <= 2; layer += step) {
    const found = nearest(layer);
    if (found) return found;
  }
  return selected;
}

/** What a map remembers between frames: how it is turned, and the nodes that the pointer and the keyboard are on. */
export interface AtlasState {
  yaw: number;
  pitch: number;
  /** The node under the pointer, "" for none. */
  hovered: string;
  /** The node that the keyboard is on. */
  selected: string;
  /** Whether the keyboard focus shows. */
  focusVisible: boolean;
}

export function newAtlasState(): AtlasState {
  return { yaw: 0, pitch: PITCH, hovered: "", selected: "", focusVisible: false };
}

/** How a node shows: how far it grew as the one that is pointed at, and faded as one that is not linked to it. */
export interface Look {
  grow: number;
  fade: number;
}

/** What one painting of the map draws. */
export interface AtlasFrame {
  map: SceneMap;
  camera: Camera;
  looks: Map<string, Look>;
  /** The node that is pointed at, or that the keyboard is on, and the nodes that it is linked to. */
  lit: string;
  lineage: Set<string>;
  /** The node that has the ring of the keyboard focus, "" for none. */
  ring: string;
  /** The scale of the text. */
  text: number;
  still: boolean;
  now: number;
}

/** The frame of the map at `now`, seen as `state` turns it by the springs. */
export function atlasFrame(
  map: SceneMap,
  state: AtlasState,
  motions: Motions,
  now: number,
  options: { size: Size; yaw: number; pitch: number; text: number; still: boolean },
): AtlasFrame {
  const lit = state.hovered || (state.focusVisible ? state.selected : "");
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
  return {
    map,
    camera: atlasCamera(options.size, options.yaw, options.pitch),
    looks,
    lit,
    lineage,
    ring: state.focusVisible ? state.selected : "",
    text: options.text,
    still: options.still,
    now,
  };
}

/** Whether something moves with the time: a version that installs. */
export function installingMoves(frame: Pick<AtlasFrame, "map" | "still">): boolean {
  return !frame.still && frame.map.nodes.some((node) => node.state === "installing");
}
