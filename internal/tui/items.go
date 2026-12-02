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
	"charm.land/lipgloss/v2"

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

	style := d.styles.item
	if index == m.Index() && d.focused {
		style = d.styles.selectedItem
	}

	prefix := " "
	if _, ok := d.selected[ti.FilterValue()]; ok {
		prefix = "▌"
	}

	suffix := ""
	if r, ok := listItem.(resourceItem); ok && r.IsDir {
		suffix = string(os.PathSeparator)
	}

	maxWidth := max(
		0,
		m.Width()-style.GetHorizontalFrameSize()-lipgloss.Width(
			prefix,
		)-lipgloss.Width(
			suffix,
		),
	)

	title := prefix + ansi.Truncate(ti.Title(), maxWidth, "…") + suffix

	fmt.Fprint(w, style.Render(title))
}
