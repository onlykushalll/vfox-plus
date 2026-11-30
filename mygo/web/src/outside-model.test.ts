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
import type { OutsideSDK, SystemSDKs } from "./api";
import { setLang } from "./i18n";
import {
  bySource,
  groupOffer,
  installAbout,
  installLine,
  installOffer,
  linkName,
  linkRequests,
  otherName,
  shownSources,
  sourceCounts,
  sourceLabel,
  unmanagedCount,
  unreported,
} from "./outside-model";

/** The installs of a computer as GET /api/system says them in outside (see the remote protocol). */
const outside: OutsideSDK[] = [
  {
    plugin: "golang",
    added: false,
    commands: [],
    installs: [{ version: "1.23.4", name: "1.23.4", path: "/usr/local/go", sources: [{ id: "golang-org", name: "go.dev" }] }],
  },
  {
    plugin: "nodejs",
    added: true,
    commands: [],
    installs: [
      { version: "18.20.4", name: "18.20.4", path: "/home/u/.nvm/versions/node/v18.20.4", sources: [{ id: "nvm", name: "nvm" }], note: "installed by nvm" },
      { version: "18.19.1", path: "/usr", sources: [{ id: "apt", name: "apt" }], shared: true },
      { path: "/opt/node", sources: [{ id: "manual" }, { id: "nvm", name: "nvm" }], name: "system" },
    ],
  },
  { plugin: "python", added: false, installs: [], commands: [{ name: "python3", path: "/usr/bin/python3" }] },
];

const system = (over: Partial<SystemSDKs> = {}): SystemSDKs => ({
  vfox: { version: "1.1.0", availability: "ready" },
  scanning: false,
  plugins: [{ plugin: "nodejs", state: "done", found: [{ version: "18.20.4", path: "/home/u/.nvm/versions/node/v18.20.4" }], skipped: [] }],
  suggestions: [],
  outside,
  ...over,
});

afterEach(() => setLang("en"));

describe("a source", () => {
  it("is named by its name, which is that of every language", () => {
    setLang("zh");
    expect(sourceLabel({ id: "sdkman", name: "SDKMAN!" })).toBe("SDKMAN!");
  });
  it("without one is named by the page, in its language", () => {
    expect(["system", "manual", "installer", "vfox"].map((id) => sourceLabel({ id }))).toEqual(["System", "Installed by hand", "Installer", "Plugin"]);
    setLang("zh");
    expect(["system", "manual", "installer", "vfox"].map((id) => sourceLabel({ id }))).toEqual(["系统", "手动安装", "安装程序", "插件发现"]);
  });
  it("that the page does not know is named by its id", () => {
    expect([sourceLabel({ id: "my-tool" }), sourceLabel({ id: "constructor" })]).toEqual(["my-tool", "constructor"]);
  });
});

describe("what an install says", () => {
  it("is its folder, what installed it and what its plugin notes", () => {
    expect(installLine(outside[1].installs[0])).toBe("/home/u/.nvm/versions/node/v18.20.4 · nvm · installed by nvm");
    expect(installAbout(outside[1].installs[2])).toBe("Installed by hand · nvm");
  });
  it("ends with that its folder is shared", () => {
    expect(installLine(outside[1].installs[1])).toBe("/usr · apt · Shared folder");
    setLang("zh");
    expect(installLine(outside[1].installs[1])).toBe("/usr · apt · 共用目录");
  });
});

describe("what an install offers", () => {
  const [nvm, apt] = outside[1].installs;
  it("is to be linked, with the plugin added first where it is not", () => {
    expect([installOffer(true, nvm), installOffer(false, nvm)]).toEqual(["link", "addAndLink"]);
  });
  it("with a shared folder, is to install the version with vfox, and nothing while the plugin is not added", () => {
    expect([installOffer(true, apt), installOffer(false, apt)]).toEqual(["installWithVfox", "none"]);
  });
});

describe("what the header of an SDK offers", () => {
  const [nvm, apt, hand] = outside[1].installs;
  it("is to link all of two installs or more, with the plugin added first where it is not", () => {
    expect([groupOffer(true, [nvm, apt, hand], [nvm, hand]), groupOffer(false, [nvm, apt, hand], [nvm, hand])]).toEqual(["linkAll", "addAndLinkAll"]);
  });
  it("is nothing where one install can be linked, which its own button does", () => {
    expect([groupOffer(true, [nvm, apt], [nvm]), groupOffer(false, [nvm, apt], [nvm])]).toEqual(["none", "none"]);
    // Nor while the others are on their way to be linked.
    expect(groupOffer(true, [nvm, hand], [])).toBe("none");
  });
  it("is to add the plugin where it is not added and no install that is shown can be linked", () => {
    expect([groupOffer(false, [apt], []), groupOffer(true, [apt], [])]).toEqual(["addPlugin", "none"]);
  });
});

