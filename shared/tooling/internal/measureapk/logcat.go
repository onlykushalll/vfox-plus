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

package measureapk

import (
	"fmt"
	"regexp"
	"strings"
)

// logEntry is one line of `logcat -v threadtime`: the process that wrote it, its level (V, D, I, W,
// E, F or S), its tag and its message.
type logEntry struct {
	process, level, tag, message string
}

// logLine matches one line of `logcat -v threadtime`: the date, the time, the process and the
// thread, then the level, the tag, and the message.
var logLine = regexp.MustCompile(`^\S+\s+\S+\s+(\d+)\s+\d+\s+([VDIWEFS])\s+([^:]+?)\s*:\s?(.*)$`)

// uiautomatorFrame is in the stack of a crash of uiautomator, the command of the device that reads the
// screens for the tool. On a slow emulator it fails now and then, with a timeout while it connects
// (`Timeout while connecting UiAutomation`), and the next read succeeds; its crash is not the app's.
const uiautomatorFrame = "com.android.commands.uiautomator."

// emulatorGLNoise matches the messages that the software GL of the emulator writes into the log of
// the app at the error level under the tag mygo: it reports the bindings of the attributes of its
// shaders, and nothing failed (docs/en/dev/memory.md, the first screen of the emulator).
var emulatorGLNoise = regexp.MustCompile(`s_glBindAttribLocation: bind attrib`)

// failedDump matches, as tag/message, what Android writes at the fatal level when it cannot take the stacks of one of
// its processes, as it does for the report of one that does not answer: SELinux does not let crash_dump attach to
// keystore (Android's b/376065666), and keystore says that the helper failed; and a process that the system kills for
// not answering while crash_dump takes its stacks is gone before crash_dump attaches to it, as the search of Google was
// on a slow emulator of CI. Nothing crashed: a process that crashes writes its fatal signal.
var failedDump = regexp.MustCompile(`^(crash_dump(32|64)?/.*failed to attach to thread \d+: (Permission denied|No such process)|` +
	`libc/Unwind request: crash_dump helper failed to exec, or was killed)$`)

// processStart is in the line that Android writes when it starts a process, with its number and its
// name, crashProcess starts the line of a crash of Java that names the process that crashed,
// fatalSignal is the line of libc as a signal ends a process, which names it, with only the last 15
// bytes of a longer name, and tombstone is the line of the report of a native crash, which
// crash_dump writes in a process of its own, that names the process that crashed.
var (
	processStart = regexp.MustCompile(`Start proc (\d+):([^/\s]+)/`)
	crashProcess = regexp.MustCompile(`^Process: ([^,\s]+), PID: (\d+)`)
	fatalSignal  = regexp.MustCompile(`^Fatal signal \d+ .*\bpid (\d+) \((.+)\)$`)
	tombstone    = regexp.MustCompile(`^pid: (\d+), tid: \d+, name: .* >>> (\S+) <<<$`)
)

// otherProcesses returns the numbers of the processes that the log shows to be of other
// applications than the package pkg: a slow emulator crashes its launcher, its dialer or its
// search now and then, and their errors are not the app's. A process that the log names for the
// package, or one of its processes (pkg:name), or does not name at all, is not among them.
func otherProcesses(entries []logEntry, pkg string) map[string]bool {
	own, other := map[string]bool{}, map[string]bool{}
	mark := func(process string, ours bool) {
		if ours {
			own[process] = true
		} else {
			other[process] = true
		}
	}
	note := func(process, name string) { mark(process, name == pkg || strings.HasPrefix(name, pkg+":")) }
	for _, e := range entries {
		if match := processStart.FindStringSubmatch(e.message); match != nil && e.tag == "ActivityManager" {
			note(match[1], match[2])
		}
		if match := crashProcess.FindStringSubmatch(e.message); match != nil && e.tag == "AndroidRuntime" {
			note(match[2], match[1])
		}
		// A process that started before the log is named only as it crashes.
		if match := fatalSignal.FindStringSubmatch(e.message); match != nil && e.tag == "libc" {
			name, _, _ := strings.Cut(match[2], ":")
			mark(match[1], strings.HasSuffix(pkg, name))
		}
		if match := tombstone.FindStringSubmatch(e.message); match != nil && e.tag == "DEBUG" {
			note(match[1], match[2])
			// The process that writes the report writes nothing else.
			note(e.process, match[2])
		}
	}
	for process := range own {
		delete(other, process)
	}
	return other
}

// parseLog reads the entries of a log. Lines that are not entries, such as the markers of the
// buffers, are left out.
func parseLog(text string) []logEntry {
	var entries []logEntry
	for _, line := range strings.Split(text, "\n") {
		if match := logLine.FindStringSubmatch(strings.TrimRight(line, "\r")); match != nil {
			entries = append(entries, logEntry{process: match[1], level: match[2], tag: match[3], message: match[4]})
		}
	}
	return entries
}

// appErrors returns the errors of the application of the package pkg that the log shows, one line
// each: a fatal message of any tag but those of a dump of stacks that failed (failedDump), an error of
// the Android runtime (a crash) that is not uiautomator's, and an error that the app writes to its
// standard error, which the system logs at the error level under the tag mygo (the standard output is
// logged at the info level), of every process but those that the log shows to be of other
// applications. An empty result means the app logged no error.
func appErrors(text, pkg string) []string {
	entries := parseLog(text)
	other := otherProcesses(entries, pkg)
	uiautomator := map[string]bool{}
	for _, e := range entries {
		if e.tag == "AndroidRuntime" && strings.Contains(e.message, uiautomatorFrame) {
			uiautomator[e.process] = true
		}
	}
	var problems []string
	for _, e := range entries {
		if other[e.process] {
			continue
		}
		switch {
		case e.level == "F" && !failedDump.MatchString(e.tag+"/"+e.message),
			e.tag == "AndroidRuntime" && e.level == "E" && !uiautomator[e.process],
			e.tag == "mygo" && e.level == "E" && !emulatorGLNoise.MatchString(e.message):
			problems = append(problems, fmt.Sprintf("%s/%s: %s", e.level, e.tag, e.message))
		}
	}
	return problems
}

// anrs returns the lines of the log that the system wrote for an application of the package pkg
// that did not answer. They are reported and are not failures: the emulator draws its first
// frames slowly, and an ANR there does not mean that the pairing failed.
func anrs(text, pkg string) []string {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, "ANR in "+pkg) {
			lines = append(lines, strings.TrimSpace(line))
		}
	}
	return lines
}
