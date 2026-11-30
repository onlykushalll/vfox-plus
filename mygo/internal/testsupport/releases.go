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

package testsupport

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/version-fox/vfox-plus/mygo/core/vfoxinstall"
)

// VfoxReleases serves the release 1.1.0 of vfox for a machine of Linux of goarch,
// whose program is program, at `/latest`; digested says what the release says the
// archive is, the archive itself when nil. It skips the test for a machine that
// vfox publishes nothing for.
func VfoxReleases(t testing.TB, goarch string, program []byte, digested func([]byte) []byte) *httptest.Server {
	t.Helper()
	name, err := vfoxinstall.AssetName("1.1.0", "linux", goarch)
	if err != nil {
		t.Skip(err)
	}
	var packed bytes.Buffer
	compressed := gzip.NewWriter(&packed)
	archive := tar.NewWriter(compressed)
	err = archive.WriteHeader(&tar.Header{Name: "vfox_1.1.0/vfox", Mode: 0o755, Size: int64(len(program)), Typeflag: tar.TypeReg})
	if err == nil {
		_, err = archive.Write(program)
	}
	if err == nil {
		err = archive.Close()
	}
	if err == nil {
		err = compressed.Close()
	}
	if err != nil {
		t.Fatal(err)
	}
	content := packed.Bytes()
	if digested != nil {
		content = digested(content)
	}
	digest := sha256.Sum256(content)
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/latest":
			_ = json.NewEncoder(writer).Encode(map[string]any{
				"tag_name": "v1.1.0", "html_url": "https://github.com/version-fox/vfox/releases/tag/v1.1.0",
				"assets": []map[string]any{{
					"name": name, "browser_download_url": server.URL + "/" + name, "digest": "sha256:" + hex.EncodeToString(digest[:]),
				}},
			})
		case "/" + name:
			_, _ = writer.Write(packed.Bytes())
		default:
			http.NotFound(writer, request)
		}
	}))
	t.Cleanup(server.Close)
	return server
}
