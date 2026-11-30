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

// The SSH hosts that the person added, which are environments that vfox runs in
// (see docs/en/dev/environments.md#ssh-hosts).

package settings

import (
	"crypto/rand"
	"encoding/hex"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// SSHHost is a machine that the person added, which the application reaches over
// SSH.
type SSHHost struct {
	// ID names it across restarts and edits: `ssh:` and what NewSSHHostID made
	// when the person added it.
	ID string `json:"id"`
	// Name is what the person calls it.
	Name string `json:"name"`
	// Destination is what ssh connects to: an alias of the configuration of ssh,
	// a host, or user@host.
	Destination string `json:"destination"`
	// Port is the port of the server, or 0 for that of the configuration of ssh,
	// 22 by default.
	Port int `json:"port,omitempty"`
	// IdentityFile is the private key that ssh signs in with, or empty for those
	// of the configuration and the agent of ssh.
	IdentityFile string `json:"identityFile,omitempty"`
}

// The prefix of the IDs of SSH hosts.
const sshHostPrefix = "ssh:"

// The longest that the fields of an SSH host may be.
const (
	maxSSHName        = 128
	maxSSHDestination = 320
	maxSSHPath        = 4096
	maxSSHID          = 64
)

// NewSSHHostID returns the ID of a host that the person adds.
func NewSSHHostID() string {
	random := make([]byte, 6)
	// rand.Read never fails.
	_, _ = rand.Read(random)
	return sshHostPrefix + hex.EncodeToString(random)
}

// Address is the destination of the host, with its port where it names one.
func (h SSHHost) Address() string {
	if h.Port == 0 {
		return h.Destination
	}
	host := h.Destination
	user := ""
	if i := strings.LastIndexByte(host, '@'); i >= 0 {
		user, host = host[:i+1], host[i+1:]
	}
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	return user + host + ":" + strconv.Itoa(h.Port)
}

// HostName is the host of a destination, without its user: what a host that has
// no name is called.
func HostName(destination string) string {
	return destination[strings.LastIndexByte(destination, '@')+1:]
}

// SameMachine reports whether h and other connect to the same machine in the same
// way: their names may differ.
func (h SSHHost) SameMachine(other SSHHost) bool {
	return h.Destination == other.Destination && h.Port == other.Port && h.IdentityFile == other.IdentityFile
}

// Valid reports whether the host can be connected to: it has an ID of its own, a
// destination that ssh takes as one, a port and an identity file that can be
// given to ssh.
func (h SSHHost) Valid() bool {
	suffix, ok := strings.CutPrefix(h.ID, sshHostPrefix)
	return ok && suffix != "" && len(h.ID) <= maxSSHID && everyRune(suffix, "._-") &&
		ValidSSHName(h.Name) && ValidDestination(h.Destination) && ValidSSHPort(h.Port) && ValidIdentityFile(h.IdentityFile)
}

// ValidSSHName reports whether name can name a host in the interface.
func ValidSSHName(name string) bool {
	return name != "" && utf8.ValidString(name) && utf8.RuneCountInString(name) <= maxSSHName &&
		!strings.ContainsFunc(name, unicode.IsControl)
}

// ValidDestination reports whether destination is one that the application gives
// to ssh: an alias of its configuration, a host or an address, with or without a
// user before an `@`. It never starts with `-`, which ssh would read as an
// option, and has no characters that a shell, such as that of a ProxyCommand,
// would read.
func ValidDestination(destination string) bool {
	if destination == "" || len(destination) > maxSSHDestination || !utf8.ValidString(destination) {
		return false
	}
	host := destination
	if i := strings.LastIndexByte(destination, '@'); i >= 0 {
		var user string
		user, host = destination[:i], destination[i+1:]
		// A user may be of a domain, as `domain\user` or `user@domain`.
		if !validSSHPart(user, `._-+@\`) || strings.HasSuffix(user, `\`) {
			return false
		}
	}
	// An address of IPv6 has colons, and the zone of a link-local one a `%`.
	return validSSHPart(host, "._-+:%")
}

// validSSHPart reports whether part is a host or a user made of letters, digits
// and the characters of extra, which does not start with `-`.
func validSSHPart(part, extra string) bool {
	return part != "" && part[0] != '-' && everyRune(part, extra)
}

// everyRune reports whether every rune of text is a letter, a digit or one of
// extra.
func everyRune(text, extra string) bool {
	return !strings.ContainsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune(extra, r)
	})
}

// ValidSSHPort reports whether port is a port of a server, or 0 for the default.
func ValidSSHPort(port int) bool { return port >= 0 && port <= 65535 }

// ValidIdentityFile reports whether path can be the identity file of a host:
// empty, or a path that ssh cannot take for an option, without the `%` and `${`
// that ssh replaces in a path.
func ValidIdentityFile(path string) bool {
	return len(path) <= maxSSHPath && utf8.ValidString(path) && !strings.HasPrefix(path, "-") &&
		!strings.Contains(path, "%") && !strings.Contains(path, "${") && !strings.ContainsFunc(path, unicode.IsControl)
}

// SSHHost returns the host of id among those of the settings.
func (s AppSettings) SSHHost(id string) (SSHHost, bool) {
	i := slices.IndexFunc(s.SSHHosts, func(h SSHHost) bool { return h.ID == id })
	if i < 0 {
		return SSHHost{}, false
	}
	return s.SSHHosts[i], true
}

// SetSSHHost adds host, or replaces the one that has its ID, in the order that
// the hosts were added.
func (s *AppSettings) SetSSHHost(host SSHHost) {
	if i := slices.IndexFunc(s.SSHHosts, func(h SSHHost) bool { return h.ID == host.ID }); i >= 0 {
		s.SSHHosts[i] = host
		return
	}
	s.SSHHosts = append(s.SSHHosts, host)
}

// RemoveSSHHost forgets the host of id, with the settings of its environment.
func (s *AppSettings) RemoveSSHHost(id string) {
	s.SSHHosts = slices.DeleteFunc(s.SSHHosts, func(h SSHHost) bool { return h.ID == id })
	if len(s.SSHHosts) == 0 {
		s.SSHHosts = nil
	}
	delete(s.Environments, id)
}

// readSSHHosts reads the hosts of a settings file: those that are valid, each ID
// once. A host without a name is called after its destination.
func readSSHHosts(value interface{}) []SSHHost {
	list, _ := value.([]interface{})
	var hosts []SSHHost
	for _, item := range list {
		object, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		text := func(key string) string {
			value, _ := object[key].(string)
			return strings.TrimSpace(value)
		}
		host := SSHHost{ID: text("id"), Name: text("name"), Destination: text("destination"), IdentityFile: text("identityFile")}
		if port, ok := object["port"].(float64); ok {
			if port != float64(int(port)) {
				continue
			}
			host.Port = int(port)
		}
		if host.Name == "" {
			host.Name = HostName(host.Destination)
		}
		if host.Valid() && !slices.ContainsFunc(hosts, func(h SSHHost) bool { return h.ID == host.ID }) {
			hosts = append(hosts, host)
		}
	}
	return hosts
}
