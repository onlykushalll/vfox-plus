#!/usr/bin/env bash
# Copyright 2026 Han Li and contributors
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#   http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# Start a computer that the emulator job of .github/workflows/phone.yml pairs the
# phone app with: the end-to-end build of the desktop application in a virtual
# display, against the fake vfox. The one that runs before, which holds the port,
# is stopped first.
#
#   phone-desktop.sh MACHINE [NAME]
#
# MACHINE is the machine that the fake vfox plays (VFOX_PLUS_FAKE_INVENTORY) and
# whose projects the application lists (vfxtool demo-projects): profiles, with
# Node.js, Java and Flutter, or official, with every official plugin and the SDKs
# that other tools installed (VFOX_PLUS_E2E_MACHINE). The fake vfox is a copy of
# vfxtool named vfox, first on the PATH. The end-to-end build
# lists 10.0.2.2, at which the emulator reaches this computer, as one of its
# addresses (VFOX_PLUS_E2E_ADDRESSES).
#
# It reads $RUNNER_TEMP/vfxtool and $RUNNER_TEMP/vfox-plus-e2e, runs in the root
# of the repository, and keeps the files of the machine in
# $RUNNER_TEMP/phone-e2e/NAME, which is MACHINE where no NAME is given: its home,
# desktop.log, and loopback-link.txt, the link that the application writes when it
# starts, which `vfxtool measure-apk` (--loopback-link-file) and `vfxtool
# phone-link` pair with. The link works once, and for five minutes.
set -euo pipefail

if [ "$#" -lt 1 ] || [ "$#" -gt 2 ]; then
  echo "usage: $0 profiles|official [NAME]" >&2
  exit 2
fi

machine=$1
dir="$RUNNER_TEMP/phone-e2e/${2:-$machine}"
home="$dir/home"
# The folders of the projects have the same paths for every machine: the pictures
# show them.
projects=/tmp/vfox-plus-demo

# The brackets keep pkill and pgrep from matching a shell whose command line has
# the pattern.
pkill -f '[v]fox-plus-e2e' || true
for _ in $(seq 100); do
  pgrep -f '[v]fox-plus-e2e' >/dev/null || break
  sleep 0.1
done
pkill -KILL -f '[v]fox-plus-e2e' || true

# A computer that was started before under NAME, as for a try of the pictures
# that is taken again, starts afresh: vfxtool demo-projects makes its settings
# anew, and the links that it wrote are spent.
rm -rf "$home" "$dir/loopback-link.txt" "$dir/pairing-link.txt"
mkdir -p "$home/bin" "$home/run" "$home/.config/vfox-plus"
chmod 700 "$home/run"
cp "$RUNNER_TEMP/vfxtool" "$home/bin/vfox"
rm -rf "$projects"
"$RUNNER_TEMP/vfxtool" demo-projects --machine "$machine" "$projects" "$home/.config/vfox-plus/settings.json"

# Only the machine of every official plugin has the SDKs of other tools: the
# memory of the paired app is measured as it was before.
if [ "$machine" = official ]; then
  export VFOX_PLUS_E2E_MACHINE=1
fi

# The application outlives this script: it writes to its log, not to the output of
# the step, which would wait for it.
HOME="$home" XDG_CONFIG_HOME="$home/.config" XDG_RUNTIME_DIR="$home/run" PATH="$home/bin:$PATH" NO_COLOR=1 \
  VFOX_PLUS_FIXTURES="$PWD/shared/fixtures/vfox-1.1.0" VFOX_PLUS_FAKE_INVENTORY="$machine" \
  VFOX_PLUS_E2E_ADDRESSES=10.0.2.2 VFOX_PLUS_E2E_LINK="$dir/loopback-link.txt" \
  setsid xvfb-run -a -s "-screen 0 1280x800x24" dbus-run-session -- "$RUNNER_TEMP/vfox-plus-e2e" \
  >"$dir/desktop.log" 2>&1 </dev/null &
