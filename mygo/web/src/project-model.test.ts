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
import type { Project, ProjectTool, Projects, Task } from "./api";
import { setLang } from "./i18n";
import {
  defaultProject,
  findProject,
  installableTools,
  isInstallable,
  isMissing,
  missingList,
  missingTitle,
  projectsUsing,
  projectState,
  projectsWithFile,
  projectsWithMissing,
  toolDetail,
  summarize,
  toolInUse,
  toolsInOrder,
  toolTask,
} from "./project-model";
import { LOCAL } from "./scope";

const fine: ProjectTool = { sdk: "java", required: "25.0.1+9-tem", current: "25.0.1+9-tem", plugin: true };
const absent: ProjectTool = { sdk: "golang", required: "1.27.0", plugin: true };
const stranger: ProjectTool = { sdk: "python", required: "3.13.1", plugin: false };
const other: ProjectTool = { sdk: "nodejs", required: "22", plugin: true, candidates: ["22.21.0", "22.20.0"] };

const project = (name: string, tools: ProjectTool[], more: Partial<Project> = {}): Project => ({
  path: "/work/" + name,
  name,
  source: "added",
  loading: false,
  file: true,
  tools,
  missing: tools.filter((tool) => !tool.current).length,
  ...more,
});

const list: Projects = {
  projects: [
    project("done", [fine]),
    project("shop", [fine, absent, stranger, other]),
    project("empty", [], { file: false }),
    project("gone", [], { file: false, error: "the folder is not there" }),
  ],
  suggestions: [],
};

afterEach(() => setLang("en"));

describe("the tools of a project", () => {
  it("are missing when vfox puts no version in effect", () => {
    expect([fine, absent, stranger, other].map(isMissing)).toEqual([false, true, true, true]);
  });
  it("can be installed when no installed version stands for the required one", () => {
    expect([fine, absent, stranger, other].map(isInstallable)).toEqual([false, true, true, false]);
    expect(installableTools(list.projects[1])).toEqual([absent, stranger]);
  });
  it("say what is in effect, or what it takes", () => {
    expect([fine, absent, stranger, other].map(toolDetail)).toEqual([
      "Uses 25.0.1+9-tem",
      "Not installed",
      "Plugin not added",
      "Installed: 22.21.0, 22.20.0",
    ]);
    setLang("zh");
    expect(toolDetail(other)).toBe("已装：22.21.0、22.20.0");
    expect(toolDetail(absent)).toBe("未安装");
  });
  it("are listed in use with the version in effect, or the one that is required and missing", () => {
    expect(toolInUse(fine)).toEqual({ text: "java 25.0.1+9-tem", missing: false });
    expect(toolInUse(other)).toEqual({ text: "nodejs 22", missing: true });
  });
});

describe("the tools of a row", () => {
  it("name what is missing first, and the first of many, counting the rest", () => {
    expect(toolsInOrder([fine, absent, stranger]).map((tool) => tool.sdk)).toEqual(["golang", "python", "java"]);
    expect(summarize([1, 2, 3, 4])).toEqual({ named: [1, 2, 3, 4], more: 0 });
    expect(summarize([1, 2, 3, 4, 5])).toEqual({ named: [1, 2, 3], more: 2 });
  });
});

describe("the state of a project", () => {
  it("is the first thing that matters of an error, its load, its file and what it misses", () => {
    expect(projectState(list.projects[3])).toEqual({ text: "the folder is not there", error: true });
    expect(projectState(project("new", [], { loading: true }))).toEqual({ text: "Loading…", error: false });
    expect(projectState(list.projects[2])).toEqual({ text: "No .vfox.toml", error: false });
    expect(projectState(list.projects[1])).toEqual({ text: "3 missing", error: true });
    expect(projectState(list.projects[0])).toEqual({ text: "1 tool", error: false });
    expect(projectState(project("two", [fine, { ...fine, sdk: "maven" }]))).toEqual({ text: "2 tools", error: false });
  });
  it("is in the language of the page", () => {
    setLang("zh");
    expect(projectState(list.projects[1]).text).toBe("缺 3 个版本");
    expect(projectState(list.projects[0]).text).toBe("1 个工具");
  });
});

