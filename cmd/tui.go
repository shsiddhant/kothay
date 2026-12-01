/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package cmd

import (
	tea "charm.land/bubbletea/v2"

	"github.com/shsiddhant/kothay/internal/tui"
)

type TuiCmd struct{}

func (cmd *TuiCmd) Run(ctx *AppContext) error {
	store := ctx.DB
	p := tea.NewProgram(tui.NewModel(store))
	if _, err := p.Run(); err != nil {
		return err
	}
	return nil
}
