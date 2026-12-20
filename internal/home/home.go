// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package home manages the directory where boleroup installs Bolero.
//
// The layout is:
//
//	bin/                  bolerols and boleroup
//	toolchains/<version>/ one unpacked Bolero toolchain per version
//	current               link to the active toolchain
//	state.json            what boleroup installed
//	tmp/                  downloads in progress
//
// Both bin and current/bin go on PATH.
package home

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// Home is a boleroup installation directory.
type Home struct {
	Root string
}

// Default returns the directory named by BOLEROUP_HOME, or ~/.bolero.
func Default() (Home, error) {
	if dir := os.Getenv("BOLEROUP_HOME"); dir != "" {
		abs, err := filepath.Abs(dir)
		if err != nil {
			return Home{}, err
		}
		return Home{Root: abs}, nil
	}
	dir, err := os.UserHomeDir()
	if err != nil {
		return Home{}, fmt.Errorf("cannot find the home directory: %w", err)
	}
	return Home{Root: filepath.Join(dir, ".bolero")}, nil
}

func (h Home) Bin() string        { return filepath.Join(h.Root, "bin") }
func (h Home) Toolchains() string { return filepath.Join(h.Root, "toolchains") }
func (h Home) Current() string    { return filepath.Join(h.Root, "current") }
func (h Home) CurrentBin() string { return filepath.Join(h.Current(), "bin") }
func (h Home) Tmp() string        { return filepath.Join(h.Root, "tmp") }

// Toolchain returns the directory of an installed toolchain version.
func (h Home) Toolchain(version string) string {
	return filepath.Join(h.Toolchains(), version)
}

// PathDirs returns the directories that belong on PATH, in order.
func (h Home) PathDirs() []string {
	return []string{h.Bin(), h.CurrentBin()}
}

// Exe returns the file name of a command on the current system.
func Exe(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

// IsToolchain reports whether dir holds a Bolero toolchain.
func IsToolchain(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, "bin", Exe("bolero")))
	return err == nil && info.Mode().IsRegular()
}

// InstalledToolchains lists the installed toolchain versions, newest
// name first.
func (h Home) InstalledToolchains() ([]string, error) {
	entries, err := os.ReadDir(h.Toolchains())
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var versions []string
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") && IsToolchain(h.Toolchain(e.Name())) {
			versions = append(versions, e.Name())
		}
	}
	slices.Sort(versions)
	slices.Reverse(versions)
	return versions, nil
}

// SetActive makes an installed toolchain the one on PATH.
func (h Home) SetActive(version string) error {
	if !IsToolchain(h.Toolchain(version)) {
		return fmt.Errorf("Bolero %s is not installed", version)
	}
	if err := linkDir(h.Current(), filepath.Join("toolchains", version)); err != nil {
		return fmt.Errorf("cannot activate Bolero %s: %w", version, err)
	}
	return h.UpdateState(func(s *State) { s.Compiler = version })
}

// ClearActive removes the link to the active toolchain.
func (h Home) ClearActive() error {
	if err := os.Remove(h.Current()); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return h.UpdateState(func(s *State) { s.Compiler = "" })
}
