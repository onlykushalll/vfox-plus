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

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	qrcode "github.com/skip2/go-qrcode"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/phone/app"
	"github.com/version-fox/vfox-plus/mygo/phone/i18n"
	"github.com/version-fox/vfox-plus/mygo/phone/pairing"
	"github.com/version-fox/vfox-plus/mygo/phone/remote"
	"github.com/version-fox/vfox-plus/mygo/phone/store"
)

// pairTestToken is the one-time token of the fake computer's pairing link.
const pairTestToken = "good-token"

// pairTestSession is the session that the fake computer gives a phone that pairs.
const pairTestSession = "session-of-the-test"

// pairTestInventory is the inventory of the fake computer: vfox 0.6.0, which three shells
// activate, Bash first, with Go in use.
const pairTestInventory = `{"vfox":{"availability":"ready","version":"0.6.0","activations":[` +
	`{"shell":"bash","name":"Bash","kind":"startup","file":"~/.bashrc","command":"eval \"$(vfox activate bash)\""},` +
	`{"shell":"nushell","name":"Nushell","kind":"once","command":"vfox activate nushell"},` +
	`{"shell":"clink","name":"Clink","kind":"script","command":"clink info","url":"https://example.org/clink_vfox.lua"}]},` +
	`"installed":{"loading":false,"value":[{"Name":"go","Versions":["1.22.0"],"Current":"1.22.0","HasCurrent":true},` +
	`{"Name":"node","Versions":["20.1.0"],"Current":"","HasCurrent":false}]},` +
	`"registry":{"loading":false,"value":[]},"config":{"loading":false,"value":[]},"complete":true}`

// pairDesktop is a computer for the tests: an HTTPS server that answers the requests of
// the phone with the answers the test sets, and records the tasks the phone starts.
type pairDesktop struct {
	server      *httptest.Server
	fingerprint string
	// certificate is the DER encoding of the certificate that the computer presents: what
	// the phone pins once the user has compared its fingerprint.
	certificate []byte

	mu sync.Mutex
	// used says that the pairing link was exchanged; the link is one-time.
	used bool
	// connects counts the requests of pairing links.
	connects int
	// inventory is the body of GET /api/inventory, and inventoryStatus its status when it
	// is not 200.
	inventory       string
	inventoryStatus int
	// doctor is the body of GET /api/doctor.
	doctor string
	// tasks are the requests of POST /api/tasks, in order, and taskList the body of
	// GET /api/tasks.
	tasks    []remote.TaskRequest
	taskList string
	// doctorReads counts the requests of GET /api/doctor.
	doctorReads int
	// environments are those of GET /api/environments, none for an older computer, and
	// inventories their bodies of GET /api/environments/<id>/inventory.
	environments []remote.Environment
	inventories  map[string]string
	// holdStart, when set, keeps the computer from answering a start until it is
	// closed.
	holdStart chan struct{}
	// starts are the environments that the phone started, in order, and unreached
	// why the computer cannot connect to the SSH hosts that it cannot reach.
	starts    []string
	unreached map[string]remote.SSHFailure
	// scene is the body of GET /api/scene; a computer with an older vfox+ answers
	// nothing of it, nor of its shells and the SDKs of its system, whose bodies are
	// shells and system, and looks counts the requests to look for them again.
	scene, shells, system string
	looks                 int
	// links are the installs of the tasks addAndLink, in order, refused the answers
	// with 400 to the tasks of a path or of a plugin that they are the key of, and
	// detects the plugins that the phone had look again.
	links   [][]remote.LinkedInstall
	refused map[string]string
	detects []string
	// greets has the event stream say hello as it opens, as the computer does, and
	// streams counts the event streams that opened.
	greets  bool
	streams int
	// installers is where installing vfox stands, by environment, which a computer
	// with an older vfox+ does not answer; installerAsks are the environments that
	// the phone asked whether vfox can be installed there, installerReads the reads
	// of it, as "environment query", which answer installerStatus when it is not 0,
	// as asks do, and those
	// that ask to look again lookStatus, and installs the installs asked for, as
	// "environment version".
	installers      map[string]remote.Installer
	installerAsks   []string
	installerReads  []string
	installerStatus int
	lookStatus      int
	installs        []string
	// events are the events that a test sends over the event stream.
	events chan [2]string
	// checksAgain has the computer check vfox again, and tell of it, as it answers
	// what a vfox that does not run is checked for: its health, the aliases and what
	// a plugin finds. probes are those requests, and probed runs as each comes, with
	// mu held. refreshed runs as the phone has the computer look for its
	// environments again, with mu held. profile is that of every plugin, none of
	// which has one while it is "".
	checksAgain bool
	probes      []string
	probed      func()
	refreshed   func()
	profile     string
}

