// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package detect

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"sync"
)

// ExtensionID is the identifier of the Bolero extension for VS Code.
const ExtensionID = "bolero-lang.bolero"

// Editor is an installed editor.
type Editor struct {
	Name    string // display name, such as "Visual Studio Code"
	Command string // command name, such as "code"
	Path    string // command line program
	Version string

	// SupportsExtension reports whether the editor runs VS Code
	// extensions. Other editors use bolerols as a language server.
	SupportsExtension bool

	// Extension is the installed version of the Bolero extension,
	// "" if it is not installed.
	Extension string

	// Err reports why the extensions could not be listed.
	Err error
}

type editorSpec struct {
	name       string
	command    string
	extensions bool
}

// editorSpecs are the editors detection looks for, VS Code and its forks
// first.
var editorSpecs = []editorSpec{
	{"Visual Studio Code", "code", true},
	{"VS Code Insiders", "code-insiders", true},
	{"VSCodium", "codium", true},
	{"Cursor", "cursor", true},
	{"Windsurf", "windsurf", true},
	{"Neovim", "nvim", false},
	{"Vim", "vim", false},
	{"Emacs", "emacs", false},
	{"Helix", "hx", false},
	{"Zed", "zed", false},
	{"Sublime Text", "subl", false},
}

// Editors detects the installed editors, in the order of editorSpecs.
func Editors(ctx context.Context) []Editor {
	found := make([]*Editor, len(editorSpecs))
	var wg sync.WaitGroup
	for i, spec := range editorSpecs {
		path := findEditor(spec.command)
		if path == "" {
			continue
		}
		wg.Go(func() { found[i] = inspectEditor(ctx, spec, path) })
	}
	wg.Wait()
	var editors []Editor
	for _, e := range found {
		if e != nil {
			editors = append(editors, *e)
		}
	}
	return editors
}

func findEditor(command string) string {
	if path, err := exec.LookPath(command); err == nil {
		return path
	}
	for _, path := range knownLocations(command) {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path
		}
	}
	return ""
}

func inspectEditor(ctx context.Context, spec editorSpec, path string) *Editor {
	e := &Editor{Name: spec.name, Command: spec.command, Path: path, SupportsExtension: spec.extensions}
	out, _ := run(ctx, path, "--version")
	e.Version = editorVersion(out)
	if spec.extensions {
		e.Extension, e.Err = InstalledExtension(ctx, path)
	}
	return e
}

// editorVersion returns the version number in an editor's --version output,
// such as "1.106.2" from VS Code or "v0.11.0" from "NVIM v0.11.0".
func editorVersion(out string) string {
	for _, field := range strings.Fields(firstLine(out)) {
		if v := strings.TrimPrefix(field, "v"); v != "" && v[0] >= '0' && v[0] <= '9' {
			return v
		}
	}
	return ""
}

// InstalledExtension returns the version of the Bolero extension installed
// in a VS Code-like editor, or "" if it is not installed.
func InstalledExtension(ctx context.Context, cli string) (string, error) {
	out, err := run(ctx, cli, "--list-extensions", "--show-versions")
	if err != nil {
		return "", err
	}
	return ExtensionVersion(out), nil
}

// ExtensionVersion finds the Bolero extension in the output of
// --list-extensions --show-versions, whose lines are "publisher.name@version".
func ExtensionVersion(list string) string {
	for line := range strings.Lines(list) {
		id, version, _ := strings.Cut(strings.TrimSpace(line), "@")
		if strings.EqualFold(id, ExtensionID) {
			return version
		}
	}
	return ""
}
