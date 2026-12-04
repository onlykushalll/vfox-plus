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
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

const meminfoReport = `Applications Memory Usage (in Kilobytes):
Uptime: 100 Realtime: 100

** MEMINFO in pid 4321 [dev.vfox.vfoxplus] **
                   Pss  Private  Private  SwapPss      Rss     Heap     Heap     Heap
                 Total    Dirty    Clean    Dirty    Total     Size    Alloc     Free
                ------   ------   ------   ------   ------   ------   ------   ------
  Native Heap     5000     4900        0        0     6000    10000     6000     4000
        TOTAL    81920    60000    12000        0   130048    20000     9000     8000

 App Summary
                       Pss(KB)                        Rss(KB)
 TOTAL PSS:    81920            TOTAL RSS:   130048       TOTAL SWAP PSS:        0
`

// meminfoOf is meminfoReport with the PSS and the RSS of a reading that has other totals, in MB.
func meminfoOf(pssMB, rssMB int) string {
	return strings.NewReplacer("81920", fmt.Sprint(pssMB*1024), "130048", fmt.Sprint(rssMB*1024)).Replace(meminfoReport)
}

// confirmScreen is the screen of the pairing page, with the button that trusts the certificate.
const confirmScreen = `<?xml version='1.0' encoding='UTF-8' standalone='yes' ?>
<hierarchy rotation="0">
  <node index="0" text="" class="android.widget.FrameLayout" package="dev.vfox.vfoxplus" clickable="false" enabled="true" bounds="[0,0][1080,2400]">
    <node index="0" text="Pair with 10.0.2.2" class="android.view.View" package="dev.vfox.vfoxplus" clickable="false" enabled="true" bounds="[60,200][1020,300]" />
    <node index="1" text="" content-desc="AA:BB" class="android.view.View" clickable="false" enabled="true" bounds="[60,400][1020,500]" />
    <node index="2" text="Trust and pair" class="android.view.View" package="dev.vfox.vfoxplus" clickable="true" enabled="true" bounds="[60,1800][1020,1960]" />
  </node>
</hierarchy>
`

// unreachableScreen is the dialog of the pairing when the computer did not answer, as the device dumped
// it: the title, the message, the reason that the app gives, and the button that closes it.
const unreachableScreen = `<?xml version='1.0' encoding='UTF-8' standalone='yes' ?>
<hierarchy rotation="0">
  <node index="0" text="" class="android.widget.FrameLayout" package="dev.vfox.vfoxplus" clickable="false" enabled="true" bounds="[0,0][1080,2400]">
    <node index="0" text="Trust this computer?" class="android.view.View" clickable="true" bounds="[63,884][1016,1514]">
      <node index="0" text="Trust this computer?" class="android.view.View" clickable="false" bounds="[126,1052][953,1136]" />
      <node index="1" text="The computer did not answer. Check the network, and that vfox+ runs on the computer." class="android.view.View" clickable="false" bounds="[126,1178][953,1283]" />
      <node index="2" text="remote: the request failed: dial tcp 10.0.2.2:8443: i/o timeout" class="android.view.View" clickable="false" bounds="[126,1290][953,1330]" />
      <node index="3" text="Close" class="android.widget.Button" clickable="true" bounds="[775,1346][953,1451]" />
    </node>
  </node>
</hierarchy>
`

// tabsScreen is the overview, with its tab bar at the bottom. The title "Overview" is not clickable.
const tabsScreen = `<?xml version='1.0' encoding='UTF-8' standalone='yes' ?>
<hierarchy rotation="0">
  <node index="0" text="Overview" class="android.view.View" clickable="false" bounds="[0,0][1080,120]" />
  <node index="1" text="Overview" class="android.view.View" clickable="true" bounds="[0,2200][270,2400]" />
  <node index="2" text="Projects" class="android.view.View" clickable="true" bounds="[270,2200][540,2400]" />
  <node index="3" text="Toolchain" class="android.view.View" clickable="true" bounds="[540,2200][810,2400]" />
  <node index="4" text="Settings" class="android.view.View" clickable="true" bounds="[810,2200][1080,2400]" />
</hierarchy>
`

// cleanLog is a log of the app that the pairing wrote to: the info line of the pairing, and the
// messages of the software GL of the emulator, which are not errors.
const cleanLog = `11-20 10:00:00.000  2551  2551 I mygo    : vfoxplus: paired host=10.0.2.2 fingerprint=AA:BB
11-20 10:00:01.000  2551  2551 E mygo    : mygo: s_glBindAttribLocation: bind attrib 0 name position
11-20 10:00:02.000  2551  2551 W HWUI    : Failed to initialize 101010-2 format, error = EGL_SUCCESS
--------- beginning of crash
`

func pairedLogText(host, fingerprint string) string {
	return "11-20 10:00:00.000  2551  2551 I mygo    : vfoxplus: paired host=" + host + " fingerprint=" + fingerprint + "\n"
}

func TestParseMeminfo(t *testing.T) {
	pss, rss, ok := ParseMeminfo(meminfoReport)
	if !ok || pss != 81920 {
		t.Fatalf("pss = %d, %v", pss, ok)
	}
	if rss != 130048 {
		t.Fatalf("rss = %d", rss)
	}
	if _, _, ok := ParseMeminfo("No process found for: dev.vfox.vfoxplus"); ok {
		t.Fatal("parsed an empty report")
	}
}

func TestLine(t *testing.T) {
	if got := Line(81920, 130048); got != "memory (apk-cold): RSS 127 MB, PSS 80 MB in 1 processes" {
		t.Fatalf("got %q", got)
	}
	if got := PairedLine(81920, 130048); got != "memory (apk-paired): RSS 127 MB, PSS 80 MB in 1 processes" {
		t.Fatalf("got %q", got)
	}
}

func TestMedian(t *testing.T) {
	for _, tc := range []struct {
		name   string
		values []int
		want   int
	}{
		{"none", nil, 0},
		{"one", []int{7}, 7},
		{"an odd number, out of order", []int{95, 30, 32, 31, 33}, 32},
		{"an even number is the mean of the two in the middle", []int{10, 40, 20, 30}, 25},
		{"the mean of the two in the middle is rounded up", []int{10, 20, 21, 90}, 21},
		{"the same value", []int{4, 4, 4, 4}, 4},
	} {
		if got := Median(tc.values); got != tc.want {
			t.Errorf("%s: Median(%v) = %d, want %d", tc.name, tc.values, got, tc.want)
		}
	}
	values := []int{3, 1, 2}
	Median(values)
	if !slices.Equal(values, []int{3, 1, 2}) {
		t.Errorf("Median put its argument in order: %v", values)
	}
}

func TestRunUsage(t *testing.T) {
	if err := Run([]string{}); err == nil {
		t.Fatal("want a usage error")
	}
	err := Run([]string{"--apk", "phone.apk", "--output", "out", "--pair-link-file", "link.txt"})
	if err == nil || !strings.Contains(err.Error(), "--shots") {
		t.Fatalf("pairing without --shots: err = %v", err)
	}
	// The dialog of the pairing is opened by the link: the check of the key back has none to open without it.
	err = Run([]string{"--apk", "phone.apk", "--output", "out", "--check-back-key"})
	if err == nil || !strings.Contains(err.Error(), "--check-back-key") {
		t.Errorf("--check-back-key without --pair-link-file: err = %v, want the usage", err)
	}
	err = Run([]string{"--apk", "phone.apk", "--output", "out", "--check-input-type"})
	if err == nil || !strings.Contains(err.Error(), "--check-input-type") {
		t.Errorf("--check-input-type without --pair-link-file: err = %v, want the usage", err)
	}
	// The computer that makes the links is named by its file and its address together, and its links go to the file of
	// the link.
	err = Run([]string{"--apk", "phone.apk", "--output", "out", "--pair-link-file", "link.txt", "--shots", "shots", "--loopback-link-file", "loopback.txt"})
	if err == nil || !strings.Contains(err.Error(), "--link-host") {
		t.Errorf("--loopback-link-file without --link-host: err = %v, want the usage", err)
	}
	err = Run([]string{"--apk", "phone.apk", "--output", "out", "--loopback-link-file", "loopback.txt", "--link-host", "10.0.2.2"})
	if err == nil || !strings.Contains(err.Error(), "--pair-link-file") {
		t.Errorf("--loopback-link-file without --pair-link-file: err = %v, want the usage", err)
	}
	// A measurement of no start at all reads nothing: that is a mistake, and the median of none is not a number to report.
	for _, runs := range []string{"0", "-1"} {
		err = Run([]string{"--apk", "phone.apk", "--output", "out", "--cold-runs", runs})
		if err == nil || !strings.Contains(err.Error(), "--cold-runs") {
			t.Errorf("--cold-runs %s: err = %v, want the usage", runs, err)
		}
	}
}

func TestDeepLink(t *testing.T) {
	uri, host, err := DeepLink("https://10.0.2.2:8443/auth/connect/abc123")
	if err != nil {
		t.Fatal(err)
	}
	if want := "vfoxplus://pair?link=https%3A%2F%2F10.0.2.2%3A8443%2Fauth%2Fconnect%2Fabc123"; uri != want {
		t.Errorf("uri = %q, want %q", uri, want)
	}
	if host != "10.0.2.2" {
		t.Errorf("host = %q, want 10.0.2.2 without the port", host)
	}
	for _, link := range []string{
		"", "not a link", "http://127.0.0.1:8080/auth/connect/abc",
		"https://10.0.2.2:8443/app", "https://10.0.2.2:8443/auth/connect/abc def", "https://10.0.2.2:8443/auth/connect/x'y",
	} {
		if _, _, err := DeepLink(link); err == nil {
			t.Errorf("DeepLink(%q) succeeded", link)
		} else if link != "" && strings.Contains(err.Error(), link) {
			t.Errorf("the error of DeepLink(%q) names the link: %v", link, err)
		}
	}
}

func TestParseBadging(t *testing.T) {
	out := "package: name='dev.vfox.vfoxplus' versionCode='100' versionName='0.1.0'\n" +
		"sdkVersion:'26'\nlaunchable-activity: name='dev.mygo.MyGoActivity'  label='vfox+' icon=''\n"
	pkg, activity, err := parseBadging(out)
	if err != nil || pkg != "dev.vfox.vfoxplus" || activity != "dev.mygo.MyGoActivity" {
		t.Fatalf("parseBadging = %q, %q, %v", pkg, activity, err)
	}
	if _, _, err := parseBadging("package: name='dev.vfox.vfoxplus'\n"); err == nil || !strings.Contains(err.Error(), "no launchable activity") {
		t.Errorf("an APK without a launcher: err = %v", err)
	}
	if _, _, err := parseBadging("sdkVersion:'26'\n"); err == nil {
		t.Error("an APK without a package name was read")
	}
}

func TestDottedLess(t *testing.T) {
	if !dottedLess("35.0.0", "36.0.0") || dottedLess("36.0.0", "35.0.0") || !dottedLess("9.0.0", "36.0.0") {
		t.Error("build tools are not ordered by their numbers")
	}
}

func TestParseScreen(t *testing.T) {
	screen, err := parseScreen([]byte(confirmScreen))
	if err != nil {
		t.Fatal(err)
	}
	var confirm element
	for _, e := range screen.elements {
		if e.label == "Trust and pair" {
			confirm = e
		}
	}
	if !confirm.clickable {
		t.Fatalf("the confirmation is not clickable: %+v", confirm)
	}
	if x, y := confirm.center(); x != 540 || y != 1880 {
		t.Errorf("centre of the confirmation = %d, %d", x, y)
	}
	found := false
	for _, e := range screen.elements {
		found = found || e.label == "AA:BB" // The description names an element without text.
	}
	if !found {
		t.Error("the element named by its description is missing")
	}
	for name, data := range map[string]string{
		"no element": `<hierarchy rotation="0"/>`,
		"bad bounds": `<hierarchy><node text="x" bounds="[1,2]"/></hierarchy>`,
		"not XML":    `UI hierarchy dumped`,
	} {
		if _, err := parseScreen([]byte(data)); err == nil {
			t.Errorf("%s: parseScreen succeeded", name)
		}
	}
}

func TestLowestClickable(t *testing.T) {
	screen, err := parseScreen([]byte(tabsScreen))
	if err != nil {
		t.Fatal(err)
	}
	// "Overview" is on the title too, but only the tab is clickable; the lowest clickable one is taken.
	overview, ok := lowestClickable(screen.elements, tabs[0].label)
	if !ok {
		t.Fatal("no clickable Overview")
	}
	if x, y := overview.center(); x != 135 || y != 2300 {
		t.Errorf("tap of Overview = %d, %d", x, y)
	}
	if _, ok := lowestClickable(screen.elements, confirmLabel); ok {
		t.Error("found a confirmation on the tabs")
	}
	if got := labelsOf(screen.elements); !strings.Contains(got, `"Settings"`) || strings.Count(got, `"Overview"`) != 1 {
		t.Errorf("labelsOf = %s", got)
	}
}

func TestAppErrors(t *testing.T) {
	const pkg = "dev.vfox.vfoxplus"
	if got := appErrors(cleanLog, pkg); len(got) != 0 {
		t.Fatalf("appErrors(clean) = %v", got)
	}
	for name, line := range map[string]string{
		"a message of the app on the error output": "11-20 10:00:03.000  2551  2551 E mygo    : panic: nil map",
		"a crash":                     "11-20 10:00:03.000  2551  2551 E AndroidRuntime: FATAL EXCEPTION: main",
		"a fatal line of another tag": "11-20 10:00:03.000  2551  2551 F libc    : Fatal signal 11",
	} {
		if got := appErrors(cleanLog+line+"\n", pkg); len(got) != 1 {
			t.Errorf("%s: appErrors = %v, want one error", name, got)
		}
	}
	// A crash of uiautomator, which reads the screens for the tool, is not the app's; a crash of the app
	// in the same log still is.
	uiautomator := "11-20 10:00:04.000  5661  5661 E AndroidRuntime: FATAL EXCEPTION: main\n" +
		"11-20 10:00:04.000  5661  5661 E AndroidRuntime: java.lang.RuntimeException: java.util.concurrent.TimeoutException: Timeout while connecting UiAutomation@3f16fb4\n" +
		"11-20 10:00:04.000  5661  5661 E AndroidRuntime: \tat com.android.commands.uiautomator.DumpCommand.run(DumpCommand.java:78)\n"
	if got := appErrors(cleanLog+uiautomator, pkg); len(got) != 0 {
		t.Errorf("a crash of uiautomator counted as the app's: %v", got)
	}
	app := "11-20 10:00:05.000  2551  2551 E AndroidRuntime: FATAL EXCEPTION: main\n"
	if got := appErrors(cleanLog+uiautomator+app, pkg); len(got) != 1 {
		t.Errorf("a crash of the app next to one of uiautomator: %v", got)
	}
	// A warning of another tag, or an error of another tag, is not an error of the app.
	if got := appErrors("11-20 10:00:03.000  2551  2551 E SurfaceSyncGroup: Failed to receive transaction ready\n", pkg); len(got) != 0 {
		t.Errorf("an error of the framework counted as the app's: %v", got)
	}
	// What other applications do, which the log names them for, is not the app's: a slow emulator crashes its launcher,
	// which was started before the log, and its dialer.
	others := "11-20 10:00:06.000  1332  1345 E AndroidRuntime: FATAL EXCEPTION: FinalizerWatchdogDaemon\n" +
		"11-20 10:00:06.000  1332  1345 E AndroidRuntime: Process: com.google.android.apps.nexuslauncher, PID: 1332\n" +
		"11-20 10:00:06.000  1332  1345 E AndroidRuntime: java.util.concurrent.TimeoutException: android.window.WindowContext.finalize() timed out after 10 seconds\n" +
		"11-20 10:00:07.000   624   684 I ActivityManager: Start proc 4605:com.google.android.dialer/u0a99 for service {com.google.android.dialer/x}\n" +
		"11-20 10:00:08.000  4605  4605 F libc    : Fatal signal 6 (SIGABRT)\n"
	if got := appErrors(cleanLog+others, pkg); len(got) != 0 {
		t.Errorf("errors of other applications counted as the app's: %v", got)
	}
	// What Android writes when it cannot take the stacks of a process, for the report of one that does not answer, is not
	// a crash, nor is a dump of a process that the system killed meanwhile; a native crash of the app next to them is.
	dumps := "11-20 10:00:08.000  3811  3811 F crash_dump64: crash_dump.cpp:656] failed to attach to thread 234: Permission denied\n" +
		"11-20 10:00:08.000   234   234 F libc    : Unwind request: crash_dump helper failed to exec, or was killed\n" +
		"11-20 10:00:08.000  2394  2394 F crash_dump64: crash_dump.cpp:726] failed to seize pseudothread: failed to attach to thread 2362: No such process\n"
	if got := appErrors(cleanLog+dumps, pkg); len(got) != 0 {
		t.Errorf("a dump of stacks that failed counted as the app's: %v", got)
	}
	native := "11-20 10:00:08.000  2551  2551 F libc    : Fatal signal 11 (SIGSEGV), code 1, fault addr 0x0 in tid 2551 (v.vfox.vfoxplus)\n"
	if got := appErrors(cleanLog+dumps+native, pkg); len(got) != 1 {
		t.Errorf("a native crash of the app next to a dump that failed: %v", got)
	}
	// A process that started before the log, as the search of Google on a slow emulator, is named only as it crashes:
	// by libc, with the end of its name, and by the report that crash_dump writes in a process of its own. A crash of the
	// app named so still counts.
	search := "11-20 10:00:07.000  2112  2462 F earchbox:search: thread.cc:4917] Failed to abort in culprit thread\n" +
		"11-20 10:00:07.500  2112  2278 F libc    : Fatal signal 6 (SIGABRT), code -6 (SI_TKILL) in tid 2278 (Lite Thread #0), pid 2112 (earchbox:search)\n" +
		"11-20 10:00:08.000  2112  2462 F earchbox:search: runtime.cc:709] Runtime aborting --- recursively\n" +
		"11-20 10:00:09.000  3539  3539 F DEBUG   : *** *** *** *** *** *** *** *** *** *** *** *** *** *** *** ***\n" +
		"11-20 10:00:09.000  3539  3539 F DEBUG   : pid: 2112, tid: 2278, name: Lite Thread #0  >>> com.google.android.googlequicksearchbox:search <<<\n" +
		"11-20 10:00:09.000  3539  3539 F DEBUG   : backtrace:\n"
	if got := appErrors(cleanLog+search, pkg); len(got) != 0 {
		t.Errorf("errors of the search of Google counted as the app's: %v", got)
	}
	signalled := "11-20 10:00:08.000  2551  2560 F libc    : Fatal signal 11 (SIGSEGV), code 1 (SEGV_MAPERR), fault addr 0x0 in tid 2560 (RenderThread), pid 2551 (v.vfox.vfoxplus)\n"
	if got := appErrors(cleanLog+search+signalled, pkg); len(got) != 1 {
		t.Errorf("a signal that ends the app next to errors of the search: %v", got)
	}
	reported := "11-20 10:00:09.500  3600  3600 F DEBUG   : pid: 2551, tid: 2551, name: v.vfox.vfoxplus  >>> dev.vfox.vfoxplus <<<\n"
	if got := appErrors(cleanLog+search+reported, pkg); len(got) != 1 {
		t.Errorf("a report of a crash of the app next to one of the search: %v", got)
	}
	// A crash of the app counts, whatever others did, in a process of its own too.
	own := "11-20 10:00:09.000   624   684 I ActivityManager: Start proc 2551:dev.vfox.vfoxplus/u0a216 for next-top-activity {dev.vfox.vfoxplus/dev.mygo.MyGoActivity}\n" +
		app + "11-20 10:00:09.000  3000  3000 E AndroidRuntime: Process: dev.vfox.vfoxplus:remote, PID: 3000\n"
	if got := appErrors(cleanLog+others+own, pkg); len(got) != 2 {
		t.Errorf("a crash of the app next to those of others: %v", got)
	}
}

func TestAnrs(t *testing.T) {
	text := cleanLog + "11-20 10:00:05.000  1000  1000 E ActivityManager: ANR in dev.vfox.vfoxplus (dev.vfox.vfoxplus/dev.mygo.MyGoActivity)\n"
	if got := anrs(text, "dev.vfox.vfoxplus"); len(got) != 1 {
		t.Errorf("anrs = %v, want one", got)
	}
	if got := anrs(text, "dev.other"); len(got) != 0 {
		t.Errorf("anrs of another package = %v", got)
	}
}

func TestPairedLogLine(t *testing.T) {
	match := pairedLog.FindStringSubmatch(cleanLog)
	if match == nil || match[1] != "10.0.2.2" || match[2] != "AA:BB" {
		t.Fatalf("pairedLog match = %v", match)
	}
	if pairedLog.MatchString("vfoxplus: paired host=10.0.2.2 fingerprint=aa:bb") {
		t.Error("a lowercase fingerprint matched")
	}
}

// fakeDevice answers the adb commands of a session from scripted screens and logs, and keeps the
// commands and the taps that it was asked for. Its clock moves with the waits of the session, so
// that the tests run without waiting.
type fakeDevice struct {
	clock       time.Time
	screens     []string
	logs        []string
	commands    []string
	taps        []string
	screenIndex int
	logIndex    int
	// meminfos are the reports of `dumpsys meminfo`, one for each time that the session asks (the last one
	// again once they are used up); without any, the device answers meminfoReport every time.
	meminfos     []string
	meminfoIndex int
	// window is the report of `dumpsys window`, and exits that of `dumpsys activity exit-info`.
	window, exits string
	// machine, when it is set, shows the screens that the taps lead to, as the app does, in place of
	// the list of screens in the order that they are dumped.
	machine *screenMachine
}

