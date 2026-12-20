// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package archive_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/bolero-lang/boleroup/internal/archive"
	"github.com/bolero-lang/boleroup/internal/archive/archivetest"
)

func TestExtract(t *testing.T) {
	files := []archivetest.File{
		{Name: "go/bin/bolero", Data: "#!bolero", Mode: 0o755},
		{Name: "go/src/fmt/print.go", Data: "package fmt", Mode: 0o644},
		{Name: "README", Data: "outside go/", Mode: 0o644},
	}
	for _, name := range []string{"x.tar.gz", "x.zip"} {
		t.Run(name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), name)
			archivetest.Write(t, file, files)
			dir := t.TempDir()
			if err := archive.Extract(file, name, dir, "go"); err != nil {
				t.Fatal(err)
			}
			if data, err := os.ReadFile(filepath.Join(dir, "src", "fmt", "print.go")); err != nil || string(data) != "package fmt" {
				t.Errorf("src/fmt/print.go = %q, %v", data, err)
			}
			info, err := os.Stat(filepath.Join(dir, "bin", "bolero"))
			if err != nil {
				t.Fatal(err)
			}
			if runtime.GOOS != "windows" && info.Mode().Perm()&0o100 == 0 {
				t.Errorf("bin/bolero is not executable: %v", info.Mode())
			}
			if _, err := os.Stat(filepath.Join(dir, "README")); err == nil {
				t.Error("extracted an entry outside go/")
			}
		})
	}
}

func TestExtractRefusesEscapes(t *testing.T) {
	for _, entry := range []string{"go/../../evil", "/etc/evil", `go\..\..\evil`} {
		for _, name := range []string{"x.tar.gz", "x.zip"} {
			file := filepath.Join(t.TempDir(), name)
			archivetest.Write(t, file, []archivetest.File{{Name: entry, Data: "x", Mode: 0o644}})
			dir := t.TempDir()
			err := archive.Extract(file, name, filepath.Join(dir, "out"), "go")
			if err == nil || !strings.Contains(err.Error(), "outside") {
				t.Errorf("Extract(%s with %q): err = %v, want refusal", name, entry, err)
			}
		}
	}

	file := filepath.Join(t.TempDir(), "x.tar.gz")
	archivetest.Write(t, file, []archivetest.File{{Name: "go/link", Link: "/etc/passwd"}})
	if err := archive.Extract(file, "x.tar.gz", t.TempDir(), "go"); err == nil {
		t.Error("Extract accepted a symbolic link")
	}
}
