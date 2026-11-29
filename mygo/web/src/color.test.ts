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

import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { alpha, avatarColors, css, mix, parseColor, readPalette, ROLES, shade, variableOf } from "./color";
import { avatarClass } from "./dom";

const sheet = readFileSync(new URL("./theme.css", import.meta.url), "utf8");

/** The custom properties of the block of a theme in the style sheet. */
function themeBlock(theme: "light" | "dark"): (property: string) => string {
  const block = new RegExp(`:root\\[data-theme=${theme}\\]\\s*\\{([^}]*)\\}`).exec(sheet)?.[1] ?? "";
  const values = new Map([...block.matchAll(/(--m3-[a-z0-9-]+):\s*([^;]+);/g)].map((m) => [m[1], m[2]]));
  return (property) => values.get(property) ?? "";
}

describe("the colours of the pictures", () => {
  it("are roles that the style sheet has, in both themes", () => {
    for (const theme of ["light", "dark"] as const) {
      const value = themeBlock(theme);
      for (const role of ROLES) expect(parseColor(value(variableOf(role))), `${theme} ${variableOf(role)}`).not.toBeNull();
    }
    const light = readPalette(themeBlock("light"));
    expect(light.primary).not.toEqual(readPalette(themeBlock("dark")).primary);
    expect(variableOf("surfaceContainerLow")).toBe("--m3-surface-container-low");
  });

  it("are read, mixed, shaded and faded as the desktop does", () => {
    expect(parseColor(" #88521c")).toEqual({ r: 0x88, g: 0x52, b: 0x1c, a: 1 });
    expect(parseColor("#fff")).toEqual({ r: 255, g: 255, b: 255, a: 1 });
    expect(parseColor("red")).toBeNull();
    const a = { r: 0, g: 100, b: 200, a: 1 };
    const b = { r: 200, g: 101, b: 0, a: 0 };
    expect(mix(a, b, 0.5)).toEqual({ r: 100, g: 101, b: 100, a: 0.5 });
    expect(mix(a, b, 4)).toEqual(b);
    expect(shade(a, 0.5)).toEqual({ r: 0, g: 50, b: 100, a: 1 });
    expect(shade(a, -1)).toEqual({ r: 255, g: 255, b: 255, a: 1 });
    expect(alpha(alpha(a, 0.5), 0.5).a).toBe(0.25);
    expect(alpha(a, 7).a).toBe(1);
    expect(css(alpha(a, 1 / 3))).toBe("rgba(0,100,200,0.3333)");
  });

  it("of an avatar are those of the avatar of the page", () => {
    const cs = readPalette(themeBlock("light"));
    const pairs = { "av-p": cs.primaryFixedDim, "av-s": cs.secondary, "av-t": cs.tertiaryContainer };
    for (const name of ["java", "nodejs", "golang", "python", "ruby", "dart", "maven", "rust"]) {
      const tone = avatarClass(name).split(" ")[1] as keyof typeof pairs;
      expect(avatarColors(cs, name).background, name).toEqual(pairs[tone]);
    }
  });
});
