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

// An element of a picture of the overview: a canvas that it draws as large as it is, in the colours of the page, and
// turns as it is dragged. It draws again only while something moves: at the rate of the screen while a spring does, and
// about thirty times a second, or as its picture says, for what goes on by itself, such as an installation. While the
// page is not shown, or the system asks for less motion, it holds still, and while the document is hidden it keeps no
// pixels.

import type { Size } from "./camera";
import { readPalette, type Palette } from "./color";
import { Painter, type IconShape, type Resources } from "./paint";
import { parseOutline, type Cubic } from "./shapes";
import { Motions, SPRINGS } from "./spring";
import { onThemeChange } from "./theme";
import { CLICK_SLOP, Turn, type TurnLimits } from "./turn";

/** The monospaced family of the text of the page, as the style sheet has it. */
const MONO = "ui-monospace,SFMono-Regular,Menlo,Consolas,monospace";
/** The most that the text of a picture grows with that of the system: beyond it, names meet one another. */
const TEXT_LIMIT = 1.3;
/** The most pixels of the screen that a pixel of a picture is drawn with. */
const DENSITY_LIMIT = 2;

const outlines = new Map<number, Cubic[]>();
const icons = new Map<string, IconShape | null>();

/** The shapes, icons and font of the page. */
function pageResources(): Resources {
  return {
    font: getComputedStyle(document.body).fontFamily,
    mono: MONO,
    outline(index) {
      let outline = outlines.get(index);
      if (!outline) {
        outline = parseOutline(document.querySelector(`#av-shape-${index} path`)?.getAttribute("d") ?? "");
        outlines.set(index, outline);
      }
      return outline;
    },
    icon(name) {
      let icon = icons.get(name);
      if (icon === undefined) {
        const symbol = document.querySelector(name);
        const box = symbol?.getAttribute("viewBox")?.split(/\s+/).map(Number);
        const path = [...(symbol?.querySelectorAll("path") ?? [])].map((p) => p.getAttribute("d")).join(" ");
        icon = box?.length === 4 && path ? { path: new Path2D(path), box: box as [number, number, number, number] } : null;
        icons.set(name, icon);
      }
      return icon;
    },
  };
}

export abstract class Picture extends HTMLElement {
  /** The springs of what the picture shows. */
  protected readonly motions = new Motions(() => this.still);
  protected readonly turn: Turn;
  private readonly canvas = document.createElement("canvas");
  private size: Size = { w: 0, h: 0 };
  /** Whether any of the picture is in the window. */
  private seen = true;
  private frame = 0;
  private timer = 0;
  /** When the next frame of what goes on by itself is due, in milliseconds. */
  private due = 0;
  private palette: Palette | null = null;
  private resources: Resources | null = null;
  private textScale = 1;
  private stops: (() => void)[] = [];
  private readonly reduced = window.matchMedia("(prefers-reduced-motion: reduce)");

  constructor(limits: TurnLimits, restPitch = 0) {
    super();
    this.turn = new Turn(limits, restPitch);
    this.canvas.setAttribute("aria-hidden", "true");
    this.addEventListener("pointerdown", this.onDown);
    this.addEventListener("pointermove", this.onMove);
    this.addEventListener("pointerup", this.onUp);
    this.addEventListener("pointercancel", this.onCancel);
    this.addEventListener("lostpointercapture", this.onCancel);
    this.addEventListener("pointerleave", () => this.hover(null));
    this.addEventListener("click", this.onClick);
    this.addEventListener("keydown", (event) => this.onKey(event));
    this.addEventListener("keyup", (event) => this.onKeyUp(event));
    this.addEventListener("focus", () => this.invalidate());
    this.addEventListener("blur", () => this.invalidate());
  }

  /** Whether nothing moves: the system asks for less motion. */
  get still(): boolean {
    return this.reduced.matches;
  }

  /** The frames of what goes on by itself, in milliseconds apart: about thirty a second. */
  protected get interval(): number {
    return 1000 / 30;
  }

  protected get textSize(): number {
    return this.textScale;
  }

