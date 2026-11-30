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

package shells_test

import (
	"encoding/base64"
	"reflect"
	"slices"
	"strings"
	"testing"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/shells"
)

// The pages that the offers name.
const (
	bashPage          = "https://www.gnu.org/software/bash/"
	zshPage           = "https://zsh.sourceforge.io/"
	fishPage          = "https://fishshell.com/"
	powerShellPage    = "https://learn.microsoft.com/powershell/scripting/install/install-powershell"
	powerShellUbuntu  = "https://learn.microsoft.com/powershell/scripting/install/install-ubuntu"
	powerShellDebian  = "https://learn.microsoft.com/powershell/scripting/install/install-debian"
	powerShellRHEL    = "https://learn.microsoft.com/powershell/scripting/install/install-rhel"
	nushellPage       = "https://www.nushell.sh/book/installation.html"
	gitForWindowsPage = "https://gitforwindows.org/"
	clinkPage         = "https://chrisant996.github.io/clink/"
)

// offer is an offer with the pages and commands that are wanted.
func offer(id shells.OfferID, name, url string, command string, notes ...shells.Note) shells.Offer {
	result := shells.Offer{ID: id, Name: name, URL: url, Notes: notes}
	if command != "" {
		result.Commands = []string{command}
	}
	return result
}

// atLeast says that vfox works with a version of a shell, or newer.
func atLeast(version string) shells.Note {
	return shells.Note{Kind: shells.NoteMinimumVersion, Value: version}
}

var (
	community = shells.Note{Kind: shells.NoteCommunityPackage}
	microsoft = shells.Note{Kind: shells.NoteMicrosoftRepository}
)

// wantOffers compares the offers of a detection with those that are wanted.
func wantOffers(t *testing.T, got []shells.Offer, want ...shells.Offer) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("offered\n%+v\nwant\n%+v", got, want)
	}
}

func TestWindowsIsOfferedWhatItLacks(t *testing.T) {
	clink := offer(shells.OfferClink, "Clink", clinkPage, "winget install --id chrisant996.Clink -e", atLeast("1.3.10"))
	// The runner of newWindows has every shell but Clink, which Command Prompt
	// takes vfox through.
	w := newWindows()
	wantOffers(t, detection(t, w.machine).Available, clink)

	// Windows PowerShell and Command Prompt come with Windows: the others are
	// offered, in this order, and neither Zsh nor fish.
	for _, program := range []string{powerShell7, gitBash, nushell} {
		w.disk.remove(program)
	}
	w.machine.Distributions = nil
	wantOffers(t, detection(t, w.machine).Available,
		offer(shells.OfferPowerShell, "PowerShell 7", powerShellPage, "winget install --id Microsoft.PowerShell --source winget"),
		offer(shells.OfferGitBash, "Git Bash", gitForWindowsPage, "winget install --id Git.Git -e --source winget"),
		offer(shells.OfferNushell, "Nushell", nushellPage, "winget install Nushell.Nushell", atLeast("0.106.0")),
		clink,
	)

	// Clink that is installed is not offered, whether it activates vfox or not.
	withClink(w, "")
	if got := offered(detection(t, w.machine).Available); slices.Contains(got, shells.OfferClink) {
		t.Errorf("an installed Clink is offered: %q", got)
	}

	// Without a Command Prompt there is nothing for Clink to do.
	w = newWindows()
	w.disk.remove(commandPrompt)
	wantOffers(t, detection(t, w.machine).Available)

	// A distribution of WSL is no shell of Windows: it keeps nothing from being
	// offered.
	w = newWindows()
	w.disk.remove(gitBash)
	if got := offered(detection(t, w.machine).Available); !reflect.DeepEqual(got, []shells.OfferID{shells.OfferGitBash, shells.OfferClink}) {
		t.Errorf("got %q", got)
	}
}

// release is /etc/os-release of a distribution with the lines.
func release(lines ...string) string { return strings.Join(lines, "\n") + "\n" }

