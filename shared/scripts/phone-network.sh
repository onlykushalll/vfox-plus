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

# Keep the emulator that runs to its mobile network, for the emulator job of
# .github/workflows/phone.yml: the WiFi that the emulator plays drops every few
# seconds on some emulators of CI, and each switch between it and the mobile
# network breaks the connections of the app, as in a run whose pairing lost its
# connection after the button that trusts the computer. Where the device cannot
# reach this computer, at 10.0.2.2, without its WiFi, the WiFi stays.
#
#   phone-network.sh
set -euo pipefail

adb shell svc data enable
adb shell svc wifi disable
for _ in $(seq 30); do
  if adb shell ping -c 1 -W 2 10.0.2.2 >/dev/null 2>&1; then
    exit 0
  fi
  sleep 2
done
echo "::warning title=The WiFi of the emulator stays::The device cannot reach this computer without it."
adb shell svc wifi enable
