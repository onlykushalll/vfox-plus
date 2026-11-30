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

// The drawing of the picture of the installations in the mode of its frame (mygo/ui/picture/activity.go).

import type { ActivityFrame } from "./activity-model";
import { Painting, type ActivityTexts } from "./activity-paint";
import type { Size } from "./camera";
import { drawConveyor } from "./conveyor-draw";
import type { ConveyorFrame } from "./conveyor-model";
import { drawLocks } from "./locks-draw";
import { drawLoom } from "./loom-draw";
import { drawOrbit } from "./orbit-draw";
import { CORNER, type Painter } from "./paint";
import { drawRhythm } from "./rhythm-draw";

const isConveyor = (frame: ActivityFrame): frame is ConveyorFrame => frame.mode === "conveyor";

/** Draws the picture of the installations into a picture of `size`. */
export function drawActivity(painter: Painter, frame: ActivityFrame, size: Size, texts: ActivityTexts): void {
  const bounds = { x: 0, y: 0, w: size.w, h: size.h };
  painter.clip(bounds, CORNER, () => {
    painter.fill(bounds, painter.cs.surfaceContainerLow);
    if (isConveyor(frame)) {
      drawConveyor(new Painting(painter, frame, size, texts));
      return;
    }
    const painting = new Painting(painter, frame, size, texts);
    switch (frame.mode) {
      case "orbit":
        drawOrbit(painting);
        break;
      case "loom":
        drawLoom(painting);
        break;
      case "locks":
        drawLocks(painting);
        break;
      default:
        drawRhythm(painting);
    }
  });
}
