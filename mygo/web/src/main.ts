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

import "./theme.css";
import { render } from "lit-html";
import { initChrome, renderChrome } from "./chrome";
import { loadInventory, loadProjects, loadTasks, loadTheme, onInventory, onTasks, outdate, refreshAll, sceneChanged } from "./data";
import { renderDock, seenFailures } from "./dock";
import { el } from "./dom";
import { chosenEnvironment, chosenVfox, initEnvironments, loadEnvironments, renderEnvironments, restoreEnvironment } from "./environments";
import { setLang, systemLang, type Lang } from "./i18n";
import { installerChanged, reconcileInstaller, reconnectInstaller } from "./installer";
import { TWO_PANES, twoPanes } from "./layout";
import { closeMenu, closeSheet, renderSheet } from "./overlay";
import { overviewPage, reconcileOverview } from "./overview";
import { projectsPage, reconcileProjects } from "./projects";
import { registryPage } from "./registry";
import { renderNow, setRenderer, update } from "./render";
import { depthOf, destinationOf, routeHash, type Page, type Route } from "./route";
import { navigate, startRouter } from "./router";
import { eventEnvironment } from "./scope";
import { updateDetail } from "./sdk-data";
import { forgetSettings, loadWeb, reconcileSettings, settingsChanged, settingsPage } from "./settings";
import { reconcileSystem, renderSelectionBar, systemPage } from "./system";
import { setLive, state } from "./state";
import { refreshOutputs, tasksPage, watchTasks } from "./tasks";
import { followAppearance } from "./theme";
import { reconcileToolchain, toolchainPage } from "./toolchain";
import { takeOpening, transition, type Motion } from "./transition";

const PAGES: Record<Page, () => unknown> = {
  overview: overviewPage,
  projects: projectsPage,
  toolchain: toolchainPage,
  registry: registryPage,
  system: systemPage,
  tasks: tasksPage,
  settings: settingsPage,
};

// Asks what the page that is shown needs and does not have yet.
function reconcile(): void {
  reconcileInstaller(chosenVfox(), chosenEnvironment());
  switch (state.route.page) {
    case "overview":
      reconcileOverview();
      break;
    case "projects":
      reconcileProjects();
      break;
    case "toolchain":
      reconcileToolchain();
      break;
    case "system":
      reconcileSystem();
      break;
    case "settings":
      reconcileSettings();
      break;
    case "tasks":
      // Opening the list of the tasks shows every failure.
      seenFailures().see(state.tasks);
      break;
  }
}

function renderAll(): void {
  reconcile();
  renderChrome();
  renderEnvironments();
  const page = state.route.page;
  for (const section of document.querySelectorAll<HTMLElement>("#pages > .page")) {
    section.classList.toggle("active", section.id === "page-" + page);
  }
  render(PAGES[page](), el("page-" + page));
  renderSelectionBar();
  renderDock();
  renderSheet();
}

/** How the page changes from one route to another. */
function motionBetween(from: Route, to: Route, back: boolean): Motion {
  if (to.page === "tasks") return "forward";
  if (from.page === "tasks") return "back";
  if (destinationOf(from) !== destinationOf(to)) return "destination";
  // Beside the list, what the details show fades through in their pane.
  if (twoPanes() && from.page === to.page && (to.page === "projects" || to.page === "toolchain")) return "detail";
  if (to.page === "registry" || to.page === "system") return "forward";
  if (from.page === "registry" || from.page === "system") return to.page === "toolchain" && !to.sdk ? "back" : "forward";
  if (depthOf(to) > depthOf(from)) return "forward";
  if (depthOf(to) < depthOf(from)) return "back";
  return back ? "back" : "detail";
}

// Where each page was scrolled to when it was left.
const scrolls = new Map<string, number>();

function scrollTo(route: Route, back: boolean, motion: Motion): void {
  if (back) {
    window.scrollTo(0, scrolls.get(routeHash(route)) ?? 0);
    return;
  }
  if (motion !== "detail") {
    window.scrollTo(0, 0);
    return;
  }
  // The list keeps its place, and the top of the details is shown.
  const pane = document.querySelector<HTMLElement>("#pages > .page.active .pane-detail");
  if (pane && pane.getBoundingClientRect().top < 0) pane.scrollIntoView({ block: "start" });
}

