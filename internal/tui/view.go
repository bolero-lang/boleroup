// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const (
	maxLabelWidth = 30
	maxStateWidth = 30
)

func (m *model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	v.WindowTitle = "Bolero setup"
	return v
}

func (m *model) render() string {
	var b strings.Builder
	b.WriteString("\n " + titleStyle.Render("Bolero setup") + dimStyle.Render("  boleroup "+m.version+" · "+m.in.Home.Root))
	if m.detecting {
		b.WriteString("  " + m.spinner.View() + dimStyle.Render(" detecting"))
	}
	b.WriteString("\n\n")
	if m.picker != nil {
		m.renderPicker(&b)
	} else {
		m.renderRows(&b)
	}
	b.WriteString("\n")
	m.renderBottom(&b)
	return b.String()
}

func (m *model) renderRows(b *strings.Builder) {
	type cells struct{ label, state, note string }
	all := make([]cells, len(m.rows))
	labelW, stateW := 0, 0
	for i, r := range m.rows {
		c := &all[i]
		c.label, c.state, c.note = m.cells(r)
		labelW = max(labelW, lipgloss.Width(c.label))
		stateW = max(stateW, lipgloss.Width(c.state))
	}
	labelW, stateW = min(labelW, maxLabelWidth), min(stateW, maxStateWidth)
	noteW := max(m.width-labelW-stateW-6, 10)

	section := ""
	for i, r := range m.rows {
		if s := r.section(); s != section {
			if section != "" {
				b.WriteString("\n")
			}
			section = s
			b.WriteString(" " + sectionStyle.Render(strings.ToUpper(s)) + "\n")
		}
		c := all[i]
		prefix := "   "
		if i == m.cursor && m.menu == nil {
			prefix = cursorStyle.Render(" ▸ ")
			c.label = selectStyle.Render(c.label)
		}
		line := prefix + cell(c.label, labelW) + " " + cell(c.state, stateW) + " " + cell(c.note, noteW)
		b.WriteString(strings.TrimRight(line, " ") + "\n")
	}
	if m.menu == nil && m.job == nil && len(m.rows) > 0 {
		b.WriteString("\n " + dimStyle.Render(m.describe(m.rows[m.cursor])) + "\n")
	}
}

// describe explains the selected row.
func (m *model) describe(r row) string {
	switch r.kind {
	case rowCompiler:
		return "The bolero and bolerofmt commands. Enter to install, switch or remove versions."
	case rowLanguageServer:
		return "bolerols, which gives editors completion, diagnostics and navigation."
	case rowEditor:
		if r.editor.Err != nil {
			return "Cannot list the extensions: " + r.editor.Err.Error()
		}
		if r.editor.SupportsExtension {
			return "Enter to install or update the Bolero extension. It needs the compiler and bolerols."
		}
		return "There is no Bolero extension for " + r.editor.Name + " yet; configure bolerols as its language server."
	case rowNoEditor:
		return "Install an editor such as Visual Studio Code, then press r to look again."
	case rowPath:
		return "Adds " + strings.Join(m.in.Home.PathDirs(), " and ") + " to PATH, so terminals and editors find bolero."
	case rowGo:
		return "Bolero does not need Go. Go is needed only to build Bolero from source."
	case rowOtherBolero:
		return "A Bolero toolchain boleroup did not install. The first bolero on PATH wins."
	}
	return ""
}

func (m *model) renderPicker(b *strings.Builder) {
	p := m.picker
	b.WriteString(" " + sectionStyle.Render("COMPILER VERSIONS") + "\n")
	if p.loading {
		b.WriteString("   " + m.spinner.View() + dimStyle.Render(" loading releases") + "\n")
	}
	if p.err != nil {
		b.WriteString("   " + errStyle.Render(shortError(p.err)) + "\n")
	}
	for i, it := range p.items {
		prefix := "   "
		version := it.version
		if i == p.cursor && m.menu == nil {
			prefix = cursorStyle.Render(" ▸ ")
			version = selectStyle.Render(version)
		}
		date := ""
		if !it.published.IsZero() {
			date = it.published.Local().Format("2006-01-02 15:04")
		}
		var tags []string
		if it.latest {
			tags = append(tags, newStyle.Render("latest"))
		}
		if m.status.IsInstalled(it.version) {
			tags = append(tags, "installed")
		}
		if it.version == m.status.Active {
			tags = append(tags, okStyle.Render("active"))
		}
		if it.rel == nil {
			tags = append(tags, dimStyle.Render("no longer listed"))
		}
		b.WriteString(prefix + cell(version, 26) + " " + cell(dimStyle.Render(date), 17) + " " + strings.Join(tags, dimStyle.Render(" · ")) + "\n")
	}
}

func (m *model) renderBottom(b *strings.Builder) {
	switch {
	case m.menu != nil:
		b.WriteString(m.renderMenu() + "\n")
	case m.job != nil:
		b.WriteString(" " + m.spinner.View() + " " + m.job.step)
		if m.job.total > 0 {
			b.WriteString("  " + m.bar.ViewAs(float64(m.job.done)/float64(m.job.total)))
			b.WriteString(dimStyle.Render(fmt.Sprintf("  %s / %s", size(m.job.done), size(m.job.total))))
		}
		b.WriteString("\n")
	case m.notice != "":
		style, mark := okStyle, "✓ "
		if m.noticeErr {
			style, mark = errStyle, "✗ "
		}
		text := lipgloss.NewStyle().Width(max(m.width-4, 20)).Render(m.notice)
		b.WriteString(" " + style.Render(mark) + strings.ReplaceAll(text, "\n", "\n   ") + "\n")
	}
	b.WriteString("\n " + dimStyle.Render(m.help()) + "\n")
}

func (m *model) renderMenu() string {
	var lines []string
	lines = append(lines, selectStyle.Render(m.menu.title), "")
	for i, a := range m.menu.actions {
		if i == m.menu.cursor {
			lines = append(lines, cursorStyle.Render("▸ ")+selectStyle.Render(a.label))
		} else {
			lines = append(lines, "  "+a.label)
		}
	}
	return " " + strings.ReplaceAll(boxStyle.Render(strings.Join(lines, "\n")), "\n", "\n ")
}

func (m *model) help() string {
	switch {
	case m.job != nil:
		return "ctrl+c cancel and quit"
	case m.menu != nil:
		return "↑/↓ move · enter confirm · esc cancel"
	case m.picker != nil:
		return "↑/↓ move · enter install and use · x remove · esc back"
	}
	return "↑/↓ move · enter select · r refresh · q quit"
}

func size(n int64) string {
	const mb = 1 << 20
	if n < mb {
		return fmt.Sprintf("%d KB", n>>10)
	}
	return fmt.Sprintf("%.1f MB", float64(n)/mb)
}
