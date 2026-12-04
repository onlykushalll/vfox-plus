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

// Package measureapk implements `vfxtool measure-apk`: on a booted Android emulator it installs
// the APK of the phone app, cold-starts it, settles, and reads `dumpsys meminfo`, which is the
// memory(apk-cold) line of the memory report. It takes a screenshot of the first screen too.
//
// The reading of one cold start moves from emulator to emulator (the first screen of the same code
// read between 29 and 49 MB of PSS in nine runs of CI), so with --cold-runs N the app is started
// cold N times and the line is the median of the N readings. Every reading is kept: the whole
// report of `dumpsys meminfo` of each start (meminfo-cold-N.txt, to see which category moved), and
// a table of them (memory-cold-samples.txt), beside the line.
//
// With --pair-link-file it then drives the paired session the way a person does: the pairing
// link comes in through the deep link vfoxplus://pair, the button that trusts the certificate is
// tapped, the four tabs are visited with a screenshot and a dump of each, the log of the app is
// checked for errors, and the paired session is measured apart: memory(apk-paired), in
// memory-paired.txt, because the memory report reads one line of its artifact.
//
// A pairing link works once, and for five minutes, which the cold starts and what comes before the
// pairing can take. With --loopback-link-file and --link-host the tool therefore pairs with the
// end-to-end build of the desktop application at its start, as phone-link does, and asks it for a new
// link each time it opens one; the file of --pair-link-file receives each.
//
// With --pictures it takes the pictures of the user guide on the way, in the same session (see
// pictures.go): the pairing page in both themes, the dialog of the trust, the four tabs, the page of an
// SDK, the dialog that adds a plugin, the overview in the dark theme and the list of tasks, in a
// directory of their own. CI takes them in a run of their own, against a computer of their own, so that the
// computer that the memory is measured against stays the same whatever the pictures show.
//
// With --mobile-network the device keeps to its mobile network from the paired session on (see keepToMobileNetwork).
//
// With --check-back-key it presses the key back with the dialog of the pairing open, before the pairing, and fails when
// the dialog stays open or the app is taken out of the front (see backKeepsTheApp). With --check-input-type it reads what the
// field of the pairing link asks of the keyboard, and fails unless it is the keyboard of addresses, with no capitalization and
// no corrections (see linkFieldAsksTheKeyboard). With --check-dialog-insets it opens a dialog as high as the window allows after
// the tabs, and fails when it goes under the status bar or the navigation bar (see insets.go). With --check-map-tap it
// taps a project on the map of what is in use, after the tabs and the pictures, and fails unless its page opens (see
// mapcheck.go). With --check-back-after-recreation it has Android make the activity again on a page above the tabs, last,
// and fails unless the page still shows and the key back leads from it to the tabs with the app in front (see
// recreation.go).
//
// The screens are read from the accessibility tree (uiautomator dump): the native UI of the app
// exposes its elements with their labels and bounds (mygo's SurfaceWindow, the accessibility
// provider). CI runs it from the emulator job of .github/workflows/phone.yml. adb is on the
// PATH; aapt2 is in ANDROID_HOME, or on the PATH.
package measureapk

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/version-fox/vfox-plus/shared/tooling/internal/phonelink"
)

// The waits of the paired session. Each one ends as soon as its condition holds. The emulator
// draws its first frames slowly (docs/en/dev/memory.md), hence the long ones.
const (
	// confirmTimeout is the wait of one attempt for the dialog of the pairing to show its button or
	// its failure: the app looks for the computer for ten seconds at most.
	confirmTimeout = 45 * time.Second
	pairedTimeout  = 60 * time.Second
	// tabTimeout is the wait for what a screen of the paired app should show. A loaded emulator of CI has left the
	// screens unreadable, or as before a tap, for more than half a minute.
	tabTimeout   = 90 * time.Second
	pollInterval = 2 * time.Second
	tabSettle    = 3 * time.Second
	// pairAttempts is how many times the link is opened when the computer does not answer, and
	// retryPause the wait before the next one.
	pairAttempts = 3
	retryPause   = 5 * time.Second
	// mobileTries is how many times the device is asked whether it reaches the computer without its WiFi (--mobile-network)
	// before the WiFi stays.
	mobileTries = 30
	// connectTimeout is the wait for the end-to-end build of the desktop application to have written its loopback
	// link, and for its server for other devices to listen (--loopback-link-file).
	connectTimeout = 3 * time.Minute
	// notRespondingTries is how many times in a row the tool taps Wait on that dialog before it takes the screen as it is.
	notRespondingTries = 3
	// screenFile is where uiautomator dumps the accessibility tree of the screen, on the device.
	screenFile = "/sdcard/vfoxplus-measure.xml"
)

// usage is the command line of measure-apk, as its errors print it.
const usage = "Usage: measure-apk --apk FILE --output DIR [--screenshot FILE] [--settle SECONDS] [--cold-runs N] [--aapt2 FILE] [--pair-link-file FILE --shots DIR [--loopback-link-file FILE --link-host ADDRESS] [--mobile-network] [--pictures DIR] [--check-back-key] [--check-input-type] [--check-dialog-insets] [--check-map-tap] [--check-back-after-recreation]]"

var (
	totalLine = regexp.MustCompile(`(?m)^\s*TOTAL\s+(\d+)`)
	rssField  = regexp.MustCompile(`\bRSS:\s*(\d+)K?`)
	// resumedActivity is the line of `dumpsys activity activities` that names the activity in front, which is
	// `topResumedActivity=ActivityRecord{… u0 package/Activity t12}` on the emulator of CI (API 36) and
	// `mResumedActivity: ActivityRecord{…}` on the releases before.
	resumedActivity = regexp.MustCompile(`ResumedActivity[=:]\s*ActivityRecord\{\S+ u\d+ (\S+)`)
	// editorInputType is the input type that the input method service reports for the field in focus, in `dumpsys input_method`:
	// the line after `curEditorInfo:`. A report of no field in focus has 0.
	editorInputType = regexp.MustCompile(`curEditorInfo:\s*\n\s*inputType=0x([0-9a-f]+)`)
	// systemEnded is what the log holds when system_server, the process of Android's services, ends, which restarts
	// Android and ends every application with it: the fatal signal that ends it, and what Zygote writes once it is
	// gone, which a log read at once may not have yet. On an emulator that is starved of the processor after its boot,
	// the runtime gives up on a thread that it cannot suspend in time, in system_server or in the network stack, without
	// which system_server ends too. shared/scripts/phone-broken.sh looks for the same words.
	systemEnded = regexp.MustCompile(`Exit zygote because system server \(pid \d+\) has terminated|Fatal signal \d+ [^\n]*, pid \d+ \(system_server\)`)
)

// The parts of the input type of Android (android.text.InputType) that the check of the field of the pairing link reads: the class, the
// variation that says a field holds an address, the three capitalizations, the correction, and the flag that turns suggestions off.
const (
	inputClassMask     = 0xf
	inputClassText     = 0x1
	inputVariationMask = 0xff0
	inputVariationURI  = 0x10
	inputCapitalizes   = 0x1000 | 0x2000 | 0x4000 // characters, words, sentences
	inputAutoCorrect   = 0x8000
	inputNoSuggestions = 0x80000
)

