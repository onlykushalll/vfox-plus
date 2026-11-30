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

// Package vfoxinstall installs the vfox command line tool of the latest release
// into the folder of the user, on a machine that has none: it picks the archive
// of the release for the machine, downloads it, checks it against the SHA-256
// that GitHub publishes for it, and takes the program out of it, which an
// environment then writes where its user's programs go. It runs nothing of the
// release and needs no administrator (see
// docs/en/dev/vfox-cli-contract.md#installing-vfox).
package vfoxinstall

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/version-fox/vfox-plus/mygo/core/update"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
)

// Repository is the GitHub repository of vfox, and LatestAPI the endpoint of its
// newest release.
const (
	Repository = "version-fox/vfox"
	LatestAPI  = "https://api.github.com/repos/" + Repository + "/releases/latest"
)

// maxProgram is the largest program that is taken out of an archive: vfox is a
// program of about 15 MB.
const maxProgram = 200 << 20

// ErrUnsupportedPlatform reports a machine that vfox publishes no archive for.
var ErrUnsupportedPlatform = errors.New("vfox publishes no release for this machine")

// architectures are the names that vfox gives the architectures of GOARCH.
var architectures = map[string]string{
	"386": "i386", "amd64": "x86_64", "arm": "armv7", "arm64": "aarch64", "loong64": "loong64",
}

// AssetName is the name of the archive of the release version for a machine of
// goos and goarch, as GOOS and GOARCH name them.
func AssetName(version, goos, goarch string) (string, error) {
	system, extension := goos, ".tar.gz"
	arch := architectures[goarch]
	switch goos {
	case "linux":
	case "darwin":
		system = "macos"
		if goarch != "amd64" && goarch != "arm64" {
			arch = ""
		}
	case "windows":
		extension = ".zip"
		if goarch != "386" && goarch != "amd64" && goarch != "arm64" {
			arch = ""
		}
	default:
		arch = ""
	}
	if arch == "" {
		return "", fmt.Errorf("%w: %s/%s", ErrUnsupportedPlatform, goos, goarch)
	}
	return "vfox_" + version + "_" + system + "_" + arch + extension, nil
}

// Directory is the folder of the user that vfox is installed into on a machine of
// goos with environment: `~/.local/bin`, or `%LOCALAPPDATA%\Programs\vfox` on
// Windows, both of which the application searches for vfox. It is written as the
// machine writes paths.
func Directory(goos string, environment map[string]string) (string, error) {
	if goos == "windows" {
		for name, value := range environment {
			if strings.EqualFold(name, "LOCALAPPDATA") && value != "" {
				return strings.TrimRight(value, `\/`) + `\Programs\vfox`, nil
			}
		}
		return "", errors.New("the folder of the local data of the user is not known (LOCALAPPDATA)")
	}
	home := environment["HOME"]
	if !strings.HasPrefix(home, "/") {
		return "", errors.New("the home folder of the user is not known (HOME)")
	}
	return strings.TrimRight(home, "/") + "/.local/bin", nil
}

// Release is a release of vfox, and its archive for a machine.
type Release struct {
	// Version is that of the release, such as 1.1.0, and Page its page on
	// GitHub.
	Version, Page string
	// Asset is the archive for the machine.
	Asset update.Asset
}

// Pick takes the archive for a machine of goos and goarch from a release of
// vfox, which must be one that the application supports.
func Pick(release update.Release, goos, goarch string) (Release, error) {
	version := release.Version()
	if !vfox.IsSupportedVersion(version) {
		return Release{}, fmt.Errorf("the latest release, vfox %s, is older than vfox %s, which vfox+ needs", version, vfox.MinimumVfoxVersion)
	}
	name, err := AssetName(version, goos, goarch)
	if err != nil {
		return Release{}, err
	}
	for _, asset := range release.Assets {
		if asset.Name == name {
			if !strings.HasPrefix(asset.Digest, "sha256:") {
				return Release{}, fmt.Errorf("GitHub publishes no SHA-256 for %s, so it is not installed", name)
			}
			return Release{Version: version, Page: release.Page, Asset: asset}, nil
		}
	}
	return Release{}, fmt.Errorf("%w: the release %s has no %s", ErrUnsupportedPlatform, release.Tag, name)
}

