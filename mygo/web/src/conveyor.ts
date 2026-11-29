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

// <vfox-conveyor>: the picture of the installations on their way, which turns when it is dragged and opens the tasks when
// it is pressed (it says so with the event vfox-open).

import type { Size } from "./camera";
import { drawConveyor, type ConveyorTexts } from "./conveyor-draw";
import { conveyorFrame, moves, newMemory, remember, restart, YAW_RANGE } from "./conveyor-model";
import { t, tf, type Lang } from "./i18n";
import type { Painter } from "./paint";
import { Picture } from "./picture";
import { pipelineSays, shownParcel, type Pipeline } from "./scene";

function texts(): ConveyorTexts {
  return {
    stations: [t("conveyorResolve"), t("conveyorDownload"), t("conveyorVerify"), t("conveyorUnpack")],
    failed: t("conveyorFailed"),
    shelf: t("conveyorShelf"),
    percent: (percent) => tf("conveyorPercent", { percent }),
    queued: (count) => tf("conveyorQueued", { count }),
  };
}

export class ConveyorPicture extends Picture {
  private shown: Pipeline = { queue: [], ended: [] };
  private memory = newMemory();
  private spoken: Lang | null = null;

  constructor() {
    super({ yaw: YAW_RANGE, low: 0, high: 0 });
  }

  /** What the conveyor shows. */
  set pipeline(pipeline: Pipeline) {
    if (pipeline === this.shown) return;
    this.shown = pipeline;
    this.describe();
    this.invalidate();
  }

  /** The language that the picture speaks. */
  set language(language: Lang) {
    if (language === this.spoken) return;
    this.spoken = language;
    this.describe();
    this.invalidate();
  }

  override connectedCallback(): void {
    this.setAttribute("role", "button");
    this.tabIndex = 0;
    this.describe();
    super.connectedCallback();
  }

  protected override reset(): void {
    super.reset();
    this.memory = newMemory();
  }

  protected draw(painter: Painter, now: number, size: Size): boolean {
    if (remember(this.memory, shownParcel(this.shown), now)) restart(this.motions, now);
    const { yaw } = this.view(now);
    const frame = conveyorFrame(this.shown, this.memory, this.motions, now, { yaw, text: this.textSize, still: this.still });
    drawConveyor(painter, frame, size, texts());
    this.style.cursor = this.turn.dragging ? "grabbing" : "";
    return moves(frame);
  }

  protected activate(): void {
    this.dispatchEvent(new CustomEvent("vfox-open"));
  }

  private describe(): void {
    this.setAttribute("aria-label", pipelineSays(this.shown));
  }
}

customElements.define("vfox-conveyor", ConveyorPicture);
