package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
)

func ExecuteCLI(db *sql.DB, notesDir string) error {
	var rootCMD = &cobra.Command{
		Use:   "journal",
		Short: "A Markdown-backed, SQLite-indexed CLI journal",
	}

	var editCmd = &cobra.Command{
		Use:   "edit",
		Short: "Open a journal entry in Neovim",
		Long:  "Opens today's entry by default. Use --date to open a past entry",
		RunE: func(cmd *cobra.Command, args []string) error {
			dateStr, _ := cmd.Flags().GetString("date")
			if dateStr == "" {
				dateStr = time.Now().Format("2006-01-2")
			}

			targetFile := filepath.Join(notesDir, dateStr+".md")

			if err := openInNeovim(targetFile); err != nil {
				return err
			}

			fmt.Println("\nSyncing updates to SQLite cache...")
			return syncCache(db, notesDir)
		},
	}

	editCmd.Flags().StringP("date", "d", "", "Specify a date to edit (YYYY-MM-DD)")

	var syncCmd = &cobra.Command{
		Use:   "sync",
		Short: "Force rebuild the SQLite index from Markdown files",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("Rebuilding index...")
			return syncCache(db, notesDir)
		},
	}

	var tagFilter string
	var compileCmd = &cobra.Command{
		Use:   "compile",
		Short: "Combine entries matching a specific tag into stdout",
		RunE: func(cmd *cobra.Command, args []string) error {
			if tagFilter == "" {
				return fmt.Errorf("must specify a tag using --tag or -t")
			}

			rows, err := db.Query("SELECT file_path FROM tags JOIN entries ON tags.entry_id = entries.id WHERE tag = ? ORDER BY entry_id ASC;", tagFilter)
			if err != nil {
				return err
			}

			defer rows.Close()

			for rows.Next() {
				var path string
				if err := rows.Scan(&path); err != nil {
					return err
				}

				content, err := os.ReadFile(path)
				if err != nil {
					fmt.Fprintf(os.Stderr, "Error reading %s: %v\n", path, err)
					continue
				}
				fmt.Printf("=== File: %s ===\n%s\n\n", filepath.Base(path), string(content))
			}
			return nil
		},
	}

	compileCmd.Flags().StringVarP(&tagFilter, "tag", "t", "", "The tag to filter and compile by")

	rootCMD.AddCommand(editCmd, syncCmd, compileCmd)

	return rootCMD.Execute()
}

