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

// Package shells finds the shells of a machine, as Windows Terminal finds those of
// Windows, says whether vfox is activated in each by reading its startup files,
// activates vfox in one when the person asks for it, and offers the shells that
// vfox works with and that the machine lacks, with where to get them (see
// docs/en/dev/vfox-cli-contract.md#finding-shells). The machine is the one of the
// application (Local) or an environment that it is connected to (Remote).
//
// Finding shells changes nothing, runs no interactive shell and loads no profile,
// starts no environment, and ends within a bounded time.
package shells
