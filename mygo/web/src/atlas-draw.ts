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

// The drawing of the map of an environment, the same as the desktop's (mygo/ui/picture/atlas.go): the land with its
// contours, the rivers on it, the pools and islands around the nodes, and the nodes over them, in the colour roles of
// Material 3 Expressive.

import {
  appear,
  BAND_Z,
  CAPTION,
  CROWD_PILL_ABOVE,
  farthestFirst,
  foot,
  labelRunes,
  nameAt,
  NODE_SIZE,
  nodeName,
  PILL_ABOVE,
  PILL_PADDING,
  pillAt,
  place,
  streams,
  type AtlasFrame,
  type Stream,
} from "./atlas-model";
import { CROWD_SIZE, toolVersion } from "./atlas-crowd";
import type { Point, Size } from "./camera";
import { alpha, avatarColors, BLACK, css, mix, type Color } from "./color";
import { initial, initialScale, shorten, stableHash } from "./dom";
import { CORNER, type Painter, type Rect } from "./paint";
import { see, shore, type Water as RiverWater } from "./river";
import { banks, cracks, current, pool, ribbon, riverHues, strand, toward, wavefront, type Hues } from "./river-draw";
import type { MapNode, NodeState } from "./scene";
import { SHAPE, shapeOf } from "./shapes";

/** What the map writes, in the language of the page. */
export interface AtlasTexts {
  /** The names of the bands from the front: projects, versions and plugins. */
  bands: readonly string[];
  /** The name of the node of the versions that new shells use. */
  global: string;
}

/** The dashes of the dashed border of a missing version, as long as the gaps between them. */
const BORDER_DASH = 3.6;

const square = (at: Point, side: number): Rect => ({ x: at.x - side / 2, y: at.y - side / 2, w: side, h: side });

/** Draws the map into a picture of `size`. */
export function drawAtlas(painter: Painter, frame: AtlasFrame, size: Size, texts: AtlasTexts): void {
  const bounds = { x: 0, y: 0, w: size.w, h: size.h };
  const scene = new AtlasScene(painter, frame, texts);
  painter.clip(bounds, CORNER, () => {
    painter.fill(bounds, painter.cs.surfaceContainerLow);
    scene.draw();
  });
}

/** A river of a frame, as it is seen and coloured. */
interface Drawn {
  stream: Stream;
  water: RiverWater;
  hues: Hues;
}

class AtlasScene {
  /** The colour of the land of the map. */
  private readonly land: Color;
  private readonly runes: Map<string, number>;

  constructor(
    private readonly p: Painter,
    private readonly f: AtlasFrame,
    private readonly texts: AtlasTexts,
  ) {
    this.land = mix(p.cs.surfaceContainerLow, p.cs.primaryContainer, 0.24);
    this.runes = labelRunes(f.map, f.camera, f.text, texts.global);
  }

  draw(): void {
    this.ground();
    this.rivers();
    const nodes = farthestFirst(this.f.map, this.f.camera);
    for (const node of nodes) this.shore(node);
    // The farthest first, so that a node in front covers one behind it.
    for (const node of nodes) {
      if (node.id !== this.f.lit) this.node(node, this.runes.get(node.id)!);
    }
    // What is pointed at is over everything, with its whole name.
    const lit = nodes.find((node) => node.id === this.f.lit);
    if (lit) this.node(lit, Number.MAX_SAFE_INTEGER);
  }

