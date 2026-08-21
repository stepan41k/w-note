package main

import "github.com/charmbracelet/lipgloss"

var (
	colorPrimary   = lipgloss.Color("212") // Неоновый розовый
	colorSecondary = lipgloss.Color("86")  // Бирюзовый / Мятный
	colorMuted     = lipgloss.Color("240") // Серый для подсказок
	colorBgCard    = lipgloss.Color("235") // Темно-серый фон для карточек
	colorError     = lipgloss.Color("196") // Ярко-красный для ошибок
)

// Стили Lipgloss
var (
	// Главный контейнер-карточка с рамкой
	appBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorPrimary).
			Padding(1, 2).
			Width(68)

	// Заголовок приложения
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorPrimary).
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(colorMuted).
			PaddingBottom(1).
			MarginBottom(1)

	// Стили текста и подсказок
	subStyle = lipgloss.NewStyle().
			Foreground(colorMuted)

	keyStyle = lipgloss.NewStyle().
			Foreground(colorSecondary).
			Bold(true)

	// Элементы списка заметок
	itemStyle = lipgloss.NewStyle().
			PaddingLeft(2)

	selectedItemStyle = lipgloss.NewStyle().
				Foreground(colorSecondary).
				Bold(true).
				Background(colorBgCard).
				PaddingLeft(1).
				SetString("❯ ")

	// Блок ошибки
	errStyle = lipgloss.NewStyle().
			Foreground(colorError).
			Bold(true).
			MarginBottom(1)
)

