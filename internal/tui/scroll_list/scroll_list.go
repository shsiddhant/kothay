/*
   SPDX-FileCopyrightText: 2020-2026 Charmbracelet, Inc.
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: MIT AND GPL-3.0-or-later

   Portions of code are taken from https://github.com/charmbracelet/bubbles.
   The bubbles/table and bubbles/list models have been adapted into
   a scrollable list model.
   Modified by Siddhant Sharma in 2026 for kothay
*/

package scrolllist

import (
	"fmt"
	"io"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type Item interface {
	FilterValue() string
	Title() string
	// Key is the unique identifier used for selection and navigation in the list.
	// It should remain stable during item's lifetime and not conflict with
	// other items in the list.
	Key() string
}

type ItemDelegate interface {
	Height() int
	Spacing() int
	Update(msg tea.Msg, m *Model) tea.Cmd
	Render(w io.Writer, m Model, index int, listItem Item)
}

type KeyMap struct {
	CursorUp   key.Binding
	CursorDown key.Binding

	PageUp       key.Binding
	PageDown     key.Binding
	HalfPageUp   key.Binding
	HalfPageDown key.Binding
	GotoTop      key.Binding
	GotoBottom   key.Binding
}

func DefaultKeyMap() KeyMap {
	return KeyMap{
		CursorUp: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("↑/k", "up"),
		),
		CursorDown: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "down"),
		),
		PageUp: key.NewBinding(
			key.WithKeys("pgup", "ctrl+b"),
			key.WithHelp("pgup/ctrl+b", "page up"),
		),
		PageDown: key.NewBinding(
			key.WithKeys("pgdown", "ctrl+f"),
			key.WithHelp("pgdn/ctrl+f", "page down"),
		),
		HalfPageUp: key.NewBinding(
			key.WithKeys("ctrl+u"),
			key.WithHelp("ctrl+u", "½ page up"),
		),
		HalfPageDown: key.NewBinding(
			key.WithKeys("ctrl+d"),
			key.WithHelp("ctrl+d", "½ page down"),
		),
		GotoTop: key.NewBinding(
			key.WithKeys("home", "g"),
			key.WithHelp("g/home", "go to start"),
		),
		GotoBottom: key.NewBinding(
			key.WithKeys("end", "G"),
			key.WithHelp("G/end", "go to end"),
		),
	}
}

type VisibleFunc func(item Item) bool

type Model struct {
	showTitle bool

	Title      string
	TitleStyle lipgloss.Style

	KeyMap KeyMap
	Help   help.Model

	VisibleFunc VisibleFunc

	visibleItems   []Item
	visibleApplied bool

	items    []Item
	selected map[string]struct{}
	delegate ItemDelegate
	cursor   int

	viewport viewport.Model
	start    int
	end      int
}

func DefaultVisibleFunc(item Item) bool {
	return true
}

func New(items []Item, delegate ItemDelegate, width, height int) Model {
	m := Model{
		showTitle:  true,
		Title:      "Scroll List",
		TitleStyle: lipgloss.NewStyle().Foreground(lipgloss.NoColor{}),

		KeyMap: DefaultKeyMap(),
		Help:   help.New(),

		VisibleFunc: DefaultVisibleFunc,

		visibleItems:   items,
		visibleApplied: true,

		items:    items,
		selected: make(map[string]struct{}),
		delegate: delegate,

		viewport: viewport.New(),
	}
	m.SetSize(width, height)
	return m
}

func (m *Model) SetVisibleFunc(visibleFunc VisibleFunc) {
	if visibleFunc == nil {
		visibleFunc = DefaultVisibleFunc
	}
	m.VisibleFunc = visibleFunc
	m.recomputeVisible()
}

func (m *Model) ToggleVisibility() {
	m.visibleApplied = !m.visibleApplied
	m.recomputeVisible()
}

func (m *Model) recomputeVisible() {
	currentItem := m.SelectedItem()
	m.visibleItems = make([]Item, 0, len(m.items))
	for _, item := range m.items {
		if m.visibleApplied && !m.VisibleFunc(item) {
			continue
		}
		m.visibleItems = append(m.visibleItems, item)
	}
	if currentItem != nil && m.GoToItem(currentItem.Key()) {
		m.UpdateViewport()
		return
	}
	if len(m.visibleItems) == 0 {
		m.cursor = 0
	} else if m.cursor > len(m.visibleItems)-1 {
		m.cursor = len(m.visibleItems) - 1
	}
	m.UpdateViewport()
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, m.KeyMap.CursorUp):
			m.MoveUp(1)
		case key.Matches(msg, m.KeyMap.CursorDown):
			m.MoveDown(1)
		case key.Matches(msg, m.KeyMap.PageUp):
			m.MoveUp(m.viewport.Height())
		case key.Matches(msg, m.KeyMap.PageDown):
			m.MoveDown(m.viewport.Height())
		case key.Matches(msg, m.KeyMap.HalfPageUp):
			m.MoveUp(m.viewport.Height() / 2)
		case key.Matches(msg, m.KeyMap.HalfPageDown):
			m.MoveDown(m.viewport.Height() / 2)
		case key.Matches(msg, m.KeyMap.GotoTop):
			m.MoveUp(m.cursor)
		case key.Matches(msg, m.KeyMap.GotoBottom):
			m.MoveDown(len(m.visibleItems))
		}
	}
	return m, nil
}