func TestLinuxAndMacOSAreOfferedWhatTheyLack(t *testing.T) {
	// A machine that has every shell is offered none.
	u := newUnix("linux")
	wantOffers(t, detection(t, u.machine).Available)

	for _, program := range []string{
		"/usr/bin/bash", "/bin/bash", "/opt/shells/bash", "/usr/bin/zsh", "/bin/zsh", "/usr/bin/fish",
		"/usr/local/bin/nu", "/usr/local/bin/pwsh",
	} {
		u.disk.remove(program)
	}
	ubuntu := release(`PRETTY_NAME="Ubuntu 26.04"`, "NAME=Ubuntu", "ID=ubuntu", "ID_LIKE=debian", `VERSION_ID="26.04"`)
	for _, c := range []struct {
		name, release string
		root          bool
		// manager is the command of a package manager, with %s for the name of the
		// package; empty where only the page says how.
		manager string
		// fish reports that the package manager has fish.
		fish           bool
		powerShell     string
		powerShellNote []shells.Note
		powerShellOne  string
	}{
		{"Ubuntu", ubuntu, false, "sudo apt install %s", true, powerShellUbuntu, []shells.Note{microsoft}, ""},
		{"Ubuntu as root", ubuntu, true, "apt install %s", true, powerShellUbuntu, []shells.Note{microsoft}, ""},
		{"Linux Mint", release("ID=linuxmint", `ID_LIKE="ubuntu debian"`), false, "sudo apt install %s", true, powerShellUbuntu, []shells.Note{microsoft}, ""},
		{"Debian", release("ID=debian", `VERSION_ID="13"`), false, "sudo apt install %s", true, powerShellDebian, []shells.Note{microsoft}, ""},
		{"Raspberry Pi OS", release("ID=raspbian", "ID_LIKE=debian"), false, "sudo apt install %s", true, powerShellDebian, []shells.Note{microsoft}, ""},
		{"Fedora", release("ID=fedora", "VERSION_ID=43"), false, "sudo dnf install %s", true, powerShellRHEL, []shells.Note{microsoft}, ""},
		{
			"Rocky Linux", release(`ID="rocky"`, `ID_LIKE="rhel centos fedora"`, `VERSION_ID="9.5"`), false,
			"sudo dnf install %s", false, powerShellRHEL,
			[]shells.Note{microsoft}, "",
		},
		{
			"RHEL as root", release(`ID="rhel"`, `ID_LIKE="fedora"`, `VERSION_ID="10.0"`), true,
			"dnf install %s", false, powerShellRHEL, []shells.Note{microsoft}, "",
		},
		{
			"Amazon Linux 2023", release(`ID="amzn"`, `ID_LIKE="fedora"`, `VERSION_ID="2023"`), false,
			"sudo dnf install %s", false, powerShellRHEL, []shells.Note{microsoft}, "",
		},
		// yum, which is not offered, before RHEL 8 and in Amazon Linux 2.
		{
			"Amazon Linux 2", release(`ID="amzn"`, `ID_LIKE="centos rhel fedora"`, `VERSION_ID="2"`), false,
			"", false, powerShellRHEL, []shells.Note{microsoft}, "",
		},
		{
			"CentOS 7", release(`ID="centos"`, `ID_LIKE="rhel fedora"`, `VERSION_ID="7"`), true,
			"", false, powerShellRHEL, []shells.Note{microsoft}, "",
		},
		{
			"Alpine", release("ID=alpine", "VERSION_ID=3.22.1"), true,
			"apk add %s", true, powerShellPage, []shells.Note{community}, "apk add powershell",
		},
		{
			"postmarketOS", release("ID=postmarketos", "ID_LIKE=alpine"), false,
			"apk add %s", true, powerShellPage, []shells.Note{community}, "apk add powershell",
		},
		{"Arch Linux", release("ID=arch"), false, "", false, powerShellPage, nil, ""},
		{"openSUSE", release(`ID="opensuse-leap"`, `ID_LIKE="suse opensuse"`), false, "", false, powerShellPage, nil, ""},
		{"no os-release", "", false, "", false, powerShellPage, nil, ""},
		{"comments and quotes", release("# a comment", "ID='Debian'", "nothing"), false, "sudo apt install %s", true, powerShellDebian, []shells.Note{microsoft}, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			u.disk.remove("/etc/os-release")
			if c.release != "" {
				u.disk.set("/etc/os-release", c.release)
			}
			u.machine.Root = c.root
			command := func(name string) string {
				if c.manager == "" {
					return ""
				}
				return strings.ReplaceAll(c.manager, "%s", name)
			}
			fish := command("fish")
			if !c.fish {
				fish = ""
			}
			wantOffers(t, detection(t, u.machine).Available,
				offer(shells.OfferBash, "Bash", bashPage, command("bash")),
				offer(shells.OfferZsh, "Zsh", zshPage, command("zsh")),
				offer(shells.OfferFish, "fish", fishPage, fish),
				offer(shells.OfferPowerShell, "PowerShell", c.powerShell, c.powerShellOne, c.powerShellNote...),
				// The packages of Nushell of the distributions can be too old.
				offer(shells.OfferNushell, "Nushell", nushellPage, "", atLeast("0.106.0")),
			)
		})
	}

	// /usr/lib/os-release stands in for a missing /etc/os-release.
	u.disk.remove("/etc/os-release")
	u.disk.set("/usr/lib/os-release", "ID=alpine\n")
	if got := detection(t, u.machine).Available[0].Commands; !reflect.DeepEqual(got, []string{"apk add bash"}) {
		t.Errorf("got %q", got)
	}

	// Homebrew installs them on macOS, which needs no os-release; a shell that is
	// there is not offered.
	mac := newUnix("darwin")
	for _, program := range []string{"/usr/bin/fish", "/usr/local/bin/nu", "/usr/local/bin/pwsh"} {
		mac.disk.remove(program)
	}
	mac.disk.set("/etc/os-release", "ID=ubuntu\n")
	wantOffers(t, detection(t, mac.machine).Available,
		offer(shells.OfferFish, "fish", fishPage, "brew install fish"),
		offer(shells.OfferPowerShell, "PowerShell", powerShellPage, "brew install powershell"),
		offer(shells.OfferNushell, "Nushell", nushellPage, "brew install nushell", atLeast("0.106.0")),
	)
}

