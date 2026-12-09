/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package browser

import (
	"charm.land/bubbles/v2/key"

	"github.com/shsiddhant/kothay/internal/tui/common"
)

type KeyMap struct {
	Left  key.Binding
	Right key.Binding
	common.SelectionKeyMap

	ToggleHidden key.Binding
}

func DefaultKeyMap() KeyMap {
	return KeyMap{
		Left: key.NewBinding(
			key.WithKeys("left", "h"),
			key.WithHelp("←/h", "parent dir"),
		),
		Right: key.NewBinding(
			key.WithKeys("right", "l"),
			key.WithHelp("→/l", "open dir"),
		),
		SelectionKeyMap: common.DefaultSelectionKeyMap(),
		ToggleHidden: key.NewBinding(
			key.WithKeys("ctrl+h"),
			key.WithHelp("ctrl+h", "toggle hidden"),
		),
	}
}
