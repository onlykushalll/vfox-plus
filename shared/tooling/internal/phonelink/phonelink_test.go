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

package phonelink

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeServer is the pairing server of the end-to-end build: a loopback server whose one-time
// token pairs it, and which lists the server for other devices as listening after listenAfter
// polls. setCookie says whether the pairing sets the session cookie. The pairing links that it
// makes are numbered, from new on.
func fakeServer(t *testing.T, listenAfter int, setCookie bool) *httptest.Server {
	t.Helper()
	var mu sync.Mutex
	polls, used, links := 0, false, 0
	mux := http.NewServeMux()
	mux.HandleFunc("/auth/connect/tok", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if used {
			http.Error(w, "The link is used.", http.StatusForbidden)
			return
		}
		used = true
		if setCookie {
			http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "sess123", Path: "/", HttpOnly: true, Secure: true})
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/api/web", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cookie") != cookieName+"=sess123" {
			http.Error(w, "Not paired.", http.StatusUnauthorized)
			return
		}
		switch r.Method {
		case http.MethodPut:
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"remote":true,"listening":false}`))
		case http.MethodGet:
			mu.Lock()
			polls++
			listening := polls > listenAfter
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			if listening {
				_, _ = w.Write([]byte(`{"remote":true,"listening":true}`))
			} else {
				_, _ = w.Write([]byte(`{"remote":true,"listening":false}`))
			}
		default:
			http.Error(w, "Method not allowed.", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/api/web/pairing", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cookie") != cookieName+"=sess123" || r.Method != http.MethodPost {
			http.Error(w, "Not paired.", http.StatusUnauthorized)
			return
		}
		mu.Lock()
		links++
		token := "new"
		if links > 1 {
			token += strconv.Itoa(links)
		}
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"url":"https://10.0.2.2:8443/auth/connect/` + token + `","svg":"<svg/>","host":"10.0.2.2"}`))
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

// connectTo connects to the build whose loopback link is loopback, as Connect does with the file that holds it, and asks
// for one pairing link for host.
func connectTo(t *testing.T, loopback, host string) (string, error) {
	t.Helper()
	computer, err := Connect(context.Background(), loopbackFile(t, loopback), host)
	if err != nil {
		return "", err
	}
	return computer.PairingLink(context.Background())
}

// loopbackFile is a file that holds the loopback link, as the build writes it.
func loopbackFile(t *testing.T, loopback string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "loopback-link.txt")
	if err := os.WriteFile(path, []byte(loopback+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestPairingLink(t *testing.T) {
	server := fakeServer(t, 2, true)
	link, err := connectTo(t, server.URL+"/auth/connect/tok", "10.0.2.2")
	if err != nil {
		t.Fatal(err)
	}
	if want := "https://10.0.2.2:8443/auth/connect/new"; link != want {
		t.Errorf("link = %q, want %q", link, want)
	}
}

// TestAComputerMakesANewLinkEachTimeItIsAsked is what measure-apk needs: the loopback link works once, and the
// session that it gave goes on making pairing links.
func TestAComputerMakesANewLinkEachTimeItIsAsked(t *testing.T) {
	server := fakeServer(t, 0, true)
	computer, err := Connect(context.Background(), loopbackFile(t, server.URL+"/auth/connect/tok"), "10.0.2.2")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"https://10.0.2.2:8443/auth/connect/new", "https://10.0.2.2:8443/auth/connect/new2"} {
		link, err := computer.PairingLink(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if link != want {
			t.Errorf("link = %q, want %q", link, want)
		}
	}
}

func TestPairingLinkNeedsTheCookie(t *testing.T) {
	server := fakeServer(t, 0, false)
	_, err := connectTo(t, server.URL+"/auth/connect/tok", "10.0.2.2")
	if err == nil || !strings.Contains(err.Error(), "no vfox-plus-session cookie") {
		t.Fatalf("pairing without the cookie: err = %v", err)
	}
}

func TestPairingLinkRefusesAnotherAddress(t *testing.T) {
	server := fakeServer(t, 0, true)
	_, err := connectTo(t, server.URL+"/auth/connect/tok", "10.0.2.9")
	if err == nil || !strings.Contains(err.Error(), "not for 10.0.2.9") {
		t.Fatalf("a pairing link for another address: err = %v", err)
	}
}

func TestPairingLinkNamesNoToken(t *testing.T) {
	server := fakeServer(t, 0, true)
	_, err := connectTo(t, server.URL+"/auth/connect/wrong-token", "10.0.2.2")
	if err == nil {
		t.Fatal("pairing with a wrong token succeeded")
	}
	if strings.Contains(err.Error(), "wrong-token") {
		t.Errorf("the error names the token: %v", err)
	}
}

func TestSplitLoopbackLink(t *testing.T) {
	base, token, err := splitLoopbackLink("http://127.0.0.1:43123/auth/connect/abc")
	if err != nil || base != "http://127.0.0.1:43123" || token != "abc" {
		t.Fatalf("splitLoopbackLink = %q, %q, %v", base, token, err)
	}
	for _, link := range []string{
		"https://127.0.0.1:43123/auth/connect/abc", // Not the plain loopback server of the build.
		"http://10.0.2.2:43123/auth/connect/abc",   // Not the loopback interface.
		"http://127.0.0.1:43123/app",
		"",
	} {
		if _, _, err := splitLoopbackLink(link); err == nil {
			t.Errorf("splitLoopbackLink(%q) succeeded", link)
		}
	}
}

func TestRunWritesTheLinkWhenTheBuildWritesItsFile(t *testing.T) {
	server := fakeServer(t, 1, true)
	dir := t.TempDir()
	file := filepath.Join(dir, "e2e", "link.txt")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(dir, "phone", "pairing-link.txt")
	go func() {
		// The build writes its link when it starts, after the file was asked for.
		time.Sleep(300 * time.Millisecond)
		_ = os.WriteFile(file, []byte(server.URL+"/auth/connect/tok\n"), 0o600)
	}()
	if err := Run([]string{"--loopback-link-file", file, "--host", "10.0.2.2", "--output", output, "--wait", "20"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if want := "https://10.0.2.2:8443/auth/connect/new\n"; string(data) != want {
		t.Errorf("output = %q, want %q", data, want)
	}
	if info, err := os.Stat(output); err == nil && runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("the output has mode %v, want 0600: the link is a secret", info.Mode().Perm())
	}
}

func TestWaitForLinkGivesUp(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	_, err := waitForLink(ctx, filepath.Join(t.TempDir(), "missing.txt"))
	if err == nil || !strings.Contains(err.Error(), "wrote no link") {
		t.Fatalf("waitForLink = %v", err)
	}
}

func TestRunUsage(t *testing.T) {
	if err := Run([]string{}); err == nil || !strings.HasPrefix(err.Error(), "Usage: phone-link") {
		t.Fatalf("Run without arguments: err = %v", err)
	}
}
