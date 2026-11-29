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

package webheap

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/version-fox/vfox-plus/shared/tooling/internal/chrome"
)

// The tests that run the tool drive a real Chrome (the one that chrome.Find
// finds: -chrome, $CHROME_BIN, or a name in PATH) against a small page that
// does what the web interface does for the tool: it sets the session cookie at
// the pairing link, lists the versions in use after a moment, shows the plugins
// of the toolchain, and reports to the server what the tool does to it. They are
// skipped on a machine without a Chrome.

// testPage is the web interface of the tests.
const testPage = `<!doctype html><meta charset="utf-8"><title>vfox-plus</title>
<nav>
  <button data-tab="overview">Overview</button><button data-tab="projects">Projects</button>
  <button data-tab="toolchain">Toolchain</button><button data-tab="settings">Settings</button>
</nav>
<button type="button">Refresh</button>
<div id="inUseList"><div class="loader"></div></div>
<div id="sdkList"></div>
<div id="sdkDetail"></div>
<script>
const note = (what) => navigator.sendBeacon("/note?" + encodeURIComponent(what));
const dark = matchMedia("(prefers-color-scheme: dark)");
note("dark-at-start=" + dark.matches);
dark.addEventListener("change", (e) => note("dark=" + e.matches));
const lang = localStorage.getItem("vfox-plus-lang");
if (lang) note("lang=" + lang);
addEventListener("hashchange", () => note("page=" + location.hash.slice(2)));
for (const button of document.querySelectorAll("nav [data-tab]")) {
  button.onclick = () => { note("tab=" + button.dataset.tab); if (button.dataset.tab === "toolchain") showToolchain(); };
}
const showList = LISTED;
setTimeout(() => {
  if (!showList) return;
  document.getElementById("inUseList").innerHTML = '<div class="item">nodejs 24.11.1</div>';
}, 200);
function showToolchain() {
  const list = document.getElementById("sdkList");
  list.innerHTML = "";
  for (const name of showList ? ["nodejs", "java"] : []) {
    const row = document.createElement("div");
    row.dataset.sdk = name;
    row.textContent = name;
    row.onclick = () => openDetail(name);
    list.append(row);
  }
}
function openDetail(name) {
  note("sdk=" + name);
  // As the page does: the row of the plugin is the current one, and the details are headed with its name.
  for (const row of document.querySelectorAll("[data-sdk]")) row.setAttribute("aria-current", String(row.dataset.sdk === name));
  document.getElementById("sdkDetail").innerHTML =
    '<div class="t-title-l"><code>' + name + '</code></div><div id="detailTabs"><button data-tab="versions">Versions</button><button data-tab="options">Options</button></div><div id="body"></div>';
  for (const button of document.querySelectorAll("#detailTabs [data-tab]")) {
    button.onclick = () => { note("detail=" + button.dataset.tab); if (button.dataset.tab === "options") showOptions(); };
  }
}
function showOptions() {
  document.getElementById("body").innerHTML = '<button data-var="VFOX_NODEJS_MIRROR">mirror</button><div id="varChips"></div>';
  document.querySelector("[data-var]").onclick = () => {
    note("var=VFOX_NODEJS_MIRROR");
    document.getElementById("varChips").innerHTML = '<button data-value="https://npmmirror.com/mirrors/node">npmmirror</button>';
    document.querySelector("#varChips [data-value]").onclick = () => note("preset=npmmirror");
  };
}
</script>`

// server is a fake gateway: its pairing link, its page of the interface, the form that pairs it with an application, and
// a place where the page reports what happens to it.
type server struct {
	*httptest.Server
	mu        sync.Mutex
	requests  []string // "GET /auth/connect/abc" and the like, in order
	notes     []string // what the page reported
	connected bool     // whether the form of the gateway paired it with an application (the unpaired and refusing modes)
}

type serverMode int

const (
	serving   serverMode = iota // the way it should work
	redirects                   // sends /app to the page of the gateway, as for an unpaired browser
	neverList                   // shows no versions in use, ever
	noScenes                    // lists no plugin to click
	clipped                     // has a title and a button whose text does not fit, and some that do not count
	unpaired                    // paired with no application: its page has the form that pairs it, and /app waits for that
	refusing                    // paired with no application, and its form refuses the link of the application
	mapped                      // draws the map of what is in use in place of the list, as the web interface does
)

