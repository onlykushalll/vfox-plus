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

// The SSH hosts that the user added, through the OpenSSH client of the machine of
// the application (see docs/en/dev/environments.md#ssh-hosts).

package env

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
)

// SSHFailure is why vfox-plus could not run a command on an SSH host.
type SSHFailure string

// The failures of SSH hosts, which the interfaces say what to do about.
const (
	// SSHAuthentication: the host refused the configured keys, agent or answers
	// to a password or keyboard-interactive prompt.
	SSHAuthentication SSHFailure = "authentication"
	// SSHUnknownHostKey: the key of the host is not known yet, which the user
	// verifies by connecting once in a terminal.
	SSHUnknownHostKey SSHFailure = "unknownHostKey"
	// SSHChangedHostKey: the key of the host is not the one that is known, or it
	// was revoked.
	SSHChangedHostKey SSHFailure = "changedHostKey"
	// SSHUnreachable: there is no connection to the host, or it broke.
	SSHUnreachable SSHFailure = "unreachable"
	// SSHUnsupported: the host runs neither Linux nor macOS.
	SSHUnsupported SSHFailure = "unsupported"
	// SSHNoClient: the machine of the application has no ssh.
	SSHNoClient SSHFailure = "noClient"
	// SSHFailed: ssh failed otherwise.
	SSHFailed SSHFailure = "failed"
)

// SSHError reports why vfox-plus could not run a command on an SSH host. It is
// an UnreachableError too.
type SSHError struct {
	Failure SSHFailure
	// Host is the destination of the host, with its port (see Info.Detail).
	Host string
	// Command connects to the host in a terminal of the machine of the
	// application, for a person to retry or inspect a failure. The application
	// never asks whether to trust an unknown host key.
	Command string
	// Message is what ssh, or the host, said.
	Message string
	// exit is the exit code of ssh where it ran nothing on the host.
	exit int
}

// Error says what is wrong and what to do about it, and then what ssh said.
func (e *SSHError) Error() string {
	var text string
	switch e.Failure {
	case SSHAuthentication:
		text = "SSH could not sign in to " + e.Host + ". Check the password or verification response, or set up an SSH key or agent, and try it with: " + e.Command
	case SSHUnknownHostKey:
		text = "The SSH host key of " + e.Host + " is not known yet. Connect once in a terminal to verify it: " + e.Command
	case SSHChangedHostKey:
		text = "The SSH host key of " + e.Host + " changed: someone may be in the way, or the machine was installed again. Verify it, then connect once in a terminal: " + e.Command
	case SSHUnreachable:
		text = e.Host + " cannot be reached over SSH. Check the address and the network, and that an SSH server runs there."
	case SSHUnsupported:
		text = e.Host + " runs neither Linux nor macOS: vfox+ manages no other system over SSH."
	case SSHNoClient:
		text = "The OpenSSH client (ssh) was not found on this computer."
	default:
		text = "SSH to " + e.Host + " failed."
	}
	if e.Message != "" {
		text += "\n" + e.Message
	}
	return text
}

// Unwrap makes an SSHError an UnreachableError, as the failures to reach into the
// other environments are.
func (e *SSHError) Unwrap() error { return &UnreachableError{Message: e.Error()} }

// sshSlots is how many commands connect to a host at once: an SSH server drops
// some of more than 10 connections that have not signed in yet (MaxStartups).
// Over a shared connection each command holds its slot until it ends, as a
// server opens at most 10 sessions on a connection (MaxSessions), one of which
// holds the connection.
const sshSlots = 8

// sshConnectTimeout leaves time for a person to answer a password or
// keyboard-interactive prompt, while still bounding a host that does not answer:
// it is that of connecting, and of each short look into a host, whose commands
// may ask where no connection is shared.
const sshConnectTimeout = 2 * time.Minute

// sshDialTimeout is the ConnectTimeout of a host that ssh reaches itself, which
// covers the TCP connection and the first exchange with the host, before it signs
// in.
const sshDialTimeout = 10 * time.Second

