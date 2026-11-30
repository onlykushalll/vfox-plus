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

// The pictures of the overview (mygo/ui/pictures.go): that of the installations, in the mode that the person chooses,
// with its stages in words, and the map of what is in use, which the list stands for on request
// (docs/en/dev/ui-spec.md#overview).

import "./activity";
import "./activity-choice";
import "./atlas";
import { html, nothing } from "lit-html";
import { chooseMode, chosenMode, type ActivityMode } from "./activity-view";
import { getLang, t } from "./i18n";
import { openProject } from "./project-actions";
import { update } from "./render";
import { navigate } from "./router";
import { opening, shownParcel, steps, type MapNode, type Parcel, type Pipeline, type SceneMap } from "./scene";
import { groupHeader, icon } from "./ui";

/** The stages of an installation in a row: those that are over, the one that it is at, and those to come. */
function stepsRow(parcel: Parcel) {
  return html`<ol class="steps" id="conveyorSteps">${steps(parcel).map(
    (step) => html`<li class=${"step " + step.state} aria-current=${step.state === "current" ? "step" : nothing}>
      ${icon(step.icon, "sm")}<span>${step.name}</span><span class="sr-only">, ${step.said}</span>
    </li>`,
  )}</ol>`;
}

/**
 * The title of what installs, with the choice of how it is pictured, which the browser keeps, and the way to all tasks.
 */
export function activityHeader(action: unknown) {
  return groupHeader(
    t("activity"),
    html`<div class="groupactions">
      <vfox-activity-choice id="activityChoice" .mode=${chosenMode()} .language=${getLang()}
        @vfox-choose=${(event: CustomEvent<ActivityMode>) => chooseMode(event.detail)}></vfox-activity-choice>
      ${action}
    </div>`,
    "h-activity",
  );
}

/** The picture of the installations, which opens the tasks, and under it the stages of the one that it shows. */
export function activityCard(pipeline: Pipeline) {
  const parcel = shownParcel(pipeline);
  return html`<vfox-activity id="activity" .mode=${chosenMode()} .pipeline=${pipeline} .language=${getLang()}
      @vfox-open=${() => navigate({ page: "tasks" })}></vfox-activity>
    ${parcel ? stepsRow(parcel) : nothing}`;
}

/** How the person chose to see what is in use. */
export type View = "map" | "list";

const STORED = "vfox-plus-overview-view";

// The choice while no storage keeps it, as in private modes.
let chosen: View | null = null;

/** The view that the person chose last, or the map when they chose none. */
export function chosenView(): View {
  if (chosen) return chosen;
  try {
    return localStorage.getItem(STORED) === "list" ? "list" : "map";
  } catch {
    return "map";
  }
}

function choose(view: View): void {
  chosen = view;
  try {
    localStorage.setItem(STORED, view);
  } catch {
    /* private mode */
  }
  update();
}

/** The choice between the map and the list of what is in use. */
export function viewChoice(view: View, labelledBy: string) {
  const button = (value: View, symbol: unknown, label: string) =>
    html`<button type="button" data-view=${value} aria-pressed=${view === value} @click=${() => choose(value)}>${symbol}<span>${label}</span></button>`;
  return html`<div class="seg viewseg" id="viewSeg" role="group" aria-labelledby=${labelledBy}>
    ${button("map", icon("hub", "sm"), t("viewMap"))}${button("list", icon("list", "sm"), t("viewList"))}
  </div>`;
}

/** Opens what a node of the map stands for. */
function openNode(map: SceneMap, node: MapNode): void {
  const target = opening(map, node);
  if (target.page === "project") openProject(target.path);
  else navigate({ page: "toolchain", sdk: target.sdk, download: false });
}

/** The map of what is in use. */
export function mapCard(map: SceneMap) {
  return html`<vfox-atlas id="atlas" .map=${map} .language=${getLang()}
    @vfox-open=${(event: CustomEvent<MapNode>) => openNode(map, event.detail)}></vfox-atlas>`;
}
