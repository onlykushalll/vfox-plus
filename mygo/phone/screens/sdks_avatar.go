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

package screens

import "github.com/version-fox/vfox-plus/mygo/ui/kit"

// sdkAvatar draws the avatar of a plugin as the desktop does, whose pictures the
// phone shows too, and the web interface: its letters (kit.Initial) on the shape
// and in the colours that a hash of its name picks, so that a plugin is known by
// them everywhere. The toolkit attaches the shape to the view when it is built, so
// nothing needs to be kept.
func sdkAvatar(k kit.Ctx, name string, size float32) {
	kit.Avatar(k, kit.AvatarSpec{Name: name, Size: size})
}
