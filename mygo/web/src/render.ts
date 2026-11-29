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

// When the page is drawn again. The modules change the state and call update();
// the page is drawn once for all the changes of a turn of the event loop, by the
// renderer that the page set, whose templates lit-html compares with what is
// there, so that the elements stay.

let renderer: () => void = () => {};
let pending = false;

export function setRenderer(draw: () => void): void {
  renderer = draw;
}

/** Draws the page soon: once for all the changes until then. */
export function update(): void {
  if (pending) return;
  pending = true;
  queueMicrotask(() => {
    if (pending) renderNow();
  });
}

/** Draws the page at once, as a transition does. */
export function renderNow(): void {
  pending = false;
  renderer();
}
