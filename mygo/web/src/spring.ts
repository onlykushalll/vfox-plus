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

// The springs that the pictures move on (docs/en/dev/design-system.md#motion): damped springs of unit mass, the ones of
// the desktop (mygo/ui/kit/motion.go), solved exactly, so that frames that are far apart follow the same way. The values
// that they move are kept as the toolkit of the desktop keeps them.

/** A spring of unit mass: its damping ratio (1 is critically damped, less bounces) and its stiffness. */
export interface Spring {
  damping: number;
  stiffness: number;
}

/** The springs of the expressive scheme, which webapp_design_test.go keeps equal to kit.Expressive. */
export const SPRINGS = {
  fastSpatial: { damping: 0.6, stiffness: 800 },
  defaultSpatial: { damping: 0.8, stiffness: 380 },
  slowSpatial: { damping: 0.8, stiffness: 200 },
  fastEffects: { damping: 1, stiffness: 3800 },
  defaultEffects: { damping: 1, stiffness: 1600 },
  slowEffects: { damping: 1, stiffness: 800 },
} as const;

/** A spring at rest is as near to its target and as slow as this (the precision of the toolkit). */
const PRECISION = 0.001;

/** Where a spring that is `x` away from its target, moving at `v`, is after `dt` seconds, and how fast: [x, v]. */
export function step(spring: Spring, x: number, v: number, dt: number): [number, number] {
  const omega = Math.sqrt(spring.stiffness);
  const zeta = spring.damping;
  if (zeta < 1) {
    const omegaD = omega * Math.sqrt(1 - zeta * zeta);
    const decay = Math.exp(-zeta * omega * dt);
    const cos = Math.cos(omegaD * dt);
    const sin = Math.sin(omegaD * dt);
    const b = (v + zeta * omega * x) / omegaD;
    return [decay * (x * cos + b * sin), decay * (v * cos - (x * omegaD + zeta * omega * b) * sin)];
  }
  if (zeta === 1) {
    const decay = Math.exp(-omega * dt);
    const b = v + omega * x;
    return [decay * (x + b * dt), decay * (v - omega * b * dt)];
  }
  const root = Math.sqrt(zeta * zeta - 1);
  const r1 = -omega * (zeta - root);
  const r2 = -omega * (zeta + root);
  const c2 = (v - r1 * x) / (r2 - r1);
  const c1 = x - c2;
  const e1 = Math.exp(r1 * dt);
  const e2 = Math.exp(r2 * dt);
  return [c1 * e1 + c2 * e2, c1 * r1 * e1 + c2 * r2 * e2];
}

/** A value that moves: where it is, how fast, where it goes, and when it was there. */
interface Channel {
  value: number;
  velocity: number;
  target: number;
  spring: Spring;
  /** The time, in milliseconds, of the value. */
  at: number;
  moving: boolean;
  /** Whether jump() set the value last, whose velocity a spring takes over. */
  jumped: boolean;
}

/**
 * The moving values of a picture, by name. A value starts at its first target; a new target takes over from where the
 * value is, and a spring keeps its velocity. While `still` says that nothing moves, values go to their targets at once.
 */
export class Motions {
  private channels = new Map<string, Channel>();
  private busy = false;

  constructor(private readonly still: () => boolean = () => false) {}

  /** Starts a frame: moving() then says whether a value that the frame asked for moves. */
  begin(): void {
    this.busy = false;
  }

  /** Whether a value of the frame is on its way, and the picture needs another one. */
  moving(): boolean {
    return this.busy;
  }

  clear(): void {
    this.channels.clear();
    this.busy = false;
  }

  /** The value of `key` at `now` (milliseconds), on its way to `target` on `spring`. */
  to(key: string, target: number, spring: Spring, now: number): number {
    let channel = this.channels.get(key);
    if (!channel) {
      channel = { value: target, velocity: 0, target, spring, at: now, moving: false, jumped: false };
      this.channels.set(key, channel);
      return target;
    }
    advance(channel, now);
    if (this.still()) {
      Object.assign(channel, { value: target, velocity: 0, target, moving: false });
      return target;
    }
    if (target !== channel.target) {
      Object.assign(channel, { target, spring, moving: true, jumped: false });
    } else if (channel.moving) {
      channel.spring = spring;
    }
    this.busy ||= channel.moving;
    return channel.value;
  }

  /** Sets the value of `key` at once, as a drag moves it: its velocity follows, for a spring to take over. */
  /** Puts a value at rest somewhere, from where it moves on to its next target. */
  set(key: string, value: number, now: number): void {
    this.channels.set(key, { value, velocity: 0, target: value, spring: SPRINGS.defaultSpatial, at: now, moving: false, jumped: false });
  }

  jump(key: string, value: number, now: number): number {
    const channel = this.channels.get(key);
    if (!channel) {
      this.channels.set(key, { value, velocity: 0, target: value, spring: SPRINGS.defaultSpatial, at: now, moving: false, jumped: true });
      return value;
    }
    const dt = (now - channel.at) / 1000;
    if (dt > 0 && dt <= 0.1 && channel.jumped) {
      channel.velocity = (value - channel.value) / dt;
    } else if (dt > 0) {
      advance(channel, now);
      if (dt > 0.1) channel.velocity = 0;
    }
    Object.assign(channel, { value, target: value, moving: false, jumped: true, at: now });
    return value;
  }
}

// Moves a value along its spring to `now`.
function advance(channel: Channel, now: number): void {
  const dt = (now - channel.at) / 1000;
  channel.at = now;
  if (dt <= 0) return;
  const jumped = channel.jumped;
  channel.jumped = false;
  if (!channel.moving) {
    // A value that jump() moved keeps going as it did for a moment, for a spring to take over.
    if (!jumped || dt > 0.1) channel.velocity = 0;
    return;
  }
  const [x, v] = step(channel.spring, channel.value - channel.target, channel.velocity, dt);
  channel.value = channel.target + x;
  channel.velocity = v;
  if (Math.abs(x) <= PRECISION && Math.abs(v) <= PRECISION * Math.sqrt(channel.spring.stiffness)) {
    Object.assign(channel, { value: channel.target, velocity: 0, moving: false });
  }
}
