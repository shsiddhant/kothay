/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package tui

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type focusPane int

const (
	focusTags focusPane = iota
	focusResources
)

type Model struct {
	store     Store
	tags      list.Model
	resources list.Model
	activeTag string
	focus     focusPane
	styles    styles
	keys      keyMap
	err       error
	width     int
	height    int
	help      help.Model
}

func NewModel(store Store) Model {
	styles := defaultStyles()
	keys := defaultKeyMap()
	tagsList := newPaneList("Tags", styles, true)
	resourcesList := newPaneList("Resources", styles, false)

	h := help.New()
	fg := styles.footer

	h.Styles = help.Styles{
		ShortKey:       fg.Bold(true),
		ShortDesc:      fg.Faint(true),
		ShortSeparator: fg.Faint(true),
		FullKey:        fg.Bold(true),
		FullDesc:       fg.Faint(true),
		FullSeparator:  fg.Faint(true),
		Ellipsis:       fg.Faint(true),
	}

	return Model{
		store:     store,
		tags:      tagsList,
		resources: resourcesList,
		focus:     focusTags,
		styles:    styles,
		keys:      keys,
		help:      h,
	}
}

func newPaneList(title string, styles styles, focused bool) list.Model {
	l := list.New(nil, newCompactItemDelegate(styles, focused), 0, 0)
	l.Title = title
	l.SetShowHelp(false)
	l.SetShowStatusBar(false)
	l.Styles.Title = styles.selectedItem
	return l
}

func (m Model) Init() tea.Cmd {
	return loadTagCountsCmd(m.store, "")
}

func (m Model) ShortHelp() []key.Binding {
	active := m.focusedList()
	if active.SettingFilter() {
		return active.ShortHelp()
	}
	return append([]key.Binding{m.keys.Left, m.keys.Right}, active.ShortHelp()...)
}

func (m Model) FullHelp() [][]key.Binding {
	active := m.focusedList()
	if active.SettingFilter() {
		return active.FullHelp()
	}
	return append([][]key.Binding{{m.keys.Left, m.keys.Right}}, active.FullHelp()...)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		leftW, rightW, innerH := m.paneSizes()
		m.tags.SetSize(leftW, innerH)
		m.resources.SetSize(rightW, innerH)
		return m, nil

	case tagCountsLoadedMsg:
		cmd := m.tags.SetItems(msg)
		return m, tea.Batch(cmd, m.syncResources())

	case resourcesLoadedMsg:
		return m, m.resources.SetItems(msg)

	case errMsg:
		m.err = msg
		return m, nil

	case tea.KeyMsg:
		if !m.isFiltering() {
			switch {
			case key.Matches(msg, m.keys.Left):
				return m.setFocus(focusTags), nil
			case key.Matches(msg, m.keys.Right):
				return m.setFocus(focusResources), nil
			}
		}
	}

	switch m.focus {
	case focusTags:
		var cmd tea.Cmd
		m.tags, cmd = m.tags.Update(msg)
		return m, tea.Batch(cmd, m.syncResources())

	case focusResources:
		var cmd tea.Cmd
		m.resources, cmd = m.resources.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m Model) View() tea.View {
	if m.width == 0 {
		return tea.NewView("")
	}
	if m.err != nil {
		return tea.NewView("Error: " + m.err.Error())
	}

	leftW, rightW, innerH := m.paneSizes()
	outerH := innerH + m.styles.pane.GetVerticalBorderSize()

	leftStyle := m.styles.pane
	rightStyle := m.styles.pane
	if m.focus == focusTags {
		leftStyle = m.styles.activePane
	} else {
		rightStyle = m.styles.activePane
	}

	// Clamp panes with MaxHeight since Height() only sets min height.
	// Without max height, long lists expand vertically and push footer off-screen.
	leftPane := leftStyle.Width(leftW).
		Height(innerH).
		MaxHeight(outerH).
		Render(m.tags.View())
	rightPane := rightStyle.Width(rightW).
		Height(innerH).
		MaxHeight(outerH).
		Render(m.resources.View())

	panes := lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)
	content := lipgloss.JoinVertical(lipgloss.Left, panes, m.footerView())
	v := tea.NewView(content)
	v.AltScreen = true
	return v
}

func (m Model) footerView() string {
	return m.help.View(m)
}

func (m Model) focusedList() list.Model {
	if m.focus == focusResources {
		return m.resources
	}
	return m.tags
}

func (m Model) isFiltering() bool {
	return m.tags.SettingFilter() || m.resources.SettingFilter()
}

func (m *Model) syncResources() tea.Cmd {
	item, ok := m.tags.SelectedItem().(tagItem)
	if !ok {
		if m.activeTag != "" {
			m.activeTag = ""
			return m.resources.SetItems(nil)
		}
		return nil
	}

	if item.Tag == m.activeTag {
		return nil
	}
	m.activeTag = item.Tag
	return findResourcesCmd(m.store, []string{item.Tag})
}

func (m Model) setFocus(next focusPane) Model {
	if m.focus == next {
		return m
	}
	m.focus = next
	m.tags.SetDelegate(newCompactItemDelegate(m.styles, m.focus == focusTags))
	m.resources.SetDelegate(newCompactItemDelegate(m.styles, m.focus == focusResources))
	return m
}

func (m Model) paneSizes() (int, int, int) {
	leftW := max(20, m.width/3)
	rightW := max(20, m.width-leftW-4)

	footerH := lipgloss.Height(m.footerView())
	innerH := max(0, m.height-footerH-m.styles.pane.GetVerticalFrameSize())
	return leftW, rightW, innerH
}
