// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

var (
	crimson = lipgloss.Color("#521835")
	accent  = lipgloss.Color("#E0457B")

	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Background(crimson).Padding(0, 1)
	sectionStyle = lipgloss.NewStyle().Bold(true).Foreground(accent)
	cursorStyle  = lipgloss.NewStyle().Bold(true).Foreground(accent)
	selectStyle  = lipgloss.NewStyle().Bold(true)
	okStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("#3FB950"))
	warnStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#D29922"))
	errStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#F85149"))
	newStyle     = lipgloss.NewStyle().Foreground(accent)
	dimStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#8B949E"))
	boxStyle     = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(accent).Padding(0, 1)
)

// cell fits a styled string into exactly width columns.
func cell(s string, width int) string {
	s = ansi.Truncate(s, width, "…")
	return s + strings.Repeat(" ", max(width-lipgloss.Width(s), 0))
}
