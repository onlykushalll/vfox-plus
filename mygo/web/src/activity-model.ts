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

// What the pictures of the installations on their way remember and share (mygo/ui/picture/activity.go). Every mode shows
// the same: the installation that runs, or else the one that ended last, at the stage that vfox said it reached, with how
// far its download has come and how many wait. What moves moves only while something runs, or for a moment after it
// ended; with less motion nothing moves.

import type { ActivityMode } from "./activity-view";
import { front, shownParcel, station as stationOf, STATION, type Parcel, type Pipeline } from "./scene";
import { SPRINGS, type Motions } from "./spring";

/** How many stages an installation has: those of the stations of the conveyor and its end. */
export const STAGES = 5;

// The times of what moves with the time, in milliseconds.
export const SHAKE = 600;
export const BIN_DELAY = 900;
export const BIN_TIME = 700;
export const CONFETTI = 1500;
/** How long a failure moves, and how long the celebration of an installation that succeeded does. */
const FAILED_TIME = BIN_DELAY + BIN_TIME;
const DONE_TIME = CONFETTI;
/** How long a note of the rhythm falls to the line, and how long its burst lasts. */
export const NOTE_FALL = 900;
export const NOTE_BURST = 300;
/** A note falls this often while a stage runs, and this often while it downloads. */
export const NOTE_EVERY = 650;
export const NOTE_QUICKLY = 320;
/** How many notes of what vfox said are kept. */
const HELD_NOTES = 8;

/** A line that vfox said, which falls in the lane of its stage as a note of the rhythm. */
export interface Note {
  lane: number;
  born: number;
}

/** `notes` with `note`, without those that are over, and the latest ones at most. */
export function addNote(notes: readonly Note[], note: Note): Note[] {
  const kept = notes.filter((old) => note.born - old.born < NOTE_FALL + NOTE_BURST);
  // A line and its progress in one go are one note.
  if (kept.length && note.born - kept[kept.length - 1].born < NOTE_QUICKLY / 2) return kept;
  return [...kept, note].slice(-HELD_NOTES);
}

/** What a picture of the installations remembers between frames. */
export interface ActivityMemory {
  task: number;
  station: number;
  status: string;
  /**
   * When the parcel reached its station, and when its task ended, in milliseconds; null for what happened before the
   * picture was first drawn, whose motion is over.
   */
  since: number | null;
  ended: number | null;
  seen: boolean;
  /** What vfox said last, whose changes the rhythm shows as notes; -1 before it said how far the download came. */
  line: string;
  progress: number;
  notes: Note[];
}

export function newMemory(): ActivityMemory {
  return { task: 0, station: 0, status: "", since: null, ended: null, seen: false, line: "", progress: -1, notes: [] };
}

/**
 * Notes what changed of the parcel that the picture shows, and returns whether another parcel took the place of the one
 * that it showed.
 */
export function remember(memory: ActivityMemory, parcel: Parcel | null, now: number): boolean {
  const station = parcel ? stationOf(parcel) : STATION.resolve;
  const line = parcel?.line ?? "";
  const progress = parcel?.progress ?? -1;
  let next = false;
  if (parcel && (parcel.task !== memory.task || !memory.seen)) {
    next = memory.seen;
    Object.assign(memory, { ...newMemory(), task: parcel.task, station, status: parcel.status, seen: true, line, progress });
    if (next) memory.since = now;
  }
  if (station !== memory.station) {
    memory.station = station;
    memory.since = now;
  }
  const status = parcel?.status ?? "";
  const active = status === "queued" || status === "running";
  if (status !== memory.status) {
    memory.status = status;
    if (!active) memory.ended = now;
  }
  if (active && (line !== memory.line || progress !== memory.progress)) {
    memory.line = line;
    memory.progress = progress;
    memory.notes = addNote(memory.notes, { lane: station, born: now });
  }
  return next;
}

/** The milliseconds since `at`, an hour for what happened before: its motion is over. */
export function elapsed(now: number, at: number | null): number {
  return at === null ? 3600_000 : now - at;
}