// rescans is how often the phone had the computer look for its shells or the SDKs
// of its system again.
func (fd *pairDesktop) rescans() int {
	fd.mu.Lock()
	defer fd.mu.Unlock()
	return fd.looks
}

// openStreams is how many event streams opened.
func (fd *pairDesktop) openStreams() int {
	fd.mu.Lock()
	defer fd.mu.Unlock()
	return fd.streams
}

// newPairDesktop starts a computer that answers on the loopback address.
func newPairDesktop(t *testing.T) *pairDesktop {
	t.Helper()
	fd := &pairDesktop{inventory: pairTestInventory, doctor: `{"ok":true,"findings":[]}`, taskList: `[]`, events: make(chan [2]string, 16)}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/vfox/installer", fd.serveInstaller)
	mux.HandleFunc("/auth/connect/", fd.connect)
	mux.HandleFunc("/api/settings", func(w http.ResponseWriter, r *http.Request) {
		pairWriteJSON(w, `{"vfoxExecutable":"","extraEnvironment":{},"language":"system","updateMirror":""}`)
	})
	mux.HandleFunc("/api/events", func(w http.ResponseWriter, r *http.Request) {
		// A stream that stays open, as the computer keeps it.
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		fd.mu.Lock()
		greets := fd.greets
		fd.mu.Unlock()
		if greets {
			_, _ = fmt.Fprint(w, "event: hello\ndata: {}\n\n")
		}
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
		fd.mu.Lock()
		fd.streams++
		fd.mu.Unlock()
		for {
			select {
			case event := <-fd.events:
				_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event[0], event[1])
				if flusher, ok := w.(http.Flusher); ok {
					flusher.Flush()
				}
			case <-r.Context().Done():
				return
			}
		}
	})
	mux.HandleFunc("/api/inventory", fd.serveInventory)
	mux.HandleFunc("/api/doctor", func(w http.ResponseWriter, r *http.Request) {
		fd.mu.Lock()
		body := fd.doctor
		fd.doctorReads++
		fd.probeLocked(r.URL.Path)
		fd.mu.Unlock()
		pairWriteJSON(w, body)
	})
	mux.HandleFunc("/api/tasks", fd.createTask)
	mux.HandleFunc("/api/scene", func(w http.ResponseWriter, r *http.Request) {
		fd.mu.Lock()
		body := fd.scene
		fd.mu.Unlock()
		if body == "" {
			http.NotFound(w, r)
			return
		}
		pairWriteJSON(w, body)
	})
	for path, body := range map[string]*string{"/api/shells": &fd.shells, "/api/system": &fd.system} {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			fd.mu.Lock()
			if r.URL.Query().Get("refresh") == "true" {
				fd.looks++
			}
			answer := *body
			fd.mu.Unlock()
			if answer == "" {
				http.NotFound(w, r)
				return
			}
			pairWriteJSON(w, answer)
		})
	}
	mux.HandleFunc("/api/sdks/", func(w http.ResponseWriter, r *http.Request) {
		name, found := strings.CutSuffix(strings.TrimPrefix(r.URL.Path, "/api/sdks/"), "/detect")
		if !found {
			http.NotFound(w, r)
			return
		}
		fd.mu.Lock()
		fd.detects = append(fd.detects, name)
		fd.mu.Unlock()
		pairWriteJSON(w, `[]`)
	})
	mux.HandleFunc("/api/environments", fd.serveEnvironments)
	mux.HandleFunc("/api/environments/", fd.serveEnvironment)
	fd.server = newTLSServer(t, fd.withPlugins(mux))
	fd.certificate = fd.server.Certificate().Raw
	fd.fingerprint = pairing.FormatFingerprint(fd.certificate)
	return fd
}

// deepLink is the deep link of the pairing page that carries the pairing link of the
// computer, with the one-time token that the computer accepts: pairTestToken.
func (fd *pairDesktop) deepLink() string {
	return "vfoxplus://pair?link=" + url.QueryEscape(fd.server.URL+"/auth/connect/"+pairTestToken)
}

