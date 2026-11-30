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

// <vfox-activity-choice>: the choice of how the overview pictures the installations (mygo/ui/overview.go), in the header
// of their section. It is a connected button group of Material 3 Expressive; where the header has no room for it, even
// without the icons and with the least padding, it is a tonal button with the icon of the choice, which opens a menu of
// them all. It says what was chosen with the event vfox-choose.

import { html, render } from "lit-html";
import { ACTIVITY_MODES, parseMode, type ActivityMode } from "./activity-view";
import { t, tf, type Lang } from "./i18n";
import { openMenu } from "./overlay";
import { icon } from "./ui";

/** The share of the width of the header that the group has at most. */
const SHARE = 0.6;
/**
 * What the group gives up to fit, from what it has at its best to the least that it can be (see the style sheet): icons
 * with 16 and 12 pixels of padding at each side, and no icons with 16, 12 and 8.
 */
const FITS = ["0", "1", "2", "3", "4"];

export class ActivityChoice extends HTMLElement {
  private chosen: ActivityMode = "conveyor";
  private spoken: Lang | null = null;
  private observer: ResizeObserver | null = null;

  /** The mode that is chosen. */
  set mode(mode: ActivityMode) {
    if (mode === this.chosen && this.childElementCount) return;
    this.chosen = parseMode(mode);
    this.draw();
  }

  /** The language that the choice speaks. */
  set language(language: Lang) {
    if (language === this.spoken) return;
    this.spoken = language;
    this.draw();
  }

  connectedCallback(): void {
    // The room of the group is that of the header, which changes with the window.
    this.observer = new ResizeObserver(() => this.fit());
    this.observer.observe(this.header ?? this);
    this.draw();
  }

  disconnectedCallback(): void {
    this.observer?.disconnect();
    this.observer = null;
  }

  private get header(): HTMLElement | null {
    return this.closest<HTMLElement>(".grouphead");
  }

  private draw(): void {
    const current = ACTIVITY_MODES.find((entry) => entry.mode === this.chosen)!;
    const name = tf("activityView", { name: t(current.label) });
    render(
      html`<div class="connected" role="group" aria-label=${name}>
          ${ACTIVITY_MODES.map(
            (entry) => html`<button type="button" data-mode=${entry.mode} aria-pressed=${entry.mode === this.chosen} @click=${() => this.choose(entry.mode)}>
              ${icon(entry.icon, "sm")}<span>${t(entry.label)}</span>
            </button>`,
          )}
        </div>
        <button type="button" class="iconbtn sm tonal modemenu" aria-haspopup="menu" aria-expanded="false" aria-label=${name} title=${name}
          @click=${(event: Event) => this.open(event.currentTarget as HTMLElement)}>${icon(current.icon)}</button>`,
      this,
    );
    this.fit();
  }

  // Gives the group the first of the fits in which the header has the room for it, or else shows the button with the menu.
  private fit(): void {
    const header = this.header;
    const group = this.querySelector<HTMLElement>(".connected");
    if (!this.isConnected || !header || !group) return;
    const room = header.clientWidth * SHARE;
    const found = FITS.find((fit) => {
      this.dataset.fit = fit;
      return group.offsetWidth <= room;
    });
    if (found === undefined) this.dataset.fit = "menu";
  }

  private open(anchor: HTMLElement): void {
    openMenu(
      anchor,
      ACTIVITY_MODES.map((entry) => ({
        id: entry.mode,
        icon: entry.icon,
        label: t(entry.label),
        selected: entry.mode === this.chosen,
        onclick: () => this.choose(entry.mode),
      })),
      { alignEnd: true },
    );
  }

  private choose(mode: ActivityMode): void {
    if (mode !== this.chosen) this.dispatchEvent(new CustomEvent<ActivityMode>("vfox-choose", { detail: mode }));
  }
}

customElements.define("vfox-activity-choice", ActivityChoice);
