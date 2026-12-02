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
	store        Store
	tags         list.Model
	resources    list.Model
	selectedTags map[string]struct{}
	hoveredTag   string
	focus        focusPane
	styles       styles
	keys         keyMap
	err          error
	width        int
	height       int
	help         help.Model
}

func NewModel(store Store) Model {
	styles := defaultStyles()
	keys := defaultKeyMap()
	selectedTags := make(map[string]struct{})
	tagsList := newPaneList("Tags", styles, true, selectedTags)
	resourcesList := newPaneList("Resources", styles, false, nil)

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
		store:        store,
		tags:         tagsList,
		resources:    resourcesList,
		selectedTags: selectedTags,
		focus:        focusTags,
		styles:       styles,
		keys:         keys,
		help:         h,
	}
}

func newPaneList(
	title string,
	styles styles,
	focused bool,
	selected map[string]struct{},
) list.Model {
	l := list.New(nil, newCompactItemDelegate(styles, focused, selected), 0, 0)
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
	if m.focus == focusTags {
		return append(
			[]key.Binding{m.keys.Left, m.keys.Right, m.keys.Toggle, m.keys.Clear},
			active.ShortHelp()...)
	}
	return append([]key.Binding{m.keys.Left, m.keys.Right}, active.ShortHelp()...)
}

func (m Model) FullHelp() [][]key.Binding {
	active := m.focusedList()
	if active.SettingFilter() {
		return active.FullHelp()
	}
	if m.focus == focusTags {
		return append(
			[][]key.Binding{{m.keys.Left, m.keys.Right, m.keys.Toggle, m.keys.Clear}},
			active.FullHelp()...)
	}
	return append([][]key.Binding{{m.keys.Left, m.keys.Right}}, active.FullHelp()...)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		dims := m.paneSizes()
		m.tags.SetSize(dims.leftInnerW, dims.innerH)
		m.resources.SetSize(dims.rightInnerW, dims.innerH)
		return m, nil

	case tagCountsLoadedMsg:
		cmd := m.tags.SetItems(msg)
		return m, tea.Batch(cmd, m.syncHoveredTagResources())

	case resourcesLoadedMsg:
		cmd := m.resources.SetItems(msg)
		dims := m.paneSizes()
		m.resources.SetSize(dims.rightInnerW, dims.innerH)
		return m, cmd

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
			case m.focus == focusTags && key.Matches(msg, m.keys.Toggle):
				return m, m.toggleSelectedTags()
			case m.focus == focusTags && key.Matches(msg, m.keys.Clear):
				if len(m.selectedTags) > 0 {
					clear(m.selectedTags)
					m.hoveredTag = ""
					return m, m.syncHoveredTagResources()
				}
				return m, nil
			}
		}
	}

	switch m.focus {
	case focusTags:
		var cmd tea.Cmd
		m.tags, cmd = m.tags.Update(msg)
		return m, tea.Batch(cmd, m.syncHoveredTagResources())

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

	dims := m.paneSizes()

	leftStyle := m.styles.pane
	rightStyle := m.styles.pane
	if m.focus == focusTags {
		leftStyle = m.styles.activePane
	} else {
		rightStyle = m.styles.activePane
	}

	leftPane := leftStyle.Width(dims.leftOuterW).
		Height(dims.innerH).
		Render(m.tags.View())
	rightPane := rightStyle.Width(dims.rightOuterW).
		Height(dims.innerH).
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

func (m *Model) toggleSelectedTags() tea.Cmd {
	item, ok := m.tags.SelectedItem().(tagItem)
	if !ok {
		return nil
	}

	if _, ok := m.selectedTags[item.Tag]; ok {
		delete(m.selectedTags, item.Tag)
	} else {
		m.selectedTags[item.Tag] = struct{}{}
	}

	if len(m.selectedTags) == 0 {
		m.hoveredTag = ""
		return m.syncHoveredTagResources()
	}

	tags := make([]string, 0, len(m.selectedTags))
	for tag := range m.selectedTags {
		tags = append(tags, tag)
	}
	return findResourcesCmd(m.store, tags)
}

func (m *Model) syncHoveredTagResources() tea.Cmd {
	if len(m.selectedTags) > 0 {
		return nil
	}
	item, ok := m.tags.SelectedItem().(tagItem)
	if !ok {
		if m.hoveredTag != "" {
			m.hoveredTag = ""
			return m.resources.SetItems(nil)
		}
		return nil
	}

	if item.Tag == m.hoveredTag {
		return nil
	}
	m.hoveredTag = item.Tag
	return findResourcesCmd(m.store, []string{item.Tag})
}

func (m Model) setFocus(next focusPane) Model {
	if m.focus == next {
		return m
	}
	m.focus = next
	m.tags.SetDelegate(
		newCompactItemDelegate(m.styles, m.focus == focusTags, m.selectedTags),
	)
	m.resources.SetDelegate(
		newCompactItemDelegate(m.styles, m.focus == focusResources, m.selectedTags),
	)
	return m
}

type paneDimensions struct {
	leftOuterW  int
	rightOuterW int
	leftInnerW  int
	rightInnerW int
	innerH      int
}

func (m Model) paneSizes() paneDimensions {
	frameW := m.styles.pane.GetHorizontalFrameSize()
	frameH := m.styles.pane.GetVerticalFrameSize()

	leftOuterW := max(20, m.width/3)
	rightOuterW := max(20, m.width-leftOuterW)
	footerH := lipgloss.Height(m.footerView())

	return paneDimensions{
		leftOuterW:  leftOuterW,
		rightOuterW: rightOuterW,
		leftInnerW:  max(0, leftOuterW-frameW),
		rightInnerW: max(0, rightOuterW-frameW),
		innerH:      max(0, m.height-footerH-frameH),
	}
}
