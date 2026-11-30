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

import { describe, expect, it } from "vitest";
import { depthOf, destinationOf, destinationRoute, isSubPage, parentRoute, parseRoute, routeHash, type Route } from "./route";

const toolchain = (sdk: string | null = null, download = false): Route => ({ page: "toolchain", sdk, download });
const project = (path: string | null = null): Route => ({ page: "projects", project: path });

describe("parseRoute", () => {
  it.each<[string, Route]>([
    ["", { page: "overview" }],
    ["#/", { page: "overview" }],
    ["#/overview", { page: "overview" }],
    ["#/projects", project()],
    ["#/project/%2Fwork%2Fshop%20app", project("/work/shop app")],
    ["#/project/%E9%A1%B9%E7%9B%AE", project("项目")],
    ["#/project/", project()],
    ["#/toolchain", toolchain()],
    ["#/sdk/java", toolchain("java")],
    ["#/sdk/java/download", toolchain("java", true)],
    ["#/sdk/java/other", toolchain("java")],
    ["#/sdk/", toolchain()],
    ["#/registry", { page: "registry" }],
    ["#/system", { page: "system" }],
    ["#/tasks", { page: "tasks" }],
    ["#/settings", { page: "settings" }],
    ["#/nothing", { page: "overview" }],
  ])("reads %s", (hash, route) => {
    expect(parseRoute(hash)).toEqual(route);
  });

  it("leads the addresses of the earlier pages where those pages went", () => {
    expect(parseRoute("#/home")).toEqual({ page: "overview" });
    expect(parseRoute("#/sdks")).toEqual(toolchain());
    expect(parseRoute("#/plugins")).toEqual({ page: "registry" });
  });

  it("keeps a name that is not encoded as it is", () => {
    expect(parseRoute("#/project/100%")).toEqual(project("100%"));
    expect(parseRoute("#/sdk/%E0%A4%A")).toEqual(toolchain("%E0%A4%A"));
  });
});

describe("routeHash", () => {
  it.each<Route>([
    { page: "overview" },
    project(),
    project("/work/shop app/#1?x=%2F"),
    project("C:\\Users\\me\\项目"),
    toolchain(),
    toolchain("java"),
    toolchain("java", true),
    { page: "registry" },
    { page: "system" },
    { page: "tasks" },
    { page: "settings" },
  ])("writes an address that reads back: %o", (route) => {
    expect(parseRoute(routeHash(route))).toEqual(route);
  });

  it("keeps a folder in one segment", () => {
    expect(routeHash(project("/work/app"))).toBe("#/project/%2Fwork%2Fapp");
  });
});

describe("the place of a page", () => {
  it("belongs to a destination, and the list of the tasks to none", () => {
    expect(destinationOf({ page: "registry" })).toBe("toolchain");
    expect(destinationOf({ page: "system" })).toBe("toolchain");
    expect(destinationOf(toolchain("java", true))).toBe("toolchain");
    expect(destinationOf(project("/work/app"))).toBe("projects");
    expect(destinationOf({ page: "tasks" })).toBeNull();
    expect(destinationRoute("toolchain")).toEqual(toolchain());
    expect(destinationRoute("settings")).toEqual({ page: "settings" });
  });

  it("has a back button below the first page of its destination", () => {
    for (const route of [{ page: "tasks" }, { page: "registry" }, { page: "system" }, project("/a"), toolchain("java")] as Route[]) {
      expect(isSubPage(route), routeHash(route)).toBe(true);
    }
    for (const route of [{ page: "overview" }, project(), toolchain(), { page: "settings" }] as Route[]) {
      expect(isSubPage(route), routeHash(route)).toBe(false);
    }
  });

  it("leads back to its parent", () => {
    expect(parentRoute(toolchain("java", true))).toEqual(toolchain("java"));
    expect(parentRoute(toolchain("java"))).toEqual(toolchain());
    expect(parentRoute({ page: "registry" })).toEqual(toolchain());
    expect(parentRoute({ page: "system" })).toEqual(toolchain());
    expect(parentRoute(project("/a"))).toEqual(project());
    expect(parentRoute({ page: "tasks" })).toEqual({ page: "overview" });
  });

  it("is deeper the further it is from the first page of its destination", () => {
    expect([toolchain(), toolchain("java"), toolchain("java", true)].map(depthOf)).toEqual([0, 1, 2]);
    expect([project(), project("/a")].map(depthOf)).toEqual([0, 1]);
    expect(depthOf({ page: "registry" })).toBe(1);
    expect(depthOf({ page: "system" })).toBe(1);
  });
});
