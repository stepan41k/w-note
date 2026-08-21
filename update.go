package main

import (
	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch m.state {
		case stateList:
			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit

			case "ctrl+n":
				// Переходим в режим создания заметки
				m.state = stateEdit
				m.textarea.Reset()
				m.textarea.Focus()
				return m, textarea.Blink

			case "up", "k":
				if m.cursor > 0 {
					m.cursor--
				}
			case "down", "j":
				if m.cursor < len(m.noteFiles)-1 {
					m.cursor++
				}
			}

		case stateEdit:
			switch msg.String() {
			case "esc":
				// Отмена и возвращение в список
				m.state = stateList
				return m, nil

			case "ctrl+s":
				// Сохранение по Ctrl+S
				if err := m.saveNote(); err != nil {
					m.err = err
				} else {
					m.loadNotes()
				}
				m.state = stateList
				return m, nil
			}
		}
	}

	// Обновляем состояние текстового поля в режиме редактирования
	if m.state == stateEdit {
		m.textarea, cmd = m.textarea.Update(msg)
		return m, cmd
	}

	return m, nil
}