// The labels of the paired session, as the phone app shows them in English and in Simplified
// Chinese. The tabs are the four destinations of the app (mygo/phone/app/tab.go), in their
// order. The confirmation is the one button that trusts the certificate and pairs the phone.
var (
	confirmLabel = regexp.MustCompile(`^(Trust and pair|信任并配对)$`)
	// unreachableLabel is how the dialog of the pairing begins its message when the computer did not
	// answer (the message goes on with what to check), and closeLabel is the button that closes it.
	unreachableLabel = regexp.MustCompile(`^(The computer did not answer\.|电脑没有响应。)`)
	closeLabel       = regexp.MustCompile(`^(Close|关闭)$`)
	// retryLabel is the button of the strip that says that the computer did not answer, which stands above the pages of
	// a paired app, and checkHealthLabel the button of the overview that checks the health again, as where a check
	// failed so, which shows the same words in its place among the findings.
	retryLabel       = regexp.MustCompile(`^(Retry|重试)$`)
	checkHealthLabel = regexp.MustCompile(`^(Check health|检查健康)$`)
	// linkFieldLabel is the label of the field of the pairing link: a tap on it is a tap on the field.
	linkFieldLabel = regexp.MustCompile(`^(Pairing link|配对链接)$`)
	// notRespondingLabel is the title of the dialog that Android shows over everything when a process does not answer
	// ("System UI isn't responding"), and waitLabel is its button that goes on waiting: a person taps that one, and the other
	// ends the process. The dialog is the system's and not the app's, so it is looked for in English only, which is the language
	// of the emulator that CI starts.
	notRespondingLabel = regexp.MustCompile(`isn.t responding$`)
	waitLabel          = regexp.MustCompile(`^Wait$`)
	// crashedLabel is the title of the dialog that Android shows over everything when an app crashed ("Google keeps
	// stopping"), and closeAppLabel its button that ends the app. ownCrashedLabel is that title for the app that is
	// measured, whose crash fails the run.
	crashedLabel    = regexp.MustCompile(`(keeps stopping|has stopped)$`)
	ownCrashedLabel = regexp.MustCompile(`^vfox\+ `)
	closeAppLabel   = regexp.MustCompile(`^Close app$`)
	tabs            = []tab{
		{"overview", regexp.MustCompile(`^(Overview|总览)$`)},
		{"projects", regexp.MustCompile(`^(Projects|项目)$`)},
		{"toolchain", regexp.MustCompile(`^(Toolchain|工具链)$`)},
		{"settings", regexp.MustCompile(`^(Settings|设置)$`)},
	}
	// pairedLog is the line that the app writes to its standard output when a pairing succeeds:
	// the host without its port, and the fingerprint of its certificate (as the desktop shows it).
	pairedLog = regexp.MustCompile(`(?m)vfoxplus: paired host=(\S+) fingerprint=((?:[0-9A-F]{2}:)*[0-9A-F]{2})\s*$`)
)

// tab is one tab of the app: its name for the files, and its label.
type tab struct {
	name  string
	label *regexp.Regexp
}

// ParseMeminfo returns the total PSS and RSS, in KB, of a `dumpsys meminfo
// <package>` report: the first TOTAL row holds the PSS, and the summary
// header carries "RSS: <n>K".
func ParseMeminfo(report string) (pss, rss int, ok bool) {
	pssMatch := totalLine.FindStringSubmatch(report)
	rssMatch := rssField.FindStringSubmatch(report)
	if pssMatch == nil || rssMatch == nil {
		return 0, 0, false
	}
	pss, _ = strconv.Atoi(pssMatch[1])
	rss, _ = strconv.Atoi(rssMatch[1])
	return pss, rss, true
}

// mb is a size in KB as the lines have it, in MB rounded to the nearest.
func mb(kb int) int {
	return (kb + 512) / 1024
}

// Line formats the measuring point like the desktop one, in MB rounded to
// the nearest.
func Line(pssKB, rssKB int) string {
	return fmt.Sprintf("memory (apk-cold): RSS %d MB, PSS %d MB in 1 processes", mb(rssKB), mb(pssKB))
}

// PairedLine formats the paired-session point: the same process after the pairing, with the tabs
// visited.
func PairedLine(pssKB, rssKB int) string {
	return fmt.Sprintf("memory (apk-paired): RSS %d MB, PSS %d MB in 1 processes", mb(rssKB), mb(pssKB))
}

// sample is what one reading of `dumpsys meminfo` held, in KB.
type sample struct{ pss, rss int }

// Median returns the middle of values, and for an even number of them the mean of the two in the middle,
// rounded up. It leaves values as they are. It is 0 for none.
func Median(values []int) int {
	sorted := slices.Clone(values)
	slices.Sort(sorted)
	switch n := len(sorted); {
	case n == 0:
		return 0
	case n%2 == 1:
		return sorted[n/2]
	default:
		return (sorted[n/2-1] + sorted[n/2] + 1) / 2
	}
}

// medians is the median PSS and the median RSS of the samples, each of its own: the start that read the
// median of one need not be the start that read the median of the other.
func medians(samples []sample) (pss, rss int) {
	pssAll := make([]int, len(samples))
	rssAll := make([]int, len(samples))
	for i, s := range samples {
		pssAll[i], rssAll[i] = s.pss, s.rss
	}
	return Median(pssAll), Median(rssAll)
}

// samplesText is the table of the readings, in the order of the starts, and the line that they came to.
func samplesText(samples []sample, pss, rss int) string {
	var text strings.Builder
	lowest, highest := 0, 0
	for i, s := range samples {
		fmt.Fprintf(&text, "cold start %d: RSS %d MB, PSS %d MB\n", i+1, mb(s.rss), mb(s.pss))
		if i == 0 || s.pss < lowest {
			lowest = s.pss
		}
		if i == 0 || s.pss > highest {
			highest = s.pss
		}
	}
	fmt.Fprintf(&text, "median of %d: RSS %d MB, PSS %d MB (the PSS of the starts is from %d to %d MB)\n",
		len(samples), mb(rss), mb(pss), mb(lowest), mb(highest))
	return text.String()
}

// config is what Run reads from the command line.
type config struct {
	apk, outputDir, screenshot, pairLinkFile, shots, pictures, aapt2 string
	// loopbackLinkFile and linkHost, where they are set, name the end-to-end build of the desktop application that makes
	// the pairing links: the file that it writes its loopback link to, and the address at which the phone reaches it.
	loopbackLinkFile, linkHost string
	settle                     time.Duration
	// coldRuns is how many times the app is started cold and read; the line of memory.txt is the
	// median of the readings. Zero is one.
	coldRuns int
	// checkBack has the paired session press the key back with the dialog of the pairing open (see backKeepsTheApp).
	checkBack bool
	// checkMap has the paired session check that a tap on a project of the map opens its page (see mapOpensWhatIsTapped).
	checkMap bool
	// checkRecreation has the paired session check the app after Android made its activity again (see backAfterRecreation).
	checkRecreation bool
	// checkInsets has the paired session check that a tall dialog stands between the bars of the system (see
	// dialogKeepsClearOfTheBars).
	checkInsets bool
	// mobileNetwork has the device keep to its mobile network for the paired session (see keepToMobileNetwork).
	mobileNetwork bool
	// checkInputType has it read what the field of the pairing link asks of the keyboard (see linkFieldAsksTheKeyboard).
	checkInputType bool
}

