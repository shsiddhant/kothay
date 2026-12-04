/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package tui

import "charm.land/bubbles/v2/key"

type globalKeyMap struct {
	CycleTab      key.Binding
	Quit          key.Binding
	ForceQuit     key.Binding
	CommandMode   key.Binding
	CancelCommand key.Binding
	SubmitCommand key.Binding
}

func defaultGlobalKeyMap() globalKeyMap {
	return globalKeyMap{
		CycleTab: key.NewBinding(
			key.WithKeys("tab"),
			key.WithHelp("tab", "next tab"),
		),
		Quit: key.NewBinding(
			key.WithKeys("ctrl+c", "q"),
			key.WithHelp("ctrl+c/q", "quit"),
		),
		ForceQuit: key.NewBinding(
			key.WithKeys("ctrl+c"),
		),
		CommandMode: key.NewBinding(
			key.WithKeys(":"),
			key.WithHelp(":", "open command mode"),
		),
		CancelCommand: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "cancel"),
		),
		SubmitCommand: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "run"),
		),
	}
}
