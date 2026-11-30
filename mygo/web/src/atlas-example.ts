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

// The map of the tests of the desktop (mygo/ui/picture/atlas_test.go, as scene.NewMap lays it out): a project that
// misses versions, one of a plugin that is not added, and an installation. Only tests import it.

import type { MapLink, MapNode, SceneMap } from "./scene";

const project = (name: string, state: MapNode["state"], x: number): MapNode => ({
  id: "project:/home/me/" + name,
  layer: 0,
  kind: "project",
  label: name,
  path: "/home/me/" + name,
  state,
  x,
  z: 0,
});

const version = (sdk: string, label: string, x: number, z: number, state: MapNode["state"] = "ready"): MapNode => ({
  id: `version:${sdk}@${label}`,
  layer: 1,
  kind: "version",
  label,
  sdk,
  state,
  x,
  z,
});

const plugin = (sdk: string, x: number, versions?: number): MapNode => ({
  id: "plugin:" + sdk,
  layer: 2,
  kind: "plugin",
  label: sdk,
  sdk,
  versions,
  state: versions ? "ready" : "missing",
  x,
  z: 0,
});

const link = (from: string, to: string, state: MapLink["state"] = "ready"): MapLink => ({ from, to, state });

export function exampleMap(): SceneMap {
  return {
    nodes: [
      { id: "global", layer: 0, kind: "global", state: "ready", x: -0.7, z: 0 },
      project("ledger-service", "missing", 0),
      project("storefront", "ready", 0.7),
      version("golang", "1.25.4", -1, -0.6),
      { ...version("java", "25.0.1", -0.5816666666666667, 0.6, "installing"), progress: 0.08 },
      version("java", "21.0.9+10-tem", -0.36733333333333335, -0.6),
      version("nodejs", "24.11.1", 0.051000000000000004, 0.6),
      version("nodejs", "22.21.1", 0.26533333333333325, -0.6),
      version("python", "3.13.9", 0.6836666666666669, 0.6),
      version("ruby", "3.4.7", 0.8979999999999999, -0.6, "missing"),
      plugin("golang", -1, 1),
      plugin("java", -0.5, 2),
      plugin("nodejs", 0, 2),
      plugin("python", 0.5, 1),
      plugin("ruby", 1),
    ],
    links: [
      link("version:golang@1.25.4", "plugin:golang"),
      link("global", "version:golang@1.25.4"),
      link("version:java@21.0.9+10-tem", "plugin:java"),
      link("global", "version:java@21.0.9+10-tem"),
      link("version:nodejs@24.11.1", "plugin:nodejs"),
      link("global", "version:nodejs@24.11.1"),
      link("version:nodejs@22.21.1", "plugin:nodejs"),
      link("project:/home/me/storefront", "version:nodejs@22.21.1"),
      link("version:python@3.13.9", "plugin:python"),
      link("project:/home/me/storefront", "version:python@3.13.9"),
      link("version:java@25.0.1", "plugin:java", "installing"),
      link("project:/home/me/ledger-service", "version:java@25.0.1", "installing"),
      link("project:/home/me/ledger-service", "version:golang@1.25.4"),
      link("version:ruby@3.4.7", "plugin:ruby", "missing"),
      link("project:/home/me/ledger-service", "version:ruby@3.4.7", "missing"),
    ],
  };
}
