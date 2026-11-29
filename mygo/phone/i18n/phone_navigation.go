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

package i18n

// The messages of the destinations of the app, and of the dock of the tasks that
// is at the bottom of its pages.
func init() {
	Register(map[string][2]string{
		"overview": {
			"Overview",
			"总览",
		},
		"projects": {
			"Projects",
			"项目",
		},
		"toolchain": {
			"Toolchain",
			"工具链",
		},
		"allTasks": {
			"All tasks",
			"全部任务",
		},
		"dockDownloading": {
			"Downloading {n}%",
			"下载中 {n}%",
		},
		"dockRunning": {
			"Running",
			"运行中",
		},
		"dockOthers": {
			"{n} more running",
			"另有 {n} 个运行中",
		},
		"dockQueued": {
			"{n} queued",
			"还有 {n} 个排队",
		},
		"dockFailed": {
			"{title} failed",
			"{title} 失败",
		},
		"dockDismiss": {
			"Dismiss",
			"忽略",
		},
	})
}
