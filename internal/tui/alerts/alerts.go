/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package alerts

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type AlertKind int

const (
	AlertInfo AlertKind = iota
	AlertError
)

type NotifyMsg struct {
	Kind     AlertKind
	Text     string
	Duration time.Duration
}

func Notify(kind AlertKind, text string) tea.Cmd {
	return func() tea.Msg {
		return NotifyMsg{Kind: kind, Text: text, Duration: 3 * time.Second}
	}
}

type expireAlertMsg struct {
	id int
}

type alertItem struct {
	id   int
	kind AlertKind
	text string
}

type AlertManager struct {
	nextID     int
	items      []alertItem
	maxVisible int
	maxWidth   int
	infoStyle  lipgloss.Style
	errStyle   lipgloss.Style
}

func NewAlertManager(infoStyle, errStyle lipgloss.Style) AlertManager {
	return AlertManager{
		maxVisible: 3,
		maxWidth:   40,
		infoStyle:  infoStyle,
		errStyle:   errStyle,
	}
}

func (am *AlertManager) Show(
	kind AlertKind,
	text string,
	duration time.Duration,
) tea.Cmd {
	if duration <= 0 {
		duration = 3 * time.Second
	}

	am.nextID++
	id := am.nextID

	am.items = append(am.items, alertItem{id: id, kind: kind, text: text})

	if len(am.items) > am.maxVisible {
		am.items = am.items[len(am.items)-am.maxVisible:]
	}
	return tea.Tick(
		duration,
		func(t time.Time) tea.Msg { return expireAlertMsg{id: id} },
	)
}

func (am *AlertManager) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case NotifyMsg:
		return am.Show(msg.Kind, msg.Text, msg.Duration)

	case expireAlertMsg:
		for i, item := range am.items {
			if item.id == msg.id {
				am.items = append(am.items[:i], am.items[i+1:]...)
				break
			}
		}

	case tea.KeyPressMsg:
		if msg.String() == "esc" && len(am.items) > 0 {
			am.items = am.items[1:]
		}
	}
	return nil
}

func (am AlertManager) Overlay(baseView string, width, height int) string {
	if len(am.items) == 0 || width <= 0 || height <= 0 {
		return baseView
	}

	alertWidth := min(am.maxWidth, max(20, width-4))

	layers := []*lipgloss.Layer{
		lipgloss.NewLayer(baseView).Z(0),
	}

	currentY := 0
	for i, item := range am.items {
		style := am.infoStyle
		prefix := "[i] "
		if item.kind == AlertError {
			style = am.errStyle
			prefix = "[!] "
		}

		box := style.Width(alertWidth).Render(prefix + item.text)
		boxW := lipgloss.Width(box)
		boxH := lipgloss.Height(box)

		x := max(0, width-boxW-1)
		layers = append(layers, lipgloss.NewLayer(box).X(x).Y(currentY).Z(i+1))

		currentY += boxH
	}

	return lipgloss.NewCompositor(layers...).Render()
}