// session runs the steps against a device. Its clock and its sleep are replaceable, so that the
// tests run the waits at once.
type session struct {
	adb     func(args ...string) ([]byte, error)
	badging func(aapt2, apk string) (pkg, activity string, err error)
	// connect pairs with the end-to-end build whose loopback link is in loopbackFile, and returns what makes its
	// pairing links for a phone that reaches it at host (connectComputer).
	connect func(loopbackFile, host string) (func() (string, error), error)
	sleep   func(time.Duration)
	now     func() time.Time
	log     io.Writer
}

// Run implements `measure-apk`: see the package documentation for what it measures.
func Run(args []string) error {
	flags := flag.NewFlagSet("measure-apk", flag.ContinueOnError)
	apk := flags.String("apk", "", "the APK to install")
	outputDir := flags.String("output", "", "directory receiving memory.txt (and memory-paired.txt with --pair-link-file)")
	screenshot := flags.String("screenshot", "", "PNG file for a screenshot of the first screen")
	settle := flags.Int("settle", 20, "seconds to settle after each start")
	coldRuns := flags.Int("cold-runs", 1, "how many times the app is started cold and read: the line of memory.txt is the median of the readings")
	pairLinkFile := flags.String("pair-link-file", "", "file holding a one-time pairing link of a reachable server: the paired session is driven and measured too")
	loopbackLinkFile := flags.String("loopback-link-file", "", "the file that the end-to-end build of the desktop application writes its loopback link to: the tool then makes a pairing link of that computer each time it opens one, and writes it to --pair-link-file (needs --pair-link-file and --link-host)")
	linkHost := flags.String("link-host", "", "the address at which the phone reaches that computer, such as 10.0.2.2 for the emulator (needs --loopback-link-file)")
	shots := flags.String("shots", "", "directory receiving the screenshots, the screen dumps and the log of the paired session (required with --pair-link-file)")
	pictures := flags.String("pictures", "", "directory receiving the pictures of the user guide, taken in the paired session (needs --pair-link-file)")
	checkBack := flags.Bool("check-back-key", false, "press the key back with the dialog of the pairing open, and fail when the dialog stays or the app leaves (needs --pair-link-file)")
	checkInsets := flags.Bool("check-dialog-insets", false, "open the chooser of the distributions of Java, and fail when it goes under the status bar or the navigation bar (needs --pair-link-file)")
	checkMap := flags.Bool("check-map-tap", false, "tap the project payments-api of the machine profiles on the map of what is in use, and fail unless its page opens (needs --pair-link-file)")
	checkRecreation := flags.Bool("check-back-after-recreation", false, "have Android make the activity again on the registry of the plugins, with the bold text of the accessibility, and fail unless the registry still shows and the key back leads to the toolchain with the app in front (needs --pair-link-file)")
	mobileNetwork := flags.Bool("mobile-network", false, "keep the device to its mobile network for the paired session, where it reaches the computer of the link without its WiFi (needs --pair-link-file)")
	checkInput := flags.Bool("check-input-type", false, "read what the field of the pairing link asks of the keyboard, and fail unless it is the keyboard of addresses, with no capitalization and no corrections (needs --pair-link-file)")
	aapt2 := flags.String("aapt2", "", "the aapt2 of the build tools (default: the newest in ANDROID_HOME, or the one on the PATH)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *apk == "" || *outputDir == "" || *settle < 0 || *coldRuns < 1 {
		return errors.New(usage)
	}
	if *pairLinkFile != "" && *shots == "" {
		return errors.New("--pair-link-file needs --shots: the paired session leaves its screenshots and its log there")
	}
	if *pictures != "" && *pairLinkFile == "" {
		return errors.New("--pictures needs --pair-link-file: the pictures are taken in the paired session")
	}
	if *checkBack && *pairLinkFile == "" {
		return errors.New("--check-back-key needs --pair-link-file: the dialog of the pairing is opened by its link")
	}
	if *checkInput && *pairLinkFile == "" {
		return errors.New("--check-input-type needs --pair-link-file: it is part of the paired session")
	}
	if *checkInsets && *pairLinkFile == "" {
		return errors.New("--check-dialog-insets needs --pair-link-file: the chooser is of a paired computer")
	}
	if *checkMap && *pairLinkFile == "" {
		return errors.New("--check-map-tap needs --pair-link-file: the map is of a paired computer")
	}
	if *checkRecreation && *pairLinkFile == "" {
		return errors.New("--check-back-after-recreation needs --pair-link-file: the registry is of a paired computer")
	}
	if *mobileNetwork && *pairLinkFile == "" {
		return errors.New("--mobile-network needs --pair-link-file: the paired session is what reaches a computer")
	}
	if (*loopbackLinkFile == "") != (*linkHost == "") {
		return errors.New("--loopback-link-file and --link-host go together: the computer that makes the links, and where the phone reaches it")
	}
	if *loopbackLinkFile != "" && *pairLinkFile == "" {
		return errors.New("--loopback-link-file needs --pair-link-file: the file receives the links that the tool makes")
	}
	c := config{apk: *apk, outputDir: *outputDir, screenshot: *screenshot, pairLinkFile: *pairLinkFile,
		loopbackLinkFile: *loopbackLinkFile, linkHost: *linkHost,
		shots: *shots, pictures: *pictures, aapt2: *aapt2, settle: time.Duration(*settle) * time.Second, coldRuns: *coldRuns,
		checkBack: *checkBack, checkInputType: *checkInput, checkInsets: *checkInsets, checkMap: *checkMap, checkRecreation: *checkRecreation,
		mobileNetwork: *mobileNetwork}
	s := &session{adb: runAdb, badging: readBadging, connect: connectComputer, sleep: time.Sleep, now: time.Now, log: os.Stderr}
	return s.measure(c)
}

// connectComputer pairs with the end-to-end build of the desktop application whose loopback link is in the file
// (phonelink.Connect), and returns what makes its pairing links for the phone.
func connectComputer(loopbackFile, host string) (func() (string, error), error) {
	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()
	computer, err := phonelink.Connect(ctx, loopbackFile, host)
	if err != nil {
		return nil, fmt.Errorf("connecting to the computer: %w", err)
	}
	// Each request of the computer has its own time limit (phonelink).
	return func() (string, error) { return computer.PairingLink(context.Background()) }, nil
}

