/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package common

import "charm.land/bubbles/v2/key"

type SelectionKeyMap struct {
	Toggle    key.Binding
	Clear     key.Binding
	SelectAll key.Binding
}

func DefaultSelectionKeyMap() SelectionKeyMap {
	return SelectionKeyMap{
		Toggle: key.NewBinding(
			key.WithKeys("space"),
			key.WithHelp("space", "toggle selection"),
		),
		Clear: key.NewBinding(
			key.WithKeys("c"),
			key.WithHelp("c", "clear selection"),
		),
		SelectAll: key.NewBinding(
			key.WithKeys("ctrl+a"),
			key.WithHelp("ctrl+a", "select all"),
		),
	}
}
