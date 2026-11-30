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
import { afterEach, describe, expect, it } from "vitest";
import { setLang } from "./i18n";
import { en } from "./i18n-en";
import { zh } from "./i18n-zh";
import {
  front,
  isEmptyPipeline,
  mapSays,
  missedBy,
  nodeSays,
  opening,
  pipelineSays,
  shownParcel,
  station,
  steps,
  type MapNode,
  type Parcel,
  type SceneMap,
} from "./scene";

afterEach(() => setLang("en"));

export function parcel(over: Partial<Parcel> = {}): Parcel {
  return { task: 2, environment: "local", sdk: "java", version: "21-tem", status: "running", ...over };
}

describe("the station of a parcel", () => {
  it("is that of the stage that vfox said it reached", () => {
    expect(station(parcel())).toBe(0);
    expect(station(parcel({ stage: "resolve" }))).toBe(0);
    expect(station(parcel({ stage: "download" }))).toBe(1);
    expect(station(parcel({ stage: "verify" }))).toBe(2);
    expect(station(parcel({ stage: "unpack" }))).toBe(3);
    expect(station(parcel({ stage: "done" }))).toBe(4);
    expect(station(parcel({ stage: "later" as never }))).toBe(0);
  });

  it("is the end once the version is installed, whatever vfox said last", () => {
    expect(station(parcel({ status: "succeeded", stage: "download" }))).toBe(4);
    expect(station(parcel({ status: "failed", stage: "download" }))).toBe(1);
  });
});

// The table of the test of scene.Parcel.Front (mygo/core/scene).
describe("how far the water of an installation has come", () => {
  it.each([
    [{ status: "queued" }, 0],
    [{}, 0.08],
    [{ stage: "download" }, 0.15],
    [{ stage: "download", progress: 0.4 }, 0.41],
    [{ stage: "download", progress: 1.5 }, 0.8],
    [{ status: "failed", stage: "verify" }, 0.85],
    [{ stage: "unpack" }, 0.93],
    [{ stage: "done" }, 1],
    [{ status: "succeeded" }, 1],
  ] as const)("is %o: %d", (over, want) => {
    expect(front(parcel(over))).toBeCloseTo(want, 9);
  });
});

describe("the parcel that the conveyor shows", () => {
  it("is the one that runs, or else the one that ended last", () => {
    const running = parcel();
    const ended = [parcel({ task: 1, status: "failed" }), parcel({ task: 0, status: "succeeded" })];
    expect(shownParcel({ current: running, queue: [], ended })).toBe(running);
    expect(shownParcel({ queue: [parcel({ status: "queued" })], ended })).toBe(ended[0]);
    expect(shownParcel({ queue: [parcel({ status: "queued" })], ended: [] })).toBeNull();
  });

  it("leaves the conveyor empty only without any installation", () => {
    expect(isEmptyPipeline({ queue: [], ended: [] })).toBe(true);
    expect(isEmptyPipeline({ queue: [parcel()], ended: [] })).toBe(false);
    expect(isEmptyPipeline({ current: parcel(), queue: [], ended: [] })).toBe(false);
  });
});

describe("the steps under the conveyor", () => {
  const summary = (p: Parcel) => steps(p).map((s) => `${s.name}:${s.state}:${s.icon}`);

  it("say which are over, which is on, and which are to come", () => {
    expect(summary(parcel({ stage: "download", progress: 0.42 }))).toEqual([
      "Resolve:done:check",
      "Download 42%:current:download",
      "Verify:waiting:verified",
      "Unpack:waiting:unarchive",
      "Installed:waiting:task-alt",
    ]);
    expect(steps(parcel({ stage: "download" }))[1]).toMatchObject({ name: "Download", said: "in progress" });
    expect(steps(parcel({ stage: "unpack", progress: 1 }))[3].name).toBe("Unpack");
  });

  it("are all over once installed", () => {
    expect(steps(parcel({ status: "succeeded" })).map((s) => s.state)).toEqual(["done", "done", "done", "done", "done"]);
  });

  it("say where an installation failed, or was cancelled", () => {
    expect(summary(parcel({ status: "failed", stage: "verify" }))[2]).toBe("Verify:failed:error");
    expect(steps(parcel({ status: "failed", stage: "verify" }))[2].said).toBe("Failed");
    expect(summary(parcel({ status: "cancelled", stage: "download" }))[1]).toBe("Download:cancelled:close");
    expect(steps(parcel({ status: "cancelled", stage: "download" }))[1].said).toBe("Cancelled");
    // A task that waits is at the first station and does nothing there yet.
    expect(steps(parcel({ status: "queued" }))[0]).toMatchObject({ state: "waiting", icon: "search" });
  });
});

