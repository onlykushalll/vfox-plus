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

package shells

import (
	"context"
	"slices"

	"github.com/version-fox/vfox-plus/mygo/core/vfox"
)

// Family is what a shell is, as people tell shells apart on any machine.
type Family string

// The families of shells.
const (
	// FamilyPowerShell is PowerShell 6 and newer, whose program is pwsh.
	FamilyPowerShell Family = "pwsh"
	// FamilyWindowsPowerShell is the PowerShell 5.1 of Windows.
	FamilyWindowsPowerShell Family = "windowsPowerShell"
	// FamilyCommandPrompt is cmd.exe, whose project and session versions of vfox
	// need Clink.
	FamilyCommandPrompt Family = "cmd"
	// FamilyGitBash is the Bash of Git for Windows.
	FamilyGitBash Family = "gitBash"
	// FamilyBash is Bash on Unix.
	FamilyBash Family = "bash"
	// FamilyZsh is Zsh.
	FamilyZsh Family = "zsh"
	// FamilyFish is fish.
	FamilyFish Family = "fish"
	// FamilyNushell is Nushell.
	FamilyNushell Family = "nushell"
	// FamilyWSL is a distribution of the Windows Subsystem for Linux, an
	// environment of its own whose shells are found in it.
	FamilyWSL Family = "wsl"
)

// vfoxShell is the name that `vfox activate` knows the shells of the family by,
// empty for a distribution of WSL.
func (f Family) vfoxShell() string {
	switch f {
	case FamilyPowerShell, FamilyWindowsPowerShell:
		return "pwsh"
	case FamilyCommandPrompt:
		return "clink"
	case FamilyGitBash, FamilyBash:
		return "bash"
	case FamilyZsh:
		return "zsh"
	case FamilyFish:
		return "fish"
	case FamilyNushell:
		return "nushell"
	}
	return ""
}

// State is whether vfox is activated in a shell, so that its new windows use the
// versions that vfox selects.
type State string

// The states of shells.
const (
	// StateActive: the shell activates vfox as it starts.
	StateActive State = "active"
	// StateInactive: it does not. Activate sets it up (see Shell.CanActivate),
	// and the notes say what else is in the way.
	StateInactive State = "inactive"
	// StateNotNeeded: the global versions of vfox reach the shell without any
	// activation, as in cmd on Windows without Clink.
	StateNotNeeded State = "notNeeded"
	// StateUnknown: it cannot be told, such as for a startup file that cannot be
	// read, or for a distribution of WSL, whose shells are found in it.
	StateUnknown State = "unknown"
	// StateNotRunning: an environment that does not run, which finding shells
	// does not start.
	StateNotRunning State = "notRunning"
)

// NoteKind says what a Note is about.
type NoteKind string

// The kinds of notes.
const (
	// NoteExecutionPolicy: PowerShell runs no profile under the execution policy
	// Value; Command allows the profile of the user.
	NoteExecutionPolicy NoteKind = "executionPolicy"
	// NoteLoginFile: terminals start Bash as a login shell, which does not load
	// ~/.bashrc, where the line goes: File is the login file to change, and
	// Command the line that loads ~/.bashrc there.
	NoteLoginFile NoteKind = "loginFile"
	// NoteMintty: in the terminal of Git Bash (mintty), vfox Value takes itself
	// to run without a terminal and asks nothing, so a version has to be named,
	// as in `vfox use nodejs@24.11.1`.
	NoteMintty NoteKind = "mintty"
	// NoteGlobalOnly: only the global versions of vfox reach new windows of cmd
	// without activation; project and session versions need Clink with the script
	// of vfox.
	NoteGlobalOnly NoteKind = "globalOnly"
	// NoteClinkNotStarted: new windows of cmd do not start Clink; Command makes
	// them.
	NoteClinkNotStarted NoteKind = "clinkNotStarted"
	// NoteScriptMissing: the configuration of Nushell reads File, the script of
	// vfox, which is missing; Activate writes it again.
	NoteScriptMissing NoteKind = "scriptMissing"
	// NoteUnreadable: the startup file File cannot be read, for the reason Value.
	NoteUnreadable NoteKind = "unreadable"
	// NoteZDotDir: File sets ZDOTDIR, where Zsh reads its startup files, in a way
	// that cannot be worked out without running Zsh.
	NoteZDotDir NoteKind = "zdotdir"
	// NoteMinimumVersion, of an Offer: vfox works with version Value of it, or
	// newer.
	NoteMinimumVersion NoteKind = "minimumVersion"
	// NoteCommunityPackage, of an Offer: the package of the command is kept by the
	// community of the distribution, and may be older than the latest.
	NoteCommunityPackage NoteKind = "communityPackage"
	// NoteMicrosoftRepository, of an Offer: the distribution takes it from the
	// package repository of Microsoft, which the page says how to add.
	NoteMicrosoftRepository NoteKind = "microsoftRepository"
)