// clippedMarkup is what the page of the mode clipped has besides the page of the tests: a title and the label of a button
// that an ellipsis ends, which the census counts, and a name that is data, a title that wraps and a button that scrolls,
// which it does not; and a row of a list whose button is inside its padding, and one whose button is 8 px beyond it; and a
// row whose word is wider than the row, one whose word breaks, and one whose word an ellipsis clips.
const clippedMarkup = `<h1 style="font-size:24px;width:80px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">A title that is far too long</h1>
<button style="width:70px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">A label that is far too long</button>
<div style="font-size:12px;width:60px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">version-fox/a-name-that-is-data</div>
<h2 style="font-size:24px;width:80px">A title that wraps instead of being cut</h2>
<button style="width:70px;overflow:auto;white-space:nowrap">A label that scrolls</button>
<button style="width:200px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">A label with room</button>
<div class="list">
  <div style="display:flex;width:300px;padding:8px 16px"><span>Inside</span><button style="margin-left:auto;width:120px">Fits</button></div>
  <div style="display:flex;width:300px;padding:8px 16px"><span>Beyond</span><button style="margin-left:auto;margin-right:-8px;width:120px">Sticks out</button></div>
  <div style="display:flex;width:300px;padding:8px 16px"><span>A_word_with_no_space_in_it_that_is_wider_than_the_row_that_holds_it</span></div>
  <div style="display:flex;width:300px;padding:8px 16px"><span style="min-width:0;overflow-wrap:anywhere">A_word_with_no_space_in_it_that_breaks_where_the_row_ends_as_it_may</span></div>
  <div style="display:flex;width:300px;padding:8px 16px"><span style="min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">A_word_that_an_ellipsis_clips_which_the_cut_counts_if_it_counts_it_at_all</span></div>
</div>`

// gatewayPage is the page of a gateway that is paired with no application: the form that pairs it, and what went
// wrong with the last thing that was asked of it.
func gatewayPage(alert string) string {
	return `<!doctype html><title>vfox+ gateway</title>` + alert +
		`<form method="post" action="/gateway/connect"><input id="link" name="link" type="text"><button type="submit">Pair</button></form>`
}

func newServer(t *testing.T, mode serverMode) *server {
	t.Helper()
	s := &server{}
	paired := mode == unpaired || mode == refusing
	mux := http.NewServeMux()
	mux.HandleFunc("/auth/connect/abc", func(w http.ResponseWriter, r *http.Request) {
		s.record("GET " + r.URL.Path)
		http.SetCookie(w, &http.Cookie{Name: "session", Value: "paired", Path: "/"})
		if paired {
			// A gateway that is paired with no application takes the browser to its own page.
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, "/app", http.StatusSeeOther)
	})
	mux.HandleFunc("/gateway/connect", func(w http.ResponseWriter, r *http.Request) {
		s.record("POST " + r.URL.Path)
		if !paired {
			http.NotFound(w, r)
			return
		}
		if mode == refusing {
			w.WriteHeader(http.StatusForbidden)
			_, _ = fmt.Fprint(w, gatewayPage(`<div class="card error" role="alert"><p>vfox+ refused the pairing link.</p></div>`))
			return
		}
		s.mu.Lock()
		s.connected = r.FormValue("link") != ""
		s.mu.Unlock()
		http.Redirect(w, r, "/app", http.StatusSeeOther)
	})
	mux.HandleFunc("/app", func(w http.ResponseWriter, r *http.Request) {
		s.record("GET " + r.URL.Path)
		s.mu.Lock()
		connected := s.connected
		s.mu.Unlock()
		if _, err := r.Cookie("session"); err != nil || mode == redirects || (paired && !connected) {
			http.Redirect(w, r, "/", http.StatusFound)
			return
		}
		listed := "true"
		if mode == neverList || mode == noScenes {
			listed = "false"
		}
		if mode == clipped {
			_, _ = fmt.Fprint(w, strings.Replace(strings.Replace(testPage, "LISTED", listed, 1), "<script>", clippedMarkup+"\n<script>", 1))
			return
		}
		if mode == mapped {
			page := strings.Replace(testPage, `document.getElementById("inUseList").innerHTML = '<div class="item">nodejs 24.11.1</div>';`,
				`document.getElementById("inUseList").replaceWith(document.createElement("vfox-atlas"));`, 1)
			_, _ = fmt.Fprint(w, strings.Replace(page, "LISTED", listed, 1))
			return
		}
		if mode == noScenes {
			// The overview has its rows, and the toolchain has no plugin that a scene could click.
			page := strings.Replace(testPage, `<div class="loader"></div>`, `<div class="item">only this</div>`, 1)
			_, _ = fmt.Fprint(w, strings.Replace(page, "LISTED", "false", 1))
			return
		}
		_, _ = fmt.Fprint(w, strings.Replace(testPage, "LISTED", listed, 1))
	})
	mux.HandleFunc("/note", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.notes = append(s.notes, r.URL.RawQuery)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		s.record("GET " + r.URL.Path)
		if _, err := r.Cookie("session"); err == nil && paired {
			_, _ = fmt.Fprint(w, gatewayPage(""))
			return
		}
		_, _ = fmt.Fprint(w, "<!doctype html><title>intro</title>Open a pairing link.")
	})
	s.Server = httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return s
}