  // The land, with the contour lines of a map, which rise towards the back, where the springs are, and the names of the
  // bands beside it where there is room.
  private ground(): void {
    const { cs, ctx } = this.p;
    const { camera } = this.f;
    const half = camera.halfWidth;
    const rings = [
      { z: 0, w: 1, d: 1 },
      { z: 0.14, w: 0.9, d: 0.86 },
      { z: 0.42, w: 0.72, d: 0.62 },
    ];
    rings.forEach((ring, i) => {
      const w = half * ring.w;
      const d = camera.halfDepth * ring.d;
      // The corners are round as the view starts: rx across, and rz deep, which shows as high as it is wide.
      const rx = 0.92 * Math.min(w, d * camera.sinP);
      const points = shore(camera, ring.z, w, d, rx, rx / camera.sinP);
      ctx.beginPath();
      points.forEach((point, k) => (k ? ctx.lineTo(point.x, point.y) : ctx.moveTo(point.x, point.y)));
      ctx.closePath();
      if (i === 0) {
        ctx.fillStyle = css(this.land);
        ctx.fill();
      }
      this.p.strokePath(mix(this.land, cs.outlineVariant, i ? 0.45 : 0.8), 1);
    });
    const size = CAPTION * this.f.text;
    this.texts.bands.forEach((text, layer) => {
      const z = camera.crowd ? camera.crowd.bands.get(layer) : BAND_Z[layer];
      if (z === undefined) return;
      const at = camera.at(-half, 0, z);
      const { w, h } = this.p.measure(text, size, 700);
      if (at.x - w - 10 >= 8) this.p.text(text, at.x - w - 8, at.y - h / 2, size, 700, cs.onSurfaceVariant);
    });
  }

  // The rivers: first those beside the lineage of the lit node, then those of it. In each group the rims and the beds,
  // the water over them, which merges where rivers meet, and the current.
  private rivers(): void {
    const drawn = streams(this.f).map((stream): Drawn => {
      let hues = riverHues(this.p.cs, this.land, stream.sdk);
      if (this.f.lit) {
        hues = stream.related ? { ...hues, rim: mix(this.land, this.p.cs.primary, 0.75) } : toward(hues, this.land, 0.72 * stream.fade);
      }
      if (stream.quiet) hues = toward(hues, this.land, 0.5);
      return { stream, water: see(stream.channel, this.f.camera), hues };
    });
    for (const group of [drawn.filter((d) => !d.stream.related), drawn.filter((d) => d.stream.related)]) {
      group.forEach((d) => this.bed(d));
      group.forEach((d) => this.fill(d));
      group.forEach((d) => this.ripples(d));
    }
  }

  // A colour of a river that is not of the lineage of the lit node, faded toward the ground as its nodes are.
  private faded(stream: Stream, color: Color): Color {
    return this.f.lit && !stream.related ? mix(color, this.land, 0.72 * stream.fade) : color;
  }

  // What lies under the water of a river: its rim, or the dry bed of a version that is missing, or the bed that an
  // installation fills.
  private bed({ stream, water, hues }: Drawn): void {
    const { cs } = this.p;
    const toned = (t: number) => this.faded(stream, mix(this.land, cs.tertiary, t));
    const wrong = (t: number) => this.faded(stream, mix(this.land, cs.error, t));
    switch (stream.link.state) {
      case "missing": {
        const dry = wrong(0.1);
        ribbon(this.p, water, 1, 0, () => dry);
        banks(this.p, water, 0, 1, 0, 5, 4, 1.3, wrong(0.75));
        cracks(this.p, water, wrong(0.45));
        break;
      }
      case "installing": {
        const coming = toned(0.14);
        ribbon(this.p, water, 1, 0, () => coming);
        banks(this.p, water, stream.front, 1, this.f.flow * 14, 3, 5, 1.1, toned(0.75));
        const rim = toned(0.55);
        ribbon(this.p, water, stream.front, 1.6, () => rim);
        break;
      }
      default:
        // A river that rests has no rim, which halves what it takes to draw.
        if (!stream.quiet) ribbon(this.p, water, stream.front, 1.6, (t) => mix(this.land, hues.rim, 0.55 + 0.45 * t));
    }
  }

  // The water of a river, which deepens on its way.
  private fill({ stream, water, hues }: Drawn): void {
    if (stream.link.state === "missing") return;
    const color = stream.link.state === "installing" ? this.faded(stream, mix(this.land, this.p.cs.tertiary, 0.34)) : hues.water;
    if (stream.quiet) {
      strand(this.p, water, stream.front, mix(this.land, color, 0.82));
      return;
    }
    ribbon(this.p, water, stream.front, 0, (t) => mix(this.land, color, 0.65 + 0.35 * t));
  }

