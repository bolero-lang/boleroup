// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tui

import (
	"errors"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/bolero-lang/boleroup/internal/detect"
	"github.com/bolero-lang/boleroup/internal/install"
	"github.com/bolero-lang/boleroup/internal/release"
	"github.com/bolero-lang/boleroup/internal/shellenv"
)

type rowKind int

const (
	rowCompiler rowKind = iota
	rowLanguageServer
	rowEditor
	rowNoEditor
	rowPath
	rowGo
	rowOtherBolero
)

type row struct {
	kind   rowKind
	editor detect.Editor
}

func (r row) section() string {
	switch r.kind {
	case rowCompiler, rowLanguageServer:
		return "Bolero"
	case rowEditor, rowNoEditor:
		return "Editors"
	}
	return "System"
}

func (m *model) buildRows() {
	rows := []row{{kind: rowCompiler}, {kind: rowLanguageServer}}
	for _, e := range m.report.Editors {
		rows = append(rows, row{kind: rowEditor, editor: e})
	}
	if len(m.report.Editors) == 0 {
		rows = append(rows, row{kind: rowNoEditor})
	}
	rows = append(rows, row{kind: rowPath}, row{kind: rowGo})
	if m.otherBolero() {
		rows = append(rows, row{kind: rowOtherBolero})
	}
	m.rows = rows
	m.cursor = min(m.cursor, len(rows)-1)
}

// otherBolero reports whether the bolero on PATH is not one boleroup
// installed.
func (m *model) otherBolero() bool {
	p := m.report.Bolero.Path
	if p == "" {
		return false
	}
	rel, err := filepath.Rel(m.in.Home.Root, p)
	return err != nil || strings.HasPrefix(rel, "..")
}

// cells returns the label, state and note columns of a row.
func (m *model) cells(r row) (label, state, note string) {
	switch r.kind {
	case rowCompiler:
		return "Compiler", m.compilerState(), m.compilerNote()
	case rowLanguageServer:
		return "Language server", m.languageServerState(), m.languageServerNote()
	case rowEditor:
		return m.editorCells(r.editor)
	case rowNoEditor:
		if m.detecting {
			return dimStyle.Render("Looking for editors…"), "", ""
		}
		return dimStyle.Render("No editors found"), "", ""
	case rowPath:
		return "PATH", m.pathState(), dimStyle.Render(m.in.Home.Bin())
	case rowGo:
		return m.goCells()
	case rowOtherBolero:
		return "Other Bolero", versionField(m.report.Bolero.Version, 2), dimStyle.Render(m.report.Bolero.Path)
	}
	return "", "", ""
}

func (m *model) compilerState() string {
	s := m.status
	switch {
	case m.statusErr != nil:
		return errStyle.Render("cannot read " + m.in.Home.Root)
	case s.Active != "":
		state := okStyle.Render(s.Active)
		if n := len(s.Toolchains) - 1; n > 0 {
			state += dimStyle.Render(" +" + plural(n, "other"))
		}
		return state
	case len(s.Toolchains) > 0:
		return warnStyle.Render("none active")
	}
	return warnStyle.Render("not installed")
}

func (m *model) compilerNote() string {
	l := m.latest[compiler]
	if text, ok := latestProblem(l); ok {
		return text
	}
	v := release.Version(l.rel.Tag)
	switch {
	case v == m.status.Active:
		return dimStyle.Render("up to date")
	case m.status.IsInstalled(v):
		return dimStyle.Render("latest " + v + " installed")
	}
	return newStyle.Render(v + " available")
}

func (m *model) languageServerState() string {
	switch {
	case m.status.LanguageServer != "":
		return okStyle.Render(m.status.LanguageServer)
	case m.report.LanguageServer.Found():
		return dimStyle.Render("on PATH, not from boleroup")
	}
	return warnStyle.Render("not installed")
}

func (m *model) languageServerNote() string {
	l := m.latest[languageServer]
	if text, ok := latestProblem(l); ok {
		return text
	}
	v := release.Version(l.rel.Tag)
	if v == m.status.LanguageServer {
		return dimStyle.Render("up to date")
	}
	return newStyle.Render(v + " available")
}

func (m *model) editorCells(e detect.Editor) (label, state, note string) {
	label = e.Name
	if e.Version != "" {
		label += " " + dimStyle.Render(e.Version)
	}
	if !e.SupportsExtension {
		return label, dimStyle.Render("no Bolero extension"), dimStyle.Render("use bolerols as its language server")
	}
	switch {
	case e.Err != nil:
		state = errStyle.Render("cannot list extensions")
	case e.Extension != "":
		state = okStyle.Render("extension " + e.Extension)
	default:
		state = warnStyle.Render("extension not installed")
	}
	l := m.latest[extension]
	if text, ok := latestProblem(l); ok {
		return label, state, text
	}
	if v := install.ExtensionVersion(l.rel); v != e.Extension {
		note = newStyle.Render(v + " available")
	} else {
		note = dimStyle.Render("up to date")
	}
	return label, state, note
}

func (m *model) pathState() string {
	onPath := true
	for _, dir := range m.in.Home.PathDirs() {
		onPath = onPath && shellenv.OnPath(dir)
	}
	switch {
	case onPath:
		return okStyle.Render("set up")
	case m.pathConfigured:
		return warnStyle.Render("set up, open a new terminal")
	}
	return warnStyle.Render("not set up")
}

func (m *model) goCells() (label, state, note string) {
	g := m.report.Go
	switch {
	case m.detecting && !g.Found():
		return "Go", dimStyle.Render("looking…"), ""
	case !g.Found():
		return "Go", dimStyle.Render("not found"), dimStyle.Render("needed only to build Bolero from source")
	}
	return "Go", versionField(g.Version, 2), dimStyle.Render(g.Path)
}

// latestProblem describes a latest release that is not known.
func latestProblem(l latest) (string, bool) {
	switch {
	case !l.loaded:
		return dimStyle.Render("checking releases…"), true
	case l.err != nil:
		return errStyle.Render(shortError(l.err)), true
	}
	return "", false
}

func shortError(err error) string {
	if errors.Is(err, release.ErrNoRelease) {
		return "no release published yet"
	}
	msg := err.Error()
	if i := strings.LastIndex(msg, ": "); i >= 0 && len(msg) > 50 {
		msg = msg[i+2:]
	}
	return msg
}

// versionField returns a field of version output, such as go1.27.5 from
// "go version go1.27.5 linux/amd64".
func versionField(out string, i int) string {
	f := strings.Fields(out)
	if i < len(f) {
		return f[i]
	}
	return out
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return strconv.Itoa(n) + " " + word + "s"
}
