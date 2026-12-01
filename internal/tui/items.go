/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package tui

import (
	"fmt"
	"io"
	"os"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"

	"github.com/charmbracelet/x/ansi"

	"github.com/shsiddhant/kothay/internal/db"
)

type titledItem interface {
	list.Item
	Title() string
}

type tagItem struct {
	db.TagCount
}

func (t tagItem) FilterValue() string { return t.Tag }
func (t tagItem) Title() string       { return fmt.Sprintf("%s (%d)", t.Tag, t.Count) }

type resourceItem struct {
	db.Resource
}

func (r resourceItem) FilterValue() string { return r.Path }
func (r resourceItem) Title() string       { return r.Path }

type compactItemDelegate struct {
	styles   styles
	focused  bool
	selected map[string]struct{}
}

func newCompactItemDelegate(
	styles styles,
	focused bool,
	selected map[string]struct{},
) compactItemDelegate {
	return compactItemDelegate{styles: styles, focused: focused, selected: selected}
}

func (d compactItemDelegate) Height() int                             { return 1 }
func (d compactItemDelegate) Spacing() int                            { return 0 }
func (d compactItemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d compactItemDelegate) Render(
	w io.Writer,
	m list.Model,
	index int,
	listItem list.Item,
) {
	ti, ok := listItem.(titledItem)
	if !ok {
		return
	}

	title := ti.Title()

	if _, ok := d.selected[ti.FilterValue()]; ok {
		title = "▌" + title
	} else {
		title = " " + title
	}

	maxWidth := max(0, m.Width()-2)
	if r, ok := listItem.(resourceItem); ok && r.IsDir {
		title = ansi.Truncate(title, max(0, maxWidth-1), "…") +
			string(os.PathSeparator)
	} else {
		title = ansi.Truncate(title, maxWidth, "…")
	}

	fn := d.styles.item.Render
	if index == m.Index() {
		selStyle := d.styles.item
		if d.focused {
			selStyle = d.styles.selectedItem
		}
		fn = func(s ...string) string {
			return selStyle.Render(s...)
		}
	}

	fmt.Fprint(w, fn(title))
}
