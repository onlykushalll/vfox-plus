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

import { describe, expect, it, vi } from "vitest";
import { api } from "./api";
import { ensureDetail, updateDetail } from "./sdk-data";
import { state } from "./state";

vi.mock("./api", async (original) => ({ ...(await original<typeof import("./api")>()), api: vi.fn(() => new Promise(() => {})) }));

describe("the details of a plugin, after the inventory was read", () => {
  // A question about the aliases of a vfox that cannot run has the computer look for it again, and tell of that, which
  // would have the page read the inventory, and ask again, without end.
  it("ask a vfox that runs about the aliases, and no other", () => {
    const inventoryOf = (availability: string) => {
      state.inventory = { vfox: { availability, version: "" }, installed: { value: [] }, registry: { value: [] }, config: { value: [] } };
    };
    inventoryOf("ready");
    ensureDetail("nodejs");
    for (const availability of ["notFound", "broken", "checking", "unknown", "stopped", "ready", "outdated"]) {
      vi.mocked(api).mockClear();
      inventoryOf(availability);
      updateDetail();
      const asked = availability === "ready" || availability === "outdated" ? ["/api/sdks/nodejs/aliases"] : [];
      expect(vi.mocked(api).mock.calls.map(([path]) => path), availability).toEqual(asked);
    }
    vi.mocked(api).mockClear();
    state.inventory = null;
    updateDetail();
    expect(api).not.toHaveBeenCalled();
  });
});
