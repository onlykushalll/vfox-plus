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

// The pages of the web interface and their addresses: #/overview, #/projects,
// #/project/<folder>, #/toolchain, #/sdk/<name>, #/sdk/<name>/download,
// #/registry, #/system, #/tasks and #/settings. The addresses of the earlier pages lead
// where those pages went.

/** The destinations of the navigation. */
export type Destination = "overview" | "projects" | "toolchain" | "settings";

export type Route =
  | { page: "overview" }
  /** The projects, and the one that is open, by its folder. */
  | { page: "projects"; project: string | null }
  /** The toolchain, the plugin that is open, and whether it lists the versions to download. */
  | { page: "toolchain"; sdk: string | null; download: boolean }
  | { page: "registry" }
  /** The SDKs of the system that vfox does not manage yet. */
  | { page: "system" }
  | { page: "tasks" }
  | { page: "settings" };

export type Page = Route["page"];

function decoded(text: string): string {
  try {
    return decodeURIComponent(text);
  } catch {
    return text;
  }
}

/** The page of an address of the page, such as `#/sdk/java`; the overview for one that is none. */
export function parseRoute(hash: string): Route {
  const parts = hash.replace(/^#/, "").replace(/^\//, "").split("/");
  const [first, second = "", third = ""] = parts;
  switch (first) {
    case "projects":
      return { page: "projects", project: null };
    case "project":
      return { page: "projects", project: decoded(parts.slice(1).join("/")) || null };
    case "toolchain":
    case "sdks":
      return { page: "toolchain", sdk: null, download: false };
    case "sdk":
      return { page: "toolchain", sdk: decoded(second) || null, download: !!second && third === "download" };
    case "registry":
    case "plugins":
      return { page: "registry" };
    case "system":
      return { page: "system" };
    case "tasks":
      return { page: "tasks" };
    case "settings":
      return { page: "settings" };
    default:
      return { page: "overview" };
  }
}

/** The address of a page. */
export function routeHash(route: Route): string {
  switch (route.page) {
    case "projects":
      return route.project ? "#/project/" + encodeURIComponent(route.project) : "#/projects";
    case "toolchain":
      if (!route.sdk) return "#/toolchain";
      return "#/sdk/" + encodeURIComponent(route.sdk) + (route.download ? "/download" : "");
    default:
      return "#/" + route.page;
  }
}

/** The destination that a page belongs to; none for the tasks, which are reached from anywhere. */
export function destinationOf(route: Route): Destination | null {
  switch (route.page) {
    case "registry":
    case "system":
      return "toolchain";
    case "tasks":
      return null;
    default:
      return route.page;
  }
}

/** The page that the back button of a page leads to, when the page was not opened from another one. */
export function parentRoute(route: Route): Route {
  switch (route.page) {
    case "projects":
      return { page: "projects", project: null };
    case "toolchain":
      return route.sdk && route.download
        ? { page: "toolchain", sdk: route.sdk, download: false }
        : { page: "toolchain", sdk: null, download: false };
    case "registry":
    case "system":
      return { page: "toolchain", sdk: null, download: false };
    default:
      return { page: "overview" };
  }
}

/** The root page of a destination. */
export function destinationRoute(destination: Destination): Route {
  switch (destination) {
    case "projects":
      return { page: "projects", project: null };
    case "toolchain":
      return { page: "toolchain", sdk: null, download: false };
    default:
      return { page: destination };
  }
}

/** Whether a page is below the first page of its destination: it has a back button. */
export function isSubPage(route: Route): boolean {
  return (
    route.page === "tasks" ||
    route.page === "registry" ||
    route.page === "system" ||
    (route.page === "projects" && route.project !== null) ||
    (route.page === "toolchain" && route.sdk !== null)
  );
}

/** How deep a page is in its destination, which says whether a change of page goes forward or back. */
export function depthOf(route: Route): number {
  if (route.page === "toolchain") return route.sdk ? (route.download ? 2 : 1) : 0;
  if (route.page === "projects") return route.project ? 1 : 0;
  return route.page === "registry" || route.page === "system" || route.page === "tasks" ? 1 : 0;
}