export const clamp01 = (v: number) => Math.min(Math.max(v, 0), 1);

/** Eases from 0 to 1. */
export function smooth(u: number): number {
  const k = clamp01(u);
  return k * k * (3 - 2 * k);
}

/** What one painting of a picture of the installations draws: the installation, its springs on their way and the time. */
export interface ActivityFrame {
  mode: ActivityMode;
  pipeline: Pipeline;
  parcel: Parcel | null;
  station: number;
  failed: boolean;
  done: boolean;
  cancelled: boolean;
  running: boolean;
  /** How far the download has come, how far the parcel failed, and the station it is at, on their springs. */
  fill: number;
  errored: number;
  at: number;
  /** For each stage: whether it runs, is over, or failed. */
  on: number[];
  over: number[];
  bad: number[];
  /** The notes of what vfox said. */
  notes: readonly Note[];
  /** The scale of the text. */
  text: number;
  since: number | null;
  ended: number | null;
  /** Nothing moves with the time. */
  still: boolean;
  now: number;
}

/** The frame of a picture of the installations at `now`, with its springs on their way. */
export function activityFrame<M extends ActivityMode>(
  mode: M,
  pipeline: Pipeline,
  memory: ActivityMemory,
  motions: Motions,
  now: number,
  options: { text: number; still: boolean },
): ActivityFrame & { mode: M } {
  const parcel = shownParcel(pipeline);
  const station = parcel ? stationOf(parcel) : STATION.resolve;
  const failed = parcel?.status === "failed";
  const done = parcel?.status === "succeeded";
  const running = parcel?.status === "running";
  const progress = !parcel ? 0 : station > STATION.download && !failed ? 1 : (parcel.progress ?? 0);
  const flag = (on: boolean) => (on ? 1 : 0);
  const to = (key: string, value: number, spring: (typeof SPRINGS)[keyof typeof SPRINGS]) => motions.to(key, value, spring, now);
  const stages = Array.from({ length: STAGES }, (_, i) => i);
  return {
    mode,
    pipeline,
    parcel,
    station,
    failed,
    done,
    cancelled: parcel?.status === "cancelled",
    running,
    fill: to("fill", progress, SPRINGS.defaultEffects),
    errored: to("errored", flag(failed), SPRINGS.defaultEffects),
    at: to("at", station, SPRINGS.slowSpatial),
    on: stages.map((i) => to("on" + i, flag(running && i === station), SPRINGS.fastSpatial)),
    over: stages.map((i) => to("over" + i, flag(!!parcel && (done || i < station)), SPRINGS.fastSpatial)),
    bad: stages.map((i) => to("bad" + i, flag(failed && i === Math.min(station, STATION.unpack)), SPRINGS.fastSpatial)),
    notes: memory.notes,
    text: options.text,
    since: memory.since,
    ended: memory.ended,
    still: options.still,
    now,
  };
}

/** Whether something moves with the time: what runs, and the motions that end by themselves. */
export function moves(f: ActivityFrame): boolean {
  if (f.running) return true;
  if (f.failed && elapsed(f.now, f.ended) < FAILED_TIME) return true;
  if (f.done && elapsed(f.now, f.ended) < DONE_TIME) return true;
  // A note of what vfox said last falls on to its line, even where nothing else moves, as after a cancel.
  return f.mode === "rhythm" && f.notes.some((note) => f.now - note.born < NOTE_FALL + NOTE_BURST);
}

/** A small generator of numbers from 0 to 1, the same for a task in every frame, as the desktop's. */
export function seeded(task: number): () => number {
  let seed = task * 7919 + 7;
  return () => {
    seed = (Math.imul(seed, 1103515245) + 12345) & 0x7fffffff;
    return seed / 2147483648;
  };
}

/** How far the water of the installation that runs has come (see front), with the download on its spring. */
export function fillFront(f: ActivityFrame): number {
  const parcel = f.parcel;
  if (!parcel) return 0;
  return front(stationOf(parcel) === STATION.download ? { ...parcel, progress: f.fill } : parcel);
}
