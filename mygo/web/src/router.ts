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

// The history of the page. The address says which page is shown (route.ts), and
// a page that the interface opens is an entry of its own, which the back button
// of the browser leaves again. Each entry remembers how many the page made
// before it, and which one it came from, so that a back button of a page can go
// back in the history where that leads to the page it wants.

import { parseRoute, routeHash, type Route } from "./route";

interface Entry {
  /** The number of entries that the page made before this one. */
  depth: number;
  /** The address of the page that this one was opened from, empty for the first. */
  from: string;
}

const KEY = "vfox";

function entryOf(state: unknown): Entry | null {
  const entry = (state as { [KEY]?: Entry } | null)?.[KEY];
  return entry && typeof entry.depth === "number" ? entry : null;
}

const stateOf = (depth: number, from: string) => ({ [KEY]: { depth, from } });

/** What the page does when the address changes; `back` says whether it went back. */
type Apply = (route: Route, back: boolean) => void;

let apply: Apply = () => {};
// The address that is shown, as routeHash writes it, and the depth of its entry.
let shown = "";
let depth = 0;

function changed(): void {
  const hash = routeHash(parseRoute(location.hash));
  const entry = entryOf(history.state);
  let back = false;
  if (entry) {
    back = entry.depth < depth;
    depth = entry.depth;
  } else if (hash !== shown) {
    // The person changed the address: it is an entry after the page that was shown.
    depth += 1;
    history.replaceState(stateOf(depth, shown), "", location.href);
  }
  if (hash === shown) return;
  shown = hash;
  apply(parseRoute(hash), back);
}

/** Shows the page of the address, and every page that it changes to from here on. */
export function startRouter(onRoute: Apply): void {
  apply = onRoute;
  try {
    history.scrollRestoration = "manual";
  } catch {
    /* a browser that restores the scroll on its own */
  }
  const entry = entryOf(history.state);
  depth = entry?.depth ?? 0;
  if (!entry) history.replaceState(stateOf(0, ""), "", location.href);
  shown = routeHash(parseRoute(location.hash));
  addEventListener("popstate", changed);
  addEventListener("hashchange", changed);
  apply(parseRoute(location.hash), false);
}

/** Opens a page, as a new entry of the history, or in the place of the current one. */
export function navigate(route: Route, options: { replace?: boolean; back?: boolean } = {}): void {
  const hash = routeHash(route);
  if (hash === shown) return;
  if (options.replace) {
    const from = entryOf(history.state)?.from ?? "";
    history.replaceState(stateOf(depth, from), "", hash);
  } else {
    depth += 1;
    history.pushState(stateOf(depth, shown), "", hash);
  }
  shown = hash;
  apply(route, !!options.back);
}

/** Goes back to the page that this one was opened from, or opens `fallback` in its place when there is none. */
export function goBack(fallback: Route): void {
  if ((entryOf(history.state)?.depth ?? 0) > 0) history.back();
  else navigate(fallback, { replace: true, back: true });
}

/** Goes up to a parent page: back in the history when it was opened from there, and in the place of this one otherwise. */
export function goUp(parent: Route): void {
  const entry = entryOf(history.state);
  if (entry && entry.depth > 0 && entry.from === routeHash(parent)) history.back();
  else navigate(parent, { replace: true, back: true });
}
