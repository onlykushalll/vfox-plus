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

// The colours that the pictures are drawn in: the roles of the colour scheme of the page, which are read from its style,
// and what the drawings of the desktop do with colours (mygo/ui/picture).

import { stableHash } from "./dom";

/** A colour: red, green and blue from 0 to 255, and how opaque it is from 0 to 1. */
export interface Color {
  r: number;
  g: number;
  b: number;
  a: number;
}

export const BLACK: Color = { r: 0, g: 0, b: 0, a: 1 };
export const WHITE: Color = { r: 255, g: 255, b: 255, a: 1 };

const clamp01 = (v: number) => Math.min(Math.max(v, 0), 1);

/** The colour of `#rrggbb` or `#rgb`, null for anything else. */
export function parseColor(text: string): Color | null {
  const hex = /^#([0-9a-f]{3}|[0-9a-f]{6})$/i.exec(text.trim())?.[1];
  if (!hex) return null;
  const full = hex.length === 3 ? [...hex].map((c) => c + c).join("") : hex;
  const value = parseInt(full, 16);
  return { r: value >> 16, g: (value >> 8) & 255, b: value & 255, a: 1 };
}

/** The colour as a style of a canvas. */
export function css(c: Color): string {
  return `rgba(${c.r},${c.g},${c.b},${+c.a.toFixed(4)})`;
}

/** The colour, `factor` times as opaque. */
export function alpha(c: Color, factor: number): Color {
  return { ...c, a: clamp01(c.a * factor) };
}

/** The colour between `a` and `b`, with `t` from 0 (a) to 1 (b). */
export function mix(a: Color, b: Color, t: number): Color {
  const k = clamp01(t);
  const channel = (x: number, y: number) => Math.floor(x + (y - x) * k + 0.5);
  return { r: channel(a.r, b.r), g: channel(a.g, b.g), b: channel(a.b, b.b), a: a.a + (b.a - a.a) * k };
}

/** The colour darker by `k`, or lighter by `-k`. */
export function shade(c: Color, k: number): Color {
  return k > 0 ? mix(c, { ...BLACK, a: c.a }, k) : mix(c, { ...WHITE, a: c.a }, -k);
}

/** The roles that the pictures draw with. */
export const ROLES = [
  "surface",
  "surfaceContainer",
  "surfaceContainerLow",
  "surfaceContainerHigh",
  "surfaceContainerHighest",
  "onSurface",
  "onSurfaceVariant",
  "outline",
  "outlineVariant",
  "primary",
  "onPrimary",
  "primaryContainer",
  "onPrimaryContainer",
  "primaryFixedDim",
  "onPrimaryFixed",
  "secondary",
  "onSecondary",
  "secondaryContainer",
  "onSecondaryContainer",
  "tertiary",
  "onTertiary",
  "tertiaryContainer",
  "onTertiaryContainer",
  "error",
  "onError",
  "errorContainer",
  "onErrorContainer",
] as const;

/** The colour scheme of the page. */
export type Palette = Record<(typeof ROLES)[number], Color>;

/** The custom property of the style sheet that holds a role: `--m3-surface-container-low`. */
export function variableOf(role: string): string {
  return "--m3-" + role.replace(/[A-Z]/g, (c) => "-" + c.toLowerCase());
}

/** The scheme whose custom properties `value` reads, such as those of the computed style of the document. */
export function readPalette(value: (property: string) => string): Palette {
  return Object.fromEntries(ROLES.map((role) => [role, parseColor(value(variableOf(role))) ?? BLACK])) as Palette;
}

/** The colour of a plugin over a ground, which goes with the colours of its avatar. */
export function accentColor(cs: Palette, name: string): Color {
  switch (stableHash(name) % 3) {
    case 1:
      return cs.secondary;
    case 2:
      return cs.tertiary;
    default:
      return cs.primary;
  }
}

/** The colours of the avatar of a name, one of three pairs picked by its hash: those of the page (see avatarClass). */
export function avatarColors(cs: Palette, name: string): { background: Color; foreground: Color } {
  switch (stableHash(name) % 3) {
    case 1:
      return { background: cs.secondary, foreground: cs.onSecondary };
    case 2:
      return { background: cs.tertiaryContainer, foreground: cs.onTertiaryContainer };
    default:
      return { background: cs.primaryFixedDim, foreground: cs.onPrimaryFixed };
  }
}