// measure runs the steps of the command against the device.
func (s *session) measure(c config) error {
	// The computer that makes the pairing links is paired with first: its loopback link works for five minutes from
	// the start of its application, which the cold starts can outlast.
	var makeLink func() (string, error)
	if c.loopbackLinkFile != "" {
		var err error
		if makeLink, err = s.connect(c.loopbackLinkFile, c.linkHost); err != nil {
			return err
		}
	}
	aapt2, err := findAapt2(c.aapt2)
	if err != nil {
		return err
	}
	pkg, activity, err := s.badging(aapt2, c.apk)
	if err != nil {
		return err
	}
	install, err := s.adb("install", "-r", c.apk)
	if err != nil {
		return err
	}
	if !strings.Contains(string(install), "Success") {
		return fmt.Errorf("adb install: %s", strings.TrimSpace(string(install)))
	}
	// The notification permission is granted beforehand: the system's dialog for it would cover the
	// button that the paired session taps. An app that does not ask for it refuses the grant, which
	// is no failure.
	_, _ = s.adb("shell", "pm", "grant", pkg, "android.permission.POST_NOTIFICATIONS")
	if _, err := s.adb("logcat", "-c"); err != nil {
		return err
	}
	// A cold start: the process of the app is stopped first, and the launcher's activity is started.
	// What one start reads moves a good deal (see the package documentation), so the app is started as
	// many times as was asked for, and the line is the median of what the starts read.
	samples, err := s.coldSamples(c, pkg, activity)
	if err != nil {
		return err
	}
	pss, rss := medians(samples)
	line := Line(pss, rss)
	fmt.Fprintln(s.log, line)
	if err := writeFile(filepath.Join(c.outputDir, "memory.txt"), line+"\n"); err != nil {
		return err
	}
	if err := writeFile(filepath.Join(c.outputDir, "memory-cold-samples.txt"), samplesText(samples, pss, rss)); err != nil {
		return err
	}
	if c.screenshot != "" {
		if err := s.screenshotTo(c.screenshot); err != nil {
			return err
		}
	}
	if c.pairLinkFile == "" {
		return nil
	}
	return s.paired(c, pkg, &pairingLinks{file: c.pairLinkFile, make: makeLink})
}

// meminfoTries is how many times the report of `dumpsys meminfo` is asked for when it holds no memory, and meminfoPause the wait
// before the next. Right after the boot of an emulator, or on a runner that is busy, the service answers "DUMP TIMEOUT (10000ms)
// EXPIRED", which is no reading and says nothing of the app: the reading is asked for again, and not the start, which has settled.
const (
	meminfoTries = 4
	meminfoPause = 5 * time.Second
)

// readMeminfo reads the memory of the app, the PSS and the RSS of its report, asking again when the report holds none. what names the
// reading in the log and in the error. It returns the whole report as well.
func (s *session) readMeminfo(pkg, what string) (pss, rss int, report []byte, err error) {
	for attempt := 1; ; attempt++ {
		report, err = s.adb("shell", "dumpsys", "meminfo", pkg)
		if err != nil {
			return 0, 0, nil, err
		}
		var ok bool
		if pss, rss, ok = ParseMeminfo(string(report)); ok {
			return pss, rss, report, nil
		}
		if attempt == meminfoTries {
			return 0, 0, report, fmt.Errorf("no PSS or RSS in the meminfo report of %s, in %d tries:\n%s", what, meminfoTries, report)
		}
		fmt.Fprintf(s.log, "the meminfo report of %s holds no memory (try %d of %d): asking again\n", what, attempt, meminfoTries)
		s.sleep(meminfoPause)
	}
}

// coldSamples starts the app cold as many times as c asks for (once when it asks for none), lets each start
// settle, and reads its memory. The whole report of each reading is kept in the output directory, to see
// which category of memory it was that moved when two readings differ.
func (s *session) coldSamples(c config, pkg, activity string) ([]sample, error) {
	runs := max(c.coldRuns, 1)
	samples := make([]sample, 0, runs)
	for run := 1; run <= runs; run++ {
		if err := s.start(fmt.Sprintf("am start -S -W -n %s/%s", pkg, activity)); err != nil {
			return nil, s.coldFailure(c, pkg, err)
		}
		s.sleep(c.settle)
		pss, rss, report, err := s.readMeminfo(pkg, fmt.Sprintf("cold start %d", run))
		if err != nil {
			return nil, s.coldFailure(c, pkg, err)
		}
		if err := writeFile(filepath.Join(c.outputDir, fmt.Sprintf("meminfo-cold-%d.txt", run)), string(report)); err != nil {
			return nil, err
		}
		fmt.Fprintf(s.log, "cold start %d of %d: RSS %d MB, PSS %d MB\n", run, runs, mb(rss), mb(pss))
		samples = append(samples, sample{pss: pss, rss: rss})
	}
	return samples, nil
}

// coldFailure is cause, the error of a cold start that did not start or whose memory was not read, as one whose
// process ended before the reading, with what explains it: the latest exit of a process of the app that the system
// reports, and a restart of Android, or the first error that the app logged. The log of the device, the screen and the
// report of the exits go where a paired session leaves its evidence, and into the output without one.
func (s *session) coldFailure(c config, pkg string, cause error) error {
	dir := cmp.Or(c.shots, c.outputDir)
	var notes strings.Builder
	if report, err := s.adb("shell", "dumpsys", "activity", "exit-info", pkg); err == nil {
		_ = writeFile(filepath.Join(dir, "exit-info.txt"), string(report))
		if exit := latestExit(string(report)); exit != "" {
			fmt.Fprintf(&notes, "\nthe latest exit of a process of the app: %s", exit)
		}
	}
	if text, err := s.logText(); err == nil {
		_ = writeFile(filepath.Join(dir, "logcat.txt"), text)
		// What the app logged as Android went down under it is what a restart brings, and not why it ended.
		if ended := systemEnded.FindString(text); ended != "" {
			fmt.Fprintf(&notes, "\nAndroid restarted under the app, which ends every application: %s", ended)
		} else if problems := appErrors(text, pkg); len(problems) > 0 {
			fmt.Fprintf(&notes, "\nthe log of the app has %d error(s), the first: %s", len(problems), problems[0])
		}
	}
	_ = s.screenshotTo(filepath.Join(dir, "failure.png"))
	return fmt.Errorf("%w%s", cause, notes.String())
}

// latestExit is the newest entry of the report of `dumpsys activity exit-info`, on one line: why the latest process of
// the app that ended did, as a crash, a system that ran out of memory or a force stop. It is "" without one.
func latestExit(report string) string {
	_, entry, found := strings.Cut(report, "ApplicationExitInfo #0:")
	if !found {
		return ""
	}
	entry, _, _ = strings.Cut(entry, "ApplicationExitInfo #")
	return strings.Join(strings.Fields(entry), " ")
}

// pairingLinks gives the pairing link of each opening of the app with one.
type pairingLinks struct {
	// file holds the link.
	file string
	// make, where the tool is connected to the computer, makes a new link, which goes into the file before it is read.
	// A link works once, and for five minutes: the cold starts, the checks and the attempts before an opening can take
	// longer than that. Without make, every opening has the link that is in the file.
	make func() (string, error)
	// last is the link of the latest opening, for the evidence of a failure.
	last string
}

