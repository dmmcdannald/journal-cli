package main

import "os"

func main() {
	notesDirectory := "./notes"

	if err := ExecuteCLI(notesDirectory); err != nil {
		os.Exit(1)
	}
}
