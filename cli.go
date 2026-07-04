package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	tea "github.com/charmbracelet/bubbletea"
)

func ExecuteCLI(notesDir string) error {
	var rootCmd = &cobra.Command{
		Use:   "journal",
		Short: "A zero-dependency, pure Markdown CLI journal",
	}

	// 1. `journal edit` - Exactly the same as before, minus the sync step!
	var editCmd = &cobra.Command{
		Use:   "edit",
		Short: "Open a journal entry in Neovim",
		RunE: func(cmd *cobra.Command, args []string) error {
			dateStr, _ := cmd.Flags().GetString("date")
			if dateStr == "" {
				dateStr = time.Now().Format("2006-01-02")
			}

			targetFile := filepath.Join(notesDir, dateStr+".md")
			return openInNeovim(targetFile)
		},
	}
	editCmd.Flags().StringP("date", "d", "", "Specify a date to edit (YYYY-MM-DD)")

	// 2. `journal compile` - Scans files directly on the fly
	var tagFilter string
	var compileCmd = &cobra.Command{
		Use:   "compile",
		Short: "Combine entries matching a specific tag into stdout",
		RunE: func(cmd *cobra.Command, args []string) error {
			if tagFilter == "" {
				return fmt.Errorf("must specify a tag using --tag or -t")
			}

			files, err := os.ReadDir(notesDir)
			if err != nil {
				return err
			}

			tagToFind := strings.ToLower(tagFilter)

			for _, file := range files {
				if file.IsDir() || !strings.HasSuffix(strings.ToLower(file.Name()), ".md") {
					continue
				}

				path := filepath.Join(notesDir, file.Name())
				entry, err := parseMarkdownFile(path)
				if err != nil {
					continue // Skip broken files silently
				}

				// Check tags array in memory
				for _, t := range entry.Metadata.Tags {
					if strings.ToLower(t) == tagToFind {
						fmt.Printf("=== Entry: %s ===\n%s\n\n", entry.ID, entry.Body)
						break
					}
				}
			}
			return nil
		},
	}
	compileCmd.Flags().StringVarP(&tagFilter, "tag", "t", "", "The tag to filter and compile by")

	// 3. `journal metric` - Extracts numeric tracking data straight from the file headers
	var metricName string
	var metricCmd = &cobra.Command{
		Use:   "metric",
		Short: "Print out historical data points for a specific metric",
		RunE: func(cmd *cobra.Command, args []string) error {
			if metricName == "" {
				return fmt.Errorf("must specify a metric name using --name or -n")
			}

			files, err := os.ReadDir(notesDir)
			if err != nil {
				return err
			}

			fmt.Printf("Date       | %s\n", metricName)
			fmt.Println("--------------------")

			for _, file := range files {
				if file.IsDir() || !strings.HasSuffix(strings.ToLower(file.Name()), ".md") {
					continue
				}

				path := filepath.Join(notesDir, file.Name())
				entry, err := parseMarkdownFile(path)
				if err != nil {
					continue
				}

				// Look up metric inside the frontmatter map
				if val, exists := entry.Metadata.Metrics[metricName]; exists {
					fmt.Printf("%-10s | %v\n", entry.ID, val)
				}
			}
			return nil
		},
	}
	metricCmd.Flags().StringVarP(&metricName, "name", "n", "", "The metric key to aggregate (e.g. weight, calories)")

	// 4. `journal todo` - Scans the body text of all files for outstanding markdown tasks
	// Update the existing `todo` command in cli.go
	var todoCmd = &cobra.Command{
		Use:   "todo",
		Short: "Interactive dashboard for incomplete tasks",
		RunE: func(cmd *cobra.Command, args []string) error {
			files, err := os.ReadDir(notesDir)
			if err != nil {
				return err
			}

			var tasks []Task

			// 1. Scan directory and map file lines out
			for _, file := range files {
				if file.IsDir() || !strings.HasSuffix(strings.ToLower(file.Name()), ".md") {
					continue
				}

				path := filepath.Join(notesDir, file.Name())

				// Read raw contents directly so we can keep accurate file line index tracking
				contentBytes, _ := os.ReadFile(path)
				content := strings.ReplaceAll(string(contentBytes), "\r\n", "\n")
				lines := strings.Split(content, "\n")

				id := strings.TrimSuffix(file.Name(), ".md")

				for idx, line := range lines {
					trimmed := strings.TrimSpace(line)
					if strings.HasPrefix(trimmed, "- [ ]") || strings.HasPrefix(trimmed, "* [ ]") {
						tasks = append(tasks, Task{
							EntryID:  id,
							FilePath: path,
							LineNum:  idx,
							Text:     strings.TrimSpace(trimmed[5:]),
						})
					}
				}
			}

			// 2. Start Bubble Tea TUI
			p := tea.NewProgram(initialModel(tasks, notesDir))
			m, err := p.Run()
			if err != nil {
				return err
			}

			// 3. Post-TUI action: Only open Neovim if the user explicitly hit Enter
			finalModel := m.(todoModel)
			if finalModel.selected && len(finalModel.tasks) > 0 {
				chosenTask := finalModel.tasks[finalModel.cursor]
				fmt.Print("\033[H\033[2J") // Clear terminal screen
				return openNeovimAtLine(chosenTask.FilePath, chosenTask.LineNum)
			}

			// Otherwise, exit cleanly back to the regular terminal prompt
			return nil
		},
	}
	// Make sure to add it to your root command!
	rootCmd.AddCommand(editCmd, compileCmd, metricCmd, todoCmd)
	rootCmd.AddCommand(editCmd, compileCmd, metricCmd)
	return rootCmd.Execute()
}