// sshHost is an SSH host that the user added.
type sshHost struct {
	spec    settings.SSHHost
	host    Host
	program string
	askpass string
	// link is what the application holds of the connection to the host, which an
	// environment of the same machine takes over (see the function Take).
	link *sshLink
	// forgotten is set once the user removed or changed the host.
	forgotten atomic.Bool
}

// sshLink is what the application holds of the connection to an SSH host.
type sshLink struct {
	// slots are those of the transport of every connection to the host.
	slots chan struct{}
	// connected is set once the user connected to the host, until the
	// application ends; signedOut once the host refused to sign the application in
	// again, until the user connects anew.
	connected, signedOut atomic.Bool
	// asking are the prompts of the host.
	asking sshAsking
	// shared is the connection that the commands share.
	shared sshShare
	// name is the name of the host as it is now, which its prompts say.
	name atomic.Pointer[string]
	// proxied is set while the configuration of ssh reaches the host through a
	// jump host or a proxy command (see options).
	proxied atomic.Bool
}

// NewSSHHost is the environment of an SSH host of spec, which host reaches with
// its ssh. Nothing connects to it before Start, which the user asks for.
func NewSSHHost(host Host, spec settings.SSHHost) Environment {
	askpass, _ := os.Executable()
	h := &sshHost{spec: spec, host: host, program: sshProgram(host), askpass: askpass, link: &sshLink{slots: make(chan struct{}, sshSlots)}}
	h.link.name.Store(&spec.Name)
	return h
}

// name is the name of the host as the person sees it now, which a rename changes
// for the connections that the host keeps.
func (h *sshHost) name() string {
	if name := h.link.name.Load(); name != nil {
		return *name
	}
	return h.spec.Name
}

