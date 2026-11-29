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

import { readdirSync, readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";

// The names of plugins, versions, paths and the messages of vfox come from the computer and from the internet. lit-html
// puts each into the page as text or as an attribute value, and nothing of the page may turn a string into markup, which
// would let one of them run as script.
describe("the views", () => {
  const sources = readdirSync(new URL(".", import.meta.url))
    .filter((name) => name.endsWith(".ts") && !name.endsWith(".test.ts"))
    .map((name) => [name, readFileSync(new URL(name, import.meta.url), "utf8")] as const);

  it("are read", () => {
    expect(sources.length).toBeGreaterThan(20);
  });

  it("turn no string into markup", () => {
    const markup = /\b(innerHTML|outerHTML|insertAdjacentHTML|createContextualFragment|setHTMLUnsafe|DOMParser|unsafeHTML|unsafeSVG|unsafeStatic)\b|document\.write/;
    expect(sources.filter(([, text]) => markup.test(text)).map(([name]) => name)).toEqual([]);
  });
});
