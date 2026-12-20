// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package home

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// linkDir points link at target, a path relative to link's directory.
//
// Symbolic links need administrator rights or developer mode on Windows,
// so it creates a directory junction, which every user may create.
// The toolchain finds its root through the junction, because the
// junction looks like a complete toolchain directory.
func linkDir(link, target string) error {
	if err := os.Remove(link); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	abs := filepath.Join(filepath.Dir(link), target)
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	cmd := filepath.Join(system, "cmd.exe")
	out, err := exec.Command(cmd, "/c", "mklink", "/J", link, abs).CombinedOutput()
	if err != nil {
		return fmt.Errorf("mklink: %v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