describe("what needs attention", () => {
  it("are the projects that miss versions", () => {
    expect(projectsWithMissing(list).map((p) => p.name)).toEqual(["shop"]);
    expect(projectsWithMissing(null)).toEqual([]);
  });
  it("is titled with the project and the number, in the singular for one", () => {
    expect(missingTitle(list.projects[1])).toBe("shop: 3 versions are missing");
    expect(missingTitle(project("one", [absent]))).toBe("one: 1 version is missing");
    setLang("zh");
    expect(missingTitle(list.projects[1])).toBe("shop 缺少 3 个版本");
  });
  it("lists the versions that are missing", () => {
    expect(missingList(list.projects[1])).toBe("golang 1.27.0, python 3.13.1, nodejs 22");
    setLang("zh");
    expect(missingList(list.projects[1])).toBe("golang 1.27.0、python 3.13.1、nodejs 22");
  });
});

describe("the projects", () => {
  it("that have a .vfox.toml are in use", () => {
    expect(projectsWithFile(list).map((p) => p.name)).toEqual(["done", "shop"]);
  });
  it("name those that use a version", () => {
    expect(projectsUsing(list, "java", "25.0.1+9-tem")).toEqual(["done", "shop"]);
    expect(projectsUsing(list, "nodejs", "22.21.0")).toEqual([]);
    expect(projectsUsing(null, "java", "25.0.1+9-tem")).toEqual([]);
  });
  it("are found by their folder", () => {
    expect(findProject(list, "/work/shop")?.name).toBe("shop");
    expect(findProject(list, "/work/none")).toBeUndefined();
    expect(findProject(list, null)).toBeUndefined();
  });
  it("show the first that misses a version beside the list, else the first", () => {
    expect(defaultProject(list)?.name).toBe("shop");
    expect(defaultProject({ projects: [list.projects[0], list.projects[2]], suggestions: [] })?.name).toBe("done");
    expect(defaultProject(null)).toBeUndefined();
  });
});

describe("toolTask", () => {
  const task = (more: Partial<Task>): Task => ({
    id: 1,
    status: "running",
    operation: "install",
    sdk: "golang",
    version: "1.27.0",
    progress: null,
    errorMessage: "",
    commandLine: "",
    droppedLines: 0,
    hasFullLog: false,
    log: [],
    ...more,
  });

  it("is the task that installs the required version", () => {
    expect(toolTask([task({})], LOCAL, absent, "/work/app")).toBeDefined();
    expect(toolTask([task({ operation: "installUse", status: "queued" })], LOCAL, absent, "/work/app")).toBeDefined();
  });
  it("is the task that uses one of the candidates in the project", () => {
    const use = task({ operation: "use", sdk: "nodejs", version: "22.20.0", path: "/work/app" });
    expect(toolTask([use], LOCAL, other, "/work/app")).toBe(use);
    expect(toolTask([use], LOCAL, other, "/work/web")).toBeUndefined();
    expect(toolTask([task({ operation: "use", sdk: "nodejs", version: "20.0.0", path: "/work/app" })], LOCAL, other, "/work/app")).toBeUndefined();
  });
  it("is the task that removes the tool from the project", () => {
    const unuse = task({ operation: "unuse", sdk: "nodejs", version: "", path: "/work/app" });
    expect(toolTask([unuse], LOCAL, other, "/work/app")).toBe(unuse);
    expect(toolTask([unuse], LOCAL, other, "/work/web")).toBeUndefined();
  });
  it("is of the environment, goes on and is of the tool", () => {
    expect(toolTask([task({ environment: "container:abc" })], LOCAL, absent, "/work/app")).toBeUndefined();
    expect(toolTask([task({ environment: "container:abc" })], "container:abc", absent, "/work/app")).toBeDefined();
    expect(toolTask([task({ status: "succeeded" })], LOCAL, absent, "/work/app")).toBeUndefined();
    expect(toolTask([task({ sdk: "java" })], LOCAL, absent, "/work/app")).toBeUndefined();
    expect(toolTask([task({ operation: "uninstall" })], LOCAL, absent, "/work/app")).toBeUndefined();
  });
});
