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

	tea "charm.land/bubbletea/v2"
)

type OpenResourceMsg struct {
	Name string
	Err  error
}

func OpenWithXDG(path string, isDir bool) tea.Cmd {
	return func() tea.Msg {
		name := filepath.Base(path)
		if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
			kind := "file"
			if isDir {
				kind = "directory"
			}
			return OpenResourceMsg{
				Name: name,
				Err:  fmt.Errorf("%s does not exist", kind),
			}
		}
		cmd := exec.Command("xdg-open", path)

		if err := cmd.Run(); err != nil {
			return OpenResourceMsg{Name: name, Err: err}
		}
		return OpenResourceMsg{Name: name, Err: nil}
	}
}
