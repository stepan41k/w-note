package main

import "github.com/charmbracelet/bubbles/textarea"

type model struct {
	state     state
	notesDir  string
	noteFiles []string // Список найденных файлов заметок
	cursor    int      // Индекс выбранной заметки в списке
	textarea  textarea.Model // Компонент ввода текста
	err       error    // Ошибка для отображения, если что-то пошло не так
}