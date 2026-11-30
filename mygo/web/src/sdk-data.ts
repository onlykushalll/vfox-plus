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

// The plugin whose details the toolchain shows: what it says of itself, its
// profile, its aliases, the installs of the computer that it detects and the
// versions that it can install, which are read when they are first shown.

import {
  api,
  ApiError,
  messageOf,
  type Detected,
  type InstalledSdk,
  type PluginInfo,
  type Profile,
  type VersionAlias,
  type VersionEntry,
} from "./api";
import { canDetect } from "./plugin-profile";
import { update } from "./render";
import { state } from "./state";

export type Tab = "versions" | "options";

/** The installs of the computer that a plugin finds. */
export interface Detection {
  status: "idle" | "loading" | "done" | "unsupported" | "error";
  found: Detected[];
  error: string;
}

export interface DetailState {
  name: string;
  tab: Tab;
  info: PluginInfo | null;
  profile: Profile | null;
  /** Whether the application answered for the profile, with none too. */
  profileRead: boolean;
  aliases: VersionAlias[];
  /** Whether the application answered for the aliases, and why not. */
  aliasesRead: boolean;
  aliasesError: string;
  detection: Detection;
  /** Whether the dialog that shows what detection found is open. */
  linking: boolean;
  /** Whether the person changed the tab, which the new one then fades in for. */
  tabChanged: boolean;
  /** The installed versions, as one string, that the profile took apart last. */
  installedKey: string | null;
  // The versions to download.
  versions: VersionEntry[] | null;
  versionsError: string;
  versionsLoading: boolean;
  /** The choice of what a search lists, empty for the default of the profile. */
  search: string;
  facets: Record<string, Record<string, boolean>>;
  query: string;
  limit: number;
  token: number;
}

export const PAGE = 200;

export function installedSdk(name: string): InstalledSdk | undefined {
  return state.inventory?.installed.value?.find((s) => s.Name === name);
}

function emptyDetail(name: string): DetailState {
  return {
    name,
    tab: "versions",
    info: null,
    profile: null,
    profileRead: false,
    aliases: [],
    aliasesRead: false,
    aliasesError: "",
    detection: { status: "idle", found: [], error: "" },
    linking: false,
    tabChanged: false,
    installedKey: null,
    versions: null,
    versionsError: "",
    versionsLoading: false,
    search: "",
    facets: {},
    query: "",
    limit: PAGE,
    token: 0,
  };
}

const path = (name: string, what: string) => "/api/sdks/" + encodeURIComponent(name) + "/" + what;

/** The details of a plugin: those that are shown, or new ones, which are read. */
export function ensureDetail(name: string): DetailState {
  if (state.detail?.name === name) return state.detail;
  const detail = emptyDetail(name);
  state.detail = detail;
  void readDetail(detail);
  return detail;
}

/** Reads what the plugin says of itself, its profile and its aliases again. */
export async function readDetail(detail: DetailState): Promise<void> {
  detail.installedKey = installedSdk(detail.name)?.Versions.join("\n") ?? null;
  const info = (async () => {
    try {
      const answer = (await api(path(detail.name, "info"))) as PluginInfo;
      if (state.detail === detail) detail.info = answer;
    } catch {
      /* the header does without */
    }
    update();
  })();
  await Promise.all([info, readProfile(detail), readAliases(detail)]);
}

export async function readProfile(detail: DetailState): Promise<void> {
  let profile: Profile | null = null;
  try {
    profile = (await api(path(detail.name, "profile"))) as Profile;
  } catch {
    /* a plugin without a profile */
  }
  if (state.detail !== detail) return;
  detail.profile = profile;
  detail.profileRead = true;
  // What the user chose to list is kept by the application, so that the desktop and every browser agree on it.
  const search = profile?.search;
  if (!detail.versionsLoading && detail.versions === null) detail.search = search && search.current !== search.default ? search.current : "";
  update();
}

// The versions are listed without the aliases when vfox does not say them: they are an addition there, and the options
// say why they cannot.
export async function readAliases(detail: DetailState): Promise<void> {
  try {
    const aliases = (await api(path(detail.name, "aliases"))) as VersionAlias[];
    if (state.detail !== detail) return;
    detail.aliases = aliases ?? [];
    detail.aliasesError = "";
  } catch (error) {
    if (state.detail !== detail) return;
    detail.aliasesError = messageOf(error);
  }
  detail.aliasesRead = true;
  update();
}

/** Whether the computer may have installs of the plugin to link: unless it, or its profile, says that it cannot look. */
export function mayDetect(detail: DetailState): boolean {
  return detail.profileRead && canDetect(detail.profile) && detail.detection.status !== "unsupported";
}

/** Has the plugin look for installs on the computer. */
export async function detect(detail: DetailState): Promise<void> {
  if (detail.detection.status === "loading") return;
  detail.detection = { status: "loading", found: detail.detection.found, error: "" };
  update();
  try {
    const found = (await api(path(detail.name, "detect"))) as Detected[];
    if (state.detail !== detail) return;
    detail.detection = { status: "done", found: found ?? [], error: "" };
  } catch (error) {
    if (state.detail !== detail) return;
    detail.detection =
      error instanceof ApiError && error.status === 404
        ? { status: "unsupported", found: [], error: "" }
        : { status: "error", found: [], error: messageOf(error) };
  }
  update();
}

/** The chosen search of the profile, if the plugin has a choice of what it lists. */
export function searchChoice(detail: DetailState) {
  const search = detail.profile?.search;
  if (!search) return null;
  const value = detail.search || search.default;
  return search.choices.find((c) => c.value === value) ?? null;
}

/** Reads the versions that can be downloaded, with the search that is chosen. */
export async function readVersions(detail: DetailState): Promise<void> {
  const token = ++detail.token;
  detail.versions = null;
  detail.versionsError = "";
  detail.facets = {};
  detail.limit = PAGE;
  detail.versionsLoading = true;
  update();
  // Always name the choice, the default too: the list is the one that the button says, whatever another interface chose meanwhile.
  const search = detail.profile?.search;
  const query = search ? "?search=" + encodeURIComponent(detail.search || search.default) : "";
  try {
    const versions = (await api(path(detail.name, "versions") + query)) as VersionEntry[];
    if (state.detail !== detail || detail.token !== token) return;
    detail.versions = versions ?? [];
  } catch (error) {
    if (state.detail !== detail || detail.token !== token) return;
    detail.versionsError = messageOf(error);
  }
  detail.versionsLoading = false;
  update();
}

/**
 * Brings the details up to date with a new inventory: a profile that takes the
 * installed versions apart is read again when they change, and the aliases and
 * the installs that were detected too.
 */
export function updateDetail(): void {
  const detail = state.detail;
  // A vfox that cannot run is not asked: the computer looks for it again for each question about the aliases, and tells
  // of it, which would have the page read the inventory, and ask again, without end.
  const availability = state.inventory?.vfox.availability;
  if (!detail || (availability !== "ready" && availability !== "outdated")) return;
  const key = installedSdk(detail.name)?.Versions.join("\n") ?? null;
  const changed = detail.installedKey !== null && key !== null && key !== detail.installedKey;
  detail.installedKey = key;
  void readAliases(detail);
  if (!changed) return;
  if (detail.profile) void readProfile(detail);
  if (detail.detection.status === "done" || detail.detection.status === "error") {
    // The dialog that is open looks again at once; what else shows it does when it asks.
    if (detail.linking) void detect(detail);
    else detail.detection = { status: "idle", found: [], error: "" };
  }
}
