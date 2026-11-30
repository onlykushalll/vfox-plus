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

package vfoxinstall_test

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/version-fox/vfox-plus/mygo/core/update"
	"github.com/version-fox/vfox-plus/mygo/core/vfoxinstall"
)

// The names are those of the archives of vfox 1.1.0.
func TestAssetName(t *testing.T) {
	for _, c := range []struct{ goos, goarch, want string }{
		{"linux", "amd64", "vfox_1.1.0_linux_x86_64.tar.gz"},
		{"linux", "arm64", "vfox_1.1.0_linux_aarch64.tar.gz"},
		{"linux", "arm", "vfox_1.1.0_linux_armv7.tar.gz"},
		{"linux", "386", "vfox_1.1.0_linux_i386.tar.gz"},
		{"linux", "loong64", "vfox_1.1.0_linux_loong64.tar.gz"},
		{"darwin", "arm64", "vfox_1.1.0_macos_aarch64.tar.gz"},
		{"darwin", "amd64", "vfox_1.1.0_macos_x86_64.tar.gz"},
		{"windows", "amd64", "vfox_1.1.0_windows_x86_64.zip"},
		{"windows", "arm64", "vfox_1.1.0_windows_aarch64.zip"},
		{"windows", "386", "vfox_1.1.0_windows_i386.zip"},
		{"windows", "arm", ""},
		{"darwin", "386", ""},
		{"linux", "riscv64", ""},
		{"freebsd", "amd64", ""},
	} {
		got, err := vfoxinstall.AssetName("1.1.0", c.goos, c.goarch)
		if got != c.want || (err == nil) != (c.want != "") || err != nil && !errors.Is(err, vfoxinstall.ErrUnsupportedPlatform) {
			t.Errorf("%s/%s: %q %v, want %q", c.goos, c.goarch, got, err, c.want)
		}
	}
}

