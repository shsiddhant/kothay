/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package tui

import "charm.land/bubbles/v2/key"

type globalKeyMap struct {
	CycleTab key.Binding
	Quit     key.Binding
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
	}
}