describe("the sources of the installs", () => {
  it("are counted, one install once, those with the most first and else in the order that they come in", () => {
    const twice = [{ ...outside[1], installs: [{ path: "/a", sources: [{ id: "nvm" }, { id: "nvm" }] }] }];
    expect(sourceCounts(twice).map((c) => c.count)).toEqual([1]);
    expect(sourceCounts(outside).map((c) => [c.source.id, c.count])).toEqual([["nvm", 2], ["golang-org", 1], ["apt", 1], ["manual", 1]]);
  });
  it("show all their chips up to six, and fold the rest behind the first five past that", () => {
    const counts = (n: number) => Array.from({ length: n }, (_, i) => ({ source: { id: "s" + i }, count: 1 }));
    const ids = (list: { source: { id: string } }[]) => list.map((c) => c.source.id);
    const six = shownSources(counts(6), "", false);
    expect([ids(six.shown).length, six.more, six.foldable]).toEqual([6, 0, false]);
    const seven = shownSources(counts(7), "", false);
    expect([ids(seven.shown), seven.more, seven.foldable]).toEqual([["s0", "s1", "s2", "s3", "s4"], 2, true]);
    // The chosen source stays shown, in its place, where it is folded away.
    const chosen = shownSources(counts(9), "s7", false);
    expect([ids(chosen.shown), chosen.more]).toEqual([["s0", "s1", "s2", "s3", "s4", "s7"], 3]);
    expect(ids(shownSources(counts(9), "s2", false).shown)).toHaveLength(5);
    const all = shownSources(counts(9), "", true);
    expect([ids(all.shown).length, all.more, all.foldable]).toEqual([9, 0, true]);
  });
  it("filter the installs, leaving out the SDKs without any", () => {
    expect(bySource(outside, "nvm").map((sdk) => [sdk.plugin, sdk.installs.map((i) => i.path)])).toEqual([
      ["nodejs", ["/home/u/.nvm/versions/node/v18.20.4", "/opt/node"]],
    ]);
    // Of all sources, the SDK with commands only has no installs to list.
    expect(bySource(outside, "").map((sdk) => sdk.plugin)).toEqual(["golang", "nodejs"]);
  });
});

describe("the SDKs that vfox does not manage yet", () => {
  it("are the installs that it could link, those of plugins that are not added too", () => {
    expect(unmanagedCount(system())).toBe(3);
  });
  it("are what the plugins find where the computer says no more", () => {
    expect(unmanagedCount(system({ outside: undefined }))).toBe(1);
    expect(unmanagedCount(null)).toBe(0);
  });
});

describe("the name of a link", () => {
  it("is the one that the computer proposes, or the version, or system", () => {
    expect([linkName(outside[1].installs[0]), linkName({ version: "21", path: "/j", sources: [] }), linkName({ path: "/j", sources: [] })]).toEqual([
      "18.20.4",
      "21",
      "system",
    ]);
  });
  it("takes the source where the computer refuses it, system where only the plugin found the install", () => {
    expect(otherName(outside[1].installs[0])).toBe("18.20.4-nvm");
    expect(otherName({ name: "21.0.4-ms", path: "/j", sources: [{ id: "vfox" }] })).toBe("21.0.4-ms-system");
    expect(otherName({ path: "/j", sources: [{ id: "apt" }] })).toBe("apt");
    expect(otherName({ version: "3", path: "/j", sources: [] })).toBe("3-system");
  });
  it("is asked for as many installs as one task takes", () => {
    const many = Array.from({ length: 120 }, (_, i) => ({ name: String(i), path: "/p/" + i, sources: [] }));
    const requests = linkRequests(many);
    expect(requests).toHaveLength(100);
    expect(requests[0]).toEqual({ version: "0", path: "/p/0" });
  });
});

describe("the installs that a plugin did not report", () => {
  it("are those of other tools, by their folders", () => {
    expect(unreported(system(), "nodejs", [{ version: "18.20.4", path: "/home/u/.nvm/versions/node/v18.20.4" }]).map((i) => i.path)).toEqual(["/usr", "/opt/node"]);
  });
  it("do not have the name of a version that the plugin found by another path", () => {
    expect(unreported(system(), "nodejs", [{ version: "system", path: "/opt/node-link" }]).map((i) => i.path)).toEqual([
      "/home/u/.nvm/versions/node/v18.20.4",
      "/usr",
    ]);
  });
  it("are those of an added plugin only, none from a computer with an older vfox+", () => {
    expect(unreported(system(), "golang", [])).toEqual([]);
    expect(unreported(system({ outside: undefined }), "nodejs", [])).toEqual([]);
    expect(unreported(null, "nodejs", [])).toEqual([]);
  });
});
