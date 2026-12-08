/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package tui

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/shsiddhant/kothay/internal/tui/alerts"
	"github.com/shsiddhant/kothay/internal/tui/browser"
	"github.com/shsiddhant/kothay/internal/tui/common"
	"github.com/shsiddhant/kothay/internal/tui/index"
	"github.com/shsiddhant/kothay/internal/tui/prompt"
)

type Tab interface {
	tea.Model
	help.KeyMap
	Title() string
	CanSwitchTab() bool
	HandleCommand(cmd prompt.Command) (tea.Cmd, error)
	Status() string
}

type model struct {
	activeTab int
	tabs      []Tab
	alerts    alerts.AlertManager
	keys      globalKeyMap
	styles    common.Styles
	width     int
	height    int
	help      help.Model

	commandMode  bool
	commandInput textinput.Model
}

func NewModel(store common.Store) model {
	styles := common.DefaultStyles()
	keys := defaultGlobalKeyMap()

	am := alerts.NewAlertManager(styles.InfoStyle, styles.ErrStyle)

	h := help.New()
	fg := styles.Footer

	ci := textinput.New()
	ci.Prompt = ":"
	ci.CharLimit = 256

	ciStyles := ci.Styles()
	ciStyles.Cursor.Blink = false
	ci.SetStyles(ciStyles)

	h.Styles = help.Styles{
		ShortKey:       fg.Bold(true),
		ShortDesc:      fg.Faint(true),
		ShortSeparator: fg.Faint(true),
		FullKey:        fg.Bold(true),
		FullDesc:       fg.Faint(true),
		FullSeparator:  fg.Faint(true),
		Ellipsis:       fg.Faint(true),
	}
	return model{
		tabs:         []Tab{index.New(store, styles), browser.New(store, styles)},
		alerts:       am,
		keys:         keys,
		styles:       styles,
		help:         h,
		commandInput: ci,
	}
}

func (m model) ShortHelp() []key.Binding {
	active := m.tabs[m.activeTab]
	if !active.CanSwitchTab() {
		return active.ShortHelp()
	}
	return append(
		active.ShortHelp(),
		m.keys.CycleTab,
		m.keys.CommandMode,
		m.keys.Help,
		m.keys.Quit,
	)
}

func (m model) FullHelp() [][]key.Binding {
	active := m.tabs[m.activeTab]
	if !active.CanSwitchTab() {
		return active.FullHelp()
	}
	return append(
		active.FullHelp(),
		[]key.Binding{m.keys.CycleTab, m.keys.CommandMode, m.keys.Help, m.keys.Quit},
	)
}

func (m model) Init() tea.Cmd {
	var cmds []tea.Cmd
	for _, tab := range m.tabs {
		cmds = append(cmds, tab.Init())
	}
	return tea.Batch(cmds...)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case common.TagsUpdatedMsg:
		if msg.Err != nil {
			cmds = append(
				cmds,
				m.alerts.Show(
					alerts.AlertError,
					fmt.Sprintf("Failed to tag resources: %v", msg.Err),
					3*time.Second,
				),
			)
		} else {
			cmds = append(
				cmds,
				m.alerts.Show(
					alerts.AlertInfo,
					msg.Summary,
					2*time.Second,
				),
			)
		}
		for i := range m.tabs {
			updated, cmd := m.tabs[i].Update(msg)
			m.tabs[i] = updated.(Tab)
			cmds = append(cmds, cmd)
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		headerH := lipgloss.Height(m.renderHeader())
		footerH := lipgloss.Height(m.renderFooter())
		statusH := lipgloss.Height(m.renderStatusLine())
		childMsg := tea.WindowSizeMsg{
			Width:  msg.Width,
			Height: max(1, msg.Height-headerH-footerH-statusH),
		}

		for i := range m.tabs {
			updated, cmd := m.tabs[i].Update(childMsg)
			m.tabs[i] = updated.(Tab)
			cmds = append(cmds, cmd)
		}

	case tea.KeyMsg:
		if m.commandMode {
			switch {
			case key.Matches(msg, m.keys.ForceQuit):
				return m, tea.Quit
			case key.Matches(msg, m.keys.CancelCommand):
				m.commandMode = false
				m.commandInput.Blur()
				m.commandInput.Reset()
				m.resizeTabs()
				return m, nil
			case key.Matches(msg, m.keys.SubmitCommand):
				cmdStr := m.commandInput.Value()
				m.commandMode = false
				m.commandInput.Blur()
				m.commandInput.Reset()
				m.resizeTabs()
				if cmd := m.executeCommand(cmdStr); cmd != nil {
					cmds = append(cmds, cmd)
				}

			default:
				var inputCmd tea.Cmd
				m.commandInput, inputCmd = m.commandInput.Update(msg)
				return m, inputCmd
			}
		} else {
			switch {
			case key.Matches(msg, m.keys.Quit):
				return m, tea.Quit
			case key.Matches(msg, m.keys.CycleTab):
				if m.canSwitchTab() {
					m.activeTab = (m.activeTab + 1) % len(m.tabs)
					return m, nil
				}
			case key.Matches(msg, m.keys.CommandMode):
				m.commandMode = true
				m.resizeTabs()
				return m, m.commandInput.Focus()
			case key.Matches(msg, m.keys.Help):
				m.help.ShowAll = !m.help.ShowAll
				if m.help.ShowAll {
					m.keys.Help.SetHelp("?", "less")
				} else {
					m.keys.Help.SetHelp("?", "more")
				}
				m.resizeTabs()
				return m, nil
			default:
				updated, tabCmd := m.tabs[m.activeTab].Update(msg)
				m.tabs[m.activeTab] = updated.(Tab)
				cmds = append(cmds, tabCmd)
			}
		}
	default:
		if m.commandMode {
			var inputCmd tea.Cmd
			m.commandInput, inputCmd = m.commandInput.Update(msg)
			cmds = append(cmds, inputCmd)
		}
		for i := range m.tabs {
			updated, tabCmd := m.tabs[i].Update(msg)
			m.tabs[i] = updated.(Tab)
			cmds = append(cmds, tabCmd)
		}
	}

	alertCmd := m.alerts.Update(msg)
	cmds = append(cmds, alertCmd)

	return m, tea.Batch(cmds...)
}

