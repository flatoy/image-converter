package tui

import (
	"fmt"
	"strings"

	"image-converter/internal/formats"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func PickFormat(items []formats.Format) (formats.Format, error) {
	model := newFormatModel(items)
	program := tea.NewProgram(model)
	finalModel, err := program.Run()
	if err != nil {
		return formats.Format{}, err
	}
	result := finalModel.(formatModel)
	if result.cancelled {
		return formats.Format{}, fmt.Errorf("selection cancelled")
	}
	return result.items[result.cursor], nil
}

type formatModel struct {
	items     []formats.Format
	cursor    int
	cancelled bool
}

func newFormatModel(items []formats.Format) formatModel {
	return formatModel{items: items}
}

func (m formatModel) Init() tea.Cmd {
	return nil
}

func (m formatModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.cancelled = true
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.items)-1 {
				m.cursor++
			}
		case "enter":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m formatModel) View() string {
	header := lipgloss.NewStyle().Bold(true).Render("Choose output format")
	var b strings.Builder
	b.WriteString(header)
	b.WriteString("\n\n")

	for i, item := range m.items {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}
		fmt.Fprintf(&b, "%s %s\n", cursor, formatLine(item))
	}

	b.WriteString("\n")
	b.WriteString("Arrows or j/k to move, enter to confirm, q to cancel.\n")
	return b.String()
}

func formatLine(item formats.Format) string {
	return fmt.Sprintf("%s - %s", strings.ToUpper(item.ID), item.Description)
}
