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

import { beforeEach, describe, expect, it, vi } from "vitest";
import { api, ApiError, confirmDlg, showError, snack, type OutsideInstall, type RunRequest } from "./api";
import { setLang } from "./i18n";
import { navigate } from "./router";
import { openLinkManual } from "./sdk-dialogs";
import { state } from "./state";
import { addAndLink, installWithVfox, linkInstall, linkSeveral } from "./system";

vi.mock("./api", async (original) => ({
  ...(await original<typeof import("./api")>()),
  api: vi.fn(),
  confirmDlg: vi.fn(),
  showError: vi.fn(),
  snack: vi.fn(),
}));
vi.mock("./data", async (original) => ({ ...(await original<typeof import("./data")>()), loadTasks: vi.fn(async () => {}) }));
vi.mock("./router", () => ({ navigate: vi.fn(), goUp: vi.fn() }));
vi.mock("./sdk-dialogs", () => ({ openLinkManual: vi.fn() }));

const nvm: OutsideInstall = { version: "18.20.4", name: "18.20.4", path: "/home/u/.nvm/versions/node/v18.20.4", sources: [{ id: "nvm", name: "nvm" }] };
const found: OutsideInstall = { version: "21.0.4", name: "21.0.4-ms", path: "/opt/jdk-21", sources: [{ id: "vfox" }] };
const go: OutsideInstall = { version: "1.23.4", name: "1.23.4", path: "/usr/local/go", sources: [{ id: "golang-org", name: "go.dev" }] };
const gone: OutsideInstall = { version: "1.22.10", name: "1.22.10", path: "/home/u/sdk/go1.22.10", sources: [{ id: "go-dl", name: "golang.org/dl" }] };

/** The bodies of the tasks that the page asked for. */
const asked = () => vi.mocked(api).mock.calls.filter(([path]) => path === "/api/tasks").map(([, init]) => JSON.parse(String(init!.body)) as RunRequest);

/** Has the application refuse the tasks that `of` picks, with a 400 and its reason. */
function refuse(of: (task: RunRequest) => boolean, reason: string, status = 400): void {
  vi.mocked(api).mockImplementation(async (_path, init) => {
    const task = JSON.parse(String(init?.body ?? "{}")) as RunRequest;
    if (of(task)) throw new ApiError(reason, status);
    return {};
  });
}

/** What the snack bars said, and whether each stays. */
const said = () => vi.mocked(snack).mock.calls.map(([message, , , stays]) => [message, !!stays]);

beforeEach(() => {
  vi.mocked(api).mockReset().mockResolvedValue({});
  vi.mocked(confirmDlg).mockReset().mockResolvedValue(true);
  vi.mocked(snack).mockReset();
  vi.mocked(showError).mockReset();
  vi.mocked(openLinkManual).mockReset();
  vi.mocked(navigate).mockReset();
  state.environment = "local";
  state.tasks = [];
  state.detail = null;
  setLang("en");
});

describe("linking an install of an added plugin", () => {
  it("asks for the version that the computer proposes", async () => {
    const linked = vi.fn();
    await linkInstall("nodejs", nvm, linked);
    expect(asked()).toEqual([{ operation: "link", sdk: "nodejs", version: "18.20.4", path: nvm.path }]);
    expect(linked).toHaveBeenCalledOnce();
    expect(said()).toEqual([["1 link queued", false]]);
  });
  it("asks for another name, with the reason, where the computer refuses that one", async () => {
    refuse(() => true, "java@21.0.4-ms is installed already: uninstall it first, or choose another name.");
    await linkInstall("java", found);
    expect(openLinkManual).toHaveBeenCalledWith("java", {
      version: "21.0.4-ms-system",
      path: "/opt/jdk-21",
      problem: "java@21.0.4-ms is installed already: uninstall it first, or choose another name.",
      stay: true,
    });
    expect(snack).not.toHaveBeenCalled();
  });
  it("says what else went wrong", async () => {
    refuse(() => true, "vfox timed out", 502);
    await linkInstall("nodejs", nvm);
    expect(showError).toHaveBeenCalledWith("vfox timed out");
    expect(openLinkManual).not.toHaveBeenCalled();
  });
  it("is asked for once while it is on its way", async () => {
    await Promise.all([linkInstall("nodejs", nvm), linkInstall("nodejs", nvm)]);
    expect(asked()).toHaveLength(1);
  });
});

