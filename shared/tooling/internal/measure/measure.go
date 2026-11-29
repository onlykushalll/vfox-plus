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

// Package measure ports shared/tools/measure.sh: it starts the application with a
// fresh HOME and the fake vfox of shared/fixtures, drives it to the overview and to
// the versions of Node.js through the automation plugin (see package appsession), and
// prints the resident (RSS) and proportional (PSS) set size of the application and
// all of its child processes at each measuring point.
package measure

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/version-fox/vfox-plus/shared/tooling/internal/appsession"
)

// MemoryOf returns the resident and proportional set size of pid and all of
// its descendants, as "RSS <n> MB, PSS <n> MB in <n> processes", mirroring
// memory_of in measure.sh. Sizes are read from
// /proc/<pid>/task/*/children (process tree) and /proc/<pid>/smaps_rollup.
func MemoryOf(pid int) string {
	return UsageOf(pid).Summary()
}

// Summary is the usage in the form of the lines of the memory artifacts: the resident and the
// proportional set in MB, and the number of processes.
func (u Usage) Summary() string {
	return fmt.Sprintf("RSS %d MB, PSS %d MB in %d processes", u.RSS/1024, u.PSS/1024, u.Processes)
}

// PrivateSummary is the usage in the form of the lines of the private memory artifact: the private
// memory in KB, and the number of processes.
func (u Usage) PrivateSummary() string {
	return fmt.Sprintf("private %d KB in %d processes", u.Private, u.Processes)
}

// Usage is the memory that a process and its descendants occupy, in KB.
type Usage struct {
	// RSS is the resident set: every page of the processes that is in memory, the pages of the
	// files that they map included, which the system can take back whenever it needs the memory.
	RSS int64
	// PSS is the proportional set: the pages that several processes share are shared out
	// between them.
	PSS int64
	// Private is the anonymous memory, the heap and the stacks: what the processes hold that
	// the system cannot take back without writing it somewhere. It is the memory that a change
	// of the program adds or saves, where RSS also moves with how much of its code was touched.
	Private int64
	// Processes is how many processes there are, the first included.
	Processes int
}

// UsageOf reads the memory of pid and all of its descendants.
func UsageOf(pid int) Usage {
	pids := []int{pid}
	for i := 0; i < len(pids); i++ {
		pattern := fmt.Sprintf("/proc/%d/task/*/children", pids[i])
		matches, _ := filepath.Glob(pattern)
		for _, m := range matches {
			data, err := os.ReadFile(m)
			if err != nil {
				continue
			}
			for _, field := range strings.Fields(string(data)) {
				child, err := strconv.Atoi(field)
				if err != nil {
					continue
				}
				pids = append(pids, child)
			}
		}
	}
	usage := Usage{Processes: len(pids)}
	for _, p := range pids {
		data, err := os.ReadFile(fmt.Sprintf("/proc/%d/smaps_rollup", p))
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}
			v, err := strconv.ParseInt(fields[1], 10, 64)
			if err != nil {
				continue
			}
			switch fields[0] {
			case "Rss:":
				usage.RSS += v
			case "Pss:":
				usage.PSS += v
			case "Anonymous:":
				usage.Private += v
			}
		}
	}
	return usage
}

// fixturesDirFromRoot resolves a --fixtures-root value to the directory with
// the captured outputs: the value itself when it already names a vfox-<v>
// directory, else its vfox-1.1.0 child.
func fixturesDirFromRoot(root string) string {
	if strings.HasPrefix(filepath.Base(root), "vfox-") {
		return root
	}
	return filepath.Join(root, "vfox-1.1.0")
}

func resolveFakeVfox(fixturesRootFlag, fakeVfoxFlag string) (fakeExplicit, fixturesDir string, err error) {
	if fakeVfoxFlag != "" {
		if _, serr := os.Stat(fakeVfoxFlag); serr != nil {
			return "", "", fmt.Errorf("fake vfox not found at %s: %w", fakeVfoxFlag, serr)
		}
		if fixturesRootFlag != "" {
			return fakeVfoxFlag, fixturesDirFromRoot(fixturesRootFlag), nil
		}
		if root, rerr := appsession.FindRepoRoot(); rerr == nil {
			return fakeVfoxFlag, appsession.FixturesDir(root), nil
		}
		return fakeVfoxFlag, filepath.Join(filepath.Dir(fakeVfoxFlag), "vfox-1.1.0"), nil
	}
	if fixturesRootFlag != "" {
		return "", fixturesDirFromRoot(fixturesRootFlag), nil
	}
	root, err := appsession.FindRepoRoot()
	if err != nil {
		return "", "", fmt.Errorf("%w; pass --fake-vfox or --fixtures-root", err)
	}
	return "", appsession.FixturesDir(root), nil
}

// settle is how long the application rests at a measuring point before it is
// measured: what it loads after the page has been shown has been loaded by then.
const settle = 3 * time.Second

// Run implements `measure [--output FILE] [--fixtures-root DIR] [--fake-vfox FILE] <app command...>`.
// It mirrors the old shared/tools/measure.sh.
func Run(args []string) error {
	fs := flag.NewFlagSet("measure", flag.ContinueOnError)
	outputFlag := fs.String("output", "", "file collecting the memory(<point>) lines (also $VFOX_PLUS_MEASURE_OUTPUT)")
	fixturesRootFlag := fs.String("fixtures-root", "", "shared/fixtures directory (default: found via repository root)")
	fakeVfoxFlag := fs.String("fake-vfox", "", "explicit fake vfox executable (default: this vfxtool binary, executed as vfox)")
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: measure [--output FILE] [--fixtures-root DIR] [--fake-vfox FILE] <application command...>\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	command := fs.Args()
	if len(command) == 0 {
		return errors.New("Usage: measure [--output FILE] <application command...>")
	}
	output := *outputFlag
	if output == "" {
		output = os.Getenv("VFOX_PLUS_MEASURE_OUTPUT")
	}
	fakeExplicit, fixturesDir, err := resolveFakeVfox(*fixturesRootFlag, *fakeVfoxFlag)
	if err != nil {
		return err
	}
	if output != "" {
		if err := os.MkdirAll(filepath.Dir(output), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(output, nil, 0o644); err != nil {
			return err
		}
	}
	config := appsession.Config{Name: "measure", Command: command, FakeVfox: fakeExplicit, Fixtures: fixturesDir}
	return appsession.RunScenario(config, "measure", func(s *appsession.Session) { scenario(s, output) })
}

// scenario opens the overview and the versions of Node.js, and measures the
// application at both points (see docs/en/dev/memory.md).
func scenario(s *appsession.Session, output string) {
	measureAt := func(point string) {
		line := fmt.Sprintf("memory (%s): %s", point, MemoryOf(s.PID()))
		fmt.Println(line)
		if output == "" {
			return
		}
		file, err := os.OpenFile(output, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
		if err == nil {
			_, err = fmt.Fprintln(file, line)
			if cerr := file.Close(); err == nil {
				err = cerr
			}
		}
		if err != nil {
			s.Fail("write %s: %v", output, err)
		}
	}
	s.WaitForText("In use")
	s.Pause(settle)
	measureAt("home")
	s.Navigate(appsession.Toolchain)
	s.ClickItem("nodejs")
	s.ClickButton("Add version")
	s.WaitForText("877 versions")
	s.Pause(settle)
	measureAt("nodejs")
}
