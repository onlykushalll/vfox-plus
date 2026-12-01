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

package installs

// The sources that the interfaces name in words of their own language: what
// every system installs, what a person installed by hand, the installers that
// their makers ship, and what a plugin alone found.
const (
	SourceSystem    = "system"
	SourceManual    = "manual"
	SourceInstaller = "installer"
	SourcePlugin    = "vfox"
)

// sourceNames are the names of the sources that tools and distributions give
// themselves, the same in every language.
var sourceNames = map[string]string{
	"apt": "apt", "apt-llvm": "apt.llvm.org", "asdf": "asdf", "chocolatey": "Chocolatey", "conda": "Conda",
	"deno-install": "deno_install", "dotnet-install": "dotnet-install", "dvm": "dvm", "elixir-install": "Elixir install.sh",
	"flutter": "Flutter", "fnm": "fnm", "fvm": "FVM", "go-dl": "golang.org/dl", "go-toolchain": "GOTOOLCHAIN", "goenv": "goenv",
	"golang-org": "go.dev", "gradle": "Gradle", "gradle-wrapper": "Gradle Wrapper", "gvm": "gvm", "homebrew": "Homebrew",
	"intellij": "IntelliJ IDEA", "jabba": "Jabba", "kiex": "kiex", "kitware": "Kitware", "laragon": "Laragon", "llvm": "LLVM",
	"macports": "MacPorts", "maven-wrapper": "Maven Wrapper", "mise": "mise", "n": "n", "nodenv": "nodenv", "nvm": "nvm", "nvm-windows": "nvm-windows",
	"phpbrew": "phpbrew", "phpenv": "phpenv", "pnpm": "pnpm", "puro": "Puro", "pyenv": "pyenv", "python-org": "python.org",
	"scoop": "Scoop", "sdkman": "SDKMAN!", "snap": "Snap", "uv": "uv", "visual-studio": "Visual Studio", "volta": "Volta",
	"xampp": "XAMPP", "zigup": "zigup", "zvm": "zvm",
}

// SourceName is the name of the source id in every language, and false for one
// that the interfaces name in their own words (such as SourceSystem). A source
// that is not known, such as one of a profile of the user, is named by its id.
func SourceName(id string) (string, bool) {
	switch id {
	case SourceSystem, SourceManual, SourceInstaller, SourcePlugin:
		return "", false
	}
	if name, ok := sourceNames[id]; ok {
		return name, true
	}
	return id, true
}
