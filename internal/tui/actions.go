// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tui

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/bolero-lang/boleroup/internal/detect"
	"github.com/bolero-lang/boleroup/internal/install"
	"github.com/bolero-lang/boleroup/internal/release"
	"github.com/bolero-lang/boleroup/internal/shellenv"
)

// menu offers the actions on a row. A menu with one action confirms it.
type menu struct {
	title   string
	actions []action
	cursor  int
}

type action struct {
	label string
	step  string // shown while it runs
	run   work
}

func (m *model) menuKey(key string) tea.Cmd {
	mn := m.menu
	switch key {
	case "up", "k":
		mn.cursor = max(mn.cursor-1, 0)
	case "down", "j":
		mn.cursor = min(mn.cursor+1, len(mn.actions)-1)
	case "enter", "space":
		a := mn.actions[mn.cursor]
		m.menu = nil
		return m.start(a.step, a.run)
	case "esc", "q":
		m.menu = nil
	}
	return nil
}

// choose acts on the selected row.
func (m *model) choose(r row) tea.Cmd {
	switch r.kind {
	case rowCompiler:
		return m.openPicker()
	case rowLanguageServer:
		m.languageServerMenu()
	case rowEditor:
		m.editorMenu(r.editor)
	case rowPath:
		m.pathMenu()
	}
	return nil
}

func (m *model) languageServerMenu() {
	var actions []action
	if l := m.latest[languageServer]; l.loaded && l.err == nil {
		rel := l.rel
		v := release.Version(rel.Tag)
		verb := "Install"
		switch m.status.LanguageServer {
		case "":
		case v:
			verb = "Reinstall"
		default:
			verb = "Update to"
		}
		actions = append(actions, action{
			label: verb + " bolerols " + v,
			step:  "Installing bolerols " + v,
			run: func(ctx context.Context, p install.Progress) (string, error) {
				return "Installed bolerols " + v + ".", m.in.InstallLanguageServer(ctx, rel, p)
			},
		})
	}
	if m.status.LanguageServer != "" {
		actions = append(actions, action{
			label: "Remove bolerols",
			step:  "Removing bolerols",
			run: func(context.Context, install.Progress) (string, error) {
				return "Removed bolerols.", m.in.RemoveLanguageServer()
			},
		})
	}
	m.openMenu("Language server", actions, m.latest[languageServer])
}

func (m *model) editorMenu(e detect.Editor) {
	if !e.SupportsExtension {
		m.setNotice(e.Name+" has no Bolero extension yet. Configure its language client to run bolerols for *.bo files.", nil)
		return
	}
	var actions []action
	if l := m.latest[extension]; l.loaded && l.err == nil {
		rel := l.rel
		v := install.ExtensionVersion(rel)
		verb := "Install"
		switch e.Extension {
		case "":
		case v:
			verb = "Reinstall"
		default:
			verb = "Update to"
		}
		actions = append(actions, action{
			label: fmt.Sprintf("%s extension %s", verb, v),
			step:  "Installing the Bolero extension in " + e.Name,
			run: func(ctx context.Context, p install.Progress) (string, error) {
				err := m.in.InstallExtension(ctx, rel, []detect.Editor{e}, p)
				return fmt.Sprintf("Installed the Bolero extension %s in %s. Reload its windows to use it.", v, e.Name), err
			},
		})
	}
	if e.Extension != "" {
		actions = append(actions, action{
			label: "Uninstall extension",
			step:  "Uninstalling the Bolero extension from " + e.Name,
			run: func(ctx context.Context, _ install.Progress) (string, error) {
				return "Uninstalled the Bolero extension from " + e.Name + ".", install.UninstallExtension(ctx, e)
			},
		})
	}
	m.openMenu(e.Name, actions, m.latest[extension])
}

func (m *model) pathMenu() {
	dirs := strings.Join(m.in.Home.PathDirs(), " and ")
	m.menu = &menu{
		title: "Add " + dirs + " to PATH",
		actions: []action{{
			label: "Set up PATH",
			step:  "Setting up PATH",
			run: func(context.Context, install.Progress) (string, error) {
				copied, err := m.in.InstallSelf()
				if err != nil {
					return "", fmt.Errorf("copying boleroup into %s: %w", m.in.Home.Bin(), err)
				}
				changed, err := shellenv.Setup(m.in.Home)
				if err != nil {
					return "", err
				}
				notice := "PATH is set up. Open a new terminal to use bolero."
				if len(changed) > 0 {
					notice = "Updated " + strings.Join(changed, ", ") + ". Open a new terminal to use bolero."
				}
				if copied {
					notice += " boleroup is now in " + m.in.Home.Bin() + "."
				}
				return notice, nil
			},
		}},
	}
}

// openMenu shows the actions, or explains why there are none.
func (m *model) openMenu(title string, actions []action, l latest) {
	if len(actions) == 0 {
		switch {
		case !l.loaded:
			m.setNotice("Still checking the latest release, try again in a moment.", nil)
		case l.err != nil:
			m.setNotice("", fmt.Errorf("cannot find the latest release: %w", l.err))
		}
		return
	}
	m.menu = &menu{title: title, actions: actions}
}