// sshProgram is the OpenSSH client of the machine of host: on Windows, that of
// Windows where it is installed, rather than whatever PATH finds first.
func sshProgram(host Host) string {
	if host.OS != "windows" {
		return "ssh"
	}
	if root := core.Variable(host.OS, host.Environment, "SystemRoot"); root != "" {
		program := root + `\System32\OpenSSH\ssh.exe`
		exists := host.Exists
		if exists == nil {
			exists = fileExists
		}
		if exists(program) {
			return program
		}
	}
	return "ssh.exe"
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// Info implements Environment.
func (h *sshHost) Info() Info {
	return Info{
		ID: h.spec.ID, Kind: KindSSH, Name: h.spec.Name, Detail: h.spec.Address(),
		Running:  h.link.connected.Load() && !h.forgotten.Load(),
		Instance: strings.Join([]string{h.spec.Destination, strconv.Itoa(h.spec.Port), h.spec.IdentityFile}, "\n"),
	}
}

// Keep marks the host as connected (see the function Keep).
func (h *sshHost) Keep() {
	h.link.signedOut.Store(false)
	h.link.connected.Store(true)
}

// Take takes over the connection of previous, the host as it was before the user
// renamed it (see the function Take).
func (h *sshHost) Take(previous Environment) {
	if before, ok := previous.(*sshHost); ok {
		h.link = before.link
		h.link.name.Store(&h.spec.Name)
	}
}

// Forget marks the host as one that the user removed or changed (see the
// function Forget).
func (h *sshHost) Forget() {
	h.forgotten.Store(true)
	h.unshare()
}

// Release ends the shared connection of the host (see the function Release).
func (h *sshHost) Release() { h.unshare() }

// Start implements Environment: it connects to the host, on the request of the
// user, and looks that vfox-plus can work with it.
func (h *sshHost) Start(ctx context.Context) error {
	if h.forgotten.Load() {
		return ErrForgotten
	}
	ctx, cancel := context.WithTimeout(ctx, sshConnectTimeout)
	defer cancel()
	h.link.signedOut.Store(false)
	if !h.shares() {
		// Where no connection is shared, nothing else looks at the configuration
		// before the commands, which says how long ssh waits for the host.
		if _, _, err := h.configure(ctx); err != nil {
			return h.explain(ctx, err)
		}
	}
	if err := h.share(ctx); err != nil {
		return h.explain(ctx, err)
	}
	if _, _, err := h.reach(ctx, h.runnerBefore(h.allowed)); err != nil {
		if !h.link.connected.Load() {
			h.unshare()
		}
		return err
	}
	h.link.connected.Store(true)
	return nil
}

// Connect implements Environment. It reaches the host only once the user
// connected to it.
func (h *sshHost) Connect(ctx context.Context) (*Connection, error) {
	switch {
	case h.forgotten.Load():
		return nil, ErrForgotten
	case !h.link.connected.Load():
		return nil, ErrNotRunning
	}
	ctx, cancel := context.WithTimeout(ctx, sshConnectTimeout)
	defer cancel()
	runner, found, err := h.reach(ctx, h.runner())
	if err != nil {
		return nil, err
	}
	connection, err := connection(ctx, runner, found, nil, nil)
	if err != nil {
		return nil, h.explain(ctx, err)
	}
	return connection, nil
}

// reach looks with runner at the system of the host, which vfox-plus has to know.
func (h *sshHost) reach(ctx context.Context, runner *remoteRunner) (*remoteRunner, look, error) {
	found, err := probe(ctx, runner)
	if err != nil {
		return nil, look{}, h.explain(ctx, err)
	}
	if found.platform.OS != "linux" && found.platform.OS != "darwin" {
		return nil, look{}, h.failed(SSHUnsupported, "uname -s: "+found.platform.OS)
	}
	return runner, found, nil
}

// allowed refuses the commands of a host that the user removed or changed.
func (h *sshHost) allowed(context.Context) error {
	if h.forgotten.Load() {
		return ErrForgotten
	}
	return nil
}

// ready readies the commands of a connection to the host: it refuses those of a
// host that the user removed or changed, or that refused to sign the application
// in again, and opens the connection that they share anew where it was lost.
func (h *sshHost) ready(ctx context.Context) error {
	switch {
	case h.forgotten.Load():
		return ErrForgotten
	case h.link.signedOut.Load():
		return ErrNotRunning
	case !h.link.connected.Load():
		return nil
	}
	if err := h.share(ctx); err != nil {
		return h.explain(ctx, err)
	}
	return nil
}

// runner runs the commands of a connection to the host: over the connection that
// they share (see share), or each with an ssh of its own.
func (h *sshHost) runner() *remoteRunner { return h.runnerBefore(h.ready) }

// runnerBefore is a runner of commands on the host that before readies.
func (h *sshHost) runnerBefore(before func(context.Context) error) *remoteRunner {
	t := h.transport()
	t.before = before
	return &remoteRunner{transport: t}
}

// authRunner runs ssh, whose prompts the application answers.
func (h *sshHost) authRunner() sshAuthRunner {
	return sshAuthRunner{
		base: h.host.Runner, program: h.program, askpass: h.askpass, name: h.name, prompts: h.host.SSHAuth,
		asking: &h.link.asking,
	}
}

func (h *sshHost) transport() transport {
	return transport{
		runner:      sshSharedRunner{base: h.authRunner(), host: h},
		environment: h.environment(), directory: hostDirectory(h.host.OS, h.host.Environment),
		program: h.program, compose: h.compose, framed: true, failure: h.failure, slots: h.link.slots, before: h.ready,
		holds:    func() bool { return h.current() != nil },
		patience: sshConnectTimeout,
	}
}

// environment is that of ssh: that of the application, without an external
// askpass program. The per-process helper overrides Require when it is set.
func (h *sshHost) environment() map[string]string {
	environment := maps.Clone(h.host.Environment)
	if environment == nil {
		environment = map[string]string{}
	}
	for _, name := range []string{"SSH_ASKPASS", "SSH_ASKPASS_REQUIRE", sshAskpassHintEnv, sshAskpassModeEnv, sshAskpassInfoFileEnv} {
		deleteProcessEnvironment(environment, name)
	}
	environment["SSH_ASKPASS_REQUIRE"] = "never"
	return environment
}

// options are the arguments of ssh before the command: authentication prompts
// use the application's askpass helper; a host whose key is not known or changed
// is refused, and what the configuration of ssh would do besides running the
// command, such as forwarding ports or running a command of its own, is off. The
// destination follows `--`, so that ssh never takes it for an option.
//
// Through a jump host or a proxy command, the first exchange with the host waits
// until the person has signed in to that one, so that ssh gets as long as they do.
func (h *sshHost) options() []string {
	connect := sshDialTimeout
	if h.link.proxied.Load() {
		connect = sshConnectTimeout
	}
	options := []string{
		"-T", "-x", "-a",
		"-o", "BatchMode=no",
		"-o", "ConnectTimeout=" + strconv.Itoa(int(connect/time.Second)),
		"-o", "ServerAliveInterval=15",
		"-o", "ServerAliveCountMax=3",
		"-o", "StrictHostKeyChecking=yes",
		"-o", "LogLevel=INFO",
		"-o", "RemoteCommand=none",
		"-o", "ClearAllForwardings=yes",
		"-o", "PermitLocalCommand=no",
	}
	if h.spec.Port != 0 {
		options = append(options, "-p", strconv.Itoa(h.spec.Port))
	}
	if h.spec.IdentityFile != "" {
		// The key that the user chose, and no other of the agent, which could be
		// so many that the host refuses them all before this one.
		options = append(options, "-i", h.spec.IdentityFile, "-o", "IdentitiesOnly=yes")
	}
	return append(options, "--", h.spec.Destination)
}

// compose are the arguments of ssh that run argv on the host.
func (h *sshHost) compose(argv []string) []string {
	return append(h.options(), loginCommand(argv))
}

// maxWord is the longest word of the command that ssh sends: some shells refuse
// longer ones.
const maxWord = 512

// loginCommand is the command that ssh sends to run argv on a host. The login
// shell of the user reads it, which may be sh, bash, zsh, fish or csh: it only
// has sh evaluate a script, which printf writes from words in single quotes that
// hold nothing that any of those shells reads otherwise. The script marks where
// its output starts, on both streams, after whatever the login shell printed, and
// becomes argv.
func loginCommand(argv []string) string {
	var script strings.Builder
	script.WriteString(`printf '\n` + strings.TrimSuffix(outputMarker, "\n") + `\n'; printf '\n' >&2; exec`)
	for _, argument := range argv {
		script.WriteByte(' ')
		script.WriteString(quoteSh(argument))
	}
	return `sh -c 'eval "$(printf %b "$@")"' ` + wrapperName + " " + words(script.String())
}

// quoteSh quotes text as a word of sh.
func quoteSh(text string) string { return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'" }

// words are the bytes of text as arguments of `printf %b`, each in single quotes
// and at most maxWord long. The bytes that a shell could read otherwise within
// single quotes — a quote, the backslash of fish, the `!` and the line break of
// csh — and those that are not printable ASCII, which a code page of Windows may
// change on the way, are written as their octal values.
func words(text string) string {
	var out strings.Builder
	length := 0
	out.WriteByte('\'')
	for i := range len(text) {
		unit := text[i : i+1]
		if b := text[i]; b < 0x20 || b >= 0x7f || b == '\'' || b == '\\' || b == '!' {
			unit = `\0` + string([]byte{'0' + b>>6, '0' + b>>3&7, '0' + b&7})
		}
		if length+len(unit) > maxWord {
			out.WriteString("' '")
			length = 0
		}
		out.WriteString(unit)
		length += len(unit)
	}
	out.WriteByte('\'')
	return out.String()
}

// failure explains why ssh ran nothing on the host, or lost it while the command
// ran.
func (h *sshHost) failure(output core.ProcessOutput, ran bool) error {
	if ran {
		if output.ExitCode == 255 && containsAny(output.Stderr, lostConnection) {
			return h.failed(SSHUnreachable, said(output))
		}
		return nil
	}
	failure := SSHFailed
	if output.ExitCode == 255 {
		failure = classifySSH(output.Stderr)
	}
	err := h.failed(failure, said(output))
	err.exit = output.ExitCode
	if failure == SSHAuthentication && (h.link.connected.Load() || h.link.signedOut.Load()) {
		return h.signOut(err)
	}
	return err
}

// signOut marks the host as not connected, since it refused to sign the
// application in again, or the person refused to: nothing asks them again until
// they connect.
func (h *sshHost) signOut(err *SSHError) error {
	h.link.signedOut.Store(true)
	h.link.connected.Store(false)
	h.unshare()
	return signedOutError{err}
}

// signedOutError is why a command of a host failed that then no longer counts as
// connected: an SSHError, and ErrNotRunning.
type signedOutError struct{ *SSHError }

// Is makes it ErrNotRunning.
func (e signedOutError) Is(target error) bool { return target == ErrNotRunning }

// Unwrap makes it its SSHError.
func (e signedOutError) Unwrap() error { return e.SSHError }

// failed is the SSHError of the host.
func (h *sshHost) failed(failure SSHFailure, message string) *SSHError {
	return &SSHError{Failure: failure, Host: h.spec.Address(), Command: terminalCommand(h.host.OS, h.spec), Message: message}
}

// The messages of ssh that say why it could not connect, in the order that they
// are looked for: what a changed key says includes that of an unknown one, and a
// host that refused to sign the user in may close the connection.
var sshMessages = []struct {
	failure  SSHFailure
	messages []string
}{
	{SSHChangedHostKey, []string{
		"REMOTE HOST IDENTIFICATION HAS CHANGED", "has changed and you have requested strict checking", "REVOKED HOST KEY", "was revoked",
	}},
	{SSHUnknownHostKey, []string{"Host key verification failed", "host key is known for"}},
	{SSHAuthentication, []string{
		"Permission denied (", "Too many authentication failures", "Authentication failed", "no mutual signature algorithm",
		"SSH authentication was cancelled",
	}},
	{SSHUnreachable, []string{
		"Could not resolve hostname", "connect to host", "Connection timed out", "Operation timed out", "Connection refused",
		"No route to host", "Network is unreachable", "Network is down", "Host is down", "Connection closed by",
		"Connection reset by", "kex_exchange_identification", "ssh_exchange_identification", "Timeout, server", "timed out",
		"Broken pipe", "closed by remote host", "shared SSH connection to the host closed",
	}},
}

// lostConnection are the messages of ssh that say that it lost the connection
// while a command ran.
var lostConnection = []string{
	"closed by remote host", "Connection reset by", "Broken pipe", "not responding", "ssh_dispatch_run_fatal", "Connection closed by",
	"shared SSH connection to the host closed",
}

// classifySSH is why ssh failed, from what it said.
func classifySSH(stderr string) SSHFailure {
	for _, one := range sshMessages {
		if containsAny(stderr, one.messages) {
			return one.failure
		}
	}
	return SSHFailed
}

func containsAny(text string, parts []string) bool {
	for _, part := range parts {
		if strings.Contains(text, part) {
			return true
		}
	}
	return false
}

// maxSaid is the most of what ssh said that an SSHError keeps: the end of it,
// which is what says why.
const maxSaid = 2000

// said is what ssh, or the host, said.
func said(output core.ProcessOutput) string {
	message := strings.TrimSpace(strings.ReplaceAll(output.Stderr, "\r", ""))
	if message == "" {
		message = strings.TrimSpace(strings.ReplaceAll(output.Stdout, "\r", ""))
	}
	if message == "" {
		return "ssh exited with code " + strconv.Itoa(output.ExitCode)
	}
	if len(message) > maxSaid {
		message = message[len(message)-maxSaid:]
		if _, rest, found := strings.Cut(message, "\n"); found {
			message = rest
		}
		message = "…\n" + strings.ToValidUTF8(message, "")
	}
	return message
}

// explain turns why looking into the host failed into an SSHError, where it is
// one of ssh or of the system of the host.
func (h *sshHost) explain(ctx context.Context, err error) error {
	var failure *SSHError
	var start *core.ProcessStartError
	var unknown *unknownSystemError
	switch {
	case errors.As(err, &failure):
		// A server of Windows runs the command with cmd or PowerShell, which
		// know no sh.
		if failure.Failure == SSHFailed && failure.exit != 255 && h.isWindows(ctx) {
			failure.Failure = SSHUnsupported
		}
		if failure.Failure == SSHAuthentication {
			h.noteOldClient(ctx, failure)
		}
		return err
	case errors.As(err, &start) && start.Executable == h.program:
		return h.failed(SSHNoClient, start.Error())
	case errors.As(err, &unknown):
		return h.failed(SSHUnsupported, unknown.Error())
	case errors.Is(err, context.DeadlineExceeded):
		return h.failed(SSHUnreachable, "ssh did not answer within "+sshConnectTimeout.String()+".")
	}
	return err
}

// askpassVersion is the version of OpenSSH that first lets the application ask
// for passwords and codes wherever it runs (SSH_ASKPASS_REQUIRE).
const askpassMajor, askpassMinor = 8, 4

var sshVersion = regexp.MustCompile(`OpenSSH(?:_for_Windows)?_([0-9]+)\.([0-9]+)`)

// noteOldClient says in failure, a sign-in that failed on a computer of Windows,
// when its ssh is too old to ask the application for passwords wherever it runs.
// Elsewhere such an ssh runs without a terminal, and asks the application too.
func (h *sshHost) noteOldClient(ctx context.Context, failure *SSHError) {
	const note = "vfox-plus: the ssh of this computer is OpenSSH %d.%d, older than %d.%d, whose passwords and codes may not reach vfox+. Use a key or an agent, or update OpenSSH."
	if h.host.OS != "windows" || strings.Contains(failure.Message, "vfox-plus: the ssh of this computer") {
		return
	}
	t := h.transport()
	output, err := collect(ctx, h.host.Runner, h.program, []string{"-V"}, t.options(nil))
	if err != nil {
		return
	}
	found := sshVersion.FindStringSubmatch(string(output.stderr) + string(output.stdout))
	if found == nil {
		return
	}
	major, _ := strconv.Atoi(found[1])
	minor, _ := strconv.Atoi(found[2])
	if major < askpassMajor || major == askpassMajor && minor < askpassMinor {
		failure.Message = strings.TrimSpace(failure.Message + "\n" + fmt.Sprintf(note, major, minor, askpassMajor, askpassMinor))
	}
}

// isWindows reports whether the host says that it runs Windows, as cmd and
// PowerShell do for `cmd /c ver`.
func (h *sshHost) isWindows(ctx context.Context) bool {
	t := h.transport()
	leave, err := t.enter(ctx)
	if err != nil {
		return false
	}
	defer leave()
	output, err := collect(ctx, t.runner, t.program, append(h.options(), "cmd /c ver"), t.options(nil))
	return err == nil && output.code == 0 && bytes.Contains(output.stdout, []byte("Windows"))
}

// terminalCommand is the command that connects to spec in a terminal of a machine
// of goos.
func terminalCommand(goos string, spec settings.SSHHost) string {
	command := []string{"ssh"}
	if spec.Port != 0 {
		command = append(command, "-p", strconv.Itoa(spec.Port))
	}
	if spec.IdentityFile != "" {
		command = append(command, "-i", terminalWord(goos, spec.IdentityFile))
	}
	return strings.Join(append(command, terminalWord(goos, spec.Destination)), " ")
}

// asciiLetters are the letters and digits of ASCII.
const asciiLetters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// terminalWord quotes word for the shells of a terminal of goos, where it needs
// it: in single quotes, or in the double quotes that cmd and PowerShell read.
func terminalWord(goos, word string) string {
	// Letters, digits, what is not ASCII and these marks stand for themselves.
	plain := "_-.,:/@+=~" + asciiLetters
	if goos == "windows" {
		plain += `\`
	}
	if word != "" && !strings.ContainsFunc(word, func(r rune) bool { return r < 0x80 && !strings.ContainsRune(plain, r) }) {
		return word
	}
	if goos == "windows" {
		return `"` + word + `"`
	}
	return quoteSh(word)
}
