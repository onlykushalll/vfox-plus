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
import { setLang, t, tf, tn, type Key } from "./i18n";
import { en } from "./i18n-en";
import { zh } from "./i18n-zh";

const names = (text: string) => [...text.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort();

afterEach(() => setLang("en"));

describe("the catalogs", () => {
  it("fill the same values into the same message", () => {
    for (const key of Object.keys(en) as Key[]) {
      expect(names(zh[key]), key).toEqual(names(en[key]));
    }
  });
});

describe("tf", () => {
  it("puts the values in, and a value that looks like a pattern as it is", () => {
    expect(tf("inProject", { project: "$& and $1" })).toBe("In $& and $1");
    setLang("zh");
    expect(tf("inProject", { project: "shop" })).toBe("项目：shop");
  });
  it("keeps a name that is not given", () => {
    expect(tf("inProject", {})).toBe(t("inProject"));
  });
});

describe("tn", () => {
  it("takes the message for one, or for another number", () => {
    expect(tn("oneTool", "nTools", 1)).toBe("1 tool");
    expect(tn("oneTool", "nTools", 0)).toBe("0 tools");
    expect(tn("missingOne", "missingMany", 2, { name: "shop" })).toBe("shop: 2 versions are missing");
  });
});