func (s *server) record(request string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests = append(s.requests, request)
}

// seen are the notes of the page, decoded, after waiting a moment for the last
// ones, which the page sends in the background.
func (s *server) seen(t *testing.T, want ...string) []string {
	t.Helper()
	// The notes come in the background, and a loaded machine can be slow to send them.
	deadline := time.Now().Add(30 * time.Second)
	for {
		s.mu.Lock()
		notes := make([]string, len(s.notes))
		for i, note := range s.notes {
			notes[i], _ = unescape(note)
		}
		s.mu.Unlock()
		missing := false
		for _, w := range want {
			if !contains(notes, w) {
				missing = true
			}
		}
		if !missing || time.Now().After(deadline) {
			return notes
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func unescape(note string) (string, error) {
	return strings.NewReplacer("%3D", "=", "%3A", ":", "%2F", "/").Replace(note), nil
}

// needChrome is the browser of the tests, or the end of the test.
func needChrome(t *testing.T) string {
	t.Helper()
	binary, err := chrome.Find("")
	if err != nil {
		t.Skip("no Chrome to drive: set CHROME_BIN")
	}
	return binary
}

// trial is one run of the tool.
type trial struct {
	output string
	stdout []byte
	err    error
}

func runTool(t *testing.T, s *server, extra ...string) trial {
	t.Helper()
	directory := t.TempDir()
	args := append([]string{
		"-server", s.URL, "-pairing", s.URL + "/auth/connect/abc",
		"-output", filepath.Join(directory, "out", "memory.txt"),
		"-chrome", needChrome(t),
		"-settle", "0", "-idle", "0.5", "-timeout", "60",
	}, extra...)
	var stdout bytes.Buffer
	var result trial
	result.err = run(args, &stdout)
	result.stdout = stdout.Bytes()
	if written, err := os.ReadFile(filepath.Join(directory, "out", "memory.txt")); err == nil {
		result.output = string(written)
	}
	return result
}

func TestRunMeasures(t *testing.T) {
	s := newServer(t, serving)
	got := runTool(t, s)
	if got.err != nil {
		t.Fatal(got.err)
	}
	// The output file holds the two heap lines the tool writes.
	heapLine := regexp.MustCompile(`^webheap \((app|app-settled)\): ([0-9]{1,12}) bytes$`)
	heaps := map[string]int64{}
	for _, raw := range strings.Split(got.output, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		match := heapLine.FindStringSubmatch(line)
		if match == nil {
			t.Fatalf("cannot parse heap line %q from %q", line, got.output)
		}
		var value int64
		if _, err := fmt.Sscanf(match[2], "%d", &value); err != nil || value <= 0 {
			t.Fatalf("bad heap value %q", match[2])
		}
		heaps[match[1]] = value
	}
	if len(heaps) != 2 {
		t.Fatalf("want the app and app-settled heap lines, got %q", got.output)
	}
	var summary measurement
	if err := json.Unmarshal(got.stdout, &summary); err != nil {
		t.Fatalf("stdout %q: %v", got.stdout, err)
	}
	if !strings.Contains(summary.Browser, "hrome") || summary.DOMNodes < 10 || summary.Heap != heaps["app"] || summary.Settled != heaps["app-settled"] {
		t.Errorf("summary %+v, heaps %+v", summary, heaps)
	}
	if !strings.Contains(string(got.stdout), `"heapUsedBytes":`) {
		t.Errorf("the keys of the summary changed: %s", got.stdout)
	}
	// It pairs first and opens the app after: the pairing link sets the cookie.
	// (The browser asks for the icon of each page, too.)
	pairing, app := indexOf(s.requests, "GET /auth/connect/abc"), indexOf(s.requests, "GET /app")
	if pairing < 0 || app < pairing {
		t.Errorf("the order of the requests: %q", s.requests)
	}
	for _, note := range s.seen(t) {
		if strings.HasPrefix(note, "lang=") {
			t.Errorf("the language was pinned without -lang: %q", note)
		}
	}
}

// The overview shows the map of what is in use where there is something to draw, and the tool measures it as it measures
// the list.
func TestRunMeasuresAnOverviewThatDrawsItsMap(t *testing.T) {
	got := runTool(t, newServer(t, mapped))
	if got.err != nil || !strings.Contains(got.output, "webheap (app): ") {
		t.Fatalf("%v: %q", got.err, got.output)
	}
}

func TestRunPastesTheLinkOfTheApplicationOnThePageOfTheGateway(t *testing.T) {
	s := newServer(t, unpaired)
	got := runTool(t, s, "-application", "http://127.0.0.1:9/auth/connect/app")
	if got.err != nil {
		t.Fatal(got.err)
	}
	// The form of the gateway pairs it with the application, and then the interface is asked for.
	s.mu.Lock()
	requests := append([]string(nil), s.requests...)
	s.mu.Unlock()
	pairing, app := indexOf(requests, "POST /gateway/connect"), indexOf(requests, "GET /app")
	if pairing < 0 || app < pairing {
		t.Errorf("the requests are %v, want the form of the gateway posted before the interface is asked for", requests)
	}
	if !strings.Contains(got.output, "webheap (app): ") {
		t.Errorf("the output has no measurement: %q", got.output)
	}
}

func TestRunStopsWhenTheGatewayRefusesTheLinkOfTheApplication(t *testing.T) {
	s := newServer(t, refusing)
	got := runTool(t, s, "-application", "http://127.0.0.1:9/auth/connect/app")
	if got.err == nil || !strings.Contains(got.err.Error(), "the gateway is not paired with the application: vfox+ refused the pairing link.") {
		t.Fatalf("got %v", got.err)
	}
}

func TestRunNeedsTheLinkOfTheApplicationForAGatewayThatIsPairedWithNone(t *testing.T) {
	s := newServer(t, unpaired)
	got := runTool(t, s)
	if got.err == nil || !strings.Contains(got.err.Error(), "the pairing page did not open") {
		t.Fatalf("got %v", got.err)
	}
}

func TestRunCleansUp(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the temporary directory is TMP there")
	}
	// The browser makes its profile below the temporary directory. The name is
	// short, because Chrome makes a socket in the profile, and the path of a socket
	// may not be longer than about 100 bytes (the directory of t.TempDir is too long
	// for that where $TMPDIR is, as on macOS).
	temporary, err := os.MkdirTemp("", "wh")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(temporary) })
	t.Setenv("TMPDIR", temporary)
	got := runTool(t, newServer(t, serving))
	if got.err != nil {
		t.Fatal(got.err)
	}
	// (A browser that is killed leaves the directory of its shared memory, which is not the profile.)
	profiles, err := filepath.Glob(filepath.Join(temporary, "chromedp-runner*"))
	if err != nil || len(profiles) != 0 {
		t.Errorf("the profile is left behind: %v (%v)", profiles, err)
	}
}