func (m Model) View() string {
	return m.titleView() + "\n" + m.viewport.View()
}

func (m Model) Index() int  { return m.cursor }
func (m Model) Width() int  { return m.viewport.Width() }
func (m Model) Height() int { return m.viewport.Height() }

func (m Model) ShortHelp() []key.Binding {
	return []key.Binding{m.KeyMap.CursorUp, m.KeyMap.CursorDown}
}

func (m Model) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{m.KeyMap.CursorUp, m.KeyMap.CursorDown, m.KeyMap.GotoTop, m.KeyMap.GotoBottom},
		{
			m.KeyMap.PageUp,
			m.KeyMap.PageDown,
			m.KeyMap.HalfPageUp,
			m.KeyMap.HalfPageDown,
		},
	}
}

func (m Model) TotalCount() int {
	return len(m.items)
}

func (m Model) SelectedCount() int {
	return len(m.selected)
}

func (m Model) VisibleCount() int {
	return len(m.visibleItems)
}

func (m Model) VisibleSelected() int {
	visibleSel := 0
	for _, vi := range m.visibleItems {
		if _, ok := m.selected[vi.Key()]; ok {
			visibleSel++
		}
	}
	return visibleSel
}

func (m Model) Status() string {
	total := m.TotalCount()
	visible := m.VisibleCount()
	unit := "items"
	if total == 1 {
		unit = "item"
	}
	var countStr string
	if visible < total {
		countStr = fmt.Sprintf("%d/%d %s", visible, total, unit)
	} else {
		countStr = fmt.Sprintf("%d %s", total, unit)
	}
	totalSel := m.SelectedCount()
	if totalSel == 0 {
		return countStr
	}

	visibleSel := m.VisibleSelected()
	hiddenSel := totalSel - visibleSel

	if hiddenSel > 0 {
		return countStr + fmt.Sprintf(" (%d selected, %d hidden)", totalSel, hiddenSel)
	}

	return countStr + fmt.Sprintf(" (%d selected)", totalSel)
}

func (m Model) SelectedItem() Item {
	if m.cursor < 0 || m.cursor >= len(m.visibleItems) {
		return nil
	}
	return m.visibleItems[m.cursor]
}

func (m *Model) ToggleSelected() {
	item := m.SelectedItem()
	if item == nil {
		return
	}
	key := item.Key()
	if _, ok := m.selected[key]; ok {
		delete(m.selected, key)
	} else {
		m.selected[key] = struct{}{}
	}
}

func (m *Model) SelectAll() {
	m.selected = make(map[string]struct{})
	for _, item := range m.visibleItems {
		m.selected[item.Key()] = struct{}{}
	}
}

func (m *Model) GoToItem(key string) bool {
	for i, item := range m.visibleItems {
		if item.Key() == key {
			m.MoveTo(i)
			return true
		}
	}
	return false
}

func (m *Model) ClearSelection() {
	clear(m.selected)
}

func (m *Model) IsSelected(item Item) bool {
	if item == nil {
		return false
	}
	_, ok := m.selected[item.Key()]
	return ok
}

func (m Model) HasSelected() bool {
	return len(m.selected) > 0
}

func (m Model) TargetKeys() []string {
	if len(m.selected) > 0 {
		keys := make([]string, 0, len(m.selected))
		for k := range m.selected {
			keys = append(keys, k)
		}
		return keys
	}
	if hovered := m.SelectedItem(); hovered != nil {
		return []string{hovered.Key()}
	}
	return nil
}

func (m Model) TargetItems() []Item {
	if len(m.selected) > 0 {
		items := make([]Item, 0, len(m.items))
		for _, item := range m.items {
			if item == nil {
				continue
			}
			if _, ok := m.selected[item.Key()]; ok {
				items = append(items, item)
			}
		}
		return items
	}
	if hovered := m.SelectedItem(); hovered != nil {
		return []Item{hovered}
	}
	return nil
}

