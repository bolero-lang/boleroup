// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package install

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/bolero-lang/boleroup/internal/archive"
	"github.com/bolero-lang/boleroup/internal/home"
	"github.com/bolero-lang/boleroup/internal/release"
)

// CompilerAsset is the name of the compiler archive for a platform.
func CompilerAsset(goos, goarch string) string {
	ext := "tar.gz"
	if goos == "windows" {
		ext = "zip"
	}
	return fmt.Sprintf("bolero-%s-%s.%s", goos, goarch, ext)
}

// ErrUnsupported reports a release without a build for this computer.
var ErrUnsupported = errors.New("no build for this system")

// InstallCompiler installs the toolchain of a compiler release, unless it
// is installed already, and makes it the active one. It returns the
// toolchain's version.
func (in *Installer) InstallCompiler(ctx context.Context, rel *release.Release, progress Progress) (string, error) {
	if progress == nil {
		progress = noProgress
	}
	version := release.Version(rel.Tag)
	dir := in.Home.Toolchain(version)
	if !home.IsToolchain(dir) {
		if err := in.unpackCompiler(ctx, rel, dir, progress); err != nil {
			return "", err
		}
	}
	progress("Activating Bolero "+version, 0, 0)
	return version, in.Home.SetActive(version)
}

func (in *Installer) unpackCompiler(ctx context.Context, rel *release.Release, dir string, progress Progress) error {
	name := CompilerAsset(in.GOOS, in.GOARCH)
	asset, ok := rel.Asset(name)
	if !ok {
		return fmt.Errorf("%w: release %s has no %s; build Bolero from source instead",
			ErrUnsupported, release.Version(rel.Tag), name)
	}
	file, cleanup, err := in.download(ctx, rel, asset, progress)
	if err != nil {
		return err
	}
	defer cleanup()

	progress("Unpacking "+name, 0, 0)
	partial := filepath.Join(in.Home.Toolchains(), ".partial-"+filepath.Base(dir))
	if err := os.RemoveAll(partial); err != nil {
		return err
	}
	if err := archive.Extract(file, name, partial, "go"); err != nil {
		os.RemoveAll(partial)
		return fmt.Errorf("unpacking %s: %w", name, err)
	}
	if !home.IsToolchain(partial) {
		os.RemoveAll(partial)
		return fmt.Errorf("%s does not contain a Bolero toolchain", name)
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	return os.Rename(partial, dir)
}

// UseCompiler makes an installed toolchain the active one.
func (in *Installer) UseCompiler(version string) error {
	return in.Home.SetActive(release.Version(version))
}

// RemoveCompiler deletes an installed toolchain. Removing the active one
// leaves no toolchain active.
func (in *Installer) RemoveCompiler(version string) error {
	version = release.Version(version)
	dir := in.Home.Toolchain(version)
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("Bolero %s is not installed", version)
	}
	state, err := in.Home.State()
	if err != nil {
		return err
	}
	if state.Compiler == version {
		if err := in.Home.ClearActive(); err != nil {
			return err
		}
	}
	return os.RemoveAll(dir)
}