func TestRunScreenshot(t *testing.T) {
	s := newServer(t, serving)
	shot := filepath.Join(t.TempDir(), "shots", "webapp.png")
	got := runTool(t, s, "-screenshot", shot, "-lang", "zh", "-tab", "registry", "-dark", "-window", "412,915")
	if got.err != nil {
		t.Fatal(got.err)
	}
	file, err := os.Open(shot)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	image, err := png.Decode(file)
	if err != nil || image.Bounds().Dx() == 0 || image.Bounds().Dy() == 0 {
		t.Fatalf("the screenshot is not a picture: %v", err)
	}
	// The language is pinned, the page of the tab is open, and the colour scheme is dark from the first frame: a page
	// that starts light and turns dark runs the transitions of its colours, which a screenshot catches half way.
	notes := s.seen(t, "dark-at-start=true", "lang=zh", "page=registry")
	for _, want := range []string{"dark-at-start=true", "lang=zh", "page=registry"} {
		if !contains(notes, want) {
			t.Errorf("the page did not hear %q: %q", want, notes)
		}
	}
	for _, unwanted := range []string{"dark-at-start=false", "dark=true"} {
		if contains(notes, unwanted) {
			t.Errorf("the page heard %q, so it was light before it turned dark: %q", unwanted, notes)
		}
	}
}

