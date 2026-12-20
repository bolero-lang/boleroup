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

	"github.com/bolero-lang/boleroup/internal/home"
	"github.com/bolero-lang/boleroup/internal/release"
)

// LanguageServerAsset is the name of the bolerols executable for a
// platform.
func LanguageServerAsset(goos, goarch string) string {
	name := fmt.Sprintf("bolerols-%s-%s", goos, goarch)
	if goos == "windows" {
		name += ".exe"
	}
	return name
}

// LanguageServerPath is where bolerols is installed.
func (in *Installer) LanguageServerPath() string {
	return filepath.Join(in.Home.Bin(), home.Exe("bolerols"))
}

// InstallLanguageServer installs bolerols from a release of the tools
// repository, replacing any version installed before.
func (in *Installer) InstallLanguageServer(ctx context.Context, rel *release.Release, progress Progress) error {
	if progress == nil {
		progress = noProgress
	}
	name := LanguageServerAsset(in.GOOS, in.GOARCH)
	asset, ok := rel.Asset(name)
	if !ok {
		return fmt.Errorf("%w: release %s of the language server has no %s", ErrUnsupported, rel.Tag, name)
	}
	file, cleanup, err := in.download(ctx, rel, asset, progress)
	if err != nil {
		return err
	}
	defer cleanup()

	progress("Installing bolerols", 0, 0)
	if err := replaceExecutable(file, in.LanguageServerPath()); err != nil {
		return err
	}
	return in.Home.UpdateState(func(s *home.State) { s.LanguageServer = rel.Tag })
}

// RemoveLanguageServer deletes bolerols.
func (in *Installer) RemoveLanguageServer() error {
	err := os.Remove(in.LanguageServerPath())
	if errors.Is(err, fs.ErrNotExist) {
		err = nil
	}
	if err != nil {
		return err
	}
	os.Remove(in.LanguageServerPath() + ".old")
	return in.Home.UpdateState(func(s *home.State) { s.LanguageServer = "" })
}
