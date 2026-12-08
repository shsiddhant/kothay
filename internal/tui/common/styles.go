/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package common

import (
	"charm.land/lipgloss/v2"
)

var (
	ColorPrimary = lipgloss.Color("12")  // Bright Blue
	ColorMuted   = lipgloss.Color("244") // Grey
	ColorGreen   = lipgloss.Color("2")   // Green
	ColorError   = lipgloss.Color("9")   //Red
)

type Styles struct {
	ActiveTabStyle   lipgloss.Style
	InactiveTabStyle lipgloss.Style
	Pane             lipgloss.Style
	ActivePane       lipgloss.Style
	ListTitle        lipgloss.Style
	Item             lipgloss.Style
	StyledItem       lipgloss.Style
	SelectedItem     lipgloss.Style
	Footer           lipgloss.Style
	InfoStyle        lipgloss.Style
	ErrStyle         lipgloss.Style

	UnfocusedSelection lipgloss.Style
}

func DefaultStyles() Styles {
	pane := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorMuted).
		Padding(0, 1)

	itemStyle := lipgloss.NewStyle().PaddingLeft(2)
	coloredItemStyle := itemStyle.Foreground(ColorPrimary).Bold(true)

	tabStyle := lipgloss.NewStyle().Padding(0, 2).Bold(true)

	alertStyle := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
	infoStyle := alertStyle.BorderForeground(ColorGreen).Foreground(ColorGreen)
	errStyle := alertStyle.BorderForeground(ColorError).Foreground(ColorError)

	return Styles{
		ActiveTabStyle:   tabStyle.Foreground(ColorPrimary).Bold(true).Reverse(true),
		InactiveTabStyle: tabStyle.Foreground(ColorMuted),
		Pane:             pane,
		ActivePane:       pane.BorderForeground(ColorPrimary),
		ListTitle:        coloredItemStyle.PaddingBottom(1),
		Item:             itemStyle,
		StyledItem:       coloredItemStyle,
		SelectedItem:     coloredItemStyle.Reverse(true),
		Footer:           lipgloss.NewStyle().Foreground(lipgloss.NoColor{}),

		InfoStyle: infoStyle,
		ErrStyle:  errStyle,

		UnfocusedSelection: itemStyle.Foreground(ColorPrimary).Reverse(true),
	}
}
