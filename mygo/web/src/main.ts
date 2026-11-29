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
import { api, showError } from "./api";
import { el, esc } from "./dom";
import { initEnvironments, loadEnvironments, renderEnvironments, restoreEnvironment } from "./environments";
import { setLang, systemLang, t } from "./i18n";
import { currentRoute, switchTab } from "./router";
import { eventEnvironment } from "./scope";
import { setLive, state, type TabName } from "./state";
import { renderHome, initHome } from "./home";
import { initPlugins, renderPlugins } from "./plugins";
import { initSdks, renderSdks, showDetail, showList, updateDetail } from "./sdks";
import { initSettings, loadWeb, renderSettings, wireLanguageSegs } from "./settings";
import { initTasks, renderTasks, watchTasks } from "./tasks";

// The static labels of the chrome, in the current language.
function setText(id: string, text: string): void {
  const e = document.getElementById(id);
  if (e) e.textContent = text;
}

export function renderChrome(): void {
  const names: Record<TabName, string> = {
    home: t("home"),
    sdks: t("sdks"),
    plugins: t("plugins"),
    tasks: t("tasks"),
    settings: t("settings"),
  };
  document.querySelectorAll(".dest").forEach((b) => {
    const s = b.querySelector(".lbl");
    const tab = (b as HTMLButtonElement).dataset.tab as TabName | undefined;
    if (s && tab && names[tab]) s.textContent = names[tab];
  });
  // Each page names itself once; the top bar carries the name on phones only.
  setText("homeTitle", "vfox+");
  setText("h-installed", t("sdks"));
  setText("h-add", t("plugins"));
  setText("addPluginLabel", t("addFromSource"));
  setText("h-tasks", t("tasksH"));
  setText("h-settings", t("settings"));
  setText("h-web", t("webH"));
  setText("h-gui", t("app"));
  setText("h-config", t("config"));
  setText("l-vfox", t("vfoxExecutable"));
  setText("l-lang", t("applicationLanguage"));
  setText("l-pageLang", t("pageLang"));
  setText("l-env", t("extraEnv"));
  setText("h-active", t("active"));
  setText("h-doctor", t("doctorTitle"));
  const langSystem = t("langSystem");
  const langSystemButton = document.querySelector('#langSeg [data-l="system"]');
  if (langSystemButton) langSystemButton.textContent = langSystem;
  const pageSystemButton = document.querySelector('#pageLangSeg [data-l="system"]');
  if (pageSystemButton) pageSystemButton.textContent = langSystem;
  document.querySelectorAll("#pageLangSeg button").forEach((b) =>
    b.setAttribute("aria-pressed", String((b as HTMLButtonElement).dataset.l === state.langMode)),
  );
  const updateAll = document.querySelector("#updateAllBtn span");
  if (updateAll) updateAll.textContent = t("updateAll");
  const saveVfox = document.getElementById("saveVfox");
  if (saveVfox) saveVfox.textContent = t("save");
  const saveEnv = document.getElementById("saveEnv");
  if (saveEnv) saveEnv.textContent = t("save");
  const clear = document.querySelector("#clearBtn span");
  if (clear) clear.textContent = t("clear");
  document.querySelectorAll("#fabAdd span:last-child, #fabAddM span:last-child").forEach((e) => {
    e.textContent = t("add");
  });
  (document.getElementById("sdkSearch") as HTMLInputElement).placeholder = t("searchSdks");
  (document.getElementById("pluginSearch") as HTMLInputElement).placeholder = t("searchPlugins");
  setText("offlineText", t("reconnecting"));
  setText("h-shell", t("shellTitle"));
  setText("shellScriptLabel", t("shellGetScript"));
  const pageTitle = document.getElementById("pageTitle");
  if (pageTitle) pageTitle.textContent = t(state.tab === "sdks" ? "sdks" : state.tab || "home");
  renderEnvironments();
}

