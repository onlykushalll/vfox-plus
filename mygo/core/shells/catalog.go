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

// The shells that vfox works with and that a machine lacks, with where to get
// each: its official page and, where a package manager of the system gives a
// version that vfox works with, the command that installs it (see
// docs/en/dev/vfox-cli-contract.md#shells-that-are-not-installed).

package shells

import (
	"slices"
	"strconv"
	"strings"
)

// OfferID names what an Offer is about, a shell or what a shell needs.
type OfferID string

// The offers.
const (
	OfferBash OfferID = "bash"
	OfferZsh  OfferID = "zsh"
	OfferFish OfferID = "fish"
	// OfferPowerShell is PowerShell 7, whose program is pwsh.
	OfferPowerShell OfferID = "pwsh"
	OfferNushell    OfferID = "nushell"
	// OfferGitBash is Git for Windows, whose Bash is Git Bash.
	OfferGitBash OfferID = "gitBash"
	// OfferClink is Clink, without which Command Prompt takes only the global
	// versions of vfox.
	OfferClink OfferID = "clink"
)

// Offer is a shell, or what a shell needs, that vfox works with and that a machine
// lacks, with where to get it.
type Offer struct {
	// ID names it, the same on every machine.
	ID OfferID `json:"id"`
	// Name is what it is called, such as "PowerShell 7" or "Clink".
	Name string `json:"name"`
	// URL is its official page, which says how to download it.
	URL string `json:"url"`
	// Commands install it with a package manager of the system; there are none
	// where only the page says how.
	Commands []string `json:"commands,omitempty"`
	// Notes are what else a person should know before installing it: see
	// NoteMinimumVersion, NoteCommunityPackage and NoteMicrosoftRepository.
	Notes []Note `json:"notes,omitempty"`
}

// System is what decides which shells a machine lacks and how it installs them.
type System struct {
	// OS is its operating system, as runtime.GOOS names it.
	OS string
	// Release is what /etc/os-release says, on Linux; empty where it cannot be
	// read, which leaves the offers without commands.
	Release string
	// Root reports that the commands run as root there, so that the package
	// manager needs no sudo.
	Root bool
	// Clink reports that Clink is installed, on Windows.
	Clink bool
}

// The oldest versions that vfox works with.
const (
	nushellMinimum = "0.106.0"
	clinkMinimum   = "1.3.10"
)

// The official pages to download from.
const (
	bashPage    = "https://www.gnu.org/software/bash/"
	zshPage     = "https://zsh.sourceforge.io/"
	fishPage    = "https://fishshell.com/"
	nushellPage = "https://www.nushell.sh/book/installation.html"
	gitPage     = "https://gitforwindows.org/"
	clinkPage   = "https://chrisant996.github.io/clink/"

	// The pages of Microsoft on installing PowerShell: the general one, and those
	// of the distributions of Linux that take it from the repository of Microsoft.
	powerShellDocs     = "https://learn.microsoft.com/powershell/scripting/install/"
	powerShellPage     = powerShellDocs + "install-powershell"
	powerShellOnUbuntu = powerShellDocs + "install-ubuntu"
	powerShellOnDebian = powerShellDocs + "install-debian"
	powerShellOnRHEL   = powerShellDocs + "install-rhel"
)

// The commands of WinGet, the package manager of Windows.
const (
	powerShellCommand = "winget install --id Microsoft.PowerShell --source winget"
	nushellCommand    = "winget install Nushell.Nushell"
	gitCommand        = "winget install --id Git.Git -e --source winget"
	clinkCommand      = "winget install --id chrisant996.Clink -e"
)

// Offers are the shells that vfox works with and that a machine of system lacks,
// found being the shells that it has, and on Windows Clink for a Command Prompt
// that is without it; in the order to offer them. There is no Zsh and no fish on
// Windows.
func Offers(system System, found []Shell) []Offer {
	has := func(family Family) bool {
		return slices.ContainsFunc(found, func(s Shell) bool { return s.Family == family })
	}
	if system.OS == "windows" {
		return windowsOffers(system, has)
	}
	return unixOffers(system, has)
}

// windowsOffers are the offers of Windows, whose package manager is WinGet.
func windowsOffers(system System, has func(Family) bool) []Offer {
	var offers []Offer
	offer := func(o Offer, command string) {
		o.Commands = []string{command}
		offers = append(offers, o)
	}
	if !has(FamilyPowerShell) {
		offer(Offer{ID: OfferPowerShell, Name: "PowerShell 7", URL: powerShellPage}, powerShellCommand)
	}
	if !has(FamilyGitBash) {
		offer(Offer{ID: OfferGitBash, Name: "Git Bash", URL: gitPage}, gitCommand)
	}
	if !has(FamilyNushell) {
		offer(Offer{ID: OfferNushell, Name: "Nushell", URL: nushellPage, Notes: needs(nushellMinimum)}, nushellCommand)
	}
	if has(FamilyCommandPrompt) && !system.Clink {
		offer(Offer{ID: OfferClink, Name: "Clink", URL: clinkPage, Notes: needs(clinkMinimum)}, clinkCommand)
	}
	return offers
}