func (m model) View() tea.View {
	if m.width == 0 {
		return tea.NewView("")
	}

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		m.renderHeader(),
		m.tabs[m.activeTab].View().Content,
		m.renderStatusLine(),
		m.renderFooter(),
	)
	content = m.alerts.Overlay(content, m.width, m.height)
	v := tea.NewView(content)
	v.AltScreen = true
	return v
}

func (m model) renderHeader() string {
	var rendered []string
	for i, tab := range m.tabs {
		if i == m.activeTab {
			rendered = append(
				rendered,
				m.styles.ActiveTabStyle.Render(tab.Title()),
			)
		} else {
			rendered = append(rendered, m.styles.InactiveTabStyle.Render(tab.Title()))
		}
	}
	row := lipgloss.JoinHorizontal(lipgloss.Top, rendered...)
	return lipgloss.PlaceHorizontal(m.width, lipgloss.Center, row)
}

func (m model) renderFooter() string {
	var content string
	if m.commandMode {
		content = m.commandInput.View()
	} else {
		content = m.help.View(m)
	}
	return m.styles.Footer.Width(m.width).Render(content)
}

func (m model) renderStatusLine() string {
	innerW := m.width - m.styles.Footer.GetHorizontalFrameSize()
	var mode string
	if m.commandMode {
		mode = "COMMAND"
	} else {
		mode = "NORMAL"
	}
	left := m.styles.ActiveTabStyle.Render(mode)
	right := m.tabs[m.activeTab].Status()

	gap := innerW - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		maxRight := innerW - lipgloss.Width(left) - 1
		if maxRight > 0 {
			right = lipgloss.NewStyle().MaxWidth(maxRight).Render(right)
		} else {
			right = ""
		}
		gap = max(0, innerW-lipgloss.Width(left)-lipgloss.Width(right))
	}
	content := lipgloss.JoinHorizontal(
		lipgloss.Top,
		left,
		strings.Repeat(" ", gap),
		right,
	)
	return m.styles.Footer.Width(m.width).Render(content)
}

func (m model) canSwitchTab() bool {
	return !m.commandMode && m.tabs[m.activeTab].CanSwitchTab()
}

func (m *model) executeCommand(rawCmd string) tea.Cmd {
	promptCmd, err := prompt.Parse(rawCmd)
	if err != nil {
		if errors.Is(err, prompt.ErrEmptyCommand) {
			return nil
		}
		return m.alerts.Show(alerts.AlertError, err.Error(), 3*time.Second)
	}
	switch promptCmd.Name {
	case "q", "quit":
		return tea.Quit
	default:
		tabCmd, err := m.tabs[m.activeTab].HandleCommand(promptCmd)
		if err != nil {
			return m.alerts.Show(alerts.AlertError, err.Error(), 3*time.Second)
		}
		return tabCmd
	}
}

func (m *model) resizeTabs() {
	if m.width == 0 || m.height == 0 {
		return
	}

	headerH := lipgloss.Height(m.renderHeader())
	footerH := lipgloss.Height(m.renderFooter())
	statusH := lipgloss.Height(m.renderStatusLine())

	childMsg := tea.WindowSizeMsg{
		Width:  m.width,
		Height: max(1, m.height-headerH-footerH-statusH),
	}

	for i := range m.tabs {
		updated, _ := m.tabs[i].Update(childMsg)
		m.tabs[i] = updated.(Tab)
	}
}
