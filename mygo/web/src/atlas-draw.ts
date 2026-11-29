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

// The drawing of the map of an environment, the same as the desktop's (mygo/ui/picture/atlas.go).

import {
  farthestFirst,
  CAPTION,
  labelRunes,
  NODE_SIZE,
  nodeName,
  PILL_PADDING,
  place,
  PLANE_CORNER,
  PLANE_HALF_D,
  PLANE_HALF_W,
  planeY,
  shorten,
  type AtlasFrame,
} from "./atlas-model";
import type { Point, Size } from "./camera";
import { alpha, avatarColors, BLACK, type Color } from "./color";
import { CORNER } from "./conveyor-draw";
import { initial } from "./dom";
import type { Painter, Rect } from "./paint";
import type { MapLink, MapNode } from "./scene";
import { SHAPE, shapeOf } from "./shapes";

/** What the map writes, in the language of the page. */
export interface AtlasTexts {
  /** The names of the planes from the top: projects, versions and plugins. */
  planes: readonly string[];
  /** The name of the node of the versions that new shells use. */
  global: string;
}

/** The dashes of a dashed border, as long as the gaps between them. */
const BORDER_DASH = 3;

const square = (at: Point, side: number): Rect => ({ x: at.x - side / 2, y: at.y - side / 2, w: side, h: side });

/** Draws the map into a picture of `size`. */
export function drawAtlas(painter: Painter, frame: AtlasFrame, size: Size, texts: AtlasTexts): void {
  const bounds = { x: 0, y: 0, w: size.w, h: size.h };
  const scene = new AtlasScene(painter, frame, texts);
  painter.clip(bounds, CORNER, () => {
    painter.fill(bounds, painter.cs.surfaceContainerLow);
    const byId = new Map(frame.map.nodes.map((node) => [node.id, node]));
    // From the bottom plane up: each plane, the links that rise from its nodes to the plane over it, and its nodes over them.
    for (let layer = 2; layer >= 0; layer--) {
      scene.plane(layer);
      for (const link of frame.map.links) {
        const from = byId.get(link.from);
        const to = byId.get(link.to);
        if (from && to && to.layer === layer && from.layer === layer - 1) scene.link(from, to, link);
      }
      // The farthest first, so that a node of a row in front covers one behind it.
      for (const node of farthestFirst(frame.map, frame.camera, layer)) {
        if (node.id !== frame.lit) scene.node(node, scene.runes.get(node.id)!);
      }
    }
    // What is pointed at is over everything, with its whole name.
    const lit = byId.get(frame.lit);
    if (lit) scene.node(lit, Number.MAX_SAFE_INTEGER);
  });
}

class AtlasScene {
  readonly runes: Map<string, number>;
  /** How far the marching dashes and the spinner of what installs have gone, from 0 to 1. */
  private readonly phase: number;

  constructor(
    private readonly p: Painter,
    private readonly frame: AtlasFrame,
    private readonly texts: AtlasTexts,
  ) {
    this.runes = labelRunes(frame.map, frame.camera, frame.text, texts.global);
    this.phase = frame.still ? 0 : (frame.now % 1000) / 1000;
  }

  /** The plane of a layer, with its name beside its leftmost corner where there is room for it. */
  plane(layer: number): void {
    const { cs } = this.p;
    const camera = this.frame.camera;
    const y = planeY(layer);
    const corners = [
      camera.at(-PLANE_HALF_W, y, PLANE_HALF_D),
      camera.at(PLANE_HALF_W, y, PLANE_HALF_D),
      camera.at(PLANE_HALF_W, y, -PLANE_HALF_D),
      camera.at(-PLANE_HALF_W, y, -PLANE_HALF_D),
    ];
    const fill = [alpha(cs.primaryContainer, 0.4), alpha(cs.surfaceContainerHighest, 0.55), alpha(cs.secondaryContainer, 0.24)][layer];
    // A rounded rectangle laid on the plane.
    this.p.onFace(camera, [-PLANE_HALF_W, y, PLANE_HALF_D], [1, 0, 0], [0, 0, -1], () => {
      const rect = { x: 0, y: 0, w: 200 * PLANE_HALF_W, h: 200 * PLANE_HALF_D };
      this.p.fill(rect, fill, 100 * PLANE_CORNER);
      this.p.stroke(rect, cs.outlineVariant, 100 * PLANE_CORNER, 100 / camera.scale);
    });
    const left = corners.reduce((a, b) => (b.x < a.x ? b : a));
    const size = CAPTION * this.frame.text;
    const { w, h } = this.p.measure(this.texts.planes[layer], size, 700);
    if (left.x - w - 10 >= 8) this.p.text(this.texts.planes[layer], left.x - w - 6, left.y - h / 2, size, 700, cs.onSurfaceVariant);
  }

  link(from: MapNode, to: MapNode, link: MapLink): void {
    const { cs, ctx } = this.p;
    const { camera, lit, lineage, looks } = this.frame;
    const a = place(camera, from);
    const b = place(camera, to);
    let color = alpha(cs.outline, 0.5);
    let width = 1.4;
    if (link.state === "missing") color = alpha(cs.error, 0.8);
    if (link.state === "installing") [color, width] = [cs.tertiary, 2];
    if (lit) {
      if (lineage.has(link.from) && lineage.has(link.to)) {
        width = 2.8;
        if (link.state === "ready") color = cs.primary;
      } else {
        color = alpha(color, 1 - 0.7 * Math.max(looks.get(link.from)!.fade, looks.get(link.to)!.fade));
      }
    }
    const middle = (b.y - a.y) / 2;
    ctx.beginPath();
    ctx.moveTo(a.x, a.y);
    ctx.bezierCurveTo(a.x, a.y + middle, b.x, b.y - middle, b.x, b.y);
    if (link.state === "missing") this.p.strokePath(color, width, [5, 4]);
    else if (link.state === "installing") this.p.strokePath(color, width, [7, 5], -this.phase * 12);
    else this.p.strokePath(color, width);
  }

