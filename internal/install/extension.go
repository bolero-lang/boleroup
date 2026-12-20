// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package install

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/bolero-lang/boleroup/internal/detect"
	"github.com/bolero-lang/boleroup/internal/release"
)

// ExtensionAsset finds the extension package in a release of the extension
// repository.
func ExtensionAsset(rel *release.Release) (release.Asset, bool) {
	return rel.FindAsset(func(name string) bool { return strings.HasSuffix(name, ".vsix") })
}

// ExtensionVersion is the version of the extension a release publishes.
func ExtensionVersion(rel *release.Release) string {
	return release.SemVer(rel.Tag)
}

// InstallExtension installs the Bolero extension from a release into each
// of the editors, which must support VS Code extensions.
func (in *Installer) InstallExtension(ctx context.Context, rel *release.Release, editors []detect.Editor, progress Progress) error {
	if progress == nil {
		progress = noProgress
	}
	if len(editors) == 0 {
		return errors.New("no editor that supports the Bolero extension was found")
	}
	asset, ok := ExtensionAsset(rel)
	if !ok {
		return fmt.Errorf("release %s of the extension has no .vsix package", rel.Tag)
	}
	file, cleanup, err := in.download(ctx, rel, asset, progress)
	if err != nil {
		return err
	}
	defer cleanup()

	var errs []error
	for _, e := range editors {
		progress("Installing the extension in "+e.Name, 0, 0)
		if err := editorCommand(ctx, e, "--install-extension", file, "--force"); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// UninstallExtension removes the Bolero extension from an editor.
func UninstallExtension(ctx context.Context, e detect.Editor) error {
	return editorCommand(ctx, e, "--uninstall-extension", detect.ExtensionID)
}

func editorCommand(ctx context.Context, e detect.Editor, args ...string) error {
	if !e.SupportsExtension {
		return fmt.Errorf("%s does not support VS Code extensions", e.Name)
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, e.Path, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %v: %s", e.Name, err, strings.TrimSpace(string(out)))
	}
	return nil
}