// The script of another machine says its system: the number of the user, and its
// os-release.
func TestAnotherMachineIsOfferedWhatItLacks(t *testing.T) {
	file := func(path, content string) string {
		return "file\t" + path + "\t" + base64.StdEncoding.EncodeToString([]byte(content)) + "\n"
	}
	for _, c := range []struct {
		name, output string
		command      string
	}{
		{"root of Alpine", "user\t0\nlogin\t/bin/ash\n" + file("/etc/os-release", "ID=alpine\n"), "apk add bash"},
		{"root of Debian", "user\t0\nlogin\t/bin/sh\n" + file("/etc/os-release", "ID=debian\n"), "apt install bash"},
		{"a user of Debian", "user\t1000\nlogin\t/bin/sh\n" + file("/etc/os-release", "ID=debian\n"), "sudo apt install bash"},
		{
			"os-release in /usr/lib", "user\t1000\nlogin\t/bin/sh\nmissing\t/etc/os-release\n" +
				file("/usr/lib/os-release", "ID=fedora\n"), "sudo dnf install bash",
		},
		{"an os-release that cannot be read", "user\t0\nlogin\t/bin/sh\nunreadable\t/etc/os-release\n", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			runner := newRunner(false)
			runner.on("sh", func([]string, core.ProcessOptions) reply { return reply{stdout: c.output} })
			machine := shells.Machine{OS: "linux", Runner: runner, Files: core.LocalFiles{}, Environment: map[string]string{"HOME": "/root"}}
			found := detection(t, machine)
			if len(found.Shells) != 0 || len(found.Available) != 5 {
				t.Fatalf("got %+v", found)
			}
			var want []string
			if c.command != "" {
				want = []string{c.command}
			}
			if got := found.Available[0]; got.ID != shells.OfferBash || !reflect.DeepEqual(got.Commands, want) {
				t.Errorf("got %+v, want %q", got, want)
			}
		})
	}
}

// Offers are made for the system, whatever it runs, from the shells that it has.
func TestTheOffersOfOtherSystems(t *testing.T) {
	got := shells.Offers(shells.System{OS: "freebsd"}, []shells.Shell{{Family: shells.FamilyZsh}, {Family: shells.FamilyBash}})
	wantOffers(t, got,
		offer(shells.OfferFish, "fish", fishPage, ""),
		offer(shells.OfferPowerShell, "PowerShell", powerShellPage, ""),
		offer(shells.OfferNushell, "Nushell", nushellPage, "", atLeast("0.106.0")),
	)
}
