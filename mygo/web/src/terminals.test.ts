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

import { nothing } from "lit-html";
import { afterEach, describe, expect, it } from "vitest";
import type { Shell, ShellOffer, Shells, SystemSDKs } from "./api";
import { setLang } from "./i18n";
import { emptyRead, state } from "./state";
import { foundOf, skippedReason } from "./system";
import { blocked, noteText, offerLine, shellLine, shellName, terminalsSection } from "./terminals";

const shell = (over: Partial<Shell>): Shell => ({ id: "bash", family: "bash", name: "Bash", state: "inactive", ...over });

afterEach(() => {
  setLang("en");
  state.shells = emptyRead();
});

/** The markup and the values that a template of lit-html holds, the items of a list of repeat drawn as the page does. */
function drawn(part: unknown): string {
  if (part === nothing || part === null || part === undefined || typeof part === "function") return "";
  if (Array.isArray(part)) return part.map(drawn).join("");
  if (typeof part !== "object") return String(part);
  const { strings, values, _$litDirective$: directive } = part as { strings?: string[]; values?: unknown[]; _$litDirective$?: unknown };
  if (directive) {
    const [items, , draw] = values as [unknown[], unknown, (item: unknown, index: number) => unknown];
    return items.map((item, index) => drawn(draw(item, index))).join("");
  }
  return (strings ?? []).map((text, index) => text + (index < (values ?? []).length ? drawn(values![index]) : "")).join("");
}

describe("the shells", () => {
  it("are named as the desktop names them", () => {
    expect(shellName(shell({ family: "cmd", name: "Command Prompt" }))).toBe("Command Prompt");
    expect(shellName(shell({ family: "wsl", name: "Ubuntu" }))).toBe("Ubuntu (WSL)");
    setLang("zh");
    expect(shellName(shell({ family: "cmd", name: "Command Prompt" }))).toBe("命令提示符");
  });
  it("say in a line whether vfox is activated, and what a person should know", () => {
    expect(shellLine(shell({ state: "active", default: true }))).toBe("Activated · Default");
    expect(shellLine(shell({ notes: [{ kind: "executionPolicy", value: "Restricted" }] }))).toBe("Not activated · Needs a step");
    expect(shellLine(shell({ family: "wsl", state: "unknown" }))).toBe("WSL distribution");
    expect(shellLine(shell({ state: "unknown" }))).toBe("Activation unknown");
    expect(blocked(shell({ notes: [{ kind: "globalOnly" }, { kind: "mintty" }] }))).toBe(false);
  });
  it("say their notes", () => {
    expect(noteText({ kind: "loginFile", file: "~/.bash_profile" })).toBe("Login shells do not read ~/.bashrc. Add this line to ~/.bash_profile:");
    expect(noteText({ kind: "new" })).toBe("new");
  });
});

const clink: ShellOffer = {
  id: "clink",
  name: "Clink",
  url: "https://chrisant996.github.io/clink/",
  commands: ["winget install --id chrisant996.Clink -e"],
  notes: [{ kind: "minimumVersion", value: "1.3.10" }],
};

describe("the shells that the computer lacks", () => {
  const read = (shells: Partial<Shells>) => {
    state.shells = { ...emptyRead<Shells>(), value: { vfox: { availability: "ready", version: "1.1.0" }, loading: false, loaded: true, shells: [], ...shells } };
  };

  it("say what a person should know before they get one", () => {
    expect(offerLine(clink)).toBe("For Command Prompt · Version 1.3.10 or newer");
    expect(offerLine({ id: "gitBash", name: "Git Bash", url: "" })).toBe("Part of Git for Windows");
    expect(offerLine({ id: "pwsh", name: "PowerShell", url: "", notes: [{ kind: "communityPackage" }] })).toBe("The community package may be older");
    expect(offerLine({ id: "pwsh", name: "PowerShell", url: "", notes: [{ kind: "microsoftRepository" }] })).toBe("Installed from Microsoft's package repository");
    expect(offerLine({ id: "bash", name: "Bash", url: "", commands: ["brew install bash"] })).toBe("");
    setLang("zh");
    expect(offerLine(clink)).toBe("供命令提示符使用 · 需要 1.3.10 或更高版本");
  });

  it("are folded away after the shells, each with a link to its official page and its commands", () => {
    read({ shells: [shell({})], available: [clink, { id: "nushell", name: "Nushell", url: "https://www.nushell.sh/book/installation.html" }] });
    const page = drawn(terminalsSection());
    expect(page.indexOf('data-shell=bash')).toBeLessThan(page.indexOf("More shells"));
    expect(page).toContain("Clink, Nushell");
    expect(page).toContain("aria-expanded=false");
    expect(page).toContain("href=https://chrisant996.github.io/clink/");
    expect(page).toContain('target="_blank" rel="noopener noreferrer" aria-label=Download Clink');
    expect(page).toContain("winget install --id chrisant996.Clink -e");
    // Nushell has no command here, only its page.
    expect(page.match(/class="cmdbox"/g)).toHaveLength(1);
  });

  it("link to no address that is not of the web", () => {
    read({ available: [{ ...clink, url: "javascript:alert(1)" }] });
    const page = drawn(terminalsSection());
    expect(page).not.toContain("javascript:");
    expect(page).not.toContain("data-download");
  });

  it("are offered where the computer has no shell at all", () => {
    read({ available: [clink] });
    const page = drawn(terminalsSection());
    expect(page).toContain("No shells were found.");
    expect(page).toContain("More shells");
  });

  it("are nothing where an older application says nothing of them", () => {
    read({ shells: [shell({})] });
    expect(drawn(terminalsSection())).not.toContain("More shells");
    read({});
    expect(terminalsSection()).toBe(nothing);
  });
});

describe("the SDKs of the system", () => {
  const system: SystemSDKs = {
    vfox: { version: "1.1.0", availability: "ready" },
    scanning: false,
    plugins: [
      { plugin: "java", state: "done", found: [{ version: "21", path: "/opt/jdk" }], skipped: [] },
      { plugin: "mvn2", state: "unsupported", found: [], skipped: [] },
    ],
    suggestions: [],
  };
  it("are what the plugins find, each under its plugin", () => {
    expect(foundOf(system)).toEqual([{ plugin: "java", version: "21", path: "/opt/jdk" }]);
    expect(foundOf(null)).toEqual([]);
  });
  it("say why vfox leaves some out", () => {
    expect(skippedReason({ version: "17", reason: "installed", existing: "17.0.9", message: "m" })).toBe("17.0.9 is installed already");
    expect(skippedReason({ version: "17", reason: "linked", existing: "system", message: "m" })).toBe("Linked as system already");
    expect(skippedReason({ version: "lts", reason: "alias", message: "m" })).toBe("lts is an alias");
    expect(skippedReason({ version: "1", reason: "other", message: "as vfox says" })).toBe("as vfox says");
  });
});
