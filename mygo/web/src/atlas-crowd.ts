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

// The layout of a crowded map, such as with every official plugin of vfox, the same as the desktop's
// (mygo/ui/picture/crowd.go): each plugin stands with the version that it shows (merged) in rows at the back, in as many
// columns as the picture has room for, and the projects and the global versions in rows at the front.

import { stableHash } from "./dom";
import type { Ground } from "./river";
import { LAYER, type MapNode, type SceneMap } from "./scene";

/** The measures of a crowded map in pixels, before the text scales them: how far apart its rows of plugins and of
 * projects stand, the room between the two bands, and the land before the front row and behind the back one. */
const ROW = 72;
const PROJECT_ROW = 54;
const BAND = 82;
const FRONT = 42;
const BACK = 30;
/** The room at each side of the picture for half of a name or a pill. */
const EDGE = 48;
/** How far apart the middles of two plugins beside one another stand at the least, for the pill of one not to meet the
 * other's. */
const STEP = 64;
/** How many characters of the versions that their pills say the columns leave room for, such as those of 10.0.100 +2. */
export const CROWD_WHOLE = 11;
/** The height that a crowded map grows to at the most, before the text scales it, beyond which its rows come closer. */
const TALLEST = 1200;
/** The side of the shape of a plugin of a crowded map, and how far over the ground it stands. */
export const CROWD_SIZE = 26;
export const CROWD_RISE = 0.28;

/** Where the nodes of a crowded map stand. */
export interface Arrangement {
  /** Where each node stands on the ground, and its row, from 0 at the back. */
  feet: Map<string, Ground>;
  rows: Map<string, number>;
  /** Half the depth of the land, where its row farthest back stands, and the middle of the projects and of the plugins. */
  halfD: number;
  back: number;
  bands: Map<number, number>;
  /** The height of the picture in pixels. */
  height: number;
}

/** What the arrangement needs of the camera of the map (see atlas-model). */
export interface Measures {
  /** Half the width of the land, the pitch that the map starts at, and the room over and under the land. */
  half: number;
  pitch: number;
  margin: number;
  /** How far apart two plugins stand for the pills of both to say their versions whole, before the text scales it. */
  versions: number;
}