describe("adding a plugin and linking installs", () => {
  it("is one task, whose plugin then links them, which the page says", async () => {
    await addAndLink("golang", [go, gone]);
    expect(asked()).toEqual([
      {
        operation: "addAndLink",
        source: "golang",
        links: [
          { version: "1.23.4", path: "/usr/local/go" },
          { version: "1.22.10", path: "/home/u/sdk/go1.22.10" },
        ],
      },
    ]);
    expect(said()).toEqual([["Adding golang, then linking it", false]]);
  });
  it("says why the computer refuses it", async () => {
    refuse(() => true, "Only plugins of the registry can be added from the browser with their SDKs.");
    await addAndLink("golang", [go]);
    expect(showError).toHaveBeenCalledWith("Only plugins of the registry can be added from the browser with their SDKs.");
    expect(snack).not.toHaveBeenCalled();
  });
  it("is asked for once while it is on its way, or while a task adds the plugin", async () => {
    await Promise.all([addAndLink("golang", [go]), addAndLink("golang", [gone])]);
    expect(asked()).toHaveLength(1);
    state.tasks = [{ id: 1, operation: "addPlugin", sdk: "golang", status: "running", environment: "local" } as (typeof state.tasks)[number]];
    await addAndLink("golang", [gone]);
    expect(asked()).toHaveLength(1);
  });
});

describe("linking the installs that are selected", () => {
  const offers = [
    { sdk: { plugin: "golang", added: false }, install: go },
    { sdk: { plugin: "golang", added: false }, install: gone },
    { sdk: { plugin: "java", added: true }, install: found },
    { sdk: { plugin: "nodejs", added: true }, install: nvm },
  ];

  it("asks first, with each install and the plugins that are added for them", async () => {
    vi.mocked(confirmDlg).mockResolvedValue(false);
    await linkSeveral(offers);
    expect(confirmDlg).toHaveBeenCalledWith(
      "Link 4 SDKs?",
      "vfox links each as a version of its plugin; their files stay where they are.\n\n" +
        "vfox+ adds these plugins first: golang.\n\n" +
        "golang@1.23.4 ← /usr/local/go\ngolang@1.22.10 ← /home/u/sdk/go1.22.10\njava@21.0.4-ms ← /opt/jdk-21\nnodejs@18.20.4 ← " +
        nvm.path,
      "Link",
      false,
    );
    expect(api).not.toHaveBeenCalled();
  });
  it("names the plugins that it adds as the language lists them", async () => {
    setLang("zh");
    vi.mocked(confirmDlg).mockResolvedValue(false);
    await linkSeveral([offers[0], { sdk: { plugin: "maven", added: false }, install: nvm }]);
    expect(vi.mocked(confirmDlg).mock.calls[0][1]).toContain("vfox+ 会先添加这些插件：golang、maven。");
  });
  it("links those of the added plugins one at a time, then adds each other plugin with its installs", async () => {
    await linkSeveral(offers);
    expect(asked()).toEqual([
      { operation: "link", sdk: "java", version: "21.0.4-ms", path: "/opt/jdk-21" },
      { operation: "link", sdk: "nodejs", version: "18.20.4", path: nvm.path },
      {
        operation: "addAndLink",
        source: "golang",
        links: [
          { version: "1.23.4", path: "/usr/local/go" },
          { version: "1.22.10", path: "/home/u/sdk/go1.22.10" },
        ],
      },
    ]);
    expect(said()).toEqual([["2 links queued · Adding golang, then linking it", false]]);
  });
  it("says what the computer refuses, and goes on with the rest", async () => {
    refuse((task) => task.sdk === "java" || task.source === "golang", "taken");
    await linkSeveral(offers);
    expect(asked()).toHaveLength(3);
    expect(said()).toEqual([["1 link queued · java@21.0.4-ms: taken · golang: taken", true]]);
  });
  it("counts no links where every plugin is added first", async () => {
    await linkSeveral(offers.slice(0, 2));
    expect(said()).toEqual([["Adding golang, then linking it", false]]);
  });
  it("asks nothing of another environment than the one that the question was about", async () => {
    vi.mocked(confirmDlg).mockImplementation(async () => {
      state.environment = "wsl:Ubuntu";
      return true;
    });
    await linkSeveral(offers);
    expect(api).not.toHaveBeenCalled();
  });
});

describe("installing a version with vfox", () => {
  it("opens the versions of the plugin to download, searching for it", () => {
    installWithVfox("nodejs", "18.19.1");
    expect(navigate).toHaveBeenCalledWith({ page: "toolchain", sdk: "nodejs", download: true });
    expect([state.detail?.name, state.detail?.query]).toEqual(["nodejs", "18.19.1"]);
  });
  it("lists them all for an install of no known version", () => {
    installWithVfox("nodejs");
    expect(state.detail?.query).toBe("");
  });
});