func (m *Model) SetItems(items []Item) {
	m.items = items

	// Remove invalid/stale keys from selection.
	if len(m.selected) > 0 {
		validKeys := make(map[string]struct{}, len(items))
		for _, item := range items {
			if item != nil {
				validKeys[item.Key()] = struct{}{}
			}
		}
		for k := range m.selected {
			if _, ok := validKeys[k]; !ok {
				delete(m.selected, k)
			}
		}
	}
	m.recomputeVisible()
}

func (m *Model) SetSize(width, height int) {
	m.viewport.SetWidth(width)
	m.viewport.SetHeight(height - lipgloss.Height(m.titleView()))
	m.UpdateViewport()
}

func (m *Model) ResetCursor() {
	m.cursor = 0
	m.viewport.SetYOffset(0)
	m.UpdateViewport()
}

func (m *Model) SetDelegate(d ItemDelegate) {
	m.delegate = d
	m.UpdateViewport()
}

func (m *Model) SettingFilter() bool { return false }

func (m *Model) UpdateViewport() {
	renderedRows := make([]string, 0, len(m.visibleItems))

	// Render only rows from: m.cursor-m.viewport.Height to: m.cursor+m.viewport.Height
	// Constant runtime, independent of number of rows in a table.
	// Limits the number of renderedRows to a maximum of 2*m.viewport.Height
	if m.cursor >= 0 {
		m.start = clamp(m.cursor-m.viewport.Height(), 0, m.cursor)
	} else {
		m.start = 0
	}
	m.end = clamp(m.cursor+m.viewport.Height(), m.cursor, len(m.visibleItems))
	for i := m.start; i < m.end; i++ {
		renderedRows = append(renderedRows, m.renderRow(i))
	}

	m.viewport.SetContent(
		lipgloss.JoinVertical(lipgloss.Left, renderedRows...),
	)
}

func (m *Model) MoveTo(index int) {
	delta := index - m.cursor

	if delta > 0 {
		m.MoveDown(delta)
	} else if delta < 0 {
		m.MoveUp(-delta)
	}
}

// MoveUp moves the selection up by any number of rows.
// It can not go above the first row.
func (m *Model) MoveUp(n int) {
	if len(m.visibleItems) == 0 {
		return
	}
	m.cursor = clamp(m.cursor-n, 0, len(m.visibleItems)-1)

	offset := m.viewport.YOffset()
	switch {
	case m.start == 0:
		offset = clamp(offset, 0, m.cursor)
	case m.start < m.viewport.Height():
		offset = clamp(clamp(offset+n, 0, m.cursor), 0, m.viewport.Height())
	case offset >= 1:
		offset = clamp(offset+n, 1, m.viewport.Height())
	}
	// Re-render the row window before applying the offset (as MoveDown does):
	// SetYOffset clamps against the current content, which still ends at the
	// previous cursor. From the last row that content is only one row taller
	// than the viewport, so the new offset would be cut back and the whole
	// window would shift up by a row instead of just the cursor.
	m.UpdateViewport()
	m.viewport.SetYOffset(offset)
}

// MoveDown moves the selection down by any number of rows.
// It can not go below the last row.
func (m *Model) MoveDown(n int) {
	if len(m.visibleItems) == 0 {
		return
	}
	m.cursor = clamp(m.cursor+n, 0, len(m.visibleItems)-1)
	// Read the offset before re-rendering: SetContent clamps the y-offset
	// when the row window shrinks (the window starts later as the cursor
	// moves down), and subtracting n from an already-clamped offset would
	// scroll the view up by a row instead of just moving the cursor.
	offset := m.viewport.YOffset()
	m.UpdateViewport()

	switch {
	case m.end == len(m.items) && offset > 0:
		offset = clamp(offset-n, 1, m.viewport.Height())
	case m.cursor > (m.end-m.start)/2 && offset > 0:
		offset = clamp(offset-n, 1, m.cursor)
	case offset > 1:
	case m.cursor > offset+m.viewport.Height()-1:
		offset = clamp(offset+1, 0, 1)
	}
	m.viewport.SetYOffset(offset)
}

func (m Model) titleView() string {
	if m.showTitle && m.Title != "" {
		return m.TitleStyle.Render(m.Title)
	}
	return ""

}

func (m Model) renderRow(r int) string {
	var b strings.Builder
	if w := m.viewport.Width(); w > 0 {
		b.Grow(w * 2)
	}
	m.delegate.Render(&b, m, r, m.visibleItems[r])
	return b.String()
}

func clamp(v, low, high int) int {
	return min(max(v, low), high)
}
