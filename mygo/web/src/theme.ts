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

// The colours of the page: the scheme of the seed of the application (GET /api/theme), set over the defaults of the style
// sheet, which are the scheme of the default seed, in the light or in the dark as the system asks. What draws on a canvas
// reads the colours of the document, and is told when they change.

/** The colour scheme of the application (pair.ThemeDTO): the colour of every role, light and dark, by its name. */
export interface Theme {
  seed: string;
  light: Record<string, string>;
  dark: Record<string, string>;
}

const ROLE = /^[a-z0-9-]+$/;
const COLOR = /^#[0-9a-f]{6}$/i;

/** The rules of a style sheet that give the page the colours of a theme; what is no role or no colour is left out. */
export function themeRules(theme: Theme): string {
  return (["light", "dark"] as const)
    .map((appearance) => {
      const declarations = Object.entries(theme[appearance] ?? {})
        .filter(([role, color]) => ROLE.test(role) && typeof color === "string" && COLOR.test(color))
        .map(([role, color]) => `--m3-${role}:${color}`);
      return declarations.length ? `:root[data-theme=${appearance}]{${declarations.join(";")}}` : "";
    })
    .join("");
}

const listeners = new Set<() => void>();

/** Calls `listener` whenever the colours of the page change. Returns what stops that. */
export function onThemeChange(listener: () => void): () => void {
  listeners.add(listener);
  return () => void listeners.delete(listener);
}

function changed(): void {
  listeners.forEach((listener) => listener());
}

// The style element that holds the rules of the application's scheme, after the style sheet of the page, whose defaults
// the rules override.
const RULES = "scheme";

/** Gives the page the colours of a theme. */
export function applyTheme(theme: Theme): void {
  const css = themeRules(theme);
  let style = document.getElementById(RULES) as HTMLStyleElement | null;
  if (!style) {
    if (!css) return;
    style = document.createElement("style");
    style.id = RULES;
    document.head.appendChild(style);
  }
  if (style.textContent === css) return;
  style.textContent = css;
  const primary = theme.light?.primary;
  if (primary && COLOR.test(primary)) document.querySelector('meta[name="theme-color"]')?.setAttribute("content", primary);
  changed();
}

/** Shows the page in the light or in the dark, as the system asks, and follows it from now on. */
export function followAppearance(): void {
  const query = window.matchMedia("(prefers-color-scheme: dark)");
  const apply = () => {
    document.documentElement.dataset.theme = query.matches ? "dark" : "light";
    changed();
  };
  apply();
  try {
    query.addEventListener("change", apply);
  } catch {
    /* older browsers */
  }
}
