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

import { beforeEach, describe, expect, it, vi } from "vitest";
import { loadDoctor } from "./data";
import { reconcileOverview } from "./overview";
import { emptyDoctor, state } from "./state";

// The pictures of the overview are elements of the page, which a test has none of.
vi.mock("./pictures", () => ({}));
vi.mock("./data", async (original) => ({
  ...(await original<typeof import("./data")>()),
  loadDoctor: vi.fn(),
  loadScene: vi.fn(),
  loadShells: vi.fn(),
  loadSystem: vi.fn(),
}));

describe("the doctor of the overview", () => {
  beforeEach(() => vi.mocked(loadDoctor).mockClear());

  // A question about a vfox that cannot run has the computer look for it again, and tell of that, which would have the
  // page read everything again, and ask again, without end.
  it("is asked about a vfox that runs, and no other", () => {
    for (const availability of ["notFound", "broken", "checking", "unknown", "outdated", "stopped", "ready"]) {
      state.inventory = { vfox: { availability, version: "" }, installed: { value: [] }, registry: { value: [] }, config: { value: [] } };
      state.doctor = emptyDoctor();
      reconcileOverview();
      expect(vi.mocked(loadDoctor).mock.calls.length, availability).toBe(availability === "ready" ? 1 : 0);
    }
    state.inventory = null;
    reconcileOverview();
    expect(loadDoctor).toHaveBeenCalledTimes(1);
  });
});
