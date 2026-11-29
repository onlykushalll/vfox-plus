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
import type { Environment, Environments } from "./api";
import { environmentAbout, environmentHealth, environmentIcon, environmentName, environmentState, findEnvironment, taskPlace } from "./environment-text";
import { setLang } from "./i18n";

const computer: Environment = { id: "local", kind: "local", name: "", running: true };
const web: Environment = { id: "container:ab", kind: "container", name: "web", detail: "debian:13", running: false };
const ubuntu: Environment = { id: "wsl:Ubuntu", kind: "wsl", name: "Ubuntu", running: true };
const list: Environments = { environments: [computer, web, ubuntu], discovering: false };

describe("environments", () => {
  afterEach(() => setLang("en"));

  it("have names, kinds and icons", () => {
    expect(environmentName(computer)).toBe("This computer");
    expect(environmentName(web)).toBe("web");
    expect(environmentAbout(computer)).toBe("");
    expect(environmentAbout(web)).toBe("Development container · debian:13");
    expect([computer, web, ubuntu].map(environmentIcon)).toEqual(["computer", "package-2", "terminal"]);
    setLang("zh");
    expect(environmentName(computer)).toBe("这台电脑");
  });
  it("know the kind of one that the computer no longer lists from its ID", () => {
    expect(findEnvironment(list, "wsl:Ubuntu")).toBe(ubuntu);
    expect(findEnvironment(list, "wsl:Debian")).toEqual({ id: "wsl:Debian", kind: "wsl", name: "wsl:Debian", running: true });
    expect(findEnvironment(null, "local").kind).toBe("local");
  });
  it("say how they are", () => {
    expect(environmentState(computer, undefined, false)).toBe("");
    expect(environmentState(computer, { availability: "ready", version: "1.1.0" }, false)).toBe("vfox 1.1.0");
    expect(environmentState(web, undefined, false)).toBe("Not running");
    expect(environmentState(web, undefined, true)).toBe("Starting…");
    expect(environmentState(ubuntu, undefined, false)).toBe("Running");
    expect(environmentState(ubuntu, { availability: "outdated", version: "1.0.13" }, false)).toBe("vfox 1.0.13 is older than 1.1.0: read only");
    expect(environmentState(ubuntu, { availability: "checking", version: "" }, false)).toBe("Checking vfox…");
    expect(environmentHealth(web, undefined, false)).toBe("off");
    expect(environmentHealth(ubuntu, { availability: "outdated", version: "1.0.13" }, false)).toBe("warning");
    expect(environmentHealth(ubuntu, { availability: "notFound", version: "" }, false)).toBe("error");
    expect(environmentHealth(computer, { availability: "ready", version: "1.1.0" }, false)).toBe("good");
  });
  it("name the places of tasks on a computer with more than one", () => {
    expect(taskPlace(list, undefined)).toBe("This computer");
    expect(taskPlace(list, "wsl:Ubuntu")).toBe("Ubuntu");
    expect(taskPlace({ environments: [computer], discovering: false }, "local")).toBe("");
    expect(taskPlace(null, "wsl:Ubuntu")).toBe("wsl:Ubuntu");
  });
});
