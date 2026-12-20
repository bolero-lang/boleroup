// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package install installs the parts of the Bolero stack: the compiler,
// the language server and the editor extension.
package install

import (
	"context"
	"os"
	"runtime"

	"github.com/bolero-lang/boleroup/internal/home"
	"github.com/bolero-lang/boleroup/internal/release"
)

// The repositories whose releases boleroup installs.
const (
	CompilerRepo       = "ubavic/bolero"
	LanguageServerRepo = "bolero-lang/tools"
	ExtensionRepo      = "bolero-lang/vscode"
)

// Progress reports a step of an installation. Downloads report the bytes
// done so far and the total; other steps report zeros.
type Progress func(step string, done, total int64)

// Installer installs Bolero into a home directory.
type Installer struct {
	Home   home.Home
	Client *release.Client
	GOOS   string
	GOARCH string
}

// New returns an installer for this computer.
func New(h home.Home, c *release.Client) *Installer {
	return &Installer{Home: h, Client: c, GOOS: runtime.GOOS, GOARCH: runtime.GOARCH}
}

// download fetches and verifies an asset into a new temporary directory,
// which the returned function removes.
func (in *Installer) download(ctx context.Context, rel *release.Release, asset release.Asset, progress Progress) (string, func(), error) {
	if err := os.MkdirAll(in.Home.Tmp(), 0o755); err != nil {
		return "", nil, err
	}
	dir, err := os.MkdirTemp(in.Home.Tmp(), "download-")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { os.RemoveAll(dir) }
	step := "Downloading " + asset.Name
	progress(step, 0, asset.Size)
	path, err := in.Client.Download(ctx, rel, asset, dir, func(done, total int64) {
		progress(step, done, total)
	})
	if err != nil {
		cleanup()
		return "", nil, err
	}
	return path, cleanup, nil
}

func noProgress(string, int64, int64) {}
