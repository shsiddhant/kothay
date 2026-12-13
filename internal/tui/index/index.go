/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package index

import (
	"fmt"
	"strings"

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
	store     common.Store
	tags      scrolllist.Model
	resources scrolllist.Model
	focus     focusPane
	styles    common.Styles
	keys      KeyMap
	err       error
	width     int
	height    int
}

func New(store common.Store, styles common.Styles) indexModel {
	keys := DefaultKeyMap()
	tagsList := scrolllist.NewPaneList("Tags", styles, true)
	resourcesList := scrolllist.NewPaneList("Resources", styles, false)

	return indexModel{
		store:     store,
		tags:      tagsList,
		resources: resourcesList,
		focus:     focusTags,
		styles:    styles,
		keys:      keys,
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
	switch cmd.Name {
	case "untag":
		if m.focus == focusTags && !m.resources.HasSelected() {
			return nil, fmt.Errorf(
				"select resources first or switch to the resources pane",
			)
		}
		if len(m.resources.TargetItems()) == 0 {
			return nil, fmt.Errorf("no resources to untag")
		}
		all, tags, err := parseUntagArgs(cmd.Args)
		if err != nil {
			return nil, err
		}
		// Fall back to selected tags when neither --all/-a nor explicit tag args are passed.
		if !all && len(tags) == 0 && m.tags.HasSelected() {
			tags = m.tags.TargetKeys()
		}
		if !all && len(tags) == 0 {
			return nil, fmt.Errorf("pass tags, use --all/-a, or select tags")
		}
		return m.untagResourcesCmd(all, tags), nil

	default:
		return nil, fmt.Errorf("unknown command: %s", cmd.Name)
	}
}

func (m indexModel) Status() string { return m.focusedList().Status() }

func (m indexModel) ShortHelp() []key.Binding {
	active := m.focusedList()
	if active.SettingFilter() {
		return active.ShortHelp()
	}
	if m.focus == focusTags {
		return append(m.tagFocusBindings(), active.ShortHelp()...)
	}
	return append(m.resourcesFocusBindings(), active.ShortHelp()...)
}

func (m indexModel) FullHelp() [][]key.Binding {
	active := m.focusedList()
	if active.SettingFilter() {
		return active.FullHelp()
	}
	if m.focus == focusTags {
		return append([][]key.Binding{m.tagFocusBindings()}, active.FullHelp()...)
	}
	return append(
		[][]key.Binding{
			{m.keys.Left, m.keys.Right},
			append([]key.Binding{m.keys.Open}, m.resourcesSelectionBindings()...),
		},
		active.FullHelp()...)
}

func (m indexModel) tagSelectionBindings() []key.Binding {
	keys := []key.Binding{m.keys.Toggle, m.keys.SelectAll}
	if m.tags.HasSelected() {
		keys = append(keys, m.keys.Clear)
	}
	return keys
}

func (m indexModel) tagFocusBindings() []key.Binding {
	return append(
		[]key.Binding{m.keys.Left, m.keys.Right},
		m.tagSelectionBindings()...)
}

func (m indexModel) resourcesSelectionBindings() []key.Binding {
	keys := []key.Binding{m.keys.Toggle, m.keys.SelectAll}
	if m.resources.HasSelected() {
		keys = append(keys, m.keys.Clear)
	}
	return keys
}

func (m indexModel) resourcesFocusBindings() []key.Binding {
	return append(
		[]key.Binding{m.keys.Left, m.keys.Right, m.keys.Open},
		m.resourcesSelectionBindings()...)
}

func (m indexModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.resizeLists()
		return m, nil

	case common.TagsUpdatedMsg:
		if msg.Err == nil {
			return m, loadTagCountsCmd(m.store, "")
		}
		return m, nil

	case tagCountsLoadedMsg:
		m.tags.SetItems(msg)
		return m, m.syncHoveredTagResources()

	case resourcesLoadedMsg:
		m.resources.SetItems(msg)
		m.resources.ResetCursor()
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
				if m.tags.HasSelected() {
					m.tags.ClearSelection()
					return m, m.syncHoveredTagResources()
				}
				return m, nil
			case m.focus == focusTags && key.Matches(msg, m.keys.SelectAll):
				m.tags.SelectAll()
				return m, findResourcesCmd(m.store, m.tags.TargetKeys())
			case m.focus == focusResources && key.Matches(msg, m.keys.Toggle):
				m.resources.ToggleSelected()
				m.resources.UpdateViewport()
				return m, nil
			case m.focus == focusResources && key.Matches(msg, m.keys.Clear):
				if m.resources.HasSelected() {
					m.resources.ClearSelection()
					m.resources.UpdateViewport()
				}
				return m, nil
			case m.focus == focusResources && key.Matches(msg, m.keys.SelectAll):
				m.resources.SelectAll()
				m.resources.UpdateViewport()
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
	m.tags.ToggleSelected()
	return findResourcesCmd(m.store, m.tags.TargetKeys())
}

func (m *indexModel) syncHoveredTagResources() tea.Cmd {
	if m.tags.HasSelected() {
		return nil
	}
	return findResourcesCmd(m.store, m.tags.TargetKeys())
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
		),
	)
	m.resources.SetDelegate(
		scrolllist.NewCompactItemDelegate(
			m.styles,
			m.focus == focusResources,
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

func parseUntagArgs(args []string) (all bool, rawTags []string, err error) {
	endOfOpts := false
	for _, arg := range args {
		if !endOfOpts {
			switch arg {
			case "--":
				endOfOpts = true
				continue
			case "-a", "--all":
				if len(rawTags) > 0 {
					return false, nil, fmt.Errorf(
						"cannot pass tags along with --all flag",
					)
				}
				all = true
				continue
			default:
				if strings.HasPrefix(arg, "-") {
					return false, nil, fmt.Errorf("unknown flag: %s", arg)
				}
			}
		}
		if all {
			return false, nil, fmt.Errorf("cannot pass tags along with --all flag")
		}
		rawTags = append(rawTags, arg)
	}
	return all, rawTags, nil
}
