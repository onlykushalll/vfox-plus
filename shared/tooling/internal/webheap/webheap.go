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

// Package webheap implements `vfxtool webheap`: it drives the web interface (/app, which the
// gateway serves) with the Chrome DevTools Protocol and writes the JavaScript heap at two points:
// `webheap (app)` after the versions in use of the overview settle, and
// `webheap (app-settled)` after idling on the open page, which catches leaks in
// the live event stream. It also takes the screenshots of the web interface for
// the documentation. CI does not track the heap numbers; they are for local
// diagnosis while the screenshots are for the docs.
//
// The caller starts the gateway (the program of mygo/cmd/vfox-plus-gateway) and passes its pairing
// link. A gateway that is paired with no application yet gets the pairing link of the application
// too: the tool pastes it on the page of the gateway, as a person does. The tool only drives one
// throw-away browser profile. The heap numbers describe only the web client in front of a human,
// never the browser process around it. The tool needs nothing but a Chrome that speaks the DevTools
// Protocol, which it starts and drives with chromedp.
package webheap

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/chromedp/cdproto/browser"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"

	"github.com/version-fox/vfox-plus/shared/tooling/internal/chrome"
)

const usage = "Usage: webheap -server URL -pairing URL [-application URL] -output FILE [-settle SECONDS] [-idle SECONDS] [-timeout SECONDS] [-screenshot FILE [-audit FILE]] [-lang en|zh] [-window WIDTH,HEIGHT] [-tab NAME | -scene NAME] [-dark] [-chrome PATH]"

// auditScript is the census of a screen: what a person reads, and what could not be read.
//
//go:embed audit.js
var auditScript string

var windowSize = regexp.MustCompile(`^([0-9]{2,5}),([0-9]{2,5})$`)

// tabs are the pages that -tab can open, by the names of their addresses: the
// four destinations of the navigation, the registry of the plugins and the list
// of the tasks.
var tabs = []string{"overview", "projects", "toolchain", "registry", "tasks", "settings"}

// The expressions that run in the page.
const (
	// overviewReady is true once the overview, which the app opens with, shows the
	// versions in use: their map, or their list with no spinner in its place.
	overviewReady = `(() => { if (document.querySelector("vfox-atlas")) return true; const list = document.querySelector("#inUseList"); return !!list && list.children.length > 0 && !list.querySelector(".loader"); })()`
	domNodes      = `document.querySelectorAll("*").length`
)

// options is the command line.
type options struct {
	server      string
	pairing     string
	application string
	output      string
	screenshot  string
	audit       string
	lang        string
	tab         string
	scene       string
	chrome      string
	width       int
	height      int
	settle      time.Duration
	idle        time.Duration
	timeout     time.Duration
	dark        bool
}

// seconds converts a number of seconds of a flag.
func seconds(name string, value float64, zeroAllowed bool) (time.Duration, error) {
	if math.IsNaN(value) || value < 0 || value > 1e7 || (value == 0 && !zeroAllowed) {
		return 0, fmt.Errorf("bad -%s", name)
	}
	return time.Duration(value * float64(time.Second)), nil
}

