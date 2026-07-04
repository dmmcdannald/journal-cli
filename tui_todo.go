package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Task struct {
	EntryID  string
	FilePath string
	LineNum  int
	Text     string
}

type todoModel struct {
	tasks    []Task
	cursor   int
	notesDir string
	selected bool
}

func initialModel(tasks []Task, notesDir string) todoModel {
	return todoModel{
		tasks:    tasks,
		notesDir: notesDir,
	}
}

func (m todoModel) Init() tea.Cmd {
	return nil
}

func (m todoModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			return m, tea.Quit

		case "up", "k":
			if len(m.tasks) == 0 {
				return m, nil
			}
			if m.cursor > 0 {
				m.cursor--
			} else {
				m.cursor = len(m.tasks) - 1
			}

		case "down", "j":
			if len(m.tasks) == 0 {
				return m, nil
			}
			if m.cursor < len(m.tasks)-1 {
				m.cursor++
			} else {
				m.cursor = 0
			}

		case " ":
			if len(m.tasks) == 0 {
				return m, nil
			}

			t := m.tasks[m.cursor]
			toggleTaskInFile(t.FilePath, t.LineNum)

			// Remove it from our active view list
			m.tasks = append(m.tasks[:m.cursor], m.tasks[m.cursor+1:]...)
			if m.cursor > len(m.tasks) && m.cursor > 0 {
				m.cursor--
			}

		case "enter":
			if len(m.tasks) == 0 {
				return m, tea.Quit
			}
			m.selected = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m todoModel) View() string {
	if len(m.tasks) == 0 {
		return "🎉 All caught up! No incomplete tasks found. Press 'q' to exit.\n"
	}

	var s strings.Builder
	s.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("2")).Render("Interactive TODO Manager"))
	s.WriteString("\n[Space] Toggle Done  |  [Enter] Open in Neovim  |  [q] Quit\n\n")

	for i, task := range m.tasks {
		cursor := " "
		if m.cursor == i {
			cursor = lipgloss.NewStyle().Foreground(lipgloss.Color("5")).Render("➔")
		}

		// Construct the base text cleanly
		itemText := fmt.Sprintf("%s [%s] %s", cursor, task.EntryID, task.Text)

		if m.cursor == i {
			// CRITICAL FIX: Use WriteString safely on the rendered string output
			renderedLine := lipgloss.NewStyle().Background(lipgloss.Color("235")).Render(itemText)
			s.WriteString(renderedLine + "\n")
		} else {
			s.WriteString(itemText + "\n")
		}
	}

	return s.String()
}

// toggleTaskInFile rewrites the specific line from "- [ ]" to "- [x]"
func toggleTaskInFile(path string, lineNum int) {
	input, _ := os.ReadFile(path)
	lines := strings.Split(string(input), "\n")

	if lineNum < len(lines) {
		lines[lineNum] = strings.Replace(lines[lineNum], "- [ ]", "- [x]", 1)
		lines[lineNum] = strings.Replace(lines[lineNum], "* [ ]", "* [x]", 1)
	}

	_ = os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0644)
}

// openNeovimAtLine opens Neovim and immediately jumps to the specified line number
func openNeovimAtLine(path string, lineNum int) error {
	// Neovim line numbers are 1-indexed, so we add 1
	lineFlag := fmt.Sprintf("+%d", lineNum+1)
	cmd := exec.Command("nvim", lineFlag, path)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
