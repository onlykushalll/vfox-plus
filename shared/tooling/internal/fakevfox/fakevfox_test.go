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

package fakevfox

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDecodePercentB(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"empty", "", ""},
		{"plain", "vfox version 1.1.0\n", "vfox version 1.1.0\n"},
		{"double backslash", `a\\b`, `a\b`},
		{"escaped backslash before n", `\\n`, "\\n"},
		{"newline", `\n`, "\n"},
		{"tab carriage return", `\t\r`, "\t\r"},
		{"bell backspace", `\a\b`, "\a\b"},
		{"escape", `\e\E`, "\x1b\x1b"},
		{"form feed vertical tab", `\f\v`, "\f\v"},
		{"quotes", `\'\"`, "'\""},
		{"hex field separator", `\x1f`, "\x1f"},
		{"hex carriage return", `\x0d`, "\r"},
		{"hex one digit", `\x4`, "\x04"},
		{"hex uppercase", `\x1F`, "\x1f"},
		{"hex no digits kept", `\xYZ`, `\xYZ`},
		{"octal", `\101\12\7`, "A\n\x07"},
		{"octal wraps", `\777`, "\xff"},
		{"unicode", `M\u00e9x`, "Méx"},
		{"terminate", `ab\ccd`, "ab"},
		{"trailing backslash", `a\`, `a\`},
		{"unknown kept", `\q`, `\q`},
		{"round trip", `path\\to\x00dir`, "path\\to\x00dir"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := string(DecodePercentB(tt.input)); got != tt.want {
				t.Errorf("DecodePercentB(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// fixtureEnv points the fake vfox at a temporary fixture directory and sets
// the caller contract environment the dispatch requires.
func fixtureEnv(t *testing.T, dir string) {
	t.Helper()
	t.Setenv("VFOX_PLUS_FIXTURES", dir)
	t.Setenv("NO_COLOR", "1")
	t.Setenv("PWD", "/")
	t.Setenv("__VFOX_PID", "")
	t.Setenv("__VFOX_SHELL", "")
	t.Setenv("VFOX_PLUS_FAKE_DELAY", "0")
}

func writeFixture(t *testing.T, dir, name, stdout, stderr string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name+".stdout"), []byte(stdout), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name+".stderr"), []byte(stderr), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRunCommandVersionAndList(t *testing.T) {
	dir := t.TempDir()
	// Captures escape backslashes and control characters; the fake vfox must
	// decode them back to the bytes vfox printed.
	writeFixture(t, dir, "version", "vfox version 1.1.0\n", "")
	writeFixture(t, dir, "list", `nodejs\\x1f24.11.1\n`, `\x1b[31merr\x1b[0m`+"\n")
	fixtureEnv(t, dir)

	var out, errOut strings.Builder
	if code := runCommand([]string{"--version"}, &out, &errOut); code != 0 {
		t.Fatalf("--version exit code = %d, want 0", code)
	}
	if got, want := out.String(), "vfox version 1.1.0\n"; got != want {
		t.Errorf("--version stdout = %q, want %q", got, want)
	}
	if errOut.String() != "" {
		t.Errorf("--version stderr = %q, want empty", errOut.String())
	}

	out.Reset()
	errOut.Reset()
	if code := runCommand([]string{"list"}, &out, &errOut); code != 0 {
		t.Fatalf("list exit code = %d, want 0", code)
	}
	if got, want := out.String(), "nodejs\\x1f24.11.1\n"; got != want {
		t.Errorf("list stdout = %q, want %q", got, want)
	}
	if got, want := errOut.String(), "\x1b[31merr\x1b[0m\n"; got != want {
		t.Errorf("list stderr = %q, want %q", got, want)
	}
}

func TestRunCommandInstallProgress(t *testing.T) {
	dir := t.TempDir()
	fixtureEnv(t, dir)

	var out, errOut strings.Builder
	code := runCommand([]string{"install", "--yes", "maven@3.9.16"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("install exit code = %d, want 0", code)
	}
	if got, want := out.String(), "Preinstalling maven@3.9.16...\nInstall maven@3.9.16 success!\n"; got != want {
		t.Errorf("install stdout = %q, want %q", got, want)
	}
	var wantErr strings.Builder
	for _, percent := range []int{10, 45, 80, 100} {
		wantErr.WriteString(fmt.Sprintf("\rDownloading... %3d%% [=====>    ]\r", percent))
	}
	if got := errOut.String(); got != wantErr.String() {
		t.Errorf("install stderr = %q, want %q", got, wantErr.String())
	}
}

// rootDirectory is the root of the file system that the temporary directory is on: / on Unix,
// and the root of the drive on Windows, where the application runs the commands that are not
// about a project.
func rootDirectory() string {
	return filepath.VolumeName(os.TempDir()) + string(filepath.Separator)
}

func TestOnlyTheRootOfAFileSystemIsTheRoot(t *testing.T) {
	root := rootDirectory()
	for dir, want := range map[string]bool{
		root:                       true,
		filepath.Join(root, "tmp"): false,
		t.TempDir():                false,
		".":                        false,
		"":                         false,
	} {
		if got := isRoot(dir); got != want {
			t.Errorf("isRoot(%q) = %t, want %t", dir, got, want)
		}
	}
}

func TestRunCommandContract(t *testing.T) {
	dir := t.TempDir()
	fixtureEnv(t, dir)

	t.Run("no color", func(t *testing.T) {
		t.Setenv("NO_COLOR", "0")
		var out, errOut strings.Builder
		if code := runCommand([]string{"--version"}, &out, &errOut); code != exitNoColor {
			t.Errorf("exit code = %d, want %d", code, exitNoColor)
		}
		if got := out.String(); got != "NO_COLOR is not set\n" {
			t.Errorf("stdout = %q", got)
		}
	})

	t.Run("pid leaked", func(t *testing.T) {
		t.Setenv("__VFOX_PID", "123")
		var out, errOut strings.Builder
		if code := runCommand([]string{"--version"}, &out, &errOut); code != exitPIDLeaked {
			t.Errorf("exit code = %d, want %d", code, exitPIDLeaked)
		}
	})

	t.Run("not at root", func(t *testing.T) {
		t.Setenv("PWD", "/somewhere")
		if err := os.Chdir(t.TempDir()); err != nil {
			t.Skipf("cannot change directory: %v", err)
		}
		var out, errOut strings.Builder
		if code := runCommand([]string{"list"}, &out, &errOut); code != exitNotAtRoot {
			t.Errorf("exit code = %d, want %d", code, exitNotAtRoot)
		}
		if got := out.String(); !strings.HasPrefix(got, "not run in the root of the file system: ") {
			t.Errorf("stdout = %q, want to be told where it ran", got)
		}
	})

	t.Run("current in a project", func(t *testing.T) {
		folder := t.TempDir()
		t.Setenv("PWD", folder)
		t.Chdir(folder)
		var out, errOut strings.Builder
		if code := runCommand([]string{"current"}, &out, &errOut); code != exitNotAtRoot {
			t.Errorf("exit code = %d without a .vfox.toml, want %d", code, exitNotAtRoot)
		}
		if err := os.WriteFile(filepath.Join(folder, ".vfox.toml"), []byte("[tools]\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if code := runCommand([]string{"current"}, &out, &errOut); code == exitNotAtRoot {
			t.Errorf("current is refused in a project: %q", out.String())
		}
	})

	t.Run("leaked PWD is ignored for the real root", func(t *testing.T) {
		// The environment PWD leaks in through every launcher layer; only
		// the working directory decides.
		t.Setenv("PWD", "/somewhere")
		if err := os.Chdir(rootDirectory()); err != nil {
			t.Skipf("cannot change to %s: %v", rootDirectory(), err)
		}
		var out, errOut strings.Builder
		if code := runCommand([]string{"config", "--list"}, &out, &errOut); code != 0 {
			t.Errorf("exit code = %d, want 0", code)
		}
	})

	t.Run("empty PWD falls back to working directory", func(t *testing.T) {
		// Like bash, which sets PWD on startup: the application spawns
		// vfox with a clean environment that has no PWD.
		t.Setenv("PWD", "")
		previous, err := os.Getwd()
		if err != nil {
			t.Skipf("cannot read working directory: %v", err)
		}
		if err := os.Chdir(rootDirectory()); err != nil {
			t.Skipf("cannot change to %s: %v", rootDirectory(), err)
		}
		defer func() { _ = os.Chdir(previous) }()
		var out, errOut strings.Builder
		if code := runCommand([]string{"config", "--list"}, &out, &errOut); code != 0 {
			t.Errorf("exit code = %d, want 0", code)
		}
	})

	t.Run("use allowed off root", func(t *testing.T) {
		t.Setenv("PWD", "/somewhere")
		t.Setenv("__VFOX_SHELL", "bash")
		var out, errOut strings.Builder
		if code := runCommand([]string{"use", "--global", "nodejs@24.11.1"}, &out, &errOut); code != 0 {
			t.Errorf("exit code = %d, want 0", code)
		}
		if got := out.String(); got != "Now using nodejs@24.11.1.\n" {
			t.Errorf("stdout = %q", got)
		}
	})

	t.Run("unexpected", func(t *testing.T) {
		var out, errOut strings.Builder
		if code := runCommand([]string{"frobnicate"}, &out, &errOut); code != exitUnexpected {
			t.Errorf("exit code = %d, want %d", code, exitUnexpected)
		}
		if got := errOut.String(); got != "unexpected command: frobnicate\n" {
			t.Errorf("stderr = %q", got)
		}
	})
}

func TestRunCommandDoctorSaysThatItsCallerIsNotActivated(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir, "doctor-json", "healthy\n", "")
	writeFixture(t, dir, "doctor-json-not-activated", "not activated\n", "")
	fixtureEnv(t, dir)
	for _, c := range []struct {
		shell, want string
		code        int
	}{{"", "not activated\n", 1}, {"bash", "healthy\n", 0}} {
		t.Setenv("__VFOX_SHELL", c.shell)
		var out, errOut strings.Builder
		if code := runCommand([]string{"doctor", "--json"}, &out, &errOut); code != c.code || out.String() != c.want {
			t.Errorf("with the shell %q: exit code %d and %q, want %d and %q", c.shell, code, out.String(), c.code, c.want)
		}
	}
}

func TestRunCommandReplaysTheCapturesOfTheProfilePlugins(t *testing.T) {
	dir := t.TempDir()
	plugins := []string{"etcd", "erlang", "deno", "groovy", "scala", "zig", "clang", "elixir", "cmake", "dart", "dotnet", "golang", "gradle", "kotlin", "php"}
	for _, p := range plugins {
		writeFixture(t, dir, "search-"+p, "search-"+p+"\n", "")
		writeFixture(t, dir, "info-"+p, "info-"+p+"\n", "")
	}
	fixtureEnv(t, dir)
	for _, p := range plugins {
		for _, c := range []struct{ command, want string }{
			{"search " + p, "search-" + p + "\n"},
			{"info " + p + " --format {{.Name}}", "info-" + p + "\n"},
		} {
			var out, errOut strings.Builder
			if code := runCommand(strings.Fields(c.command), &out, &errOut); code != 0 || out.String() != c.want {
				t.Errorf("%s: exit %d, stdout %q, want %q", c.command, code, out.String(), c.want)
			}
		}
	}
}

func TestRunCommandReplaysTheCapturesOfJavaAndFlutter(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"search-java", "search-java-tem", "search-java-all", "search-flutter", "info-java", "info-flutter", "search-python", "info-python", "info-maven"} {
		writeFixture(t, dir, name, name+"\n", "")
	}
	fixtureEnv(t, dir)
	infoJava := "info java --format {{.Name}}"
	for _, c := range []struct{ command, want string }{
		{"search java", "search-java\n"},
		{"search java tem", "search-java-tem\n"},
		{"search java all", "search-java-all\n"},
		{"search flutter", "search-flutter\n"},
		{infoJava, "info-java\n"},
		{"info flutter --format {{.Name}}", "info-flutter\n"},
		{"search python", "search-python\n"},
		{"info python --format {{.Name}}", "info-python\n"},
		{"info maven --format {{.Name}}", "info-maven\n"},
	} {
		var out, errOut strings.Builder
		if code := runCommand(strings.Fields(c.command), &out, &errOut); code != 0 || out.String() != c.want {
			t.Errorf("%s: exit %d, stdout %q, want %q", c.command, code, out.String(), c.want)
		}
	}
	// Another distribution is not a capture: the fake answers like it does for any other plugin.
	var out, errOut strings.Builder
	if code := runCommand([]string{"search", "java", "zulu"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "2.1.0 (LTS)") {
		t.Errorf("search java zulu: exit %d, stdout %q", code, out.String())
	}
}

func TestRunCommandListsTheMachineWithPythonWhenAsked(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir, "list", "plain list\n", "")
	writeFixture(t, dir, "current", "plain current\n", "")
	writeFixture(t, dir, "list-profiles", "profiles list\n", "")
	writeFixture(t, dir, "current-profiles", "profiles current\n", "")
	writeFixture(t, dir, "list-python", "python list\n", "")
	writeFixture(t, dir, "current-python", "python current\n", "")
	fixtureEnv(t, dir)
	for _, c := range []struct{ inventory, command, want string }{
		{"", "list", "plain list\n"},
		{"", "current", "plain current\n"},
		{"profiles", "list", "profiles list\n"},
		{"profiles", "current", "profiles current\n"},
		{"python", "list", "python list\n"},
		{"python", "current", "python current\n"},
	} {
		t.Setenv("VFOX_PLUS_FAKE_INVENTORY", c.inventory)
		var out, errOut strings.Builder
		if code := runCommand([]string{c.command}, &out, &errOut); code != 0 || out.String() != c.want {
			t.Errorf("inventory %q, %s: exit %d, stdout %q, want %q", c.inventory, c.command, code, out.String(), c.want)
		}
	}
}

func TestRunCommandListsTheMachineWithJavaAndFlutterWhenAsked(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir, "list", "plain list\n", "")
	writeFixture(t, dir, "current", "plain current\n", "")
	writeFixture(t, dir, "list-profiles", "java list\n", "")
	writeFixture(t, dir, "current-profiles", "java current\n", "")
	fixtureEnv(t, dir)
	for _, c := range []struct{ inventory, command, want string }{
		{"", "list", "plain list\n"},
		{"", "current", "plain current\n"},
		{"profiles", "list", "java list\n"},
		{"profiles", "current", "java current\n"},
		{"other", "list", "plain list\n"},
	} {
		t.Setenv("VFOX_PLUS_FAKE_INVENTORY", c.inventory)
		var out, errOut strings.Builder
		if code := runCommand([]string{c.command}, &out, &errOut); code != 0 || out.String() != c.want {
			t.Errorf("inventory %q, %s: exit %d, stdout %q, want %q", c.inventory, c.command, code, out.String(), c.want)
		}
	}
}

func TestRunCommandPlaysTheMachineWithSDKsOfItsOwnWhenAsked(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"list", "current", "doctor-json", "doctor-json-not-activated"} {
		writeFixture(t, dir, name, "plain "+name+"\n", "")
		writeFixture(t, dir, name+"-system", "system "+name+"\n", "")
	}
	writeFixture(t, dir, "doctor-json-system-not-activated", "system doctor outside\n", "")
	writeFixture(t, dir, "detect-system-java", "Found:\n", "Use the -y flag\n")
	writeFixture(t, dir, "detect-system-maven", "No new maven installations found.\n", "")
	writeFixture(t, dir, "detect-system-mvn2", "", "mvn2: the plugin cannot detect SDKs installed elsewhere\n")
	fixtureEnv(t, dir)
	for _, c := range []struct {
		inventory, shell, command, stdout, stderr string
		code                                      int
	}{
		{"system", "", "list", "system list\n", "", 0},
		{"system", "", "current", "system current\n", "", 0},
		{"system", "", "doctor --json", "system doctor outside\n", "", 1},
		{"system", "bash", "doctor --json flutter", "system doctor-json\n", "", 1},
		{"system", "", "link --detect java", "Found:\n", "Use the -y flag\n", 1},
		{"system", "", "link --detect maven", "No new maven installations found.\n", "", 0},
		{"system", "", "link --detect mvn2", "", "mvn2: the plugin cannot detect SDKs installed elsewhere\n", 1},
		{"system", "", "link --detect deno", "No new deno installations found.\n", "", 0},
		{"system", "", "link --detect --yes java", "No new java installations found.\n", "", 0},
		// Without the variable nothing changes.
		{"", "", "list", "plain list\n", "", 0},
		{"", "", "doctor --json", "plain doctor-json-not-activated\n", "", 1},
		{"", "bash", "doctor --json", "plain doctor-json\n", "", 0},
		{"", "", "link --detect java", "No new java installations found.\n", "", 0},
	} {
		t.Setenv("VFOX_PLUS_FAKE_INVENTORY", c.inventory)
		t.Setenv("__VFOX_SHELL", c.shell)
		var out, errOut strings.Builder
		if code := runCommand(strings.Fields(c.command), &out, &errOut); code != c.code || out.String() != c.stdout || errOut.String() != c.stderr {
			t.Errorf("inventory %q, %s: exit %d, stdout %q, stderr %q; want %d, %q, %q", c.inventory, c.command, code,
				out.String(), errOut.String(), c.code, c.stdout, c.stderr)
		}
	}
}

// The machine of every official plugin answers with its captures, and `vfox
// current` in a project says the versions that it asks for and that are
// installed.
func TestRunCommandAnswersForTheMachineOfEveryOfficialPlugin(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir, "list-official", "All installed sdk versions\n├─┬java\n│ ├──25.0.4+9-librca-fx\n│ └──17-system (linked → /opt/jdk-17)\n└─┬zig\n  └──0.17.1\n", "")
	writeFixture(t, dir, "current-official", "java -> 25.0.4+9-librca-fx\nzig -> N/A \n", "")
	writeFixture(t, dir, "doctor-json-official", "doctor\n", "")
	writeFixture(t, dir, "doctor-json-official-not-activated", "doctor outside\n", "")
	writeFixture(t, dir, "alias-list-official", "java@lts -> java@21.0.12.1+1-tem\nnodejs@lts -> nodejs@24.11.1\nnodejs@old -> nodejs@18.20.8\n", "")
	writeFixture(t, dir, "alias-list", "no aliases\n", "")
	writeFixture(t, dir, "detect-official-java", "Found:\n", "Use the -y flag\n")
	writeFixture(t, dir, "detect-system-maven", "No new maven installations found.\n", "")
	writeFixture(t, dir, "version", "vfox version 1.1.0\n", "")
	fixtureEnv(t, dir)
	t.Setenv("VFOX_PLUS_FAKE_INVENTORY", "official")
	run := func(command string) (int, string) {
		var out, errOut strings.Builder
		code := runCommand(strings.Fields(command), &out, &errOut)
		return code, out.String()
	}
	for command, want := range map[string]struct {
		code   int
		stdout string
	}{
		"--version":                             {0, "vfox version 1.1.0\n"},
		"current":                               {0, "java -> 25.0.4+9-librca-fx\nzig -> N/A \n"},
		"doctor --json":                         {1, "doctor outside\n"},
		"link --detect java":                    {1, "Found:\n"},
		"link --detect maven":                   {0, "No new maven installations found.\n"},
		"link --detect cmake":                   {0, "No new cmake installations found.\n"},
		"link --detect zig":                     {0, "No new zig installations found.\n"},
		"alias list":                            {0, "java@lts -> java@21.0.12.1+1-tem\nnodejs@lts -> nodejs@24.11.1\nnodejs@old -> nodejs@18.20.8\n"},
		"alias list java":                       {0, "java@lts -> java@21.0.12.1+1-tem\n"},
		"alias list nodejs":                     {0, "nodejs@lts -> nodejs@24.11.1\nnodejs@old -> nodejs@18.20.8\n"},
		"alias list zig":                        {0, "no aliases\n"},
		"info java@25.0.4+9-librca-fx":          {0, "/tmp/vfox-sb/home/.vfox/cache/java/v-25.0.4+9-librca-fx\n"},
		"info java@17-system":                   {0, "/tmp/vfox-sb/home/.vfox/cache/java/v-17-system\n"},
		"info zig@0.1.0":                        {0, "notfound\n"},
		"info coffee@1.0.0":                     {0, "notfound\n"},
		"alias set java j25 25.0.4+9-librca-fx": {0, "java@j25 now stands for java@25.0.4+9-librca-fx.\n"},
	} {
		if code, out := run(command); code != want.code || out != want.stdout {
			t.Errorf("%s: exit %d, %q; want %d, %q", command, code, out, want.code, want.stdout)
		}
	}
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, ".vfox.toml"), []byte("# a project\n[tools]\njava = \"17-system\"\nzig = '0.16.0'\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PWD", folder)
	t.Chdir(folder)
	if code, out := run("current"); code != 0 || out != "java -> 17-system\nzig -> N/A \n" {
		t.Errorf("current in a project: exit %d, %q", code, out)
	}
}

// The fake vfox answers the searches, the information and the detections of the machine of every official plugin with
// the files that the test runner of the application answers them with (testsupport.OfficialRunner), so that the two
// stand-ins agree.
func TestRunCommandReplaysTheCapturesOfEveryOfficialPlugin(t *testing.T) {
	_, source, _, _ := runtime.Caller(0)
	dir := filepath.Join(filepath.Dir(source), "..", "..", "..", "fixtures", "vfox-1.1.0")
	fixtureEnv(t, dir)
	t.Setenv("VFOX_PLUS_FAKE_INVENTORY", "official")
	replay := func(name string) string {
		content, err := os.ReadFile(filepath.Join(dir, name+".stdout"))
		if err != nil {
			t.Fatal(err)
		}
		return string(DecodePercentB(string(content)))
	}
	plugins := []string{
		"clang", "cmake", "dart", "deno", "dotnet", "elixir", "erlang", "etcd", "flutter", "golang",
		"gradle", "groovy", "java", "kotlin", "maven", "nodejs", "php", "python", "scala", "zig",
	}
	detections := map[string]string{
		"flutter": "detect-system-flutter", "golang": "detect-official-golang", "java": "detect-official-java",
		"maven": "detect-system-maven", "nodejs": "detect-official-nodejs",
	}
	for _, plugin := range plugins {
		search, info, detect := "search-"+plugin, "info-"+plugin, "No new "+plugin+" installations found.\n"
		switch plugin {
		case "maven":
			search = "search-maven-installed"
		case "nodejs":
			info = "info"
		}
		if capture, ok := detections[plugin]; ok {
			detect = replay(capture)
		}
		for command, want := range map[string]string{
			"search " + plugin:                       replay(search),
			"info " + plugin + " --format {{.Name}}": replay(info),
			"link --detect " + plugin:                detect,
		} {
			var out, errOut strings.Builder
			runCommand(strings.Fields(command), &out, &errOut)
			if out.String() != want {
				t.Errorf("%s: stdout %.200q, want %.200q", command, out.String(), want)
			}
		}
	}
}
