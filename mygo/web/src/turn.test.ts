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

import { describe, expect, it } from "vitest";
import { CLICK_SLOP, FLING_SECONDS, SWIPE_SLOP, Turn, TURN_PER_PIXEL } from "./turn";

const limits = { yaw: 1, low: 0.2, high: 0.9 };

describe("turning a picture", () => {
  it("follows the pointer, as far as the view turns", () => {
    const turn = new Turn(limits, 0.46);
    turn.start(10, 10, 0);
    turn.move(60, 10, 16);
    expect(turn.yaw).toBeCloseTo(50 * TURN_PER_PIXEL);
    expect(turn.pitch).toBeCloseTo(0.46);
    turn.move(2000, -2000, 32);
    expect([turn.yaw, turn.pitch]).toEqual([1, 0.2]);
    expect(turn.dragging).toBe(true);
  });

  it("turns only sideways for a press of a touch, from where the finger is once its swipe goes sideways", () => {
    const turn = new Turn({ ...limits, yaw: 10 }, 0.46);
    turn.start(0, 0, 0, true);
    turn.move(SWIPE_SLOP, 4, 10);
    expect(turn.yaw).toBe(0);
    for (let i = 2; i <= 5; i++) turn.move(i * SWIPE_SLOP, i * 4, i * 10);
    turn.end(55);
    expect(turn.pitch).toBeCloseTo(0.46);
    // 32 pixels since the swipe went sideways, and 800 pixels a second as it let go.
    expect(turn.yaw).toBeCloseTo(4 * SWIPE_SLOP * TURN_PER_PIXEL + 800 * TURN_PER_PIXEL * FLING_SECONDS);
  });

  it("does not turn for a swipe up or down, however it drifts, which the page scrolls with", () => {
    const turn = new Turn(limits, 0.46);
    turn.start(0, 0, 0, true);
    for (let i = 1; i <= 12; i++) turn.move(i * 5, -i * 18, i * 10);
    turn.end(125);
    expect([turn.yaw, turn.pitch]).toEqual([0, 0.46]);
    expect(turn.moved).toBeGreaterThan(CLICK_SLOP);
    turn.start(0, 0, 200, true);
    turn.move(1, -17, 210);
    turn.cancel();
    expect(turn.yaw).toBe(0);
  });

  it("taps with a finger that goes less far than a swipe", () => {
    const turn = new Turn(limits, 0.46);
    turn.start(0, 0, 0, true);
    turn.move(SWIPE_SLOP - 1, 3, 10);
    expect(turn.dragging).toBe(false);
    turn.end(20);
    expect(turn.moved).toBeLessThanOrEqual(CLICK_SLOP);
    expect(turn.yaw).toBe(0);
  });

  it("flings with a swipe sideways that one move tells of", () => {
    const turn = new Turn({ ...limits, yaw: 10 }, 0.46);
    turn.start(0, 0, 0, true);
    turn.move(40, 0, 20);
    turn.end(25);
    expect(turn.yaw).toBeCloseTo(2000 * TURN_PER_PIXEL * FLING_SECONDS);
  });

  it("goes on the way it went once let go", () => {
    const turn = new Turn(limits, 0.46);
    turn.start(0, 0, 0);
    for (let i = 1; i <= 5; i++) turn.move(i * 4, 0, i * 10);
    turn.end(55);
    // 20 pixels in 50 ms are 400 pixels a second.
    expect(turn.yaw).toBeCloseTo(20 * TURN_PER_PIXEL + 400 * TURN_PER_PIXEL * FLING_SECONDS);
    expect(turn.pressed).toBe(false);
  });

  it("stops where the pointer rested before it let go, and where the system took the press", () => {
    const turn = new Turn(limits, 0.46);
    turn.start(0, 0, 0);
    turn.move(30, 0, 10);
    turn.end(200);
    expect(turn.yaw).toBeCloseTo(30 * TURN_PER_PIXEL);
    turn.start(0, 0, 300);
    turn.move(30, 0, 310);
    turn.cancel();
    expect(turn.yaw).toBeCloseTo(60 * TURN_PER_PIXEL);
  });

  it("counts a press that moves no further than a click as one", () => {
    const turn = new Turn(limits, 0.46);
    turn.start(0, 0, 0);
    turn.move(2, 1, 10);
    expect(turn.dragging).toBe(false);
    turn.end(20);
    expect(turn.moved).toBeLessThanOrEqual(CLICK_SLOP);
    expect(turn.yaw).toBeCloseTo(2 * TURN_PER_PIXEL);
    turn.reset();
    expect([turn.yaw, turn.pitch, turn.moved]).toEqual([0, 0.46, 0]);
  });
});
