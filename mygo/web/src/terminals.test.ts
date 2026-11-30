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
import type { Shell, SystemSDKs } from "./api";
import { setLang } from "./i18n";
import { foundOf, skippedReason } from "./system";
import { blocked, noteText, shellLine, shellName } from "./terminals";

const shell = (over: Partial<Shell>): Shell => ({ id: "bash", family: "bash", name: "Bash", state: "inactive", ...over });

afterEach(() => setLang("en"));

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
