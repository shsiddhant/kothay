/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package browser

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/shsiddhant/kothay/internal/db"
	"github.com/shsiddhant/kothay/internal/tui/common"
	scrolllist "github.com/shsiddhant/kothay/internal/tui/scroll_list"
)

type errMsg struct {
	reqID int
	err   error
}

func loadItemsCmd(reqID int, path, selectKey string) tea.Cmd {
	return func() tea.Msg {
		entries, err := os.ReadDir(path)
		if err != nil {
			return errMsg{reqID: reqID, err: err}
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

		return dirLoadedMsg{
			reqID:     reqID,
			path:      path,
			items:     items,
			selectKey: selectKey,
		}
	}
}

func (m *browserModel) tagItemsCmd(tags []string) tea.Cmd {
	targets := m.items.TargetItems()
	if len(targets) == 0 {
		return nil
	}
	store := m.store

	return func() tea.Msg {
		items := make([]db.ResourceInput, 0, len(targets))

		for _, t := range targets {
			if bi, ok := t.(browserItem); ok {
				items = append(items, db.ResourceInput{
					Path:  bi.path,
					IsDir: bi.isDir,
				})
			}
		}
		res, err := store.TagResources(context.Background(), items, tags)
		if err != nil {
			return common.TagsUpdatedMsg{Err: err}
		}
		resStr := "resources"
		if res.ResourcesTagged == 1 {
			resStr = "resource"
		}

		tagStr := "links"
		if res.TagsAdded == 1 {
			tagStr = "link"
		}

		summary := fmt.Sprintf(
			"Tagged %d %s (%d tag %s added)\n",
			res.ResourcesTagged,
			resStr,
			res.TagsAdded,
			tagStr,
		)
		return common.TagsUpdatedMsg{Summary: summary}
	}
}

func (m *browserModel) startLoad(path, selectKey string) tea.Cmd {
	m.loadSeq++
	return loadItemsCmd(m.loadSeq, path, selectKey)
}
