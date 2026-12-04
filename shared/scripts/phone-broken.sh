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

# Say why a run of `vfxtool measure-apk` that failed says nothing of the app,
# where the emulator broke under it, so that the emulator job of
# .github/workflows/phone.yml runs it again on a new one: the emulator no longer
# answers, its Android restarted, with every application, as its system_server
# ended, its System UI or its launcher stopped answering, or it was left without
# a network, as one whose mobile network never came up while its WiFi came and went.
#
#   phone-broken.sh DIR
#
# DIR holds the log of the device of the failed run (logcat.txt) and what it says
# of its network (device-network.txt), which measure-apk keeps. It prints why
# and succeeds where the emulator broke, and fails where it did not. Of the
# processes that do not answer, only System UI and the launcher count: many other
# processes of an emulator do not answer for a while after its boot, in runs that
# pass too.
set -euo pipefail

if [ "$#" -ne 1 ]; then
  echo "usage: $0 DIR" >&2
  exit 2
fi

if ! timeout 60 adb shell true >/dev/null 2>&1; then
  echo "the emulator no longer answers"
elif grep -qaE 'Exit zygote because system server|Fatal signal [0-9]+ .*, pid [0-9]+ \(system_server\)' "$1/logcat.txt" 2>/dev/null; then
  # A log read right after the signal that ended system_server may not have
  # what Zygote writes once it is gone yet.
  echo "Android restarted under the app, as its system_server ended"
elif grep -qa ' ActivityManager: ANR in com\.android\.systemui' "$1/logcat.txt" 2>/dev/null; then
  echo "System UI of the emulator did not answer"
elif grep -qa 'Application Not Responding: com\.android\.launcher3' "$1/logcat.txt" 2>/dev/null; then
  # Its own dialog goes over the app, and comes back when the tool closes it:
  # the pairing cannot be driven while it is there.
  echo "the launcher of the emulator did not answer"
elif grep -qa 'connect: Network is unreachable' "$1/device-network.txt" 2>/dev/null; then
  # The ping of the computer found no route to it, which no app can take away.
  echo "the emulator was left without a network"
else
  exit 1
fi
