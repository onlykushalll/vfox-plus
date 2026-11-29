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

// What the list of the versions that can be downloaded shows: the filter chips of
// the facets that some version has, and the versions that the chips and the search
// leave.

import type { Facet, VersionEntry } from "./api";

/** The chosen values of the facets, by the id of the facet. */
export type Chosen = Record<string, Record<string, boolean>>;

/** The facets with the values that some version has, in the order of the profile; those without one are left out. */
export function facetGroups(facets: Facet[], versions: VersionEntry[]): Facet[] {
  const out: Facet[] = [];
  for (const facet of facets) {
    const present = new Set(versions.flatMap((version) => version.facets?.[facet.id] ?? []));
    const values = facet.values.filter((value) => present.has(value));
    if (values.length) out.push({ ...facet, values });
  }
  return out;
}

/** The versions that have one of the chosen values of each facet, and whose name or note holds the search. */
export function filterVersions(versions: VersionEntry[], chosen: Chosen, query: string): VersionEntry[] {
  const q = query.toLowerCase();
  return versions.filter((version) => {
    for (const [facet, values] of Object.entries(chosen)) {
      const wanted = Object.keys(values);
      if (wanted.length && !wanted.some((value) => version.facets?.[facet]?.includes(value))) return false;
    }
    return !q || version.Version.toLowerCase().includes(q) || (version.Note || "").toLowerCase().includes(q);
  });
}
