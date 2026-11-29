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

package pair_test

import (
	"bufio"
	"context"
	"errors"
	"net"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/internal/testsupport"
	"github.com/version-fox/vfox-plus/mygo/pair"
	"github.com/version-fox/vfox-plus/mygo/state"
)

// hostFixture is a host on the application state of the captured output of vfox,
// with a directory of its own for the certificate.
type hostFixture struct {
	host  *pair.Host
	model *state.EnvModel
	dir   string
	quit  atomic.Int32
}

func newHost(t *testing.T) *hostFixture {
	t.Helper()
	return newHostWith(t, pair.HostOptions{})
}

// newHostWith is a host with the options that a test gives it, besides the directory and the quit that the fixture has.
func newHostWith(t *testing.T, options pair.HostOptions) *hostFixture {
	t.Helper()
	fixture := &hostFixture{model: testModel(t, testsupport.FixtureRunner()), dir: t.TempDir()}
	options.SettingsDir, options.Quit = fixture.dir, func() { fixture.quit.Add(1) }
	fixture.host = pair.NewHost(fixture.model.Workspace(), options)
	t.Cleanup(fixture.host.Close)
	return fixture
}

// set changes the settings and makes the servers match them.
func (f *hostFixture) set(change func(*settings.AppSettings)) {
	f.model.Settings.Update(func(current settings.AppSettings) settings.AppSettings {
		change(&current)
		return current
	})
	f.host.Apply()
}

// Nothing is served to other devices by default, and no link can be made for them until the settings allow it: the
// application shows no web interface on this computer at all, whatever the settings say.
func TestOtherDevicesAreAllowedOnlyWhileTheSettingsSayAndNotByDefault(t *testing.T) {
	f := newHost(t)
	f.host.Start()
	if status := f.host.Status(); status.Remote || len(status.Addresses) != 0 {
		t.Fatalf("nothing is served by default: %v", status)
	}
	if _, err := f.host.RemoteLink(""); !errors.Is(err, pair.ErrNoRemote) {
		t.Fatalf("no link is made before other devices are allowed, got %v", err)
	}
	f.set(func(s *settings.AppSettings) { s.WebRemote, s.WebPort = true, testsupport.FreePort(t) })
	if status := f.host.Status(); !status.Remote || status.RemoteError != "" {
		t.Fatalf("other devices are served once they are allowed: %v", status)
	}
	f.set(func(s *settings.AppSettings) { s.WebRemote = false })
	if status := f.host.Status(); status.Remote {
		t.Errorf("the server stops when other devices are not allowed: %v", status)
	}
}