// unixOffers are the offers of Linux and macOS.
func unixOffers(system System, has func(Family) bool) []Offer {
	release := parseOSRelease(system.Release)
	manager := ""
	switch system.OS {
	case "darwin":
		manager = "brew"
	case "linux":
		manager = release.manager()
	}
	install := func(name string) []string { return installCommands(manager, system.Root, name) }
	var offers []Offer
	if !has(FamilyBash) {
		offers = append(offers, Offer{ID: OfferBash, Name: "Bash", URL: bashPage, Commands: install("bash")})
	}
	if !has(FamilyZsh) {
		offers = append(offers, Offer{ID: OfferZsh, Name: "Zsh", URL: zshPage, Commands: install("zsh")})
	}
	if !has(FamilyFish) {
		fish := Offer{ID: OfferFish, Name: "fish", URL: fishPage, Commands: install("fish")}
		// RHEL and its kin have no fish of their own, unlike Fedora.
		if manager == "dnf" && release.id != "fedora" {
			fish.Commands = nil
		}
		offers = append(offers, fish)
	}
	if !has(FamilyPowerShell) {
		offers = append(offers, powerShellOffer(system, release, manager))
	}
	if !has(FamilyNushell) {
		nushell := Offer{ID: OfferNushell, Name: "Nushell", URL: nushellPage, Notes: needs(nushellMinimum)}
		// The packages of the distributions of Linux can be older than vfox needs;
		// the page names the repositories of Nushell.
		if manager == "brew" {
			nushell.Commands = install("nushell")
		}
		offers = append(offers, nushell)
	}
	return offers
}

// powerShellOffer is PowerShell on Linux and macOS: a command of Homebrew or of
// Alpine, and elsewhere the page that says how the repository of Microsoft is added.
func powerShellOffer(system System, release osRelease, manager string) Offer {
	offer := Offer{ID: OfferPowerShell, Name: "PowerShell", URL: powerShellPage}
	switch {
	case manager == "brew":
		offer.Commands = installCommands(manager, system.Root, "powershell")
	case manager == "apk":
		offer.Commands = installCommands(manager, system.Root, "powershell")
		offer.Notes = []Note{{Kind: NoteCommunityPackage}}
	case system.OS == "linux":
		if page := release.powerShellPage(); page != "" {
			offer.URL = page
			offer.Notes = []Note{{Kind: NoteMicrosoftRepository}}
		}
	}
	return offer
}

// needs says that vfox works with version of a shell, or newer.
func needs(version string) []Note { return []Note{{Kind: NoteMinimumVersion, Value: version}} }

// installCommands are the command that installs the package called name with the
// package manager, which apt and dnf need sudo for unless the commands run as
// root; none for no manager.
func installCommands(manager string, root bool, name string) []string {
	switch manager {
	case "brew":
		return []string{"brew install " + name}
	case "apk":
		return []string{"apk add " + name}
	case "apt", "dnf":
		command := manager + " install " + name
		if !root {
			command = "sudo " + command
		}
		return []string{command}
	}
	return nil
}

// releaseFiles are where a distribution of Linux says what it is, the first that is
// there (os-release(5)).
var releaseFiles = []string{"/etc/os-release", "/usr/lib/os-release"}

// osRelease is what /etc/os-release says of a distribution of Linux.
type osRelease struct {
	// id names it, and version is its VERSION_ID.
	id, version string
	// like are the distributions that it is like, as ID_LIKE names them.
	like []string
}

// parseOSRelease reads what /etc/os-release holds: assignments of a shell, whose
// values may be quoted.
func parseOSRelease(content string) osRelease {
	var r osRelease
	for line := range strings.Lines(content) {
		name, value, found := strings.Cut(strings.TrimSpace(line), "=")
		if !found {
			continue
		}
		value = strings.Trim(value, `"'`)
		switch name {
		case "ID":
			r.id = strings.ToLower(value)
		case "ID_LIKE":
			r.like = strings.Fields(strings.ToLower(value))
		case "VERSION_ID":
			r.version = value
		}
	}
	return r
}

// is reports whether the distribution is one of names, or says that it is like one.
func (r osRelease) is(names ...string) bool {
	return slices.ContainsFunc(names, func(name string) bool { return r.id == name || slices.Contains(r.like, name) })
}

// manager is the package manager of the distribution, empty where it cannot be
// told.
func (r osRelease) manager() string {
	switch {
	case r.is("alpine"):
		return "apk"
	case r.is("debian", "ubuntu"):
		return "apt"
	case r.is("fedora", "rhel", "centos"):
		// RHEL and its kin before version 8, and Amazon Linux 2, have yum, not dnf.
		major, _, _ := strings.Cut(r.version, ".")
		if number, err := strconv.Atoi(major); err == nil && number < 8 && r.id != "fedora" {
			return ""
		}
		return "dnf"
	}
	return ""
}

// powerShellPage is the page of Microsoft on installing PowerShell on the
// distribution, empty where there is none for it.
func (r osRelease) powerShellPage() string {
	switch {
	case r.is("ubuntu"):
		return powerShellOnUbuntu
	case r.is("debian"):
		return powerShellOnDebian
	case r.is("fedora", "rhel", "centos"):
		return powerShellOnRHEL
	}
	return ""
}
