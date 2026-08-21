package main

import (
	"fmt"
	"os"

	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
)

func initialModel() model {
	notesDir := "notes"

	_ = os.MkdirAll(notesDir, 0755)

	ta := textarea.New()
	ta.Placeholder = "Напишите, что было сделано..."
	ta.Focus()
	ta.Prompt = "┃ "
	ta.CharLimit = 2000
	ta.SetWidth(60)
	ta.SetHeight(10)

	m := model{
		state:    stateList,
		notesDir: notesDir,
		textarea: ta,
	}
	m.loadNotes()
	return m
}

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Ошибка при запуске приложения: %v\n", err)
		os.Exit(1)
	}
}