func TestRunTakesTheCensusOfThePageThatItShoots(t *testing.T) {
	s := newServer(t, serving)
	directory := t.TempDir()
	shot, census := filepath.Join(directory, "registry.png"), filepath.Join(directory, "census", "registry.json")
	got := runTool(t, s, "-screenshot", shot, "-audit", census, "-tab", "registry", "-dark", "-window", "412,915")
	if got.err != nil {
		t.Fatal(got.err)
	}
	data, err := os.ReadFile(census)
	if err != nil {
		t.Fatal(err)
	}
	var found struct {
		Dark     bool `json:"dark"`
		Width    int  `json:"width"`
		Words    int  `json:"words"`
		Contrast struct {
			Measured int `json:"measured"`
		} `json:"contrast"`
		Targets struct {
			Total int `json:"total"`
		} `json:"targets"`
		Overflow bool `json:"overflow"`
	}
	if err := json.Unmarshal(data, &found); err != nil {
		t.Fatalf("the census is not JSON: %v\n%s", err, data)
	}
	// The page that was shot is the one that was counted: dark, with the words and the buttons of the test page. (Its
	// width is the one of the window of the Chrome that runs the test, which may not be as narrow as a phone.)
	if !found.Dark || found.Width == 0 || found.Words < 5 || found.Contrast.Measured == 0 || found.Targets.Total < 5 || found.Overflow {
		t.Errorf("census: %+v\n%s", found, data)
	}
}

func TestTheCensusFindsATitleAndALabelThatAreCutShortAndAControlBeyondThePaddingOfItsRow(t *testing.T) {
	s := newServer(t, clipped)
	census := filepath.Join(t.TempDir(), "census.json")
	if got := runTool(t, s, "-screenshot", filepath.Join(t.TempDir(), "page.png"), "-audit", census, "-window", "412,915"); got.err != nil {
		t.Fatal(got.err)
	}
	data, err := os.ReadFile(census)
	if err != nil {
		t.Fatal(err)
	}
	var found struct {
		Cut      []string `json:"cut"`
		Sticking []string `json:"sticking"`
	}
	if err := json.Unmarshal(data, &found); err != nil {
		t.Fatalf("the census is not JSON: %v\n%s", err, data)
	}
	if len(found.Cut) != 2 || !strings.HasPrefix(found.Cut[0], "A title that is far too long") || !strings.HasPrefix(found.Cut[1], "A label that is far too long") {
		t.Errorf("the title and the label of the button are cut, and nothing else: %q", found.Cut)
	}
	// The rows are read in the order of the page: the button that is 8 px beyond the padding, then the word that is wider than its row.
	// The word that breaks and the word that an ellipsis clips are not beyond it.
	if len(found.Sticking) != 2 || !strings.HasPrefix(found.Sticking[0], "button") || !strings.HasPrefix(found.Sticking[1], "A_word_with_no_space_in_it_tha") {
		t.Errorf("the button that is 8 px beyond the padding of its row and the word that is wider than its row, and no other: %q", found.Sticking)
	}
}

func TestAnAuditGoesWithAScreenshot(t *testing.T) {
	base := []string{"-server", "http://127.0.0.1:1", "-pairing", "http://127.0.0.1:1/auth/connect/x", "-output", "memory.txt"}
	if _, err := parseOptions(append(append([]string{}, base...), "-audit", "census.json")); err == nil {
		t.Error("a census of a page that is not shot is refused")
	}
	if _, err := parseOptions(append(append([]string{}, base...), "-audit", "census.json", "-screenshot", "page.png")); err != nil {
		t.Errorf("a census with a screenshot is taken: %v", err)
	}
}

