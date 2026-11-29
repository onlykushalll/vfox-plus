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

import { describe, expect, it } from "vitest";
import { themeRules, type Theme } from "./theme";

describe("the colours of the application", () => {
  it("are the rules of the light and of the dark theme", () => {
    const theme: Theme = {
      seed: "#3f6fd8",
      light: { primary: "#445e91", "surface-container-low": "#F3F3FA" },
      dark: { primary: "#adc6ff" },
    };
    expect(themeRules(theme)).toBe(
      ":root[data-theme=light]{--m3-primary:#445e91;--m3-surface-container-low:#F3F3FA}:root[data-theme=dark]{--m3-primary:#adc6ff}",
    );
  });

  // The rules go into a style sheet, which the page writes: nothing of an answer that is no role of a colour is part of it.
  it("leave out what is no role or no colour", () => {
    const theme = {
      seed: "#000000",
      light: { primary: "red;}body{display:none", "bad role}": "#000000", surface: "#ffffff", outline: "#fff", shadow: 5 },
      dark: {},
    } as unknown as Theme;
    expect(themeRules(theme)).toBe(":root[data-theme=light]{--m3-surface:#ffffff}");
  });

  it("are none without a role", () => {
    expect(themeRules({ seed: "", light: {}, dark: {} })).toBe("");
    expect(themeRules({} as Theme)).toBe("");
  });
});