// screenMachine is a device that shows one screen at a time, and goes to another when it is tapped or when
// the key of Android goes back, as the app does. A picture that it takes holds the name of the screen and the
// theme that it was taken in, so that a test reads what each picture is of.
type screenMachine struct {
	// now is the name of the screen that is shown.
	now string
	// screens holds the dump of each screen by name, and next and back where a tap (its coordinates, as
	// "x y") and the key of Android lead from each of them.
	screens map[string]string
	next    map[string]map[string]string
	back    map[string]string
	// night is the theme of the system: what was asked for. The system shows it lag screenshots later, as a slow
	// emulator does (shownNight is what a screenshot has, and delay the screenshots that are still to show the old
	// state).
	night, shownNight bool
	lag, delay        int
	// keyboard says that the device shows a soft keyboard when the dialog that adds a plugin opens, as an emulator that has no
	// hardware keyboard does, and ime that it is shown now: it takes the taps that are meant for the buttons of the dialog,
	// and the key of Android that goes back closes it and not the dialog.
	keyboard, ime bool
	// opensKeyboard are the screens that bring the soft keyboard up when a tap leads to them (the focus of a field), where the
	// device has one, and inputTypes are the input types, in hex, that the input method service reports for the field in focus on
	// a screen: none is 0, which it reports when no field has the focus.
	opensKeyboard map[string]bool
	inputTypes    map[string]string
	// late is how many dumps of the screen before a screen that a tap leads to still show, as a slow emulator does, and
	// pending the screen that a late tap is on its way to, after wait more dumps.
	late    map[string]int
	pending string
	wait    int
	// lost is how many taps at some coordinates lead nowhere, as when the strip moves the page under them, and
	// takenBacks how many keys of Android that go back, as a dialog of the system takes them.
	lost       map[string]int
	takenBacks int
	// tapped, when it is set, hears of each tap that is not lost.
	tapped func(string)
	// strips is how many more dumps have the strip that says that the computer did not answer, over the page, as
	// the app shows it for a moment when its connection is lost, and clean is how many dumps come before them.
	strips, clean int
	// anr, when it is set, is the dialog of the system that says that a process does not answer, which is over every screen
	// and covers it: the dump is of the dialog. A tap on Wait takes it away, unless the process never answers (anrStays).
	// anrDumps, when it is set, takes it away after as many more dumps of it, as the dialogs of a slow emulator that come
	// one after another for a while.
	anr, anrStays bool
	anrDumps      int
	// seen is the screens that were dumped, in order.
	seen []string
	// afterDump, when it is set, runs once a screen has been read, before the tool has the answer: a slow emulator takes
	// long over a dump, and the app can go on meanwhile. dead says that the device answers no dump any more.
	afterDump func()
	dead      bool
	// recreations is how many times Android has made the activity again, each with a window of its own; keepsActivity says
	// that the bold text of the accessibility does not have it do so, and replays is the screen that a new activity
	// shows, "" for the one before it, as the dialog of the link that it opened once more.
	recreations   int
	keepsActivity bool
	replays       string
	// front is the activity that Android has in front, "" for the app's own. leavesOnBack are the screens where the key of
	// Android takes the app out of the front, to the launcher (the dialog closing with it), as the app did with a dialog
	// open, and backs are the screens that were shown when the key was pressed, in order.
	front        string
	leavesOnBack map[string]bool
	backs        []string
}

// The activities that the device can have in front, as the report of the device names them.
const (
	appActivity      = "dev.vfox.vfoxplus/dev.mygo.MyGoActivity"
	launcherActivity = "com.google.android.apps.nexuslauncher/.NexusLauncherActivity"
)

// notRespondingScreen is the dialog that Android shows when System UI does not answer, as uiautomator dumps it on the emulator:
// a title and two buttons, whose bounds are those of the dump of the emulator.
const notRespondingScreen = `<?xml version='1.0' encoding='UTF-8' standalone='yes' ?>
<hierarchy rotation="0">
  <node index="0" text="System UI isn't responding" class="android.widget.TextView" clickable="false" bounds="[133,1064][947,1135]" />
  <node index="1" text="Close app" class="android.widget.Button" clickable="true" bounds="[70,1174][1010,1300]" />
  <node index="2" text="Wait" class="android.widget.Button" clickable="true" bounds="[70,1300][1010,1426]" />
</hierarchy>
`

// waitTap is where a tap on Wait of the dialog goes.
const waitTap = "540 1363"

// swipe is what the screen machine calls a swipe up, among the taps that lead from a screen, and scroll and scrollDown
// the swipes that bring an element into its rows, up and down.
const (
	swipe      = "swipe"
	scroll     = "scroll"
	scrollDown = "scroll-down"
)

// stripNode is the strip of the app that says that the computer did not answer, with its button that tries again, as the
// accessibility tree has it.
const stripNode = `  <node index="99" text="The computer did not answer. Check the network, and that vfox+ runs on the computer." class="android.view.View" clickable="false" bounds="[126,222][850,324]" />
  <node index="100" text="Retry" class="android.widget.Button" clickable="true" bounds="[860,222][1050,324]" />
`

// swipeToTheButton is the swipe that brings what is under the page above the bar of the tabs, as the device is asked
// for it.
var swipeToTheButton = "shell " + swipeCommand(swipeFromBelow, upToTheButton)

// isSwipe reports whether command swipes a finger on the device.
func isSwipe(command string) bool {
	return strings.HasPrefix(command, "shell input motionevent DOWN ")
}

// parseSwipe reads a swipe, and checks that it is one that no busy device can take for a tap or for a throw: the finger
// goes down, moves past the slop, moves to the end, goes on resting there in swipeRests moves, and lifts there. It
// returns the row that the finger went down at and the rows that the page goes by, from the first move to the release.
func parseSwipe(command string) (from, distance int, err error) {
	events := strings.Split(strings.TrimPrefix(command, "shell "), "; ")
	if len(events) != 4+swipeRests {
		return 0, 0, fmt.Errorf("the swipe %q has %d events, not a press, a move past the slop, a move to the end, %d moves of a finger that rests and a release", command, len(events), swipeRests)
	}
	var rows []int
	for i, event := range events {
		action := "MOVE"
		switch i {
		case 0:
			action = "DOWN"
		case len(events) - 1:
			action = "UP"
		}
		var row int
		if _, err := fmt.Sscanf(event, "input motionevent "+action+" 540 %d", &row); err != nil {
			return 0, 0, fmt.Errorf("the event %q of the swipe %q is no %s: %w", event, command, action, err)
		}
		rows = append(rows, row)
	}
	from, first, to := rows[0], rows[1], rows[2]
	distance = first - to
	if past := from - first; past*distance <= 0 || max(past, -past) < 40 || slices.IndexFunc(rows[2:], func(row int) bool { return row != to }) >= 0 {
		return 0, 0, fmt.Errorf("the swipe %q does not move past the slop first, or does not rest and lift where it ends", command)
	}
	return from, distance, nil
}

// swipesOf is the swipes that the device was asked for, each as the row that the finger went down at and the rows that
// the page goes by.
func swipesOf(t *testing.T, commands []string) []string {
	t.Helper()
	var swipes []string
	for _, command := range commands {
		if !isSwipe(command) {
			continue
		}
		from, distance, err := parseSwipe(command)
		if err != nil {
			t.Fatal(err)
		}
		swipes = append(swipes, fmt.Sprintf("%d %+d", from, distance))
	}
	return swipes
}

// move goes to the screen that a tap or a key leads to from the screen that is shown, if there is one.
func (m *screenMachine) move(table map[string]string, key string) {
	if to, ok := table[key]; ok {
		m.now = to
	}
}

// adb answers one command of the fake device.
func (d *fakeDevice) adb(args ...string) ([]byte, error) {
	command := strings.Join(args, " ")
	d.commands = append(d.commands, command)
	switch {
	case args[0] == "install":
		return []byte("Success\n"), nil
	case command == "logcat -c", strings.HasPrefix(command, "shell pm grant "):
		return nil, nil
	case command == "logcat -d -v threadtime":
		if len(d.logs) == 0 {
			return nil, nil
		}
		text := d.logs[min(d.logIndex, len(d.logs)-1)]
		d.logIndex++
		return []byte(text), nil
	case strings.HasPrefix(command, "shell svc "):
		return nil, nil
	case strings.HasPrefix(command, "shell ip "), strings.HasPrefix(command, "shell getprop "),
		strings.HasPrefix(command, "shell ping "), strings.HasPrefix(command, "shell echo | nc "):
		return []byte("answer of the device to: " + strings.TrimPrefix(command, "shell ") + "\n"), nil
	case args[0] == "exec-out" && d.machine != nil:
		m := d.machine
		if m.delay > 0 {
			m.delay--
		}
		if m.delay == 0 {
			m.shownNight = m.night
		}
		return []byte(fmt.Sprintf("\x89PNG fake screen=%s night=%t ime=%t", m.now, m.shownNight, m.ime)), nil
	case args[0] == "exec-out":
		return []byte("\x89PNG fake"), nil
	case strings.HasPrefix(command, "shell am start"):
		if d.machine != nil && strings.Contains(command, "android.intent.action.VIEW") {
			// The deep link opens the dialog of the trust.
			d.machine.now = "confirm"
		}
		return []byte("Starting: Intent\nStatus: ok\n"), nil
	case command == "shell cmd uimode night yes", command == "shell cmd uimode night no":
		if d.machine != nil {
			d.machine.night = strings.HasSuffix(command, "yes")
			d.machine.delay = d.machine.lag
		}
		return nil, nil
	case command == "shell input keyevent 4":
		if d.machine != nil {
			if d.machine.ime {
				d.machine.ime = false
				return nil, nil
			}
			d.machine.backs = append(d.machine.backs, d.machine.now)
			if d.machine.takenBacks > 0 {
				d.machine.takenBacks--
				return nil, nil
			}
			if d.machine.leavesOnBack[d.machine.now] {
				d.machine.front = launcherActivity
			}
			d.machine.move(d.machine.back, d.machine.now)
		}
		return nil, nil
	case command == "shell dumpsys activity activities":
		front := appActivity
		if d.machine != nil && d.machine.front != "" {
			front = d.machine.front
		}
		return []byte("ACTIVITY MANAGER ACTIVITIES (dumpsys activity activities)\n  topResumedActivity=ActivityRecord{203859552 u0 " + front +
			" t27}\n  ResumedActivity: ActivityRecord{203859552 u0 " + front + " t27}\n"), nil
	case command == "shell dumpsys input_method":
		// The report names the field in focus after the lines of the clients that came before it, which have no input type.
		inputType := "0"
		if d.machine != nil {
			if v, ok := d.machine.inputTypes[d.machine.now]; ok {
				inputType = v
			}
		}
		report := "  mImeWindowVis=0\n  mInputShown=false\n"
		if d.machine != nil && d.machine.ime {
			report = "  mImeWindowVis=3\n  mInputShown=true\n"
		}
		return []byte("      inputType=0x0 imeOptions=0x0 fieldId=0x0 fieldName=null actionId=0 actionLabel=null\n" + report +
			"      curEditorInfo:\n        inputType=0x" + inputType + " imeOptions=0x2000006 privateImeOptions=null\n"), nil
	case command == "shell "+boldTextOn, command == "shell "+boldTextOff:
		if d.machine != nil && !d.machine.keepsActivity {
			d.machine.recreations++
			if d.machine.replays != "" {
				d.machine.now = d.machine.replays
			}
		}
		return nil, nil
	case command == "shell dumpsys window":
		report := d.window
		if d.machine != nil {
			report += fmt.Sprintf("  Window #5 Window{%x u0 %s}:\n", 0xa0+d.machine.recreations, appActivity)
		}
		return []byte(report), nil
	case strings.HasPrefix(command, "shell dumpsys activity exit-info "):
		return []byte(d.exits), nil
	case strings.HasPrefix(command, "shell dumpsys meminfo"):
		if len(d.meminfos) == 0 {
			return []byte(meminfoReport), nil
		}
		text := d.meminfos[min(d.meminfoIndex, len(d.meminfos)-1)]
		d.meminfoIndex++
		return []byte(text), nil
	case strings.HasPrefix(command, "shell uiautomator dump "+screenFile):
		return []byte("UI hierarchy dumped to: " + screenFile + "\n"), nil
	case strings.HasPrefix(command, "shell cat "+screenFile) && d.machine != nil && d.machine.dead:
		return nil, errors.New("adb shell: exit status 1: error: closed")
	case strings.HasPrefix(command, "shell cat "+screenFile) && d.machine != nil && d.machine.anr:
		if m := d.machine; m.anrDumps > 0 {
			m.anrDumps--
			m.anr = m.anrDumps > 0
		}
		return []byte(notRespondingScreen), nil
	case strings.HasPrefix(command, "shell cat "+screenFile) && d.machine != nil:
		if m := d.machine; m.pending != "" {
			if m.wait == 0 {
				m.now, m.pending = m.pending, ""
				m.ime = m.keyboard && m.opensKeyboard[m.now]
			} else {
				m.wait--
			}
		}
		d.machine.seen = append(d.machine.seen, d.machine.now)
		text := d.machine.screens[d.machine.now]
		switch {
		case d.machine.clean > 0:
			d.machine.clean--
		case d.machine.strips > 0:
			d.machine.strips--
			text = strings.Replace(text, "</hierarchy>", stripNode+"</hierarchy>", 1)
		}
		if d.machine.afterDump != nil {
			d.machine.afterDump()
		}
		return []byte(text), nil
	case strings.HasPrefix(command, "shell cat "+screenFile):
		text := d.screens[min(d.screenIndex, len(d.screens)-1)]
		d.screenIndex++
		return []byte(text), nil
	case isSwipe(command):
		_, distance, err := parseSwipe(command)
		if err != nil {
			return nil, err
		}
		if d.machine != nil && !d.machine.ime {
			key := scroll
			switch {
			case command == swipeToTheButton:
				key = swipe
			case distance < 0:
				key = scrollDown
			}
			d.machine.move(d.machine.next[d.machine.now], key)
		}
		return nil, nil
	case strings.HasPrefix(command, "shell input tap "):
		tap := strings.TrimPrefix(command, "shell input tap ")
		d.taps = append(d.taps, tap)
		if d.machine != nil && d.machine.anr {
			// The dialog is over the screen: the tap is for it, and only Wait does anything.
			if tap == waitTap && !d.machine.anrStays {
				d.machine.anr = false
			}
			return nil, nil
		}
		if d.machine != nil && d.machine.lost[tap] > 0 {
			d.machine.lost[tap]--
			return nil, nil
		}
		if d.machine != nil && d.machine.tapped != nil {
			d.machine.tapped(tap)
		}
		if d.machine != nil && !d.machine.ime {
			if to, ok := d.machine.next[d.machine.now][tap]; ok {
				if wait := d.machine.late[to]; wait > 0 {
					d.machine.pending, d.machine.wait = to, wait
				} else {
					d.machine.now = to
					d.machine.ime = d.machine.keyboard && d.machine.opensKeyboard[to]
				}
			}
		}
		return nil, nil
	}
	return nil, fmt.Errorf("the fake device has no answer to %q", command)
}

// session returns the session of the fake device.
func (d *fakeDevice) session() *session {
	d.clock = time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	return &session{
		adb: d.adb,
		badging: func(aapt2, apk string) (string, string, error) {
			return "dev.vfox.vfoxplus", "dev.mygo.MyGoActivity", nil
		},
		sleep: func(wait time.Duration) { d.clock = d.clock.Add(wait) },
		now:   func() time.Time { return d.clock },
		log:   io.Discard,
	}
}

func readText(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestMeasureColdStart(t *testing.T) {
	dir := t.TempDir()
	d := &fakeDevice{}
	c := config{apk: "phone.apk", outputDir: dir, screenshot: filepath.Join(dir, "cold.png"), aapt2: "aapt2", settle: 20 * time.Second}
	if err := d.session().measure(c); err != nil {
		t.Fatal(err)
	}
	if got, want := readText(t, filepath.Join(dir, "memory.txt")), "memory (apk-cold): RSS 127 MB, PSS 80 MB in 1 processes\n"; got != want {
		t.Errorf("memory.txt = %q, want %q", got, want)
	}
	if !slices.Contains(d.commands, "shell am start -S -W -n dev.vfox.vfoxplus/dev.mygo.MyGoActivity") {
		t.Errorf("the cold start is missing: %q", d.commands)
	}
	if _, err := os.Stat(filepath.Join(dir, "memory-paired.txt")); err == nil {
		t.Error("a paired measurement was written without a pairing")
	}
	if _, err := os.Stat(c.screenshot); err != nil {
		t.Errorf("the screenshot of the cold start: %v", err)
	}
	// One start is what a configuration that does not ask for more takes, and it leaves its whole report and its table.
	if got := readText(t, filepath.Join(dir, "meminfo-cold-1.txt")); got != meminfoReport {
		t.Errorf("meminfo-cold-1.txt = %q, want the report of the device", got)
	}
	want := "cold start 1: RSS 127 MB, PSS 80 MB\nmedian of 1: RSS 127 MB, PSS 80 MB (the PSS of the starts is from 80 to 80 MB)\n"
	if got := readText(t, filepath.Join(dir, "memory-cold-samples.txt")); got != want {
		t.Errorf("memory-cold-samples.txt = %q, want %q", got, want)
	}
	if got := strings.Count(strings.Join(d.commands, "\n"), "shell am start -S -W"); got != 1 {
		t.Errorf("the app was started cold %d times, want 1", got)
	}
}

// The readings of the cold starts in MB, as the device reports them: the first and the last are not the middle one of
// either, and the mean of each is not the median, so a line that takes the first, the last, or the mean is not the line.
var coldReadings = []struct{ pss, rss int }{{30, 100}, {31, 400}, {32, 110}, {33, 120}, {95, 105}}

func TestTheColdStartIsRepeatedAndTheLineIsTheMedian(t *testing.T) {
	dir := t.TempDir()
	d := &fakeDevice{}
	for _, r := range coldReadings {
		d.meminfos = append(d.meminfos, meminfoOf(r.pss, r.rss))
	}
	var log bytes.Buffer
	s := d.session()
	s.log = &log
	c := config{apk: "phone.apk", outputDir: dir, aapt2: "aapt2", settle: 20 * time.Second, coldRuns: len(coldReadings)}
	if err := s.measure(c); err != nil {
		t.Fatal(err)
	}
	// The median of each, of its own: 32 MB of PSS, 110 MB of RSS (no start read both).
	if got, want := readText(t, filepath.Join(dir, "memory.txt")), "memory (apk-cold): RSS 110 MB, PSS 32 MB in 1 processes\n"; got != want {
		t.Errorf("memory.txt = %q, want %q", got, want)
	}
	// Each reading comes from a start of its own, which stops the process first (-S) as a person's start of the app would find it.
	start := "shell am start -S -W -n dev.vfox.vfoxplus/dev.mygo.MyGoActivity"
	starts, reads := 0, 0
	for _, command := range d.commands {
		switch {
		case command == start:
			starts++
		case strings.HasPrefix(command, "shell dumpsys meminfo"):
			// A reading is of the start before it: the start comes first, the settling, the reading.
			reads++
			if reads != starts {
				t.Errorf("reading %d came after %d starts, want one start before each reading", reads, starts)
			}
		}
	}
	if starts != len(coldReadings) || reads != len(coldReadings) {
		t.Errorf("starts = %d and readings = %d, want %d of each", starts, reads, len(coldReadings))
	}
	for i, r := range coldReadings {
		name := fmt.Sprintf("meminfo-cold-%d.txt", i+1)
		if got := readText(t, filepath.Join(dir, name)); got != meminfoOf(r.pss, r.rss) {
			t.Errorf("%s is not the report of the start %d: %q", name, i+1, got)
		}
	}
	want := "cold start 1: RSS 100 MB, PSS 30 MB\ncold start 2: RSS 400 MB, PSS 31 MB\ncold start 3: RSS 110 MB, PSS 32 MB\n" +
		"cold start 4: RSS 120 MB, PSS 33 MB\ncold start 5: RSS 105 MB, PSS 95 MB\n" +
		"median of 5: RSS 110 MB, PSS 32 MB (the PSS of the starts is from 30 to 95 MB)\n"
	if got := readText(t, filepath.Join(dir, "memory-cold-samples.txt")); got != want {
		t.Errorf("memory-cold-samples.txt:\n%s\nwant:\n%s", got, want)
	}
	// The log of the run shows each reading, so that the spread is in the log of CI and not only in a file.
	for _, line := range []string{"cold start 1 of 5: RSS 100 MB, PSS 30 MB", "cold start 5 of 5: RSS 105 MB, PSS 95 MB"} {
		if !strings.Contains(log.String(), line) {
			t.Errorf("the log has no %q: %q", line, log.String())
		}
	}
	// Each start settles for as long as the first: the clock moved by the settling of five starts, at least.
	if got := d.clock.Sub(time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)); got < 5*c.settle {
		t.Errorf("the run waited %s, want %s or more: every start settles", got, 5*c.settle)
	}
}

