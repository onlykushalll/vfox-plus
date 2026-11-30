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

// The messages of the overview tab.
func init() {
	Register(map[string][2]string{
		"vfoxVersion": {
			"vfox {version}",
			"vfox {version}",
		},
		"copyCommand": {
			"Copy",
			"复制",
		},
		"activity": {
			"Activity",
			"进行中",
		},
		"attention": {
			"Needs attention",
			"待处理",
		},
		"attentionMissing": {
			"{name}: {n} versions are missing",
			"{name} 缺少 {n} 个版本",
		},
		"attentionMissingOne": {
			"{name}: 1 version is missing",
			"{name} 缺少 1 个版本",
		},
		"fillMissing": {
			"Install",
			"补齐",
		},
		"tasksMoreQueued": {
			"{n} more queued",
			"另有 {n} 个排队",
		},
		"findingsShowAll": {
			"Show all {n} findings",
			"显示全部 {n} 个检查结果",
		},
		"findingsShowFewer": {
			"Show fewer",
			"收起",
		},
		"doctorCheck": {
			"Check health",
			"检查健康",
		},
		"inUse": {
			"In use",
			"在用版本",
		},
		"recentTasks": {
			"Recent tasks",
			"最近任务",
		},
	})
}
