-- Copyright 2026 Han Li and contributors
--
-- Licensed under the Apache License, Version 2.0 (the "License");
-- you may not use this file except in compliance with the License.
-- You may obtain a copy of the License at
--
--   http://www.apache.org/licenses/LICENSE-2.0
--
-- Unless required by applicable law or agreed to in writing, software
-- distributed under the License is distributed on an "AS IS" BASIS,
-- WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
-- See the License for the specific language governing permissions and
-- limitations under the License.


-- A plugin with a profile of its own, lib/vfox-plus.json, which the reusable
-- workflow profile-lint.yml checks in the CI of this repository as it checks
-- those of plugin repositories.

PLUGIN = {
    name = "profiled",
    version = "0.1.0",
    homepage = "https://github.com/version-fox/vfox-plus",
    license = "Apache-2.0",
    description = "A plugin that ships a profile of vfox plus.",
    minRuntimeVersion = "1.0.0",
}