func TestAnEvenNumberOfColdStartsHasTheMeanOfTheMiddleTwo(t *testing.T) {
	dir := t.TempDir()
	d := &fakeDevice{meminfos: []string{meminfoOf(60, 150), meminfoOf(20, 110), meminfoOf(40, 130), meminfoOf(30, 120)}}
	c := config{apk: "phone.apk", outputDir: dir, aapt2: "aapt2", settle: time.Second, coldRuns: 4}
	if err := d.session().measure(c); err != nil {
		t.Fatal(err)
	}
	// 20 30 40 60: the middle two are 30 and 40; 110 120 130 150: 120 and 130.
	if got, want := readText(t, filepath.Join(dir, "memory.txt")), "memory (apk-cold): RSS 125 MB, PSS 35 MB in 1 processes\n"; got != want {
		t.Errorf("memory.txt = %q, want %q", got, want)
	}
}

func TestAColdStartWhoseReportNeverHasMemoryFailsTheRun(t *testing.T) {
	dir := t.TempDir()
	// The device has no process of the app from the second start on: every try of its reading finds the same.
	d := &fakeDevice{meminfos: []string{meminfoOf(30, 100), "No process found for: dev.vfox.vfoxplus\n"}}
	c := config{apk: "phone.apk", outputDir: dir, aapt2: "aapt2", settle: time.Second, coldRuns: 3}
	err := d.session().measure(c)
	if err == nil || !strings.Contains(err.Error(), "cold start 2") || !strings.Contains(err.Error(), "4 tries") {
		t.Fatalf("err = %v, want one that names the second start and the tries", err)
	}
	// The first reading, and the four tries of the second: the run does not ask for ever.
	if got := strings.Count(strings.Join(d.commands, "\n"), "shell dumpsys meminfo"); got != 1+meminfoTries {
		t.Errorf("the report was asked for %d times, want %d", got, 1+meminfoTries)
	}
	// A line of two readings is not what the report was asked for: no line is written.
	if _, statErr := os.Stat(filepath.Join(dir, "memory.txt")); statErr == nil {
		t.Error("memory.txt was written for a run that failed")
	}
}

// exitsReport is the report of `dumpsys activity exit-info` of an app whose latest process ended in a native crash, after
// one that the tool stopped.
const exitsReport = `ACTIVITY MANAGER PROCESS EXIT INFO (dumpsys activity exit-info)
  package: dev.vfox.vfoxplus
    Historical Process Exit for uid=10201
        ApplicationExitInfo #0:
          timestamp=2026-11-20 10:00:02.000 pid=2551 realUid=10201 packageUid=10201 definingUid=10201 user=0
          process=dev.vfox.vfoxplus reason=5 (CRASH_NATIVE) subreason=0 (UNKNOWN) status=11
          importance=100 pss=0.00 rss=0.00 description=crash state=empty trace=null
        ApplicationExitInfo #1:
          timestamp=2026-11-20 10:00:01.000 pid=2400 realUid=10201 packageUid=10201 definingUid=10201 user=0
          process=dev.vfox.vfoxplus reason=10 (USER REQUESTED) subreason=21 (FORCE STOP) status=0
`

// TestAColdStartWithoutAProcessSaysWhyItEnded is the app that ended before its memory was read, which the runs of CI met
// without a trace of why: the error names the latest exit that the system reports and the first error of the app, and the
// log, the screen and the exits are kept, beside the screens of the paired session where there are any.
func TestAColdStartWithoutAProcessSaysWhyItEnded(t *testing.T) {
	for _, shots := range []string{"", "shots"} {
		dir := t.TempDir()
		d := &fakeDevice{
			meminfos: []string{"No process found for: dev.vfox.vfoxplus\n"},
			exits:    exitsReport,
			logs:     []string{"11-20 10:00:02.000  2551  2551 F libc    : Fatal signal 11 (SIGSEGV), code 1 in tid 2551 (v.vfox.vfoxplus), pid 2551 (v.vfox.vfoxplus)\n"},
		}
		c := config{apk: "phone.apk", outputDir: dir, aapt2: "aapt2", settle: time.Second}
		evidence := dir
		if shots != "" {
			evidence = filepath.Join(dir, shots)
			c.shots = evidence
		}
		err := d.session().measure(c)
		if err == nil {
			t.Fatal("a cold start without a process did not fail")
		}
		for _, want := range []string{"cold start 1", "No process found", "reason=5 (CRASH_NATIVE)", "Fatal signal 11"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("shots %q: err = %v, want it to hold %q", shots, err, want)
			}
		}
		if strings.Contains(err.Error(), "FORCE STOP") {
			t.Errorf("shots %q: err = %v, which holds an exit before the latest one", shots, err)
		}
		for _, name := range []string{"logcat.txt", "failure.png", "exit-info.txt"} {
			if _, err := os.Stat(filepath.Join(evidence, name)); err != nil {
				t.Errorf("shots %q: the failed cold start left no %s: %v", shots, name, err)
			}
		}
	}
}

// TestAColdStartUnderARestartOfAndroidSaysSo is an emulator whose system_server ended, as the runtime gave up on a
// thread that it could not suspend, which restarts Android and ends the app with every other one: the error says that,
// and not the errors that the restart brought, whether the start itself failed or the reading after it, and whether the
// log was read once Zygote had said that it ended or right after the signal that ended it.
func TestAColdStartUnderARestartOfAndroidSaysSo(t *testing.T) {
	for _, test := range []struct{ name, log, says string }{
		{"gone", "12-03 16:17:32.055   664   664 E AndroidRuntime: *** FATAL EXCEPTION IN SYSTEM PROCESS: main\n" +
			"12-03 16:17:32.846   465   465 E Zygote  : Exit zygote because system server (pid 664) has terminated\n",
			"system server (pid 664) has terminated"},
		{"ending", "12-03 20:53:18.279   585   668 F libc    : Fatal signal 6 (SIGABRT), code -6 (SI_TKILL) in tid 668 (android.bg), pid 585 (system_server)\n" +
			"12-03 20:53:29.012   931   931 F ot-daemon: [CRIT]-BINDER--: system_server is dead, removing configs and callbacks...\n",
			"pid 585 (system_server)"},
	} {
		for _, fails := range []string{"start", "reading"} {
			dir := t.TempDir()
			d := &fakeDevice{meminfos: []string{"No process found for: dev.vfox.vfoxplus\n"}, logs: []string{test.log}}
			s := d.session()
			if fails == "start" {
				adb := s.adb
				s.adb = func(args ...string) ([]byte, error) {
					if command := strings.Join(args, " "); strings.HasPrefix(command, "shell am start") {
						return []byte("Error: Activity not started, unable to resolve Intent\n"), nil
					}
					return adb(args...)
				}
			}
			err := s.measure(config{apk: "phone.apk", outputDir: dir, shots: filepath.Join(dir, "shots"), aapt2: "aapt2", settle: time.Second})
			if err == nil || !strings.Contains(err.Error(), "Android restarted under the app") || !strings.Contains(err.Error(), test.says) {
				t.Fatalf("%s, a failed %s: measure = %v, want the restart of Android", test.name, fails, err)
			}
			if strings.Contains(err.Error(), "error(s)") {
				t.Errorf("%s, a failed %s: err = %v, which counts the errors that the restart brought", test.name, fails, err)
			}
			if got := readText(t, filepath.Join(dir, "shots", "logcat.txt")); got != test.log {
				t.Errorf("%s, a failed %s: the log was kept as %q", test.name, fails, got)
			}
		}
	}
}

// meminfoTimeout is what the service answers when the device is too busy to dump the memory in 10 s, as an emulator is in the minute after
// it booted: no report, and the run of CI that met it stopped.
const meminfoTimeout = "\n*** SERVICE 'meminfo' DUMP TIMEOUT (10000ms) EXPIRED ***\n\n"

func TestAReportThatTimesOutIsAskedForAgain(t *testing.T) {
	dir := t.TempDir()
	d := &fakeDevice{meminfos: []string{meminfoTimeout, meminfoTimeout, meminfoOf(32, 110)}}
	var output strings.Builder
	s := d.session()
	s.log = &output
	c := config{apk: "phone.apk", outputDir: dir, aapt2: "aapt2", settle: time.Second}
	if err := s.measure(c); err != nil {
		t.Fatal(err)
	}
	if got, want := readText(t, filepath.Join(dir, "memory.txt")), "memory (apk-cold): RSS 110 MB, PSS 32 MB in 1 processes\n"; got != want {
		t.Errorf("memory.txt = %q, want %q: the reading of the third try", got, want)
	}
	if got := strings.Count(strings.Join(d.commands, "\n"), "shell dumpsys meminfo"); got != 3 {
		t.Errorf("the report was asked for %d times, want 3", got)
	}
	// The report that was kept is the one that held the memory, not a timeout.
	if got := readText(t, filepath.Join(dir, "meminfo-cold-1.txt")); got != meminfoOf(32, 110) {
		t.Errorf("meminfo-cold-1.txt = %q, want the report of the third try", got)
	}
	if !strings.Contains(output.String(), "holds no memory (try 1 of 4): asking again") {
		t.Errorf("the output does not say that the reading was asked for again:\n%s", output.String())
	}
	// The clock moved by the settling and by the waits between the tries: the tool does not hammer a device that is busy.
	if got := d.clock.Sub(time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)); got < c.settle+2*meminfoPause {
		t.Errorf("the run waited %s, want %s or more", got, c.settle+2*meminfoPause)
	}
}

func TestTheReportOfThePairedSessionThatTimesOutIsAskedForAgain(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "link.txt")
	if err := os.WriteFile(link, []byte("https://10.0.2.2:8443/auth/connect/tok123\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d := &fakeDevice{
		screens:  []string{confirmScreen, tabsScreen},
		logs:     []string{"", pairedLogText("10.0.2.2", "AA:BB"), pairedLogText("10.0.2.2", "AA:BB")},
		meminfos: []string{meminfoOf(30, 100), meminfoTimeout, meminfoOf(57, 136)},
	}
	c := config{apk: "phone.apk", outputDir: dir, pairLinkFile: link, shots: filepath.Join(dir, "shots"), aapt2: "aapt2"}
	if err := d.session().measure(c); err != nil {
		t.Fatal(err)
	}
	if got, want := readText(t, filepath.Join(dir, "memory-paired.txt")), "memory (apk-paired): RSS 136 MB, PSS 57 MB in 1 processes\n"; got != want {
		t.Errorf("memory-paired.txt = %q, want %q", got, want)
	}
}