func TestRunPlaysTheSceneBeforeTheScreenshot(t *testing.T) {
	s := newServer(t, serving)
	shot := filepath.Join(t.TempDir(), "options-mirror.png")
	got := runTool(t, s, "-screenshot", shot, "-scene", "options-mirror", "-lang", "zh")
	if got.err != nil {
		t.Fatal(got.err)
	}
	if info, err := os.Stat(shot); err != nil || info.Size() == 0 {
		t.Fatalf("the screenshot: %v", err)
	}
	// The plugin, its tab and the dialog, in the order of a person.
	want := []string{"tab=toolchain", "sdk=nodejs", "detail=options", "var=VFOX_NODEJS_MIRROR", "preset=npmmirror"}
	notes := s.seen(t, want...)
	last := -1
	for _, w := range want {
		at := indexOf(notes, w)
		if at < 0 || at < last {
			t.Fatalf("the scene did not do %q in order: %q", w, notes)
		}
		last = at
	}
}

func TestRunFailsWhenTheSceneFindsNothingToClick(t *testing.T) {
	shot := filepath.Join(t.TempDir(), "options.png")
	// The budget is the whole run, and it includes the start of Chrome, which a loaded machine can take
	// longer than 5 seconds to finish.
	got := runTool(t, newServer(t, noScenes), "-screenshot", shot, "-scene", "options", "-timeout", "30")
	if got.err == nil || !strings.Contains(got.err.Error(), "the scene options (step 2") {
		t.Errorf("got %v, want the step that found nothing", got.err)
	}
	if _, err := os.Stat(shot); err == nil {
		t.Error("no picture of a page that is not the scene")
	}
}

func TestRunFailures(t *testing.T) {
	for _, tc := range []struct {
		label string
		mode  serverMode
		args  []string
		want  string
	}{
		{"the app sends an unpaired browser away", redirects, nil, "the pairing page did not open: the browser ended up on " + "http://127.0.0.1:"},
		{"the overview never comes", neverList, []string{"-timeout", "30"}, "timed out waiting for the overview"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			started := time.Now()
			got := runTool(t, newServer(t, tc.mode), tc.args...)
			if got.err == nil || !strings.Contains(got.err.Error(), tc.want) {
				t.Fatalf("got %v, want an error with %q", got.err, tc.want)
			}
			if got.output != "" {
				t.Errorf("a failed run wrote %q", got.output)
			}
			// The budget above is 30 seconds, and the start of Chrome is part of it: this bound only
			// catches a run that hangs.
			if elapsed := time.Since(started); elapsed > 90*time.Second {
				t.Errorf("took %s", elapsed)
			}
		})
	}
}

func TestRunFailsWhenTheServerIsGone(t *testing.T) {
	s := newServer(t, serving)
	s.Close()
	got := runTool(t, s)
	if got.err == nil || !strings.Contains(got.err.Error(), "cannot open the pairing page") || !strings.Contains(got.err.Error(), "ERR_CONNECTION_REFUSED") {
		t.Errorf("got %v", got.err)
	}
}

func TestRunFailsWhenTheBrowserDoesNotStart(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake browser is a shell script")
	}
	fake := filepath.Join(t.TempDir(), "chrome")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\necho 'fake chrome: cannot open a display' >&2\nexit 3\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	err := run([]string{"-server", "http://127.0.0.1:9", "-pairing", "http://127.0.0.1:9/auth/connect/abc",
		"-output", filepath.Join(t.TempDir(), "memory.txt"), "-chrome", fake, "-timeout", "30"}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "cannot open a display") {
		t.Errorf("got %v, want the message of the browser", err)
	}
}

func indexOf(list []string, item string) int {
	for i, entry := range list {
		if entry == item {
			return i
		}
	}
	return -1
}

func TestScenesUseWhatThePageHas(t *testing.T) {
	page, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "mygo", "gateway", "webapp.html"))
	if err != nil {
		t.Fatal(err)
	}
	// The identifiers, classes and attributes that the steps name, as the page spells them.
	// The values of the data (the name of a plugin, an address) are not the page's.
	token := regexp.MustCompile(`#([A-Za-z][A-Za-z0-9]*)|getElementById\("([A-Za-z0-9]+)"\)|[\s"']\.([a-z]+)\b|\[(data-[a-z]+)`)
	for _, name := range sceneNames() {
		if len(scenes[name]) == 0 {
			t.Errorf("scene %s has no steps", name)
		}
		for i, move := range scenes[name] {
			if (move.click == "") == (move.wait == "") {
				t.Errorf("step %d of %s must click or wait", i+1, name)
			}
			for _, found := range token.FindAllStringSubmatch(move.click+move.wait, -1) {
				for _, word := range found[1:] {
					if word != "" && !bytes.Contains(page, []byte(word)) {
						t.Errorf("step %d of %s uses %q, which webapp.html does not have", i+1, name, word)
					}
				}
			}
		}
	}
}

