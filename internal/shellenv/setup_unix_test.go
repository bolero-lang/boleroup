// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !windows

package shellenv

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bolero-lang/boleroup/internal/home"
)

func TestSetup(t *testing.T) {
	user := t.TempDir()
	t.Setenv("HOME", user)
	t.Setenv("ZDOTDIR", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("SHELL", "/bin/sh")
	h := home.Home{Root: filepath.Join(user, "it's .bolero")}
	if err := os.MkdirAll(h.Root, 0o755); err != nil {
		t.Fatal(err)
	}
	profile := filepath.Join(user, ".profile")
	if err := os.WriteFile(profile, []byte("export EDITOR=vi"), 0o644); err != nil {
		t.Fatal(err)
	}

	if Configured(h) {
		t.Fatal("Configured before Setup")
	}
	changed, err := Setup(h)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) == 0 || changed[0] != profile {
		t.Errorf("Setup changed %q, want %s first", changed, profile)
	}
	if !Configured(h) {
		t.Error("not Configured after Setup")
	}
	if again, err := Setup(h); err != nil || contains(again, profile) {
		t.Errorf("second Setup changed %q, %v", again, err)
	}
	data, _ := os.ReadFile(profile)
	if n := strings.Count(string(data), "it'\\''s .bolero/env"); n != 1 || !strings.HasPrefix(string(data), "export EDITOR=vi\n") {
		t.Errorf(".profile after two setups:\n%s", data)
	}

	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh")
	}
	for range 2 {
		out, err := exec.Command(sh, "-c", ". \"$1\"; . \"$1\"; echo \"$PATH\"", "sh", profile).Output()
		if err != nil {
			t.Fatal(err)
		}
		want := h.Bin() + ":" + h.CurrentBin() + ":"
		if got := string(out); !strings.HasPrefix(got, want) || strings.Count(got, h.Bin()+":") != 1 {
			t.Errorf("PATH after sourcing the profile twice = %q, want one %q prefix", got, want)
		}
	}
}

func contains(list []string, s string) bool {
	for _, e := range list {
		if e == s {
			return true
		}
	}
	return false
}