  // The current of a river, and the front of the water of an installation.
  private ripples({ stream, water, hues }: Drawn): void {
    if (stream.link.state === "missing" || stream.front <= 0 || stream.quiet) return;
    const { cs } = this.p;
    const installing = stream.link.state === "installing";
    const light = installing ? mix(this.land, cs.surface, 0.7) : hues.light;
    const deep = installing ? this.faded(stream, cs.tertiary) : hues.deep;
    current(this.p, water, this.f.flow, stream.front, stream.channel.seed, light, deep);
    if (installing && stream.front < 1) wavefront(this.p, water, stream.front, this.f.flow, this.faded(stream, cs.tertiary));
  }

  // The ground around a node: the pool of a spring or of a version, the island of a project and the planted island of
  // the global versions.
  private shore(node: MapNode): void {
    const grown = appear(node.layer, this.f.reveal);
    if (grown <= 0) return;
    const { cs } = this.p;
    const { camera } = this.f;
    const look = this.f.looks.get(node.id)!;
    const tint = (color: Color) => mix(color, this.land, 0.65 * look.fade);
    const at = foot(node, camera.halfWidth, camera.crowd);
    const spread = (x: number, z: number, rx: number, rz: number, color: Color) => pool(this.p, camera, x, z, rx * grown, rz * grown, tint(color));
    const reeds = (x: number, z: number) => this.reeds(tint(mix(this.land, cs.tertiary, 0.75)), x, z, node.id);
    switch (node.kind) {
      case "plugin": {
        const hues = riverHues(cs, this.land, node.sdk ?? "");
        let water = mix(hues.water, hues.rim, 0.25);
        if (node.state === "missing") water = mix(this.land, cs.error, 0.18);
        if (node.state === "installing") water = mix(this.land, cs.tertiary, 0.3);
        if (camera.crowd) {
          spread(at.x, at.z - 0.02, 0.34, 0.22, water);
          break;
        }
        spread(at.x, at.z - 0.03, 0.5, 0.32, water);
        reeds(at.x - 0.46, at.z);
        break;
      }
      case "version": {
        let water = mix(riverHues(cs, this.land, node.sdk ?? "").water, this.land, 0.05);
        if (node.state === "missing") water = mix(this.land, cs.error, 0.2);
        if (node.state === "installing") water = mix(this.land, cs.tertiary, 0.3);
        spread(at.x, at.z, 0.55, 0.36, water);
        break;
      }
      case "project": {
        const size = camera.crowd ? 0.82 : 1;
        spread(at.x, at.z - 0.02, 0.62 * size, 0.42 * size, mix(this.land, cs.primaryContainer, 0.85));
        spread(at.x, at.z - 0.02, 0.5 * size, 0.32 * size, mix(this.land, cs.outlineVariant, 0.6));
        break;
      }
      default: {
        if (camera.crowd) {
          spread(at.x, at.z - 0.02, 0.56, 0.38, mix(this.land, cs.primary, 0.4));
          spread(at.x, at.z - 0.01, 0.46, 0.3, cs.surfaceContainerHighest);
          break;
        }
        // A planter in the middle of the water, with what grows in it.
        spread(at.x, at.z - 0.04, 0.98, 0.62, mix(this.land, cs.primary, 0.28));
        spread(at.x, at.z - 0.02, 0.84, 0.52, mix(this.land, cs.primary, 0.55));
        spread(at.x, at.z, 0.76, 0.46, cs.surfaceContainerHighest);
        const trees = [
          { x: -0.6, y: 0.16, z: 0.12, size: 0.62, shape: SHAPE.sunny, color: cs.tertiaryContainer },
          { x: 0.62, y: 0.14, z: 0.1, size: 0.52, shape: SHAPE.clover4, color: cs.tertiary },
        ];
        for (const tree of trees) {
          const spot = camera.at(at.x + tree.x, tree.y, at.z + tree.z);
          this.p.scaled(spot, grown, () => this.p.shape(this.p.res.outline(tree.shape), spot.x, spot.y, NODE_SIZE * tree.size, 0, tint(tree.color)));
        }
        reeds(at.x + 0.7, at.z - 0.18);
      }
    }
  }