func TestTheHostFollowsTheSettingsAndTellsWhoListens(t *testing.T) {
	f := newHost(t)
	f.host.Start()
	var told atomic.Int32
	stop := f.host.AddListener(func() { told.Add(1) })
	defer stop()

	// Whoever changes the settings, such as the window or the page, does not wait for the host.
	f.model.Settings.Update(func(current settings.AppSettings) settings.AppSettings {
		current.WebRemote, current.WebPort = true, testsupport.FreePort(t)
		return current
	})
	deadline := time.Now().Add(5 * time.Second)
	for !f.host.Status().Remote {
		if time.Now().After(deadline) {
			t.Fatal("the host did not follow the settings")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if told.Load() == 0 {
		t.Error("the host tells its listeners that it started")
	}
	// A change that is none of its business is none of its business.
	before := told.Load()
	f.set(func(s *settings.AppSettings) { s.RailExpanded = true })
	if told.Load() != before {
		t.Error("the host tells nothing when the servers stay as they are")
	}
	stop()
	f.host.Close()
	if status := f.host.Status(); status.Remote {
		t.Errorf("a closed host serves nothing: %v", status)
	}
	f.set(func(s *settings.AppSettings) { s.RailExpanded = false; s.Searches = map[string]string{"java": "tem"} })
	f.host.Apply()
	if status := f.host.Status(); status.Remote {
		t.Errorf("a closed host stays closed: %v", status)
	}
}

// A host that is told the addresses of the computer has those, whatever machine runs the test: the IPv4 ones first and each
// once, a link that names an IPv6 one has it in brackets, an address that is not among them is refused, and a computer with
// none cannot be reached. What the interfaces say is not the answer then, so a screen that shows the addresses shows the same
// at every run, on a machine with no network, and on one with many.
func TestAHostThatIsToldTheAddressesOfTheComputerHasThoseAndNoOthers(t *testing.T) {
	addresses := []string{"2001:db8::17", "192.0.2.17", "192.0.2.17", "198.51.100.23", "not an address"}
	f := newHostWith(t, pair.HostOptions{Addresses: func() []string { return addresses }})
	port := testsupport.FreePort(t)
	f.set(func(s *settings.AppSettings) { s.WebRemote, s.WebPort = true, port })

	status := f.host.Status()
	if want := []string{"192.0.2.17", "198.51.100.23", "2001:db8::17"}; !slices.Equal(status.Addresses, want) {
		t.Fatalf("the addresses of the computer are the ones it was told, IPv4 first, each once: got %v, want %v", status.Addresses, want)
	}
	for _, c := range []struct{ host, want string }{
		{"", "192.0.2.17"}, {"198.51.100.23", "198.51.100.23"}, {"2001:db8::17", "2001:db8::17"},
	} {
		link, err := f.host.RemoteLink(c.host)
		if err != nil {
			t.Fatalf("a link for %q: %v", c.host, err)
		}
		if want := "https://" + hostPort(c.want, port) + "/auth/connect/"; !strings.HasPrefix(link, want) {
			t.Errorf("a link for %q is got %q, want the prefix %q", c.host, link, want)
		}
	}
	if _, err := f.host.RemoteLink("203.0.113.77"); !errors.Is(err, pair.ErrNoAddress) {
		t.Errorf("an address that the computer was not told it has is refused, got %v", err)
	}

	addresses = nil
	if got := f.host.Status().Addresses; len(got) != 0 {
		t.Errorf("a computer with no address has none, got %v", got)
	}
	if _, err := f.host.RemoteLink(""); !errors.Is(err, pair.ErrNoAddress) {
		t.Errorf("a computer with no address cannot be reached, got %v", err)
	}
}

func TestStartingTheHostWithOtherDevicesAlreadyAllowedServesAtOnce(t *testing.T) {
	f := newHost(t)
	f.model.Settings.Update(func(current settings.AppSettings) settings.AppSettings {
		current.WebRemote, current.WebPort = true, testsupport.FreePort(t)
		return current
	})
	f.host.Start()
	if !f.host.Status().Remote {
		t.Error("the settings of the last run are served at start")
	}
	f.host.Start() // A second start follows the settings once.
}

func TestOtherDevicesConnectOverHTTPSAndOnlyWhileAllowed(t *testing.T) {
	f := newHost(t)
	port := testsupport.FreePort(t)
	f.set(func(s *settings.AppSettings) { s.WebRemote, s.WebPort = false, port })
	if status := f.host.Status(); status.Remote {
		t.Fatalf("other devices cannot connect before they are allowed: %v", status)
	}
	f.set(func(s *settings.AppSettings) { s.WebRemote = true })
	status := f.host.Status()
	if !status.Remote || status.Port != port || status.RemoteError != "" {
		t.Fatalf("got %v", status)
	}
	if !status.SelfSigned || len(strings.ReplaceAll(status.Fingerprint, ":", "")) != 64 {
		t.Errorf("the application makes a certificate for itself and shows its fingerprint: %+v", status)
	}
	if _, err := filepath.Glob(filepath.Join(f.dir, "*.pem")); err != nil {
		t.Fatal(err)
	}

	// Whatever address the computer has, the server answers on it over TLS, and the link pairs.
	if len(status.Addresses) == 0 {
		if _, err := f.host.RemoteLink(""); !errors.Is(err, pair.ErrNoAddress) {
			t.Errorf("a computer without an address cannot be reached, got %v", err)
		}
	} else {
		link, err := f.host.RemoteLink("")
		if err != nil {
			t.Fatal(err)
		}
		if want := "https://" + hostPort(status.Addresses[0], port) + "/auth/connect/"; !strings.HasPrefix(link, want) {
			t.Fatalf("got %q, want the prefix %q", link, want)
		}
		response, err := noRedirectTLS().Get(link)
		if err != nil {
			t.Fatal(err)
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusNoContent || sessionOf(response.Cookies()) == "" {
			t.Errorf("the link pairs a device over TLS, got %d", response.StatusCode)
		}
		if _, err := f.host.RemoteLink("203.0.113.77"); !errors.Is(err, pair.ErrNoAddress) {
			t.Errorf("an address that the computer does not have is refused, got %v", err)
		}
		// The address at which a proxy, a tunnel or the gateway publishes the
		// interface is the one that a phone outside the network reaches.
		f.set(func(s *settings.AppSettings) { s.WebPublicAddress = "https://vfox.example.com" })
		link, err = f.host.RemoteLink("")
		if err != nil {
			t.Fatal(err)
		}
		if want := "https://vfox.example.com/auth/connect/"; !strings.HasPrefix(link, want) {
			t.Errorf("the public address is the default one, got %q, want the prefix %q", link, want)
		}
		if link, err = f.host.RemoteLink("https://vfox.example.com"); err != nil ||
			!strings.HasPrefix(link, "https://vfox.example.com/auth/connect/") {
			t.Errorf("the public address can be asked for by name, got %q, %v", link, err)
		}
		f.set(func(s *settings.AppSettings) { s.WebPublicAddress = "" })
		if _, err := f.host.RemoteLink(status.Addresses[len(status.Addresses)-1]); err != nil {
			t.Errorf("any address the computer has will do: %v", err)
		}
	}

	// Turning the access off closes the server, with the connections that it holds.
	f.set(func(s *settings.AppSettings) { s.WebRemote = false })
	if status := f.host.Status(); status.Remote || len(status.Addresses) != 0 || status.Fingerprint != "" {
		t.Errorf("the server stops when the access of other devices is turned off: %v", status)
	}
	if _, err := f.host.RemoteLink(""); !errors.Is(err, pair.ErrNoRemote) {
		t.Errorf("got %v", err)
	}
	conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), time.Second)
	if err == nil {
		_ = conn.Close()
		t.Error("the port still answers after the access of other devices was turned off")
	}
}

func hostPort(host string, port int) string { return net.JoinHostPort(host, strconv.Itoa(port)) }

func TestTurningTheAccessOffEndsTheConnectionOfADeviceThatUsesIt(t *testing.T) {
	f := newHost(t)
	port := testsupport.FreePort(t)
	f.set(func(s *settings.AppSettings) { s.WebRemote, s.WebPort = true, port })
	if !f.host.Status().Remote {
		t.Fatalf("got %v", f.host.Status())
	}
	base := "https://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	// Pair through the server for other devices itself: its tokens are its own.
	link, err := f.host.RemoteLink("")
	if errors.Is(err, pair.ErrNoAddress) {
		t.Skip("this computer has no address on a network")
	}
	if err != nil {
		t.Fatal(err)
	}
	client := noRedirectTLS()
	_, token, _ := strings.Cut(link, "/auth/connect/")
	response, err := client.Get(base + "/auth/connect/" + token)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	session := sessionOf(response.Cookies())
	if session == "" {
		t.Fatalf("pairing gave no session: %d", response.StatusCode)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	events, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	events.AddCookie(&http.Cookie{Name: "vfox-plus-session", Value: session, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	stream, err := client.Do(events)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = stream.Body.Close() }()
	reader := bufio.NewReader(stream.Body)
	if line, err := reader.ReadString('\n'); err != nil || !strings.HasPrefix(line, "event: hello") {
		t.Fatalf("got %q, %v", line, err)
	}

	f.set(func(s *settings.AppSettings) { s.WebRemote = false })
	ended := make(chan error, 1)
	go func() {
		_, err := reader.ReadString('\n')
		for err == nil {
			_, err = reader.ReadString('\n')
		}
		ended <- err
	}()
	select {
	case err := <-ended:
		if err == nil {
			t.Error("a stream that was cut ends with an error")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a device that was connected stays connected after the access was turned off")
	}
	// Coming back is a new pairing: the old session is gone with its server.
	f.set(func(s *settings.AppSettings) { s.WebRemote = true })
	again, err := client.Get(base + "/api/events")
	if err != nil {
		t.Fatal(err)
	}
	_ = again.Body.Close()
	if again.StatusCode != http.StatusUnauthorized {
		t.Errorf("a device is unpaired once the access was turned off, got %d", again.StatusCode)
	}
}

func TestOtherDevicesCannotConnectWhenThePortIsTakenOrTheCertificateIsWrong(t *testing.T) {
	f := newHost(t)
	taken, err := net.Listen("tcp", "0.0.0.0:0") //nolint:gosec // The test takes the port that the server for other devices wants.
	if err != nil {
		t.Skipf("no interface to take a port on: %v", err)
	}
	defer func() { _ = taken.Close() }()
	port := taken.Addr().(*net.TCPAddr).Port
	if !settings.ValidWebPort(port) {
		t.Skipf("the system gave the port %d, which the settings do not accept", port)
	}
	f.set(func(s *settings.AppSettings) { s.WebRemote, s.WebPort = true, port })
	status := f.host.Status()
	if status.Remote || status.RemoteError == "" {
		t.Fatalf("a port in use is no reason to stop the web interface for this computer, but it is a reason to say so: %v", status)
	}
	if _, err := f.host.RemoteLink(""); !errors.Is(err, pair.ErrNoRemote) {
		t.Errorf("got %v", err)
	}
	// Another port is another try.
	f.set(func(s *settings.AppSettings) { s.WebPort = testsupport.FreePort(t) })
	if status := f.host.Status(); !status.Remote || status.RemoteError != "" {
		t.Errorf("got %v", status)
	}
	// A certificate that is not there, and a certificate without its key, say why.
	for name, change := range map[string]func(*settings.AppSettings){
		"a certificate that is not there": func(s *settings.AppSettings) {
			s.WebCertificate, s.WebKey = filepath.Join(f.dir, "none.pem"), filepath.Join(f.dir, "none-key.pem")
		},
		"a certificate without its key": func(s *settings.AppSettings) { s.WebCertificate, s.WebKey = filepath.Join(f.dir, "serve-cert.pem"), "" },
		"a key without its certificate": func(s *settings.AppSettings) { s.WebCertificate, s.WebKey = "", filepath.Join(f.dir, "serve-key.pem") },
	} {
		f.set(func(s *settings.AppSettings) { s.WebCertificate, s.WebKey = "", "" })
		f.set(change)
		if status := f.host.Status(); status.Remote || status.RemoteError == "" {
			t.Errorf("%s: %v", name, status)
		}
	}
	f.set(func(s *settings.AppSettings) { s.WebCertificate, s.WebKey = "", "" })
	if status := f.host.Status(); !status.Remote {
		t.Errorf("the generated certificate comes back: %v", status)
	}
}

func TestTheCertificateOfTheUserIsTheOneThatOtherDevicesGet(t *testing.T) {
	f := newHost(t)
	certDir := t.TempDir()
	certFile, keyFile, fingerprint, err := pair.EnsureServerCert(certDir, []string{"vfox.example"})
	if err != nil {
		t.Fatal(err)
	}
	f.set(func(s *settings.AppSettings) {
		s.WebRemote, s.WebPort = true, testsupport.FreePort(t)
		s.WebCertificate, s.WebKey = certFile, keyFile
	})
	status := f.host.Status()
	if !status.Remote || status.SelfSigned || status.Fingerprint != fingerprint {
		t.Fatalf("the user's certificate is not self-signed by the application, and its fingerprint is the one to compare: %+v", status)
	}
	matches, err := filepath.Glob(filepath.Join(f.dir, "*.pem"))
	if err != nil || len(matches) != 0 {
		t.Errorf("the application makes no certificate of its own when it is given one: %v %v", matches, err)
	}
}

func TestTheHostAsksTheApplicationToQuitOnlyWhenToldTo(t *testing.T) {
	f := newHost(t)
	f.host.Quit()
	if f.quit.Load() != 1 {
		t.Error("quitting asks the application")
	}
	pair.NewHost(f.model.Workspace(), pair.HostOptions{}).Quit() // Without a way to quit, it does nothing.
}

func TestNetworkAddressesAreIPv4FirstAndNeverLoopback(t *testing.T) {
	seen := map[string]bool{}
	sawV6 := false
	for _, address := range pair.NetworkAddresses() {
		ip := net.ParseIP(address)
		if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
			t.Errorf("%q is no address to connect to", address)
		}
		if seen[address] {
			t.Errorf("%q is listed twice", address)
		}
		seen[address] = true
		if ip.To4() == nil {
			sawV6 = true
		} else if sawV6 {
			t.Errorf("IPv4 comes first, but %q follows an IPv6 address", address)
		}
	}
}

// noRedirectTLS is a client of the server for other devices, that trusts the
// certificate the application made for itself and shows the answers, redirects
// included.
func noRedirectTLS() *http.Client {
	client := tlsClient()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return client
}