func parseOptions(args []string) (options, error) {
	var o options
	flags := flag.NewFlagSet("webheap", flag.ContinueOnError)
	flags.StringVar(&o.server, "server", "", "base `URL` of the running gateway, like https://localhost:8080")
	flags.StringVar(&o.pairing, "pairing", "", "the one-time pairing `URL` that the gateway printed")
	flags.StringVar(&o.application, "application", "", "the pairing `URL` of the application (a link for this computer, from the end-to-end build), pasted on the page of the gateway when the gateway is not paired with it yet")
	flags.StringVar(&o.output, "output", "", "`file` that gets the two webheap lines")
	flags.StringVar(&o.screenshot, "screenshot", "", "also write a PNG screenshot of the settled page to this `file`")
	flags.StringVar(&o.audit, "audit", "", "also write the census of that page, in JSON, to this `file`: the words, the sentences, the contrast, the repeated buttons and icons, the sizes (with a -screenshot)")
	flags.StringVar(&o.lang, "lang", "", "pin the interface language to `en|zh`")
	flags.StringVar(&o.tab, "tab", "", "open this page before the screenshot: "+strings.Join(tabs, ", "))
	flags.StringVar(&o.scene, "scene", "", "play this scene before the screenshot, which opens a dialog, a tab of a plugin or the connections of the settings: "+strings.Join(sceneNames(), ", "))
	flags.StringVar(&o.chrome, "chrome", "", "Chrome `executable` (default: $CHROME_BIN, then google-chrome, chromium, chromium-browser)")
	window := flags.String("window", "1280,800", "browser window `WIDTH,HEIGHT`")
	settle := flags.Float64("settle", 5, "`seconds` to settle after the overview loads, before the first measurement")
	idle := flags.Float64("idle", 20, "`seconds` to idle on the open page before the second measurement")
	timeout := flags.Float64("timeout", 180, "`seconds` that the whole run may take")
	flags.BoolVar(&o.dark, "dark", false, "emulate the dark colour scheme for the screenshot")
	if err := flags.Parse(args); err != nil {
		return o, err
	}
	if flags.NArg() != 0 {
		return o, fmt.Errorf("unexpected argument %q\n%s", flags.Arg(0), usage)
	}
	if o.server == "" || o.pairing == "" || o.output == "" {
		return o, errors.New(usage)
	}
	var err error
	if o.settle, err = seconds("settle", *settle, true); err != nil {
		return o, err
	}
	if o.idle, err = seconds("idle", *idle, true); err != nil {
		return o, err
	}
	if o.timeout, err = seconds("timeout", *timeout, false); err != nil {
		return o, err
	}
	match := windowSize.FindStringSubmatch(*window)
	if match == nil {
		return o, errors.New("bad -window (want WIDTH,HEIGHT)")
	}
	o.width, _ = strconv.Atoi(match[1])
	o.height, _ = strconv.Atoi(match[2])
	if o.lang != "" && o.lang != "en" && o.lang != "zh" {
		return o, errors.New("bad -lang (want en or zh)")
	}
	if o.tab != "" && !contains(tabs, o.tab) {
		return o, fmt.Errorf("bad -tab (want one of %s)", strings.Join(tabs, ", "))
	}
	if o.audit != "" && o.screenshot == "" {
		return o, errors.New("an -audit goes with a -screenshot")
	}
	if o.scene != "" {
		if _, known := scenes[o.scene]; !known {
			return o, fmt.Errorf("bad -scene (want one of %s)", strings.Join(sceneNames(), ", "))
		}
		if o.tab != "" || o.screenshot == "" {
			return o, errors.New("a -scene goes with a -screenshot, and instead of a -tab")
		}
	}
	return o, nil
}

func contains(list []string, item string) bool {
	for _, entry := range list {
		if entry == item {
			return true
		}
	}
	return false
}

// measurement is what a run found, and the line that it prints.
type measurement struct {
	Browser  string `json:"chrome"`
	DOMNodes int    `json:"domNodes"`
	Heap     int64  `json:"heapUsedBytes"`
	Settled  int64  `json:"heapSettledBytes"`
}

// formatLines is the content of the output file: the two heap lines, for
// local diagnosis next to a screenshot. CI does not track them.
func formatLines(heap, settled int64) string {
	return fmt.Sprintf("webheap (app): %d bytes\nwebheap (app-settled): %d bytes\n", heap, settled)
}

// Run implements `webheap`. The flags:
//
//	-server URL        base URL of the running gateway
//	-pairing URL       the one-time pairing link it printed
//	-application URL   the pairing link of the application, pasted on the gateway's page when it is not paired yet
//	-output FILE       gets `webheap (app): N bytes` and `webheap (app-settled): N bytes`
//	-settle SECONDS    settle time after the overview loads (default 5)
//	-idle SECONDS      idle time on the open page before the second reading (default 20)
//	-timeout SECONDS   time that the whole run may take (default 180)
//	-screenshot FILE   also write a PNG of the settled page
//	-audit FILE        and the census of that page, in JSON (audit.js)
//	-lang en|zh        pin the interface language (default: the browser's)
//	-window W,H        browser window (default 1280,800)
//	-tab NAME          open overview, projects, toolchain, registry, tasks or settings before the screenshot
//	-scene NAME        or play a scene: the details of a plugin, a dialog (see scenes.go)
//	-dark              emulate the dark colour scheme for the screenshot
//	-chrome PATH       Chrome executable (default: $CHROME_BIN, then PATH)
func Run(args []string) error {
	return run(args, os.Stdout)
}

