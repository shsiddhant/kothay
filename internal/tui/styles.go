/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package tui

import (
	"charm.land/lipgloss/v2"
)

var (
	ColorPrimary = lipgloss.Color("5")   // Purple
	ColorMuted   = lipgloss.Color("244") // Grey
	ColorGreen   = lipgloss.Color("2")   // Green
	ColorError   = lipgloss.Color("9")   //Red
)

type styles struct {
	activeTabStyle   lipgloss.Style
	inactiveTabStyle lipgloss.Style
	pane             lipgloss.Style
	activePane       lipgloss.Style
	item             lipgloss.Style
	selectedItem     lipgloss.Style
	footer           lipgloss.Style
	infoStyle        lipgloss.Style
	errStyle         lipgloss.Style
}

func defaultStyles() styles {
	pane := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorMuted).
		Padding(0, 1)

	itemStyle := lipgloss.NewStyle().PaddingLeft(2)

	tabStyle := lipgloss.NewStyle().Padding(0, 2)

	alertStyle := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
	infoStyle := alertStyle.BorderForeground(ColorGreen).Foreground(ColorGreen)
	errStyle := alertStyle.BorderForeground(ColorError).Foreground(ColorError)

	return styles{
		activeTabStyle:   tabStyle.Foreground(ColorPrimary).Bold(true),
		inactiveTabStyle: tabStyle.Foreground(ColorMuted),
		pane:             pane,
		activePane:       pane.BorderForeground(ColorPrimary),
		item:             itemStyle,
		selectedItem: itemStyle.
			Foreground(ColorPrimary).
			Bold(true),
		footer: lipgloss.NewStyle().Foreground(lipgloss.NoColor{}),

		infoStyle: infoStyle,
		errStyle:  errStyle,
	}
}
