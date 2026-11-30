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
import { eventEnvironment, LOCAL, scopedPath } from "./scope";

const box = "container:0123456789ab";
const under = "/api/environments/container%3A0123456789ab";

describe("scopedPath", () => {
  it("asks the routes of the computer for the computer", () => {
    expect(scopedPath("/api/inventory", "GET", LOCAL)).toBe("/api/inventory");
    expect(scopedPath("/api/sdks/java/versions?search=tem", "GET", LOCAL)).toBe("/api/sdks/java/versions?search=tem");
  });
  it("asks the routes of an environment for its vfox", () => {
    for (const path of ["/api/inventory", "/api/doctor", "/api/settings", "/api/config?key=proxy.url", "/api/sdks/java/profile"]) {
      expect(scopedPath(path, "GET", box)).toBe(under + path.slice(4));
    }
    expect(scopedPath("/api/tasks", "POST", box)).toBe(under + "/tasks");
    expect(scopedPath("/api/plugins", "POST", box)).toBe(under + "/plugins");
    expect(scopedPath("/api/inventory", "GET", "wsl:Ubuntu 24.04")).toBe("/api/environments/wsl%3AUbuntu%2024.04/inventory");
  });
  it("asks the projects of the environment that is shown", () => {
    expect(scopedPath("/api/projects", "GET", LOCAL)).toBe("/api/projects");
    expect(scopedPath("/api/projects", "GET", box)).toBe(under + "/projects");
    expect(scopedPath("/api/projects", "POST", box)).toBe(under + "/projects");
    expect(scopedPath("/api/projects?path=%2Fwork%2Fapp", "DELETE", box)).toBe(under + "/projects?path=%2Fwork%2Fapp");
    expect(scopedPath("/api/projects/install", "POST", box)).toBe(under + "/projects/install");
    expect(scopedPath("/api/sdks/java/detect", "GET", box)).toBe(under + "/sdks/java/detect");
  });
  it("asks the shells and the SDKs of the system of the environment that is shown", () => {
    expect(scopedPath("/api/shells", "GET", box)).toBe(under + "/shells");
    expect(scopedPath("/api/system?refresh=true", "GET", box)).toBe(under + "/system?refresh=true");
    expect(scopedPath("/api/shells", "GET", LOCAL)).toBe("/api/shells");
  });
  it("installs vfox in the environment that is shown", () => {
    expect(scopedPath("/api/vfox/installer", "GET", LOCAL)).toBe("/api/vfox/installer");
    expect(scopedPath("/api/vfox/installer?refresh=true", "GET", box)).toBe(under + "/vfox/installer?refresh=true");
    expect(scopedPath("/api/vfox/installer", "POST", box)).toBe(under + "/vfox/installer");
  });
  it("asks the scene of the environment that is shown, and the colours of the computer", () => {
    expect(scopedPath("/api/scene", "GET", LOCAL)).toBe("/api/scene");
    expect(scopedPath("/api/scene", "GET", box)).toBe(under + "/scene");
    expect(scopedPath("/api/theme", "GET", box)).toBe("/api/theme");
  });
  it("lists the tasks of every environment, whatever is shown", () => {
    for (const environment of [LOCAL, box]) {
      expect(scopedPath("/api/tasks", "GET", environment)).toBe("/api/tasks?environment=all");
      expect(scopedPath("/api/tasks/finished", "DELETE", environment)).toBe("/api/tasks/finished?environment=all");
    }
  });
  it("leaves the computer's own calls", () => {
    for (const path of ["/api/tasks/7", "/api/tasks/7/cancel", "/api/web", "/api/web/pairing", "/api/quit", "/api/events", "/api/environments"]) {
      expect(scopedPath(path, "POST", box)).toBe(path);
    }
  });
});

describe("eventEnvironment", () => {
  it("is the environment that the data names, and the computer without one", () => {
    expect(eventEnvironment('{"environment":"wsl:Ubuntu"}')).toBe("wsl:Ubuntu");
    expect(eventEnvironment("{}")).toBe(LOCAL);
    expect(eventEnvironment("")).toBe(LOCAL);
  });
});
