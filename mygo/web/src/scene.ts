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

// What the pictures of the overview show (GET /api/scene, mygo/state/scene): the conveyor of the installations and the map
// of an environment, and what the page says of them (docs/en/dev/remote-protocol.md#scene).

import type { TaskStatus } from "./api";
import { t, tf, type Key } from "./i18n";

/** The stage that vfox said an installation reached. */
export type Stage = "resolve" | "download" | "verify" | "unpack" | "done";

/** An installation on the conveyor. */
export interface Parcel {
  task: number;
  environment: string;
  sdk: string;
  version: string;
  status: TaskStatus;
  /** Left out before vfox said any. */
  stage?: Stage;
  /** How far the download has come, from 0 to 1. */
  progress?: number;
  line?: string;
  error?: string;
}

/** The installation that runs, those that wait, the oldest first, and the latest that ended, the newest first. */
export interface Pipeline {
  current?: Parcel;
  queue: Parcel[];
  ended: Parcel[];
}

export type NodeKind = "global" | "project" | "version" | "plugin";
export type NodeState = "ready" | "missing" | "installing";

/** The bands of the map, from the front: the projects, the versions that they use and the plugins. */
export const LAYER = { projects: 0, versions: 1, plugins: 2 } as const;

/** A thing of the map, in its band at (x, z) from -1 to 1: across it, and from front to back. */
export interface MapNode {
  id: string;
  layer: number;
  kind: NodeKind;
  label?: string;
  sdk?: string;
  path?: string;
  versions?: number;
  state: NodeState;
  x: number;
  z: number;
  /** How far the water of a version that installs has come along its river, from 0 to 1 (see front). */
  progress?: number;
  /** The versions in use that merged put into the node of their plugin, the one that the node shows first. */
  inUse?: Use[];
}

/** A version of a plugin that is in use. */
export interface Use {
  version: string;
  state: NodeState;
}

/** Joins a node to one of the next band that it uses. */
export interface MapLink {
  from: string;
  to: string;
  state: NodeState;
}

export interface SceneMap {
  nodes: MapNode[];
  links: MapLink[];
}

export interface Scene {
  pipeline: Pipeline;
  map: SceneMap;
}

/** The stations of the conveyor, which a parcel goes through in this order; the installed one ends on the shelf. */
export const STATION = { resolve: 0, download: 1, verify: 2, unpack: 3, done: 4 } as const;

/** Where a parcel is on the conveyor: at the stage that vfox said it reached, at the first before it said any, and at the end once installed. */
export function station(parcel: Pick<Parcel, "status" | "stage">): number {
  if (parcel.status === "succeeded") return STATION.done;
  return STATION[parcel.stage ?? "resolve"] ?? STATION.resolve;
}

/**
 * How far the water of an installation has come, from 0 to 1, as the map and the loom draw it: as far as the stage that
 * vfox reached, and while it downloads as far as the download has come (scene.Parcel.Front).
 */
export function front(parcel: Pick<Parcel, "status" | "stage" | "progress">): number {
  if (parcel.status === "succeeded") return 1;
  if (parcel.status === "queued") return 0;
  switch (station(parcel)) {
    case STATION.download:
      return 0.15 + 0.65 * Math.min(Math.max(parcel.progress ?? 0, 0), 1);
    case STATION.verify:
      return 0.85;
    case STATION.unpack:
      return 0.93;
    case STATION.done:
      return 1;
    default:
      return 0.08;
  }
}

/** The parcel that the conveyor shows: the one that runs, or else the one that ended last. */
export function shownParcel(pipeline: Pipeline): Parcel | null {
  return pipeline.current ?? pipeline.ended[0] ?? null;
}

/** Whether nothing was installed, waits or installs. */
export function isEmptyPipeline(pipeline: Pipeline): boolean {
  return !pipeline.current && !pipeline.queue.length && !pipeline.ended.length;
}

/** How a step of the installation stands. */
export type StepState = "done" | "current" | "failed" | "cancelled" | "waiting";

