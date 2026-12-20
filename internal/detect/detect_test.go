// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package detect

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestEditorVersion(t *testing.T) {
	for out, want := range map[string]string{
		"1.138.0\n7debcd0e\nx64\n":                    "1.138.0",
		"NVIM v0.13.0\nBuild type: Release":           "0.13.0",
		"Sublime Text Build 4215":                     "4215",
		"VIM - Vi IMproved 9.1 (2024 Jan 02)":         "9.1",
		"helix 25.07.1 (a05c151b)":                    "25.07.1",
		"":                                            "",
		"Error: EROFS: read-only file system, mkdir ": "",
	} {
		if got := editorVersion(out); got != want {
			t.Errorf("editorVersion(%q) = %q, want %q", out, got, want)
		}
	}
}

func TestExtensionVersion(t *testing.T) {
	list := "golang.go@0.50.0\nBolero-Lang.Bolero@0.60.0\nms-python.python@2026.1.0\n"
	if got := ExtensionVersion(list); got != "0.60.0" {
		t.Errorf("ExtensionVersion = %q, want 0.60.0", got)
	}
	if got := ExtensionVersion("golang.go@0.50.0\n"); got != "" {
		t.Errorf("ExtensionVersion without Bolero = %q", got)
	}
}

func TestEditors(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake editors are shell scripts")
	}
	dir := t.TempDir()
	write := func(name, script string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write("code", `case "$1" in --version) echo 1.138.0;; --list-extensions) echo bolero-lang.bolero@0.60.0;; esac`)
	write("cursor", `case "$1" in --version) echo 2.3.1;; --list-extensions) echo "cannot open config" >&2; exit 1;; esac`)
	write("nvim", `echo NVIM v0.13.0`)
	t.Setenv("PATH", dir)

	var editors []Editor
	for _, e := range Editors(context.Background()) {
		if filepath.Dir(e.Path) == dir {
			editors = append(editors, e)
		}
	}
	if len(editors) != 3 {
		t.Fatalf("found %d editors: %+v", len(editors), editors)
	}
	code, cursor, nvim := editors[0], editors[1], editors[2]
	if code.Name != "Visual Studio Code" || code.Version != "1.138.0" || code.Extension != "0.60.0" || code.Err != nil {
		t.Errorf("code = %+v", code)
	}
	if cursor.Name != "Cursor" || cursor.Err == nil || cursor.Extension != "" {
		t.Errorf("cursor = %+v", cursor)
	}
	if nvim.Name != "Neovim" || nvim.SupportsExtension || nvim.Version != "0.13.0" {
		t.Errorf("nvim = %+v", nvim)
	}
}
