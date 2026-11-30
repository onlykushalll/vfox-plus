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

// <vfox-atlas>: the map of an environment, a watershed whose water flows as the map appears, while it is watched and
// during installations. It turns when it is dragged, lights what a node is linked to while the pointer or the keyboard is
// on it, and opens what is pressed (it says what with the event vfox-open). The arrows move between the nodes, and Enter
// or Space opens the one that the keyboard is on. A crowded map merges its versions into its plugins and grows as tall as
// its rows need (atlas-crowd.ts).

import type { Arrangement } from "./atlas-crowd";
import { drawAtlas, type AtlasTexts } from "./atlas-draw";
import {
  atlasFrame,
  FLOW_RATE,
  layOut,
  move,
  newAtlasState,
  nodeAt,
  PITCH,
  PITCH_HIGH,
  PITCH_LOW,
  selection,
  YAW_RANGE,
  type AtlasFrame,
  type Direction,
} from "./atlas-model";
import type { Size } from "./camera";
import { t, type Lang } from "./i18n";
import type { Painter } from "./paint";
import { Picture } from "./picture";
import { mapSays, nodeSays, type MapNode, type SceneMap } from "./scene";

const texts = (): AtlasTexts => ({ bands: [t("mapProjects"), t("mapVersions"), t("mapPlugins")], global: t("mapGlobal") });

const ARROWS: Record<string, Direction> = { ArrowLeft: "left", ArrowRight: "right", ArrowUp: "up", ArrowDown: "down" };

export class AtlasPicture extends Picture {
  private shown: SceneMap = { nodes: [], links: [] };
  /** The map as the picture shows it at a width and a size of text, which is worked out once for them. */
  private laid: { source: SceneMap; width: number; text: number; map: SceneMap; crowd: Arrangement | null } | null = null;
  private memory = newAtlasState();
  /** What the picture drew last, which the pointer points at. */
  private drawnFrame: AtlasFrame | null = null;
  private spoken: Lang | null = null;
  // What the keyboard moved to is said aloud.
  private readonly announcement = Object.assign(document.createElement("span"), { className: "sr-only" });

  constructor() {
    super({ yaw: YAW_RANGE, low: PITCH_LOW, high: PITCH_HIGH }, PITCH);
    this.announcement.setAttribute("aria-live", "polite");
    this.addEventListener("focus", () => this.describe());
    this.addEventListener("blur", () => this.describe());
    // A press hands the choice of the lit node back to the pointer.
    this.addEventListener("pointerdown", () => (this.memory.byKeys = false));
  }

  /** What the map shows. */
  set map(map: SceneMap) {
    if (map === this.shown) return;
    this.shown = map;
    this.memory.selected = selection(map, this.memory.selected);
    this.describe();
    this.invalidate();
  }

  /** The language that the picture speaks. */
  set language(language: Lang) {
    if (language === this.spoken) return;
    this.spoken = language;
    this.describe();
    this.invalidate();
  }

  override connectedCallback(): void {
    // The arrows move on the map, which a screen reader passes to the page in an application.
    this.setAttribute("role", "application");
    this.tabIndex = 0;
    if (this.announcement.parentElement !== this) this.append(this.announcement);
    this.describe();
    super.connectedCallback();
  }

  /** The water flows at its own rate. */
  protected override get interval(): number {
    return 1000 / FLOW_RATE;
  }

  protected override reset(): void {
    super.reset();
    this.laid = null;
    this.memory = { ...newAtlasState(), selected: selection(this.shown, "") };
    this.drawnFrame = null;
    this.announcement.textContent = "";
  }

  protected draw(painter: Painter, now: number, size: Size): boolean {
    if (this.laid?.source !== this.shown || this.laid.width !== size.w || this.laid.text !== this.textSize) {
      this.laid = { source: this.shown, width: size.w, text: this.textSize, ...layOut(this.shown, size.w, this.textSize) };
    }
    const { map, crowd } = this.laid;
    // A crowded map is as tall as its rows need; its new size draws it again.
    const height = crowd ? Math.round(crowd.height) + "px" : "";
    if (this.style.height !== height) this.style.height = height;
    this.memory.selected = selection(map, this.memory.selected);
    this.memory.focused = this === document.activeElement;
    this.memory.focusVisible = this.focusShown;
    Object.assign(this.memory, this.view(now));
    const frame = atlasFrame(map, this.memory, this.motions, now, {
      size,
      yaw: this.memory.yaw,
      pitch: this.memory.pitch,
      text: this.textSize,
      still: this.still,
      crowd,
    });
    this.drawnFrame = frame;
    drawAtlas(painter, frame, size, texts());
    this.style.cursor = this.turn.dragging ? "grabbing" : this.memory.hovered && !this.turn.pressed ? "pointer" : "";
    return frame.flowing;
  }

  protected override hover(at: { x: number; y: number } | null): void {
    const over = at !== null;
    const hovered = at ? this.under(at) : "";
    if (over === this.memory.over && hovered === this.memory.hovered) return;
    this.memory.over = over;
    this.memory.hovered = hovered;
    this.invalidate();
  }

  protected activate(at: { x: number; y: number } | null): void {
    const id = at ? this.under(at) : this.memory.selected;
    const node = this.node(id);
    if (node) this.dispatchEvent(new CustomEvent<MapNode>("vfox-open", { detail: node }));
  }

  protected override onKey(event: KeyboardEvent): void {
    const direction = ARROWS[event.key];
    if (!direction || event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) {
      super.onKey(event);
      return;
    }
    event.preventDefault();
    const map = this.drawnMap();
    this.memory.selected = move(map, selection(map, this.memory.selected), direction, this.laid?.crowd);
    this.memory.byKeys = true;
    const node = this.node(this.memory.selected);
    this.announcement.textContent = node ? nodeSays(node) : "";
    this.describe();
    this.invalidate();
  }

  /** The map as the picture drew it last, merged where it was crowded, or as it is before. */
  private drawnMap(): SceneMap {
    return this.drawnFrame?.map ?? this.shown;
  }

  private node(id: string): MapNode | undefined {
    return this.drawnMap().nodes.find((node) => node.id === id);
  }

  private under(at: { x: number; y: number }): string {
    const frame = this.drawnFrame;
    return frame ? nodeAt(frame.map, { camera: frame.camera, text: frame.text, global: t("mapGlobal") }, at.x, at.y) : "";
  }

  private describe(): void {
    const node = this === document.activeElement ? this.node(selection(this.drawnMap(), this.memory.selected)) : undefined;
    this.setAttribute("aria-label", mapSays(this.shown) + (node ? ", " + nodeSays(node) : ""));
  }
}

customElements.define("vfox-atlas", AtlasPicture);
