package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (m *model) loadNotes() {
	files, err := os.ReadDir(m.notesDir)
	if err != nil {
		m.err = err
		return
	}

	var notes []string
	for i := len(files) - 1; i >= 0; i-- {
		file := files[i]
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".md") {
			notes = append(notes, file.Name())
		}
	}
	m.noteFiles = notes
}

func (m *model) saveNote() error {
	content := m.textarea.Value()
	if strings.TrimSpace(content) == "" {
		return nil
	}

	now := time.Now()
	dateStr := now.Format("2006-01-02")
	filename := fmt.Sprintf("%s.md", dateStr)
	filepathStr := filepath.Join(m.notesDir, filename)

	if _, err := os.Stat(filepathStr); err == nil {
		timeStr := now.Format("15-04-05")
		filename = fmt.Sprintf("%s_%s.md", dateStr, timeStr)
		filepathStr = filepath.Join(m.notesDir, filename)
	}

	fileContent := fmt.Sprintf("# Заметка от %s\n\n%s\n", now.Format("02.01.2006 15:04"), content)

	return os.WriteFile(filepathStr, []byte(fileContent), 0644)
}
