/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package index

import (
	"charm.land/bubbles/v2/key"

	"github.com/shsiddhant/kothay/internal/tui/common"
)

type KeyMap struct {
	Left  key.Binding
	Right key.Binding
	common.SelectionKeyMap

	Open key.Binding
}

func DefaultKeyMap() KeyMap {
	return KeyMap{
		Left: key.NewBinding(key.WithKeys("left", "h"), key.WithHelp("←/h", "left")),
		Right: key.NewBinding(
			key.WithKeys("right", "l"),
			key.WithHelp("→/l", "right"),
		),
		SelectionKeyMap: common.DefaultSelectionKeyMap(),
		Open: key.NewBinding(
			key.WithKeys("o"),
			key.WithHelp("o", "open path"),
		),
	}
}
