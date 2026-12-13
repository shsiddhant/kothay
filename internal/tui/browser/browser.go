/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package browser

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/shsiddhant/kothay/internal/tui/alerts"
	"github.com/shsiddhant/kothay/internal/tui/common"
	"github.com/shsiddhant/kothay/internal/tui/prompt"
	scrolllist "github.com/shsiddhant/kothay/internal/tui/scroll_list"
	"github.com/shsiddhant/kothay/internal/utils"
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
func (b browserItem) StyleDir() bool      { return b.isDir }
func (b browserItem) Key() string         { return b.name }

type dirLoadedMsg struct {
	reqID     int
	path      string
	items     []scrolllist.Item
	selectKey string
}

type browserModel struct {
	store      common.Store
	currentDir string
	items      scrolllist.Model
	styles     common.Styles
	keys       KeyMap
	err        error
	width      int
	height     int

	loadSeq int
}

func New(store common.Store, styles common.Styles) *browserModel {
	keys := DefaultKeyMap()
	currentDir, err := os.Getwd()

	items := scrolllist.NewPaneList("", styles, true)
	items.SetVisibleFunc(func(item scrolllist.Item) bool {
		bi, ok := item.(browserItem)
		if !ok {
			return true
		}
		return !strings.HasPrefix(bi.name, ".")
	})
	return &browserModel{
		store:      store,
		currentDir: currentDir,
		items:      items,
		styles:     styles,
		keys:       keys,
		err:        err,
	}
}

func (m *browserModel) Init() tea.Cmd      { return m.startLoad(m.currentDir, "") }
func (m *browserModel) Title() string      { return "Browser" }
func (m *browserModel) CanSwitchTab() bool { return true }

func (m *browserModel) HandleCommand(cmd prompt.Command) (tea.Cmd, error) {
	switch cmd.Name {
	case "cd":
		if len(cmd.Args) > 1 {
			return nil, fmt.Errorf("only one argument allowed")
		}
		p := "~"
		if len(cmd.Args) == 1 {
			p = cmd.Args[0]
		}
		targetPath, err := utils.ResolveRelativePath(m.currentDir, p)
		if err != nil {
			return nil, err
		}
		info, err := os.Stat(targetPath)
		if err != nil {
			switch {
			case errors.Is(err, os.ErrNotExist):
				return nil, fmt.Errorf("no such directory: %s", targetPath)
			case errors.Is(err, os.ErrPermission):
				return nil, fmt.Errorf("permission denied: %s", targetPath)
			default:
				return nil, err
			}
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("not a directory: %s", targetPath)
		}
		return m.startLoad(targetPath, ""), nil

	case "tag":
		if len(cmd.Args) == 0 {
			return nil, fmt.Errorf("at least one tag is required")
		}
		return m.tagItemsCmd(cmd.Args), nil

	default:
		return nil, fmt.Errorf("unknown command: %s", cmd.Name)
	}
}

func (m *browserModel) Status() string { return m.items.Status() }

func (m *browserModel) ShortHelp() []key.Binding {
	l := m.items
	if l.SettingFilter() {
		return l.ShortHelp()
	}
	return append(m.helpRowBindings(l), l.ShortHelp()...)
}

func (m *browserModel) FullHelp() [][]key.Binding {
	l := m.items
	if l.SettingFilter() {
		return l.FullHelp()
	}
	return append([][]key.Binding{m.helpRowBindings(l)}, l.FullHelp()...)
}

func (m *browserModel) selectionBindings() []key.Binding {
	keys := []key.Binding{m.keys.Toggle, m.keys.SelectAll}
	if m.items.HasSelected() {
		keys = append(keys, m.keys.Clear)
	}
	return keys
}

func (m *browserModel) helpRowBindings(l scrolllist.Model) []key.Binding {
	navKeys := []key.Binding{m.keys.Left}
	if selected, ok := l.SelectedItem().(browserItem); ok && selected.isDir {
		navKeys = append(navKeys, m.keys.Right)
	}
	keys := append(navKeys, m.keys.ToggleHidden)
	return append(keys, m.selectionBindings()...)
}

func (m *browserModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.resizeItems()
		return m, nil

	case dirLoadedMsg:
		if msg.reqID != m.loadSeq {
			return m, nil
		}
		dirChanged := m.currentDir != msg.path
		if dirChanged {
			m.items.ClearSelection()
		}
		m.currentDir = msg.path
		m.items.SetItems(msg.items)
		m.items.Title = msg.path
		m.err = nil
		if msg.selectKey == "" || !m.items.GoToItem(msg.selectKey) {
			m.items.ResetCursor()
		}
		m.resizeItems()
		return m, nil

	case common.TagsUpdatedMsg:
		if msg.Err == nil {
			m.items.ClearSelection()
			m.items.UpdateViewport()
		}
		return m, nil

	case errMsg:
		if msg.reqID != m.loadSeq {
			return m, nil
		}
		return m, alerts.Notify(
			alerts.AlertError,
			fmt.Sprintf("Failed to open: %v", msg.err),
		)

	case tea.KeyMsg:
		if !m.items.SettingFilter() {
			switch {
			case key.Matches(msg, m.keys.Right):
				if selected, ok := m.items.SelectedItem().(browserItem); ok &&
					selected.isDir {
					return m, m.startLoad(selected.path, "")
				}
				return m, nil

			case key.Matches(msg, m.keys.Left):
				parent := filepath.Dir(m.currentDir)
				if parent != m.currentDir {
					return m, m.startLoad(parent, filepath.Base(m.currentDir))
				}
				return m, nil
			case key.Matches(msg, m.keys.Toggle):
				m.items.ToggleSelected()
				m.items.UpdateViewport()
				return m, nil
			case key.Matches(msg, m.keys.Clear):
				if m.items.HasSelected() {
					m.items.ClearSelection()
					m.items.UpdateViewport()
				}
				return m, nil
			case key.Matches(msg, m.keys.SelectAll):
				m.items.SelectAll()
				m.items.UpdateViewport()
				return m, nil
			case key.Matches(msg, m.keys.ToggleHidden):
				m.items.ToggleVisibility()
			}
		}
	}

	var cmd tea.Cmd
	m.items, cmd = m.items.Update(msg)
	return m, cmd
}

func (m *browserModel) View() tea.View {
	if m.width == 0 {
		return tea.NewView("")
	}
	if m.err != nil {
		return tea.NewView("Error: " + m.err.Error())
	}
	frameH := m.styles.ActivePane.GetVerticalFrameSize()
	content := m.styles.ActivePane.Width(m.width).
		Height(m.height - frameH).
		Render(m.items.View())

	return tea.NewView(content)
}

func (m *browserModel) resizeItems() {
	if m.width == 0 || m.height == 0 {
		return
	}
	frameW := m.styles.ActivePane.GetHorizontalFrameSize()
	frameH := m.styles.ActivePane.GetVerticalFrameSize()
	m.items.SetSize(m.width-frameW, m.height-frameH)
}
