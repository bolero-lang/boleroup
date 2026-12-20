// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tui

import (
	"context"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/bolero-lang/boleroup/internal/archive/archivetest"
	"github.com/bolero-lang/boleroup/internal/detect"
	"github.com/bolero-lang/boleroup/internal/fakegh"
	"github.com/bolero-lang/boleroup/internal/home"
	"github.com/bolero-lang/boleroup/internal/install"
)

// drive runs cmd and the commands its messages lead to, like the program
// loop does, except for spinner ticks.
func drive(m *model, cmd tea.Cmd) {
	queue := []tea.Cmd{cmd}
	for len(queue) > 0 {
		cmd, queue = queue[0], queue[1:]
		if cmd == nil {
			continue
		}
		switch msg := cmd().(type) {
		case nil, spinner.TickMsg:
		case tea.BatchMsg:
			queue = append(queue, msg...)
		default:
			_, next := m.Update(msg)
			queue = append(queue, next)
		}
	}
}

func press(m *model, keys ...tea.KeyPressMsg) {
	for _, k := range keys {
		_, cmd := m.Update(k)
		drive(m, cmd)
	}
}

var (
	enter = tea.KeyPressMsg{Code: tea.KeyEnter}
	down  = tea.KeyPressMsg{Code: tea.KeyDown}
	esc   = tea.KeyPressMsg{Code: tea.KeyEscape}
	x     = tea.KeyPressMsg{Code: 'x', Text: "x"}
)

func screen(m *model) string { return ansi.Strip(m.render()) }

func TestModel(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	gh := fakegh.New(t)
	name := install.CompilerAsset(runtime.GOOS, runtime.GOARCH)
	for _, tag := range []string{
		"go1.27.5-1111111111111111111111111111111111111111",
		"go1.27.5-2222222222222222222222222222222222222222",
	} {
		gh.Publish(install.CompilerRepo, tag, map[string][]byte{
			name: archivetest.Bytes(t, name, []archivetest.File{{Name: "go/bin/" + home.Exe("bolero"), Data: tag, Mode: 0o755}}),
		})
	}
	in := install.New(home.Home{Root: filepath.Join(t.TempDir(), ".bolero")}, gh.Client())

	m := newModel(context.Background(), in, "test")
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
	drive(m, m.fetchLatest())
	m.Update(detectedMsg{detect.Report{Editors: []detect.Editor{
		{Name: "Visual Studio Code", Version: "1.138.0", SupportsExtension: true},
		{Name: "Neovim", Version: "0.13.0"},
	}}})

	s := screen(m)
	for _, want := range []string{"Compiler", "not installed", "go1.27.5-222222222222 available", "no release published yet", "Visual Studio Code 1.138.0", "extension not installed", "Neovim", "PATH", "not set up"} {
		if !strings.Contains(s, want) {
			t.Errorf("main screen lacks %q:\n%s", want, s)
		}
	}

	press(m, enter)
	if s := screen(m); !strings.Contains(s, "COMPILER VERSIONS") || !strings.Contains(s, "go1.27.5-222222222222") || !strings.Contains(s, "latest") {
		t.Fatalf("picker:\n%s", s)
	}

	press(m, down, enter)
	if m.status.Active != "go1.27.5-111111111111" {
		t.Fatalf("after installing the second item: active %q, notice %q", m.status.Active, m.notice)
	}
	if s := screen(m); !strings.Contains(s, "Installed Bolero go1.27.5-111111111111, and made it active.") || !strings.Contains(s, "installed · active") {
		t.Errorf("picker after install:\n%s", s)
	}

	press(m, x)
	if s := screen(m); !strings.Contains(s, "Remove Bolero go1.27.5-111111111111?") {
		t.Fatalf("remove confirmation:\n%s", s)
	}
	press(m, enter)
	if len(m.status.Toolchains) != 0 || m.status.Active != "" {
		t.Errorf("after removal: status %+v, notice %q", m.status, m.notice)
	}

	press(m, esc)
	if m.picker != nil {
		t.Fatal("esc did not close the picker")
	}

	press(m, down, enter)
	if !m.noticeErr || !strings.Contains(m.notice, "no release published yet") {
		t.Errorf("language server without releases: notice %q", m.notice)
	}

	// The detection after the jobs found no editors, as PATH is empty.
	m.Update(detectedMsg{detect.Report{Editors: []detect.Editor{{Name: "Neovim"}}}})
	press(m, down, enter)
	if m.noticeErr || !strings.Contains(m.notice, "Neovim has no Bolero extension") {
		t.Errorf("Neovim: notice %q", m.notice)
	}
}

func TestPathMenu(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("PATH setup writes to the registry")
	}
	t.Setenv("PATH", t.TempDir())
	user := t.TempDir()
	t.Setenv("HOME", user)
	t.Setenv("SHELL", "/bin/sh")
	gh := fakegh.New(t)
	in := install.New(home.Home{Root: filepath.Join(user, ".bolero")}, gh.Client())
	m := newModel(context.Background(), in, "test")
	drive(m, m.fetchLatest())
	m.Update(detectedMsg{})

	for m.rows[m.cursor].kind != rowPath {
		press(m, down)
	}
	press(m, enter)
	if m.menu == nil {
		t.Fatal("enter on PATH opened no menu")
	}
	press(m, enter)
	if m.noticeErr || !strings.Contains(m.notice, ".profile") || !m.pathConfigured {
		t.Errorf("after PATH setup: notice %q, configured %v", m.notice, m.pathConfigured)
	}
	if s := screen(m); !strings.Contains(s, "set up, open a new terminal") {
		t.Errorf("screen after PATH setup:\n%s", s)
	}
}
