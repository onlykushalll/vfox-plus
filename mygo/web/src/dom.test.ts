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
import { aliasesOf, avatarClass, initial, initialScale, projectInitials, stableHash, tileClass, txt } from "./dom";

describe("avatar", () => {
  it("is deterministic per name", () => {
    expect(avatarClass("flutter")).toBe(avatarClass("flutter"));
  });
  it("shows two letters for an official plugin and else the uppercased first one", () => {
    expect(initial("flutter")).toBe("Fl");
    expect(initial("Golang")).toBe("Go");
    expect(initial("ruby")).toBe("R");
    expect(initial("constructor")).toBe("C");
    expect(initial("")).toBe("?");
    expect(initialScale("golang")).toBeLessThan(initialScale("ruby"));
  });
  it("shows the first letters of the name of a project", () => {
    const names = ["polyglot-monorepo", "payments_api", "mobile app.v2", "storefront", "élan-2", "--", ""];
    expect(names.map(projectInitials)).toEqual(["PM", "PA", "MA", "S", "É2", "?", "?"]);
  });
  it("tells the twenty official plugins apart", () => {
    const official = [
      "clang", "cmake", "dart", "deno", "dotnet", "elixir", "erlang", "etcd", "flutter", "golang",
      "gradle", "groovy", "java", "kotlin", "maven", "nodejs", "php", "python", "scala", "zig",
    ];
    expect(new Set(official.map(initial)).size).toBe(official.length);
  });
  // The values of kit.StableHash (mygo/ui/kit/avatar.go), which give a plugin the shape and the colours that it has on
  // the desktop.
  it.each([
    ["nodejs", 527731554, "av-p av-6"],
    ["maven", 2799867016, "av-s av-4"],
    ["java", 136295781, "av-p av-9"],
    ["flutter", 391927001, "av-t av-5"],
    ["Ünicode-€-𝔘", 1243642932, "av-p av-0"],
  ])("gives %s the avatar of the desktop", (name, hash, classes) => {
    expect(stableHash(name)).toBe(hash);
    expect(avatarClass(name)).toBe("avatar " + classes);
  });
  it("gives a project a tile in one of the colours of its name", () => {
    expect(tileClass("nodejs")).toBe("ptile av-p");
    expect(tileClass("maven")).toBe("ptile av-s");
  });
});

describe("txt", () => {
  it("picks the language", () => {
    expect(txt({ en: "Hello", zh: "你好" }, "zh")).toBe("你好");
    expect(txt({ en: "Hello", zh: "你好" }, "en")).toBe("Hello");
  });
  it("falls back to English", () => {
    expect(txt({ en: "Hello", zh: "" }, "zh")).toBe("Hello");
  });
  it("passes strings through", () => {
    expect(txt("plain", "zh")).toBe("plain");
  });
});

describe("aliasesOf", () => {
  const aliases = [
    { sdk: "java", alias: "j17", target: "java@17.0.9-tem" },
    { sdk: "java", alias: "lts", target: "java@17.0.9-tem" },
    { sdk: "java", alias: "j21", target: "21.0.1-tem" },
    { sdk: "nodejs", alias: "j17", target: "nodejs@17.0.9-tem" },
  ];
  it("names the aliases of a version, of that plugin only", () => {
    expect(aliasesOf(aliases, "java", "17.0.9-tem")).toEqual(["j17", "lts"]);
  });
  it("takes a target that is only the version", () => {
    expect(aliasesOf(aliases, "java", "21.0.1-tem")).toEqual(["j21"]);
  });
  it("is empty for a version without one", () => {
    expect(aliasesOf(aliases, "java", "11.0.2")).toEqual([]);
  });
});
