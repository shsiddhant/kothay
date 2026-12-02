/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package tui

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type browserModel struct {
	width  int
	height int
}

func (m browserModel) Init() tea.Cmd             { return nil }
func (m browserModel) Title() string             { return "Browser" }
func (m browserModel) CanSwitchTab() bool        { return true }
func (m browserModel) ShortHelp() []key.Binding  { return nil }
func (m browserModel) FullHelp() [][]key.Binding { return nil }
func (m browserModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	}
	return m, nil
}
func (m browserModel) View() tea.View {
	content := lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		"Not Implemented",
	)
	return tea.NewView(content)
}