// run is Run with the place for the summary line.
func run(args []string, stdout io.Writer) error {
	o, err := parseOptions(args)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()
	found, err := measure(ctx, o)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(o.output), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(o.output, []byte(formatLines(found.Heap, found.Settled)), 0o644); err != nil {
		return err
	}
	return json.NewEncoder(stdout).Encode(found)
}

// median is the middle one of the sorted samples.
func median(samples []int64) int64 {
	sorted := append([]int64(nil), samples...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	return sorted[len(sorted)/2]
}

// sleep waits for d, or fails when the run has run out of time.
func sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// session is the page that is driven: the context of a tab of chromedp.
type session struct {
	page context.Context
}

// evaluate runs a JavaScript expression in the page and decodes its value into T.
func evaluate[T any](s *session, expression string) (T, error) {
	return chromedp.Run(s.page, chromedp.Evaluate[T](expression))
}

// open navigates to address and waits for the page to load. It then checks
// where the browser ended up, which is landing, or address when that is empty: a
// gateway that redirects /app to its own page (the pairing link did not work)
// would otherwise show as a long wait for an overview that never comes.
func (s *session) open(address, label, landing string) error {
	if err := chromedp.Do(s.page, chromedp.Navigate(address)); err != nil {
		return fmt.Errorf("cannot open %s: %w", label, err)
	}
	href, err := chromedp.Run(s.page, chromedp.Location())
	if err != nil {
		return fmt.Errorf("reading the address of %s: %w", label, err)
	}
	if landing == "" {
		landing = address
	}
	if !strings.HasPrefix(href, landing) {
		return fmt.Errorf("%s did not open: the browser ended up on %s (was the pairing link used before?)", label, href)
	}
	return nil
}

// pairApplication pastes the pairing link of the application on the page of the gateway, and presses the button that
// pairs the gateway with it, as a person does. The gateway then takes the browser to its interface, or the page says
// what went wrong.
func (s *session) pairApplication(ctx context.Context, link string) error {
	paste := fmt.Sprintf(`(() => { const field = document.getElementById("link"); if (!field) return false; field.value = %q; return true; })()`, link)
	if pasted, err := evaluate[bool](s, paste); err != nil || !pasted {
		return fmt.Errorf("the page of the gateway has no field for the link of the application (is the gateway paired already?): %v", err)
	}
	if _, err := evaluate[chromedp.Void](s, `document.querySelector('form[action="/gateway/connect"] button').click()`); err != nil {
		return fmt.Errorf("pairing the gateway with the application: %w", err)
	}
	if err := s.waitFor(ctx, `location.pathname === "/app" || !!document.querySelector('[role="alert"]')`, "the gateway to pair with the application"); err != nil {
		return err
	}
	reason, err := evaluate[string](s, `(() => {
		if (location.pathname === "/app") return "";
		const alert = document.querySelector('[role="alert"]');
		return alert ? alert.innerText : "the page of the gateway did not open the interface";
	})()`)
	if err != nil {
		return err
	}
	if reason != "" {
		return fmt.Errorf("the gateway is not paired with the application: %s", reason)
	}
	return nil
}

// waitFor polls a JavaScript expression until it is true. An evaluation that
// fails, as one does while the page is still loading, is tried again.
func (s *session) waitFor(ctx context.Context, expression, label string) error {
	for {
		if ready, err := evaluate[bool](s, expression); err == nil && ready {
			return nil
		}
		if err := sleep(ctx, 500*time.Millisecond); err != nil {
			return fmt.Errorf("timed out waiting for %s", label)
		}
	}
}

// heap reads the used JavaScript heap three times and takes the median.
func (s *session) heap() (int64, error) {
	samples := make([]int64, 3)
	for i := range samples {
		usage, err := chromedp.Call(s.page, runtime.GetHeapUsage, cdp.Empty{})
		if err != nil {
			return 0, err
		}
		samples[i] = int64(math.Round(usage.UsedSize))
	}
	return median(samples), nil
}

// emulateDark makes the colour scheme dark before the page is opened, so that the page is dark from its first frame.
// Turned dark once it is open, every colour of the page runs a transition from the light one, which headless Chrome,
// with no frame to draw, does not carry on: a screenshot caught the cards of the home page half way, still light, with
// the light text of the dark scheme on them.
func (s *session) emulateDark() error {
	dark := emulation.SetEmulatedMediaParams{Features: []*emulation.MediaFeature{{Name: "prefers-color-scheme", Value: "dark"}}}
	_, err := chromedp.Call(s.page, emulation.SetEmulatedMedia, dark)
	return err
}

// capture writes a PNG of the page, on the page or in the scene that the options name.
func (s *session) capture(ctx context.Context, o options) error {
	if o.tab != "" {
		// By its address: the registry and the tasks have no destination in the navigation.
		address := fmt.Sprintf(`location.hash = "#/%s"`, o.tab)
		if _, err := evaluate[chromedp.Void](s, address); err != nil {
			return err
		}
		if err := sleep(ctx, 1200*time.Millisecond); err != nil {
			return err
		}
	}
	if o.scene != "" {
		if err := s.play(ctx, o.scene); err != nil {
			return err
		}
		if err := sleep(ctx, 900*time.Millisecond); err != nil {
			return err
		}
	}
	if o.audit != "" {
		census, err := evaluate[string](s, auditScript)
		if err != nil {
			return fmt.Errorf("taking the census: %w", err)
		}
		if err := os.MkdirAll(filepath.Dir(o.audit), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(o.audit, []byte(census+"\n"), 0o644); err != nil {
			return err
		}
	}
	image, err := chromedp.Run(s.page, chromedp.CaptureScreenshot())
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(o.screenshot), 0o755); err != nil {
		return err
	}
	return os.WriteFile(o.screenshot, image, 0o644)
}

// measure runs the whole measurement in one browser.
func measure(ctx context.Context, o options) (measurement, error) {
	var found measurement
	binary, err := chrome.Find(o.chrome)
	if err != nil {
		return found, err
	}
	// The gateway serves a certificate that nobody signed, which the person trusts by its fingerprint. The throw-away
	// browser of the tool does not verify it, as `gateway-shots` does not.
	options := append(chrome.Options(binary, o.width, o.height), chromedp.Flag("ignore-certificate-errors", true))
	allocator, stopAllocator := chromedp.NewExecAllocator(ctx, options...)
	defer stopAllocator()
	tab, closeTab := chromedp.NewContext(allocator)
	defer closeTab()
	s := &session{page: tab}
	if o.dark && o.screenshot != "" {
		if err := s.emulateDark(); err != nil {
			return found, err
		}
	}

	// Pair first, exactly like a browser: the pairing link sets the session cookie of the gateway. The gateway takes
	// the browser to the app when it is paired with an application already, and to its own page when it is not, where
	// the link of the application is pasted, as a person does.
	base := strings.TrimSuffix(o.server, "/")
	app := base + "/app"
	landing := app
	if o.application != "" {
		landing = base + "/"
	}
	if err := s.open(o.pairing, "the pairing page", landing); err != nil {
		return found, err
	}
	if o.application != "" {
		if err := s.pairApplication(ctx, o.application); err != nil {
			return found, err
		}
	}
	if err := s.open(app, "the app", ""); err != nil {
		return found, err
	}
	if o.lang != "" {
		// Pin the language before settling, so that screenshots are deterministic.
		language, _ := json.Marshal(o.lang)
		pin := fmt.Sprintf(`localStorage.setItem("vfox-plus-lang", %s); location.reload();`, language)
		reload := chromedp.WaitEvent(page.LoadEventFired, nil, chromedp.Evaluate[chromedp.Void](pin))
		if _, err := chromedp.Run(s.page, reload); err != nil {
			return found, fmt.Errorf("waiting for the app to reload: %w", err)
		}
	}
	if err := s.waitFor(ctx, overviewReady, "the overview"); err != nil {
		return found, err
	}
	if err := sleep(ctx, o.settle); err != nil {
		return found, err
	}
	if o.screenshot != "" {
		// A screenshot of the settled page, for the documentation; the memory
		// measurement does not need it.
		if err := s.capture(ctx, o); err != nil {
			return found, err
		}
	}
	if found.Heap, err = s.heap(); err != nil {
		return found, err
	}
	if found.DOMNodes, err = evaluate[int](s, domNodes); err != nil {
		return found, err
	}
	// Idle on the open page with live server-sent events: this catches leaks.
	if err := sleep(ctx, o.idle); err != nil {
		return found, err
	}
	if found.Settled, err = s.heap(); err != nil {
		return found, err
	}
	found.Browser = "unknown"
	// Best effort: the version is a nicety of the output.
	if version, err := chromedp.CallBrowser(s.page, browser.GetVersion, cdp.Empty{}); err == nil && version.Product != "" {
		found.Browser = version.Product
	}
	return found, nil
}
