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
import { errorText } from "./api";
import { validSpec } from "./sdk-dialogs";

describe("an answer that is an error", () => {
  it("is said by its message", () => {
    expect(errorText('{"error":"vfox exited with code 1"}')).toBe("vfox exited with code 1");
  });

  it("is said as it is where it has none", () => {
    expect(errorText("Method not allowed.\n")).toBe("Method not allowed.");
    expect(errorText('{"message":"no"}')).toBe('{"message":"no"}');
    expect(errorText("null")).toBe("null");
    expect(errorText("")).toBe("");
  });
});

describe("a name of a version", () => {
  it("is one that vfox takes", () => {
    expect(["21-tem", "v1.2", "system", "lts"].filter(validSpec)).toHaveLength(4);
    expect(["", "-1", "21 tem", "21　tem", "java@21", "@21"].filter(validSpec)).toEqual([]);
  });
});