/** Places the nodes of a crowded, merged map in a picture `width` pixels wide, narrow or not, with text scaled by `text`. */
export function arrange(map: SceneMap, width: number, narrow: boolean, text: number, measures: Measures): Arrangement {
  let [columns, projectColumns] = narrow ? [4, 3] : width < 760 ? [5, 4] : [7, 6];
  const [least, lowest] = narrow ? [2.4, 320] : [2, 380];
  const { half, pitch, margin, versions } = measures;
  // The size of a unit of the world, with the land as wide as the picture, and the units of the ground that a height of
  // pixels on the screen takes. across is how far to each side the middles of the nodes stand.
  const scale = Math.max((width - 16) / (2 * half), 1);
  const across = Math.max(Math.min(half * 0.84, (width / 2 - EDGE * text) / scale), 0.5);
  // Fewer plugins stand in a row where the pills of those beside one another would meet, as on a narrow phone with large
  // text, or would cut the versions that they say short.
  while (columns > 3 && (2 * across * scale) / (columns - 0.5) < Math.max(STEP, versions) * text) columns--;
  const sine = Math.sin(pitch);
  const cosine = Math.cos(pitch);
  const unit = (pixels: number) => (pixels * text) / (sine * scale);
  const plugins = map.nodes.filter((node) => node.layer === LAYER.plugins);
  const tops = map.nodes.filter((node) => node.layer !== LAYER.plugins);
  // The rows of a band hold as many nodes each as there are columns, or one fewer in the last.
  const grid = (count: number, columns: number): [number, number] => {
    if (!count) return [0, 0];
    const rows = Math.ceil(count / columns);
    return [rows, Math.ceil(count / rows)];
  };
  const [pluginRows, perPlugin] = grid(plugins.length, columns);
  const [topRows, perTop] = grid(tops.length, projectColumns);
  const frontRows = Math.max(topRows - 1, 0) * unit(PROJECT_ROW);
  const back = frontRows + unit(BAND) + Math.max(pluginRows - 1, 0) * unit(ROW);
  const top = back + unit(BACK);
  const bottom = -unit(FRONT);
  const middle = (top + bottom) / 2;
  const result: Arrangement = {
    feet: new Map(),
    rows: new Map(),
    halfD: Math.max((top - bottom) / 2 / 0.96, least),
    back: back - middle,
    bands: new Map(),
    height: 0,
  };
  // Stands the nodes of a band in rows, from the one at the z farthest back, every other row half a column to the side.
  const place = (nodes: MapNode[], rows: number, per: number, first: number, z: (row: number) => number) => {
    if (!rows) return;
    const step = per > 1 ? (2 * across) / (rows > 1 ? per - 0.5 : per - 1) : 0;
    nodes.forEach((node, i) => {
      const row = Math.trunc(i / per);
      const count = Math.min(nodes.length - row * per, per);
      let x = ((i % per) - (count - 1) / 2) * step;
      if (rows > 1) x += (step / 4) * (2 * (row % 2) - 1);
      const wander = ((stableHash(node.id) % 9) - 4) / 100;
      result.feet.set(node.id, { x, z: z(row) - middle + wander });
      result.rows.set(node.id, first + row);
    });
  };
  place(plugins, pluginRows, perPlugin, 0, (row) => back - row * unit(ROW));
  place(tops, topRows, perTop, pluginRows, (row) => frontRows - row * unit(PROJECT_ROW));
  if (pluginRows) result.bands.set(LAYER.plugins, back - ((pluginRows - 1) * unit(ROW)) / 2 - middle);
  if (topRows) result.bands.set(LAYER.projects, frontRows / 2 - middle);
  // The height at which the land, as wide as the picture, is whole: its corners, and the shapes of the row at the back.
  const edge = 0.96 * result.halfD * sine;
  const rise = 0.55 * cosine + (result.back + 0.2) * sine;
  result.height = Math.min(Math.max((Math.max(edge, rise) + edge) * scale + 2 * margin, lowest), TALLEST * text);
  return result;
}

/** Moves from `selected` through a crowded map: left and right through the nodes of its band row by row, from the back,
 * and up and down to the nearest node of the row behind and before. */
export function walk(map: SceneMap, arrangement: Arrangement, selected: string, direction: "left" | "right" | "up" | "down"): string {
  const current = map.nodes.find((node) => node.id === selected);
  if (!current) return selected;
  const row = (node: MapNode) => arrangement.rows.get(node.id)!;
  const x = (node: MapNode) => arrangement.feet.get(node.id)!.x;
  if (direction === "left" || direction === "right") {
    const band = map.nodes.filter((node) => node.layer === current.layer).sort((a, b) => row(a) - row(b) || x(a) - x(b));
    return band[band.indexOf(current) + (direction === "left" ? -1 : 1)]?.id ?? selected;
  }
  const wanted = row(current) + (direction === "up" ? -1 : 1);
  let best = selected;
  let distance = Infinity;
  for (const node of map.nodes) {
    const away = Math.abs(x(node) - x(current));
    if (row(node) === wanted && away < distance) {
      best = node.id;
      distance = away;
    }
  }
  return best;
}

/** What the pill of a plugin of a crowded map says: the version that it shows, cut so that with the count of the others
 * it has `runes` characters, or, for the one that is pointed at (Number.MAX_SAFE_INTEGER), up to three of its versions. */
export function toolVersion(node: MapNode, runes: number, shorten: (text: string, characters: number) => string): string {
  const uses = node.inUse ?? [];
  if (!uses.length) return "";
  if (runes === Number.MAX_SAFE_INTEGER) {
    const shown = uses.slice(0, 3).map((use) => use.version + (use.state === "missing" ? " ✕" : ""));
    const more = uses.length - shown.length;
    return shown.join(" · ") + (more > 0 ? " +" + more : "");
  }
  const suffix = uses.length > 1 ? " +" + (uses.length - 1) : "";
  return shorten(uses[0].version, Math.max(runes - suffix.length, 5)) + suffix;
}
