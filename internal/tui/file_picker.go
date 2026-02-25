package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	"image-converter/internal/ffmpeg"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type FileItem struct {
	Path        string
	Kind        ffmpeg.MediaKind
	DurationSec float64
	Width       int
	Height      int
}

func PickFiles(items []FileItem) ([]FileItem, error) {
	model := newFileModel(items)
	program := tea.NewProgram(model)
	finalModel, err := program.Run()
	if err != nil {
		return nil, err
	}
	result := finalModel.(fileModel)
	if result.cancelled {
		return nil, fmt.Errorf("selection cancelled")
	}
	return result.selectedItems(), nil
}

type fileModel struct {
	items     []FileItem
	cursor    int
	selected  map[int]bool
	cancelled bool
}

func newFileModel(items []FileItem) fileModel {
	return fileModel{
		items:    items,
		selected: make(map[int]bool),
	}
}

func (m fileModel) Init() tea.Cmd {
	return nil
}

func (m fileModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
		case " ":
			if len(m.items) > 0 {
				m.selected[m.cursor] = !m.selected[m.cursor]
			}
		case "enter":
			if len(m.items) == 0 {
				m.cancelled = true
			}
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m fileModel) View() string {
	if len(m.items) == 0 {
		return "No supported files found.\n"
	}

	header := lipgloss.NewStyle().Bold(true).Render("Select files to convert")
	var b strings.Builder
	b.WriteString(header)
	b.WriteString("\n\n")

	for i, item := range m.items {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}
		checked := "[ ]"
		if m.selected[i] {
			checked = "[x]"
		}
		label := filepath.Base(item.Path)
		suffix := kindLabel(item.Kind)
		fmt.Fprintf(&b, "%s %s %s %s\n", cursor, checked, label, suffix)
	}

	b.WriteString("\n")
	b.WriteString("Arrows or j/k to move, space to toggle, enter to confirm, q to cancel.\n")
	return b.String()
}

func (m fileModel) selectedItems() []FileItem {
	var out []FileItem
	for i, item := range m.items {
		if m.selected[i] {
			out = append(out, item)
		}
	}
	return out
}

func kindLabel(kind ffmpeg.MediaKind) string {
	switch kind {
	case ffmpeg.MediaVideo:
		return "(video)"
	case ffmpeg.MediaAnimatedImage:
		return "(animated image)"
	case ffmpeg.MediaImage:
		return "(image)"
	default:
		return ""
	}
}