  // The reeds at a place, which sway as the water flows.
  private reeds(color: Color, x: number, z: number, seed: string): void {
    const { camera } = this.f;
    const h = stableHash(seed) % 17;
    const base = camera.at(x, 0, z);
    const stems = Array.from({ length: 5 }, (_, i): [Point, Point] => {
      const off = (i - 2) * 0.055;
      const sway = Math.sin(this.f.flow * 1.4 + i + h) * 0.025;
      return [{ x: base.x + off * camera.scale, y: base.y }, camera.at(x + off * 1.7 + sway, 0.2 + 0.05 * ((h + i * 3) % 4), z)];
    });
    this.p.bars(stems, 1.2, color);
  }

  // A node: its shape, with its name under it, or for a version its pill. It grows as it appears and as it is pointed at.
  private node(node: MapNode, runes: number): void {
    const grown = appear(node.layer, this.f.reveal);
    if (grown <= 0) return;
    const look = this.f.looks.get(node.id)!;
    const at = place(this.f.camera, node);
    const tint = (color: Color) => alpha(color, (1 - 0.6 * look.fade) * Math.min(grown, 1));
    // The nodes of a crowded map only fade in, as on the desktop.
    this.p.scaled(at, (1 + 0.18 * look.grow) * (this.f.camera.crowd ? 1 : grown), () => {
      if (node.kind === "version") this.version(node, at, runes, tint);
      else this.shape(node, at, runes, tint);
    });
  }

  private shape(node: MapNode, at: Point, runes: number, tint: (color: Color) => Color): void {
    const { cs } = this.p;
    const size = NODE_SIZE;
    const shadow = (side: number, radius: number, opacity: number) => this.p.shadow(square(at, side), radius, 0, 2, 6, tint(alpha(BLACK, opacity)));
    switch (node.kind) {
      case "global":
        shadow(size * 0.9, size * 0.45, 0.16);
        this.p.shape(this.p.res.outline(SHAPE.cookie9), at.x, at.y, size * 1.3, 0, tint(cs.primary));
        this.p.icon("#i-public-fill", at.x, at.y, size * 0.66, tint(cs.onPrimary));
        break;
      case "project":
        shadow(size, size * 0.3, 0.16);
        this.p.fill(square(at, size), tint(cs.primaryContainer), size * 0.3);
        this.p.icon("#i-folder-code-fill", at.x, at.y, size * 0.62, tint(cs.onPrimaryContainer));
        if (node.state === "missing") {
          const badge = { x: at.x + size * 0.45, y: at.y - size * 0.45 };
          this.p.fill(square(badge, 15), tint(cs.error), 7.5);
          this.p.icon("#i-warning-fill", badge.x, badge.y, 11, tint(cs.onError));
        }
        break;
      default: {
        if (this.f.camera.crowd) {
          this.tool(node, at, runes, tint);
          return;
        }
        const name = node.sdk ?? node.label ?? "";
        let { background, foreground } = avatarColors(cs, name);
        if (node.state === "missing") [background, foreground] = [cs.errorContainer, cs.onErrorContainer];
        shadow(size * 0.8, size * 0.4, 0.14);
        this.p.shape(this.p.res.outline(shapeOf(name)), at.x, at.y, size, 0, tint(background));
        this.p.label(initial(name), at.x, at.y, size * initialScale(name), 800, tint(foreground));
      }
    }
    if (this.f.ring === node.id) this.p.stroke(square(at, size * 1.45), cs.secondary, size * 0.5, 3);
    this.caption(shorten(nodeName(node, this.texts.global), runes), at.x, at.y + size * 0.62 + 8 * this.f.text, tint);
  }

  // A pill with the name of a version.
  private version(node: MapNode, at: Point, runes: number, tint: (color: Color) => Color): void {
    const box = this.pill(node.state, shorten(node.label ?? "", runes), at, tint);
    if (this.f.ring === node.id) this.p.stroke({ x: box.x - 4, y: box.y - 4, w: box.w + 8, h: box.h + 8 }, this.p.cs.secondary, box.h / 2 + 4, 3);
  }

