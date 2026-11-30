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

// The SDKs that a machine has already, which the plugins find and vfox can link
// (see docs/en/dev/vfox-cli-contract.md#sdks-on-the-machine).

package vfox

import (
	"errors"
	"strings"

	core "github.com/version-fox/vfox-plus/mygo/core"
)

// DetectedInstall is an SDK on the machine of vfox that a plugin found and vfox
// can link.
type DetectedInstall struct {
	// Version is the name that vfox would list it under, Path the directory that
	// holds it and Note what the plugin says about it.
	Version, Path, Note string
}

// SkipReason is why vfox does not offer an install that a plugin found.
type SkipReason string

// The reasons.
const (
	// SkipInstalled: a version of that name is installed already.
	SkipInstalled SkipReason = "installed"
	// SkipLinked: its directory is linked as a version already.
	SkipLinked SkipReason = "linked"
	// SkipAlias: an alias of that name names a version, which linking it would
	// break; vfox says so after 1.1.0 (see Client.Link).
	SkipAlias SkipReason = "alias"
	// SkipOther: a reason that the application does not know.
	SkipOther SkipReason = "other"
)

// SkippedInstall is an install that a plugin found and vfox leaves out.
type SkippedInstall struct {
	// Version is the name that the plugin gave it.
	Version string
	// Reason is why it is left out.
	Reason SkipReason
	// Path is its directory, which vfox says of one whose directory is linked
	// already only.
	Path string
	// Existing is the version that stands in its way: the installed version of the
	// same name, the version that its directory is linked as, or the version that
	// the alias of its name names. It is empty for SkipOther.
	Existing string
	// Message is what vfox says of it: `<version>: <why>`.
	Message string
}

// Detection is what the plugin of an SDK finds of it on the machine of vfox, as
// `vfox link --detect <sdk>` lists it.
type Detection struct {
	// Found are the installs that vfox can link: it does not know them yet.
	Found []DetectedInstall
	// Skipped are the installs that vfox leaves out, with why.
	Skipped []SkippedInstall
}

// ErrDetectUnsupported reports that a plugin cannot find SDKs installed
// elsewhere.
var ErrDetectUnsupported = errors.New("the plugin cannot detect SDKs installed elsewhere")

// ErrDetectBrokenOnWindows reports that the detection of a plugin cannot run on
// Windows: the files of vfox 1.1.0 there lack a method that some plugins, java
// and golang among them, read with. A later vfox runs them
// (https://github.com/version-fox/vfox/pull/751); until then, the person links
// the folder by hand.
var ErrDetectBrokenOnWindows = errors.New("vfox 1.1.0 cannot run the detection of this plugin on Windows: link the folder of the SDK by hand")

// brokenDetect is the failure of a detection that ErrDetectBrokenOnWindows
// explains, with what vfox said.
type brokenDetect struct{ failure *VfoxError }

func (e brokenDetect) Error() string { return ErrDetectBrokenOnWindows.Error() }

func (e brokenDetect) Is(target error) bool { return target == ErrDetectBrokenOnWindows }

func (e brokenDetect) Unwrap() error { return e.failure }

// The words of `vfox link --detect`: where its findings start, what it says of
// one that it leaves out, how it asks to be told to link them, and how it says
// that a plugin cannot look.
const (
	detectFound   = "Found:"
	detectSkip    = "Skipping "
	detectConfirm = "Use the -y flag"
	detectCannot  = "cannot detect SDKs installed elsewhere"
	// The reasons of the lines that start with detectSkip.
	skipInstalled = "a version of that name is already installed"
	skipLinked    = " is already linked as "
	skipAlias     = "an alias of that name already points to "
	// The failure of a hook of a plugin, and of a Lua call of something that is
	// not there.
	detectHookError = "plugin [Detect] method error:"
	luaNotAFunction = "attempt to call a non-function object"
)

// Detect lists the SDKs on the machine of vfox that the plugin of sdk finds and
// that vfox does not know yet, without linking any: the Found of Detection.
func (c *Client) Detect(sdk string) ([]DetectedInstall, error) {
	detection, err := c.Detection(sdk)
	return detection.Found, err
}

