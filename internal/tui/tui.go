// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package tui is the interactive setup of boleroup.
package tui

import (
	"context"

	"charm.land/bubbles/v2/progress"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"

	"github.com/bolero-lang/boleroup/internal/detect"
	"github.com/bolero-lang/boleroup/internal/install"
	"github.com/bolero-lang/boleroup/internal/release"
	"github.com/bolero-lang/boleroup/internal/shellenv"
)

// Run shows the interactive setup until the user quits.
func Run(ctx context.Context, in *install.Installer, version string) error {
	_, err := tea.NewProgram(newModel(ctx, in, version), tea.WithContext(ctx)).Run()
	return err
}

// component is a part of the stack that boleroup installs from releases.
type component int

const (
	compiler component = iota
	languageServer
	extension
	numComponents
)

var componentRepos = [numComponents]string{
	compiler:       install.CompilerRepo,
	languageServer: install.LanguageServerRepo,
	extension:      install.ExtensionRepo,
}

// latest is the latest release of a component, once it is known.
type latest struct {
	loaded bool
	rel    *release.Release
	err    error
}

type model struct {
	ctx     context.Context
	in      *install.Installer
	version string
	width   int

	detecting      bool
	report         detect.Report
	status         install.Status
	statusErr      error
	pathConfigured bool
	latest         [numComponents]latest

	rows   []row
	cursor int

	picker *picker
	menu   *menu
	job    *job

	notice    string
	noticeErr bool

	spinner spinner.Model
	bar     progress.Model
}

type (
	detectedMsg struct{ report detect.Report }
	latestMsg   struct {
		comp component
		rel  *release.Release
		err  error
	}
)

func newModel(ctx context.Context, in *install.Installer, version string) *model {
	m := &model{
		ctx:     ctx,
		in:      in,
		version: version,
		width:   80,
		spinner: spinner.New(spinner.WithSpinner(spinner.MiniDot), spinner.WithStyle(cursorStyle)),
		bar:     progress.New(progress.WithColors(crimson, accent), progress.WithWidth(30)),
	}
	m.readLocal()
	return m
}

func (m *model) Init() tea.Cmd {
	return tea.Batch(m.detect(), m.fetchLatest(), m.spinner.Tick)
}

// readLocal reads what boleroup installed, which is fast.
func (m *model) readLocal() {
	m.status, m.statusErr = m.in.Status()
	m.pathConfigured = shellenv.Configured(m.in.Home)
	m.buildRows()
}

func (m *model) detect() tea.Cmd {
	m.detecting = true
	ctx := m.ctx
	return func() tea.Msg { return detectedMsg{detect.Run(ctx)} }
}

func (m *model) fetchLatest() tea.Cmd {
	var cmds []tea.Cmd
	for c := range numComponents {
		m.latest[c] = latest{}
		ctx, client, repo := m.ctx, m.in.Client, componentRepos[c]
		cmds = append(cmds, func() tea.Msg {
			rel, err := client.Latest(ctx, repo)
			return latestMsg{c, rel, err}
		})
	}
	return tea.Batch(cmds...)
}

func (m *model) refresh() tea.Cmd {
	m.readLocal()
	return tea.Batch(m.detect(), m.fetchLatest(), m.spinner.Tick)
}

func (m *model) busy() bool {
	if m.detecting || m.job != nil || (m.picker != nil && m.picker.loading) {
		return true
	}
	for _, l := range m.latest {
		if !l.loaded {
			return true
		}
	}
	return false
}

func (m *model) setNotice(text string, err error) {
	if err != nil {
		m.notice, m.noticeErr = err.Error(), true
		return
	}
	m.notice, m.noticeErr = text, false
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		return m, nil
	case spinner.TickMsg:
		if !m.busy() {
			return m, nil
		}
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case detectedMsg:
		m.detecting = false
		m.report = msg.report
		m.buildRows()
		return m, nil
	case latestMsg:
		m.latest[msg.comp] = latest{loaded: true, rel: msg.rel, err: msg.err}
		return m, nil
	case releasesMsg:
		if m.picker != nil {
			m.picker.loaded(msg, m.status)
		}
		return m, nil
	case jobStepMsg:
		if m.job != nil {
			m.job.step, m.job.done, m.job.total = msg.step, msg.done, msg.total
			return m, waitJob(m.job.events)
		}
		return m, nil
	case jobDoneMsg:
		m.job = nil
		m.setNotice(msg.notice, msg.err)
		m.readLocal()
		if m.picker != nil {
			m.picker.sync(m.status)
		}
		return m, tea.Batch(m.detect(), m.spinner.Tick)
	case tea.KeyPressMsg:
		return m, m.key(msg.String())
	}
	return m, nil
}

func (m *model) key(key string) tea.Cmd {
	if key == "ctrl+c" {
		if m.job != nil {
			m.job.cancel()
		}
		return tea.Quit
	}
	if m.job != nil {
		if key == "q" {
			m.setNotice("Wait for the installation to finish, or press ctrl+c to cancel it.", nil)
		}
		return nil
	}
	switch {
	case m.menu != nil:
		return m.menuKey(key)
	case m.picker != nil:
		return m.pickerKey(key)
	}
	switch key {
	case "up", "k":
		m.cursor = max(m.cursor-1, 0)
		m.notice = ""
	case "down", "j":
		m.cursor = min(m.cursor+1, len(m.rows)-1)
		m.notice = ""
	case "enter", "space":
		return m.choose(m.rows[m.cursor])
	case "r":
		m.notice = ""
		return m.refresh()
	case "q":
		return tea.Quit
	}
	return nil
}
