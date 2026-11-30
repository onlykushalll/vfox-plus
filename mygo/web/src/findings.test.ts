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
import type { Finding } from "./api";
import { attentionFindings, changesOf, findingAction, findingRequest, findingSubject, findingTitle, severityText, versionFindings } from "./findings";
import { setLang } from "./i18n";
import { emptyDoctor, state } from "./state";

const finding = (over: Partial<Finding>): Finding => ({ id: "sdk.drift", severity: "warn", sdk: "flutter", version: "3.47.7-x64", message: "changed", action: "none", ...over });

afterEach(() => {
  setLang("en");
  state.doctor = emptyDoctor();
});

describe("findingTitle", () => {
  it("says a finding in a few words, in the language of the page", () => {
    expect(findingTitle(finding({}))).toBe("flutter@3.47.7-x64 changed");
    expect(findingTitle(finding({ id: "path.unusable", sdk: "", version: "" }))).toBe("A vfox folder cannot be used");
    setLang("zh");
    expect(findingTitle(finding({ id: "sdk.link-dangling", sdk: "java", version: "11-system" }))).toBe("java@11-system 链接的目录已丢失");
  });
  it("keeps the message of vfox for a finding that it does not know, or that is about no SDK", () => {
    expect(findingTitle(finding({ id: "sdk.new", message: "something new" }))).toBe("something new");
    expect(findingTitle(finding({ id: "sdk.drift", sdk: "", message: "" }))).toBe("sdk.drift");
    expect(findingSubject(finding({ sdk: "" }))).toBe("sdk.drift");
    expect(findingSubject(finding({ version: "" }))).toBe("flutter");
  });
  it("ranks them as vfox does", () => {
    expect([severityText("error"), severityText("warn"), severityText("info"), severityText("odd")]).toEqual(["Error", "Warning", "Notice", "odd"]);
  });
});

describe("findingRequest", () => {
  it.each([
    ["reinstall", { operation: "install", sdk: "flutter", version: "3.47.7-x64", reinstall: true }],
    ["adopt", { operation: "doctorAdopt", sdk: "flutter", version: "3.47.7-x64" }],
    ["unlink", { operation: "uninstall", sdk: "flutter", version: "3.47.7-x64" }],
    ["install", { operation: "install", sdk: "flutter", version: "3.47.7-x64" }],
    ["addPlugin", { operation: "add", source: "flutter" }],
    ["unsetAlias", { operation: "aliasUnset", sdk: "flutter", alias: "old" }],
    ["none", null],
  ])("runs what the action %s says", (action, request) => {
    expect(findingRequest(finding({ action, alias: "old" }))).toEqual(request);
    expect(findingAction(finding({ action, alias: "old" }))?.label ?? null).toEqual(request ? expect.any(String) : null);
  });
  it("asks first before what removes something", () => {
    for (const action of ["reinstall", "unlink", "unsetAlias"]) expect(findingAction(finding({ action }))?.confirm, action).toBeDefined();
    for (const action of ["adopt", "install", "addPlugin"]) expect(findingAction(finding({ action }))?.confirm, action).toBeUndefined();
  });
});

describe("changesOf", () => {
  it("lists the facts of a drift by name, and none of another finding", () => {
    const drift = finding({ detail: { launcher: "a -> b", head: "9e4f -> 7c1a", odd: "no arrow" } });
    expect(changesOf(drift)).toEqual([
      { fact: "head", was: "9e4f", now: "7c1a" },
      { fact: "launcher", was: "a", now: "b" },
    ]);
    expect(changesOf(finding({ id: "sdk.no-receipt", detail: { head: "a -> b" } }))).toEqual([]);
  });
});

describe("attentionFindings", () => {
  it("are those that vfox is not told to ignore, the worst first, and of one severity in the order of vfox", () => {
    const of = (sdk: string, severity: string, ignored = false) => finding({ sdk, severity, ignored });
    const report = [of("clang", "info"), of("clang", "warn"), of("dart", "error", true), of("java", "constructor"), of("php", "warn"), of("zig", "error")];
    expect(attentionFindings(report).map((f) => f.sdk + " " + f.severity)).toEqual(["zig error", "clang warn", "php warn", "clang info", "java constructor"]);
    expect(report[0].sdk).toBe("clang");
  });
});

describe("versionFindings", () => {
  it("are those of the report about the version that vfox is not told to ignore", () => {
    state.doctor.report = { ok: false, findings: [finding({}), finding({ version: "other" }), finding({ ignored: true })] };
    expect(versionFindings("flutter", "3.47.7-x64")).toEqual([finding({})]);
  });
});