func TestMeasurePairing(t *testing.T) {
	dir := t.TempDir()
	shots := filepath.Join(dir, "shots")
	link := filepath.Join(dir, "link.txt")
	if err := os.WriteFile(link, []byte("https://10.0.2.2:8443/auth/connect/tok123\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d := &fakeDevice{
		screens: []string{confirmScreen, tabsScreen},
		logs:    []string{"", pairedLogText("10.0.2.2", "AA:BB"), pairedLogText("10.0.2.2", "AA:BB")},
	}
	c := config{apk: "phone.apk", outputDir: dir, pairLinkFile: link, shots: shots, aapt2: "aapt2"}
	if err := d.session().measure(c); err != nil {
		t.Fatal(err)
	}
	deep := "shell am start -W -a android.intent.action.VIEW -d 'vfoxplus://pair?link=https%3A%2F%2F10.0.2.2%3A8443%2Fauth%2Fconnect%2Ftok123' -p dev.vfox.vfoxplus"
	if !slices.Contains(d.commands, deep) {
		t.Errorf("the deep link is missing: %q", d.commands)
	}
	// The confirmation, then the four tabs, each at the centre of its element.
	if want := []string{"540 1880", "135 2300", "405 2300", "675 2300", "945 2300"}; !slices.Equal(d.taps, want) {
		t.Errorf("taps = %v, want %v", d.taps, want)
	}
	if got, want := readText(t, filepath.Join(dir, "memory-paired.txt")), "memory (apk-paired): RSS 127 MB, PSS 80 MB in 1 processes\n"; got != want {
		t.Errorf("memory-paired.txt = %q, want %q", got, want)
	}
	// The report that the line came from is kept whole, to see the category that moved when two runs differ.
	if got := readText(t, filepath.Join(dir, "meminfo-paired.txt")); got != meminfoReport {
		t.Errorf("meminfo-paired.txt = %q, want the report of the device", got)
	}
	for _, name := range []string{"tab-overview.png", "tab-projects.png", "tab-toolchain.png", "tab-settings.png", "tab-overview.xml", "confirm.xml", "logcat.txt"} {
		if _, err := os.Stat(filepath.Join(shots, name)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	// The pairing link is a secret until it is used: no file of the run holds it.
	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() || path == link {
			return err
		}
		if strings.Contains(readText(t, path), "tok123") {
			t.Errorf("%s holds the pairing link", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestMeasurePairingFailsOnAnAppError(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "link.txt")
	if err := os.WriteFile(link, []byte("https://10.0.2.2:8443/auth/connect/tok123\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d := &fakeDevice{
		screens: []string{confirmScreen, tabsScreen},
		logs: []string{"", pairedLogText("10.0.2.2", "AA:BB"),
			pairedLogText("10.0.2.2", "AA:BB") + "11-20 10:00:03.000  2551  2551 E mygo    : panic: nil map\n"},
	}
	c := config{apk: "phone.apk", outputDir: dir, pairLinkFile: link, shots: filepath.Join(dir, "shots"), aapt2: "aapt2"}
	err := d.session().measure(c)
	if err == nil || !strings.Contains(err.Error(), "panic: nil map") {
		t.Fatalf("measure = %v, want the error of the app", err)
	}
}

func TestMeasurePairingFailsOnTheWrongHost(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "link.txt")
	if err := os.WriteFile(link, []byte("https://10.0.2.2:8443/auth/connect/tok123\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d := &fakeDevice{screens: []string{confirmScreen}, logs: []string{pairedLogText("10.0.2.9", "AA:BB")}}
	c := config{apk: "phone.apk", outputDir: dir, pairLinkFile: link, shots: filepath.Join(dir, "shots"), aapt2: "aapt2"}
	err := d.session().measure(c)
	if err == nil || !strings.Contains(err.Error(), "paired with 10.0.2.9, want 10.0.2.2") {
		t.Fatalf("measure = %v, want the host of the pairing", err)
	}
}

func TestMeasurePairingFailsWithoutTheConfirmation(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "link.txt")
	if err := os.WriteFile(link, []byte("https://10.0.2.2:8443/auth/connect/tok123\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	shots := filepath.Join(dir, "shots")
	d := &fakeDevice{screens: []string{tabsScreen}}
	c := config{apk: "phone.apk", outputDir: dir, pairLinkFile: link, shots: shots, aapt2: "aapt2"}
	err := d.session().measure(c)
	if err == nil || !strings.Contains(err.Error(), "no confirmation button") || !strings.Contains(err.Error(), `"Settings"`) {
		t.Fatalf("measure = %v, want the missing confirmation and the labels of the screen", err)
	}
	if _, statErr := os.Stat(filepath.Join(shots, "confirm-not-found.xml")); statErr != nil {
		t.Errorf("the dump of the screen that has no confirmation: %v", statErr)
	}
}

// TestAFailedPairingLeavesItsEvidence checks what a session that fails leaves in the directory of
// the shots: the screen, the log of the app and what the device says of the network and of the
// computer, which a failure to reach the computer needs, as the log of the app has no error for it.
// The device is asked about the address of the link and not about its token.
func TestAFailedPairingLeavesItsEvidence(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "link.txt")
	if err := os.WriteFile(link, []byte("https://10.0.2.2:8443/auth/connect/tok123\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	shots := filepath.Join(dir, "shots")
	d := &fakeDevice{screens: []string{tabsScreen}, logs: []string{"11-20 10:00:00.000  2551  2551 I mygo    : started\n"}}
	c := config{apk: "phone.apk", outputDir: dir, pairLinkFile: link, shots: shots, aapt2: "aapt2"}
	if err := d.session().measure(c); err == nil {
		t.Fatal("the session without a confirmation did not fail")
	}
	for _, name := range []string{"failure.png", "logcat.txt", "device-network.txt", "confirm-not-found.xml"} {
		if _, err := os.Stat(filepath.Join(shots, name)); err != nil {
			t.Errorf("the failed session left no %s: %v", name, err)
		}
	}
	report := readText(t, filepath.Join(shots, "device-network.txt"))
	for _, want := range []string{"ip route", "ping -c 1 -W 2 10.0.2.2", "nc -w 3 10.0.2.2 8443"} {
		if !strings.Contains(report, want) {
			t.Errorf("the report of the network lacks %q:\n%s", want, report)
		}
	}
	for _, name := range []string{"device-network.txt", "logcat.txt"} {
		if strings.Contains(readText(t, filepath.Join(shots, name)), "tok123") {
			t.Errorf("%s holds the token of the pairing link", name)
		}
	}
	for _, command := range d.commands {
		if strings.Contains(command, "tok123") && !strings.Contains(command, "am start") {
			t.Errorf("the token of the link went into a command of the device: %q", command)
		}
	}
}

func TestAddressOfALink(t *testing.T) {
	for link, want := range map[string]string{
		"https://10.0.2.2:8443/auth/connect/abc":      "10.0.2.2 8443",
		"https://desktop.example:8369/auth/connect/a": "desktop.example 8369",
	} {
		host, port, ok := addressOf(link)
		if !ok || host+" "+port != want {
			t.Errorf("addressOf(%q) = %q %q %t, want %q", link, host, port, ok, want)
		}
	}
	// What cannot be put in a command of the shell, and a link with no port, give no address.
	for _, link := range []string{
		"https://10.0.2.2/auth/connect/abc",
		"https://[::1]:8443/auth/connect/abc",
		"https://10.0.2.2;reboot:8443/auth/connect/abc",
		"https://10.0.2.2:84a3/auth/connect/abc",
		"not a link",
	} {
		if host, port, ok := addressOf(link); ok {
			t.Errorf("addressOf(%q) = %q %q, want no address", link, host, port)
		}
	}
}

// deepLinkCommands counts the commands that open the pairing link on the device.
func deepLinkCommands(d *fakeDevice) int {
	count := 0
	for _, command := range d.commands {
		if strings.HasPrefix(command, "shell am start -W -a android.intent.action.VIEW -d 'vfoxplus://pair?link=") {
			count++
		}
	}
	return count
}

// TestMeasurePairingAsksTheComputerForANewLinkAtEachOpening checks the links of a computer that the tool is connected
// to: a link works for five minutes, which the cold starts, the checks and an attempt that finds no computer can outlast,
// so each opening has a new one. The computer is paired with before anything is done to the app, because its loopback
// link works for five minutes too, and the file of the link holds the latest one.
func TestMeasurePairingAsksTheComputerForANewLinkAtEachOpening(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "link.txt")
	d := &fakeDevice{
		screens: []string{unreachableScreen, unreachableScreen, confirmScreen, tabsScreen},
		logs:    []string{"", pairedLogText("10.0.2.2", "AA:BB"), pairedLogText("10.0.2.2", "AA:BB")},
	}
	s := d.session()
	made := 0
	s.connect = func(loopbackFile, host string) (func() (string, error), error) {
		if loopbackFile != "loopback.txt" || host != "10.0.2.2" {
			t.Errorf("connect(%q, %q)", loopbackFile, host)
		}
		if len(d.commands) != 0 {
			t.Errorf("the computer was paired with after commands of the device: %q", d.commands)
		}
		return func() (string, error) {
			made++
			return fmt.Sprintf("https://10.0.2.2:8443/auth/connect/tok%d", made), nil
		}, nil
	}
	c := config{apk: "phone.apk", outputDir: dir, pairLinkFile: link, loopbackLinkFile: "loopback.txt", linkHost: "10.0.2.2",
		shots: filepath.Join(dir, "shots"), aapt2: "aapt2"}
	if err := s.measure(c); err != nil {
		t.Fatal(err)
	}
	var opened []string
	for _, command := range d.commands {
		if _, after, found := strings.Cut(command, "%2Fauth%2Fconnect%2F"); found {
			token, _, _ := strings.Cut(after, "'")
			opened = append(opened, token)
		}
	}
	// The first link says which computer it is; the two openings have the two after it.
	if want := []string{"tok2", "tok3"}; !slices.Equal(opened, want) {
		t.Errorf("the links that the app was opened with are %v, want %v", opened, want)
	}
	if got, want := readText(t, link), "https://10.0.2.2:8443/auth/connect/tok3\n"; got != want {
		t.Errorf("the file of the link holds %q, want %q", got, want)
	}
}

// TestMeasurePairingFailsWithoutALinkOfTheComputer checks a computer that cannot be paired with, which fails the run
// before the app is installed, and one that makes no link later, which fails it with the reason.
func TestMeasurePairingFailsWithoutALinkOfTheComputer(t *testing.T) {
	dir := t.TempDir()
	d := &fakeDevice{screens: []string{confirmScreen}}
	s := d.session()
	s.connect = func(string, string) (func() (string, error), error) { return nil, errors.New("no computer answers") }
	c := config{apk: "phone.apk", outputDir: dir, pairLinkFile: filepath.Join(dir, "link.txt"), loopbackLinkFile: "loopback.txt",
		linkHost: "10.0.2.2", shots: filepath.Join(dir, "shots"), aapt2: "aapt2"}
	if err := s.measure(c); err == nil || !strings.Contains(err.Error(), "no computer answers") {
		t.Fatalf("measure = %v, want the computer not to have answered", err)
	}
	if len(d.commands) != 0 {
		t.Errorf("the device got commands without a computer: %q", d.commands)
	}

	made := 0
	s.connect = func(string, string) (func() (string, error), error) {
		return func() (string, error) {
			if made++; made > 1 {
				return "", errors.New("the computer stopped")
			}
			return "https://10.0.2.2:8443/auth/connect/tok1", nil
		}, nil
	}
	if err := s.measure(c); err == nil || !strings.Contains(err.Error(), "a new pairing link: the computer stopped") {
		t.Fatalf("measure = %v, want the link that was not made", err)
	}
	if got := deepLinkCommands(d); got != 0 {
		t.Errorf("the app was opened %d times with a link that was not made", got)
	}
}

// TestMeasurePairingKeepsTheDeviceToItsMobileNetwork is --mobile-network: the cold starts are on the network that the
// device starts with, and the paired session on the mobile network alone, once the device reaches the computer without
// its WiFi; where it does not, the WiFi stays.
func TestMeasurePairingKeepsTheDeviceToItsMobileNetwork(t *testing.T) {
	for _, reaches := range []bool{true, false} {
		dir := t.TempDir()
		link := filepath.Join(dir, "link.txt")
		if err := os.WriteFile(link, []byte("https://10.0.2.2:8443/auth/connect/tok123\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		d := &fakeDevice{
			screens: []string{confirmScreen, tabsScreen},
			logs:    []string{"", pairedLogText("10.0.2.2", "AA:BB"), pairedLogText("10.0.2.2", "AA:BB")},
		}
		s := d.session()
		if !reaches {
			adb := s.adb
			s.adb = func(args ...string) ([]byte, error) {
				out, err := adb(args...)
				if strings.HasPrefix(strings.Join(args, " "), "shell ping ") {
					return out, errors.New("adb shell: exit status 1")
				}
				return out, err
			}
		}
		var output strings.Builder
		s.log = &output
		c := config{apk: "phone.apk", outputDir: dir, pairLinkFile: link, shots: filepath.Join(dir, "shots"), aapt2: "aapt2", mobileNetwork: true}
		if err := s.measure(c); err != nil {
			t.Fatal(err)
		}
		last := func(command string) int {
			at := -1
			for i, given := range d.commands {
				if strings.HasPrefix(given, command) {
					at = i
				}
			}
			return at
		}
		off, opened := last("shell svc wifi disable"), last("shell am start -W -a android.intent.action.VIEW")
		if cold := last("shell am start -S -W"); off < cold || off > opened {
			t.Errorf("reaches %t: the WiFi was turned off at command %d, want it after the cold start at %d and before the link at %d", reaches, off, cold, opened)
		}
		if on := last("shell svc wifi enable"); (on >= 0) == reaches {
			t.Errorf("reaches %t: the WiFi was turned on again at %d", reaches, on)
		}
		if got := strings.Count(strings.Join(d.commands, "\n"), "shell ping "); reaches && got != 1 || !reaches && got != mobileTries {
			t.Errorf("reaches %t: the computer was asked for %d times", reaches, got)
		}
		want := "the device keeps to its mobile network"
		if !reaches {
			want = "the WiFi stays"
		}
		if !strings.Contains(output.String(), want) {
			t.Errorf("reaches %t: the output does not say %q:\n%s", reaches, want, output.String())
		}
	}
}

// TestMeasurePairingWaitsForTheTelephonyOfTheDevice is a device whose telephony service is away when --mobile-network
// turns the mobile data on, as where the system had ended its process, which did not answer, and was starting it
// again: the command is given again until it works, and where it never does, the run goes on with the WiFi.
func TestMeasurePairingWaitsForTheTelephonyOfTheDevice(t *testing.T) {
	const missing = "adb shell: exit status 20: cmd: Can't find service: phone"
	for _, away := range []int{3, mobileTries} {
		dir := t.TempDir()
		link := filepath.Join(dir, "link.txt")
		if err := os.WriteFile(link, []byte("https://10.0.2.2:8443/auth/connect/tok123\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		d := &fakeDevice{
			screens: []string{confirmScreen, tabsScreen},
			logs:    []string{"", pairedLogText("10.0.2.2", "AA:BB"), pairedLogText("10.0.2.2", "AA:BB")},
		}
		s := d.session()
		adb, failed := s.adb, 0
		s.adb = func(args ...string) ([]byte, error) {
			out, err := adb(args...)
			if strings.Join(args, " ") == "shell svc data enable" && failed < away {
				failed++
				return nil, errors.New(missing)
			}
			return out, err
		}
		var output strings.Builder
		s.log = &output
		c := config{apk: "phone.apk", outputDir: dir, pairLinkFile: link, shots: filepath.Join(dir, "shots"), aapt2: "aapt2", mobileNetwork: true}
		if err := s.measure(c); err != nil {
			t.Fatalf("away %d times: %v", away, err)
		}
		count := func(command string) int {
			n := 0
			for _, given := range d.commands {
				if strings.HasPrefix(given, command) {
					n++
				}
			}
			return n
		}
		switched := away < mobileTries
		// The WiFi is turned off only once the mobile data is on, and then on again only where it was not.
		wantData, wantOff, wantOn, want := away+1, 1, 0, "the device keeps to its mobile network"
		if !switched {
			wantData, wantOff, wantOn, want = mobileTries, 0, 1, "the WiFi stays: "+missing
		}
		if data, off, on := count("shell svc data enable"), count("shell svc wifi disable"), count("shell svc wifi enable"); data != wantData || off != wantOff || on != wantOn {
			t.Errorf("away %d times: the mobile data was turned on %d times, the WiFi off %d and on %d, want %d, %d and %d", away, data, off, on, wantData, wantOff, wantOn)
		}
		if !strings.Contains(output.String(), want) {
			t.Errorf("away %d times: the output does not say %q:\n%s", away, want, output.String())
		}
	}
}

// TestMeasurePairingTriesAgainWhenTheComputerDoesNotAnswer checks the way of a person whose phone was
// not on the network yet: the dialog says that the computer did not answer, the person closes it and opens
// the link again, and the app finds the computer. The run does the same, and says that it did.
func TestMeasurePairingTriesAgainWhenTheComputerDoesNotAnswer(t *testing.T) {
	dir := t.TempDir()
	shots := filepath.Join(dir, "shots")
	link := filepath.Join(dir, "link.txt")
	if err := os.WriteFile(link, []byte("https://10.0.2.2:8443/auth/connect/tok123\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d := &fakeDevice{
		screens: []string{unreachableScreen, unreachableScreen, confirmScreen, tabsScreen},
		logs:    []string{"", pairedLogText("10.0.2.2", "AA:BB"), pairedLogText("10.0.2.2", "AA:BB")},
	}
	var output strings.Builder
	s := d.session()
	s.log = &output
	c := config{apk: "phone.apk", outputDir: dir, pairLinkFile: link, shots: shots, aapt2: "aapt2"}
	if err := s.measure(c); err != nil {
		t.Fatal(err)
	}
	if got := deepLinkCommands(d); got != 2 {
		t.Errorf("the link was opened %d times, want 2: once, and again after the computer did not answer", got)
	}
	// The button that closes the dialog, then the confirmation, then the four tabs.
	if want := []string{"864 1398", "540 1880", "135 2300", "405 2300", "675 2300", "945 2300"}; !slices.Equal(d.taps, want) {
		t.Errorf("taps = %v, want %v", d.taps, want)
	}
	if !strings.Contains(output.String(), "the computer did not answer (attempt 1 of 3)") {
		t.Errorf("the output does not say that the run tried again:\n%s", output.String())
	}
	for _, name := range []string{"confirm-unreachable-1.xml", "confirm.xml"} {
		if _, err := os.Stat(filepath.Join(shots, name)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(shots, "confirm-not-found.xml")); err == nil {
		t.Error("a run that paired kept the screen of a confirmation that was not found")
	}
}

// TestMeasurePairingTriesAgainWhereThePairingGotNoAnswer is a network that breaks as the app pairs, after the button
// that trusts the computer: the dialog says that the computer did not answer, and the run closes it and opens a link
// again.
func TestMeasurePairingTriesAgainWhereThePairingGotNoAnswer(t *testing.T) {
	dir := t.TempDir()
	shots := filepath.Join(dir, "shots")
	link := filepath.Join(dir, "link.txt")
	if err := os.WriteFile(link, []byte("https://10.0.2.2:8443/auth/connect/tok123\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d := &fakeDevice{
		screens: []string{confirmScreen, unreachableScreen, confirmScreen, tabsScreen},
		logs:    []string{"", "", pairedLogText("10.0.2.2", "AA:BB"), pairedLogText("10.0.2.2", "AA:BB")},
	}
	var output strings.Builder
	s := d.session()
	s.log = &output
	c := config{apk: "phone.apk", outputDir: dir, pairLinkFile: link, shots: shots, aapt2: "aapt2"}
	if err := s.measure(c); err != nil {
		t.Fatal(err)
	}
	if got := deepLinkCommands(d); got != 2 {
		t.Errorf("the link was opened %d times, want twice", got)
	}
	// The confirmation, the button that closes the message, the confirmation again, then the four tabs.
	if want := []string{"540 1880", "864 1398", "540 1880", "135 2300", "405 2300", "675 2300", "945 2300"}; !slices.Equal(d.taps, want) {
		t.Errorf("taps = %v, want %v", d.taps, want)
	}
	if !strings.Contains(output.String(), "the computer did not answer the pairing (attempt 1 of 3)") {
		t.Errorf("the output does not say that the run tried again:\n%s", output.String())
	}
	if _, err := os.Stat(filepath.Join(shots, "pairing-unreachable-1.xml")); err != nil {
		t.Error(err)
	}
}

// TestMeasurePairingGivesUpWhereNoPairingGetsAnAnswer checks that those retries end too, with the reason.
func TestMeasurePairingGivesUpWhereNoPairingGetsAnAnswer(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "link.txt")
	if err := os.WriteFile(link, []byte("https://10.0.2.2:8443/auth/connect/tok123\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var screens []string
	for range pairAttempts {
		screens = append(screens, confirmScreen, unreachableScreen)
	}
	d := &fakeDevice{screens: screens}
	c := config{apk: "phone.apk", outputDir: dir, pairLinkFile: link, shots: filepath.Join(dir, "shots"), aapt2: "aapt2"}
	err := d.session().measure(c)
	if err == nil || !strings.Contains(err.Error(), "did not answer the pairing in 3 attempts") {
		t.Fatalf("measure = %v, want the pairing not to have been answered in 3 attempts", err)
	}
	if got := deepLinkCommands(d); got != pairAttempts {
		t.Errorf("the link was opened %d times, want %d", got, pairAttempts)
	}
}

// TestMeasurePairingConfirmsADialogOfTheTrustThatTookThePlaceOfTheMessage checks a slow emulator, which showed
// the message that the computer did not answer when it was read, and the dialog of the trust by the time of the tap
// that closes it: the run trusts the computer there.
func TestMeasurePairingConfirmsADialogOfTheTrustThatTookThePlaceOfTheMessage(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "link.txt")
	if err := os.WriteFile(link, []byte("https://10.0.2.2:8443/auth/connect/tok123\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d := &fakeDevice{
		screens: []string{unreachableScreen, confirmScreen, confirmScreen, tabsScreen},
		logs:    []string{"", pairedLogText("10.0.2.2", "AA:BB"), pairedLogText("10.0.2.2", "AA:BB")},
	}
	c := config{apk: "phone.apk", outputDir: dir, pairLinkFile: link, shots: filepath.Join(dir, "shots"), aapt2: "aapt2"}
	if err := d.session().measure(c); err != nil {
		t.Fatal(err)
	}
	if got := deepLinkCommands(d); got != 1 {
		t.Errorf("the link was opened %d times, want once", got)
	}
	// The confirmation, then the four tabs.
	if want := []string{"540 1880", "135 2300", "405 2300", "675 2300", "945 2300"}; !slices.Equal(d.taps, want) {
		t.Errorf("taps = %v, want %v", d.taps, want)
	}
}

// TestMeasurePairingOpensTheLinkAgainWhereNoDialogCame checks a slow emulator, which took the tap that closed the
// message that the computer did not answer only after the link was opened again, where it closed the dialog of the new
// attempt: the run opens the link once more.
func TestMeasurePairingOpensTheLinkAgainWhereNoDialogCame(t *testing.T) {
	dir := t.TempDir()
	shots := filepath.Join(dir, "shots")
	link := filepath.Join(dir, "link.txt")
	if err := os.WriteFile(link, []byte("https://10.0.2.2:8443/auth/connect/tok123\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// The message, when it is awaited and when it is closed; then the page without a dialog for longer than the run
	// waits for one; then the dialog of the trust.
	screens := []string{unreachableScreen, unreachableScreen}
	for range confirmTimeout/pollInterval + 3 {
		screens = append(screens, coverScreen("This phone", ""))
	}
	d := &fakeDevice{
		screens: append(screens, confirmScreen, tabsScreen),
		logs:    []string{"", pairedLogText("10.0.2.2", "AA:BB"), pairedLogText("10.0.2.2", "AA:BB")},
	}
	var output strings.Builder
	s := d.session()
	s.log = &output
	c := config{apk: "phone.apk", outputDir: dir, pairLinkFile: link, shots: shots, aapt2: "aapt2"}
	if err := s.measure(c); err != nil {
		t.Fatal(err)
	}
	if got := deepLinkCommands(d); got != 3 {
		t.Errorf("the link was opened %d times, want 3", got)
	}
	if !strings.Contains(output.String(), "no dialog of the pairing came (attempt 2 of 3)") {
		t.Errorf("the output does not say that the run tried again:\n%s", output.String())
	}
	if _, err := os.Stat(filepath.Join(shots, "confirm-missing-2.xml")); err != nil {
		t.Error(err)
	}
}

// TestMeasurePairingGivesUpWhenTheComputerNeverAnswers checks that the retries end, with the reason and
// the evidence of every attempt, and not with a run that waits for ever.
func TestMeasurePairingGivesUpWhenTheComputerNeverAnswers(t *testing.T) {
	dir := t.TempDir()
	shots := filepath.Join(dir, "shots")
	link := filepath.Join(dir, "link.txt")
	if err := os.WriteFile(link, []byte("https://10.0.2.2:8443/auth/connect/tok123\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d := &fakeDevice{screens: []string{unreachableScreen}}
	c := config{apk: "phone.apk", outputDir: dir, pairLinkFile: link, shots: shots, aapt2: "aapt2"}
	err := d.session().measure(c)
	if err == nil || !strings.Contains(err.Error(), "did not answer in 3 attempts") || !strings.Contains(err.Error(), "i/o timeout") {
		t.Fatalf("measure = %v, want the computer not to have answered in 3 attempts, with the reason that the app gave", err)
	}
	if got := deepLinkCommands(d); got != pairAttempts {
		t.Errorf("the link was opened %d times, want %d", got, pairAttempts)
	}
	for _, name := range []string{"confirm-unreachable-1.xml", "confirm-unreachable-2.xml", "confirm-not-found.xml", "failure.png", "device-network.txt"} {
		if _, err := os.Stat(filepath.Join(shots, name)); err != nil {
			t.Errorf("the failed run left no %s: %v", name, err)
		}
	}
}

// pageScreen is a page above the bar of the tabs, as the device dumps it: a title, the elements in extra, and
// the four tabs at the bottom, each at the centre that tabsScreen gives it.
func pageScreen(title, extra string) string {
	return `<?xml version='1.0' encoding='UTF-8' standalone='yes' ?>
<hierarchy rotation="0">
  <node index="0" text="` + title + `" class="android.view.View" clickable="false" bounds="[0,0][1080,120]" />
` + extra + `
  <node index="1" text="Overview" class="android.view.View" clickable="true" bounds="[0,2200][270,2400]" />
  <node index="2" text="Projects" class="android.view.View" clickable="true" bounds="[270,2200][540,2400]" />
  <node index="3" text="Toolchain" class="android.view.View" clickable="true" bounds="[540,2200][810,2400]" />
  <node index="4" text="Settings" class="android.view.View" clickable="true" bounds="[810,2200][1080,2400]" />
</hierarchy>
`
}

// backNode is the button that goes back of a page above the tabs of the app.
const backNode = `  <node index="1" text="Back" class="android.widget.Button" clickable="true" bounds="[60,200][200,320]" />`

// coverScreen is a screen that has no bar of tabs: a page that opens above them, or a dialog.
func coverScreen(title, extra string) string {
	return `<?xml version='1.0' encoding='UTF-8' standalone='yes' ?>
<hierarchy rotation="0">
  <node index="0" text="` + title + `" class="android.view.View" clickable="false" bounds="[0,0][1080,120]" />
` + extra + `
</hierarchy>
`
}

// guideMachine is the app as the pictures of the guide go through it: the pairing page, the dialog of the trust that
// the deep link opens, the four tabs, the overview that scrolls to what is in use, whose button installs what a project
// misses, the page of an SDK that the row of the toolchain, once scrolled to, opens (and that the key of Android closes),
// whose button updates the plugin, the plugin registry that the toolchain opens, the dialog of a plugin that its button
// opens (and that Cancel closes), and the list of tasks that the button of the overview opens, once the overview is
// swiped up to it.
func guideMachine() *screenMachine {
	tabTaps := map[string]string{"135 2300": "overview", "405 2300": "projects", "675 2300": "toolchain", "945 2300": "settings"}
	with := func(extra map[string]string) map[string]string {
		out := map[string]string{}
		for k, v := range tabTaps {
			out[k] = v
		}
		for k, v := range extra {
			out[k] = v
		}
		return out
	}
	allTasks := func(top, bottom int) string {
		return fmt.Sprintf(`  <node index="9" text="All tasks" class="android.view.View" clickable="true" bounds="[800,%d][1040,%d]" />`, top, bottom)
	}
	// The overview has the button of a project that misses versions at its top, the title of what is in use under it, and
	// at its end the button of the tasks.
	install := func(top, bottom int) string {
		return fmt.Sprintf(`  <node index="6" text="Install" class="android.view.View" clickable="true" bounds="[800,%d][1040,%d]" />`, top, bottom)
	}
	inUse := func(top, bottom int) string {
		return fmt.Sprintf(`  <node index="7" text="In use" class="android.view.View" clickable="false" bounds="[40,%d][400,%d]" />`, top, bottom)
	}
	row := func(label string, top, bottom int) string {
		return fmt.Sprintf(`  <node index="8" text="%s" class="android.view.View" clickable="true" bounds="[40,%d][1040,%d]" />`, label, top, bottom)
	}
	addPlugin := `  <node index="10" text="Add plugin" class="android.view.View" clickable="true" bounds="[600,200][1000,300]" />`
	return &screenMachine{
		lag:           3,
		keyboard:      true,
		opensKeyboard: map[string]bool{"addplugin": true},
		now:           "pairing",
		screens: map[string]string{
			"pairing": coverScreen("Pair with the computer", ""),
			"confirm": confirmScreen,
			// The title of what is in use is under the screen, and the button of the tasks under the bar of the tabs, where
			// a tap would be on a tab.
			"overview": pageScreen("Overview", install(650, 750)+"\n"+inUse(2700, 2760)+"\n"+allTasks(2250, 2350)),
			// Scrolled to what is in use, the button of the project is above the screen.
			"overview-map": pageScreen("Overview", install(-1500, -1400)+"\n"+inUse(520, 580)),
			// The tap on the button of the project makes the task that installs, which the overview lists.
			"overview-installing": pageScreen("Overview", install(650, 750)+"\n"+row("Install erlang@29.1.3, Succeeded", 2500, 2650)),
			// Swiped up, the head of the overview is above the screen, and the button of the tasks is on it.
			"overview-end": pageScreen("Recent tasks", `  <node index="5" text="Overview" class="android.view.View" clickable="false" bounds="[40,-300][1040,-200]" />`+"\n"+allTasks(1850, 1950)),
			"projects":     pageScreen("Projects", ""),
			// The row of the SDK is under the screen until the page is scrolled to it.
			"toolchain":     pageScreen("Toolchain", row("nodejs", 2900, 3100)+"\n"+addPlugin),
			"toolchain-end": pageScreen("Toolchain", row("nodejs", 1000, 1200)+"\n"+addPlugin),
			"sdk":           coverScreen("nodejs", backNode+"\n"+`  <node index="9" text="Update" class="android.view.View" clickable="true" bounds="[800,300][900,400]" />`),
			"registry":      coverScreen("Plugins", backNode+"\n"+`  <node index="9" text="Add from source" class="android.view.View" clickable="true" bounds="[500,200][1000,300]" />`),
			"addplugin":     coverScreen("Add a plugin", `  <node index="9" text="Cancel" class="android.widget.Button" clickable="true" bounds="[100,1300][300,1400]" />`),
			"tasks": coverScreen("Tasks", backNode+"\n"+row("Install erlang@29.1.3, Succeeded", 300, 450)+"\n"+
				row("Update nodejs, Succeeded", 460, 610)),
			"settings": pageScreen("Settings", ""),
		},
		next: map[string]map[string]string{
			"confirm":             {"540 1880": "overview"},
			"overview":            with(map[string]string{swipe: "overview-end", scroll: "overview-map", "920 700": "overview-installing"}),
			"overview-map":        with(map[string]string{scrollDown: "overview"}),
			"overview-installing": with(map[string]string{swipe: "overview-end"}),
			"overview-end":        with(map[string]string{"920 1900": "tasks"}),
			"projects":            with(nil),
			"toolchain":           with(map[string]string{scroll: "toolchain-end", "800 250": "registry"}),
			"toolchain-end":       with(map[string]string{"540 1100": "sdk", "800 250": "registry"}),
			"registry":            {"750 250": "addplugin"},
			"settings":            with(nil),
			"addplugin":           {"200 1350": "registry"},
		},
		back: map[string]string{"confirm": "pairing", "sdk": "toolchain-end", "registry": "toolchain-end", "addplugin": "registry", "tasks": "overview-end"},
	}
}

func TestMeasurePairingTakesThePicturesOfTheGuide(t *testing.T) {
	dir := t.TempDir()
	pictures := filepath.Join(dir, "pictures")
	shots := filepath.Join(dir, "shots")
	link := filepath.Join(dir, "link.txt")
	if err := os.WriteFile(link, []byte("https://10.0.2.2:8443/auth/connect/tok123\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m := guideMachine()
	d := &fakeDevice{machine: m, logs: []string{"", pairedLogText("10.0.2.2", "AA:BB"), pairedLogText("10.0.2.2", "AA:BB")}}
	c := config{apk: "phone.apk", outputDir: dir, pairLinkFile: link, shots: shots, pictures: pictures, aapt2: "aapt2"}
	if err := d.session().measure(c); err != nil {
		t.Fatal(err)
	}

	// Every picture is of the screen and in the theme that its name says: the one of the trust is of the
	// dialog before its button is tapped, and the dark ones are dark.
	for name, want := range map[string]string{
		"android-pairing":       "screen=pairing night=false",
		"android-dark-pairing":  "screen=pairing night=true",
		"android-trust":         "screen=confirm night=false",
		"android-overview":      "screen=overview-map night=false",
		"android-projects":      "screen=projects night=false",
		"android-toolchain":     "screen=toolchain night=false",
		"android-settings":      "screen=settings night=false",
		"android-sdk":           "screen=sdk night=false",
		"android-add-plugin":    "screen=addplugin night=false",
		"android-dark-overview": "screen=overview night=true",
		"android-tasks":         "screen=tasks night=false",
	} {
		got := readText(t, filepath.Join(pictures, name+".png"))
		if !strings.Contains(got, want) {
			t.Errorf("%s is %q, want a picture of %q", name, got, want)
		}
		// The device of the test shows a keyboard when the dialog opens, and no picture shows it.
		if strings.Contains(got, "ime=true") {
			t.Errorf("%s is %q, want a picture taken without the keyboard", name, got)
		}
	}
	entries, err := os.ReadDir(pictures)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 11 {
		t.Errorf("the directory of the pictures has %d files, want the 11 of the guide", len(entries))
	}

	// The theme of the system is the light one again. The status bar is left to the system: the demo mode of Android
	// throws an exception in System UI at every `enter` and `exit` on the image of CI, and leaves what listens to it half
	// in and half out, at random, so the tool does not use it (the framing cuts the bar off).
	if m.night {
		t.Error("the run leaves the system in the dark theme")
	}
	for _, command := range d.commands {
		if strings.Contains(command, "systemui.demo") || strings.Contains(command, "sysui_demo") {
			t.Errorf("the run used the demo mode of the status bar: %q", command)
		}
	}
	// The dark theme was asked for twice (the pairing page and the overview), and each time given back.
	var themes []string
	for _, command := range d.commands {
		if strings.HasPrefix(command, "shell cmd uimode night ") {
			themes = append(themes, strings.TrimPrefix(command, "shell cmd uimode night "))
		}
	}
	if want := []string{"yes", "no", "yes", "no"}; !slices.Equal(themes, want) {
		t.Errorf("the themes were %v, want %v", themes, want)
	}
	// The pages and the dialog were opened by their elements and closed, in this order: the row, the button that
	// updates the plugin, the one that opens the registry, the one that adds a plugin, Cancel, the button that installs
	// what a project misses, and the button of the tasks of the overview, which is tapped once it is swiped above the bar
	// of the tabs.
	var steps []string
	for _, tap := range d.taps {
		switch tap {
		case "540 1100", "850 350", "800 250", "750 250", "200 1350", "920 700", "920 1900", "920 2300":
			steps = append(steps, tap)
		}
	}
	if want := []string{"540 1100", "850 350", "800 250", "750 250", "200 1350", "920 700", "920 1900"}; !slices.Equal(steps, want) {
		t.Errorf("the taps of the pictures were %v, want %v", steps, want)
	}
	// The memory of the paired session is read before the pictures scroll a page.
	read := 0
	for i, command := range d.commands {
		if strings.HasPrefix(command, "shell dumpsys meminfo") {
			read = i
		}
	}
	if scrolled := slices.IndexFunc(d.commands, isSwipe); scrolled < read {
		t.Errorf("a page was swiped at command %d, before the memory of the paired session was read at command %d", scrolled, read)
	}
	if want := []string{"sdk", "registry"}; !slices.Equal(m.backs, want) {
		t.Errorf("the key of Android went back from %v, want %v", m.backs, want)
	}
	if got := slices.Index(d.commands, swipeToTheButton); got < 0 {
		t.Error("the overview was not swiped up to the button of the tasks")
	}
	// What the pictures are of is kept as dumps beside the screenshots, and the memory is still measured.
	for _, name := range []string{"picture-android-sdk.xml", "picture-android-add-plugin.xml", "picture-android-trust.xml", "picture-android-tasks.xml"} {
		if _, err := os.Stat(filepath.Join(shots, name)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "memory-paired.txt")); err != nil {
		t.Errorf("the paired memory was not measured: %v", err)
	}
}

// TestAFailedSessionGivesTheThemeBack checks that a run that takes the pictures and fails, here for the lack of a
// confirmation, leaves the theme of the system light, as a run that succeeds does, and keeps the evidence of the failure.
func TestAFailedSessionGivesTheThemeBack(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "link.txt")
	if err := os.WriteFile(link, []byte("https://10.0.2.2:8443/auth/connect/tok123\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d := &fakeDevice{screens: []string{tabsScreen}}
	c := config{apk: "phone.apk", outputDir: dir, pairLinkFile: link, shots: filepath.Join(dir, "shots"),
		pictures: filepath.Join(dir, "pictures"), aapt2: "aapt2"}
	if err := d.session().measure(c); err == nil {
		t.Fatal("the session without a confirmation did not fail")
	}
	var themes []string
	for _, command := range d.commands {
		if strings.HasPrefix(command, "shell cmd uimode night ") {
			themes = append(themes, strings.TrimPrefix(command, "shell cmd uimode night "))
		}
	}
	if want := []string{"yes", "no"}; !slices.Equal(themes, want) {
		t.Errorf("the themes were %v, want %v", themes, want)
	}
	if _, err := os.Stat(filepath.Join(c.shots, "failure.png")); err != nil {
		t.Errorf("the failed run left no screenshot of the failure: %v", err)
	}
}

func TestMeasurePairingWithoutPicturesTakesNone(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "link.txt")
	if err := os.WriteFile(link, []byte("https://10.0.2.2:8443/auth/connect/tok123\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d := &fakeDevice{machine: guideMachine(), logs: []string{"", pairedLogText("10.0.2.2", "AA:BB"), pairedLogText("10.0.2.2", "AA:BB")}}
	c := config{apk: "phone.apk", outputDir: dir, pairLinkFile: link, shots: filepath.Join(dir, "shots"), aapt2: "aapt2"}
	if err := d.session().measure(c); err != nil {
		t.Fatal(err)
	}
	for _, command := range d.commands {
		if strings.Contains(command, "uimode") || strings.Contains(command, "systemui.demo") {
			t.Errorf("a run without pictures changed the theme or the status bar: %q", command)
		}
	}
}

func TestPicturesNeedAPairedSession(t *testing.T) {
	err := Run([]string{"--apk", "phone.apk", "--output", "out", "--pictures", "pictures"})
	if err == nil || !strings.Contains(err.Error(), "--pictures needs --pair-link-file") {
		t.Errorf("Run = %v, want the pictures to need a pairing link", err)
	}
	err = Run([]string{"--apk", "phone.apk", "--output", "out", "--check-back-after-recreation"})
	if err == nil || !strings.Contains(err.Error(), "--check-back-after-recreation needs --pair-link-file") {
		t.Errorf("--check-back-after-recreation without --pair-link-file: err = %v", err)
	}
	err = Run([]string{"--apk", "phone.apk", "--output", "out", "--check-map-tap"})
	if err == nil || !strings.Contains(err.Error(), "--check-map-tap needs --pair-link-file") {
		t.Errorf("Run = %v, want the check of the map to need a pairing link", err)
	}
}

// screenshotOf is a screenshot 100 px wide: a status bar of statusBarRows rows, grey, with a mark at the left whose
// place is the time that it says, over a page of the colour page, with a mark at the height of the line that the
// page shows.
func screenshotOf(t *testing.T, clock int, page color.Color, line int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 100, statusBarRows+200))
	for y := 0; y < statusBarRows+200; y++ {
		for x := 0; x < 100; x++ {
			if y < statusBarRows {
				img.Set(x, y, color.RGBA{200, 200, 205, 255})
			} else {
				img.Set(x, y, page)
			}
		}
	}
	for y := 40; y < 80; y++ {
		for x := 4 + 8*clock; x < 10+8*clock; x++ {
			img.Set(x, y, color.RGBA{60, 60, 60, 255})
		}
	}
	for x := 10; x < 60; x++ {
		img.Set(x, statusBarRows+20+line, color.RGBA{60, 60, 60, 255})
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestPageOf(t *testing.T) {
	light, dark := color.RGBA{250, 245, 240, 255}, color.RGBA{20, 16, 10, 255}
	// The status bar is the system's and says the time: a screen is the same screen at another minute.
	if !bytes.Equal(pageOf(screenshotOf(t, 0, light, 0)), pageOf(screenshotOf(t, 5, light, 0))) {
		t.Error("two screenshots of the same page with another time in the status bar are other pages")
	}
	if bytes.Equal(pageOf(screenshotOf(t, 0, light, 0)), pageOf(screenshotOf(t, 0, dark, 0))) {
		t.Error("a light page and a dark one are the same page")
	}
	if bytes.Equal(pageOf(screenshotOf(t, 0, light, 0)), pageOf(screenshotOf(t, 0, light, 30))) {
		t.Error("a page with a line at another height is the same page")
	}
	// A screenshot that is not a picture is all there is of it.
	if got := pageOf([]byte("not a picture")); string(got) != "not a picture" {
		t.Errorf("pageOf of what is not a picture = %q", got)
	}
	// A picture that is no higher than the status bar has no page, and that is not an error.
	flat := image.NewRGBA(image.Rect(0, 0, 4, statusBarRows-10))
	var out bytes.Buffer
	if err := png.Encode(&out, flat); err != nil {
		t.Fatal(err)
	}
	if got := pageOf(out.Bytes()); len(got) != 0 {
		t.Errorf("pageOf of a picture as high as the status bar has %d bytes, want none", len(got))
	}
}

// scriptedScreen is a session whose screenshots are the frames, one for each look, the last one for ever after. It
// counts the looks.
func scriptedScreen(frames [][]byte) (s *session, looks *int, log *strings.Builder) {
	looks, log = new(int), new(strings.Builder)
	clock := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	return &session{
		adb: func(args ...string) ([]byte, error) {
			frame := frames[min(*looks, len(frames)-1)]
			*looks++
			return frame, nil
		},
		sleep: func(wait time.Duration) { clock = clock.Add(wait) },
		now:   func() time.Time { return clock },
		log:   log,
	}, looks, log
}

// pageOfScreenshot is what the page of a screenshot is made of, which the session gives settle as the page before.
func pageOfScreenshot(screenshot []byte) []byte { return pageOf(screenshot) }

// TestTheScreenSettles checks what settle waits for: that the screen has changed from the one before the request, and
// that it has then stayed as it is for calmPolls looks in a row. Neither is enough alone: the system answers a request
// seconds late, so a screen that has not changed yet is not a screen that has settled, and one that has changed once is
// not done while it is still being drawn. The clock of the status bar goes on all the while, and is no part of it.
func TestTheScreenSettles(t *testing.T) {
	light, dark, darker := color.RGBA{250, 245, 240, 255}, color.RGBA{20, 16, 10, 255}, color.RGBA{10, 8, 4, 255}
	// The frames: the old page for longer than a calm takes (the system has not answered yet), a half drawn one that
	// stays for less than a calm takes, and the one that stays. The clock of each frame is another one.
	old := calmPolls + 2
	var frames [][]byte
	for i := range old {
		frames = append(frames, screenshotOf(t, i, light, 0))
	}
	frames = append(frames, screenshotOf(t, old, dark, 0), screenshotOf(t, old+1, dark, 0))
	for i := range calmPolls + 3 {
		frames = append(frames, screenshotOf(t, old+2+i, darker, 0))
	}
	s, looks, log := scriptedScreen(frames)
	s.settle(pageOfScreenshot(screenshotOf(t, 0, light, 0)))
	// The looks at the old page, 2 at the half drawn one, then the one that stays: 1 look that changes it and calmPolls
	// that find it unchanged.
	if want := old + 2 + 1 + calmPolls; *looks != want {
		t.Errorf("settle looked %d times, want %d: it must wait for the page that stays, and not for the clock", *looks, want)
	}
	if strings.Contains(log.String(), "warning") {
		t.Errorf("a screen that settled was reported: %s", log)
	}
}

func TestTheScreenThatNeverChangesIsGivenUpOn(t *testing.T) {
	light := color.RGBA{250, 245, 240, 255}
	s, looks, log := scriptedScreen([][]byte{screenshotOf(t, 0, light, 0)})
	s.settle(pageOfScreenshot(screenshotOf(t, 0, light, 0)))
	if want := int(calmTimeout/calmPoll) + 1; *looks != want {
		t.Errorf("settle looked %d times, want %d: one for each poll of the time that it waits", *looks, want)
	}
	if !strings.Contains(log.String(), "did not settle") || !strings.Contains(log.String(), "changed: false") {
		t.Errorf("a screen that never changed was not reported: %q", log)
	}
}

func TestTheScreenThatNeverStaysIsGivenUpOn(t *testing.T) {
	light, dark, darker := color.RGBA{250, 245, 240, 255}, color.RGBA{20, 16, 10, 255}, color.RGBA{10, 8, 4, 255}
	// A page that is drawn over and over: it changes at every look for longer than the time that settle waits.
	var frames [][]byte
	for i := range int(calmTimeout/calmPoll) + 10 {
		page := color.Color(dark)
		if i%2 == 1 {
			page = darker
		}
		frames = append(frames, screenshotOf(t, i, page, 0))
	}
	s, _, log := scriptedScreen(frames)
	s.settle(pageOfScreenshot(screenshotOf(t, 0, light, 0)))
	if !strings.Contains(log.String(), "did not settle") || !strings.Contains(log.String(), "changed: true") {
		t.Errorf("a screen that never stayed was not reported: %q", log)
	}
}

// pictureOfHome is what a picture needs of a run: the page, and the directories.
func pictureOfHome(t *testing.T, strips int) (*fakeDevice, *session, *strings.Builder, config) {
	t.Helper()
	dir := t.TempDir()
	m := guideMachine()
	m.now, m.strips = "overview", strips
	d := &fakeDevice{machine: m}
	var log strings.Builder
	s := d.session()
	s.log = &log
	return d, s, &log, config{pictures: filepath.Join(dir, "pictures"), shots: filepath.Join(dir, "shots")}
}

func screenshots(d *fakeDevice) int {
	n := 0
	for _, command := range d.commands {
		if command == "exec-out screencap -p" {
			n++
		}
	}
	return n
}

// TestAPictureIsTakenAgainWhileTheComputerDoesNotAnswer checks the strip that the app shows when its connection is lost: a
// picture of a page with it is not kept. With three dumps that have the strip, the second attempt still sees it before its
// screenshot and the third is the first that is clean: the last attempt that is allowed, and a picture.
func TestAPictureIsTakenAgainWhileTheComputerDoesNotAnswer(t *testing.T) {
	d, s, log, c := pictureOfHome(t, 3)
	if err := s.picture(c, "android-overview"); err != nil {
		t.Fatal(err)
	}
	if got := screenshots(d); got != pictureAttempts {
		t.Errorf("the picture was taken %d times, want %d", got, pictureAttempts)
	}
	if got := strings.Count(log.String(), "taking it again"); got != pictureAttempts-1 {
		t.Errorf("the log says %d times that the picture is taken again, want %d:\n%s", got, pictureAttempts-1, log)
	}
	if _, err := os.Stat(filepath.Join(c.pictures, "android-overview.png")); err != nil {
		t.Errorf("the picture was not kept: %v", err)
	}
	// What is kept beside it is the dump of the clean screen, which says what the picture is of.
	if dump := readText(t, filepath.Join(c.shots, "picture-android-overview.xml")); strings.Contains(dump, "did not answer") {
		t.Errorf("the dump that is kept has the strip:\n%s", dump)
	}
}

// TestAPictureIsTakenAgainWhenOnlyTheDumpAfterItHasTheStrip is the strip that comes while the screenshot is taken: the dump
// before it was clean, the one after it has the strip, and the screenshot is of a page that has it as well.
func TestAPictureIsTakenAgainWhenOnlyTheDumpAfterItHasTheStrip(t *testing.T) {
	d, s, _, c := pictureOfHome(t, 1)
	d.machine.clean = 1
	if err := s.picture(c, "android-overview"); err != nil {
		t.Fatal(err)
	}
	if got := screenshots(d); got != 2 {
		t.Errorf("the picture was taken %d times, want twice: the dump after the first had the strip", got)
	}
}

func TestAPictureThatKeepsShowingTheStripFails(t *testing.T) {
	d, s, _, c := pictureOfHome(t, 1000)
	err := s.picture(c, "android-overview")
	if err == nil || !strings.Contains(err.Error(), "shows that the computer did not answer") {
		t.Fatalf("picture = %v, want it to fail where the computer never answers", err)
	}
	if got := screenshots(d); got != pictureAttempts {
		t.Errorf("the picture was taken %d times, want %d and no more", got, pictureAttempts)
	}
}

// healthCard is the item of the overview whose check of the health failed as the computer did not answer, with the button
// that checks it again, as the emulator of CI showed it.
const healthCard = `  <node index="20" text="The computer did not answer. Check the network, and that vfox+ runs on the computer." class="android.view.View" clickable="false" bounds="[84,1149][652,1307]" />
  <node index="21" text="Check health" class="android.widget.Button" clickable="true" bounds="[694,1144][995,1249]" />
`

// TestAFailedCheckOfTheHealthIsNoStrip is the item of the overview that says what the strip says, without its button:
// nothing of the page moves as it goes, so no tap or swipe waits for it, as one did until its run gave up.
func TestAFailedCheckOfTheHealthIsNoStrip(t *testing.T) {
	card, err := parseScreen([]byte(pageScreen("Overview", healthCard)))
	if err != nil {
		t.Fatal(err)
	}
	if hasStrip(card) || !saysUnreachable(card) {
		t.Errorf("the failed check of the health: strip %t, unreachable %t, want no strip", hasStrip(card), saysUnreachable(card))
	}
	m := scrollMachine()
	for name, text := range m.screens {
		m.screens[name] = strings.Replace(text, "</hierarchy>", healthCard+"</hierarchy>", 1)
	}
	d := &fakeDevice{machine: m}
	if _, err := d.session().scrollTo(config{shots: t.TempDir()}, sdkRow, sdkRows); err != nil {
		t.Errorf("scrollTo under a failed check of the health: %v", err)
	}
}

// TestAPictureChecksTheHealthAgainWhereItsCheckFailed is the same item on a page that a picture is taken of: the picture
// must not show it, and it stays until it is checked again, which the run does as a person does.
func TestAPictureChecksTheHealthAgainWhereItsCheckFailed(t *testing.T) {
	m := &screenMachine{
		now:     "failed",
		screens: map[string]string{"failed": pageScreen("Overview", healthCard), "healthy": pageScreen("Overview", "")},
		next:    map[string]map[string]string{"failed": {"844 1196": "healthy"}},
	}
	d := &fakeDevice{machine: m}
	dir := t.TempDir()
	c := config{pictures: filepath.Join(dir, "pictures"), shots: filepath.Join(dir, "shots")}
	if err := d.session().picture(c, "android-overview"); err != nil {
		t.Fatal(err)
	}
	if want := []string{"844 1196"}; !slices.Equal(d.taps, want) {
		t.Errorf("taps = %v, want %v: the button that checks the health again", d.taps, want)
	}
	if dump := readText(t, filepath.Join(c.shots, "picture-android-overview.xml")); strings.Contains(dump, "did not answer") {
		t.Errorf("the dump of the picture that is kept has the failed check:\n%s", dump)
	}
}

func TestAPictureOfAScreenThatAnswersIsTakenOnce(t *testing.T) {
	d, s, _, c := pictureOfHome(t, 0)
	if err := s.picture(c, "android-overview"); err != nil {
		t.Fatal(err)
	}
	if got := screenshots(d); got != 1 {
		t.Errorf("the picture was taken %d times, want once", got)
	}
}

// TestADialogThatTheKeyboardCoversIsClosed is the dialog that adds a plugin on an emulator that shows a soft keyboard: the keyboard
// takes the first tap, which was meant for Cancel, and the key of Android that goes back closes the keyboard and not the dialog, so
// the dialog needs a second one.
func TestADialogThatTheKeyboardCoversIsClosed(t *testing.T) {
	m := guideMachine()
	m.now, m.ime = "addplugin", true
	d := &fakeDevice{machine: m}
	if err := d.session().closeDialog(); err != nil {
		t.Fatalf("closeDialog = %v, want the dialog closed", err)
	}
	if m.now != "registry" {
		t.Errorf("the screen is %q, want the registry that the dialog covered", m.now)
	}
	if got := slices.Index(d.commands, "shell input keyevent 4"); got < 0 {
		t.Error("the key of Android that goes back was not used")
	}
}

func TestADialogThatDoesNotCloseIsAnError(t *testing.T) {
	m := guideMachine()
	m.now, m.ime = "addplugin", true
	m.back = map[string]string{} // nothing goes back from here, and the keyboard takes the taps
	d := &fakeDevice{machine: m}
	err := d.session().closeDialog()
	if err == nil || !strings.Contains(err.Error(), "the dialog is still open") {
		t.Fatalf("closeDialog = %v, want the dialog that stays to be reported", err)
	}
}

// TestAPictureOfTheDialogHasNoKeyboard checks the keyboard that the emulator shows over the dialog: it is closed before the
// screenshot, and the dialog and its field are still there.
func TestAPictureOfTheDialogHasNoKeyboard(t *testing.T) {
	d, s, _, c := pictureOfHome(t, 0)
	d.machine.now, d.machine.ime = "addplugin", true
	if err := s.picture(c, "android-add-plugin"); err != nil {
		t.Fatal(err)
	}
	got := readText(t, filepath.Join(c.pictures, "android-add-plugin.png"))
	if !strings.Contains(got, "screen=addplugin") || !strings.Contains(got, "ime=false") {
		t.Errorf("the picture is %q, want the dialog without the keyboard", got)
	}
}

// TestTheDialogOfAProcessThatDoesNotAnswerIsWaitedOn is System UI that does not answer on a slow emulator: the dialog of the
// system covers the app, and the tab that the tool looks for is not on the screen. The tool taps Wait, as a person does, and
// goes on to the tab.
func TestTheDialogOfAProcessThatDoesNotAnswerIsWaitedOn(t *testing.T) {
	m := guideMachine()
	m.now, m.anr = "overview", true
	d := &fakeDevice{machine: m}
	var log strings.Builder
	s := d.session()
	s.log = &log
	if _, err := s.tapWhen(tabs[1].label, tabTimeout, "projects tab"); err != nil {
		t.Fatalf("tapWhen = %v, want the tab after the dialog was waited on", err)
	}
	if want := []string{waitTap, "405 2300"}; !slices.Equal(d.taps, want) {
		t.Errorf("the taps were %v, want %v: Wait first, then the tab", d.taps, want)
	}
	if m.now != "projects" {
		t.Errorf("the screen is %q, want the projects tab", m.now)
	}
	if !strings.Contains(log.String(), `the system says "System UI isn't responding": waiting for it`) {
		t.Errorf("the dialog that was waited on is not in the log: %q", log.String())
	}
}

// TestAKeyBackThatIsTakenIsPressedAgain is a dialog of the system that comes over the app as the tool goes back, and
// takes the key: the page above the tabs stays, and the key is pressed again once the screen has stayed for a while. A
// page that stays after openAttempts keys is an error that keeps the screen.
func TestAKeyBackThatIsTakenIsPressedAgain(t *testing.T) {
	for _, tc := range []struct {
		taken, presses int
		fails          bool
	}{
		{0, 1, false},
		{1, 2, false},
		{openAttempts, openAttempts, true},
	} {
		t.Run(fmt.Sprintf("%d taken", tc.taken), func(t *testing.T) {
			m := guideMachine()
			m.now, m.takenBacks = "sdk", tc.taken
			d := &fakeDevice{machine: m}
			shots := t.TempDir()
			err := d.session().goBack(config{shots: shots})
			if tc.fails {
				if err == nil || !strings.Contains(err.Error(), "no bar of the tabs") || !strings.Contains(err.Error(), "Update") {
					t.Fatalf("goBack = %v, want no bar of the tabs, with what the screen has", err)
				}
			} else if err != nil || m.now != "toolchain-end" {
				t.Fatalf("goBack = %v on the screen %q, want the toolchain", err, m.now)
			}
			if len(m.backs) != tc.presses {
				t.Errorf("the key back was pressed %d times, want %d", len(m.backs), tc.presses)
			}
			if _, statErr := os.Stat(filepath.Join(shots, "back-not-found.xml")); (statErr == nil) != tc.fails {
				t.Errorf("the screen that was kept: %v", statErr)
			}
		})
	}
}

// TestAPictureWhoseElementIsMissingFailsAndKeepsTheScreen is an app whose labels changed: the run fails at the first
// element of the pictures that is not there, says which one, and keeps the screen for the diagnosis.
func TestAPictureWhoseElementIsMissingFailsAndKeepsTheScreen(t *testing.T) {
	for _, missing := range []struct{ screen, label, what, dump string }{
		{"overview-map", "In use", "title of what is in use", "in-use-not-found"},
		{"toolchain-end", "nodejs", "row of the SDK", "sdk-row-not-found"},
		{"sdk", "Update", "button that updates the plugin", "sdk-update-not-found"},
		{"toolchain-end", "Add plugin", "button that opens the registry", "registry-not-found"},
		{"registry", "Add from source", "button that adds a plugin", "add-plugin-not-found"},
		{"addplugin", "Cancel", "dialog that adds a plugin", "add-plugin-dialog-not-found"},
		{"overview", "Install", "button that installs what a project misses", "install-not-found"},
		{"overview-installing", "Install erlang@29.1.3, Succeeded", "task that installs a version", "install-task-not-found"},
		{"overview-end", "All tasks", "button that lists all tasks", "all-tasks-not-found"},
		{"tasks", "Update nodejs, Succeeded", "task that updates the plugin", "update-task-not-found"},
		{"overview-map", "Toolchain", "toolchain tab", "tab-toolchain-not-found"},
	} {
		t.Run(missing.what, func(t *testing.T) {
			m := guideMachine()
			m.now = "overview"
			text := strings.ReplaceAll(m.screens[missing.screen], `text="`+missing.label+`"`, `text="Gone"`)
			if text == m.screens[missing.screen] {
				t.Fatalf("the screen %s has no %q", missing.screen, missing.label)
			}
			m.screens[missing.screen] = text
			d := &fakeDevice{machine: m}
			dir := t.TempDir()
			c := config{pictures: filepath.Join(dir, "pictures"), shots: filepath.Join(dir, "shots")}
			if err := os.MkdirAll(c.pictures, 0o755); err != nil {
				t.Fatal(err)
			}
			err := d.session().morePictures(c)
			if err == nil || !strings.Contains(err.Error(), "no "+missing.what) {
				t.Fatalf("morePictures = %v, want no %s", err, missing.what)
			}
			if _, err := os.Stat(filepath.Join(c.shots, missing.dump+".xml")); err != nil {
				t.Errorf("the screen was not kept: %v", err)
			}
		})
	}
}

// TestADialogThatOpensLateIsPicturedAndClosed is a slow emulator whose screens still show the registry after the tap that
// opens the dialog that adds a plugin: the picture is of the dialog, which is closed before the run goes on.
func TestADialogThatOpensLateIsPicturedAndClosed(t *testing.T) {
	m := guideMachine()
	m.now, m.late = "overview", map[string]int{"addplugin": 3}
	d := &fakeDevice{machine: m}
	dir := t.TempDir()
	c := config{pictures: filepath.Join(dir, "pictures"), shots: filepath.Join(dir, "shots")}
	if err := os.MkdirAll(c.pictures, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := d.session().morePictures(c); err != nil {
		t.Fatal(err)
	}
	if got := readText(t, filepath.Join(c.pictures, addPluginPicture+".png")); !strings.Contains(got, "screen=addplugin") {
		t.Errorf("the picture is %q, want the dialog", got)
	}
}

// TestATapThatOpensNothingIsMadeAgain is a tap that lands elsewhere, which happens when the emulator drops its network
// between the dump and the tap and the strip moves the page: while the screen still shows what was tapped, the tool taps
// it again, and after openAttempts taps it gives up.
func TestATapThatOpensNothingIsMadeAgain(t *testing.T) {
	for _, test := range []struct {
		lost, taps int
		err        string
	}{
		{1, 2, ""},
		{openAttempts, openAttempts, "no button that adds a plugin"},
	} {
		t.Run(fmt.Sprintf("%d lost", test.lost), func(t *testing.T) {
			m := guideMachine()
			m.now, m.lost = "overview", map[string]int{"800 250": test.lost}
			d := &fakeDevice{machine: m}
			dir := t.TempDir()
			c := config{pictures: filepath.Join(dir, "pictures"), shots: filepath.Join(dir, "shots")}
			if err := os.MkdirAll(c.pictures, 0o755); err != nil {
				t.Fatal(err)
			}
			s := d.session()
			var log strings.Builder
			s.log = &log
			err := s.morePictures(c)
			switch {
			case test.err == "" && err != nil:
				t.Fatal(err)
			case test.err != "" && (err == nil || !strings.Contains(err.Error(), test.err)):
				t.Fatalf("morePictures = %v, want %s", err, test.err)
			}
			registry := 0
			for _, tap := range d.taps {
				if tap == "800 250" {
					registry++
				}
			}
			if registry != test.taps {
				t.Errorf("the button of the registry was tapped %d times, want %d: %v", registry, test.taps, d.taps)
			}
			if !strings.Contains(log.String(), "tapping it again") {
				t.Errorf("the tap that was made again is not in the log: %q", log.String())
			}
		})
	}
}

// TestADumpOfBeforeATapDoesNotMakeItAgain is a slow emulator, as one of CI was, whose dump after the tap that opens a
// page still shows the list, and which is on the page by the time the tool has the answer. A tap made on the word of
// that dump alone would land on the button of the page where the row of the list was, which makes a version global. A
// device that answers no more after such a dump fails the run in time.
func TestADumpOfBeforeATapDoesNotMakeItAgain(t *testing.T) {
	const row = "540 1100"
	// Dumps follow a tap every pollInterval, so the sixth one is the first that begins openAgain after it.
	const lateEnough = int(openAgain/pollInterval) + 1
	for _, test := range []struct {
		name string
		slow int
		dies bool
	}{
		{name: "begun before openAgain", slow: 1},
		{name: "begun after openAgain", slow: lateEnough},
		{name: "the last one that the device answers", slow: lateEnough, dies: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			m := &screenMachine{
				now: "list",
				screens: map[string]string{
					"list": pageScreen("Toolchain", `  <node index="9" text="nodejs" class="android.view.View" clickable="true" bounds="[40,1000][1040,1200]" />`),
					"page": pageScreen("nodejs", `  <node index="8" text="Update" class="android.view.View" clickable="true" bounds="[800,300][1040,400]" />
  <node index="9" text="Use globally" class="android.view.View" clickable="true" bounds="[400,1050][800,1150]" />`),
				},
				next: map[string]map[string]string{"page": {row: "used"}},
				// The first tap has its effect only once the slow dump has been read.
				lost: map[string]int{row: 1},
			}
			d := &fakeDevice{machine: m}
			looks := 0
			m.afterDump = func() {
				if len(d.taps) != 1 || m.now != "list" {
					return
				}
				if looks++; looks == test.slow {
					d.clock = d.clock.Add(openAgain + pollInterval)
					m.now, m.dead = "page", test.dies
				}
			}
			s := d.session()
			err := s.open(config{shots: t.TempDir()}, sdkRow, updateButton)
			switch {
			case test.dies:
				if err == nil || !strings.Contains(err.Error(), "no button that updates the plugin") {
					t.Fatalf("open = %v, want the page that cannot be read to be reported", err)
				}
			case err != nil:
				t.Fatal(err)
			}
			if !slices.Equal(d.taps, []string{row}) || m.now != "page" {
				t.Errorf("the taps were %v and the screen is %s, want one tap on the row and the page", d.taps, m.now)
			}
		})
	}
}

// TestAnUpdateThatWasLostIsMadeAgain is a tap on the button that updates the plugin that does nothing, as one on a
// slow emulator of CI did: the list of tasks has no update, and the tool updates the plugin once more.
func TestAnUpdateThatWasLostIsMadeAgain(t *testing.T) {
	const update = "850 350"
	m := guideMachine()
	m.now = "overview"
	listed := m.screens["tasks"]
	m.screens["tasks"] = strings.ReplaceAll(listed, `text="Update nodejs, Succeeded"`, `text="Nothing"`)
	m.lost = map[string]int{update: 1}
	// The task that the update makes is listed once the tap arrives.
	m.tapped = func(tap string) {
		if tap == update {
			m.screens["tasks"] = listed
		}
	}
	d := &fakeDevice{machine: m}
	dir := t.TempDir()
	c := config{pictures: filepath.Join(dir, "pictures"), shots: filepath.Join(dir, "shots")}
	if err := os.MkdirAll(c.pictures, 0o755); err != nil {
		t.Fatal(err)
	}
	s := d.session()
	var log strings.Builder
	s.log = &log
	if err := s.morePictures(c); err != nil {
		t.Fatalf("morePictures: %v\n%s", err, log.String())
	}
	updates := 0
	for _, tap := range d.taps {
		if tap == update {
			updates++
		}
	}
	if updates != 2 || !strings.Contains(log.String(), "updating the plugin once more") {
		t.Errorf("the button was tapped %d times: %q", updates, log.String())
	}
	if got := readText(t, filepath.Join(c.pictures, tasksPicture+".png")); !strings.Contains(got, "screen=tasks") {
		t.Errorf("the picture of the tasks is %q", got)
	}
}

// TestAButtonThatNeverComesAboveTheBarIsAnError is a button that stays under the bar of the tabs, however often the
// page is swiped up.
func TestAButtonThatNeverComesAboveTheBarIsAnError(t *testing.T) {
	m := guideMachine()
	m.now = "overview"
	delete(m.next["overview"], swipe)
	d := &fakeDevice{machine: m}
	_, err := d.session().tapBelow(allTasksLabel, tabs[0].label, 20*time.Second, "button that lists all tasks")
	if err == nil || !strings.Contains(err.Error(), "above the bar of the tabs") {
		t.Fatalf("tapBelow = %v, want the button that never comes above the bar to be reported", err)
	}
	if len(d.taps) != 0 {
		t.Errorf("the taps were %v, want none: a tap under the bar is on a tab", d.taps)
	}
	if !slices.Contains(d.commands, swipeToTheButton) {
		t.Error("the page was not swiped up")
	}
	// Without the bar, nothing says where the screen ends.
	if _, ok := aboveBar(nil, allTasksLabel, tabs[0].label); ok {
		t.Error("an element was found on a screen without the bar of the tabs")
	}
}

// scrollMachine is a device whose toolchain shows the row of the SDK under the screen, then above it, as after a swipe
// that goes too far, and then in its rows, as the swipes lead from each screen to the next.
func scrollMachine() *screenMachine {
	row := func(top, bottom int) string {
		return pageScreen("Toolchain", fmt.Sprintf(`  <node index="9" text="nodejs" class="android.view.View" clickable="true" bounds="[40,%d][1040,%d]" />`, top, bottom))
	}
	return &screenMachine{
		now: "under",
		screens: map[string]string{
			"under": row(2900, 3100),
			"above": row(-200, 0),
			"there": row(1000, 1200),
		},
		next: map[string]map[string]string{"under": {scroll: "above"}, "above": {scrollDown: "there"}},
	}
}

// TestScrollToBringsAnElementIntoItsRows swipes up for an element under the screen, by no more than longestSwipe, and
// back down for one that went above it.
func TestScrollToBringsAnElementIntoItsRows(t *testing.T) {
	d := &fakeDevice{machine: scrollMachine()}
	found, err := d.session().scrollTo(config{shots: t.TempDir()}, sdkRow, sdkRows)
	if err != nil {
		t.Fatal(err)
	}
	if x, y := found.center(); x != 540 || y != 1100 {
		t.Errorf("the element is at %d %d, want 540 1100", x, y)
	}
	swipes := swipesOf(t, d.commands)
	// The middle of the rows is 1375: the first swipe is the longest, the second the 1475 rows that the element is above.
	if want := []string{"1800 +1200", "900 -1200"}; !slices.Equal(swipes, want) {
		t.Errorf("the swipes were %v, want %v", swipes, want)
	}
}

// TestScrollToTakesAnElementOnceItStaysInItsPlace is a page that a swipe took past its end, which springs back: the
// element is in the rows at once, and is taken, to be tapped, where two reads in a row find it. One that never stays is
// given up on.
func TestScrollToTakesAnElementOnceItStaysInItsPlace(t *testing.T) {
	row := func(top int) string {
		return pageScreen("Toolchain", fmt.Sprintf(`  <node index="9" text="nodejs" class="android.view.View" clickable="true" bounds="[40,%d][1040,%d]" />`, top, top+200))
	}
	for _, test := range []struct {
		name string
		// places are where the reads of the screen that the swipes lead to find the element, the last one again
		// once they are used up; 0 for a place of its own each time.
		places []int
		want   int
		err    string
	}{
		{"springs back", []int{1300, 1150, 1000, 1000}, 1100, ""},
		{"stays", []int{1000}, 1100, ""},
		{"never stays", []int{0}, 0, "does not stay in one place"},
	} {
		t.Run(test.name, func(t *testing.T) {
			m := scrollMachine()
			reads := 0
			place := func() int {
				at := test.places[min(reads, len(test.places)-1)]
				if at == 0 {
					at = 900 + 10*(reads%40)
				}
				return at
			}
			m.screens["there"] = row(place())
			m.afterDump = func() {
				if m.now == "there" {
					reads++
					m.screens["there"] = row(place())
				}
			}
			d := &fakeDevice{machine: m}
			found, err := d.session().scrollTo(config{shots: t.TempDir()}, sdkRow, sdkRows)
			if test.err != "" {
				if err == nil || !strings.Contains(err.Error(), test.err) {
					t.Fatalf("scrollTo = %v, want an element that %s", err, test.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, y := found.center(); y != test.want {
				t.Errorf("the element was taken at row %d, want %d", y, test.want)
			}
			if got := len(swipesOf(t, d.commands)); got != 2 {
				t.Errorf("the screen was swiped %d times, want 2: a page that springs back is not swiped", got)
			}
		})
	}
}

// TestScrollToWaitsForWhatASwipeDid is a busy app that shows the screen of before a swipe for a while after it, as the
// dumps of a loaded emulator lag: no other swipe is made on its word, which would take the page past the element.
func TestScrollToWaitsForWhatASwipeDid(t *testing.T) {
	d := &fakeDevice{machine: scrollMachine()}
	s := d.session()
	adb, before, lag := s.adb, "", 0
	s.adb = func(args ...string) ([]byte, error) {
		command := strings.Join(args, " ")
		if isSwipe(command) {
			before, lag = d.machine.screens[d.machine.now], 3
		}
		if lag > 0 && strings.HasPrefix(command, "shell cat "+screenFile) {
			lag--
			return []byte(before), nil
		}
		return adb(args...)
	}
	if _, err := s.scrollTo(config{shots: t.TempDir()}, sdkRow, sdkRows); err != nil {
		t.Fatal(err)
	}
	if got, want := swipesOf(t, d.commands), []string{"1800 +1200", "900 -1200"}; !slices.Equal(got, want) {
		t.Errorf("the swipes were %v, want %v: those of an app that draws at once", got, want)
	}
}

// TestOpenTabWaitsForThePageOfTheTab is a tap on a tab that a busy app loses, which is made again, and one that never
// shows the page, which fails the run.
func TestOpenTabWaitsForThePageOfTheTab(t *testing.T) {
	for _, test := range []struct {
		lost, taps int
		err        string
	}{
		{1, 2, ""},
		{openAttempts, openAttempts, "no page of the toolchain tab after 3 taps on it"},
	} {
		m := guideMachine()
		m.now = "overview"
		m.lost = map[string]int{"675 2300": test.lost}
		d := &fakeDevice{machine: m}
		err := d.session().openTab(config{shots: t.TempDir()}, "toolchain")
		if test.err == "" {
			if err != nil || m.now != "toolchain" {
				t.Errorf("lost %d: openTab = %v on %s, want the toolchain", test.lost, err, m.now)
			}
		} else if err == nil || !strings.Contains(err.Error(), test.err) {
			t.Errorf("lost %d: openTab = %v, want %q", test.lost, err, test.err)
		}
		if got := strings.Count(strings.Join(d.taps, "\n"), "675 2300"); got != test.taps {
			t.Errorf("lost %d: the tab was tapped %d times, want %d", test.lost, got, test.taps)
		}
	}
}

// crashedScreen is the dialog that Android shows over everything when an app crashed.
func crashedScreen(app string) string {
	return `<?xml version='1.0' encoding='UTF-8' standalone='yes' ?>
<hierarchy rotation="0">
  <node index="0" text="` + app + ` keeps stopping" class="android.widget.TextView" clickable="false" bounds="[133,1064][947,1135]" />
  <node index="1" text="App info" class="android.widget.Button" clickable="true" bounds="[70,1174][1010,1300]" />
  <node index="2" text="Close app" class="android.widget.Button" clickable="true" bounds="[70,1300][1010,1426]" />
</hierarchy>
`
}

// TestTheDialogOfAnotherAppThatCrashedIsClosed is the dialog of an app of the emulator that crashed, as Google's did
// on a starved one, over the app that is measured: its button that ends that app is tapped, and the screen read again.
// The dialog of the app that is measured stays, and fails what waits for the screen.
func TestTheDialogOfAnotherAppThatCrashedIsClosed(t *testing.T) {
	for _, app := range []string{"Google", "vfox+"} {
		d := &fakeDevice{screens: []string{crashedScreen(app), pageScreen("Overview", "")}}
		s := d.session()
		var output strings.Builder
		s.log = &output
		shot, err := s.dump()
		if err != nil {
			t.Fatal(err)
		}
		closed := app != "vfox+"
		if got := !hasLabel(shot.elements, crashedLabel); got != closed {
			t.Errorf("%s: the dialog was closed: %t, want %t", app, got, closed)
		}
		if closed && (!slices.Equal(d.taps, []string{"540 1363"}) || !strings.Contains(output.String(), `the system says "Google keeps stopping": closing it`)) {
			t.Errorf("%s: the taps were %v and the output %q", app, d.taps, output.String())
		}
		if !closed && len(d.taps) != 0 {
			t.Errorf("%s: the dialog of the app that is measured was tapped at %v", app, d.taps)
		}
	}
}

// TestInstallMissingStartsAgainOnTheOverview is a tap on the button that installs what a project misses that lands
// elsewhere, as on a node of the map under it, which opens a page above the tabs, or another tab: the overview is shown
// anew, and the button tapped again.
func TestInstallMissingStartsAgainOnTheOverview(t *testing.T) {
	for _, wrong := range []string{"project", "toolchain"} {
		t.Run(wrong, func(t *testing.T) {
			m := guideMachine()
			m.now = "overview"
			m.screens["project"] = coverScreen("payments-api", backNode)
			m.back["project"] = "overview"
			m.next["overview"]["920 700"] = wrong
			taps := 0
			m.tapped = func(at string) {
				if at == "920 700" {
					if taps++; taps == 2 {
						m.next["overview"]["920 700"] = "overview-installing"
					}
				}
			}
			d := &fakeDevice{machine: m}
			if err := d.session().installMissing(config{shots: t.TempDir()}); err != nil {
				t.Fatal(err)
			}
			if m.now != "overview-installing" || taps != 2 {
				t.Errorf("the screen is %s after %d taps on the button, want the task that installs after 2", m.now, taps)
			}
			// A page above the tabs is left by the key back; a tab, by the tab of the overview.
			if backs := slices.Contains(m.backs, "project"); backs != (wrong == "project") {
				t.Errorf("the key back was pressed on %v", m.backs)
			}
		})
	}
}

// partialDumps makes the first n dumps of the screen that the device is asked for once after is true those of a screen
// that an app drawing anew gives: some elements of a page, without the bar of the tabs or the button that goes back.
func partialDumps(s *session, n int, after func(command string) bool) {
	adb, armed := s.adb, after == nil
	s.adb = func(args ...string) ([]byte, error) {
		command := strings.Join(args, " ")
		if armed && n > 0 && strings.HasPrefix(command, "shell cat "+screenFile) {
			n--
			return []byte(coverScreen("Needs attention", "")), nil
		}
		armed = armed || after(command)
		return adb(args...)
	}
}

// TestShowOverviewGoesBackOnlyFromAPageAboveTheTabs is a screen whose dumps lack elements for a while, as one of an app
// that draws anew once did on a slow emulator of CI, whose overview was then left by the key back, which closed the
// app: the key is pressed only where the screen has the button of a page above the tabs.
func TestShowOverviewGoesBackOnlyFromAPageAboveTheTabs(t *testing.T) {
	for _, test := range []struct {
		on    string
		backs []string
	}{{"overview", nil}, {"sdk", []string{"sdk"}}} {
		t.Run(test.on, func(t *testing.T) {
			m := guideMachine()
			m.now = test.on
			d := &fakeDevice{machine: m}
			s := d.session()
			partialDumps(s, 3, nil)
			if err := s.showOverview(config{shots: t.TempDir()}); err != nil {
				t.Fatal(err)
			}
			if m.now != "overview" || !slices.Equal(m.backs, test.backs) {
				t.Errorf("the screen is %s and the key back was pressed on %v, want the overview and %v", m.now, m.backs, test.backs)
			}
		})
	}
}

// TestAKeyBackIsNotPressedAgainOnAScreenWithoutAPageAboveTheTabs is a page of a tab whose dumps lack the bar of the tabs
// for longer than a tap takes to show: the key back, which would leave the app there, is not pressed again.
func TestAKeyBackIsNotPressedAgainOnAScreenWithoutAPageAboveTheTabs(t *testing.T) {
	m := guideMachine()
	m.now = "sdk"
	d := &fakeDevice{machine: m}
	s := d.session()
	partialDumps(s, 10, func(command string) bool { return command == "shell input keyevent "+keyBack })
	if err := s.goBack(config{shots: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(m.backs, []string{"sdk"}) {
		t.Errorf("the key back was pressed on %v, want only on the page of the SDK", m.backs)
	}
}

// TestInstallMissingWaitsForTheTaskThatTheTapMakes is a busy computer and app that show the task of a tap later than a
// tap that opens a page may take: the button is not tapped again.
func TestInstallMissingWaitsForTheTaskThatTheTapMakes(t *testing.T) {
	m := guideMachine()
	m.now = "overview"
	m.late = map[string]int{"overview-installing": 8}
	d := &fakeDevice{machine: m}
	if err := d.session().installMissing(config{shots: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(strings.Join(d.taps, "\n"), "920 700"); got != 1 || m.now != "overview-installing" {
		t.Errorf("the button was tapped %d times and the screen is %s, want one tap and the task that installs", got, m.now)
	}
}

// mapMachine is guideMachine whose overview, scrolled to what is in use, has the map of it, whose project on the right
// of the front row opens its page.
func mapMachine() *screenMachine {
	m := guideMachine()
	theMap := `  <node index="11" text="Map of what is in use. Projects: 2, versions: 4, plugins: 4. The list shows the same." class="android.view.View" clickable="true" bounds="[40,600][1040,1400]" />`
	m.screens["overview-map"] = strings.Replace(m.screens["overview-map"], "</hierarchy>", theMap+"\n</hierarchy>", 1)
	m.screens["project"] = coverScreen("payments-api", backNode)
	m.next["overview-map"]["820 1200"] = "project"
	m.back["project"] = "overview-map"
	return m
}

// TestMeasurePairingTapsAProjectOnTheMap is --check-map-tap: the project that is tapped on the map opens its page, and
// the run fails where the tap opens another, as the toolchain, which the node that the keyboard is on led to. A tap
// that is lost is made again.
func TestMeasurePairingTapsAProjectOnTheMap(t *testing.T) {
	for _, test := range []struct {
		name  string
		setup func(*screenMachine)
		err   string
		says  []string
	}{
		{"opens", func(*screenMachine) {}, "", []string{"a tap on a project on the map opened its page"}},
		{"lost", func(m *screenMachine) { m.lost = map[string]int{"820 1200": 1} }, "",
			[]string{"tapping it again", "a tap on a project on the map opened its page"}},
		{"another page", func(m *screenMachine) { m.next["overview-map"]["820 1200"] = "toolchain" },
			"a tap on the project payments-api on the map did not open its page", nil},
		{"nothing", func(m *screenMachine) { delete(m.next["overview-map"], "820 1200") },
			"the map of what is in use stays after 3 taps on it", nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			m := mapMachine()
			test.setup(m)
			d, output, _, err := pairedRun(t, m, func(c *config) { c.checkMap = true })
			if test.err != "" {
				if err == nil || !strings.Contains(err.Error(), test.err) {
					t.Fatalf("measure = %v, want %q", err, test.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range test.says {
				if !strings.Contains(output, want) {
					t.Errorf("the output does not say %q:\n%s", want, output)
				}
			}
			if !slices.Contains(d.taps, "820 1200") || !slices.Contains(m.backs, "project") {
				t.Errorf("the taps were %v and the key back was pressed on %v, want the project tapped and left", d.taps, m.backs)
			}
		})
	}
}

// TestMeasurePairingGoesBackAfterAndroidMadeTheActivityAgain is --check-back-after-recreation: with the bold text of the
// accessibility, which has Android make the activity again, the new activity shows the registry of the plugins, from
// which the key back leads to the toolchain, and the run fails where it opens the pairing link once more or where the key
// takes the app out of the front, as mygo did, or where no activity is made again, which says nothing of the app. The bold
// text is turned off again either way.
func TestMeasurePairingGoesBackAfterAndroidMadeTheActivityAgain(t *testing.T) {
	for _, test := range []struct {
		name  string
		setup func(*screenMachine)
		err   string
	}{
		{"back", func(*screenMachine) {}, ""},
		{"leaves", func(m *screenMachine) {
			m.screens["launcher"] = coverScreen("At a glance", "")
			m.leavesOnBack = map[string]bool{"registry": true}
			m.back["registry"] = "launcher"
		}, "the key back, after Android made the activity again, took the app out of the front: " + launcherActivity},
		{"opens the link again", func(m *screenMachine) { m.replays = "confirm" }, "opened the pairing link once more"},
		{"not made again", func(m *screenMachine) { m.keepsActivity = true }, "no new window of the app"},
	} {
		t.Run(test.name, func(t *testing.T) {
			m := guideMachine()
			test.setup(m)
			d, output, _, err := pairedRun(t, m, func(c *config) { c.checkRecreation = true })
			var steps []string
			for _, command := range d.commands {
				switch command {
				case "shell " + boldTextOn:
					steps = append(steps, "bold")
				case "shell " + boldTextOff:
					steps = append(steps, "plain")
				case "shell input keyevent 4":
					steps = append(steps, "back")
				}
			}
			if test.err != "" {
				if err == nil || !strings.Contains(err.Error(), test.err) {
					t.Fatalf("measure = %v, want %q", err, test.err)
				}
				if len(steps) == 0 || steps[len(steps)-1] != "plain" {
					t.Errorf("the steps were %v, want the bold text turned off last", steps)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if want := []string{"bold", "back", "plain"}; !slices.Equal(steps, want) || !slices.Equal(m.backs, []string{"registry"}) {
				t.Errorf("the steps were %v and the key back was pressed on %v, want %v on the registry", steps, m.backs, want)
			}
			if !strings.Contains(output, "after Android made the activity again, the key back led from the registry of the plugins to the toolchain") {
				t.Errorf("the output does not say what the check found:\n%s", output)
			}
		})
	}
}

// TestASwipeMovesBeforeItLifts is the events of a swipe: `input swipe` can send none of the moves between the press and
// the release on a busy device, whose app then takes it for a tap where the finger lifted, and a finger that does not
// rest at the end throws the page on a busy app.
func TestASwipeMovesBeforeItLifts(t *testing.T) {
	for _, test := range []struct {
		from, distance, first, to int
	}{
		{1800, 1200, 1740, 540},
		{900, -1200, 960, 2160},
	} {
		want := fmt.Sprintf("input motionevent DOWN 540 %d; input motionevent MOVE 540 %d; ", test.from, test.first) +
			strings.Repeat(fmt.Sprintf("input motionevent MOVE 540 %d; ", test.to), 6) + fmt.Sprintf("input motionevent UP 540 %d", test.to)
		if got := swipeCommand(test.from, test.distance); got != want {
			t.Errorf("swipeCommand(%d, %d) = %q, want %q", test.from, test.distance, got, want)
		}
	}
}

// TestScrollToComesBackForAnElementThatASwipeFlungOffTheScreen is a slow emulator whose swipe flings the page and
// takes the element out of the screen, where the app gives it no size: the swipes that follow go the other way until
// the screen holds it again.
func TestScrollToComesBackForAnElementThatASwipeFlungOffTheScreen(t *testing.T) {
	row := func(top, bottom int) string {
		return pageScreen("Toolchain", fmt.Sprintf(`  <node index="9" text="nodejs" class="android.view.View" clickable="true" bounds="[40,%d][1040,%d]" />`, top, bottom))
	}
	offScreen := pageScreen("Toolchain", `  <node index="9" text="nodejs" class="android.view.View" clickable="true" bounds="[0,0][0,0]" />`)
	for _, test := range []struct {
		name         string
		first        string
		next         map[string]map[string]string
		wantedSwipes []string
	}{
		{
			name:         "above the screen",
			first:        row(2000, 2100),
			next:         map[string]map[string]string{"first": {scroll: "gone"}, "gone": {scrollDown: "farther"}, "farther": {scrollDown: "there"}},
			wantedSwipes: []string{"1800 +675", "900 -800", "900 -800"},
		},
		{
			name:         "under the screen",
			first:        row(200, 400),
			next:         map[string]map[string]string{"first": {scrollDown: "gone"}, "gone": {scroll: "there"}},
			wantedSwipes: []string{"900 -1075", "1800 +800"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			m := &screenMachine{
				now:     "first",
				screens: map[string]string{"first": test.first, "gone": offScreen, "farther": offScreen, "there": row(1000, 1200)},
				next:    test.next,
			}
			d := &fakeDevice{machine: m}
			if _, err := d.session().scrollTo(config{shots: t.TempDir()}, sdkRow, sdkRows); err != nil {
				t.Fatal(err)
			}
			swipes := swipesOf(t, d.commands)
			if !slices.Equal(swipes, test.wantedSwipes) {
				t.Errorf("the swipes were %v, want %v", swipes, test.wantedSwipes)
			}
		})
	}
}

// TestScrollToTurnsAtTheEndOfThePage is a slow emulator whose swipes fling the page past the element and back to its
// top, where the element is under the screen: once two swipes leave the top as it is, they go the other way.
func TestScrollToTurnsAtTheEndOfThePage(t *testing.T) {
	row := func(top, bottom int, extra string) string {
		return pageScreen("Toolchain", fmt.Sprintf(`  <node index="9" text="nodejs" class="android.view.View" clickable="true" bounds="[40,%d][1040,%d]" />`, top, bottom)+extra)
	}
	m := &screenMachine{
		now: "first",
		screens: map[string]string{
			"first": row(2000, 2100, ""),
			"gone":  row(0, 0, ""),
			"top":   row(0, 0, "\n"+`  <node index="10" text="Needs attention" class="android.view.View" clickable="false" bounds="[40,400][600,460]" />`),
			"there": row(1000, 1200, ""),
		},
		next: map[string]map[string]string{"first": {scroll: "gone"}, "gone": {scrollDown: "top"}, "top": {scroll: "there"}},
	}
	d := &fakeDevice{machine: m}
	if _, err := d.session().scrollTo(config{shots: t.TempDir()}, sdkRow, sdkRows); err != nil {
		t.Fatal(err)
	}
	swipes := swipesOf(t, d.commands)
	down := "900 -800"
	if want := []string{"1800 +675", down, down, down, "1800 +800"}; !slices.Equal(swipes, want) {
		t.Errorf("the swipes were %v, want %v", swipes, want)
	}
}

// TestScrollToTurnsWhereTheDumpsOfAnEndDiffer is an app too busy to answer in time, at the end of a page whose element
// is above: its dumps leave out different elements, so no two of them are alike, and the swipes turn all the same.
func TestScrollToTurnsWhereTheDumpsOfAnEndDiffer(t *testing.T) {
	d := &fakeDevice{machine: scrollMachine()}
	s := d.session()
	adb, position, dumps := s.adb, 0, 0
	s.adb = func(args ...string) ([]byte, error) {
		command := strings.Join(args, " ")
		switch {
		case isSwipe(command):
			_, distance, err := parseSwipe(command)
			if err != nil {
				return nil, err
			}
			position = min(position+distance, 0) // The page is at its end, which it cannot go past.
		case strings.HasPrefix(command, "shell cat "+screenFile):
			dumps++
			if position <= -1600 {
				return []byte(pageScreen("Toolchain", `  <node index="9" text="nodejs" class="android.view.View" clickable="true" bounds="[40,1000][1040,1200]" />`)), nil
			}
			return []byte(pageScreen("Toolchain", fmt.Sprintf(`  <node index="9" text="task %d" class="android.view.View" bounds="[40,1000][1040,1200]" />`, dumps))), nil
		}
		return adb(args...)
	}
	if _, err := s.scrollTo(config{shots: t.TempDir()}, sdkRow, sdkRows); err != nil {
		t.Fatal(err)
	}
	if got, want := swipesOf(t, d.commands), []string{"1800 +800", "1800 +800", "1800 +800", "1800 +800", "900 -800", "900 -800"}; !slices.Equal(got, want) {
		t.Errorf("the swipes were %v, want %v", got, want)
	}
}

// TestScrollToGivesUpAfterItsSwipes is an element that stays out of its rows, and one that the screen never holds: the
// screen is swiped scrollSwipes times, by unseenSwipe rows for what is not there, turning after two swipes that leave
// the screen as it is, and the screen is kept.
func TestScrollToGivesUpAfterItsSwipes(t *testing.T) {
	up, down := "1800 +800", "900 -800"
	for _, test := range []struct {
		target control
		want   []string
	}{
		{sdkRow, slices.Repeat([]string{"1800 +1200"}, scrollSwipes)},
		{inUse, []string{up, up, down, down, up, up, down, down, up, up, down, down}},
	} {
		t.Run(test.target.what, func(t *testing.T) {
			m := scrollMachine()
			m.next = nil
			d := &fakeDevice{machine: m}
			shots := t.TempDir()
			_, err := d.session().scrollTo(config{shots: shots}, test.target, sdkRows)
			if err == nil || !strings.Contains(err.Error(), "no "+test.target.what) {
				t.Fatalf("scrollTo = %v, want no %s", err, test.target.what)
			}
			swipes := swipesOf(t, d.commands)
			if !slices.Equal(swipes, test.want) {
				t.Errorf("the swipes were %v, want %v", swipes, test.want)
			}
			// The error tells where the element was before each swipe.
			if trail := map[control]string{sdkRow: "(+1200 at 3000, +1200 at 3000,", inUse: "(+800 unseen, +800 unseen,"}[test.target]; !strings.Contains(err.Error(), trail) {
				t.Errorf("scrollTo = %v, want the swipes %q", err, trail)
			}
			if _, err := os.Stat(filepath.Join(shots, test.target.name+"-not-found.xml")); err != nil {
				t.Errorf("the screen was not kept: %v", err)
			}
		})
	}
}

// TestScrollToWaitsForTheStripToGo is the strip over a page: nothing is swiped while it is there, and one that stays is
// an error.
func TestScrollToWaitsForTheStripToGo(t *testing.T) {
	for _, test := range []struct {
		strips, swipes int
		err            string
	}{
		{2, 2, ""},
		{1000, 0, "did not answer"},
	} {
		t.Run(fmt.Sprintf("%d strips", test.strips), func(t *testing.T) {
			m := scrollMachine()
			m.strips = test.strips
			d := &fakeDevice{machine: m}
			_, err := d.session().scrollTo(config{shots: t.TempDir()}, sdkRow, sdkRows)
			if test.err == "" && err != nil || test.err != "" && (err == nil || !strings.Contains(err.Error(), test.err)) {
				t.Fatalf("scrollTo = %v, want %q", err, test.err)
			}
			if got := len(swipesOf(t, d.commands)); got != test.swipes {
				t.Errorf("the screen was swiped %d times, want %d", got, test.swipes)
			}
		})
	}
}

// TestScrollToReadsAgainAScreenWithoutLabels is an app too busy to say what it shows, whose dump has the frame of its
// window alone, as that of the official pictures had after each swipe: it is read again, and not taken for a page
// without the element, which two of in a row would turn the swipes around on.
func TestScrollToReadsAgainAScreenWithoutLabels(t *testing.T) {
	d := &fakeDevice{machine: scrollMachine()}
	s := d.session()
	adb, busy := s.adb, 0
	s.adb = func(args ...string) ([]byte, error) {
		command := strings.Join(args, " ")
		if isSwipe(command) {
			busy = 3
		}
		if busy > 0 && strings.HasPrefix(command, "shell cat "+screenFile) {
			busy--
			return []byte(`<?xml version='1.0' encoding='UTF-8' standalone='yes' ?><hierarchy rotation="0">` +
				`<node index="0" text="" class="android.widget.FrameLayout" bounds="[0,0][1080,2400]" /></hierarchy>`), nil
		}
		return adb(args...)
	}
	if _, err := s.scrollTo(config{shots: t.TempDir()}, sdkRow, sdkRows); err != nil {
		t.Fatal(err)
	}
	if got := len(swipesOf(t, d.commands)); got != 2 {
		t.Errorf("the screen was swiped %d times, want 2, as an app that answers at once is", got)
	}
}

// TestScrollToWaitsOnTheDialogsOfASlowEmulator is the dialogs of processes that do not answer, one after another: no
// swipe goes to them, and the page is scrolled once they have gone. A dialog that stays is an error after
// coveredTimeout.
func TestScrollToWaitsOnTheDialogsOfASlowEmulator(t *testing.T) {
	for _, test := range []struct {
		dumps, swipes int
		err           string
	}{
		{40, 2, ""},
		{0, 0, "isn't responding"},
	} {
		t.Run(fmt.Sprintf("%d dumps", test.dumps), func(t *testing.T) {
			m := scrollMachine()
			m.anr, m.anrStays, m.anrDumps = true, true, test.dumps
			d := &fakeDevice{machine: m}
			s := d.session()
			started := s.now()
			_, err := s.scrollTo(config{shots: t.TempDir()}, sdkRow, sdkRows)
			if test.err == "" && err != nil || test.err != "" && (err == nil || !strings.Contains(err.Error(), test.err)) {
				t.Fatalf("scrollTo = %v, want %q", err, test.err)
			}
			if test.err != "" && s.now().Sub(started) < coveredTimeout {
				t.Errorf("the scroll gave up after %s, before %s", s.now().Sub(started), coveredTimeout)
			}
			if got := len(swipesOf(t, d.commands)); got != test.swipes {
				t.Errorf("the screen was swiped %d times, want %d", got, test.swipes)
			}
		})
	}
}

// TestAPictureUnderTheDialogOfAProcessIsNotKept is a dialog of the system that stays over the page while the picture
// is taken: the picture is taken again, and a dialog that stays fails the run rather than be in the guide.
func TestAPictureUnderTheDialogOfAProcessIsNotKept(t *testing.T) {
	d, s, log, c := pictureOfHome(t, 0)
	d.machine.anr, d.machine.anrStays = true, true
	err := s.picture(c, "android-overview")
	if err == nil || !strings.Contains(err.Error(), "shows the dialog of a process that does not answer") {
		t.Fatalf("picture = %v, want the dialog over it to fail it", err)
	}
	if !strings.Contains(log.String(), "taking it again") {
		t.Errorf("the picture was not taken again: %q", log.String())
	}
}

// TestScrollToSaysThatTheScreenCannotBeReadAnyMore is a device that stops answering after a swipe: the error says that
// the screen that it lists is the one from before.
func TestScrollToSaysThatTheScreenCannotBeReadAnyMore(t *testing.T) {
	d := &fakeDevice{machine: scrollMachine()}
	s := d.session()
	swiped := false
	adb := s.adb
	s.adb = func(args ...string) ([]byte, error) {
		command := strings.Join(args, " ")
		if swiped && strings.HasPrefix(command, "shell uiautomator dump ") {
			return nil, fmt.Errorf("adb shell: %w", errNoAnswer)
		}
		swiped = swiped || isSwipe(command)
		return adb(args...)
	}
	_, err := s.scrollTo(config{shots: t.TempDir()}, sdkRow, sdkRows)
	if !errors.Is(err, errNoAnswer) || !strings.Contains(err.Error(), "it cannot be read since") {
		t.Errorf("scrollTo = %v, want that the screen cannot be read since", err)
	}
}

// TestACommandOfAdbThatDoesNotEndGivesUp is a device that froze: the command fails after adbTimeout, and the network
// report of the evidence asks it no more than once.
func TestACommandOfAdbThatDoesNotEndGivesUp(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the adb of the test is a script")
	}
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "adb"), []byte("#!/bin/sh\necho \"$*\" >>\""+directory+"/asked\"\nexec sleep 60\n"), 0o700); err != nil { //nolint:gosec // The adb of the test.
		t.Fatal(err)
	}
	t.Setenv("PATH", directory+string(os.PathListSeparator)+os.Getenv("PATH"))
	timeout := adbTimeout
	adbTimeout = 200 * time.Millisecond
	t.Cleanup(func() { adbTimeout = timeout })
	started := time.Now()
	if _, err := runAdb("exec-out", "screencap", "-p"); !errors.Is(err, errNoAnswer) {
		t.Errorf("runAdb = %v, want no answer", err)
	}
	s := &session{adb: runAdb}
	report := s.networkReport("vfoxplus://pair?link=" + url.QueryEscape("https://10.0.2.2:8369/auth/connect/token"))
	if took := time.Since(started); took > 30*time.Second {
		t.Errorf("the two took %s", took)
	}
	asked, err := os.ReadFile(filepath.Join(directory, "asked")) //nolint:gosec // The file that the adb of the test writes.
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(string(asked), "\n"); got != 2 || !strings.Contains(report, "did not answer in time") {
		t.Errorf("adb was asked %d times, want 2:\n%s%s", got, asked, report)
	}
}

// TestHighestFindsTheElementAtTheTop is the button of a project above that of a finding, and elements that are scrolled
// out above the screen, or that have no size.
func TestHighestFindsTheElementAtTheTop(t *testing.T) {
	button := func(top, bottom int) element {
		return element{label: "Install", left: 800, top: top, right: 1040, bottom: bottom}
	}
	got, ok := highest([]element{button(900, 1000), {label: "Install", left: 800, top: -50, right: 800, bottom: -50},
		button(400, 500), button(-300, -200)}, installLabel)
	if want := button(-300, -200); !ok || got != want {
		t.Errorf("highest = %+v, %t, want %+v", got, ok, want)
	}
	if _, ok := highest([]element{{label: "Installed", left: 0, top: 0, right: 1, bottom: 1}}, installLabel); ok {
		t.Error("an element with another label was found")
	}
}

// TestATapOnAPageWaitsForTheStripToGo is the strip that says that the computer did not answer, over a page: it moves
// what is under it, so that a tap aimed at the screen with the strip lands elsewhere once it has gone. The tool taps the
// button on the first screen without it.
func TestATapOnAPageWaitsForTheStripToGo(t *testing.T) {
	d, s, _, c := pictureOfHome(t, 2)
	d.machine.now = "toolchain"
	if err := s.tapAndSettle(c, registryButton); err != nil {
		t.Fatal(err)
	}
	if want := []string{"800 250"}; !slices.Equal(d.taps, want) {
		t.Errorf("the taps were %v, want %v", d.taps, want)
	}
	if got := len(d.machine.seen); got != 3 {
		t.Errorf("the screen was dumped %d times, want 3: two with the strip, then one without it", got)
	}
	if d.machine.now != "registry" {
		t.Errorf("the screen is %q, want the registry", d.machine.now)
	}
}

// TestATapBelowWaitsForTheStripToGo is the strip over a page that shows the button that is looked for: it is waited on
// without a tap or a swipe.
func TestATapBelowWaitsForTheStripToGo(t *testing.T) {
	d, s, _, _ := pictureOfHome(t, 2)
	d.machine.now = "overview-end"
	if _, err := s.tapBelow(allTasksLabel, tabs[0].label, tabTimeout, "button that lists all tasks"); err != nil {
		t.Fatal(err)
	}
	if want := []string{"920 1900"}; !slices.Equal(d.taps, want) {
		t.Errorf("the taps were %v, want %v", d.taps, want)
	}
	if got := len(d.machine.seen); got != 3 {
		t.Errorf("the screen was dumped %d times, want 3: two with the strip, then one without it", got)
	}
	if slices.Contains(d.commands, swipeToTheButton) {
		t.Error("the page was swiped up while the strip was over it")
	}
}

// TestATapOnAPageThatKeepsTheStripFails is a computer that never answers: nothing is tapped, and the error says what the
// screen has.
func TestATapOnAPageThatKeepsTheStripFails(t *testing.T) {
	d, s, _, c := pictureOfHome(t, 1000)
	d.machine.now = "toolchain"
	err := s.tapAndSettle(c, registryButton)
	if err == nil || !strings.Contains(err.Error(), "did not answer") {
		t.Fatalf("tapAndSettle = %v, want the strip that stays to be reported", err)
	}
	if len(d.taps) != 0 {
		t.Errorf("the taps were %v, want none on a screen with the strip", d.taps)
	}
}

// TestADialogThatNeverGoesIsNotWaitedOnForEver is the process that never answers: the tool taps Wait a few times and then
// takes the screen as it is, which says what is on it.
func TestADialogThatNeverGoesIsNotWaitedOnForEver(t *testing.T) {
	m := guideMachine()
	m.now, m.anr, m.anrStays = "overview", true, true
	d := &fakeDevice{machine: m}
	s := d.session()
	_, err := s.tapWhen(tabs[1].label, 20*time.Second, "projects tab")
	if err == nil || !strings.Contains(err.Error(), "isn't responding") {
		t.Fatalf("tapWhen = %v, want the dialog that stays to be what the screen has", err)
	}
	for _, tap := range d.taps {
		if tap != waitTap {
			t.Errorf("a tap of %q went to a screen that is covered by the dialog", tap)
		}
	}
	if len(d.taps) == 0 {
		t.Error("Wait was never tapped")
	}
}

// pairedRun runs the paired session of a device, with the checks that set turns on, and returns the device, the output of the
// tool, the directory of its screenshots, and the error of the run.
func pairedRun(t *testing.T, m *screenMachine, set func(*config)) (*fakeDevice, string, string, error) {
	t.Helper()
	dir := t.TempDir()
	shots := filepath.Join(dir, "shots")
	link := filepath.Join(dir, "link.txt")
	if err := os.WriteFile(link, []byte("https://10.0.2.2:8443/auth/connect/tok123\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d := &fakeDevice{machine: m, logs: []string{"", pairedLogText("10.0.2.2", "AA:BB"), pairedLogText("10.0.2.2", "AA:BB")}}
	var output strings.Builder
	s := d.session()
	s.log = &output
	c := config{apk: "phone.apk", outputDir: dir, pairLinkFile: link, shots: shots, aapt2: "aapt2"}
	set(&c)
	err := s.measure(c)
	return d, output.String(), shots, err
}

// backRun is pairedRun with the key back checked.
func backRun(t *testing.T, m *screenMachine) (*fakeDevice, string, string, error) {
	t.Helper()
	return pairedRun(t, m, func(c *config) { c.checkBack = true })
}

// TestTheKeyBackWithTheDialogOfThePairingOpenLeavesTheAppInFront is the check that the app does not leave with a dialog
// (egoist/mygo#2088, fixed in 0.11.0): the key goes back with the dialog of the trust open, the dialog closes, and the app
// is in front still. The pairing then opens the link again, as it does after a dialog that was closed, and goes on.
func TestTheKeyBackWithTheDialogOfThePairingOpenLeavesTheAppInFront(t *testing.T) {
	m := guideMachine()
	d, output, _, err := backRun(t, m)
	if err != nil {
		t.Fatal(err)
	}
	// The key was pressed with the dialog open, and once.
	if want := []string{"confirm"}; !slices.Equal(m.backs, want) {
		t.Errorf("the key back was pressed with %v shown, want %v: the dialog open", m.backs, want)
	}
	// The link, the key, the link again; the check taps nothing, so the taps are those of a pairing without it.
	var steps []string
	for _, command := range d.commands {
		switch {
		case strings.Contains(command, "android.intent.action.VIEW"):
			steps = append(steps, "link")
		case command == "shell input keyevent 4":
			steps = append(steps, "back")
		}
	}
	if want := []string{"link", "back", "link"}; !slices.Equal(steps, want) {
		t.Errorf("the steps were %v, want %v", steps, want)
	}
	if want := []string{"540 1880", "135 2300", "405 2300", "675 2300", "945 2300"}; !slices.Equal(d.taps, want) {
		t.Errorf("taps = %v, want %v", d.taps, want)
	}
	if !strings.Contains(output, "the key back closed the dialog of the pairing, and the app stayed in front") {
		t.Errorf("the output does not say what the check found:\n%s", output)
	}
	if m.front != "" {
		t.Errorf("the run ends with %q in front", m.front)
	}
}

// TestAKeyBackThatTakesTheAppOutOfTheFrontFailsTheRun is the app as it was with 0.10.0 of mygo: the dialog closes and the
// app goes to the launcher with it. The run fails, says which activity is in front, keeps the screen, and does not try the pairing.
func TestAKeyBackThatTakesTheAppOutOfTheFrontFailsTheRun(t *testing.T) {
	m := guideMachine()
	m.leavesOnBack = map[string]bool{"confirm": true}
	d, _, shots, err := backRun(t, m)
	if err == nil || !strings.Contains(err.Error(), "took the app out of the front") || !strings.Contains(err.Error(), launcherActivity) {
		t.Fatalf("measure = %v, want the key back to have taken the app out of the front, with the launcher named", err)
	}
	if _, statErr := os.Stat(filepath.Join(shots, "failure.png")); statErr != nil {
		t.Errorf("the failed run left no screen: %v", statErr)
	}
	if slices.Contains(d.taps, "540 1880") {
		t.Error("the pairing was tried after the app had left")
	}
}

// TestADialogThatTheKeyBackLeavesOpenFailsTheRun is the app that stays in front and keeps its dialog: a person who goes back
// is left with the dialog, so the run fails with what is on the screen.
func TestADialogThatTheKeyBackLeavesOpenFailsTheRun(t *testing.T) {
	m := guideMachine()
	delete(m.back, "confirm")
	_, _, _, err := backRun(t, m)
	if err == nil || !strings.Contains(err.Error(), "still open after the key back") || !strings.Contains(err.Error(), "Trust and pair") {
		t.Fatalf("measure = %v, want the dialog to be still open after the key back, with what the screen has", err)
	}
}

// TestTheKeyBackIsPressedOnlyWhenAskedFor is the session as it was: with no --check-back-key, no key is pressed before
// the pairing, and the activity in front is not read.
func TestTheKeyBackIsPressedOnlyWhenAskedFor(t *testing.T) {
	m := guideMachine()
	dir := t.TempDir()
	link := filepath.Join(dir, "link.txt")
	if err := os.WriteFile(link, []byte("https://10.0.2.2:8443/auth/connect/tok123\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d := &fakeDevice{machine: m, logs: []string{"", pairedLogText("10.0.2.2", "AA:BB"), pairedLogText("10.0.2.2", "AA:BB")}}
	c := config{apk: "phone.apk", outputDir: dir, pairLinkFile: link, shots: filepath.Join(dir, "shots"), aapt2: "aapt2"}
	if err := d.session().measure(c); err != nil {
		t.Fatal(err)
	}
	if len(m.backs) != 0 {
		t.Errorf("the key back was pressed with %v shown, without being asked for", m.backs)
	}
	if slices.Contains(d.commands, "shell dumpsys activity activities") {
		t.Error("the activity in front was read without the check being asked for")
	}
	if slices.Contains(d.commands, "shell dumpsys input_method") {
		t.Error("the input method service was asked without the check of the input type being asked for")
	}
	if slices.Contains(d.taps, linkFieldTap) {
		t.Error("the field of the pairing link was tapped without the check of the input type being asked for")
	}
}

// TestACheckOfTheKeyBackWithoutADialogIsAnError is a screen that has no dialog of the pairing when the link is opened: the
// run says so, and not that the key back did something.
func TestACheckOfTheKeyBackWithoutADialogIsAnError(t *testing.T) {
	m := guideMachine()
	m.screens["confirm"] = coverScreen("Pair with the computer", "")
	_, _, _, err := backRun(t, m)
	if err == nil || !strings.Contains(err.Error(), "no dialog of the pairing") {
		t.Fatalf("measure = %v, want no dialog of the pairing to have been found", err)
	}
	if len(m.backs) != 0 {
		t.Errorf("the key back was pressed with %v shown, with no dialog to go back from", m.backs)
	}
}

func TestTheActivityInFrontIsRead(t *testing.T) {
	for _, tc := range []struct{ name, report, want string }{
		{"the report of API 29 and later", "  topResumedActivity=ActivityRecord{203859552 u0 dev.vfox.vfoxplus/dev.mygo.MyGoActivity t27}\n", appActivity},
		{"the report before it", "  mResumedActivity: ActivityRecord{1a2b3c u0 com.android.launcher3/.Launcher t2}\n", "com.android.launcher3/.Launcher"},
		{"the launcher", "  ResumedActivity: ActivityRecord{226493392 u0 " + launcherActivity + " t2}\n", launcherActivity},
	} {
		s := &session{adb: func(args ...string) ([]byte, error) { return []byte(tc.report), nil }}
		got, err := s.front()
		if err != nil || got != tc.want {
			t.Errorf("%s: front = %q, %v, want %q", tc.name, got, err, tc.want)
		}
	}
	s := &session{adb: func(args ...string) ([]byte, error) { return []byte("nothing is resumed\n"), nil }}
	if got, err := s.front(); err == nil {
		t.Errorf("a report without an activity in front gave %q", got)
	}
}

// linkFieldNode is the label of the field of the pairing link, as the device dumps it: not clickable, over the line of the field, which
// a tap on it focuses. linkFieldTap is the middle of it.
const (
	linkFieldNode = `  <node index="3" text="Pairing link" class="android.view.View" clickable="false" bounds="[178,537][995,600]" />`
	linkFieldTap  = "586 568"
)

// inputMachine is the device of the guide with the field of the pairing link on the pairing page: a tap on it focuses it, which brings
// the soft keyboard up, and the input method service reports inputType (in hex) for the field in focus.
func inputMachine(inputType string) *screenMachine {
	m := guideMachine()
	page := coverScreen("Pair with the computer", linkFieldNode)
	m.screens["pairing"] = page
	m.screens["pairing-field"] = page
	m.next["pairing"] = map[string]string{linkFieldTap: "pairing-field"}
	m.opensKeyboard["pairing-field"] = true
	m.inputTypes = map[string]string{"pairing-field": inputType}
	return m
}

func inputRun(t *testing.T, m *screenMachine) (*fakeDevice, string, string, error) {
	t.Helper()
	return pairedRun(t, m, func(c *config) { c.checkInputType = true })
}

// TestTheFieldOfThePairingLinkAsksTheKeyboardForAddresses is the field as it is now: text of the keyboard of addresses (0x10), no
// capitalization, and suggestions off (0x80000). The field is tapped, its input type read, and the keyboard that came up closed
// again, and the pairing goes on from there.
func TestTheFieldOfThePairingLinkAsksTheKeyboardForAddresses(t *testing.T) {
	m := inputMachine("80011")
	d, output, _, err := inputRun(t, m)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{linkFieldTap, "540 1880", "135 2300", "405 2300", "675 2300", "945 2300"}; !slices.Equal(d.taps, want) {
		t.Errorf("taps = %v, want %v: the field first, then the pairing", d.taps, want)
	}
	if !strings.Contains(output, "asks for the keyboard of addresses, with no capitalization and no corrections (input type 0x80011)") {
		t.Errorf("the output does not say what the check found:\n%s", output)
	}
	if m.ime {
		t.Error("the keyboard that the focus brought up is still shown")
	}
	// The key that closes the keyboard is pressed once, with the keyboard up, so that the key went to the keyboard and not to the
	// screen: a key back with no keyboard to close could take the app out of the front.
	if got := strings.Count(strings.Join(d.commands, "\n"), "shell input keyevent 4"); got != 1 {
		t.Errorf("the key back was pressed %d times, want once", got)
	}
	if len(m.backs) != 0 {
		t.Errorf("the key back reached the screens %v, want only the keyboard", m.backs)
	}
}

// TestAFieldThatAsksTheKeyboardForTheWrongThingFailsTheRun is the field as it was, and the other ways it can ask wrong: each says what
// was asked, and does not go on to the pairing.
func TestAFieldThatAsksTheKeyboardForTheWrongThingFailsTheRun(t *testing.T) {
	for _, tc := range []struct{ name, inputType, want string }{
		{"the plain field of Android: sentences and corrections", "c001", "does not ask for the keyboard of addresses"},
		{"the keyboard of addresses that capitalizes sentences", "84011", "capitalize"},
		{"the keyboard of addresses that capitalizes words", "82011", "capitalize"},
		{"the keyboard of addresses that capitalizes characters", "81011", "capitalize"},
		{"the keyboard of addresses with the corrections on", "8011", "corrections"},
		{"the keyboard of addresses that does not turn suggestions off", "11", "corrections"},
		{"a field of numbers", "2", "not a text field"},
		{"no field in focus", "0", "reports no field in focus"},
		{"a number of more than 32 bits, which is no input type", "1ffffffff", "32 bits"},
	} {
		m := inputMachine(tc.inputType)
		d, _, _, err := inputRun(t, m)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: measure = %v, want an error with %q", tc.name, err, tc.want)
			continue
		}
		if slices.Contains(d.taps, "540 1880") {
			t.Errorf("%s: the pairing was tried after the field was refused", tc.name)
		}
	}
}

// TestTheKeyboardIsClosedAfterAFieldThatAsksWrong is the failure that leaves a keyboard on the screen: it is closed before the
// run ends, as it is after a field that passes, so that the evidence of the failure is not the keyboard.
func TestTheKeyboardIsClosedAfterAFieldThatAsksWrong(t *testing.T) {
	m := inputMachine("c001")
	if _, _, _, err := inputRun(t, m); err == nil {
		t.Fatal("a field of the wrong input type passed")
	}
	if m.ime {
		t.Error("the keyboard is still shown after the failure")
	}
}

// TestACheckOfTheInputTypeNeedsTheFieldOnTheScreen is a pairing page without the field: the run says so.
func TestACheckOfTheInputTypeNeedsTheFieldOnTheScreen(t *testing.T) {
	m := inputMachine("80011")
	m.screens["pairing"] = coverScreen("Pair with the computer", "")
	_, _, _, err := inputRun(t, m)
	if err == nil || !strings.Contains(err.Error(), "no field of the pairing link") {
		t.Fatalf("measure = %v, want no field of the pairing link", err)
	}
}

// TestTheInputTypeIsReadFromTheFieldInFocus is the report of the service as the device writes it: other clients come before the field in
// focus, with no input type, and the field's is on the line after curEditorInfo.
func TestTheInputTypeIsReadFromTheFieldInFocus(t *testing.T) {
	report := "      inputType=0x0 imeOptions=0x0 fieldId=0x0 fieldName=null actionId=0 actionLabel=null\n" +
		"    mCurAttribute:\n      inputType=0x20001 imeOptions=0x0\n" +
		"      curEditorInfo:\n        inputType=0x80011 imeOptions=0x2000006 privateImeOptions=null\n"
	match := editorInputType.FindStringSubmatch(report)
	if match == nil || match[1] != "80011" {
		t.Fatalf("the input type of the field in focus is %v, want 80011", match)
	}
	if editorInputType.MatchString("      inputType=0x80011 imeOptions=0x0\n") {
		t.Error("an input type that is not the field in focus's was read")
	}
}