// connect answers a pairing link: the one-time token is exchanged for a session.
func (fd *pairDesktop) connect(w http.ResponseWriter, r *http.Request) {
	fd.mu.Lock()
	defer fd.mu.Unlock()
	fd.connects++
	if strings.TrimPrefix(r.URL.Path, "/auth/connect/") != pairTestToken || fd.used {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = fmt.Fprint(w, `{"error":"the pairing link is invalid, already used or expired"}`)
		return
	}
	fd.used = true
	http.SetCookie(w, &http.Cookie{
		Name: "vfox-plus-session", Value: pairTestSession, Path: "/",
		Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
	w.WriteHeader(http.StatusNoContent)
}

// serveInventory answers the inventory, or the status the test set for it.
func (fd *pairDesktop) serveInventory(w http.ResponseWriter, r *http.Request) {
	fd.mu.Lock()
	body, status := fd.inventory, fd.inventoryStatus
	fd.mu.Unlock()
	if status != 0 {
		http.Error(w, "vfox did not answer", status)
		return
	}
	pairWriteJSON(w, body)
}

// createTask records the task the phone starts, and answers it as queued; a read
// lists the tasks.
func (fd *pairDesktop) createTask(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		fd.mu.Lock()
		body := fd.taskList
		fd.mu.Unlock()
		pairWriteJSON(w, body)
		return
	}
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		remote.TaskRequest
		Links []remote.LinkedInstall `json:"links"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	request := body.TaskRequest
	fd.mu.Lock()
	fd.tasks = append(fd.tasks, request)
	if request.Operation == "addAndLink" {
		fd.links = append(fd.links, body.Links)
	}
	reason, refused := fd.refused[cmp.Or(request.Path, request.Source)]
	fd.mu.Unlock()
	if refused {
		http.Error(w, reason, http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_, _ = fmt.Fprint(w, `{"id":1,"operation":"doctorAdopt","status":"queued","commandLine":"","createdAt":"","log":[],"droppedLines":0}`)
}

// linked returns the installs of the tasks addAndLink, in order.
func (fd *pairDesktop) linked() [][]remote.LinkedInstall {
	fd.mu.Lock()
	defer fd.mu.Unlock()
	return slices.Clone(fd.links)
}

// detected returns the plugins that the phone had look again, in order.
func (fd *pairDesktop) detected() []string {
	fd.mu.Lock()
	defer fd.mu.Unlock()
	return slices.Clone(fd.detects)
}

// tasksStarted returns the tasks the phone started, in order.
func (fd *pairDesktop) tasksStarted() []remote.TaskRequest {
	fd.mu.Lock()
	defer fd.mu.Unlock()
	return append([]remote.TaskRequest(nil), fd.tasks...)
}

// pairWriteJSON answers body as JSON.
func pairWriteJSON(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = fmt.Fprint(w, body)
}

// pairSavedRoot returns the window of a phone that has saved the computer at base, with
// the fingerprint given. The phone is paired when session is set, and otherwise the
// saved computer needs pairing. The configuration directory is the test's own.
func pairSavedRoot(t *testing.T, base string, certificate []byte, session bool) *Root {
	t.Helper()
	i18n.SetLanguage(i18n.English)
	t.Cleanup(func() { i18n.SetLanguage(i18n.English) })
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	config := filepath.Join(dir, configDirName)
	if err := os.MkdirAll(config, 0o700); err != nil {
		t.Fatal(err)
	}
	record, err := json.Marshal(store.Record{
		Name:        "127.0.0.1",
		Base:        base,
		Fingerprint: pairing.FormatFingerprint(certificate),
		Certificate: store.EncodeCertificate(certificate),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(config, serverFile), record, 0o600); err != nil {
		t.Fatal(err)
	}
	if session {
		saved := fmt.Sprintf(`{"session":%q}`, pairTestSession)
		if err := os.WriteFile(filepath.Join(config, sessionFile), []byte(saved), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	root, err := New()
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// pairStartService runs the connection of the phone, as the app does, until the test ends.
func pairStartService(t *testing.T, root *Root) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go root.Service().Run(ctx)
}

// pairWaitFor draws the frames until the frame shows text. It fails when the text does not
// come within a few seconds: the reads and the calls run in the background.
func pairWaitFor(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !hasText(tt, text) {
		if time.Now().After(deadline) {
			t.Fatalf("the frame does not show %q; it shows %q", text, tt.Texts())
		}
		time.Sleep(5 * time.Millisecond)
		tt.Frame()
	}
}

// pairWaitUntil draws the frames until ok reports true, and fails at the deadline.
func pairWaitUntil(t *testing.T, tt *ui.Tester, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("%s did not happen; the frame shows %q", what, tt.Texts())
		}
		time.Sleep(5 * time.Millisecond)
		tt.Frame()
	}
}

// pairSavePicture writes the frame to the directory named by the VFOXPLUS_SHOTS variable,
// for the people who read the screens; without the variable nothing is written.
func pairSavePicture(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("VFOXPLUS_SHOTS")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o750); err != nil { //nolint:gosec // G703: VFOXPLUS_SHOTS names the directory; a developer sets it to keep the pictures.
		t.Fatal(err)
	}
	// The transitions of the dialogs and of the labels end after a moment: the picture
	// is of the settled screen.
	tt.Advance(2 * time.Second)
	tt.Frame()
	file, err := os.Create(filepath.Join(dir, name+".png")) //nolint:gosec // G304, G703: the directory of the pictures, as above.
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	if err := png.Encode(file, tt.Image()); err != nil {
		t.Fatal(err)
	}
}

// pairCaptureStdout redirects the standard output to a buffer until the test ends, and
// returns a function that says what has been written so far.
func pairCaptureStdout(t *testing.T) func() string {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	var (
		mu  sync.Mutex
		out strings.Builder
	)
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 4096)
		for {
			n, err := reader.Read(buf)
			mu.Lock()
			out.Write(buf[:n])
			mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	saved := os.Stdout
	os.Stdout = writer
	t.Cleanup(func() {
		os.Stdout = saved
		_ = writer.Close()
		<-done
		_ = reader.Close()
	})
	return func() string {
		mu.Lock()
		defer mu.Unlock()
		return out.String()
	}
}

// TestTheDeepLinkOpensTheFingerprintDialog checks that a deep link fills the field,
// probes the computer and asks for the fingerprint, and does not pair by itself.
func TestTheDeepLinkOpensTheFingerprintDialog(t *testing.T) {
	fd := newPairDesktop(t)
	root := newRoot(t)
	tt := ui.NewTester(root.View, 480, 900)
	root.OpenURL(fd.deepLink())
	pairWaitFor(t, tt, "Trust and pair")
	if !hasText(tt, "Trust this computer?") {
		t.Errorf("the dialog has no title; the frame shows %q", tt.Texts())
	}
	if !hasText(tt, fd.fingerprint) {
		t.Errorf("the dialog does not show the fingerprint %s; it shows %q", fd.fingerprint, tt.Texts())
	}
	if want := fd.server.URL + "/auth/connect/" + pairTestToken; root.linkText != want {
		t.Errorf("the field holds %q, want the pairing link %q", root.linkText, want)
	}
	pairSavePicture(t, tt, "pair-confirm")
	if session := root.Service().Status().Session; session != app.Unpaired {
		t.Errorf("the deep link paired the phone: session %v", session)
	}
	fd.mu.Lock()
	connects := fd.connects
	fd.mu.Unlock()
	if connects != 0 {
		t.Errorf("the deep link exchanged the token %d times before the user confirmed", connects)
	}
}

// TestTrustAndPairPairsThePhoneAndPrintsTheLine checks the confirmation: the phone pairs
// once the user taps Trust and pair, goes to the overview, and the standard output has
// the line of the pairing.
func TestTrustAndPairPairsThePhoneAndPrintsTheLine(t *testing.T) {
	fd := newPairDesktop(t)
	root := newRoot(t)
	tt := ui.NewTester(root.View, 480, 900)
	out := pairCaptureStdout(t)
	root.OpenURL(fd.deepLink())
	pairWaitFor(t, tt, "Trust and pair")
	if err := tt.Click("Trust and pair"); err != nil {
		t.Fatalf("Click(Trust and pair): %v", err)
	}
	pairWaitUntil(t, tt, "the pairing", func() bool { return root.Service().Status().Session == app.Paired })
	pairWaitUntil(t, tt, "the line of the pairing", func() bool {
		return strings.Contains(out(), "vfoxplus: paired")
	})
	want := "vfoxplus: paired host=127.0.0.1 fingerprint=" + fd.fingerprint + "\n"
	if got := out(); !strings.Contains(got, want) {
		t.Errorf("the standard output is %q, want the line %q", got, want)
	}
	tt.Frame()
	if root.App().Screen() != app.ScreenTabs {
		t.Errorf("after pairing the window shows the pairing page, not the tabs")
	}
	if hasText(tt, "Trust and pair") {
		t.Errorf("the dialog is still open after pairing")
	}
	pairSavePicture(t, tt, "pair-home-after")
}

// TestAFailedProbeSaysWhyInTheDialog checks that a computer that does not answer is
// said so in the dialog, which offers no way to trust it.
func TestAFailedProbeSaysWhyInTheDialog(t *testing.T) {
	fd := newPairDesktop(t)
	closed := fd.server.URL
	fd.server.Close()
	root := newRoot(t)
	tt := ui.NewTester(root.View, 480, 900)
	root.OpenURL("vfoxplus://pair?link=" + url.QueryEscape(closed+"/auth/connect/"+pairTestToken))
	pairWaitFor(t, tt, noticeText(app.KindUnreachable))
	if hasText(tt, "Trust and pair") {
		t.Error("a computer that did not answer can be trusted")
	}
	// Under the words of the app is the reason, which names the address that did not answer and
	// never the token of the link: a person who is told that the computer did not answer needs to
	// know whether it refused, timed out or has no route.
	var detail string
	for _, text := range tt.Texts() {
		if strings.Contains(text, strings.TrimPrefix(closed, "https://")) {
			detail = text
		}
	}
	if detail == "" {
		t.Errorf("the dialog does not say why the computer did not answer; it shows %q", tt.Texts())
	}
	if strings.Contains(detail, pairTestToken) {
		t.Errorf("the reason holds the token of the pairing link: %q", detail)
	}
	pairSavePicture(t, tt, "pair-error")
}

// TestAFailureSaysItsReasonOnlyWhereTheWordsDoNot checks which failures show the text of their error
// under their message: the ones that the words of the app do not explain, cut to what a dialog holds.
func TestAFailureSaysItsReasonOnlyWhereTheWordsDoNot(t *testing.T) {
	timeout := fmt.Errorf("remote: the request failed: %w", context.DeadlineExceeded)
	for kind, want := range map[app.Kind]string{
		app.KindUnreachable:        timeout.Error(),
		app.KindCertificateChanged: timeout.Error(),
		app.KindOther:              timeout.Error(),
		app.KindPairingRefused:     "",
		app.KindNotLink:            "",
		app.KindUnpaired:           "",
		app.KindCanceled:           "",
		app.KindNone:               "",
	} {
		if got := pairFailureDetail(kind, timeout); got != want {
			t.Errorf("the reason of kind %v = %q, want %q", kind, got, want)
		}
	}
	if got := pairFailureDetail(app.KindUnreachable, nil); got != "" {
		t.Errorf("the reason of no error = %q", got)
	}
	long := errors.New(strings.Repeat("x", 2*pairDetailRunes))
	if got := []rune(pairFailureDetail(app.KindOther, long)); len(got) != pairDetailRunes+1 || got[len(got)-1] != '…' {
		t.Errorf("a long reason has %d runes and ends with %q, want %d and an ellipsis", len(got), got[len(got)-1], pairDetailRunes+1)
	}
}

// TestOpeningTheDialogAgainProbesAComputerThatDidNotAnswer checks the way of a person whose phone was
// not on the network yet: the dialog says that the computer did not answer, the computer comes up, the
// person closes the dialog and opens it again with the same link, and the dialog finds the computer. A
// probe that failed is not shown again as it was.
func TestOpeningTheDialogAgainProbesAComputerThatDidNotAnswer(t *testing.T) {
	fd := newPairDesktop(t)
	address := fd.server.Listener.Addr().String()
	handler := fd.server.Config.Handler
	fd.server.Close() // The computer is down.
	root := newRoot(t)
	tt := ui.NewTester(root.View, 480, 900)
	deepLink := "vfoxplus://pair?link=" + url.QueryEscape("https://"+address+"/auth/connect/"+pairTestToken)
	root.OpenURL(deepLink)
	pairWaitFor(t, tt, noticeText(app.KindUnreachable))

	up := httptest.NewUnstartedServer(handler)
	_ = up.Listener.Close()
	var err error
	if up.Listener, err = net.Listen("tcp", address); err != nil {
		t.Skipf("the address of the computer was taken before it came up: %v", err)
	}
	up.Config.ErrorLog = log.New(io.Discard, "", 0)
	up.StartTLS()
	t.Cleanup(up.Close)
	if err := tt.Click("Close"); err != nil {
		t.Fatalf("Click(Close): %v", err)
	}
	settle(tt)
	if hasText(tt, noticeText(app.KindUnreachable)) {
		t.Fatal("the dialog is still open after Close")
	}
	root.OpenURL(deepLink)
	pairWaitFor(t, tt, "Trust and pair")
	if hasText(tt, noticeText(app.KindUnreachable)) {
		t.Error("the dialog shows the failure of the probe of before")
	}
}

// TestAPairingLinkThatIsNotOneSaysSoInTheField checks the validation of the field.
func TestAPairingLinkThatIsNotOneSaysSoInTheField(t *testing.T) {
	root := newRoot(t)
	tt := ui.NewTester(root.View, 480, 900)
	root.linkText = "not a link"
	tt.Frame()
	if !hasText(tt, noticeText(app.KindNotLink)) {
		t.Errorf("the field does not say that the text is not a link; the frame shows %q", tt.Texts())
	}
	if hasText(tt, "Trust and pair") {
		t.Error("a text that is not a link opened the dialog")
	}
	pairSavePicture(t, tt, "pair-link-invalid")
}

// TestPasteFillsTheFieldFromTheClipboard checks the paste entry, with a clipboard that
// holds a link and with one that holds no text.
func TestPasteFillsTheFieldFromTheClipboard(t *testing.T) {
	root := newRoot(t)
	tt := ui.NewTester(root.View, 480, 900)
	link := "https://192.168.1.10:8369/auth/connect/abc123"
	tt.SetClipboard(link)
	tt.Frame()
	if err := tt.Click("Paste"); err != nil {
		t.Fatalf("Click(Paste): %v", err)
	}
	tt.Frame()
	if root.linkText != link {
		t.Errorf("the field holds %q after the paste, want %q", root.linkText, link)
	}
	tt.SetClipboard("")
	if err := tt.Click("Paste"); err != nil {
		t.Fatalf("Click(Paste) with an empty clipboard: %v", err)
	}
	pairWaitFor(t, tt, i18n.TextIn(i18n.English, "pairClipboardEmpty"))
}

// TestThePhotoEntryDegradesWithoutACamera checks the photo entry where no camera can be
// used, as on a desktop, where the window has no camera and the permission is not asked.
func TestThePhotoEntryDegradesWithoutACamera(t *testing.T) {
	root := newRoot(t)
	tt := ui.NewTester(root.View, 480, 900)
	if err := tt.Click("Photo"); err != nil {
		t.Fatalf("Click(Photo): %v", err)
	}
	pairWaitFor(t, tt, i18n.TextIn(i18n.English, "pairCameraUnavailable"))
	pairSavePicture(t, tt, "pair-photo-unavailable")
}

// TestTheUnpairedPageHasItsEntries checks the first screen: its lead, the field, the
// three ways to get a link, the button that connects and the way to learn how.
func TestTheUnpairedPageHasItsEntries(t *testing.T) {
	root := newRoot(t)
	tt := ui.NewTester(root.View, 480, 900)
	for _, text := range []string{"This phone", "Paste", "Photo", "Picture", "Connect", "How to pair"} {
		if !hasText(tt, text) {
			t.Errorf("the pairing page has no %q; the frame shows %q", text, tt.Texts())
		}
	}
	pairSavePicture(t, tt, "pair-unpaired")
}

// TestAPairedPhoneCanPairANewLinkAboveTheTabs checks that the page of a new link keeps
// the session, and shows the form, above the tabs.
func TestAPairedPhoneCanPairANewLinkAboveTheTabs(t *testing.T) {
	fd := newPairDesktop(t)
	root := pairSavedRoot(t, fd.server.URL, fd.certificate, true)
	pairStartService(t, root)
	tt := ui.NewTester(root.View, 480, 900)
	pairWaitUntil(t, tt, "the connection", func() bool { return root.Service().Status().Session == app.Paired })
	if !root.App().Push(app.Page{Kind: app.PagePair}) {
		t.Fatal("Push refused the pairing page")
	}
	settle(tt)
	if !hasText(tt, "Paste") || !hasText(tt, "Connect") {
		t.Errorf("the page of a new link shows %q; want the pairing form", tt.Texts())
	}
	if root.Service().Status().Session != app.Paired {
		t.Errorf("the session of the phone is %v while a new link is paired", root.Service().Status().Session)
	}
	pairSavePicture(t, tt, "pair-new-link")
}

// TestTheDeepLinkOfAPairedPhoneOpensThePairingPage checks that a deep link opens the
// pairing page above the tabs of a paired phone, and asks for the fingerprint there.
func TestTheDeepLinkOfAPairedPhoneOpensThePairingPage(t *testing.T) {
	fd := newPairDesktop(t)
	root := pairSavedRoot(t, fd.server.URL, fd.certificate, true)
	pairStartService(t, root)
	tt := ui.NewTester(root.View, 480, 900)
	pairWaitUntil(t, tt, "the connection", func() bool { return root.Service().Status().Session == app.Paired })
	root.OpenURL(fd.deepLink())
	pairWaitFor(t, tt, "Trust and pair")
	if top, ok := root.App().Top(); !ok || top.Kind != app.PagePair {
		t.Errorf("the top page is %+v, %v; want the pairing page", top, ok)
	}
	if root.Service().Status().Session != app.Paired {
		t.Errorf("the deep link changed the session to %v", root.Service().Status().Session)
	}
}

// TestTheHowToPairDialogExplainsTheSteps checks the explanation of the pairing, which
// the page offers under its button.
func TestTheHowToPairDialogExplainsTheSteps(t *testing.T) {
	root := newRoot(t)
	tt := ui.NewTester(root.View, 480, 900)
	if err := tt.Click("How to pair"); err != nil {
		t.Fatalf("Click(How to pair): %v", err)
	}
	pairWaitFor(t, tt, i18n.TextIn(i18n.English, "pairHowTitle"))
	pairSavePicture(t, tt, "pair-how")
}

// TestACameraWithoutPermissionAsksForIt checks the dialog that a phone whose camera is
// denied shows: why the camera is needed, and the settings where the user allows it.
func TestACameraWithoutPermissionAsksForIt(t *testing.T) {
	root := newRoot(t)
	tt := ui.NewTester(root.View, 480, 900)
	root.pairCameraDenied()
	pairWaitFor(t, tt, i18n.TextIn(i18n.English, "pairCameraTitle"))
	for _, text := range []string{i18n.TextIn(i18n.English, "openSettings"), "Cancel"} {
		if !hasText(tt, text) {
			t.Errorf("the dialog has no %q; the frame shows %q", text, tt.Texts())
		}
	}
}

// pairPictureFile writes data as a file of the test's directory, and returns its path.
func pairPictureFile(t *testing.T, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "picture")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestAPictureOfACodeGivesItsLinkAndIsRemoved checks the reading of a picture: a picture
// of a pairing code gives its link, and the copy of the picture is removed afterwards.
func TestAPictureOfACodeGivesItsLinkAndIsRemoved(t *testing.T) {
	link := "https://192.168.1.10:8369/auth/connect/Ab-9_z"
	code, err := qrcode.New(link, qrcode.Medium)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, code.Image(256)); err != nil {
		t.Fatal(err)
	}
	path := pairPictureFile(t, buf.Bytes())
	got, note := pairReadCode(path)
	if got != link || note != "" {
		t.Errorf("pairReadCode = %q, %q; want the link and no note", got, note)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the copy of the picture was kept: %v", err)
	}
}

// TestAPictureThatHoldsNoCodeSaysWhy checks the notes of the pictures that give no link:
// a picture without a code, a file that is not a picture, and a copy that is missing.
func TestAPictureThatHoldsNoCodeSaysWhy(t *testing.T) {
	var blank bytes.Buffer
	if err := png.Encode(&blank, image.NewGray(image.Rect(0, 0, 64, 64))); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		path string
		want string
	}{
		{"a picture without a code", pairPictureFile(t, blank.Bytes()), "pairNoQRCode"},
		{"a file that is not a picture", pairPictureFile(t, []byte("not a picture")), "pairNotPicture"},
		{"a copy that is missing", filepath.Join(t.TempDir(), "missing"), "pairPhotoFailed"},
	}
	for _, c := range cases {
		link, note := pairReadCode(c.path)
		if link != "" || note != c.want {
			t.Errorf("%s: pairReadCode = %q, %q; want no link and the note %q", c.name, link, note, c.want)
		}
	}
}

// TestConnectAsksForTheFingerprintOfTheTypedLink checks the button that connects with the
// link of the field: it asks for the fingerprint of the computer, and does not pair.
func TestConnectAsksForTheFingerprintOfTheTypedLink(t *testing.T) {
	fd := newPairDesktop(t)
	root := newRoot(t)
	tt := ui.NewTester(root.View, 480, 900)
	root.linkText = fd.server.URL + "/auth/connect/" + pairTestToken
	tt.Frame()
	if err := tt.Click("Connect"); err != nil {
		t.Fatalf("Click(Connect): %v", err)
	}
	pairWaitFor(t, tt, fd.fingerprint)
	if !hasText(tt, "Trust and pair") {
		t.Errorf("the dialog has no way to trust the computer; the frame shows %q", tt.Texts())
	}
	if root.Service().Status().Session != app.Unpaired {
		t.Errorf("connecting paired the phone before the confirmation: %v", root.Service().Status().Session)
	}
}

// TestARefusedLinkSaysSoInTheDialog checks a pairing that the computer refuses, because
// the link was used before: the dialog says why, and the phone stays unpaired.
func TestARefusedLinkSaysSoInTheDialog(t *testing.T) {
	fd := newPairDesktop(t)
	fd.used = true
	root := newRoot(t)
	tt := ui.NewTester(root.View, 480, 900)
	root.OpenURL(fd.deepLink())
	pairWaitFor(t, tt, "Trust and pair")
	if err := tt.Click("Trust and pair"); err != nil {
		t.Fatalf("Click(Trust and pair): %v", err)
	}
	pairWaitFor(t, tt, noticeText(app.KindPairingRefused))
	if hasText(tt, "Trust and pair") {
		t.Error("the dialog still offers to trust after the link was refused")
	}
	if root.Service().Status().Session != app.Unpaired {
		t.Errorf("a refused link paired the phone: %v", root.Service().Status().Session)
	}
	pairSavePicture(t, tt, "pair-refused")
}

// TestTheWaysToGetALinkNeverBreakTheirLabels checks that the three buttons that get a
// pairing link are side by side where their labels have the room, and one above the
// other otherwise, as on a phone of 360 dp, and that no label is broken.
func TestTheWaysToGetALinkNeverBreakTheirLabels(t *testing.T) {
	for _, c := range []struct {
		name     string
		language i18n.Language
		width    int
		scale    float32
		stacked  bool
	}{
		{"wide", i18n.English, 480, 1, false},
		{"narrow", i18n.English, 360, 1, true},
		{"narrow, Chinese", i18n.Chinese, 360, 1, false},
		{"narrow, Chinese, large text", i18n.Chinese, 360, 2, true},
		{"wide, large text", i18n.English, 480, 1.3, false},
		{"wide, larger text", i18n.English, 480, 2, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := newRoot(t)
			i18n.SetLanguage(c.language)
			tt := ui.NewTesterWith(root.View, c.width, 900, ui.TesterOptions{Preferences: ui.Preferences{TextScale: c.scale}})
			settle(tt)
			var buttons []ui.AccessInfo
			for _, key := range []string{"pairPaste", "pairPhoto", "pairPicture"} {
				button, ok := tt.AccessByRole(ui.RoleButton, i18n.Text(key))
				if !ok {
					t.Fatalf("no button %q; the frame shows %q", i18n.Text(key), tt.Texts())
				}
				buttons = append(buttons, button)
			}
			for _, b := range buttons {
				// One line of text, with its padding, is 40 dp high at the default size.
				if limit := 40*c.scale + 8; b.Bounds.H > limit {
					t.Errorf("%q is %v dp high: its label is broken", b.Name, b.Bounds.H)
				}
				if b.Bounds.X < 0 || b.Bounds.X+b.Bounds.W > float32(c.width) {
					t.Errorf("%q spans %v to %v of a window of %d", b.Name, b.Bounds.X, b.Bounds.X+b.Bounds.W, c.width)
				}
			}
			if stacked := buttons[0].Bounds.Y < buttons[1].Bounds.Y; stacked != c.stacked {
				t.Errorf("stacked %v, want %v: %v %v %v", stacked, c.stacked, buttons[0].Bounds, buttons[1].Bounds, buttons[2].Bounds)
			}
		})
	}
}