// Detection asks the plugin of sdk what SDKs are on the machine of vfox, without
// linking any: `vfox link --detect` without --yes lists them, and then ends with
// an error since nobody can confirm it. It may take a while, as plugins look into
// many places and run some of what they find.
//
// It returns ErrDetectUnsupported for a plugin that cannot look, and an error that
// is ErrDetectBrokenOnWindows (and a *VfoxError) where vfox 1.1.0 cannot run the
// plugin on Windows.
func (c *Client) Detection(sdk string) (Detection, error) {
	name, err := checkName(sdk)
	if err != nil {
		return Detection{}, err
	}
	if err := c.supported(); err != nil {
		return Detection{}, err
	}
	args := []string{"link", "--detect", name}
	output, err := c.query(args, true)
	if err != nil {
		return Detection{}, err
	}
	text := core.StripANSI(output.Stdout + "\n" + output.Stderr)
	switch {
	case output.ExitCode == 0 || strings.Contains(text, detectConfirm):
		return ParseDetection(name, output.Stdout), nil
	case strings.Contains(text, detectCannot):
		return Detection{}, ErrDetectUnsupported
	case c.windowsBroken(text):
		return Detection{}, brokenDetect{c.failure(args, output)}
	}
	return Detection{}, c.failure(args, output)
}

// windowsBroken reports whether a detection failed as vfox 1.1.0 does on Windows
// (see ErrDetectBrokenOnWindows).
func (c *Client) windowsBroken(output string) bool {
	c.mu.RLock()
	goos, version := c.config.OS, c.version
	c.mu.RUnlock()
	return goos == "windows" && (version == "" || CompareVersions(version, MinimumVfoxVersion) <= 0) &&
		strings.Contains(output, detectHookError) && strings.Contains(output, luaNotAFunction)
}

// ParseDetection reads the output of `vfox link --detect <sdk>`:
//
//	Skipping 17: a version of that name is already installed
//	Skipping 21.0.4: /usr/lib/jvm/java-21 is already linked as system
//	Found:
//	  java@21  /usr/lib/jvm/java-21  (Temurin)
func ParseDetection(sdk, output string) Detection {
	var detection Detection
	listing := false
	for _, line := range lines(output) {
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == detectFound:
			listing = true
		case !listing:
			if skipped, ok := parseSkipped(trimmed); ok {
				detection.Skipped = append(detection.Skipped, skipped)
			}
		default:
			if install, ok := parseDetectedLine(sdk, trimmed); ok {
				detection.Found = append(detection.Found, install)
			}
		}
	}
	return detection
}

// parseSkipped reads a line that leaves an install out: `Skipping <version>:
// <why>`.
func parseSkipped(line string) (SkippedInstall, bool) {
	message, ok := strings.CutPrefix(line, detectSkip)
	if !ok {
		return SkippedInstall{}, false
	}
	// A version name has no colon, so the first one ends it.
	version, reason, ok := strings.Cut(message, ": ")
	if !ok || version == "" || strings.Contains(version, " ") {
		return SkippedInstall{}, false
	}
	skipped := SkippedInstall{Version: version, Reason: SkipOther, Message: message}
	switch {
	case reason == skipInstalled:
		skipped.Reason, skipped.Existing = SkipInstalled, version
	case strings.HasPrefix(reason, skipAlias):
		skipped.Reason, skipped.Existing = SkipAlias, strings.TrimPrefix(reason, skipAlias)
	default:
		// The path may hold the words too: the last one separates it from the
		// version.
		if i := strings.LastIndex(reason, skipLinked); i > 0 {
			skipped.Reason, skipped.Path, skipped.Existing = SkipLinked, reason[:i], reason[i+len(skipLinked):]
		}
	}
	return skipped, true
}

// parseDetectedLine reads a finding: `<sdk>@<version>  <path>[  (<note>)]`. vfox
// writes the name of the SDK in lower case, whatever it was asked with.
func parseDetectedLine(sdk, line string) (DetectedInstall, bool) {
	if len(line) <= len(sdk) || !strings.EqualFold(line[:len(sdk)], sdk) || line[len(sdk)] != '@' {
		return DetectedInstall{}, false
	}
	version, rest, ok := strings.Cut(line[len(sdk)+1:], "  ")
	if !ok {
		return DetectedInstall{}, false
	}
	install := DetectedInstall{Version: version, Path: strings.TrimSpace(rest)}
	if strings.HasSuffix(install.Path, ")") {
		if i := strings.LastIndex(install.Path, "  ("); i >= 0 {
			install.Path, install.Note = strings.TrimSpace(install.Path[:i]), install.Path[i+3:len(install.Path)-1]
		}
	}
	return install, true
}

// IsValidLinkName reports whether vfox takes name for a version that links to a
// directory (`vfox link <sdk>@<name> <path>`): it becomes the name of a folder
// and is typed in commands, and `latest` means the newest release.
func IsValidLinkName(name string) bool {
	return namePattern.MatchString(name) && name != "latest"
}
