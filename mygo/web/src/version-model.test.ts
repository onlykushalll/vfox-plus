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

import { afterEach, describe, expect, it } from "vitest";
import type { InstalledSdk, Projects, Task } from "./api";
import { setLang } from "./i18n";
import { LOCAL } from "./scope";
import { canReinstall, isGlobal, linkedTarget, versionTags, versionTask } from "./version-model";

const java: InstalledSdk = {
  Name: "java",
  Versions: ["25.0.1-tem", "21.0.8-tem", "17-system", "21-lts"],
  HasCurrent: true,
  Current: "25.0.1-tem",
  Marks: {
    "25.0.1-tem": { Aliases: ["lts"] },
    "17-system": { LinkedTo: "/usr/lib/jvm/java-17", Aliases: ["j17"] },
    "21-lts": { CopyOf: "21.0.8-tem" },
  },
};
const projects: Projects = {
  projects: [
    { path: "/work/shop", name: "shop", source: "added", loading: false, file: true, missing: 0, tools: [{ sdk: "java", required: "25", current: "25.0.1-tem", plugin: true }] },
    { path: "/work/web", name: "web", source: "added", loading: false, file: true, missing: 0, tools: [{ sdk: "java", required: "21", current: "21.0.8-tem", plugin: true }] },
  ],
  suggestions: [],
};
const aliases = [
  { sdk: "java", alias: "lts", target: "java@25.0.1-tem" },
  { sdk: "java", alias: "old", target: "java@21.0.8-tem" },
];

afterEach(() => setLang("en"));

const labels = (version: string) => versionTags(java, version, projects, aliases).map((tag) => tag.label);

describe("canReinstall", () => {
  it("offers no reinstall of a linked version", () => {
    expect(canReinstall(java, "17-system")).toBe(false);
    expect(canReinstall(java, "25.0.1-tem")).toBe(true);
    expect(canReinstall(java, "21-lts")).toBe(true);
  });
});

describe("versionTags", () => {
  it("say that a version is the global one, which projects use it and its aliases, each once", () => {
    expect(labels("25.0.1-tem")).toEqual(["Global", "In shop", "@lts"]);
    expect(labels("21.0.8-tem")).toEqual(["In web", "@old"]);
  });
  it("say that a version is linked or a copy", () => {
    expect(labels("17-system")).toEqual(["Linked", "@j17"]);
    expect(labels("21-lts")).toEqual(["Copy of 21.0.8-tem"]);
  });
  it("are in the language of the page", () => {
    setLang("zh");
    expect(labels("25.0.1-tem")).toEqual(["全局", "项目：shop", "@lts"]);
    expect(labels("21-lts")).toEqual(["副本（21.0.8-tem）"]);
  });
  it("are none for a version that nothing says anything of", () => {
    expect(versionTags({ ...java, Marks: undefined, HasCurrent: false }, "17-system", null, [])).toEqual([]);
  });
});

describe("a version", () => {
  it("is global only when vfox has a version in use", () => {
    expect(isGlobal(java, "25.0.1-tem")).toBe(true);
    expect(isGlobal({ ...java, HasCurrent: false }, "25.0.1-tem")).toBe(false);
  });
  it("points to the directory that it is linked to", () => {
    expect(linkedTarget(java, "17-system")).toBe("/usr/lib/jvm/java-17");
    expect(linkedTarget(java, "25.0.1-tem")).toBe("");
  });
  it("has the task that goes on with it in its environment", () => {
    const task = { id: 1, status: "queued", sdk: "java", version: "17-system" } as Task;
    expect(versionTask([task], LOCAL, "java", "17-system")).toBe(task);
    expect(versionTask([{ ...task, environment: "wsl:Ubuntu" }], LOCAL, "java", "17-system")).toBeUndefined();
    expect(versionTask([{ ...task, status: "succeeded" }], LOCAL, "java", "17-system")).toBeUndefined();
  });
});
