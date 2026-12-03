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

# Install packages of the Android SDK for the jobs of
# .github/workflows/phone.yml, up to three times: Google has cut downloads of
# the emulator and of its system image ("Premature EOF"), which failed the job.
#
#   android-packages.sh PACKAGE...
#
# It runs the sdkmanager on the PATH, that of android-actions/setup-android,
# which has accepted the licenses.
set -euo pipefail

if [ "$#" -eq 0 ]; then
  echo "usage: $0 PACKAGE..." >&2
  exit 2
fi

tries=3
for try in $(seq "$tries"); do
  # Not a pipe: yes ends with a broken pipe, which pipefail would take for a failure.
  if sdkmanager "$@" < <(yes); then
    exit 0
  fi
  if [ "$try" -lt "$tries" ]; then
    echo "::warning title=The Android SDK is installed again::sdkmanager failed (try $try of $tries)."
    sleep 20
  fi
done
echo "::error::sdkmanager failed in $tries tries."
exit 1
