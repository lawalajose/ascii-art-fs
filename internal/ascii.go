package internal

import (
	"fmt"
	"os"
	"strings"
)

// AsciiArtFs renders the given sentence as ASCII art using the specified banner template.
// It reads the banner file from the "banners/" directory, maps each character to its
// ASCII art representation, and returns the final rendered string.
//
// Parameters:
//   - sentence: the text to render (supports "\n" as a literal newline escape)
//   - banners:  the name of the banner file to use (without extension), e.g. "standard"
//
// Returns the rendered ASCII art string, or an error message if the file cannot be read.
func AsciiArtFs(sentence, banners string) string {
	// Build the path to the banner file, e.g. "banners/standard.txt"
	file := "banners/" + banners + ".txt"

	// Read the entire banner file into memory
	content, err := os.ReadFile(file)
	if err != nil {
		// Return a descriptive error message if the file is missing or unreadable
		return fmt.Sprintf("could not read file %s", err)
	}

	// Split the banner file into individual lines.
	// Each character occupies 9 lines (8 art lines + 1 blank separator),
	// so the start index for character c is: ((c - 32) * 9) + line
	banner := strings.Split(string(content), "\n")

	// Replace the literal string "\n" in the input with actual newline characters,
	// allowing the caller to pass multi-line strings via the command line
	newSlice := strings.ReplaceAll(sentence, "\\n", "\n")

	// Split the sentence into individual lines on real newline characters
	strSlice := strings.Split(newSlice, "\n")

	// Use a strings.Builder for efficient string concatenation
	var strBuild strings.Builder

	// Iterate over each line of the (possibly multi-line) input
	for _, word := range strSlice {
		// An empty line (from a "\n" in the input) produces a blank line in the output
		if word == "" {
			strBuild.WriteByte('\n')
			continue
		}

		// Render the current line row by row (each character is 8 rows tall)
		for i := 1; i < 9; i++ {
			// For each row, write the corresponding art slice for every character
			for _, ch := range word {
				// Calculate the index of this character's i-th art line in the banner slice.
				// Banner layout: character 32 (space) starts at index 0,
				// each character block is 9 lines (8 art lines + 1 blank line).
				start := ((int(ch) - 32) * 9) + i
				strBuild.WriteString(banner[start])
			}
			// Move to the next row after writing all characters on this row
			strBuild.WriteByte('\n')
		}
	}

	return strBuild.String()
}
