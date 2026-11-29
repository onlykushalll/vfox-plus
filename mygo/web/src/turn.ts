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

// How a picture is turned by dragging it (mygo/ui/picture/turn.go): the view follows the pointer, goes on as it was
// moving for a moment once it is let go, and a press that moved it no further than a click opens what is pressed.

/** The radians of a turn and of a tilt for each pixel that the pointer drags. */
export const TURN_PER_PIXEL = 0.006;
export const TILT_PER_PIXEL = 0.004;
/** How long a view goes on as it was moving once it is let go, in seconds. */
export const FLING_SECONDS = 0.18;
/** How far in pixels the pointer may move in a press that is still a click. */
export const CLICK_SLOP = 4;
/** How far in pixels a finger goes before its swipe is one sideways, which turns, or one up or down, which does not. */
export const SWIPE_SLOP = 8;

/** How far a picture turns: yaw each way from where it starts, and the lowest and the highest pitch. */
export interface TurnLimits {
  yaw: number;
  low: number;
  high: number;
}

/** A press that goes on: where the pointer is, and where it was lately. */
interface Press {
  x: number;
  y: number;
  /** A press of a touch, which turns the view sideways only. */
  sideways: boolean;
  /**
   * Where a touch went down, until its swipe goes one way: sideways, which turns the view from where the finger is then,
   * or up or down, which the page scrolls with and which never turns it. A swipe of a mouse turns from the start.
   */
  from: { x: number; y: number } | null;
  turns: boolean;
  samples: { at: number; x: number; y: number }[];
}

/** The turn of a picture, and the press that turns it. Times are in milliseconds. */
export class Turn {
  yaw = 0;
  pitch: number;
  /** How far the pointer moved in the press that goes on, or went on last. */
  moved = 0;
  private press: Press | null = null;

  constructor(
    private readonly limits: TurnLimits,
    private readonly rest = 0,
  ) {
    this.pitch = rest;
  }

  get pressed(): boolean {
    return !!this.press;
  }

  /** Whether the pointer moves the view now, as it drags further than a click does. */
  get dragging(): boolean {
    return this.pressed && this.moved > CLICK_SLOP;
  }

  /** A press at (x, y), which turns the view sideways only where `sideways`, as one of a touch does. */
  start(x: number, y: number, at: number, sideways = false): void {
    this.press = { x, y, sideways, from: sideways ? { x, y } : null, turns: !sideways, samples: [{ at, x, y }] };
    this.moved = 0;
  }

  /** The pointer went to (x, y) while it pressed. */
  move(x: number, y: number, at: number): void {
    const press = this.press;
    if (!press) return;
    const dx = x - press.x;
    const dy = y - press.y;
    if (!dx && !dy) return;
    press.x = x;
    press.y = y;
    press.samples.push({ at, x, y });
    if (press.samples.length > 8) press.samples.shift();
    if (press.from) {
      // Until it goes SWIPE_SLOP, a finger still taps.
      const across = Math.abs(x - press.from.x);
      const along = Math.abs(y - press.from.y);
      if (Math.max(across, along) < SWIPE_SLOP) return;
      // It turns from where the finger is, without a jump to where it went.
      this.moved = across + along;
      press.turns = across > along;
      press.from = null;
      return;
    }
    this.moved += Math.abs(dx) + Math.abs(dy);
    if (!press.turns) return;
    this.yaw += dx * TURN_PER_PIXEL;
    if (!press.sideways) this.pitch += dy * TILT_PER_PIXEL;
    this.clamp();
  }

  /** The pointer let go: a drag goes on the way it went. */
  end(at: number): void {
    const press = this.press;
    if (!press) return;
    if (press.turns && this.moved > CLICK_SLOP) {
      const [vx, vy] = this.velocity(at);
      this.yaw += vx * TURN_PER_PIXEL * FLING_SECONDS;
      if (!press.sideways) this.pitch += vy * TILT_PER_PIXEL * FLING_SECONDS;
      this.clamp();
    }
    this.press = null;
  }

  /** The system took the press, such as for scrolling: nothing goes on. */
  cancel(): void {
    this.press = null;
  }

  reset(): void {
    this.yaw = 0;
    this.pitch = this.rest;
    this.moved = 0;
    this.press = null;
  }

  // How fast the press went over its last 100 ms, in pixels a second; zero once it has not moved for 50 ms.
  private velocity(now: number): [number, number] {
    const samples = this.press!.samples;
    const newest = samples[samples.length - 1];
    if (samples.length < 2 || now - newest.at > 50) return [0, 0];
    let oldest = newest;
    for (let i = samples.length - 2; i >= 0 && newest.at - samples[i].at <= 100; i--) oldest = samples[i];
    const dt = (newest.at - oldest.at) / 1000;
    return dt > 0 ? [(newest.x - oldest.x) / dt, (newest.y - oldest.y) / dt] : [0, 0];
  }

  private clamp(): void {
    this.yaw = Math.min(Math.max(this.yaw, -this.limits.yaw), this.limits.yaw);
    this.pitch = Math.min(Math.max(this.pitch, this.limits.low), this.limits.high);
  }
}
