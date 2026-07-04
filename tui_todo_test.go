package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"testing"
)

func TestTUI_CursorMovementAndWrapping(t *testing.T) {
	// Setup mock tasks
	mockTasks := []Task{
		{Text: "Task One"},
		{Text: "Task Two"},
		{Text: "Task Three"},
	}

	model := initialModel(mockTasks, "./notes")

	// 1. Move Down (j)
	rawModel, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	m := rawModel.(todoModel)
	if m.cursor != 1 {
		t.Errorf("Expected cursor to be 1 after pressing 'j', got %d", m.cursor)
	}

	// 2. Test wrapping around from top to bottom by pressing 'k' (Up) while cursor is at 0
	model.cursor = 0
	rawModel, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")})
	m = rawModel.(todoModel)
	if m.cursor != 2 {
		t.Errorf("Expected cursor to wrap to 2 (last item) when pressing 'k' at index 0, got %d", m.cursor)
	}
}

func TestTUI_SelectionExitsCleanly(t *testing.T) {
	mockTasks := []Task{{Text: "Single Task"}}
	model := initialModel(mockTasks, "./notes")

	// Press 'enter'
	rawModel, _ := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m := rawModel.(todoModel)

	if !m.selected {
		t.Error("Expected model.selected to be true after pressing Enter")
	}
}
