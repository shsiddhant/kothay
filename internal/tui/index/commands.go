/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package index

import (
	"context"
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/shsiddhant/kothay/internal/tui/common"
	scrolllist "github.com/shsiddhant/kothay/internal/tui/scroll_list"
)

type (
	tagCountsLoadedMsg []scrolllist.Item
	resourcesLoadedMsg []scrolllist.Item
	errMsg             error
)

func loadTagCountsCmd(store common.Store, rawSegment string) tea.Cmd {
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

func findResourcesCmd(store common.Store, rawTagSegments []string) tea.Cmd {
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

func (m *indexModel) untagResourcesCmd(all bool, tags []string) tea.Cmd {
	targets := m.resources.TargetItems()
	if len(targets) == 0 {
		return nil
	}
	store := m.store

	return func() tea.Msg {
		paths := make([]string, 0, len(targets))

		for _, t := range targets {
			if ri, ok := t.(resourceItem); ok {
				paths = append(paths, ri.Path)
			}
		}
		if all {
			count, err := store.UntagResourcesAll(context.Background(), paths)
			if err != nil {
				return common.TagsUpdatedMsg{Err: err}
			}
			resStr := "resources"
			if count == 1 {
				resStr = "resource"
			}
			return common.TagsUpdatedMsg{
				Summary: fmt.Sprintf("Untagged %d %s\n", count, resStr),
			}
		}
		res, err := store.UntagResources(context.Background(), paths, tags)
		if err != nil {
			return common.TagsUpdatedMsg{Err: err}
		}
		resStr := "resources"
		if res.ResourcesRemoved == 1 {
			resStr = "resource"
		}

		tagStr := "links"
		if res.TagsRemoved == 1 {
			tagStr = "link"
		}

		summary := fmt.Sprintf(
			"Removed %d tag %s (%d %s removed)\n",
			res.TagsRemoved,
			tagStr,
			res.ResourcesRemoved,
			resStr,
		)
		return common.TagsUpdatedMsg{Summary: summary}
	}
}
