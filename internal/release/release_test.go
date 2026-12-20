// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package release_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/bolero-lang/boleroup/internal/fakegh"
	"github.com/bolero-lang/boleroup/internal/release"
)

func TestVersion(t *testing.T) {
	for tag, want := range map[string]string{
		"go1.27.5-ab577786a0d2937a567d7bf4d9bfcf7bcaf42143": "go1.27.5-ab577786a0d2",
		"go1.27.5-ab577786a0d2":                             "go1.27.5-ab577786a0d2",
		"v0.1.0":                                            "v0.1.0",
		"bolerols/v0.25.3":                                  "v0.25.3",
	} {
		if got := release.Version(tag); got != want {
			t.Errorf("Version(%q) = %q, want %q", tag, got, want)
		}
	}
}

func TestParseChecksums(t *testing.T) {
	sums, err := release.ParseChecksums(strings.NewReader(
		strings.Repeat("a", 64) + "  bolero-linux-amd64.tar.gz\n" +
			strings.Repeat("B", 64) + " *bolero-windows-amd64.zip\n\n"))
	if err != nil {
		t.Fatal(err)
	}
	if sums["bolero-linux-amd64.tar.gz"] != strings.Repeat("a", 64) || sums["bolero-windows-amd64.zip"] != strings.Repeat("b", 64) {
		t.Errorf("ParseChecksums = %v", sums)
	}
	if _, err := release.ParseChecksums(strings.NewReader("abc  file\n")); err == nil {
		t.Error("ParseChecksums accepted a short digest")
	}
}

func TestDownload(t *testing.T) {
	gh := fakegh.New(t)
	gh.Publish("o/r", "v1", map[string][]byte{"a.bin": []byte("hello")})
	c := gh.Client()
	ctx := context.Background()
	rel, err := c.Latest(ctx, "o/r")
	if err != nil {
		t.Fatal(err)
	}
	asset, _ := rel.Asset("a.bin")

	var done, total int64
	path, err := c.Download(ctx, rel, asset, t.TempDir(), func(d, n int64) { done, total = d, n })
	if err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); string(data) != "hello" {
		t.Errorf("downloaded %q", data)
	}
	if done != 5 || total != 5 {
		t.Errorf("progress = %d/%d, want 5/5", done, total)
	}

	gh.Replace("o/r", "v1", "a.bin", []byte("tampered"))
	dir := t.TempDir()
	if _, err := c.Download(ctx, rel, asset, dir, nil); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Errorf("Download of a changed asset: err = %v, want checksum mismatch", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("failed download left %v", entries)
	}

	noSums := &release.Release{Tag: "v0", Assets: []release.Asset{asset}}
	if _, err := c.Download(ctx, noSums, asset, t.TempDir(), nil); err == nil || !strings.Contains(err.Error(), "SHA256SUMS") {
		t.Errorf("Download without SHA256SUMS: err = %v", err)
	}
}

func TestLatestErrors(t *testing.T) {
	gh := fakegh.New(t)
	if _, err := gh.Client().Latest(context.Background(), "o/none"); !errors.Is(err, release.ErrNoRelease) {
		t.Errorf("Latest of a repository without releases: err = %v, want ErrNoRelease", err)
	}

	limited := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-RateLimit-Remaining", "0")
		w.WriteHeader(http.StatusForbidden)
	}))
	defer limited.Close()
	c := &release.Client{HTTP: limited.Client(), API: limited.URL}
	if _, err := c.Latest(context.Background(), "o/r"); err == nil || !strings.Contains(err.Error(), "GITHUB_TOKEN") {
		t.Errorf("rate-limited Latest: err = %v", err)
	}
}

func TestAuthorization(t *testing.T) {
	var auth []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = append(auth, r.Header.Get("Authorization"))
		w.Write([]byte(`{"tag_name":"v1"}`))
	}))
	defer srv.Close()
	c := &release.Client{HTTP: srv.Client(), API: srv.URL, Token: "secret"}
	if _, err := c.Latest(context.Background(), "o/r"); err != nil {
		t.Fatal(err)
	}
	if len(auth) != 1 || auth[0] != "Bearer secret" {
		t.Errorf("API requests sent Authorization %q", auth)
	}
}
