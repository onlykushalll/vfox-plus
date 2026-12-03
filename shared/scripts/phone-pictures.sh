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

# Take the pictures of the user guide of the phone app on the emulator that runs,
# as the emulator job of .github/workflows/phone.yml does on pull requests and
# pushes: against a new computer of the small machine (phone-desktop.sh profiles),
# with the app installed anew, so that it starts unpaired.
#
#   phone-pictures.sh [--report-broken]
#
# It reads $RUNNER_TEMP/vfxtool, $RUNNER_TEMP/vfox-plus-e2e and the APK at $APK,
# runs in the root of the repository, and writes the pictures to
# $RUNNER_TEMP/phone-pictures/raw, and the files of the computer and of the run to
# $RUNNER_TEMP/phone-e2e/pictures.
#
# The emulator can break while the pictures are taken, which says nothing of the
# app: its process, with the OpenGL ES renderer of SwiftShader, once ended while
# the overview with its map was scrolled, and System UI once stopped answering
# there for minutes, under the dialog that says so, which came back after every
# Wait. With --report-broken, a run that fails on an emulator that no longer
# answers, or whose log says that System UI did not answer, ends well and says
# take-again=true in the outputs of the step, for a step that takes the pictures
# again on a new one. The screens and the logs of the failed run move to
# $RUNNER_TEMP/phone-e2e/pictures/shots-of-the-first-try.
set -euo pipefail

if [ "$#" -gt 1 ] || { [ "$#" -eq 1 ] && [ "$1" != --report-broken ]; }; then
  echo "usage: $0 [--report-broken]" >&2
  exit 2
fi

dir="$RUNNER_TEMP/phone-e2e/pictures"

take() {
  # The app of the memory run is paired with its computer.
  if adb shell pm list packages dev.vfox.vfoxplus | grep -q .; then
    adb uninstall dev.vfox.vfoxplus || return
  fi
  shared/scripts/phone-desktop.sh profiles pictures || return
  # A pairing link lasts five minutes, so it is asked for at the last moment; it
  # goes to a file of its own: a secret, never printed.
  "$RUNNER_TEMP/vfxtool" phone-link --loopback-link-file "$dir/loopback-link.txt" --host 10.0.2.2 \
    --output "$dir/pairing-link.txt" --wait 180 || return
  "$RUNNER_TEMP/vfxtool" measure-apk --apk "$APK" --output "$dir/memory" --pair-link-file "$dir/pairing-link.txt" \
    --shots "$dir/shots" --pictures "$RUNNER_TEMP/phone-pictures/raw"
}

if take; then
  exit 0
fi
if [ "$#" -eq 0 ]; then
  exit 1
fi
# measure-apk keeps the log of the device of a paired session that failed. Only
# System UI counts: on the first boot of the system image of Google's APIs, many
# processes of Google's apps do not answer for a while, in runs that pass too.
if ! timeout 60 adb shell true; then
  why="the emulator no longer answers"
elif grep -q ' ActivityManager: ANR in com\.android\.systemui' "$dir/shots/logcat.txt" 2>/dev/null; then
  why="System UI of the emulator did not answer"
else
  exit 1
fi
echo "::warning title=The pictures are taken again::After they failed, $why: they are taken again on a new emulator."
if [ -d "$dir/shots" ]; then
  cp "$dir/desktop.log" "$dir/shots/" 2>/dev/null || true
  mv "$dir/shots" "$dir/shots-of-the-first-try"
fi
echo "take-again=true" >>"$GITHUB_OUTPUT"
