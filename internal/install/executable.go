// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package install

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"

	"github.com/bolero-lang/boleroup/internal/home"
)

// replaceExecutable moves src to dst, which may be running. Windows does
// not allow replacing a running executable, but it allows renaming it, so
// the old file is first moved to dst.old.
func replaceExecutable(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if err := os.Chmod(src, 0o755); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		old := dst + ".old"
		os.Remove(old)
		if err := os.Rename(dst, old); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return os.Rename(src, dst)
}

// SelfPath is where boleroup installs itself.
func (in *Installer) SelfPath() string {
	return filepath.Join(in.Home.Bin(), home.Exe("boleroup"))
}

// InstallSelf copies the running boleroup into the bin directory, so that
// it is on PATH next to bolerols. It reports whether it copied anything.
func (in *Installer) InstallSelf() (bool, error) {
	exe, err := os.Executable()
	if err != nil {
		return false, err
	}
	if same(exe, in.SelfPath()) {
		return false, nil
	}
	if err := os.MkdirAll(in.Home.Tmp(), 0o755); err != nil {
		return false, err
	}
	tmp, err := os.CreateTemp(in.Home.Tmp(), "boleroup-")
	if err != nil {
		return false, err
	}
	defer os.Remove(tmp.Name())
	src, err := os.Open(exe)
	if err != nil {
		tmp.Close()
		return false, err
	}
	_, err = io.Copy(tmp, src)
	src.Close()
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return false, err
	}
	return true, replaceExecutable(tmp.Name(), in.SelfPath())
}

func same(a, b string) bool {
	ai, err := os.Stat(a)
	if err != nil {
		return false
	}
	bi, err := os.Stat(b)
	return err == nil && os.SameFile(ai, bi)
}