describe("what the pictures say", () => {
  it("names the conveyor by what the shown installation does", () => {
    expect(pipelineSays({ current: parcel(), queue: [], ended: [] })).toBe("Installing java 21-tem");
    expect(pipelineSays({ queue: [], ended: [parcel({ status: "succeeded" })] })).toBe("java 21-tem installed");
    expect(pipelineSays({ queue: [], ended: [parcel({ status: "failed" })] })).toBe("Installing java 21-tem failed");
    expect(pipelineSays({ queue: [], ended: [parcel({ status: "cancelled" })] })).toBe("Installing java 21-tem cancelled");
    expect(pipelineSays({ queue: [parcel(), parcel()], ended: [] })).toBe("2 waiting");
  });

  it("names the map by what is in it, and a node by what it stands for", () => {
    const node = (over: Partial<MapNode>): MapNode => ({ id: "x", layer: 1, kind: "version", state: "ready", x: 0, z: 0, ...over });
    const map: SceneMap = { nodes: [node({ kind: "project" }), node({}), node({}), node({ kind: "plugin" })], links: [] };
    expect(mapSays(map)).toBe("Map of what is in use. Projects: 1, versions: 2, plugins: 1. Arrow keys move between them and Enter opens one.");
    expect(nodeSays(node({ kind: "global" }))).toBe("Global versions, which new shells use");
    expect(nodeSays(node({ kind: "project", label: "app", state: "missing" }))).toBe("Project app, which misses versions");
    expect(nodeSays(node({ kind: "project", label: "app" }))).toBe("Project app");
    expect(nodeSays(node({ sdk: "ruby", label: "3.4.7", state: "missing" }))).toBe("ruby 3.4.7, not installed");
    expect(nodeSays(node({ sdk: "java", label: "25", state: "installing" }))).toBe("java 25, installing");
    expect(nodeSays(node({ sdk: "nodejs", label: "24.11.1" }))).toBe("nodejs 24.11.1");
    expect(nodeSays(node({ kind: "plugin", sdk: "java", versions: 2 }))).toBe("Plugin java, installed versions: 2");
    expect(nodeSays(node({ kind: "plugin", sdk: "ruby", state: "missing" }))).toBe("Plugin ruby, not added");
    setLang("zh");
    expect(nodeSays(node({ kind: "plugin", sdk: "ruby", state: "missing" }))).toBe("插件 ruby，未添加");
  });

  // The wording is that of the translations of the desktop and the phone (shared/i18n).
  it("uses the words of the other interfaces", () => {
    for (const [language, messages] of [["en", en], ["zh", zh]] as const) {
      const shared = JSON.parse(readFileSync(new URL(`../../../shared/i18n/app_${language}.arb`, import.meta.url), "utf8")) as Record<string, string>;
      const keys = Object.keys(messages).filter((key) => /^(activity[A-Z]|conveyor|map[A-Z]|viewMap|viewList)/.test(key));
      expect(keys.length).toBeGreaterThan(25);
      for (const key of keys) expect((messages as Record<string, string>)[key], `${language} ${key}`).toBe(shared[key]);
    }
  });
});

describe("opening a node", () => {
  const nodes: MapNode[] = [
    { id: "global", layer: 0, kind: "global", state: "ready", x: 0, z: 0 },
    { id: "project:/work/app", layer: 0, kind: "project", label: "app", path: "/work/app", state: "missing", x: 0, z: 0 },
    { id: "version:ruby@3.4.7", layer: 1, kind: "version", sdk: "ruby", label: "3.4.7", state: "missing", x: 0, z: 0 },
    { id: "version:nodejs@24.11.1", layer: 1, kind: "version", sdk: "nodejs", label: "24.11.1", state: "ready", x: 0, z: 0 },
    { id: "plugin:nodejs", layer: 2, kind: "plugin", sdk: "nodejs", label: "nodejs", state: "ready", x: 0, z: 0 },
    { id: "plugin:ruby", layer: 2, kind: "plugin", sdk: "ruby", label: "ruby", state: "missing", x: 0, z: 0 },
  ];
  const map: SceneMap = {
    nodes,
    links: [
      { from: "version:ruby@3.4.7", to: "plugin:ruby", state: "missing" },
      { from: "version:nodejs@24.11.1", to: "plugin:nodejs", state: "ready" },
      { from: "project:/work/app", to: "version:ruby@3.4.7", state: "missing" },
      { from: "project:/work/app", to: "version:nodejs@24.11.1", state: "ready" },
    ],
  };
  const node = (id: string) => nodes.find((n) => n.id === id)!;

  it("opens a project, the global versions or the versions of a plugin", () => {
    expect(opening(map, node("project:/work/app"))).toEqual({ page: "project", path: "/work/app" });
    expect(opening(map, node("global"))).toEqual({ page: "toolchain", sdk: null });
    expect(opening(map, node("version:nodejs@24.11.1"))).toEqual({ page: "toolchain", sdk: "nodejs" });
    expect(opening(map, node("plugin:nodejs"))).toEqual({ page: "toolchain", sdk: "nodejs" });
  });

  it("opens the project that misses what is missing, or else the plugin", () => {
    expect(opening(map, node("version:ruby@3.4.7"))).toEqual({ page: "project", path: "/work/app" });
    expect(opening(map, node("plugin:ruby"))).toEqual({ page: "project", path: "/work/app" });
    expect(missedBy(map, node("plugin:nodejs"))).toBeNull();
    expect(opening({ ...map, links: [] }, node("plugin:ruby"))).toEqual({ page: "toolchain", sdk: "ruby" });
  });
});