  // A plugin of a crowded map: its shape, with its name under it, and under that the pill of the version that it shows.
  private tool(node: MapNode, at: Point, runes: number, tint: (color: Color) => Color): void {
    const { cs } = this.p;
    const name = node.sdk ?? node.label ?? "";
    let { background, foreground } = avatarColors(cs, name);
    if (node.state === "missing" && !node.inUse?.length) [background, foreground] = [cs.errorContainer, cs.onErrorContainer];
    this.p.shape(this.p.res.outline(shapeOf(name)), at.x, at.y, CROWD_SIZE, 0, tint(background));
    this.p.label(initial(name), at.x, at.y, CROWD_SIZE * initialScale(name), 800, tint(foreground));
    if (this.f.ring === node.id) this.p.stroke(square(at, CROWD_SIZE * 1.5), cs.secondary, CROWD_SIZE * 0.5, 3);
    const under = nameAt(at, this.f.text);
    this.caption(shorten(nodeName(node, this.texts.global), runes), under.x, under.y, tint);
    const version = toolVersion(node, runes, shorten);
    if (version) this.pill(node.state, version, pillAt(at, this.f.text), tint);
  }

  // A pill with `text` in the colours of a state; it returns where it is. A crowded map gives its pills no shadow.
  private pill(state: NodeState, text: string, at: Point, tint: (color: Color) => Color): Rect {
    const { cs } = this.p;
    let [background, foreground] = [cs.secondaryContainer, cs.onSecondaryContainer];
    if (state === "missing") [background, foreground] = [cs.errorContainer, cs.onErrorContainer];
    if (state === "installing") [background, foreground] = [cs.tertiaryContainer, cs.onTertiaryContainer];
    const size = CAPTION * this.f.text;
    const { w, h } = this.p.measure(text, size, 700);
    const above = this.f.camera.crowd ? CROWD_PILL_ABOVE : PILL_ABOVE;
    const box = { x: at.x - (w + PILL_PADDING) / 2, y: at.y - h / 2 - above, w: w + PILL_PADDING, h: h + 2 * above };
    if (!this.f.camera.crowd) this.p.shadow(box, box.h / 2, 0, 1, 4, tint(alpha(BLACK, 0.14)));
    this.p.fill(box, tint(background), box.h / 2);
    if (state === "missing") {
      this.p.stroke(box, tint(cs.error), box.h / 2, 1.2, [BORDER_DASH, BORDER_DASH]);
    } else if (state === "installing") {
      // The wavy progress indicator of Material 3 Expressive, turning on a disc at the corner.
      const corner = { x: box.x + box.w - 1, y: box.y + 1 };
      this.p.fill(square(corner, 18), tint(cs.tertiary), 9);
      this.wavyArc(corner, 4.8, 0.9, this.f.flow * 5, 4.6, 1.8, tint(cs.onTertiary));
    }
    this.p.label(text, at.x, at.y, size, 700, tint(foreground));
    return box;
  }

  // An arc of a circle of `radius` around `center`, sweeping from `start` by `sweep` radians, with a wave of the
  // amplitude across it.
  private wavyArc(center: Point, radius: number, amplitude: number, start: number, sweep: number, width: number, color: Color): void {
    const steps = 16;
    const points = Array.from({ length: steps + 1 }, (_, i) => {
      const angle = start + (sweep * i) / steps;
      const r = radius + amplitude * Math.sin(angle * 7);
      return { x: center.x + r * Math.cos(angle), y: center.y + r * Math.sin(angle) };
    });
    this.p.bars(points.slice(1).map((next, i): [Point, Point] => [points[i], next]), width, color);
  }

  // The name under a node, on a ground that keeps it readable over what is behind it.
  private caption(text: string, x: number, y: number, tint: (color: Color) => Color): void {
    const size = CAPTION * this.f.text;
    const { w, h } = this.p.measure(text, size, 600);
    this.p.fill({ x: x - w / 2 - 4, y: y - h / 2, w: w + 8, h }, tint(alpha(this.p.cs.surface, 0.84)), h / 2);
    this.p.text(text, x - w / 2, y - h / 2, size, 600, tint(this.p.cs.onSurface));
  }
}