/** A stage of the installation that the conveyor shows, as the row under it says it. */
export interface Step {
  state: StepState;
  /** The icon of the sprite. */
  icon: string;
  name: string;
  /** What a screen reader says of the state. */
  said: string;
}

const STEPS: { name: Key; icon: string }[] = [
  { name: "conveyorResolve", icon: "search" },
  { name: "conveyorDownload", icon: "download" },
  { name: "conveyorVerify", icon: "verified" },
  { name: "conveyorUnpack", icon: "unarchive" },
  { name: "conveyorInstalled", icon: "task-alt" },
];

/** The stages of an installation: those that are over, the one that it is at, and those to come. */
export function steps(parcel: Parcel): Step[] {
  const at = station(parcel);
  return STEPS.map(({ name, icon }, i): Step => {
    const step: Step = { state: "waiting", icon, name: t(name), said: t("conveyorStepWaiting") };
    if (i < at || parcel.status === "succeeded") {
      return { ...step, state: "done", icon: "check", said: t("conveyorStepDone") };
    }
    if (i !== at) return step;
    if (parcel.status === "running") {
      const percent = i === STATION.download && parcel.progress !== undefined ? " " + tf("conveyorPercent", { percent: Math.round(parcel.progress * 100) }) : "";
      return { ...step, state: "current", name: step.name + percent, said: t("conveyorStepCurrent") };
    }
    if (parcel.status === "failed") return { ...step, state: "failed", icon: "error", said: t("conveyorFailed") };
    if (parcel.status === "cancelled") return { ...step, state: "cancelled", icon: "close", said: t("statusCancelled") };
    return step;
  });
}

/** What the conveyor says of a pipeline, its accessible name: what the shown installation does or did, or how many wait. */
export function pipelineSays(pipeline: Pipeline): string {
  const parcel = shownParcel(pipeline);
  if (!parcel) return tf("conveyorQueued", { count: pipeline.queue.length });
  const keys: Partial<Record<TaskStatus, Key>> = { succeeded: "conveyorDone", failed: "conveyorBroke", cancelled: "conveyorCancelled" };
  return tf(keys[parcel.status] ?? "conveyorInstalling", { name: parcel.sdk, version: parcel.version });
}

// The most versions, plugins or projects that a map shows as bands of their own, in a wide picture and in a narrow one.
// With more, the picture merges each version into the node of its plugin (see merged).
const CROWDED_AT = 12;
const CROWDED_NARROW_AT = 8;

/** Whether the map has more versions in use, plugins or projects (with the global versions) than a picture, narrow or
 * wide, shows as bands of their own (scene.Map.Crowded). */
export function crowded(map: SceneMap, narrow: boolean): boolean {
  const most = narrow ? CROWDED_NARROW_AT : CROWDED_AT;
  return countKind(map, "version") > most || countKind(map, "plugin") > most || countKind(map, "project") + countKind(map, "global") > most;
}

// A state by what asks for attention: an installation, then what is missing, then what is there.
const stateRank = (state: NodeState) => (state === "installing" ? 0 : state === "missing" ? 1 : 2);

/**
 * The map with each version in use merged into the node of its plugin (scene.Map.Merged), for a picture that has no room
 * for a band of versions. A plugin shows the version that asks for attention most, one that installs or one that is
 * missing, or else its global version, or else its newest; it takes the state of that version, and its other versions in
 * use stand behind it. The rivers of a project and of the global versions run into the plugins, one for each, in the
 * state that asks for attention most.
 */
