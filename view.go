package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m model) View() string {
	var sb strings.Builder

	// Стили
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205")).MarginBottom(1)
	subStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))

	sb.WriteString(titleStyle.Render("📝 Work Notes Tracker") + "\n")

	if m.err != nil {
		errStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
		sb.WriteString(errStyle.Render(fmt.Sprintf("Ошибка: %v\n", m.err)))
	}

	switch m.state {
	case stateList:
		sb.WriteString(subStyle.Render("Список сохраненных заметок (папка: /notes):") + "\n\n")

		if len(m.noteFiles) == 0 {
			sb.WriteString("  Пока нет ни одной заметки.\n")
		} else {
			for i, file := range m.noteFiles {
				cursor := "  "
				style := lipgloss.NewStyle()
				if i == m.cursor {
					cursor = "> "
					style = style.Foreground(lipgloss.Color("51")).Bold(true)
				}
				sb.WriteString(fmt.Sprintf("%s%s\n", cursor, style.Render(file)))
			}
		}

		sb.WriteString("\n" + subStyle.Render("[Ctrl+N] Создать новую заметку  •  [q] Выход"))

	case stateEdit:
		sb.WriteString(subStyle.Render("Создание новой заметки (сохранится в файл по текущей дате):") + "\n\n")
		sb.WriteString(m.textarea.View() + "\n\n")
		sb.WriteString(subStyle.Render("[Ctrl+S] Сохранить  •  [Esc] Отмена"))
	}

	return sb.String()
}
