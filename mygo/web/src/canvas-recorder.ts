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

// A canvas for the tests of the drawings, which have no browser: it records the texts that are written, and fails when a
// drawing gives it a number that is none. The colours, shapes and icons are those of the page. Only tests import it.

import { readFileSync } from "node:fs";
import { readPalette, type Palette } from "./color";
import { Painter, type Resources } from "./paint";
import { parseOutline } from "./shapes";

const page = readFileSync(new URL("../index.html", import.meta.url), "utf8");
const sheet = readFileSync(new URL("./theme.css", import.meta.url), "utf8");

/** The colours of the light or of the dark theme of the style sheet. */
export function sheetPalette(theme: "light" | "dark"): Palette {
  const block = new RegExp(`:root\\[data-theme=${theme}\\]\\s*\\{([^}]*)\\}`).exec(sheet)?.[1] ?? "";
  const values = new Map([...block.matchAll(/(--m3-[a-z0-9-]+):\s*([^;]+);/g)].map((m) => [m[1], m[2]]));
  return readPalette((property) => values.get(property) ?? "");
}

/** The outlines and icons of the page; an icon that the sprite lacks is none, and is noted. */
export function pageResources(missing: string[] = []): Resources {
  return {
    font: "sans-serif",
    mono: "monospace",
    outline: (index) => parseOutline(new RegExp(`<clipPath id="av-shape-${index}"[^>]*><path d="([^"]+)"`).exec(page)?.[1] ?? ""),
    icon: (name) => {
      const found = new RegExp(`<symbol id="${name.slice(1)}" viewBox="([^"]+)"`).exec(page)?.[1];
      if (!found) {
        missing.push(name);
        return null;
      }
      return { path: {} as Path2D, box: found.split(" ").map(Number) as [number, number, number, number] };
    },
  };
}

export interface Recording {
  painter: Painter;
  /** The texts that were written, in order. */
  texts: string[];
  /** How many calls drew something. */
  calls: () => number;
  /** Every call and every setting of the canvas, which two paintings of the same picture have alike. */
  log: string[];
  /** The icons that the sprite lacks. */
  missing: string[];
}

/** A painter on a recording canvas, in the colours of a theme. */
export function recordingPainter(theme: "light" | "dark" = "light"): Recording {
  const texts: string[] = [];
  const missing: string[] = [];
  const log: string[] = [];
  let calls = 0;
  const check = (name: string, args: unknown[]) => {
    for (const arg of args) if (typeof arg === "number" && !Number.isFinite(arg)) throw new Error(`${name} got ${args.join(", ")}`);
    log.push(name + "(" + args.map((arg) => (typeof arg === "object" ? "object" : String(arg))).join(",") + ")");
  };
  const answers: Record<string, (...args: never[]) => unknown> = {
    measureText: (text: string) => ({ width: text.length * 6, fontBoundingBoxAscent: 10, fontBoundingBoxDescent: 3 }),
    createLinearGradient: () => ({ addColorStop: (...args: unknown[]) => check("addColorStop", args) }),
  };
  const ctx = new Proxy({} as Record<string | symbol, unknown>, {
    get(target, property) {
      if (property in target) return target[property];
      return (...args: unknown[]) => {
        const name = String(property);
        check(name, args);
        calls++;
        if (name === "fillText") texts.push(String(args[0]));
        return answers[name]?.(...(args as never[]));
      };
    },
    set(target, property, value) {
      check(String(property), [value]);
      target[property] = value;
      return true;
    },
  });
  const painter = new Painter(ctx as unknown as CanvasRenderingContext2D, sheetPalette(theme), pageResources(missing), 2);
  return { painter, texts, calls: () => calls, log, missing };
}