let started = false;

function applyRoute(route: Route, back: boolean): void {
  const previous = state.route;
  const motion: Motion = started ? motionBetween(previous, route, back) : "none";
  const opening = takeOpening();
  if (started) scrolls.set(routeHash(previous), window.scrollY);
  started = true;
  closeMenu();
  closeSheet();
  transition(
    motion,
    () => {
      state.route = route;
      state.destination = destinationOf(route) ?? state.destination;
      // Without the room for both, the list leaves the plugin that was open: opening it again reads it anew.
      if (route.page === "toolchain" && !route.sdk && !twoPanes()) state.detail = null;
      renderNow();
      scrollTo(route, back, motion);
    },
    // An item of a list grows into the page of its details.
    motion === "forward" && opening
      ? { from: opening, to: () => document.querySelector<HTMLElement>("#pages > .page.active .detailhead") }
      : undefined,
  );
}

// The pages show another environment: they forget what they showed of the last one.
function showEnvironment(): void {
  forgetSettings();
  const route = state.route;
  if (route.page === "projects" && route.project !== null) navigate({ page: "projects", project: null }, { replace: true });
  else if (route.page === "toolchain" && route.sdk !== null) navigate({ page: "toolchain", sdk: null, download: false }, { replace: true });
  update();
  void refreshAll();
}

function connectEvents(): void {
  let es: EventSource;
  try {
    es = new EventSource("/api/events");
  } catch {
    setLive(false);
    return;
  }
  es.onopen = () => setLive(true);
  es.onerror = () => {
    setLive(false);
    es.close();
    window.setTimeout(connectEvents, 3000);
  };
  // The events of another environment than the one that is shown change the list of them only.
  const shown = (event: Event) => eventEnvironment((event as MessageEvent<string>).data) === state.environment;
  es.addEventListener("task", () => {
    // The conveyor carries the installations of every environment.
    sceneChanged();
    void loadTasks();
  });
  es.addEventListener("inventory", (event) => {
    if (!shown(event)) return;
    state.doctor.stale = true;
    settingsChanged();
    sceneChanged();
    outdate("system");
    void loadInventory();
  });
  es.addEventListener("system", (event) => {
    if (shown(event)) outdate("system");
  });
  es.addEventListener("shells", (event) => {
    if (shown(event)) outdate("shells");
  });
  es.addEventListener("installer", (event) => {
    if (shown(event)) installerChanged();
  });
  es.addEventListener("projects", (event) => {
    if (!shown(event)) return;
    sceneChanged();
    void loadProjects();
  });
  es.addEventListener("vfox", (event) => {
    void loadEnvironments();
    if (!shown(event)) return;
    state.doctor.stale = true;
    settingsChanged();
    sceneChanged();
    outdate("system", "shells");
    void loadInventory();
    void loadProjects();
  });
  es.addEventListener("environments", () => {
    void loadEnvironments();
    // The folders that the computer suggests are those of its development containers.
    void loadProjects();
  });
  // The application says "web" when the colour of its scheme changed, too.
  es.addEventListener("web", () => {
    loadWeb();
    void loadTheme();
  });
  es.addEventListener("hello", () => {
    reconnectInstaller();
    void loadTheme();
    void loadEnvironments().then(() => refreshAll());
  });
}

/* boot */
followAppearance();
void loadTheme();
{
  let stored: string | null = null;
  try {
    stored = localStorage.getItem("vfox-plus-lang");
  } catch {
    /* private mode */
  }
  const mode = stored || "system";
  state.langMode = mode;
  setLang(mode === "system" ? systemLang() : (mode as Lang));
}
restoreEnvironment();
setRenderer(renderAll);
initChrome();
initEnvironments(showEnvironment);
onInventory(updateDetail);
onTasks((tasks) => {
  watchTasks(tasks);
  refreshOutputs(tasks);
});
matchMedia(TWO_PANES).addEventListener("change", update);
startRouter(applyRoute);
// The environments come first: the page may have shown one that the computer no longer has.
void loadEnvironments().then(() => refreshAll());
connectEvents();
