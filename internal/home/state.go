// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package home

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// State records what boleroup installed.
type State struct {
	// Compiler is the version of the active toolchain.
	Compiler string `json:"compiler,omitempty"`

	// LanguageServer is the release of the installed bolerols.
	LanguageServer string `json:"languageServer,omitempty"`
}

func (h Home) statePath() string { return filepath.Join(h.Root, "state.json") }

// State reads the state file. A missing file is an empty state.
func (h Home) State() (State, error) {
	var s State
	data, err := os.ReadFile(h.statePath())
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	return s, json.Unmarshal(data, &s)
}

// UpdateState applies change to the state file.
func (h Home) UpdateState(change func(*State)) error {
	s, err := h.State()
	if err != nil {
		return err
	}
	change(&s)
	data, err := json.MarshalIndent(s, "", "\t")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(h.Root, 0o755); err != nil {
		return err
	}
	tmp := h.statePath() + ".new"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, h.statePath())
}