// next returns the URL that opens the app with a pairing link, and the host that the link names.
func (p *pairingLinks) next() (uri, host string, err error) {
	if p.make != nil {
		link, err := p.make()
		if err != nil {
			return "", "", fmt.Errorf("a new pairing link: %w", err)
		}
		if err := phonelink.WriteLink(p.file, link); err != nil {
			return "", "", err
		}
	}
	link, err := readLink(p.file)
	if err != nil {
		return "", "", err
	}
	p.last = link
	return DeepLink(link)
}

// paired drives the paired session: the link, the confirmation, the tabs, the log and the memory.
// When it fails it leaves the evidence of the failure beside the screenshots (keepEvidence).
func (s *session) paired(c config, pkg string, links *pairingLinks) (err error) {
	// The first link says early whether there is one, and which computer it names, which every link after it names too.
	_, host, err := links.next()
	defer func() {
		if err != nil && links.last != "" {
			s.keepEvidence(c.shots, links.last)
		}
	}()
	if err != nil {
		return err
	}
	if c.mobileNetwork {
		if err := s.keepToMobileNetwork(links.last); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(c.shots, 0o755); err != nil {
		return err
	}
	if c.pictures != "" {
		// The app has not paired yet: this is its first page.
		if err := s.unpairedPictures(c); err != nil {
			return err
		}
	}
	if c.checkBack {
		uri, _, err := links.next()
		if err != nil {
			return err
		}
		if err := s.backKeepsTheApp(pkg, uri); err != nil {
			return err
		}
	}
	if c.checkInputType {
		if err := s.linkFieldAsksTheKeyboard(); err != nil {
			return err
		}
	}
	match, err := s.pairPhone(c, pkg, links)
	if err != nil {
		return err
	}
	if got := match[1]; got != host {
		return fmt.Errorf("the app paired with %s, want %s", got, host)
	}
	fmt.Fprintf(s.log, "paired with %s\n", match[1])
	s.sleep(c.settle)
	for _, t := range tabs {
		shot, err := s.tapWhen(t.label, tabTimeout, t.name+" tab")
		if err != nil {
			s.keepDump(c.shots, "tab-"+t.name+"-not-found", shot)
			return err
		}
		s.sleep(tabSettle)
		if err := s.screenshotTo(filepath.Join(c.shots, "tab-"+t.name+".png")); err != nil {
			return err
		}
		s.keepDump(c.shots, "tab-"+t.name, shot)
		// The picture of the overview, which is scrolled to what is in use, comes with the others after the measurement.
		if name := "android-" + t.name; name != overviewPicture {
			if err := s.picture(c, name); err != nil {
				return err
			}
		}
	}
	pss, rss, report, err := s.readMeminfo(pkg, "the paired session")
	if err != nil {
		return err
	}
	// The whole report is kept, as that of each cold start is: the paired reading has moved by 10 MB between runs, and the category of
	// memory that moved is what says why.
	if err := writeFile(filepath.Join(c.outputDir, "meminfo-paired.txt"), string(report)); err != nil {
		return err
	}
	line := PairedLine(pss, rss)
	fmt.Fprintln(s.log, line)
	if err := writeFile(filepath.Join(c.outputDir, "memory-paired.txt"), line+"\n"); err != nil {
		return err
	}
	if c.checkInsets {
		if err := s.dialogKeepsClearOfTheBars(c); err != nil {
			return err
		}
	}
	// The pictures that the tabs do not give come after the measurement, which they would change (pages
	// that are opened, a theme that is changed), and before the log is read, which they write to.
	if c.pictures != "" {
		if err := s.morePictures(c); err != nil {
			return err
		}
	}
	if c.checkMap {
		if err := s.mapOpensWhatIsTapped(c); err != nil {
			return err
		}
	}
	// Last: the activity that Android makes again is not the one that the measurements and the pictures are of.
	if c.checkRecreation {
		if err := s.backAfterRecreation(c, pkg); err != nil {
			return err
		}
	}
	logText, err := s.logText()
	if err != nil {
		return err
	}
	if err := writeFile(filepath.Join(c.shots, "logcat.txt"), logText); err != nil {
		return err
	}
	if problems := appErrors(logText, pkg); len(problems) > 0 {
		return fmt.Errorf("the log of the app has %d error(s), the first: %s", len(problems), problems[0])
	}
	if warnings := anrs(logText, pkg); len(warnings) > 0 {
		fmt.Fprintf(s.log, "warning: the system reported an ANR for %s (not a failure): %s\n", pkg, warnings[0])
	}
	return nil
}

// keepToMobileNetwork has the device use its mobile network alone, where it reaches the computer of the link without
// its WiFi, and leaves the WiFi where it does not. The WiFi that the emulator plays drops every few seconds on some
// emulators of CI, and each switch between it and the mobile network breaks the connections of the app, as in a run
// whose pairing lost its connection after the button of the trust. The cold starts come before, on the network that the
// device starts with, as in the runs of main that the memory report compares them with.
//
// The commands that switch the networks are given again where they fail: the telephony service of a slow emulator is
// away while the system starts its process again, which did not answer, and `svc data` then finds no service "phone".
func (s *session) keepToMobileNetwork(link string) error {
	host, _, ok := addressOf(link)
	if !ok {
		return errors.New("--mobile-network: the pairing link names no host that the device can be asked to reach")
	}
	switched := false
	var failed error
	for try := 1; try <= mobileTries; try++ {
		if !switched {
			failed = s.shellEach("svc data enable", "svc wifi disable")
			switched = failed == nil
		}
		if switched {
			if _, err := s.adb("shell", "ping -c 1 -W 2 "+host); err == nil {
				fmt.Fprintln(s.log, "the device keeps to its mobile network")
				return nil
			}
		}
		s.sleep(pollInterval)
	}
	if switched {
		fmt.Fprintf(s.log, "the device does not reach %s without its WiFi: the WiFi stays\n", host)
	} else {
		fmt.Fprintf(s.log, "the device cannot be switched to its mobile network, so the WiFi stays: %v\n", failed)
	}
	_, err := s.adb("shell", "svc wifi enable")
	return err
}

// shellEach runs the commands on the device one after another, up to the first that fails.
func (s *session) shellEach(commands ...string) error {
	for _, command := range commands {
		if _, err := s.adb("shell", command); err != nil {
			return err
		}
	}
	return nil
}

// backKeepsTheApp opens the pairing link, and when the dialog of the trust is up (the dialog of an app that has not paired,
// where nothing of the app takes the key back) goes back with the key of Android, as a person does, and asks two things of
// the result: the dialog is closed, and the app is still in front. mygo took a Back that no shortcut of the window claims
// as the end of the app, and a dialog, an overlay, was not a shortcut of the window (egoist/mygo#2088), so in 0.10.0 the
// dialog closed and the app went to the background with it. Since 0.11.0 a Back that a dialog takes is reported taken
// (egoist/mygo#2242), and this keeps it so: nothing else can see an app leave, which no test of its screens does (before
// 0.11.0 the app answered with a shortcut of the window made from inside each dialog, and this check is what said that one
// made from the page behind the dialog registered nothing). The dialog is left closed; the pairing opens the link again.
func (s *session) backKeepsTheApp(pkg, uri string) error {
	if err := s.start(fmt.Sprintf("am start -W -a android.intent.action.VIEW -d '%s' -p %s", uri, pkg), uri); err != nil {
		return err
	}
	s.sleep(tabSettle)
	if _, err := s.awaitDialog(confirmTimeout); err != nil {
		return err
	}
	if _, err := s.adb("shell", "input", "keyevent", keyBack); err != nil {
		return err
	}
	s.sleep(tabSettle)
	front, err := s.front()
	if err != nil {
		return err
	}
	if !strings.HasPrefix(front, pkg+"/") {
		return fmt.Errorf("the key back, with the dialog of the pairing open, took the app out of the front: %s is in front", front)
	}
	shot, err := s.dump()
	if err != nil {
		return err
	}
	if hasLabel(shot.elements, confirmLabel) || hasLabel(shot.elements, unreachableLabel) {
		return fmt.Errorf("the dialog of the pairing is still open after the key back: the screen has %s", labelsOf(shot.elements))
	}
	fmt.Fprintln(s.log, "the key back closed the dialog of the pairing, and the app stayed in front")
	return nil
}

// awaitDialog waits until the screen shows the dialog of the pairing: the button that trusts the computer, or the message that
// it did not answer. The screen it returns when it fails is the last one it dumped.
func (s *session) awaitDialog(timeout time.Duration) (screen, error) {
	deadline := s.now().Add(timeout)
	var last screen
	for {
		if shot, err := s.dump(); err == nil {
			last = shot
			if hasLabel(shot.elements, confirmLabel) || hasLabel(shot.elements, unreachableLabel) {
				return shot, nil
			}
		}
		if !s.now().Before(deadline) {
			return last, fmt.Errorf("no dialog of the pairing within %s: the screen has %s", timeout, labelsOf(last.elements))
		}
		s.sleep(pollInterval)
	}
}

// linkFieldAsksTheKeyboard focuses the field of the pairing link, and reads what the app asked the keyboard for it, which the input
// method service reports for the field in focus. The field holds an address: the keyboard must be the one for addresses, and must
// neither capitalize the first letter ("Https://") nor correct what is typed. On Android a plain field is given the capitalization of
// sentences and the corrections of the keyboard, and the web interface turns them off on its fields (autocapitalize="off",
// spellcheck="false"), so the text field of the application does (kit.TextField). Nothing in Go sees what the keyboard is told, which
// is why the emulator is asked. The keyboard that the focus brings is closed again, so that it covers nothing that follows.
func (s *session) linkFieldAsksTheKeyboard() error {
	shot, err := s.dump()
	if err != nil {
		return err
	}
	field, ok := lowestLabelled(shot.elements, linkFieldLabel)
	if !ok {
		return fmt.Errorf("no field of the pairing link on the screen: it has %s", labelsOf(shot.elements))
	}
	x, y := field.center()
	if _, err := s.adb("shell", fmt.Sprintf("input tap %d %d", x, y)); err != nil {
		return err
	}
	s.sleep(tabSettle)
	// The service learns of the field a moment after the focus; it reports no input type before.
	var inputType int
	deadline := s.now().Add(tabTimeout)
	for {
		report, err := s.adb("shell", "dumpsys", "input_method")
		if err != nil {
			return err
		}
		if match := editorInputType.FindSubmatch(report); match != nil {
			// An input type is 32 bits of flags: a number that is longer is not one, and does not go into an int of a 32-bit machine.
			v, err := strconv.ParseInt(string(match[1]), 16, 32)
			if err != nil {
				return fmt.Errorf("the input type %q that the input method service reports is not a number of 32 bits", match[1])
			}
			inputType = int(v)
		}
		if inputType != 0 {
			break
		}
		if !s.now().Before(deadline) {
			return fmt.Errorf("the input method service reports no field in focus within %s of the tap on the field of the pairing link", tabTimeout)
		}
		s.sleep(pollInterval)
	}
	defer s.hideKeyboard()
	switch {
	case inputType&inputClassMask != inputClassText:
		return fmt.Errorf("the field of the pairing link is not a text field: its input type is %#x", inputType)
	case inputType&inputVariationMask != inputVariationURI:
		return fmt.Errorf("the field of the pairing link does not ask for the keyboard of addresses: its input type is %#x", inputType)
	case inputType&inputCapitalizes != 0:
		return fmt.Errorf("the field of the pairing link asks the keyboard to capitalize what is typed: its input type is %#x", inputType)
	case inputType&inputAutoCorrect != 0 || inputType&inputNoSuggestions == 0:
		return fmt.Errorf("the field of the pairing link leaves the corrections of the keyboard on: its input type is %#x", inputType)
	}
	fmt.Fprintf(s.log, "the field of the pairing link asks for the keyboard of addresses, with no capitalization and no corrections (input type %#x)\n", inputType)
	return nil
}

// front is the activity that Android has in front, as "package/Activity".
func (s *session) front() (string, error) {
	out, err := s.adb("shell", "dumpsys", "activity", "activities")
	if err != nil {
		return "", err
	}
	match := resumedActivity.FindSubmatch(out)
	if match == nil {
		return "", errors.New("the report of the activities of the device names no activity in front")
	}
	return string(match[1]), nil
}

// pairPhone opens a pairing link on the device, taps the button that trusts the computer, and waits until the app logs
// that it paired, whose line it returns the match of. The deep link opens the pairing page with the link filled in: the
// app does not pair by itself, the person confirms the fingerprint. The dialog that has the button is kept as confirm
// beside the screenshots.
//
// The network of an emulator may not be up when the app first looks for the computer, or break as the app pairs, and
// then the dialog says that the computer did not answer, as it says to a person whose phone is not on the network. The
// person closes the dialog and opens a link again, which probes the computer anew, and so does this, up to pairAttempts
// times. Each retry is in the output, so that a run that needed one is not taken for a run that did not.
func (s *session) pairPhone(c config, pkg string, links *pairingLinks) ([]string, error) {
	// The dialog that shows the fingerprint, before the button that trusts it is tapped.
	picture := func() {
		s.sleep(tabSettle)
		if err := s.picture(c, trustPicture); err != nil {
			fmt.Fprintf(s.log, "the picture of the dialog of the trust was not taken: %v\n", err)
		}
	}
	for attempt := 1; ; attempt++ {
		uri, _, err := links.next()
		if err != nil {
			return nil, err
		}
		if err := s.start(fmt.Sprintf("am start -W -a android.intent.action.VIEW -d '%s' -p %s", uri, pkg), uri); err != nil {
			return nil, err
		}
		s.sleep(tabSettle)
		shot, unreachable, err := s.awaitConfirmation(confirmTimeout, picture)
		if err == nil && unreachable && attempt < pairAttempts {
			s.keepDump(c.shots, fmt.Sprintf("confirm-unreachable-%d", attempt), shot)
			fmt.Fprintf(s.log, "the computer did not answer (attempt %d of %d): closing the dialog and opening the link again\n", attempt, pairAttempts)
			confirmed, trusted, err := s.closeUnreachable(picture)
			if err != nil {
				return nil, err
			}
			if !trusted {
				s.sleep(retryPause)
				continue
			}
			shot, unreachable = confirmed, false
		}
		// A slow emulator can take the tap that closed the message only after the link was opened
		// again, where it closes the dialog of the new attempt: the page then shows no dialog.
		if errors.Is(err, errNoConfirmation) && attempt < pairAttempts {
			s.keepDump(c.shots, fmt.Sprintf("confirm-missing-%d", attempt), shot)
			fmt.Fprintf(s.log, "no dialog of the pairing came (attempt %d of %d): opening the link again\n", attempt, pairAttempts)
			continue
		}
		if err != nil || unreachable {
			s.keepDump(c.shots, "confirm-not-found", shot)
			if err == nil {
				err = fmt.Errorf("the computer did not answer in %d attempts: the screen has %s", pairAttempts, labelsOf(shot.elements))
			}
			return nil, err
		}
		s.keepDump(c.shots, "confirm", shot)
		fmt.Fprintln(s.log, "tapped the confirmation")
		match, failed, err := s.awaitPairing(pairedTimeout)
		if err != nil || failed == nil {
			return match, err
		}
		s.keepDump(c.shots, fmt.Sprintf("pairing-unreachable-%d", attempt), *failed)
		if attempt == pairAttempts {
			return nil, fmt.Errorf("the computer did not answer the pairing in %d attempts: the screen has %s", pairAttempts, labelsOf(failed.elements))
		}
		fmt.Fprintf(s.log, "the computer did not answer the pairing (attempt %d of %d): closing the dialog and opening a link again\n", attempt, pairAttempts)
		if target, ok := lowestClickable(failed.elements, closeLabel); ok {
			x, y := target.center()
			if _, err := s.adb("shell", fmt.Sprintf("input tap %d %d", x, y)); err != nil {
				return nil, err
			}
		}
		s.sleep(retryPause)
	}
}

// awaitPairing waits until the log says that the app paired, and returns the match of that line, or until the dialog of
// the pairing says that the computer did not answer it, whose screen it returns as failed. The strip of a paired app
// says the same, but the dialog has the button that closes it.
func (s *session) awaitPairing(timeout time.Duration) (match []string, failed *screen, err error) {
	deadline := s.now().Add(timeout)
	for {
		if match := s.logged(pairedLog); match != nil {
			return match, nil, nil
		}
		if shot, derr := s.dump(); derr == nil && saysUnreachable(shot) {
			if _, ok := lowestClickable(shot.elements, closeLabel); ok {
				// The app may have paired while the screen was read.
				if match := s.logged(pairedLog); match != nil {
					return match, nil, nil
				}
				return nil, &shot, nil
			}
		}
		if !s.now().Before(deadline) {
			return nil, nil, fmt.Errorf("the log has no line of the pairing within %s", timeout)
		}
		s.sleep(pollInterval)
	}
}

// closeUnreachable taps the button that closes the dialog that says that the computer did not
// answer. A slow emulator can show that of the attempt before when it is read, which gives way to
// the dialog of the trust meanwhile: it confirms that one instead, and trusted is true.
func (s *session) closeUnreachable(beforeTap func()) (shot screen, trusted bool, err error) {
	deadline := s.now().Add(tabTimeout)
	var last screen
	for {
		if dumped, derr := s.dump(); derr == nil {
			last = dumped
			if _, ok := lowestClickable(dumped.elements, confirmLabel); ok {
				shot, unreachable, err := s.awaitConfirmation(confirmTimeout, beforeTap)
				return shot, err == nil && !unreachable, err
			}
			if target, ok := lowestClickable(dumped.elements, closeLabel); ok {
				x, y := target.center()
				_, err := s.adb("shell", fmt.Sprintf("input tap %d %d", x, y))
				return dumped, false, err
			}
		}
		if !s.now().Before(deadline) {
			return last, false, fmt.Errorf("no Close button within %s: the screen has %s", tabTimeout, labelsOf(last.elements))
		}
		s.sleep(pollInterval)
	}
}

// errNoConfirmation says that neither the button that trusts the computer nor the message that it
// did not answer came.
var errNoConfirmation = errors.New("no confirmation button")

// awaitConfirmation waits until the dialog of the pairing shows what it has to show: the button that
// trusts the computer, which it taps (after beforeTap, which the run uses to take a picture of the
// dialog), or the message that the computer did not answer, which it reports. The screen it returns
// when it fails is the last one it dumped.
func (s *session) awaitConfirmation(timeout time.Duration, beforeTap func()) (shot screen, unreachable bool, err error) {
	deadline := s.now().Add(timeout)
	var last screen
	for {
		if dumped, derr := s.dump(); derr == nil {
			last = dumped
			if target, ok := lowestClickable(dumped.elements, confirmLabel); ok {
				beforeTap()
				x, y := target.center()
				if _, err := s.adb("shell", fmt.Sprintf("input tap %d %d", x, y)); err != nil {
					return dumped, false, err
				}
				return dumped, false, nil
			}
			if hasLabel(dumped.elements, unreachableLabel) {
				return dumped, true, nil
			}
		}
		if !s.now().Before(deadline) {
			return last, false, fmt.Errorf("%w within %s: the screen has %s", errNoConfirmation, timeout, labelsOf(last.elements))
		}
		s.sleep(pollInterval)
	}
}

// keepEvidence leaves in dir what explains a paired session that failed: the screen, the whole log of
// the app, and what the device says of its network and of the computer at the address that the link
// names (ping, and a connection to its port). A failure to reach the computer is not an error that the
// log of the app shows, and a session that stops early does not write its log otherwise. Nothing here
// fails the session, which has its error already, and nothing here holds the token of the link.
func (s *session) keepEvidence(dir, link string) {
	if dir == "" {
		return
	}
	// The log first: it says what a device that no longer draws its screen did.
	if text, err := s.logText(); err == nil {
		_ = writeFile(filepath.Join(dir, "logcat.txt"), text)
	}
	_ = s.screenshotTo(filepath.Join(dir, "failure.png"))
	_ = writeFile(filepath.Join(dir, "device-network.txt"), s.networkReport(link))
}

// networkReport asks the device about its network, and about the address of the computer.
func (s *session) networkReport(link string) string {
	commands := []string{"ip -4 addr", "ip route", "getprop | grep -E 'dhcp|dns|net[.]'"}
	if host, port, ok := addressOf(link); ok {
		commands = append(commands, "ping -c 1 -W 2 "+host, "echo | nc -w 3 "+host+" "+port+"; echo nc_exit=$?")
	}
	var report strings.Builder
	for _, command := range commands {
		out, err := s.adb("shell", command)
		fmt.Fprintf(&report, "$ %s\n%s", command, out)
		if err != nil {
			fmt.Fprintf(&report, "[%v]\n", err)
		}
		report.WriteString("\n")
		// A device that answers none is not asked the rest.
		if errors.Is(err, errNoAnswer) {
			break
		}
	}
	return report.String()
}

// start runs an am start command on the device, and reports the error that am prints when the
// activity does not start, which adb does not report as a failure. The secret, the pairing link
// of a deep link, is left out of that error.
func (s *session) start(command string, secret ...string) error {
	out, err := s.adb("shell", command)
	if err != nil {
		return err
	}
	text := strings.TrimSpace(string(out))
	if strings.Contains(text, "Error") {
		for _, value := range secret {
			text = strings.ReplaceAll(text, value, "<redacted>")
		}
		return fmt.Errorf("the device did not start the activity: %s", text)
	}
	return nil
}

// screenshotTo saves a screenshot of the screen of the device as a PNG file.
func (s *session) screenshotTo(path string) error {
	png, err := s.adb("exec-out", "screencap", "-p")
	if err != nil {
		return err
	}
	return writeFile(path, string(png))
}

// keepDump saves the dump of a screen, for the diagnosis of a screen that was not as expected or of
// the tabs.
func (s *session) keepDump(dir, name string, shot screen) {
	if dir == "" || shot.raw == "" {
		return
	}
	_ = writeFile(filepath.Join(dir, name+".xml"), shot.raw)
}

// logText is the log of the device since it was cleared.
func (s *session) logText() (string, error) {
	out, err := s.adb("logcat", "-d", "-v", "threadtime")
	return string(out), err
}

// logged is the match of the first line of the log that matches pattern, nil for none, as where the log cannot be read.
func (s *session) logged(pattern *regexp.Regexp) []string {
	text, err := s.logText()
	if err != nil {
		return nil
	}
	return pattern.FindStringSubmatch(text)
}

// tapWhen waits until the screen has a clickable element whose label matches pattern, taps the
// lowest of them (a tab bar is at the bottom), and returns the screen. The screen it returns when
// it fails is the last one it dumped.
func (s *session) tapWhen(pattern *regexp.Regexp, timeout time.Duration, what string) (screen, error) {
	return s.tapWhere(pattern, timeout, what, func(screen) bool { return true })
}

// tapOnPage is tapWhen on a page of the app that has paired. When the app loses its connection, which it does for a
// moment on a slow emulator, a strip above the page says so and moves what is under it: a tap that is aimed at a screen
// with the strip lands elsewhere once the strip has gone, so the tool waits for a screen without it.
func (s *session) tapOnPage(pattern *regexp.Regexp, timeout time.Duration, what string) (screen, error) {
	return s.tapWhere(pattern, timeout, what, func(shot screen) bool { return !hasStrip(shot) })
}

// tapWhere is tapWhen on the screens that ready accepts.
func (s *session) tapWhere(pattern *regexp.Regexp, timeout time.Duration, what string, ready func(screen) bool) (screen, error) {
	deadline := s.now().Add(timeout)
	var last screen
	for {
		shot, err := s.dump()
		if err == nil {
			last = shot
			if target, ok := lowestClickable(shot.elements, pattern); ok && ready(shot) {
				x, y := target.center()
				if _, err := s.adb("shell", fmt.Sprintf("input tap %d %d", x, y)); err != nil {
					return shot, err
				}
				return shot, nil
			}
		}
		if !s.now().Before(deadline) {
			return last, fmt.Errorf("no %s within %s: the screen has %s", what, timeout, labelsOf(last.elements))
		}
		s.sleep(pollInterval)
	}
}

// dump reads the accessibility tree of the screen, which uiautomator writes to the device. When the dialog of a process that
// does not answer is over the screen, which the system shows when the emulator is slow (it was System UI, in the middle of a theme
// changing), and covers the app so that no screen that the tool looks for is there, it taps Wait as a person does, and reads again.
// So does the dialog of another app that crashed, as Google's did on a starved emulator, whose button that ends that app it taps.
func (s *session) dump() (screen, error) {
	for tries := 0; ; tries++ {
		shot, err := s.dumpOnce()
		if err != nil || tries >= notRespondingTries || !s.waitForTheProcess(shot) && !s.closeTheCrashed(shot) {
			return shot, err
		}
	}
}

// closeTheCrashed taps the button that ends the app on the dialog of an app that crashed, when the screen shows one of
// another app than the one that is measured, and says so. It reports whether it tapped.
func (s *session) closeTheCrashed(shot screen) bool {
	for _, e := range shot.elements {
		label := strings.TrimSpace(e.label)
		if !crashedLabel.MatchString(label) || ownCrashedLabel.MatchString(label) {
			continue
		}
		button, ok := lowestClickable(shot.elements, closeAppLabel)
		if !ok {
			return false
		}
		fmt.Fprintf(s.log, "the system says %q: closing it\n", label)
		x, y := button.center()
		_, _ = s.adb("shell", fmt.Sprintf("input tap %d %d", x, y))
		s.sleep(pollInterval)
		return true
	}
	return false
}

// dumpOnce reads the screen once.
func (s *session) dumpOnce() (screen, error) {
	if _, err := s.adb("shell", "uiautomator dump "+screenFile); err != nil {
		return screen{}, err
	}
	data, err := s.adb("shell", "cat "+screenFile)
	if err != nil {
		return screen{}, err
	}
	return parseScreen(data)
}

// waitForTheProcess taps Wait on the dialog of a process that does not answer, when the screen shows it, and says so. It
// reports whether it tapped.
func (s *session) waitForTheProcess(shot screen) bool {
	if !hasLabel(shot.elements, notRespondingLabel) {
		return false
	}
	wait, ok := lowestClickable(shot.elements, waitLabel)
	if !ok {
		return false
	}
	for _, e := range shot.elements {
		if label := strings.TrimSpace(e.label); notRespondingLabel.MatchString(label) {
			fmt.Fprintf(s.log, "the system says %q: waiting for it\n", label)
			break
		}
	}
	x, y := wait.center()
	_, _ = s.adb("shell", fmt.Sprintf("input tap %d %d", x, y))
	s.sleep(pollInterval)
	return true
}

// adbTimeout is how long a command of adb may take: more than the slowest of them does, and far less than the job
// that runs them. An emulator of CI that froze answered none, and the job ran out of time without a word of why. It is
// a variable so that a test need not wait.
var adbTimeout = 2 * time.Minute

// errNoAnswer is the error of a command of adb that did not end in time.
var errNoAnswer = errors.New("the device did not answer in time")

// runAdb runs adb with args and returns its standard output. Its error names the first argument
// and the message of adb, and not the rest of the command, which can hold a pairing link.
func runAdb(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), adbTimeout)
	defer cancel()
	var stdout, stderr strings.Builder
	command := exec.CommandContext(ctx, "adb", args...)
	command.Stdout = &stdout
	command.Stderr = &stderr
	// What adb started may hold the pipes of its output after adb is killed.
	command.WaitDelay = time.Second
	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			err = fmt.Errorf("%w (%s)", errNoAnswer, adbTimeout)
		}
		return []byte(stdout.String()), fmt.Errorf("adb %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return []byte(stdout.String()), nil
}

// writeFile writes text to path, making its directory first.
func writeFile(path, text string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(text), 0o644)
}
