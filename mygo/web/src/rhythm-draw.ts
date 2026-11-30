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

// The rhythm (mygo/ui/picture/rhythm.go): a lane for each stage of an installation, down which notes fall to a line,
// where they burst into shapes. Notes fall in the lane of the stage that runs, faster while it downloads, and one more
// for each line that vfox says, which is written under the lanes.

import { clamp01, NOTE_BURST, NOTE_EVERY, NOTE_FALL, NOTE_QUICKLY, STAGES, type ActivityFrame, type Note } from "./activity-model";
import type { Painting } from "./activity-paint";
import { alpha, mix, type Color } from "./color";
import { shorten } from "./dom";
import { STATION } from "./scene";
import { SHAPE } from "./shapes";

/** The room of a line of text. */
const LABEL_ROOM = 18;

/**
 * The notes that fall in the lane of the stage that runs, one every so often since it was reached; with less motion, a few
 * where they are.
 */
export function ambientNotes(f: ActivityFrame): Note[] {
  if (!f.running) return [];
  if (f.still) return [1, 2, 3].map((i) => ({ lane: f.station, born: f.now - (NOTE_FALL * i) / 4 }));
  const every = f.station === STATION.download ? NOTE_QUICKLY : NOTE_EVERY;
  // A stage that was reached before the picture was drawn goes by the clock.
  const since = f.since ?? 0;
  const age = f.now - since;
  const notes: Note[] = [];
  for (let k = Math.max(Math.trunc((age - NOTE_FALL - NOTE_BURST) / every), 0); k * every <= age; k++) {
    notes.push({ lane: f.station, born: since + k * every });
  }
  return notes;
}

/** Draws the rhythm. */
export function drawRhythm(s: Painting): void {
  const { f, p, size } = s;
  const { cs } = p;
  const top = (LABEL_ROOM + 22) * f.text;
  const bottom = 30 + LABEL_ROOM * f.text;
  const space = Math.min((size.w - 32) / STAGES, 112);
  const lane = Math.min(space * 0.76, 76);
  const first = size.w / 2 - (space * (STAGES - 1)) / 2;
  const head = top;
  const foot = size.h - bottom;
  const line = foot - 18;
  const x = (i: number) => first + Math.min(Math.max(i, 0), STAGES - 1) * space;
  const ground = cs.surfaceContainerLow;
  for (let i = 0; i < STAGES; i++) {
    const [on, over, bad] = [clamp01(f.on[i]), clamp01(f.over[i]), clamp01(f.bad[i])];
    let color = mix(ground, cs.primary, 0.06 + 0.12 * on);
    color = mix(mix(color, mix(ground, cs.tertiary, 0.12), over), mix(ground, cs.error, 0.18), bad);
    p.fill({ x: x(i) - lane / 2, y: head, w: lane, h: foot - head }, color, 16);
    p.icon(s.stageIcon(i), x(i), foot + 16, 17, s.stageAccent(i));
  }
  let hit = cs.primary;
  if (f.failed) hit = cs.error;
  else if (f.done) hit = cs.tertiary;
  else if (!f.running) hit = cs.outline;
  const from = first - lane / 2 - 12;
  const to = first + space * (STAGES - 1) + lane / 2 + 12;
  p.fill({ x: from, y: line - 2, w: to - from, h: 4 }, hit, 2);
  for (const note of ambientNotes(f)) fall(s, note, x(note.lane), head, line, lane - 18, false);
  for (const note of f.notes) fall(s, note, x(note.lane), head, line, lane - 10, true);
  if (f.failed) {
    const at = { x: x(Math.min(f.station, STATION.unpack)), y: line };
    p.scaled(at, clamp01(f.errored), () => {
      p.shape(p.res.outline(SHAPE.softBurst), at.x, at.y, 34, 0, cs.error);
      p.icon("#i-error-fill", at.x, at.y, 19, cs.onError);
    });
  }
  s.burst({ x: size.w / 2, y: line }, Math.min(size.w * 0.3, 120));
  heading(s, top / 2 + 2);
}

// The head of the rhythm: what installs, how many wait, and the stage in large letters, with the percentage while it
// downloads; and under the lanes what vfox said last.
function heading(s: Painting, y: number): void {
  const { f, p, size } = s;
  const { cs } = p;
  if (!f.parcel) {
    s.queued(size.w - 12, y);
    return;
  }
  let big = s.stageName();
  if (f.running && f.station === STATION.download && f.parcel.progress !== undefined) big = s.texts.percent(Math.round(f.fill * 100));
  let color = cs.primary;
  if (f.failed) color = cs.error;
  else if (f.done) color = cs.tertiary;
  else if (f.cancelled) color = cs.onSurfaceVariant;
  // The chip stands between the name and the stage, and the name ends where one of them begins.
  const stage = size.w - 14 - p.measure(big, 17 * f.text, 800).w;
  const chip = s.queued(Math.min(size.w / 2 + Math.min(size.w * 0.18, 90), stage - 8), y);
  s.text(s.parcelName(), 14, y, 12, 700, cs.onSurface, 0, Math.min(chip, stage));
  s.text(big, size.w - 14, y, 17, 800, color, 1);
  const said = f.failed && f.parcel.error ? f.parcel.error : f.parcel.line;
  if (said) mono(s, said, size.w / 2, size.h - (LABEL_ROOM * f.text) / 2 - 4, cs.onSurfaceVariant);
}

// A note that falls from `head` to the line in the lane at x, as wide as `width`, and its burst once it hit; said ones,
// those of the lines of vfox, are stronger.
function fall(s: Painting, note: Note, x: number, head: number, line: number, width: number, said: boolean): void {
  const { f, p } = s;
  const { cs } = p;
  const age = f.now - note.born;
  if (f.still ? said : age < 0 || age >= NOTE_FALL + NOTE_BURST) return;
  const color = note.lane === STATION.download || said ? cs.primary : cs.tertiary;
  const height = said ? 13 : 10;
  if (age < NOTE_FALL) {
    const u = age / NOTE_FALL;
    const y = head + 8 + u * u * (line - head - 8);
    p.fill({ x: x - width / 2, y: y - height / 2, w: width, h: height }, mix(cs.surfaceContainerLow, color, 0.35 + 0.65 * u), height / 2);
    return;
  }
  const u = (age - NOTE_FALL) / NOTE_BURST;
  p.scaled({ x, y: line }, (14 + u * 34) / 48, () => p.shape(p.res.outline(SHAPE.clover4), x, line, 48, u * 2, alpha(cs.primaryFixedDim, 1 - u)));
}

// A line in the monospaced font, centred at (x, y) and cut to fit.
function mono(s: Painting, text: string, x: number, y: number, color: Color): void {
  const { f, p, size } = s;
  const points = 11 * f.text;
  const room = size.w - 32;
  let shown = text;
  let measured = p.measure(shown, points, 400, p.res.mono);
  if (measured.w > room) {
    const characters = Array.from(text).length;
    shown = shorten(text, Math.max(Math.trunc((characters * room) / measured.w) - 1, 4));
    measured = p.measure(shown, points, 400, p.res.mono);
  }
  p.text(shown, x - measured.w / 2, y - measured.h / 2, points, 400, color, p.res.mono);
}