  /** Whether the keyboard focus shows on the picture. */
  protected get focusShown(): boolean {
    try {
      return this.matches(":focus-visible");
    } catch {
      return this === document.activeElement;
    }
  }

  connectedCallback(): void {
    if (this.canvas.parentElement !== this) this.prepend(this.canvas);
    const resize = new ResizeObserver((entries) => this.resize(entries[entries.length - 1].contentRect));
    resize.observe(this);
    const intersection = new IntersectionObserver((entries) => {
      this.seen = entries[entries.length - 1].isIntersecting;
      if (this.seen) this.invalidate();
    });
    intersection.observe(this);
    const visibility = () => (document.hidden ? this.release() : this.invalidate());
    document.addEventListener("visibilitychange", visibility);
    const motion = () => this.invalidate();
    this.reduced.addEventListener?.("change", motion);
    // A screen of another density, such as after a move to another monitor, asks for other pixels.
    let density: MediaQueryList | null = null;
    const watchDensity = () => {
      density?.removeEventListener?.("change", watchDensity);
      density = window.matchMedia(`(resolution: ${window.devicePixelRatio}dppx)`);
      density.addEventListener?.("change", watchDensity);
      this.invalidate();
    };
    watchDensity();
    this.stops = [
      () => resize.disconnect(),
      () => intersection.disconnect(),
      () => document.removeEventListener("visibilitychange", visibility),
      () => this.reduced.removeEventListener?.("change", motion),
      () => density?.removeEventListener?.("change", watchDensity),
      onThemeChange(() => this.restyle()),
    ];
    this.restyle();
  }

  disconnectedCallback(): void {
    for (const stop of this.stops) stop();
    this.stops = [];
    this.release();
    this.reset();
  }

  /** Draws the picture at the next frame of the screen. */
  invalidate(): void {
    window.clearTimeout(this.timer);
    this.timer = 0;
    cancelAnimationFrame(this.frame);
    this.frame = this.isConnected ? requestAnimationFrame(this.tick) : 0;
  }

  /** Forgets what the picture did, as the page leaves it. */
  protected reset(): void {
    this.motions.clear();
    this.turn.reset();
  }

  /** Paints the picture at `now`, in milliseconds. Returns whether it goes on moving by itself. */
  protected abstract draw(painter: Painter, now: number, size: Size): boolean;

  /** What a click or a key press of assistive technology opens, `at` the point of the picture that a pointer clicked. */
  protected abstract activate(at: { x: number; y: number } | null): void;

  /** The pointer is over the point of the picture, or has left it (null). */
  protected hover(_at: { x: number; y: number } | null): void {}

  protected onKey(event: KeyboardEvent): void {
    if (event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      if (event.key === "Enter" && !event.repeat) this.activate(null);
    }
  }

  protected onKeyUp(event: KeyboardEvent): void {
    if (event.key === " " && !(event.altKey || event.ctrlKey || event.metaKey || event.shiftKey)) {
      event.preventDefault();
      this.activate(null);
    }
  }

  /** The yaw and the pitch to draw: those under the pointer while it drags, and else on their way on the spring. */
  protected view(now: number): { yaw: number; pitch: number } {
    const value = (key: "yaw" | "pitch") =>
      this.turn.dragging ? this.motions.jump(key, this.turn[key], now) : this.motions.to(key, this.turn[key], SPRINGS.defaultSpatial, now);
    return { yaw: value("yaw"), pitch: value("pitch") };
  }

  /** The point of the picture of an event of the pointer. */
  protected point(event: MouseEvent): { x: number; y: number } {
    const box = this.getBoundingClientRect();
    return { x: event.clientX - box.left, y: event.clientY - box.top };
  }

  private onDown = (event: PointerEvent): void => {
    if (!event.isPrimary) {
      // A second finger pinches the page, which the first one was not turning it for.
      this.turn.cancel();
      this.invalidate();
      return;
    }
    if (event.button !== 0) return;
    const at = this.point(event);
    this.turn.start(at.x, at.y, event.timeStamp, event.pointerType === "touch");
    try {
      this.setPointerCapture(event.pointerId);
    } catch {
      /* a pointer that is gone */
    }
    this.hover(at);
    this.invalidate();
  };

