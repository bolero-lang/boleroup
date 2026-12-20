// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tui

import (
	"context"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/bolero-lang/boleroup/internal/install"
	"github.com/bolero-lang/boleroup/internal/release"
)

// releaseCount is how many compiler releases the picker lists.
const releaseCount = 30

// picker lists compiler versions: the published releases, and installed
// versions that are no longer listed.
type picker struct {
	loading bool
	err     error
	items   []versionItem
	cursor  int
}

type versionItem struct {
	version   string
	rel       *release.Release // nil if the version is no longer listed
	published time.Time
	latest    bool
}

type releasesMsg struct {
	rels []release.Release
	err  error
}

func (m *model) openPicker() tea.Cmd {
	m.picker = &picker{loading: true}
	m.picker.sync(m.status)
	ctx, client := m.ctx, m.in.Client
	return tea.Batch(m.spinner.Tick, func() tea.Msg {
		rels, err := client.Releases(ctx, install.CompilerRepo, releaseCount)
		return releasesMsg{rels, err}
	})
}

func (p *picker) loaded(msg releasesMsg, s install.Status) {
	p.loading, p.err = false, msg.err
	p.items = nil
	for i := range msg.rels {
		rel := &msg.rels[i]
		p.items = append(p.items, versionItem{
			version:   release.Version(rel.Tag),
			rel:       rel,
			published: rel.Published,
			latest:    i == 0,
		})
	}
	p.sync(s)
}

// sync adds installed versions missing from the list, and drops those
// that are neither listed nor installed any more.
func (p *picker) sync(s install.Status) {
	p.items = slices.DeleteFunc(p.items, func(it versionItem) bool {
		return it.rel == nil && !s.IsInstalled(it.version)
	})
	for _, v := range s.Toolchains {
		if !slices.ContainsFunc(p.items, func(it versionItem) bool { return it.version == v }) {
			p.items = append(p.items, versionItem{version: v})
		}
	}
	p.cursor = max(min(p.cursor, len(p.items)-1), 0)
}

func (m *model) pickerKey(key string) tea.Cmd {
	p := m.picker
	switch key {
	case "up", "k":
		p.cursor = max(p.cursor-1, 0)
	case "down", "j":
		p.cursor = min(p.cursor+1, len(p.items)-1)
	case "enter", "space":
		if len(p.items) > 0 {
			return m.useVersion(p.items[p.cursor])
		}
	case "x", "delete", "backspace":
		if len(p.items) > 0 {
			m.confirmRemove(p.items[p.cursor].version)
		}
	case "esc", "q", "left":
		m.picker = nil
	}
	return nil
}

func (m *model) useVersion(it versionItem) tea.Cmd {
	if m.status.IsInstalled(it.version) {
		return m.start("Switching to Bolero "+it.version, func(context.Context, install.Progress) (string, error) {
			return "Bolero " + it.version + " is now active.", m.in.UseCompiler(it.version)
		})
	}
	rel := it.rel
	return m.start("Installing Bolero "+it.version, func(ctx context.Context, p install.Progress) (string, error) {
		v, err := m.in.InstallCompiler(ctx, rel, p)
		return "Installed Bolero " + v + ", and made it active.", err
	})
}

func (m *model) confirmRemove(version string) {
	if !m.status.IsInstalled(version) {
		m.setNotice("Bolero "+version+" is not installed.", nil)
		return
	}
	m.menu = &menu{
		title: "Remove Bolero " + version + "?",
		actions: []action{{
			label: "Remove " + version,
			step:  "Removing Bolero " + version,
			run: func(context.Context, install.Progress) (string, error) {
				return "Removed Bolero " + version + ".", m.in.RemoveCompiler(version)
			},
		}},
	}
}
