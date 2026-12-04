// Copyright 2026 Han Li and contributors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package androidrecreate keeps the phone app as it was when Android makes its activity again, as it does for the
// colours of a new wallpaper or the bold text of the accessibility, and for an activity that it comes back to after it
// ended the app. mygo (0.11.1) then gets two things wrong:
//
//   - it opens the link of the activity's intent once more, which Android keeps: a pairing link that the app was opened
//     with brought the dialog that trusts the computer back over whatever the person was doing;
//   - the system's back left the app, from a page above the tabs and from a dialog alike: mygo tells Android whether the
//     app takes back only when that changes, and while Android makes an activity again its windows are in none yet, so
//     that the callback of the new activity took nothing.
//
// The native code of the package (android/VfoxRecreatePlugin.kt, which mygo-plugin.json names and `mygo build` compiles
// into the app) takes the link out of the intent of an activity that Android makes again, before mygo opens it, and
// tells Android again what the app takes once the views are in the window of the new activity. Importing the package is
// all that it takes; other systems have nothing of it. The emulator of CI checks both
// (vfxtool measure-apk --check-back-after-recreation).
package androidrecreate