  private onMove = (event: PointerEvent): void => {
    if (!event.isPrimary) return;
    const at = this.point(event);
    if (this.turn.pressed) {
      this.turn.move(at.x, at.y, event.timeStamp);
      this.invalidate();
    }
    this.hover(at);
  };

  private onUp = (event: PointerEvent): void => {
    if (!event.isPrimary) return;
    this.turn.end(event.timeStamp);
    if (event.pointerType !== "mouse") this.hover(null);
    this.invalidate();
  };

  private onCancel = (event: PointerEvent): void => {
    if (!event.isPrimary || !this.turn.pressed) return;
    this.turn.cancel();
    this.hover(null);
    this.invalidate();
  };

  private onClick = (event: MouseEvent): void => {
    // A click of assistive technology or of a key points at nothing; a press that turned the picture opens nothing.
    if (event.detail === 0) this.activate(null);
    else if (this.turn.moved <= CLICK_SLOP) this.activate(this.point(event));
  };

  private resize(box: DOMRectReadOnly): void {
    const size = { w: box.width, h: box.height };
    const shown = size.w > 0 && size.h > 0;
    this.size = size;
    if (shown) {
      this.restyle();
    } else {
      this.release();
      this.reset();
    }
  }

  // The colours, the font and the size of the text of the page are read once, until the page changes them.
  private restyle(): void {
    this.palette = null;
    this.resources = null;
    this.invalidate();
  }

  private release(): void {
    cancelAnimationFrame(this.frame);
    window.clearTimeout(this.timer);
    this.frame = 0;
    this.timer = 0;
    this.canvas.width = 0;
    this.canvas.height = 0;
  }

  private tick = (): void => {
    this.frame = 0;
    const { w, h } = this.size;
    if (!this.isConnected || document.hidden || w <= 0 || h <= 0) return;
    const density = Math.min(window.devicePixelRatio || 1, DENSITY_LIMIT);
    const width = Math.round(w * density);
    const height = Math.round(h * density);
    if (this.canvas.width !== width || this.canvas.height !== height) {
      this.canvas.width = width;
      this.canvas.height = height;
    }
    const ctx = this.canvas.getContext("2d");
    if (!ctx) return;
    if (!this.palette) {
      const style = getComputedStyle(document.documentElement);
      this.palette = readPalette((property) => style.getPropertyValue(property));
      this.textScale = Math.min(Math.max((parseFloat(style.fontSize) || 16) / 16, 1), TEXT_LIMIT);
      this.resources = pageResources();
    }
    ctx.setTransform(density, 0, 0, density, 0, 0);
    ctx.clearRect(0, 0, w, h);
    const now = performance.now();
    // A frame near the time that it was due keeps the pace of those after it, so that a screen whose frames come a
    // little before or after it draws at the rate on average; another, such as one of a spring, sets the pace anew.
    this.due = Math.abs(now - this.due) < this.interval / 2 ? this.due + this.interval : now + this.interval;
    this.motions.begin();
    const goesOn = this.draw(new Painter(ctx, this.palette, this.resources!, density), now, this.size);
    this.schedule(goesOn);
  };

  private schedule(goesOn: boolean): void {
    if (this.motions.moving()) this.invalidate();
    else if (goesOn && !this.still && this.seen) this.wait();
  }

  // Draws the next frame of what goes on by itself, once its time has come: no frames are asked for before.
  private wait(): void {
    window.clearTimeout(this.timer);
    this.timer = window.setTimeout(
      () => {
        this.timer = 0;
        if (this.frame) return;
        this.frame = requestAnimationFrame(() => {
          this.frame = 0;
          // A screen that draws more often than a picture does waits on.
          if (performance.now() < this.due - 4) this.wait();
          else this.tick();
        });
      },
      // A little before its time, for the next frame of the screen to be the one.
      Math.max(0, this.due - performance.now() - 3),
    );
  }
}
