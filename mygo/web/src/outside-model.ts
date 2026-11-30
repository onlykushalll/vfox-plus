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

// The installs that other tools made, which GET /api/system says in outside
// (docs/en/dev/remote-protocol.md#sdks-of-the-system): how the page names and filters them, which of them vfox can link,
// and under what names.

import type { Detected, InstallSource, LinkedInstall, OutsideInstall, OutsideSDK, SystemSDKs } from "./api";
import { t, type Key } from "./i18n";

// The sources that the page names in its own words: the computer sends no name for them.
const OWN_SOURCES = new Map<string, Key>([
  ["system", "sourceSystem"],
  ["manual", "sourceManual"],
  ["installer", "sourceInstaller"],
  ["vfox", "sourcePlugin"],
]);

/** The name of a source: its name, which is the same in every language, else the page's for it, else its id. */
export function sourceLabel(source: InstallSource): string {
  if (source.name) return source.name;
  const own = OWN_SOURCES.get(source.id);
  return own ? t(own) : source.id;
}

/** What is said of an install besides where it is: what installed it, what its plugin notes, and that its folder is shared. */
export function installAbout(install: OutsideInstall): string {
  return [...install.sources.map(sourceLabel), install.note, install.shared ? t("systemSharedFolder") : ""].filter(Boolean).join(" · ");
}

/** What an install says below its version: its folder, and what else is said of it. */
export function installLine(install: OutsideInstall): string {
  return [install.path, installAbout(install)].filter(Boolean).join(" · ");
}

/** Whether vfox may link an install: not one whose folder holds other programs too, which it would put on PATH. */
export function linkable(install: OutsideInstall): boolean {
  return !install.shared;
}

/** A source of installs, and how many it has. */
export interface SourceCount {
  source: InstallSource;
  count: number;
}

/** What an install offers: to be linked, after its plugin is added where it is not, or to be installed with vfox. */
export type InstallOffer = "link" | "addAndLink" | "installWithVfox" | "none";

/**
 * What an install of an SDK offers, its plugin added or not: one with a shared folder is installed with vfox instead,
 * and offers nothing while its plugin is not added, which the header of the SDK does.
 */
export function installOffer(added: boolean, install: OutsideInstall): InstallOffer {
  if (linkable(install)) return added ? "link" : "addAndLink";
  return added ? "installWithVfox" : "none";
}

/** What the header of the installs of an SDK offers besides what its installs do. */
export type GroupOffer = "linkAll" | "addAndLinkAll" | "addPlugin" | "none";

/**
 * What the header of an SDK offers: to add its plugin where none of the installs shown can be linked, or to link all of
 * those that are `free` to be, two or more of them, adding the plugin first where it is not added.
 */
export function groupOffer(added: boolean, shown: OutsideInstall[], free: OutsideInstall[]): GroupOffer {
  if (!added && !shown.some(linkable)) return "addPlugin";
  if (free.length < 2) return "none";
  return added ? "linkAll" : "addAndLinkAll";
}

/** The sources of the installs of every SDK, those with the most first and else in the order that they come in. */
export function sourceCounts(sdks: OutsideSDK[]): SourceCount[] {
  const counts = new Map<string, SourceCount>();
  for (const sdk of sdks) {
    for (const install of sdk.installs) {
      for (const source of new Map(install.sources.map((one) => [one.id, one])).values()) {
        const counted = counts.get(source.id);
        if (counted) counted.count++;
        else counts.set(source.id, { source, count: 1 });
      }
    }
  }
  return [...counts.values()].sort((a, b) => b.count - a.count);
}

/** The most sources whose chips are all shown, and the chips that stay shown where there are more of them. */
const SOURCES_SHOWN = 6;
const SOURCES_FOLDED = 5;

/**
 * The sources whose chips are shown, and how many more there are, where there are too many to show them all until the
 * person asks for them (`all`): the first ones, and the chosen one if it is among the others. `foldable` says whether
 * there is anything to show or to fold away.
 */
export function shownSources(counts: SourceCount[], chosen: string, all: boolean): { shown: SourceCount[]; more: number; foldable: boolean } {
  const foldable = counts.length > SOURCES_SHOWN;
  if (!foldable || all) return { shown: counts, more: 0, foldable };
  const shown = counts.filter((one, i) => i < SOURCES_FOLDED || one.source.id === chosen);
  return { shown, more: counts.length - shown.length, foldable };
}

/** The SDKs with their installs of a source, all of them for "", without those that have none. */
export function bySource(sdks: OutsideSDK[], source: string): OutsideSDK[] {
  const filtered = source ? sdks.map((sdk) => ({ ...sdk, installs: sdk.installs.filter((i) => i.sources.some((s) => s.id === source)) })) : sdks;
  return filtered.filter((sdk) => sdk.installs.length > 0);
}

/**
 * How many SDKs of the computer vfox does not manage yet: the installs that it could link, those of plugins that are not
 * added among them, and what the plugins find on a computer with an older vfox+.
 */
export function unmanagedCount(system: SystemSDKs | null): number {
  if (system?.outside) return system.outside.reduce((all, sdk) => all + sdk.installs.filter(linkable).length, 0);
  return (system?.plugins ?? []).reduce((all, plugin) => all + (plugin.found?.length ?? 0), 0);
}

/** The version name that linking an install asks for: the one that the computer proposes. */
export function linkName(install: OutsideInstall): string {
  // The computer proposes none where every name that it would is taken: the version says what to try then.
  return install.name || install.version || "system";
}

/** The name that the dialog proposes where the computer refuses that of an install: with its source, `system` for none. */
export function otherName(install: OutsideInstall): string {
  const first = install.sources[0]?.id;
  // A plugin that alone found the install says nothing of where it is from, as the computer's own names do not.
  const source = !first || first === "vfox" ? "system" : first;
  const stem = install.name || install.version;
  return stem ? stem + "-" + source : source;
}

/** The most installs that one task addAndLink links (mygo/pair). */
const MOST_LINKS = 100;

/** What addAndLink links: the installs under the names that the computer proposes, as many as one task takes. */
export function linkRequests(installs: OutsideInstall[]): LinkedInstall[] {
  return installs.slice(0, MOST_LINKS).map((install) => ({ version: linkName(install), path: install.path }));
}

/** What tells an install apart in the page: its environment, its plugin and its folder. */
export function installKey(environment: string, plugin: string, path: string): string {
  return [environment, plugin, path].join("\u0000");
}

/**
 * The installs of an added plugin that the other tools made, besides those that its detection reported: by their folders,
 * and by the name of a version, which an install that the plugin found by another path of its folder keeps.
 */
export function unreported(system: SystemSDKs | null, plugin: string, detected: Detected[]): OutsideInstall[] {
  const installs = system?.outside?.find((sdk) => sdk.added && sdk.plugin === plugin)?.installs ?? [];
  return installs.filter((install) => !detected.some((found) => found.path === install.path || found.version === install.name));
}