// Note is something about a shell, or an offer of one, that a person should know.
// The interface says it in their language.
type Note struct {
	Kind NoteKind `json:"kind"`
	// File is the file that the note is about, if it is about one.
	File string `json:"file,omitempty"`
	// Command is what solves it, if a command does.
	Command string `json:"command,omitempty"`
	// Value is what the note is about, such as an execution policy.
	Value string `json:"value,omitempty"`
}

// blocking reports whether the note keeps vfox from being activated although a
// file may activate it.
func (n Note) blocking() bool {
	switch n.Kind {
	case NoteExecutionPolicy, NoteLoginFile, NoteScriptMissing, NoteClinkNotStarted:
		return true
	}
	return false
}

// Finder finds the shells of a machine and activates vfox in them, as Machine
// does.
type Finder interface {
	// Detect finds the shells of the machine and those that it lacks (see
	// Machine.Detect).
	Detect(ctx context.Context) (Detection, error)
	// Activate activates vfox in a shell that Detect found (see
	// Machine.Activate).
	Activate(ctx context.Context, shell Shell) (Result, error)
}

// Detection is what finding the shells of a machine found.
type Detection struct {
	// Shells are the shells of the machine, the default one first.
	Shells []Shell `json:"shells"`
	// Available are the shells that vfox works with and that the machine lacks,
	// and on Windows Clink for a Command Prompt without it, with where to get them
	// (see Offers).
	Available []Offer `json:"available,omitempty"`
}

// Shell is a shell of a machine, or on Windows a distribution of WSL, which is an
// environment of its own.
type Shell struct {
	// ID names the shell among those of its machine, the same at every
	// detection: such as "cmd", "bash:/usr/bin/bash" or "wsl:Ubuntu".
	ID string `json:"id"`
	// Family is what the shell is.
	Family Family `json:"family"`
	// Name is what it is called, such as "Windows PowerShell" or "Git Bash".
	Name string `json:"name"`
	// Path is its program.
	Path string `json:"path,omitempty"`
	// Version is its version, where finding it out is cheap.
	Version string `json:"version,omitempty"`
	// Default marks the login shell of the person, or on Windows the shell to
	// offer first. Detect lists it first.
	Default bool `json:"default,omitempty"`
	// VfoxShell is the name that `vfox activate` knows the shell by (bash, zsh,
	// pwsh, fish, clink or nushell), empty for a distribution of WSL.
	VfoxShell string `json:"vfoxShell,omitempty"`
	// Kind says what Command is for, as in vfox.Activation; empty for a
	// distribution of WSL.
	Kind vfox.ActivationKind `json:"kind,omitempty"`
	// File is the startup file that takes the line of an activation, or that the
	// once command of Nushell changes, or where the script of Clink goes. It is
	// empty where it cannot be told.
	File string `json:"file,omitempty"`
	// Command is the line for File, the command of Nushell to run once, or the
	// command that shows where the script of Clink goes.
	Command string `json:"command,omitempty"`
	// URL is the script of Clink.
	URL string `json:"url,omitempty"`
	// State is whether vfox is activated.
	State State `json:"state"`
	// ActivatedIn is the file that activates vfox, when one does, even where the
	// shell does not read it (see the notes).
	ActivatedIn string `json:"activatedIn,omitempty"`
	// Notes are what else a person should know.
	Notes []Note `json:"notes,omitempty"`
	// Environment is the ID of the environment (env.Info.ID) of a distribution of
	// WSL, in which its shells are found.
	Environment string `json:"environment,omitempty"`
}

// NoteOf is the note of the shell of a kind, if it has one.
func (s Shell) NoteOf(kind NoteKind) (Note, bool) {
	for _, note := range s.Notes {
		if note.Kind == kind {
			return note, true
		}
	}
	return Note{}, false
}

// CanActivate reports whether Activate changes the shell: vfox is not activated in
// it, no file of it activates vfox yet (or the script that the configuration of
// Nushell reads is missing), and the application writes its activation. The
// activation of Clink is the person's to make.
func (s Shell) CanActivate() bool {
	if s.State != StateInactive || s.File == "" || (s.Kind != vfox.ActivationStartup && s.Kind != vfox.ActivationOnce) {
		return false
	}
	_, missing := s.NoteOf(NoteScriptMissing)
	return s.ActivatedIn == "" || missing
}

// Blocked reports whether something keeps the activation from taking effect, which
// a note says.
func (s Shell) Blocked() bool { return slices.ContainsFunc(s.Notes, Note.blocking) }

// newShell is a shell of a family, called name, whose program is at path, with the
// activation that vfox has for the family.
func newShell(family Family, name, path string) Shell {
	activation, _ := vfox.ActivationOf(family.vfoxShell())
	return Shell{
		Family: family, Name: name, Path: path, VfoxShell: activation.Shell, Kind: activation.Kind,
		Command: activation.Command, URL: activation.URL, State: StateUnknown,
	}
}

// defaultFirst moves the default shell to the front and keeps the order of the
// others.
func defaultFirst(shells []Shell) []Shell {
	if i := slices.IndexFunc(shells, func(s Shell) bool { return s.Default }); i > 0 {
		chosen := shells[i]
		shells = slices.Insert(slices.Delete(shells, i, i+1), 0, chosen)
	}
	return shells
}
