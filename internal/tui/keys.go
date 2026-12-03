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

type indexKeyMap struct {
	Left   key.Binding
	Right  key.Binding
	Toggle key.Binding
	Clear  key.Binding

	Open key.Binding
}

func defaultIndexKeyMap() indexKeyMap {
	return indexKeyMap{
		Left: key.NewBinding(key.WithKeys("left", "h"), key.WithHelp("←/h", "left")),
		Right: key.NewBinding(
			key.WithKeys("right", "l"),
			key.WithHelp("→/l", "right"),
		),
		Toggle: key.NewBinding(
			key.WithKeys("space"),
			key.WithHelp("space", "toggle tag selection"),
		),
		Clear: key.NewBinding(
			key.WithKeys("c"),
			key.WithHelp("c", "clear tags selection"),
		),
		Open: key.NewBinding(key.WithKeys("o"), key.WithHelp("o", "open path")),
	}
}

type browserKeyMap struct {
	Left  key.Binding
	Right key.Binding
}

func defaultBrowserKeyMap() browserKeyMap {
	return browserKeyMap{
		Left: key.NewBinding(
			key.WithKeys("left", "h"),
			key.WithHelp("←/h", "parent dir"),
		),
		Right: key.NewBinding(
			key.WithKeys("right", "l"),
			key.WithHelp("→/l", "open dir"),
		),
	}
}
