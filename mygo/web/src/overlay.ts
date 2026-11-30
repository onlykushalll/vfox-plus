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

// What lies over the pages: the menu of a button, and the sheet that is a dialog
// with a form. Both are templates of lit-html, which the page draws again with
// the rest, so that a sheet can show what arrives while it is open.

import { html, nothing, render } from "lit-html";
import { keyed } from "lit-html/directives/keyed.js";
import { repeat } from "lit-html/directives/repeat.js";
import { update } from "./render";
import { icon } from "./ui";

export interface MenuItem {
  id?: string;
  icon: string;
  label: string;
  danger?: boolean;
  /** Set on the entries of a menu of choices: whether this one holds the choice. */
  selected?: boolean;
  onclick?: () => void;
}

// The button that opened the menu, which gets the focus back.
let opener: HTMLElement | null = null;

const menuElement = () => document.getElementById("menu");

/** Opens a menu under `anchor`, whose end the menu aligns with where `alignEnd`, as for a button at the end of a row. */
export function openMenu(anchor: Element, items: MenuItem[], { alignEnd = false } = {}): void {
  const menu = menuElement();
  if (!menu) return;
  closeMenu();
  opener = anchor as HTMLElement;
  render(
    html`${repeat(
      items,
      (item) => item.label,
      (item) => html`<button type="button" role=${item.selected === undefined ? "menuitem" : "menuitemradio"}
        aria-checked=${item.selected === undefined ? nothing : String(item.selected)} class=${item.danger ? "danger" : ""} data-item=${item.id ?? ""}
        @click=${() => {
          closeMenu();
          // A dialog that the item opens gives the focus back to the button of the menu.
          opener?.focus({ preventScroll: true });
          item.onclick?.();
        }}>${icon(item.icon)}<span>${item.label}</span></button>`,
    )}`,
    menu,
  );
  menu.classList.add("open");
  anchor.setAttribute("aria-expanded", "true");
  // Under the button, and over it where there is no room under it.
  const box = anchor.getBoundingClientRect();
  const width = Math.max(220, menu.offsetWidth);
  const height = menu.offsetHeight;
  const x = Math.min(alignEnd ? box.right - width : box.left, window.innerWidth - width - 8);
  let y = box.bottom + 6;
  if (y + height > window.innerHeight - 8) y = Math.max(8, box.top - height - 6);
  menu.style.minWidth = width + "px";
  menu.style.left = Math.max(8, x) + "px";
  menu.style.top = y + "px";
  // The focus starts on the choice of a menu of choices, and else on the first entry.
  (menu.querySelector<HTMLElement>('button[aria-checked="true"]') ?? menu.querySelector<HTMLElement>("button"))?.focus({ preventScroll: true });
  window.setTimeout(() => {
    document.addEventListener("click", closeMenu, { once: true });
    document.addEventListener("keydown", menuKeys);
  }, 0);
}

function menuKeys(event: KeyboardEvent): void {
  const menu = menuElement();
  if (!menu?.classList.contains("open")) return;
  if (event.key === "Escape" || event.key === "Tab") {
    const to = opener;
    closeMenu();
    to?.focus({ preventScroll: true });
    if (event.key === "Escape") event.preventDefault();
    return;
  }
  if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return;
  event.preventDefault();
  const buttons = [...menu.querySelectorAll<HTMLElement>("button")];
  const at = buttons.indexOf(document.activeElement as HTMLElement);
  const step = event.key === "ArrowDown" ? 1 : -1;
  buttons[(at + step + buttons.length) % buttons.length]?.focus();
}

export function closeMenu(): void {
  document.removeEventListener("click", closeMenu);
  document.removeEventListener("keydown", menuKeys);
  opener?.setAttribute("aria-expanded", "false");
  menuElement()?.classList.remove("open");
}

/** A dialog with a form, over the pages. */
export interface Sheet {
  title: () => string;
  icon?: string;
  /** What the sheet shows; it is drawn again with the page. */
  body: (close: () => void) => unknown;
  onClose?: () => void;
}

let current: { sheet: Sheet; key: number } | null = null;
let opened = 0;
// What had the focus before the sheet opened.
let before: HTMLElement | null = null;

const scrim = () => document.getElementById("sheet");

function onEscape(event: KeyboardEvent): void {
  if (event.key === "Escape" && !document.getElementById("scrim")?.classList.contains("open")) closeSheet();
}

/** Opens a sheet, in the place of one that is open; the result closes it. */
export function openSheet(sheet: Sheet): () => void {
  const element = scrim();
  if (!element) return () => {};
  if (!current) before = document.activeElement as HTMLElement | null;
  current?.sheet.onClose?.();
  const key = ++opened;
  current = { sheet, key };
  element.classList.add("open");
  element.onclick = (event) => {
    if (event.target === element) closeSheet();
  };
  document.addEventListener("keydown", onEscape);
  renderSheet();
  window.setTimeout(() => {
    if (current?.key === key) element.querySelector<HTMLElement>("[data-autofocus]")?.focus();
  }, 50);
  update();
  return () => {
    if (current?.key === key) closeSheet();
  };
}

export function closeSheet(): void {
  const element = scrim();
  if (!current || !element) return;
  const sheet = current.sheet;
  current = null;
  element.classList.remove("open");
  element.onclick = null;
  document.removeEventListener("keydown", onEscape);
  renderSheet();
  sheet.onClose?.();
  if (before?.isConnected) before.focus({ preventScroll: true });
  before = null;
}

/** Whether a sheet is open. */
export function sheetOpen(): boolean {
  return current !== null;
}

export function renderSheet(): void {
  const box = document.getElementById("sheetBody");
  const title = document.getElementById("sheetTitle");
  const mark = document.getElementById("sheetIcon");
  if (!box || !title || !mark) return;
  if (!current) {
    render(nothing, box);
    return;
  }
  const { sheet, key } = current;
  title.textContent = sheet.title();
  render(sheet.icon ? icon(sheet.icon) : nothing, mark);
  render(keyed(key, sheet.body(closeSheet)), box);
}