// Extract takes the program of vfox out of the archive at path, a .tar.gz or a
// .zip of a release for a machine of goos.
func Extract(path, goos string) ([]byte, error) {
	program := vfox.ExecutableName(goos)
	// The archives hold a folder of their name with the program and its documents.
	wanted := func(name string) bool {
		name = strings.TrimPrefix(name, "./")
		_, file, nested := strings.Cut(name, "/")
		return name == program || nested && file == program
	}
	if goos == "windows" {
		archive, err := zip.OpenReader(path)
		if err != nil {
			return nil, err
		}
		defer func() { _ = archive.Close() }()
		for _, file := range archive.File {
			if !file.Mode().IsRegular() || !wanted(file.Name) {
				continue
			}
			content, err := file.Open()
			if err != nil {
				return nil, err
			}
			defer func() { _ = content.Close() }()
			return readProgram(content)
		}
		return nil, fmt.Errorf("the archive holds no %s", program)
	}
	file, err := os.Open(path) //nolint:gosec // The archive that was downloaded and checked.
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	compressed, err := gzip.NewReader(file)
	if err != nil {
		return nil, err
	}
	archive := tar.NewReader(compressed)
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("the archive holds no %s", program)
		}
		if err != nil {
			return nil, err
		}
		if header.Typeflag == tar.TypeReg && wanted(header.Name) {
			return readProgram(archive)
		}
	}
}

func readProgram(reader io.Reader) ([]byte, error) {
	var content bytes.Buffer
	n, err := io.Copy(&content, io.LimitReader(reader, maxProgram+1))
	if err != nil {
		return nil, err
	}
	if n > maxProgram {
		return nil, errors.New("the program in the archive is larger than vfox is")
	}
	return content.Bytes(), nil
}

// Command is a way to install vfox with a package manager, which the person runs
// in a terminal of the machine.
type Command struct {
	// Manager is the package manager, such as winget or apt.
	Manager string
	// Script is what runs there, one command to a line.
	Script string
	// Unsigned reports that the repository of vfox that the commands add signs no
	// packages, which the person should know.
	Unsigned bool
}

// commands are the ways of the documentation of vfox
// (https://vfox.dev/guides/quick-start.html), by package manager.
var commands = []struct {
	systems  []string
	programs []string
	command  Command
}{
	{[]string{"windows"}, []string{"winget"}, Command{Manager: "winget", Script: "winget install --id version-fox.vfox -e"}},
	{[]string{"windows"}, []string{"scoop"}, Command{Manager: "Scoop", Script: "scoop install vfox"}},
	{[]string{"darwin", "linux"}, []string{"brew"}, Command{Manager: "Homebrew", Script: "brew install vfox"}},
	{[]string{"linux"}, []string{"apt-get"}, Command{Manager: "apt", Unsigned: true, Script: `echo "deb [trusted=yes lang=none] https://apt.fury.io/versionfox/ /" | sudo tee /etc/apt/sources.list.d/versionfox.list
sudo apt-get update
sudo apt-get install vfox`}},
	{[]string{"linux"}, []string{"dnf", "yum"}, Command{Manager: "dnf", Unsigned: true, Script: `printf '[vfox]\nname=VersionFox Repo\nbaseurl=https://yum.fury.io/versionfox/\nenabled=1\ngpgcheck=0\n' | sudo tee /etc/yum.repos.d/versionfox.repo
sudo dnf install vfox`}},
	{[]string{"linux"}, []string{"yay", "paru"}, Command{Manager: "AUR", Script: "yay -S vfox-bin"}},
}

// Programs are the programs of package managers that Commands asks about, by
// operating system.
func Programs(goos string) []string {
	var programs []string
	for _, c := range commands {
		for _, system := range c.systems {
			if system == goos {
				programs = append(programs, c.programs...)
			}
		}
	}
	return programs
}

// Commands are the ways to install vfox with the package managers that a machine
// of goos has, which has tells.
func Commands(goos string, has func(program string) bool) []Command {
	var found []Command
	for _, c := range commands {
		for _, system := range c.systems {
			if system != goos {
				continue
			}
			for _, program := range c.programs {
				if !has(program) {
					continue
				}
				command := c.command
				switch program {
				case "yum":
					command.Manager, command.Script = "yum", strings.Replace(command.Script, "sudo dnf ", "sudo yum ", 1)
				case "paru":
					command.Script = "paru -S vfox-bin"
				}
				found = append(found, command)
				break
			}
		}
	}
	return found
}