func TestRunWithoutAChrome(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	t.Setenv("CHROME_BIN", "")
	err := run([]string{"-server", "http://127.0.0.1:9", "-pairing", "http://127.0.0.1:9/auth/connect/abc", "-output", filepath.Join(t.TempDir(), "memory.txt")}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "no Chrome found") {
		t.Fatalf("got %v", err)
	}
}

func TestParseOptions(t *testing.T) {
	base := []string{"-server", "http://127.0.0.1:1", "-pairing", "http://127.0.0.1:1/auth/connect/x", "-output", "memory.txt"}
	with := func(extra ...string) []string { return append(append([]string{}, base...), extra...) }

	got, err := parseOptions(base)
	if err != nil {
		t.Fatal(err)
	}
	if got.width != 1280 || got.height != 800 || got.settle != 5*time.Second || got.idle != 20*time.Second || got.timeout != 180*time.Second || got.dark {
		t.Errorf("defaults: %+v", got)
	}
	got, err = parseOptions(with("--settle", "10", "--window", "412,915", "--lang", "en", "--tab", "tasks", "--dark", "--timeout", "7.5", "--idle", "0"))
	if err != nil {
		t.Fatal(err)
	}
	if got.settle != 10*time.Second || got.width != 412 || got.height != 915 || got.lang != "en" || got.tab != "tasks" || !got.dark ||
		got.timeout != 7500*time.Millisecond || got.idle != 0 {
		t.Errorf("parsed: %+v", got)
	}

	got, err = parseOptions(with("-screenshot", "x.png", "-scene", "java-temurin"))
	if err != nil || got.scene != "java-temurin" {
		t.Errorf("a scene: %+v, %v", got, err)
	}

	got, err = parseOptions(with("-application", "http://127.0.0.1:8369/auth/connect/x"))
	if err != nil || got.application != "http://127.0.0.1:8369/auth/connect/x" {
		t.Errorf("an application: %+v, %v", got, err)
	}

	for name, tc := range map[string]struct {
		args []string
		want string
	}{
		"no flags":         {nil, "Usage: webheap"},
		"no output":        {base[:4], "Usage: webheap"},
		"negative settle":  {with("-settle", "-1"), "bad -settle"},
		"negative idle":    {with("-idle", "-1"), "bad -idle"},
		"settle not a num": {with("-settle", "NaN"), "bad -settle"},
		"zero timeout":     {with("-timeout", "0"), "bad -timeout"},
		"window":           {with("-window", "412x915"), "bad -window"},
		"tiny window":      {with("-window", "4,9"), "bad -window"},
		"language":         {with("-lang", "de"), "bad -lang"},
		"tab":              {with("-tab", "x\"]"), "bad -tab"},
		"scene":            {with("-screenshot", "x.png", "-scene", "nope"), "bad -scene"},
		"scene alone":      {with("-scene", "options"), "goes with a -screenshot"},
		"scene and tab":    {with("-screenshot", "x.png", "-scene", "options", "-tab", "tasks"), "instead of a -tab"},
		"stray argument":   {with("extra"), "unexpected argument"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseOptions(tc.args); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got %v, want an error with %q", err, tc.want)
			}
		})
	}
}

func TestMedianAndSeconds(t *testing.T) {
	if got := median([]int64{3, 1, 2}); got != 2 {
		t.Errorf("median %d", got)
	}
	samples := []int64{9, 4, 7}
	_ = median(samples)
	if samples[0] != 9 {
		t.Error("median sorted its argument")
	}
	if _, err := seconds("x", 1e9, true); err == nil {
		t.Error("a billion seconds is not a timeout")
	}
}

func TestSleepStopsWithTheContext(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := sleep(ctx, time.Hour); err == nil {
		t.Error("slept an hour")
	}
	if err := sleep(context.Background(), 0); err != nil {
		t.Error(err)
	}
}
