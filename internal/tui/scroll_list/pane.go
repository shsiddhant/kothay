/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package scrolllist

import (
	"fmt"
	"io"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/shsiddhant/kothay/internal/tui/common"
)

type pathItem interface {
	Item
	Dir() bool
}

type styledDirItem interface {
	pathItem
	StyleDir() bool
}

func NewPaneList(
	title string,
	styles common.Styles,
	focused bool,
	selected map[string]struct{},
) Model {
	l := New(nil, NewCompactItemDelegate(styles, focused, selected), 0, 0)
	l.Title = title
	l.TitleStyle = styles.ListTitle
	return l
}

type compactItemDelegate struct {
	styles   common.Styles
	focused  bool
	selected map[string]struct{}
}

func NewCompactItemDelegate(
	styles common.Styles,
	focused bool,
	selected map[string]struct{},
) compactItemDelegate {
	return compactItemDelegate{styles: styles, focused: focused, selected: selected}
}

func (d compactItemDelegate) Height() int  { return 1 }
func (d compactItemDelegate) Spacing() int { return 0 }

func (d compactItemDelegate) Update(
	_ tea.Msg,
	_ *Model,
) tea.Cmd {
	return nil
}

func (d compactItemDelegate) Render(
	w io.Writer,
	m Model,
	index int,
	item Item,
) {

	isDir := false
	styleDir := false
	if pi, ok := item.(pathItem); ok && pi.Dir() {
		isDir = true
		if sdi, ok := item.(styledDirItem); ok && sdi.StyleDir() {
			styleDir = true
		}
	}

	style := d.styles.Item
	if styleDir {
		style = d.styles.StyledItem
	}
	if index == m.Index() && d.focused {
		style = d.styles.SelectedItem
	}

	prefix := " "
	if _, ok := d.selected[item.FilterValue()]; ok {
		prefix = "▌"
	}

	suffix := ""
	if isDir {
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

	title := prefix + ansi.Truncate(item.Title(), maxWidth, "…") + suffix

	fmt.Fprint(w, style.Width(m.Width()).Render(title))
}