/* The data of the page: inventory, tasks, and the detail that is open. */
export async function refresh(full: boolean): Promise<void> {
  // An answer about another environment than the one that is shown by then is dropped.
  const environment = state.environment;
  try {
    const inv = await api("/api/inventory");
    if (environment !== state.environment) return;
    state.inventory = inv;
    renderHome(inv);
    renderSdks();
    renderPlugins();
    renderSettings();
    renderEnvironments();
    const sub = document.getElementById("homeSub");
    if (sub) sub.textContent = inv.vfox.version ? "vfox " + inv.vfox.version : t("vfoxMissing");
  } catch (e) {
    showError(e instanceof Error ? e.message : String(e));
  }
  try {
    const tasks = await api("/api/tasks");
    watchTasks(tasks);
    state.tasks = tasks;
    renderTasks();
  } catch (e) {
    showError(e instanceof Error ? e.message : String(e));
  }
  if (full && state.detail) showDetail(state.detail.name, true);
  else if (state.detail) updateDetail();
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
  es.addEventListener("task", () => refresh(false));
  es.addEventListener("inventory", (event) => {
    if (shown(event)) refresh(false);
  });
  es.addEventListener("vfox", (event) => {
    loadEnvironments();
    if (shown(event)) refresh(false);
  });
  es.addEventListener("environments", () => loadEnvironments());
  es.addEventListener("web", () => loadWeb());
  es.addEventListener("hello", () => loadEnvironments().then(() => refresh(true)));
}

// The pages show another environment: they forget what they showed of the last one.
function showEnvironment(): void {
  const loading = '<p class="muted">' + esc(t("loading")) + "</p>";
  (["homeActive", "homeDoctor", "sdkList", "pluginList", "configList"] as const).forEach((id) => (el(id).innerHTML = loading));
  el("shellCard").hidden = true;
  el("sdkDetail").innerHTML = "";
  const sub = document.getElementById("homeSub");
  if (sub) sub.textContent = t("loading");
  document.querySelector("#tab-sdks")?.classList.remove("detail-open");
  if (location.hash.startsWith("#/sdk/")) location.hash = "#/sdks";
  refresh(true);
}

function route(): void {
  const r = currentRoute();
  if (r.sdk) {
    showDetail(decodeURIComponent(r.sdk), false);
    switchTab("sdks", false);
    return;
  }
  // The page first, so that the list of the SDKs knows that it is the one that is shown (it opens a plugin beside itself).
  switchTab(r.tab, false);
  if (r.tab === "sdks") showList(false);
}

function applyTheme(): void {
  const dark = window.matchMedia("(prefers-color-scheme: dark)").matches;
  document.documentElement.dataset.theme = dark ? "dark" : "light";
}

/* boot */
applyTheme();
try {
  window.matchMedia("(prefers-color-scheme: dark)").addEventListener("change", applyTheme);
} catch {
  /* older browsers */
}
{
  let stored: string | null = null;
  try {
    stored = localStorage.getItem("vfox-plus-lang");
  } catch {
    /* private mode */
  }
  const mode = stored || "system";
  state.langMode = mode;
  setLang(mode === "system" ? systemLang() : (mode as "en" | "zh"));
}
restoreEnvironment();
renderChrome();
wireLanguageSegs(renderChrome, refresh);
initEnvironments(showEnvironment);
initHome();
initSdks();
initPlugins();
initTasks();
initSettings();
document.querySelectorAll(".dest").forEach((b) => {
  (b as HTMLButtonElement).onclick = () => {
    const tab = (b as HTMLButtonElement).dataset.tab;
    if (tab === "sdks") location.hash = "#/sdks";
    else location.hash = "#/" + tab;
  };
});
(["fabAdd", "fabAddM"] as const).forEach((id) => {
  const f = document.getElementById(id) as HTMLButtonElement | null;
  if (f)
    f.onclick = () => {
      location.hash = "#/plugins";
      window.setTimeout(() => (document.getElementById("addSource") as HTMLInputElement).focus(), 60);
    };
});
(document.getElementById("railToggle") as HTMLButtonElement).onclick = (event) => {
  const expanded = !!document.getElementById("rail")?.classList.toggle("expanded");
  const toggle = event.currentTarget as HTMLButtonElement;
  toggle.setAttribute("aria-expanded", String(expanded));
  toggle.querySelector("use")?.setAttribute("href", expanded ? "#i-menu-open" : "#i-menu");
};
addEventListener("hashchange", route);
addEventListener("popstate", route);
route();
// The environments come first: the page may have shown one that the computer no longer has.
loadEnvironments().then(() => refresh(true));
connectEvents();
