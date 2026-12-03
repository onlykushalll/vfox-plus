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

// The files of an environment, which shell commands inside it read and write.

package env

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strconv"
	"strings"

	core "github.com/version-fox/vfox-plus/mygo/core"
)

// remoteFiles are the files of an environment, whose runner runs commands there.
type remoteFiles struct {
	runner *remoteRunner
}

var _ core.Files = remoteFiles{}

// The scripts that read and write the files. Their arguments are never part of
// the scripts.
const (
	isDirectoryScript = `[ -d "$1" ]`
	// treeScript prints a tar archive, in base64 so that it passes as text, of
	// the entries of the directory $1 that exist, following links, without the
	// files of macOS that hold the attributes of others.
	treeScript = `cd -- "$1" || exit 3; shift; n=$#; while [ "$n" -gt 0 ]; do e=$1; shift; if [ -e "$e" ]; then set -- "$@" "$e"; fi; n=$((n-1)); done; [ "$#" -gt 0 ] || exit 0; COPYFILE_DISABLE=1 tar -chf - "$@" | base64`
	// copyScript writes its input into the file $2 of a new directory of $1,
	// and prints the directory.
	copyScript   = `umask 077; mkdir -p -- "$1" && d=$(mktemp -d "$1/$3XXXXXX") && cat >"$d/$2" && printf '%s' "$d"`
	removeScript = `rm -rf -- "$1"`
	// readScript prints at most $2 bytes of the file $1, in base64 so that they
	// pass as text.
	readScript = `[ -f "$1" ] || exit 3; head -c "$2" -- "$1" | base64`
	// appendScript adds its input to the end of the file $1, which it makes with
	// its directories where they are missing, for the user only.
	appendScript = `umask 077; d=$(dirname -- "$1") && mkdir -p -- "$d" && cat >>"$1"`
)

// The most that Tree reads, in base64 and unpacked: a plugin is code.
const (
	maxArchive = 32 << 20
	maxEntries = 2000
)

// Join implements core.Files.
func (remoteFiles) Join(elements ...string) string { return path.Join(elements...) }

// IsDir implements core.Files.
func (f remoteFiles) IsDir(name string) bool {
	output, err := f.run(isDirectoryScript, nil, name)
	return err == nil && output.ExitCode == 0
}

// ReadFile implements core.Files.
func (f remoteFiles) ReadFile(name string, limit int64) ([]byte, error) {
	output, err := f.run(readScript, nil, name, strconv.FormatInt(limit+1, 10))
	if err != nil {
		return nil, err
	}
	switch output.ExitCode {
	case 0:
	case 3:
		return nil, &fs.PathError{Op: "read", Path: name, Err: fs.ErrNotExist}
	default:
		return nil, scriptError("reading "+name, output)
	}
	content, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(output.Stdout), ""))
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", name, err)
	}
	if int64(len(content)) > limit {
		return nil, &fs.PathError{Op: "read", Path: name, Err: core.ErrTooLarge}
	}
	return content, nil
}

// Tree implements core.Files: the entries are read at once.
func (f remoteFiles) Tree(directory string, entries ...string) (fs.FS, error) {
	output, err := f.run(treeScript, nil, append([]string{directory}, entries...)...)
	if err != nil {
		return nil, err
	}
	switch output.ExitCode {
	case 0:
	case 3:
		return nil, &fs.PathError{Op: "open", Path: directory, Err: fs.ErrNotExist}
	default:
		return nil, scriptError("reading "+directory, output)
	}
	if len(output.Stdout) > maxArchive {
		return nil, fmt.Errorf("%s is too large", directory)
	}
	content, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(output.Stdout), ""))
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", directory, err)
	}
	return archiveFS(content)
}

// archiveFS is the files of a tar archive, as a file system: it is packed again
// as a zip, which the standard library reads as one.
func archiveFS(archive []byte) (fs.FS, error) {
	var packed bytes.Buffer
	writer := zip.NewWriter(&packed)
	reader := tar.NewReader(bytes.NewReader(archive))
	seen := map[string]bool{}
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		name := strings.TrimPrefix(path.Clean(header.Name), "./")
		if header.Typeflag != tar.TypeReg || !fs.ValidPath(name) || seen[name] {
			continue
		}
		if seen[name] = true; len(seen) > maxEntries {
			return nil, errors.New("the directory has too many files")
		}
		file, err := writer.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		if err != nil {
			return nil, err
		}
		if _, err := io.CopyN(file, reader, header.Size); err != nil {
			return nil, err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return zip.NewReader(bytes.NewReader(packed.Bytes()), int64(packed.Len()))
}

// TemporaryCopy implements core.Files.
func (f remoteFiles) TemporaryCopy(root, name string, content []byte) (string, func(), error) {
	name = core.CopyName(name)
	if content == nil {
		content = []byte{}
	}
	output, err := f.run(copyScript, content, root, name, core.TemporaryPrefix)
	if err != nil {
		return "", nil, err
	}
	if output.ExitCode != 0 {
		return "", nil, scriptError("writing "+path.Join(root, name), output)
	}
	directory := strings.TrimSpace(output.Stdout)
	// Only a directory that the script made is ever removed.
	if path.Dir(directory) != path.Clean(root) || !strings.HasPrefix(path.Base(directory), core.TemporaryPrefix) {
		return "", nil, fmt.Errorf("writing %s: unexpected directory %q", path.Join(root, name), directory)
	}
	dispose := func() { _, _ = f.run(removeScript, nil, directory) }
	return path.Join(directory, name), dispose, nil
}

// Append implements core.Files.
func (f remoteFiles) Append(name string, content []byte) error {
	if content == nil {
		content = []byte{}
	}
	output, err := f.run(appendScript, content, name)
	if err != nil {
		return err
	}
	if output.ExitCode != 0 {
		return scriptError("writing "+name, output)
	}
	return nil
}

// run runs one of the scripts with args in the environment.
func (f remoteFiles) run(script string, input []byte, args ...string) (core.ProcessOutput, error) {
	ctx, cancel := context.WithTimeout(context.Background(), f.runner.transport.limit())
	defer cancel()
	return f.runner.runContext(ctx, "sh", append([]string{"-c", script, wrapperName}, args...), core.ProcessOptions{Input: input})
}

func scriptError(doing string, output core.ProcessOutput) error {
	message := strings.TrimSpace(output.Stderr)
	if message == "" {
		message = fmt.Sprintf("exit code %d", output.ExitCode)
	}
	return fmt.Errorf("%s: %s", doing, message)
}