export function merged(map: SceneMap): SceneMap {
  const nodes = new Map(map.nodes.map((node) => [node.id, node]));
  const global = new Set(map.links.filter((link) => nodes.get(link.from)?.kind === "global").map((link) => link.to));
  // The versions of each plugin, the newest first, as the map lists them.
  const versions = new Map<string, MapNode[]>();
  for (const node of map.nodes) {
    if (node.kind === "version") versions.set(node.sdk ?? "", [...(versions.get(node.sdk ?? "") ?? []), node]);
  }
  const result: SceneMap = { nodes: [], links: [] };
  const plugin = new Map<string, string>();
  for (const node of map.nodes) {
    if (node.kind === "version") continue;
    if (node.kind !== "plugin") {
      result.nodes.push(node);
      continue;
    }
    const of = [...(versions.get(node.sdk ?? "") ?? [])].sort(
      (a, b) => stateRank(a.state) - stateRank(b.state) || Number(global.has(b.id)) - Number(global.has(a.id)),
    );
    for (const version of of) plugin.set(version.id, node.id);
    const shown: MapNode = { ...node, inUse: of.map((version) => ({ version: version.label ?? "", state: version.state })) };
    // A plugin that is not added stays missing.
    if (of.length && node.state !== "missing") Object.assign(shown, { state: of[0].state, progress: of[0].progress });
    result.nodes.push(shown);
  }
  const at = new Map<string, number>();
  for (const link of map.links) {
    const to = plugin.get(link.to);
    if (!to || nodes.get(link.from)?.kind === "version") continue;
    const key = link.from + "\n" + to;
    const seen = at.get(key);
    if (seen !== undefined) {
      if (stateRank(link.state) < stateRank(result.links[seen].state)) result.links[seen] = { ...result.links[seen], state: link.state };
      continue;
    }
    at.set(key, result.links.length);
    result.links.push({ from: link.from, to, state: link.state });
  }
  return result;
}

/** The nodes of a map of a kind. */
export function countKind(map: SceneMap, kind: NodeKind): number {
  return map.nodes.filter((node) => node.kind === kind).length;
}

/** The accessible name of the map: how much is in it, and how to move through it. */
export function mapSays(map: SceneMap): string {
  return tf("mapDescription", { projects: countKind(map, "project"), versions: countKind(map, "version"), plugins: countKind(map, "plugin") });
}

/** What a node of the map stands for; of a plugin of a crowded map, the version that it shows, and how many more of its
 * versions are in use. */
export function nodeSays(node: MapNode): string {
  const [shown] = node.inUse ?? [];
  if (node.kind === "plugin" && shown) {
    const said = nodeSays({ ...node, kind: "version", label: shown.version, state: shown.state, inUse: undefined });
    const more = node.inUse!.length - 1;
    return more > 0 ? tf("mapNodeMore", { node: said, count: more }) : said;
  }
  const name = node.sdk ?? "";
  const version = node.label ?? "";
  switch (node.kind) {
    case "global":
      return t("mapNodeGlobal");
    case "project":
      return tf(node.state === "missing" ? "mapNodeProjectMissing" : "mapNodeProject", { name: node.label ?? "" });
    case "version": {
      const key: Key = node.state === "missing" ? "mapNodeVersionMissing" : node.state === "installing" ? "mapNodeVersionInstalling" : "mapNodeVersion";
      return tf(key, { name, version });
    }
    default:
      return node.state === "missing" ? tf("mapNodePluginMissing", { name }) : tf("mapNodePlugin", { name, count: node.versions ?? 0 });
  }
}

/** The first project that uses what a node stands for, a version or a plugin, and misses it. */
export function missedBy(map: SceneMap, missing: MapNode): MapNode | null {
  const nodes = new Map(map.nodes.map((node) => [node.id, node]));
  for (const link of map.links) {
    const from = nodes.get(link.from);
    const to = nodes.get(link.to);
    if (from?.kind !== "project" || link.state !== "missing" || !to) continue;
    if (to.id === missing.id || (missing.kind === "plugin" && to.sdk === missing.sdk)) return from;
  }
  return null;
}

/** What pressing a node opens: a project, the toolchain, or the versions of a plugin. */
export type Opened = { page: "project"; path: string } | { page: "toolchain"; sdk: string | null };

/** A project, the global versions in the toolchain, or the versions of a plugin; what is missing opens the project that misses it. */
export function opening(map: SceneMap, node: MapNode): Opened {
  if (node.kind === "project") return { page: "project", path: node.path ?? "" };
  if (node.kind === "global") return { page: "toolchain", sdk: null };
  const project = node.state === "missing" ? missedBy(map, node) : null;
  return project ? { page: "project", path: project.path ?? "" } : { page: "toolchain", sdk: node.sdk ?? null };
}
