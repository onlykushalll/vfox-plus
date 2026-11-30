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
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ACTIVITY_MODES, parseMode } from "./activity-view";
import { en } from "./i18n-en";
import { zh } from "./i18n-zh";

describe("the modes of the picture of the installations", () => {
  it("are the five of the desktop, in its order, with its icons", () => {
    expect(ACTIVITY_MODES.map((entry) => entry.mode)).toEqual(["conveyor", "orbit", "loom", "locks", "rhythm"]);
    const shared = JSON.parse(readFileSync(new URL("../../../shared/icons.json", import.meta.url), "utf8")) as { icons: Record<string, string> };
    for (const entry of ACTIVITY_MODES) {
      const key = "mode" + entry.mode[0].toUpperCase() + entry.mode.slice(1);
      expect(entry.icon, entry.mode).toBe(shared.icons[key].split("_").join("-"));
      expect(en[entry.label], entry.mode).toBeTruthy();
      expect(zh[entry.label], entry.mode).toBeTruthy();
    }
  });

  it("are read by their names, and anything else is the conveyor", () => {
    for (const { mode } of ACTIVITY_MODES) expect(parseMode(mode)).toBe(mode);
    for (const other of ["", "Orbit", "x", "map", null, undefined, 3]) expect(parseMode(other)).toBe("conveyor");
  });
});

/** A storage that keeps what it is given, and one that refuses everything. */
function memory(stored: Record<string, string> = {}) {
  return { stored, getItem: (key: string) => stored[key] ?? null, setItem: (key: string, value: string) => void (stored[key] = value) };
}

const refusing = {
  getItem: () => {
    throw new Error("refused");
  },
  setItem: () => {
    throw new Error("refused");
  },
};

describe("the choice that the browser keeps", () => {
  // The module keeps the choice in memory for a storage that does not: each test reads it anew.
  const load = () => import("./activity-view");
  beforeEach(() => vi.resetModules());
  afterEach(() => vi.unstubAllGlobals());

  it("is the conveyor before anything was chosen, and whatever is no mode", async () => {
    vi.stubGlobal("localStorage", memory());
    expect((await load()).chosenMode()).toBe("conveyor");
    vi.stubGlobal("localStorage", memory({ "vfox-plus-activity-view": "carousel" }));
    expect((await load()).chosenMode()).toBe("conveyor");
  });

  it("is what the storage holds", async () => {
    vi.stubGlobal("localStorage", memory({ "vfox-plus-activity-view": "locks" }));
    expect((await load()).chosenMode()).toBe("locks");
  });

  it("is written under its key, and holds from then on", async () => {
    const kept = memory();
    vi.stubGlobal("localStorage", kept);
    const view = await load();
    view.chooseMode("rhythm");
    expect(kept.stored).toEqual({ "vfox-plus-activity-view": "rhythm" });
    expect(view.chosenMode()).toBe("rhythm");
  });

  it("is kept in memory where no storage keeps it", async () => {
    vi.stubGlobal("localStorage", refusing);
    const view = await load();
    expect(view.chosenMode()).toBe("conveyor");
    view.chooseMode("orbit");
    expect(view.chosenMode()).toBe("orbit");
  });
});
