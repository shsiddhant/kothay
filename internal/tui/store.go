/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package tui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/shsiddhant/kothay/internal/db"
	scrolllist "github.com/shsiddhant/kothay/internal/tui/scroll_list"
)

type Store interface {
	FindResources(ctx context.Context, rawTagSegments []string) ([]db.Resource, error)
	GetTagCounts(ctx context.Context, rawSegment string) ([]db.TagCount, error)
}

type (
	tagCountsLoadedMsg []scrolllist.Item
	resourcesLoadedMsg []scrolllist.Item
	errMsg             error
)

func loadTagCountsCmd(store Store, rawSegment string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		counts, err := store.GetTagCounts(ctx, rawSegment)
		if err != nil {
			return errMsg(err)
		}

		items := make([]scrolllist.Item, len(counts))
		for i, c := range counts {
			items[i] = tagItem{TagCount: c}
		}
		return tagCountsLoadedMsg(items)
	}
}

func findResourcesCmd(store Store, rawTagSegments []string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		res, err := store.FindResources(ctx, rawTagSegments)
		if err != nil {
			return errMsg(err)
		}

		items := make([]scrolllist.Item, len(res))
		for i, r := range res {
			items[i] = resourceItem{Resource: r}
		}
		return resourcesLoadedMsg(items)
	}
}
