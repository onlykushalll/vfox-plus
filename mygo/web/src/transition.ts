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

// The transitions of the pages (docs/en/dev/design-system.md#transitions), drawn
// with the View Transitions API: the style sheet says how each moves, on the
// springs. A browser without the API gets a plain animation of the new page, and
// a person who asks for less motion gets none.

/**
 * How a change of page moves: between destinations they fade through; from a
 * list to its details and back they share the horizontal axis, and the item that
 * was opened grows into the details; in the details pane beside a list, the
 * details fade through.
 */
export type Motion = "destination" | "forward" | "back" | "detail" | "none";

/** The element that grows from the old page into the new one. */
export interface Container {
  from: HTMLElement | null;
  to: () => HTMLElement | null;
}

type ViewTransition = { finished: Promise<void>; ready: Promise<void>; updateCallbackDone: Promise<void> };
type StartViewTransition = (update: () => void) => ViewTransition;

const NAME = "container";

// The item that opens a page, which the next change of page grows from it.
let opening: HTMLElement | null = null;
// How many transitions the page started: the last one cleans up what they set.
let started = 0;

/** Says that the next change of page opens from this element. */
export function growFrom(element: EventTarget | null): void {
  opening = element instanceof Element ? element.closest<HTMLElement>("[data-container]") : null;
}

/** The element that was set with growFrom, once. */
export function takeOpening(): HTMLElement | null {
  const element = opening;
  opening = null;
  return element?.isConnected ? element : null;
}

function lessMotion(): boolean {
  return matchMedia("(prefers-reduced-motion: reduce)").matches;
}

/** Makes the change of the page that `apply` draws, moving as `motion` says. */
export function transition(motion: Motion, apply: () => void, container?: Container): void {
  if (motion === "none" || lessMotion()) {
    apply();
    return;
  }
  const start = (document as unknown as { startViewTransition?: StartViewTransition }).startViewTransition;
  if (!start) {
    apply();
    animate(motion);
    return;
  }
  const root = document.documentElement;
  const mine = ++started;
  root.dataset.motion = motion;
  const from = container?.from ?? null;
  let to: HTMLElement | null = null;
  if (from) from.style.setProperty("view-transition-name", NAME);
  const running = start.call(document, () => {
    from?.style.removeProperty("view-transition-name");
    apply();
    to = from ? (container?.to() ?? null) : null;
    to?.style.setProperty("view-transition-name", NAME);
  });
  // A transition that the browser skips, such as in a hidden tab, rejects these.
  running.ready.catch(() => {});
  running.updateCallbackDone.catch(() => {});
  running.finished
    .catch(() => {})
    .finally(() => {
      to?.style.removeProperty("view-transition-name");
      if (mine === started) delete root.dataset.motion;
    });
}

// The plain fallback: the new page moves in by the animation that the style sheet gives the motion.
function animate(motion: Motion): void {
  const pages = document.getElementById("pages");
  if (!pages) return;
  const name = "enter-" + motion;
  pages.classList.remove("enter-destination", "enter-forward", "enter-back", "enter-detail");
  // Reading the layout restarts an animation that still runs.
  void pages.offsetWidth;
  pages.classList.add(name);
  const done = (event: AnimationEvent) => {
    if (event.target !== pages) return;
    pages.classList.remove(name);
    pages.removeEventListener("animationend", done);
  };
  pages.addEventListener("animationend", done);
}
