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
import { Motions, SPRINGS, step, type Spring } from "./spring";

// The equation of the damped spring of unit mass, followed in small steps (Runge-Kutta), to check the exact solution.
function integrate(spring: Spring, x: number, v: number, t: number): [number, number] {
  const damping = 2 * spring.damping * Math.sqrt(spring.stiffness);
  const acceleration = (position: number, speed: number) => -spring.stiffness * position - damping * speed;
  const dt = 1e-5;
  for (let at = 0; at < t - dt / 2; at += dt) {
    const k1x = v;
    const k1v = acceleration(x, v);
    const k2x = v + (k1v * dt) / 2;
    const k2v = acceleration(x + (k1x * dt) / 2, v + (k1v * dt) / 2);
    const k3x = v + (k2v * dt) / 2;
    const k3v = acceleration(x + (k2x * dt) / 2, v + (k2v * dt) / 2);
    const k4x = v + k3v * dt;
    const k4v = acceleration(x + k3x * dt, v + k3v * dt);
    x += ((k1x + 2 * k2x + 2 * k3x + k4x) * dt) / 6;
    v += ((k1v + 2 * k2v + 2 * k3v + k4v) * dt) / 6;
  }
  return [x, v];
}

describe("a spring", () => {
  it("is solved exactly, bouncing, critically damped and overdamped", () => {
    for (const spring of [...Object.values(SPRINGS), { damping: 1.4, stiffness: 300 }]) {
      for (const t of [0.01, 0.08, 0.25]) {
        const [x, v] = step(spring, -1, 3, t);
        const [wantX, wantV] = integrate(spring, -1, 3, t);
        expect(x, JSON.stringify(spring)).toBeCloseTo(wantX, 5);
        expect(v, JSON.stringify(spring)).toBeCloseTo(wantV, 3);
      }
    }
  });

  it("goes the same way however far apart its frames are", () => {
    const whole = step(SPRINGS.slowSpatial, -1, 0, 0.2);
    let [x, v] = [-1, 0];
    for (let i = 0; i < 20; i++) [x, v] = step(SPRINGS.slowSpatial, x, v, 0.01);
    expect(x).toBeCloseTo(whole[0], 10);
    expect(v).toBeCloseTo(whole[1], 8);
  });

  it("overshoots where it moves things and not where it fades them", () => {
    const farthest = (spring: Spring) => Math.max(...Array.from({ length: 200 }, (_, i) => step(spring, -1, 0, i * 0.005)[0]));
    for (const spring of [SPRINGS.fastSpatial, SPRINGS.defaultSpatial, SPRINGS.slowSpatial]) expect(farthest(spring)).toBeGreaterThan(0.001);
    for (const spring of [SPRINGS.fastEffects, SPRINGS.defaultEffects, SPRINGS.slowEffects]) expect(farthest(spring)).toBeLessThan(1e-9);
  });
});

describe("the moving values of a picture", () => {
  it("start where they are first asked for", () => {
    const motions = new Motions();
    motions.begin();
    expect(motions.to("x", 4, SPRINGS.slowSpatial, 1000)).toBe(4);
    expect(motions.moving()).toBe(false);
  });

  it("go to a new target on the spring, and rest there", () => {
    const motions = new Motions();
    motions.begin();
    motions.to("x", 0, SPRINGS.defaultSpatial, 0);
    motions.begin();
    expect(motions.to("x", 1, SPRINGS.defaultSpatial, 16)).toBe(0);
    expect(motions.moving()).toBe(true);
    motions.begin();
    const midway = motions.to("x", 1, SPRINGS.defaultSpatial, 116);
    expect(midway).toBeCloseTo(1 + step(SPRINGS.defaultSpatial, -1, 0, 0.1)[0], 10);
    expect(motions.moving()).toBe(true);
    motions.begin();
    expect(motions.to("x", 1, SPRINGS.defaultSpatial, 1500)).toBe(1);
    expect(motions.moving()).toBe(false);
  });

  it("keep their velocity when the target changes on the way", () => {
    const motions = new Motions();
    motions.to("x", 0, SPRINGS.defaultSpatial, 0);
    motions.to("x", 10, SPRINGS.defaultSpatial, 1);
    const turned = motions.to("x", -10, SPRINGS.defaultSpatial, 101);
    // It still goes forward for a moment before it turns back.
    expect(motions.to("x", -10, SPRINGS.defaultSpatial, 111)).toBeGreaterThan(turned);
  });

  it("go on as a drag moved them when they are let go", () => {
    const motions = new Motions();
    motions.jump("yaw", 0, 0);
    motions.jump("yaw", 0.1, 16);
    motions.jump("yaw", 0.2, 32);
    // Let go with a fling: the spring takes the value over where it is, and goes on as fast as the drag went.
    motions.begin();
    expect(motions.to("yaw", 0.3, SPRINGS.defaultSpatial, 40)).toBeCloseTo(0.2, 10);
    expect(motions.moving()).toBe(true);
    expect(motions.to("yaw", 0.3, SPRINGS.defaultSpatial, 50)).toBeGreaterThan(0.25);
    // A value that was at rest would barely have moved by then.
    const still = new Motions();
    still.to("yaw", 0.2, SPRINGS.defaultSpatial, 0);
    still.to("yaw", 0.3, SPRINGS.defaultSpatial, 40);
    expect(still.to("yaw", 0.3, SPRINGS.defaultSpatial, 50)).toBeLessThan(0.21);
  });

  it("go to their targets at once while nothing moves", () => {
    let still = false;
    const motions = new Motions(() => still);
    motions.to("x", 0, SPRINGS.slowSpatial, 0);
    motions.to("x", 5, SPRINGS.slowSpatial, 16);
    still = true;
    motions.begin();
    expect(motions.to("x", 5, SPRINGS.slowSpatial, 32)).toBe(5);
    expect(motions.to("x", 2, SPRINGS.slowSpatial, 48)).toBe(2);
    expect(motions.moving()).toBe(false);
  });

  it("ask for frames only for the values of the last frame", () => {
    const motions = new Motions();
    motions.to("gone", 0, SPRINGS.fastSpatial, 0);
    motions.begin();
    motions.to("gone", 1, SPRINGS.fastSpatial, 16);
    expect(motions.moving()).toBe(true);
    // The next frame draws nothing that this value moves.
    motions.begin();
    expect(motions.moving()).toBe(false);
  });
});
