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

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { loadDoctor } from "./data";
import { overviewPage, reconcileOverview } from "./overview";
import { emptyDoctor, state } from "./state";

// The pictures of the overview are elements of the page, which a test has none of.
vi.mock("./pictures", () => ({ chosenView: () => "list" }));
vi.mock("./data", async (original) => ({
  ...(await original<typeof import("./data")>()),
  loadDoctor: vi.fn(),
  loadScene: vi.fn(),
  loadShells: vi.fn(),
  loadSystem: vi.fn(),
  refreshAll: vi.fn(),
}));

const inventoryOf = (availability: string) => {
  state.inventory = { vfox: { availability, version: "" }, installed: { value: [] }, registry: { value: [] }, config: { value: [] } };
};

// What a press of the refresh button of the overview calls, as its template binds it.
function refreshButton(part: unknown): (() => void) | undefined {
  if (!part || typeof part !== "object") return undefined;
  const { strings = [], values = [] } = part as { strings?: string[]; values?: unknown[] };
  const at = strings.findIndex((text) => text.includes('id="overviewRefresh"'));
  if (at >= 0) return values.find((_, i) => i >= at && strings[i].endsWith("@click=")) as () => void;
  for (const value of values) {
    const found = refreshButton(value);
    if (found) return found;
  }
  return undefined;
}

describe("the doctor of the overview", () => {
  beforeEach(() => vi.mocked(loadDoctor).mockClear());
  afterEach(() => vi.unstubAllGlobals());

  // A question about a vfox that cannot run has the computer look for it again, and tell of that, which would have the
  // page read everything again, and ask again, without end.
  it("is asked about a vfox that runs, and no other", () => {
    for (const availability of ["notFound", "broken", "checking", "unknown", "outdated", "stopped", "ready"]) {
      inventoryOf(availability);
      state.doctor = emptyDoctor();
      reconcileOverview();
      expect(vi.mocked(loadDoctor).mock.calls.length, availability).toBe(availability === "ready" ? 1 : 0);
    }
    state.inventory = null;
    reconcileOverview();
    expect(loadDoctor).toHaveBeenCalledTimes(1);
  });

  // An older vfox+ looks again for a vfox that it lacks only when its doctor is asked, which a press does.
  it("is asked once by a press of refresh about a vfox that cannot run", () => {
    vi.stubGlobal("window", { setTimeout: vi.fn() });
    for (const availability of ["notFound", "broken", "checking", "outdated", "ready"]) {
      inventoryOf(availability);
      vi.mocked(loadDoctor).mockClear();
      refreshButton(overviewPage())!();
      expect(vi.mocked(loadDoctor).mock.calls.length, availability).toBe(availability === "notFound" || availability === "broken" ? 1 : 0);
    }
  });
});
