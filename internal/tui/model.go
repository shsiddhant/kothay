/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package tui

import (
	"fmt"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/shsiddhant/kothay/internal/tui/browser"
	"github.com/shsiddhant/kothay/internal/tui/common"
	"github.com/shsiddhant/kothay/internal/tui/index"
)

type Tab interface {
	tea.Model
	help.KeyMap
	Title() string
	CanSwitchTab() bool
}

type model struct {
	activeTab int
	tabs      []Tab
	alerts    AlertManager
	keys      globalKeyMap
	styles    common.Styles
	width     int
	height    int
	help      help.Model
}

func NewModel(store common.Store) model {
	styles := common.DefaultStyles()
	keys := defaultGlobalKeyMap()

	alerts := NewAlertManager(styles.InfoStyle, styles.ErrStyle)

	h := help.New()
	fg := styles.Footer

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
		tabs:   []Tab{index.New(store, styles), browser.New(styles)},
		alerts: alerts,
		keys:   keys,
		styles: styles,
		help:   h,
	}
}

func (m model) ShortHelp() []key.Binding {
	active := m.tabs[m.activeTab]
	if !active.CanSwitchTab() {
		return active.ShortHelp()
	}
	return append(active.ShortHelp(), m.keys.CycleTab, m.keys.Quit)
}

func (m model) FullHelp() [][]key.Binding {
	active := m.tabs[m.activeTab]
	if !active.CanSwitchTab() {
		return active.FullHelp()
	}
	return append(active.FullHelp(), []key.Binding{m.keys.CycleTab, m.keys.Quit})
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
	case common.OpenResourceMsg:
		if msg.Err != nil {
			cmds = append(
				cmds,
				m.alerts.Show(
					AlertError,
					fmt.Sprintf("Failed to open %s: %v", msg.Name, msg.Err),
					3*time.Second,
				),
			)
		} else {
			cmds = append(
				cmds,
				m.alerts.Show(
					AlertInfo,
					fmt.Sprintf("Opening %s ...", msg.Name),
					2*time.Second,
				),
			)
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		headerH := lipgloss.Height(m.renderHeader())
		footerH := lipgloss.Height(m.renderFooter())
		childMsg := tea.WindowSizeMsg{
			Width:  msg.Width,
			Height: msg.Height - headerH - footerH,
		}

		for i := range m.tabs {
			updated, cmd := m.tabs[i].Update(childMsg)
			m.tabs[i] = updated.(Tab)
			cmds = append(cmds, cmd)
		}

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit
		case key.Matches(msg, m.keys.CycleTab):
			if m.tabs[m.activeTab].CanSwitchTab() {
				m.activeTab = (m.activeTab + 1) % len(m.tabs)
				return m, nil
			}
		}
		updated, tabCmd := m.tabs[m.activeTab].Update(msg)
		m.tabs[m.activeTab] = updated.(Tab)
		cmds = append(cmds, tabCmd)
	default:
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
	return m.styles.Footer.Width(m.width).Render(m.help.View(m))
}
