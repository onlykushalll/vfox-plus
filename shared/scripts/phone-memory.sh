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

# Measure the memory of the phone app on the emulator that runs and drive its
# paired session, as the emulator job of .github/workflows/phone.yml does:
# against a computer of the small machine (phone-desktop.sh profiles), the app
# is installed anew, started cold five times and, on the mobile network of the
# device, paired through its deep link, with the checks of the key back, of the
# field of the pairing link, of the dialogs, of a tap on the map and of the key
# back after Android made the activity again (vfxtool measure-apk).
#
#   phone-memory.sh [--report-broken]
#
# It reads $RUNNER_TEMP/vfxtool, $RUNNER_TEMP/vfox-plus-e2e and the APK at $APK,
# runs in the root of the repository, and writes the memory to
# $RUNNER_TEMP/memory-android (memory.txt, which the memory report reads, and
# the readings), the screenshot of the first screen to
# $RUNNER_TEMP/screenshot-android.png, and the screens and the log of the paired
# session to $RUNNER_TEMP/phone-e2e/shots. With --report-broken, a run that fails
# on an emulator that broke (phone-broken.sh) ends well and says
# measure-again=true in the outputs of the step, for a step that measures again
# on a new one. What the failed run left moves to
# $RUNNER_TEMP/phone-e2e/first-measurement.
set -euo pipefail

if [ "$#" -gt 1 ] || { [ "$#" -eq 1 ] && [ "$1" != --report-broken ]; }; then
  echo "usage: $0 [--report-broken]" >&2
  exit 2
fi

computer="$RUNNER_TEMP/phone-e2e/profiles"
shots="$RUNNER_TEMP/phone-e2e/shots"
memory="$RUNNER_TEMP/memory-android"

measure() {
  # An app that is installed already would not start unpaired.
  if adb shell pm list packages dev.vfox.vfoxplus | grep -q .; then
    adb uninstall dev.vfox.vfoxplus || return
  fi
  shared/scripts/phone-desktop.sh profiles || return
  # measure-apk pairs with the computer at once, and asks it for a pairing link
  # each time it opens one, which goes to a file of its own: a secret, never
  # printed.
  "$RUNNER_TEMP/vfxtool" measure-apk --apk "$APK" --output "$memory" --cold-runs 5 \
    --screenshot "$RUNNER_TEMP/screenshot-android.png" --loopback-link-file "$computer/loopback-link.txt" \
    --link-host 10.0.2.2 --pair-link-file "$computer/pairing-link.txt" --shots "$shots" --mobile-network \
    --check-back-key --check-input-type --check-dialog-insets --check-map-tap --check-back-after-recreation
}

if measure; then
  exit 0
fi
if [ "$#" -eq 0 ]; then
  exit 1
fi
why="$(shared/scripts/phone-broken.sh "$shots")" || exit 1
echo "::warning title=The memory is measured again::After the run failed, $why: it is measured again on a new emulator."
first="$RUNNER_TEMP/phone-e2e/first-measurement"
mkdir -p "$first"
cp "$computer/desktop.log" "$first/" 2>/dev/null || true
if [ -d "$shots" ]; then mv "$shots" "$first/shots"; fi
if [ -d "$memory" ]; then mv "$memory" "$first/memory"; fi
echo "measure-again=true" >>"$GITHUB_OUTPUT"
