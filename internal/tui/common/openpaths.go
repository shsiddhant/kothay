/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package common

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/shsiddhant/kothay/internal/tui/alerts"
)

func OpenWithXDG(path string, isDir bool) tea.Cmd {
	return func() tea.Msg {
		name := filepath.Base(path)
		if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
			kind := "file"
			if isDir {
				kind = "directory"
			}
			return alerts.NotifyMsg{
				Kind: alerts.AlertError,
				Text: fmt.Sprintf(
					"Failed to open %s: %s does not exist",
					name,
					kind,
				),
				Duration: 3 * time.Second,
			}
		}
		cmd := exec.Command("xdg-open", path)

		if err := cmd.Run(); err != nil {
			return alerts.NotifyMsg{
				Kind:     alerts.AlertError,
				Text:     fmt.Sprintf("Failed to open %s: %v", name, err),
				Duration: 3 * time.Second,
			}
		}
		return alerts.NotifyMsg{
			Kind:     alerts.AlertInfo,
			Text:     fmt.Sprintf("Opening %s ...", name),
			Duration: 2 * time.Second,
		}
	}
}
