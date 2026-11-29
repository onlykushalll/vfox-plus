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

// The frame of the page: the navigation of the rail and of the bar, the title of
// the top bar of a phone, and the strip that says that the page reconnects.

import { html, render } from "lit-html";
import { repeat } from "lit-html/directives/repeat.js";
import { el } from "./dom";
import { getLang, t, type Key } from "./i18n";
import { destinationRoute, isSubPage, type Destination } from "./route";
import { navigate } from "./router";
import { state } from "./state";
import { icon } from "./ui";

const DESTINATIONS: { page: Destination; label: Key; line: () => unknown; fill: () => unknown }[] = [
  { page: "overview", label: "overview", line: () => icon("space-dashboard", "line"), fill: () => icon("space-dashboard-fill", "fill") },
  { page: "projects", label: "projects", line: () => icon("folder-code", "line"), fill: () => icon("folder-code-fill", "fill") },
  { page: "toolchain", label: "toolchain", line: () => icon("construction", "line"), fill: () => icon("construction-fill", "fill") },
  { page: "settings", label: "settings", line: () => icon("settings", "line"), fill: () => icon("settings-fill", "fill") },
];

const navigation = () =>
  repeat(
    DESTINATIONS,
    (d) => d.page,
    (d) => html`<button type="button" class="dest" data-tab=${d.page} aria-current=${state.destination === d.page ? "page" : "false"}
      @click=${() => navigate(destinationRoute(d.page))}>
      <span class="pill">${d.line()}${d.fill()}</span><span class="lbl">${t(d.label)}</span>
    </button>`,
  );

export function renderChrome(): void {
  document.documentElement.lang = getLang() === "zh" ? "zh-CN" : "en";
  render(html`${navigation()}`, el("railNav"));
  render(html`${navigation()}`, el("barNav"));
  const route = state.route;
  // The bar of a phone names the destination; a page below it names itself, with its back button.
  el("pageTitle").textContent = t(state.destination);
  document.body.dataset.page = route.page;
  document.body.toggleAttribute("data-sub", isSubPage(route));
  el("offlineText").textContent = t("reconnecting");
  const toggle = el("railToggle");
  toggle.setAttribute("aria-label", t("menu"));
  toggle.title = t("menu");
  el("rail").setAttribute("aria-label", t("navigation"));
  el("barNav").setAttribute("aria-label", t("navigation"));
}

/** Wires the parts of the frame that are not drawn again: the button that widens the rail. */
export function initChrome(): void {
  el("railToggle").onclick = (event) => {
    const expanded = !!el("rail").classList.toggle("expanded");
    const toggle = event.currentTarget as HTMLButtonElement;
    toggle.setAttribute("aria-expanded", String(expanded));
    toggle.querySelector("use")?.setAttribute("href", expanded ? "#i-menu-open" : "#i-menu");
  };
}
