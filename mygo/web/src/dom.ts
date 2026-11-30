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

// The small helpers of the page that need no template: the elements of the page,
// the look of an avatar, and texts. The page writes no HTML strings: lit-html
// puts every value into the page as text or as an attribute (see views.test.ts).

// stableHash is the hash of a name that picks the shape and the colours of its avatar, the same
// as on the desktop (kit.StableHash): FNV-1a over the UTF-16 code units.
export function stableHash(name: string): number {
  let h = 0x811c9dc5;
  for (let i = 0; i < name.length; i++) {
    h ^= name.charCodeAt(i);
    h = Math.imul(h, 0x01000193) >>> 0;
  }
  return h;
}

const TONES = ["av-p", "av-s", "av-t"];

/** The classes of the avatar of a name: one of three colour pairs, and one of twelve shapes. */
export function avatarClass(name: string): string {
  const h = stableHash(name);
  return "avatar " + TONES[h % 3] + " av-" + (h % 12);
}

// The letters of the avatars of the official plugins of vfox, whose first letters are often the same, as on the desktop
// (core.Monogram).
const MONOGRAMS = new Map<string, string>(
  Object.entries({
    clang: "Cl", cmake: "Cm", dart: "Da", deno: "De", dotnet: ".N", elixir: "Ex", erlang: "Er", etcd: "Et", flutter: "Fl",
    golang: "Go", gradle: "Gr", groovy: "Gv", java: "Jv", kotlin: "Kt", maven: "Mv", nodejs: "Js", php: "Ph", python: "Py",
    scala: "Sc", zig: "Zg",
  }),
);

/** What an avatar shows: two letters for an official plugin of vfox, otherwise the first character in upper case. */
export function initial(name: string): string {
  return MONOGRAMS.get(name.toLowerCase()) ?? (Array.from(name || "?")[0] ?? "?").toUpperCase();
}

/** How large the letters of an avatar are in a picture, as a share of its side (kit.InitialScale of the desktop). */
export function initialScale(name: string): number {
  return initial(name).length > 1 ? 0.36 : 0.42;
}

/** `text` cut to `characters` characters, with an ellipsis, as the pictures write what has little room. */
export function shorten(text: string, characters: number): string {
  const all = Array.from(text);
  if (all.length <= characters) return text;
  return all.slice(0, Math.max(characters - 1, 1)).join("").replace(/[-+._ ]+$/, "") + "…";
}

/** What the tile of a project shows (core.ProjectMonogram of the application): the first letters of the first two words
 * of its name, or the first letter of a name of one word. */
export function projectInitials(name: string): string {
  const letters = name
    .split(/[^\p{L}\p{N}]+/u)
    .filter(Boolean)
    .slice(0, 2)
    .map((word) => Array.from(word)[0].toUpperCase());
  return letters.join("") || "?";
}

/** The classes of the tile of a project, one of the three colour pairs by its name, so that projects are told apart. */
export function tileClass(name: string): string {
  return "ptile " + TONES[stableHash(name) % 3];
}

/** The localized text of a model value: {zh,en} or a plain string. */
export function txt(o: { zh?: string; en?: string } | string | undefined, lang: string): string {
  if (!o) return "";
  if (typeof o === "string") return o;
  return (lang === "zh" && o.zh ? o.zh : o.en) || "";
}

export function el<T extends HTMLElement>(id: string): T {
  const e = document.getElementById(id);
  if (!e) throw new Error("missing element #" + id);
  return e as T;
}

/** An alias of a version, as `vfox alias list` has it and the web API gives it. */
export interface VersionAlias {
  sdk: string;
  alias: string;
  target: string;
}

/** The aliases that name a version of a plugin; vfox says the target as `plugin@version`. */
export function aliasesOf(aliases: VersionAlias[], sdk: string, version: string): string[] {
  return aliases.filter((a) => a.sdk === sdk && (a.target === sdk + "@" + version || a.target === version)).map((a) => a.alias);
}
