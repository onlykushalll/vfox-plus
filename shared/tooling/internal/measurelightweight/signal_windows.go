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

//go:build windows

package measurelightweight

import "os"

// closeSignal is what the tool sends to the application on Windows, where it
// cannot measure anything (it reads /proc) and only has to compile.
var closeSignal os.Signal = os.Interrupt

// heapProfileSignal is unavailable on Windows, where this tool does not measure.
var heapProfileSignal os.Signal
