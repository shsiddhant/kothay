/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package index

import (
	"fmt"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/shsiddhant/kothay/internal/tui/common"
	"github.com/shsiddhant/kothay/internal/tui/prompt"
	scrolllist "github.com/shsiddhant/kothay/internal/tui/scroll_list"
)

type focusPane int

const (
	focusTags focusPane = iota
	focusResources
)

type indexModel struct {
	store        common.Store
	tags         scrolllist.Model
	resources    scrolllist.Model
	selectedTags map[string]struct{}
	hoveredTag   string
	focus        focusPane
	styles       common.Styles
	keys         KeyMap
	err          error
	width        int
	height       int
}

func New(store common.Store, styles common.Styles) indexModel {
	keys := DefaultKeyMap()
	selectedTags := make(map[string]struct{})
	tagsList := scrolllist.NewPaneList("Tags", styles, true, selectedTags)
	resourcesList := scrolllist.NewPaneList("Resources", styles, false, nil)

	return indexModel{
		store:        store,
		tags:         tagsList,
		resources:    resourcesList,
		selectedTags: selectedTags,
		focus:        focusTags,
		styles:       styles,
		keys:         keys,
	}
}

func (m indexModel) Init() tea.Cmd {
	return loadTagCountsCmd(m.store, "")
}

func (m indexModel) Title() string {
	return "Index"
}

func (m indexModel) CanSwitchTab() bool {
	return !m.isFiltering()
}

func (m indexModel) HandleCommand(cmd prompt.Command) (tea.Cmd, error) {
	return nil, fmt.Errorf("unknown command: %s", cmd.Name)
}

func (m indexModel) ShortHelp() []key.Binding {
	active := m.focusedList()
	if active.SettingFilter() {
		return active.ShortHelp()
	}
	if m.focus == focusTags {
		return append(
			[]key.Binding{m.keys.Left, m.keys.Right, m.keys.Toggle, m.keys.Clear},
			active.ShortHelp()...)
	}
	return append(
		[]key.Binding{m.keys.Left, m.keys.Right, m.keys.Open},
		active.ShortHelp()...)
}

func (m indexModel) FullHelp() [][]key.Binding {
	active := m.focusedList()
	if active.SettingFilter() {
		return active.FullHelp()
	}
	if m.focus == focusTags {
		return append(
			[][]key.Binding{{m.keys.Left, m.keys.Right, m.keys.Toggle, m.keys.Clear}},
			active.FullHelp()...)
	}
	return append(
		[][]key.Binding{{m.keys.Left, m.keys.Right}, {m.keys.Open}},
		active.FullHelp()...)
}

func (m indexModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.resizeLists()
		return m, nil

	case tagCountsLoadedMsg:
		m.tags.SetItems(msg)
		return m, m.syncHoveredTagResources()

	case resourcesLoadedMsg:
		m.resources.SetItems(msg)
		m.resizeLists()
		return m, nil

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
			case m.focus == focusResources && key.Matches(msg, m.keys.Open):
				if selected, ok := m.resources.SelectedItem().(resourceItem); ok {
					return m, common.OpenWithXDG(selected.Path, selected.IsDir)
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

func (m indexModel) View() tea.View {
	if m.width == 0 {
		return tea.NewView("")
	}
	if m.err != nil {
		return tea.NewView("Error: " + m.err.Error())
	}

	dims := m.paneSizes()

	leftStyle := m.styles.Pane
	rightStyle := m.styles.Pane
	if m.focus == focusTags {
		leftStyle = m.styles.ActivePane
	} else {
		rightStyle = m.styles.ActivePane
	}

	leftPane := leftStyle.Width(dims.leftOuterW).
		Height(dims.innerH).
		Render(m.tags.View())
	rightPane := rightStyle.Width(dims.rightOuterW).
		Height(dims.innerH).
		Render(m.resources.View())

	panes := lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)
	return tea.NewView(panes)
}

func (m indexModel) focusedList() scrolllist.Model {
	if m.focus == focusResources {
		return m.resources
	}
	return m.tags
}

func (m indexModel) isFiltering() bool {
	return m.tags.SettingFilter() || m.resources.SettingFilter()
}

func (m *indexModel) toggleSelectedTags() tea.Cmd {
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

func (m *indexModel) syncHoveredTagResources() tea.Cmd {
	if len(m.selectedTags) > 0 {
		return nil
	}
	item, ok := m.tags.SelectedItem().(tagItem)
	if !ok {
		if m.hoveredTag != "" {
			m.hoveredTag = ""
			m.resources.SetItems(nil)
		}
		return nil
	}

	if item.Tag == m.hoveredTag {
		return nil
	}
	m.hoveredTag = item.Tag
	return findResourcesCmd(m.store, []string{item.Tag})
}

func (m indexModel) setFocus(next focusPane) indexModel {
	if m.focus == next {
		return m
	}
	m.focus = next
	m.tags.SetDelegate(
		scrolllist.NewCompactItemDelegate(
			m.styles,
			m.focus == focusTags,
			m.selectedTags,
		),
	)
	m.resources.SetDelegate(
		scrolllist.NewCompactItemDelegate(
			m.styles,
			m.focus == focusResources,
			m.selectedTags,
		),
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

func (m indexModel) paneSizes() paneDimensions {
	frameW := m.styles.Pane.GetHorizontalFrameSize()
	frameH := m.styles.Pane.GetVerticalFrameSize()

	leftOuterW := max(20, m.width/3)
	rightOuterW := max(20, m.width-leftOuterW)

	return paneDimensions{
		leftOuterW:  leftOuterW,
		rightOuterW: rightOuterW,
		leftInnerW:  max(0, leftOuterW-frameW),
		rightInnerW: max(0, rightOuterW-frameW),
		innerH:      max(0, m.height-frameH),
	}
}

func (m *indexModel) resizeLists() {
	if m.width == 0 || m.height == 0 {
		return
	}

	dims := m.paneSizes()
	m.tags.SetSize(dims.leftInnerW, dims.innerH)
	m.resources.SetSize(dims.rightInnerW, dims.innerH)
}