  /** A node: its shape, with its name under it, or for a version its pill. */
  node(node: MapNode, runes: number): void {
    const { cs } = this.p;
    const look = this.frame.looks.get(node.id)!;
    const at = place(this.frame.camera, node);
    const size = NODE_SIZE * (1 + 0.18 * look.grow);
    const tint = (color: Color) => alpha(color, 1 - 0.6 * look.fade);
    const shadow = (side: number, radius: number, opacity: number) => this.p.shadow(square(at, side), radius, 0, 2, 6, tint(alpha(BLACK, opacity)));
    switch (node.kind) {
      case "global":
        shadow(size * 0.9, size * 0.45, 0.16);
        this.p.shape(this.p.res.outline(SHAPE.cookie9), at.x, at.y, size * 1.15, 0, tint(cs.primary));
        this.p.icon("#i-public-fill", at.x, at.y, size * 0.6, tint(cs.onPrimary));
        break;
      case "project": {
        shadow(size, size * 0.3, 0.16);
        this.p.fill(square(at, size), tint(cs.primaryContainer), size * 0.3);
        this.p.icon("#i-folder-code-fill", at.x, at.y, size * 0.62, tint(cs.onPrimaryContainer));
        if (node.state === "missing") {
          const badge = { x: at.x + size * 0.45, y: at.y - size * 0.45 };
          this.p.fill(square(badge, 15), tint(cs.error), 7.5);
          this.p.icon("#i-warning-fill", badge.x, badge.y, 11, tint(cs.onError));
        }
        break;
      }
      case "version":
        this.version(node, at, size, runes, tint);
        return;
      default: {
        const name = node.sdk ?? node.label ?? "";
        let { background, foreground } = avatarColors(cs, name);
        if (node.state === "missing") [background, foreground] = [cs.errorContainer, cs.onErrorContainer];
        shadow(size * 0.8, size * 0.4, 0.14);
        this.p.shape(this.p.res.outline(shapeOf(name)), at.x, at.y, size, 0, tint(background));
        this.p.label(initial(name), at.x, at.y, size * 0.42, 800, tint(foreground));
      }
    }
    if (this.frame.ring === node.id) this.p.stroke(square(at, size * 1.4), cs.secondary, size * 0.5, 3);
    this.caption(shorten(nodeName(node, this.texts.global), runes), at.x, at.y + size * 0.62 + 8 * this.frame.text, tint);
  }

  /** A pill with the name of a version. */
  private version(node: MapNode, at: Point, size: number, runes: number, tint: (color: Color) => Color): void {
    const { cs, ctx } = this.p;
    let [background, foreground] = [cs.secondaryContainer, cs.onSecondaryContainer];
    if (node.state === "missing") [background, foreground] = [cs.errorContainer, cs.onErrorContainer];
    if (node.state === "installing") [background, foreground] = [cs.tertiaryContainer, cs.onTertiaryContainer];
    const text = shorten(node.label ?? "", runes);
    const textSize = (CAPTION * this.frame.text * size) / NODE_SIZE;
    const { w, h } = this.p.measure(text, textSize, 700);
    const box = { x: at.x - (w + PILL_PADDING) / 2, y: at.y - h / 2 - 4, w: w + PILL_PADDING, h: h + 8 };
    this.p.shadow(box, box.h / 2, 0, 1, 4, tint(alpha(BLACK, 0.14)));
    this.p.fill(box, tint(background), box.h / 2);
    if (node.state === "missing") {
      this.p.stroke(box, tint(cs.error), box.h / 2, 1.2, [BORDER_DASH * 1.2, BORDER_DASH * 1.2]);
    } else if (node.state === "installing") {
      // A spinner on a disc at the corner.
      const corner = { x: box.x + box.w - 2, y: box.y + 2 };
      this.p.fill(square(corner, 16), tint(cs.tertiary), 8);
      ctx.beginPath();
      ctx.arc(corner.x, corner.y, 4.5, 0, Math.PI * 2);
      this.p.strokePath(tint(cs.onTertiary), 2, [19, 9.3], -this.phase * 28.3);
    }
    if (this.frame.ring === node.id) this.p.stroke({ x: box.x - 4, y: box.y - 4, w: box.w + 8, h: box.h + 8 }, cs.secondary, box.h / 2 + 4, 3);
    this.p.label(text, at.x, at.y, textSize, 700, tint(foreground));
  }

  /** The name under a node, on a ground that keeps it readable over what is behind it. */
  private caption(text: string, x: number, y: number, tint: (color: Color) => Color): void {
    const size = CAPTION * this.frame.text;
    const { w, h } = this.p.measure(text, size, 600);
    this.p.fill({ x: x - w / 2 - 4, y: y - h / 2, w: w + 8, h }, tint(alpha(this.p.cs.surface, 0.8)), h / 2);
    this.p.text(text, x - w / 2, y - h / 2, size, 600, tint(this.p.cs.onSurface));
  }
}
