/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package tui

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/charmbracelet/x/ansi"

	"github.com/shsiddhant/kothay/internal/db"
	scrolllist "github.com/shsiddhant/kothay/internal/tui/scroll_list"
)

type pathItem interface {
	scrolllist.Item
	Dir() bool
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
func (r resourceItem) Dir() bool           { return r.IsDir }

type openResourceMsg struct {
	name string
	err  error
}

func (r resourceItem) openWithXDG() tea.Cmd {
	return func() tea.Msg {
		name := filepath.Base(r.Path)
		if _, err := os.Stat(r.Path); errors.Is(err, os.ErrNotExist) {
			kind := "file"
			if r.IsDir {
				kind = "directory"
			}
			return openResourceMsg{
				name: name,
				err:  fmt.Errorf("%s does not exist", kind),
			}
		}
		cmd := exec.Command("xdg-open", r.Path)

		if err := cmd.Run(); err != nil {
			return openResourceMsg{name: name, err: err}
		}
		return openResourceMsg{name: name, err: nil}
	}
}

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

func (d compactItemDelegate) Height() int  { return 1 }
func (d compactItemDelegate) Spacing() int { return 0 }

func (d compactItemDelegate) Update(
	_ tea.Msg,
	_ *scrolllist.Model,
) tea.Cmd {
	return nil
}

func (d compactItemDelegate) Render(
	w io.Writer,
	m scrolllist.Model,
	index int,
	item scrolllist.Item,
) {

	style := d.styles.item
	if index == m.Index() && d.focused {
		style = d.styles.selectedItem
	}

	prefix := " "
	if _, ok := d.selected[item.FilterValue()]; ok {
		prefix = "▌"
	}

	suffix := ""
	if pi, ok := item.(pathItem); ok && pi.Dir() {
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

	fmt.Fprint(w, style.Render(title))
}
