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
import { describe, expect, it } from "vitest";
import { statusLabel, taskTitle } from "./task-text";

describe("taskTitle", () => {
  it("says what a task does", () => {
    expect(taskTitle({ operation: "install", sdk: "nodejs", version: "24.11.0" })).toBe("Install nodejs@24.11.0");
    expect(taskTitle({ operation: "updatePlugin", sdk: "nodejs", version: "" })).toBe("Update nodejs");
    expect(taskTitle({ operation: "updateAllPlugins", sdk: "", version: "" })).toBe("Update all");
    expect(taskTitle({ operation: "aliasSet", sdk: "java", version: "21-tem", alias: "j21" })).toContain("j21");
  });
  it("has words for every operation that the application names", () => {
    const names = [...readFileSync(new URL("../../core/vfox/command.go", import.meta.url), "utf8").matchAll(/Operation\w+\s+VfoxOperation = "(\w+)"/g)].map(
      (m) => m[1],
    );
    expect(names.length).toBeGreaterThan(10);
    // A name without words would show as it is, such as "UpdatePlugin x@1".
    for (const operation of names) {
      expect(taskTitle({ operation, sdk: "x", version: "1", alias: "a" }), operation).not.toMatch(/[a-z][A-Z]|\{/);
    }
  });
  it("says the statuses", () => {
    expect(statusLabel("succeeded")).toBe("Done");
    expect(statusLabel("other")).toBe("other");
  });
});
