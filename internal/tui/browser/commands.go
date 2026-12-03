/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package browser

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	scrolllist "github.com/shsiddhant/kothay/internal/tui/scroll_list"
)

type errMsg error

func loadItemsCmd(path string, resetCursor bool) tea.Cmd {
	return func() tea.Msg {
		entries, err := os.ReadDir(path)
		if err != nil {
			return errMsg(err)
		}
		items := make([]scrolllist.Item, 0, len(entries))

		for _, entry := range entries {
			entryName := entry.Name()
			fullPath := filepath.Join(path, entry.Name())
			isDir := entry.IsDir()

			if entry.Type()&os.ModeSymlink != 0 {
				if info, err := os.Stat(fullPath); err == nil {
					isDir = info.IsDir()
				}
			}

			items = append(
				items,
				browserItem{
					name:     entryName,
					sortName: strings.ToLower(entryName),
					path:     fullPath,
					isDir:    isDir,
				},
			)
		}

		slices.SortFunc(items, func(a, b scrolllist.Item) int {
			itemA, itemB := a.(browserItem), b.(browserItem)
			if itemA.isDir != itemB.isDir {
				if itemA.isDir {
					return -1
				}
				return 1
			}
			if itemA.sortName != itemB.sortName {
				return cmp.Compare(itemA.sortName, itemB.sortName)
			}
			return cmp.Compare(itemA.name, itemB.name)
		})

		return dirLoadedMsg{path: path, items: items, resetCursor: resetCursor}
	}
}
