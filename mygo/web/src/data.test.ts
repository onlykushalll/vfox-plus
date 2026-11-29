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
import { api } from "./api";
import { loadScene } from "./data";
import type { Scene } from "./scene";
import { forgetEnvironmentData, state } from "./state";

vi.mock("./api", async (original) => ({ ...(await original<typeof import("./api")>()), api: vi.fn(), showError: vi.fn() }));

const sceneOf = (task: number, nodes: string[] = []): Scene => ({
  pipeline: { queue: [], ended: [{ task, environment: "local", sdk: "java", version: "21", status: "failed" }] },
  map: { nodes: nodes.map((id) => ({ id, layer: 0, kind: "global", state: "ready", x: 0, z: 0 })), links: [] },
});

/** The answers that the application is asked for, which the test gives when it likes. */
function answers() {
  const asked: ((value: Scene | Error) => void)[] = [];
  vi.mocked(api).mockImplementation(
    () => new Promise((resolve, reject) => asked.push((value) => (value instanceof Error ? reject(value) : resolve(value)))),
  );
  return asked;
}

describe("reading the scene", () => {
  beforeEach(() => {
    vi.mocked(api).mockReset();
    state.environment = "local";
    forgetEnvironmentData();
    state.pipeline = null;
  });

  it("keeps the conveyor, which is that of every environment, and the map of the one that is shown", async () => {
    const asked = answers();
    const loading = loadScene();
    asked[0](sceneOf(1, ["global"]));
    await loading;
    expect([state.scene?.map.nodes.length, state.pipeline?.ended[0].task, state.sceneFailed]).toEqual([1, 1, false]);
    forgetEnvironmentData();
    expect([state.scene, state.pipeline?.ended[0].task]).toEqual([null, 1]);
  });

  it("reads another environment at once, and drops the answer about the one that is shown no longer", async () => {
    const asked = answers();
    const slow = loadScene();
    state.environment = "container:abc";
    const loading = loadScene();
    // The answer about the last environment, which may take minutes, is not waited for.
    expect(asked).toHaveLength(2);
    asked[1](sceneOf(2));
    await loading;
    expect(state.scene?.pipeline.ended[0].task).toBe(2);
    asked[0](sceneOf(1));
    await slow;
    expect(state.scene?.pipeline.ended[0].task).toBe(2);
    expect(asked).toHaveLength(2);
  });

  it("reads again what changed while it read", async () => {
    const asked = answers();
    const first = loadScene();
    const second = loadScene();
    expect(asked).toHaveLength(1);
    asked[0](sceneOf(1));
    await vi.waitFor(() => expect(asked).toHaveLength(2));
    asked[1](sceneOf(2));
    await Promise.all([first, second]);
    expect(state.scene?.pipeline.ended[0].task).toBe(2);
  });

  it("keeps what it read before where it cannot be read, and says so", async () => {
    const asked = answers();
    let loading = loadScene();
    asked[0](sceneOf(1));
    await loading;
    loading = loadScene();
    asked[1](new Error("no such route"));
    await loading;
    expect([state.scene?.pipeline.ended[0].task, state.sceneFailed]).toEqual([1, true]);
  });
});
