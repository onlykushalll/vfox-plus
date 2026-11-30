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

// Where the calls of the page go for the environment that it shows
// (docs/en/dev/remote-protocol.md#environments).

/** The ID of the computer itself among the environments. */
export const LOCAL = "local";

// The calls about vfox, which every environment has under its own route.
const SCOPED = /^\/api\/(inventory|doctor|plugins|settings|config|projects|projects\/install|scene|system|shells|vfox\/installer)$/;

/**
 * The address of a call of the page. The calls about vfox go to the routes of the
 * environment that is shown; the tasks are listed, and their finished ones
 * forgotten, for every environment; and everything else is of the computer.
 */
export function scopedPath(path: string, method: string, environment: string): string {
  const route = path.split("?")[0];
  if ((route === "/api/tasks" && method === "GET") || route === "/api/tasks/finished") {
    return path + (path.includes("?") ? "&" : "?") + "environment=all";
  }
  if (environment === LOCAL) return path;
  if (route === "/api/tasks" || SCOPED.test(route) || route.startsWith("/api/sdks/")) {
    return "/api/environments/" + encodeURIComponent(environment) + path.slice("/api".length);
  }
  return path;
}

/** The environment that the data of an event names: the computer when it names none. */
export function eventEnvironment(data: string): string {
  try {
    const named = (JSON.parse(data) as { environment?: unknown }).environment;
    return typeof named === "string" && named !== "" ? named : LOCAL;
  } catch {
    return LOCAL;
  }
}
