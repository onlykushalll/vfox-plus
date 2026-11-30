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

// What the page says of an environment: its name, what it is and how it is.

import type { Environment, Environments, VfoxStatus } from "./api";
import { t, type Key } from "./i18n";
import { LOCAL } from "./scope";

/** How an environment is, which marks it: nothing asked yet, working, working with a limit, failing or not running. */
export type Health = "" | "good" | "warning" | "error" | "off";

/** The environment with an ID, or what is known of one that the computer no longer lists, from its ID. */
export function findEnvironment(list: Environments | null, id: string): Environment {
  const found = list?.environments.find((e) => e.id === id);
  if (found) return found;
  const prefix = id.split(":")[0];
  const kind = prefix === "wsl" || prefix === "container" || prefix === "ssh" ? prefix : LOCAL;
  return { id, kind, name: kind === LOCAL ? "" : id, running: true };
}

export function environmentName(e: Environment): string {
  if (e.id === LOCAL) return t("envThisComputer");
  return e.name || e.id;
}

/** The icon of the kind of an environment. */
export function environmentIcon(e: Environment): string {
  switch (e.kind) {
    case "wsl":
      return "terminal";
    case "container":
      return "package-2";
    case "ssh":
      return "dns";
  }
  return "computer";
}

const KINDS: Record<string, Key> = { wsl: "envKindWsl", container: "envKindContainer", ssh: "envKindSsh" };

/** What an environment is: its kind, with the image of a container, the distribution whose Docker runs it or the destination of an SSH host. */
export function environmentAbout(e: Environment): string {
  const kind = KINDS[e.kind] ? t(KINDS[e.kind]) : "";
  return [kind, e.detail || ""].filter(Boolean).join(" · ");
}

// How an SSH host failed, in a few words, and why with what to do about it, by the reason that the computer gives.
const SSH_FAILURES: Record<string, [Key, Key]> = {
  authentication: ["sshShortAuthentication", "sshFailureAuthentication"],
  unknownHostKey: ["sshShortUnknownHostKey", "sshFailureUnknownHostKey"],
  changedHostKey: ["sshShortChangedHostKey", "sshFailureChangedHostKey"],
  unreachable: ["sshShortUnreachable", "sshFailureUnreachable"],
  unsupported: ["sshShortUnsupported", "sshFailureUnsupported"],
  noClient: ["sshShortNoClient", "sshFailureNoClient"],
  failed: ["sshShortFailed", "sshFailureFailed"],
};

/** How an SSH host failed, in a few words; a reason of a newer computer is a failure. */
export function sshShortFailure(reason: string): string {
  return t((SSH_FAILURES[reason] ?? SSH_FAILURES.failed)[0]);
}

/** Why an SSH host cannot be reached, and what to do about it. */
export function sshFailureText(reason: string): string {
  return t((SSH_FAILURES[reason] ?? SSH_FAILURES.failed)[1]);
}

/** Whether the command that connects to a host in a terminal helps with a failure. */
export function sshCommandHelps(reason: string): boolean {
  return reason !== "unreachable" && reason !== "unsupported" && reason !== "noClient";
}

/** How an environment is, once something asked for it; empty for a computer that said nothing of its vfox. */
export function environmentState(e: Environment, vfox: VfoxStatus | undefined, starting: boolean): string {
  const local = e.id === LOCAL;
  const ssh = e.kind === "ssh";
  if (starting) return t(ssh ? "envConnecting" : "envStarting");
  if (!e.running && !local) {
    if (!ssh) return t("envStopped");
    return e.failure ? sshShortFailure(e.failure.reason) : t("envNotConnected");
  }
  if (ssh && e.failure && vfox?.availability === "broken") return sshShortFailure(e.failure.reason);
  if (!vfox || vfox.availability === "unknown") return local ? "" : t("envRunning");
  switch (vfox.availability) {
    case "ready":
      return "vfox " + vfox.version;
    case "outdated":
      return t("envOutdated").replace("{version}", () => vfox.version);
    case "notFound":
      return t("envNoVfox");
    case "broken":
      return t("envBroken");
    case "stopped":
      return t("envStopped");
  }
  return t("envChecking");
}

export function environmentHealth(e: Environment, vfox: VfoxStatus | undefined, starting: boolean): Health {
  if (starting) return "";
  if (!e.running && e.id !== LOCAL) return e.kind === "ssh" && e.failure ? "error" : "off";
  switch (vfox?.availability) {
    case "ready":
      return "good";
    case "outdated":
      return "warning";
    case "notFound":
    case "broken":
      return "error";
    case "stopped":
      return "off";
  }
  return "";
}

/** The environment of a task, for a computer with more than one; empty for a computer with only its own. */
export function taskPlace(list: Environments | null, environment: string | undefined): string {
  if (!list || list.environments.length < 2) {
    return environment && environment !== LOCAL ? environmentName(findEnvironment(list, environment)) : "";
  }
  return environmentName(findEnvironment(list, environment || LOCAL));
}