func TestDirectory(t *testing.T) {
	for _, c := range []struct {
		goos        string
		environment map[string]string
		want        string
	}{
		{"linux", map[string]string{"HOME": "/home/u/"}, "/home/u/.local/bin"},
		{"darwin", map[string]string{"HOME": "/Users/u"}, "/Users/u/.local/bin"},
		{"linux", map[string]string{"HOME": "u"}, ""},
		{"windows", map[string]string{"LocalAppData": `C:\Users\u\AppData\Local\`}, `C:\Users\u\AppData\Local\Programs\vfox`},
		{"windows", map[string]string{"HOME": "/home/u"}, ""},
	} {
		got, err := vfoxinstall.Directory(c.goos, c.environment)
		if got != c.want || (err == nil) != (c.want != "") {
			t.Errorf("%s %v: %q %v", c.goos, c.environment, got, err)
		}
	}
}

func TestPick(t *testing.T) {
	digest := "sha256:" + strings.Repeat("a", 64)
	release := update.Release{Tag: "v1.2.0", Page: "https://github.com/version-fox/vfox/releases/tag/v1.2.0", Assets: []update.Asset{
		{Name: "vfox_1.2.0_linux_x86_64.tar.gz", Digest: digest},
		{Name: "vfox_1.2.0_linux_aarch64.tar.gz"},
	}}
	picked, err := vfoxinstall.Pick(release, "linux", "amd64")
	if err != nil || picked.Version != "1.2.0" || picked.Page != release.Page || picked.Asset.Name != "vfox_1.2.0_linux_x86_64.tar.gz" {
		t.Errorf("%+v %v", picked, err)
	}
	for _, c := range []struct {
		release update.Release
		arch    string
		want    string
	}{
		{release, "arm64", "SHA-256"},
		{release, "386", "has no"},
		{update.Release{Tag: "v1.0.9"}, "amd64", "older than"},
	} {
		if _, err := vfoxinstall.Pick(c.release, "linux", c.arch); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s %s: %v", c.release.Tag, c.arch, err)
		}
	}
}

func tarball(t *testing.T, entries map[string]string) string {
	t.Helper()
	var packed bytes.Buffer
	compressed := gzip.NewWriter(&packed)
	archive := tar.NewWriter(compressed)
	for _, name := range slices.Sorted(func(yield func(string) bool) {
		for name := range entries {
			if !yield(name) {
				return
			}
		}
	}) {
		content := entries[name]
		header := &tar.Header{Name: name, Mode: 0o755, Size: int64(len(content)), Typeflag: tar.TypeReg}
		if strings.HasSuffix(name, "/") {
			header = &tar.Header{Name: name, Mode: 0o755, Typeflag: tar.TypeDir}
		}
		if err := archive.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if _, err := archive.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err := compressed.Close(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "vfox.tar.gz")
	if err := os.WriteFile(path, packed.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func zipped(t *testing.T, entries map[string]string) string {
	t.Helper()
	var packed bytes.Buffer
	archive := zip.NewWriter(&packed)
	for name, content := range entries {
		file, err := archive.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "vfox.zip")
	if err := os.WriteFile(path, packed.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestExtract(t *testing.T) {
	const folder = "vfox_1.1.0_linux_x86_64/"
	for _, path := range []string{
		tarball(t, map[string]string{folder: "", folder + "LICENSE": "l", folder + "completions/vfox": "no", folder + "vfox": "program"}),
		tarball(t, map[string]string{"./vfox": "program"}),
	} {
		if got, err := vfoxinstall.Extract(path, "linux"); err != nil || string(got) != "program" {
			t.Errorf("%q %v", got, err)
		}
	}
	if _, err := vfoxinstall.Extract(tarball(t, map[string]string{folder + "a/vfox": "deeper", folder + "vfox.md": "no"}), "linux"); err == nil {
		t.Error("an archive without the program is taken")
	}
	windows := zipped(t, map[string]string{"vfox_1.1.0_windows_x86_64/vfox.exe": "windows"})
	if got, err := vfoxinstall.Extract(windows, "windows"); err != nil || string(got) != "windows" {
		t.Errorf("%q %v", got, err)
	}
	if _, err := vfoxinstall.Extract(windows, "linux"); err == nil {
		t.Error("a zip is read as a tarball")
	}
}

func TestCommandsOfThePackageManagersThatThereAre(t *testing.T) {
	has := func(programs ...string) func(string) bool {
		return func(program string) bool { return slices.Contains(programs, program) }
	}
	names := func(commands []vfoxinstall.Command) string {
		var names []string
		for _, c := range commands {
			names = append(names, c.Manager)
		}
		return strings.Join(names, " ")
	}
	for _, c := range []struct {
		goos     string
		programs []string
		want     string
	}{
		{"windows", []string{"winget", "scoop", "brew"}, "winget Scoop"},
		{"darwin", []string{"brew", "apt-get"}, "Homebrew"},
		{"linux", []string{"apt-get", "brew"}, "Homebrew apt"},
		{"linux", []string{"yum", "paru"}, "yum AUR"},
		{"linux", []string{"dnf", "yum"}, "dnf"},
		{"linux", nil, ""},
	} {
		got := vfoxinstall.Commands(c.goos, has(c.programs...))
		if names(got) != c.want {
			t.Errorf("%s %v: %q", c.goos, c.programs, names(got))
		}
		for _, command := range got {
			if command.Unsigned != strings.Contains("apt yum dnf", command.Manager) {
				t.Errorf("%s: unsigned %v", command.Manager, command.Unsigned)
			}
		}
	}
	yum := vfoxinstall.Commands("linux", has("yum"))[0]
	if !strings.HasSuffix(yum.Script, "sudo yum install vfox") || strings.Contains(yum.Script, "dnf") {
		t.Errorf("%q", yum.Script)
	}
	if paru := vfoxinstall.Commands("linux", has("paru"))[0]; paru.Script != "paru -S vfox-bin" {
		t.Errorf("%q", paru.Script)
	}
	if got := vfoxinstall.Programs("linux"); !slices.Equal(got, []string{"brew", "apt-get", "dnf", "yum", "yay", "paru"}) {
		t.Errorf("%q", got)
	}
}
