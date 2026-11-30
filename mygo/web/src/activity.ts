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

// <vfox-activity>: the picture of the installations on their way, in the mode that its `mode` says: a conveyor, which
// turns when it is dragged, an orbit, a loom, locks or a rhythm. A press opens the tasks (it says so with the event
// vfox-open).

import { drawActivity } from "./activity-draw";
import { activityFrame, moves, newMemory, remember } from "./activity-model";
import type { ActivityTexts } from "./activity-paint";
import { parseMode, type ActivityMode } from "./activity-view";
import type { Size } from "./camera";
import { conveyorFrame, restart, YAW_RANGE } from "./conveyor-model";
import { t, tf, type Lang } from "./i18n";
import type { Painter } from "./paint";
import { Picture } from "./picture";
import { pipelineSays, shownParcel, type Pipeline } from "./scene";

function texts(): ActivityTexts {
  return {
    stages: [t("conveyorResolve"), t("conveyorDownload"), t("conveyorVerify"), t("conveyorUnpack"), t("conveyorInstalled")],
    failed: t("conveyorFailed"),
    cancelled: t("statusCancelled"),
    shelf: t("conveyorShelf"),
    percent: (percent) => tf("conveyorPercent", { percent }),
    queued: (count) => tf("conveyorQueued", { count }),
  };
}

export class ActivityPicture extends Picture {
  private shown: Pipeline = { queue: [], ended: [] };
  private chosen: ActivityMode = "conveyor";
  private memory = newMemory();
  private spoken: Lang | null = null;

  constructor() {
    super({ yaw: YAW_RANGE, low: 0, high: 0 });
  }

  /** How the picture shows the installations; another mode starts anew, with nothing that it remembers. */
  set mode(mode: ActivityMode) {
    const chosen = parseMode(mode);
    // The style of a mode, such as the cursor of one that turns, goes by the attribute.
    this.setAttribute("mode", chosen);
    if (chosen === this.chosen) return;
    this.chosen = chosen;
    this.reset();
    this.invalidate();
  }

  /** What the picture shows. */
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
    if (!this.hasAttribute("mode")) this.setAttribute("mode", this.chosen);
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
    const options = { text: this.textSize, still: this.still };
    const turns = this.chosen === "conveyor";
    const frame = turns
      ? conveyorFrame(this.shown, this.memory, this.motions, now, { ...options, yaw: this.view(now).yaw })
      : activityFrame(this.chosen, this.shown, this.memory, this.motions, now, options);
    drawActivity(painter, frame, size, texts());
    this.style.cursor = turns && this.turn.dragging ? "grabbing" : "";
    return moves(frame);
  }

  protected activate(): void {
    this.dispatchEvent(new CustomEvent("vfox-open"));
  }

  private describe(): void {
    this.setAttribute("aria-label", pipelineSays(this.shown));
  }
}

customElements.define("vfox-activity", ActivityPicture);
