/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package tui

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	scrolllist "github.com/shsiddhant/kothay/internal/tui/scroll_list"
)

type browserItem struct {
	name     string
	sortName string
	path     string
	isDir    bool
}

func (b browserItem) FilterValue() string { return b.path }
func (b browserItem) Title() string       { return b.name }
func (b browserItem) Dir() bool           { return b.isDir }

type dirLoadedMsg struct {
	path        string
	items       []scrolllist.Item
	resetCursor bool
}

type browserModel struct {
	currentDir string
	items      scrolllist.Model
	styles     styles
	keys       browserKeyMap
	err        error
	width      int
	height     int
}

func newBrowserModel(styles styles) browserModel {
	keys := defaultBrowserKeyMap()
	currentDir, err := os.Getwd()

	selected := make(map[string]struct{})
	items := newPaneList("", styles, true, selected)
	return browserModel{
		currentDir: currentDir,
		items:      items,
		styles:     styles,
		keys:       keys,
		err:        err,
	}
}

func (m browserModel) Init() tea.Cmd      { return loadItemsCmd(m.currentDir, false) }
func (m browserModel) Title() string      { return "Browser" }
func (m browserModel) CanSwitchTab() bool { return true }

func (m browserModel) ShortHelp() []key.Binding {
	l := m.items
	if l.SettingFilter() {
		return l.ShortHelp()
	}
	if selected, ok := l.SelectedItem().(browserItem); ok && !selected.isDir {
		return l.ShortHelp()
	}
	return append([]key.Binding{m.keys.Left, m.keys.Right}, l.ShortHelp()...)
}

func (m browserModel) FullHelp() [][]key.Binding {
	l := m.items
	if l.SettingFilter() {
		return l.FullHelp()
	}
	if selected, ok := l.SelectedItem().(browserItem); ok && !selected.isDir {
		return l.FullHelp()
	}
	return append([][]key.Binding{{m.keys.Left, m.keys.Right}}, l.FullHelp()...)
}

func (m browserModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.resizeItems()
		return m, nil

	case dirLoadedMsg:
		m.currentDir = msg.path
		m.items.SetItems(msg.items)
		m.items.Title = msg.path
		m.err = nil
		if msg.resetCursor {
			m.items.ResetCursor()
		}
		m.resizeItems()
		return m, nil

	case errMsg:
		m.err = msg
		return m, nil

	case tea.KeyMsg:
		if !m.items.SettingFilter() {
			switch {
			case key.Matches(msg, m.keys.Right):
				if selected, ok := m.items.SelectedItem().(browserItem); ok &&
					selected.isDir {
					return m, loadItemsCmd(selected.path, true)
				}
				return m, nil

			case key.Matches(msg, m.keys.Left):
				parent := filepath.Dir(m.currentDir)
				if parent != m.currentDir {
					return m, loadItemsCmd(parent, true)
				}
				return m, nil
			}
		}
	}

	var cmd tea.Cmd
	m.items, cmd = m.items.Update(msg)
	return m, cmd
}

func (m browserModel) View() tea.View {
	if m.width == 0 {
		return tea.NewView("")
	}
	if m.err != nil {
		return tea.NewView("Error: " + m.err.Error())
	}
	frameH := m.styles.activePane.GetVerticalFrameSize()
	content := m.styles.activePane.Width(m.width).
		Height(m.height - frameH).
		Render(m.items.View())

	return tea.NewView(content)
}

func loadItemsCmd(path string, resetCursor bool) tea.Cmd {
	return func() tea.Msg {
		entries, err := os.ReadDir(path)
		if err != nil {
			return errMsg(err)
		}
		items := make([]scrolllist.Item, 0, len(entries))

		for _, entry := range entries {
			entryName := entry.Name()
			fullPath := filepath.Join(path, entry.Name())
			isDir := entry.IsDir()

			if entry.Type()&os.ModeSymlink != 0 {
				if info, err := os.Stat(fullPath); err == nil {
					isDir = info.IsDir()
				}
			}

			items = append(
				items,
				browserItem{
					name:     entryName,
					sortName: strings.ToLower(entryName),
					path:     fullPath,
					isDir:    isDir,
				},
			)
		}

		slices.SortFunc(items, func(a, b scrolllist.Item) int {
			itemA, itemB := a.(browserItem), b.(browserItem)
			if itemA.isDir != itemB.isDir {
				if itemA.isDir {
					return -1
				}
				return 1
			}
			if itemA.sortName != itemB.sortName {
				return cmp.Compare(itemA.sortName, itemB.sortName)
			}
			return cmp.Compare(itemA.name, itemB.name)
		})

		return dirLoadedMsg{path: path, items: items, resetCursor: resetCursor}
	}
}

func (m *browserModel) resizeItems() {
	if m.width == 0 || m.height == 0 {
		return
	}
	frameW := m.styles.activePane.GetHorizontalFrameSize()
	frameH := m.styles.activePane.GetVerticalFrameSize()
	m.items.SetSize(m.width-frameW, m.height-frameH)
}
