// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package install

import (
	"os"
	"slices"

	"github.com/bolero-lang/boleroup/internal/home"
	"github.com/bolero-lang/boleroup/internal/release"
)

// Status is what boleroup has installed.
type Status struct {
	// Toolchains are the installed compiler versions, newest first.
	Toolchains []string

	// Active is the version of the active toolchain, "" if none is.
	Active string

	// LanguageServer is the version of the installed bolerols, as
	// release.Version names it, "" if none is installed.
	LanguageServer string
}

// IsInstalled reports whether a compiler version is installed.
func (s Status) IsInstalled(version string) bool {
	return slices.Contains(s.Toolchains, version)
}

// Status reads what is installed.
func (in *Installer) Status() (Status, error) {
	var s Status
	var err error
	if s.Toolchains, err = in.Home.InstalledToolchains(); err != nil {
		return s, err
	}
	state, err := in.Home.State()
	if err != nil {
		return s, err
	}
	if state.Compiler != "" && home.IsToolchain(in.Home.Current()) {
		s.Active = state.Compiler
	}
	if _, err := os.Stat(in.LanguageServerPath()); err == nil {
		s.LanguageServer = release.Version(state.LanguageServer)
		if s.LanguageServer == "" {
			s.LanguageServer = "unknown version"
		}
	}
	return s, nil
}
